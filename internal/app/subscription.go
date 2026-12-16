package app

import (
	"context"
	"crypto/rand"
	jitter "math/rand/v2"
	"net/url"
	"strings"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/subscriptions"
)

type SubscriptionOptions struct {
	Format, Group     string
	Interval, Timeout time.Duration
	ViaProxy          bool
	PrivateIP         string
}

func (src *source) defaults() {
	if src.Meta.Format == "" {
		src.Meta.Format = "auto"
	}
	if src.Meta.IntervalSeconds == 0 {
		src.Meta.IntervalSeconds = 86400
	}
	if src.Meta.TimeoutSeconds == 0 {
		src.Meta.TimeoutSeconds = 15
	}
	if src.Meta.NextCheck.IsZero() && !src.Meta.Updated.IsZero() {
		src.Meta.NextCheck = src.Meta.Updated.Add(time.Duration(src.Meta.IntervalSeconds) * time.Second)
	}
}

func (src source) validate() error {
	src.defaults()
	if src.Meta.IntervalSeconds < 900 || src.Meta.IntervalSeconds > 30*86400 || src.Meta.TimeoutSeconds < 1 || src.Meta.TimeoutSeconds > 120 {
		return domain.Fail(domain.Invalid, "Choose an interval of 15m to 720h and a timeout of 1s to 2m.")
	}
	if src.Meta.Private != (src.PrivateIP != "") || src.Meta.Private && src.Meta.ViaProxy {
		return domain.Fail(domain.Policy, "Private sources require explicit direct access to one approved IP address.")
	}
	if src.Meta.Group != "" && !domain.Name(src.Meta.Group) {
		return domain.Fail(domain.Invalid, "Invalid subscription group.")
	}
	return (subscriptions.Policy{PrivateIP: src.PrivateIP, Format: src.Meta.Format}).Validate(src.URL)
}

func expired(sub domain.Subscription, now time.Time) bool {
	exp := sub.Quota.Expire
	return exp != nil && *exp != 0 && *exp <= uint64(now.Unix())
}

func (s Store) subscription(id string) (source, error) {
	var src source
	err := s.transaction(false, func(state *snapshot) error {
		for _, item := range state.Sources {
			if item.Meta.ID == id {
				src = item
				src.defaults()
				return src.validate()
			}
		}
		return missing
	})
	return src, err
}

func (s Store) Subscribe(ctx context.Context, name, raw string, opts SubscriptionOptions) (Diff, error) {
	if strings.TrimSpace(name) == "" || !domain.Text(name) || len(name) > 120 || strings.Contains(name, "://") {
		return Diff{}, domain.Fail(domain.Invalid, "Provide a short subscription name.")
	}
	if opts.Interval < 0 || opts.Timeout < 0 || opts.Interval%time.Second != 0 || opts.Timeout%time.Second != 0 {
		return Diff{}, domain.Fail(domain.Invalid, "Choose a positive whole number of seconds.")
	}
	src := source{Meta: domain.Subscription{Format: opts.Format, Group: opts.Group, Name: name, ID: rand.Text(), ViaProxy: opts.ViaProxy,
		Private: opts.PrivateIP != "", IntervalSeconds: int64(opts.Interval / time.Second), TimeoutSeconds: int64(opts.Timeout / time.Second)}, URL: raw, PrivateIP: opts.PrivateIP}
	src.defaults()
	if e := src.validate(); e != nil {
		return Diff{}, e
	}
	// Unlock and detect duplicates before contacting the provider.
	if e := s.transaction(false, func(st *snapshot) error {
		for _, item := range st.Sources {
			if item.URL == raw {
				return domain.Fail(domain.Invalid, "Subscription already exists.")
			}
		}
		return nil
	}); e != nil {
		return Diff{}, e
	}
	return s.download(ctx, src, false, opts.ViaProxy)
}

// RotateSubscription replaces a source URL only after a full validated
// snapshot. Never forward provider validators to a replacement URL.
func (s Store) RotateSubscription(ctx context.Context, id, raw string, dry, viaProxy bool) (Diff, error) {
	var src source
	err := s.transaction(false, func(st *snapshot) error {
		found := false
		for _, v := range st.Sources {
			if v.URL == raw {
				return domain.Fail(domain.Invalid, "Subscription already exists.")
			}
			if v.Meta.ID == id {
				src = v
				found = true
			}
		}
		if !found {
			return missing
		}
		src.defaults()
		if err := src.validate(); err != nil {
			return err
		}
		if src.Meta.ViaProxy != viaProxy {
			return domain.Fail(domain.Policy, "Select the subscription's saved fetch route for URL changes.")
		}
		old := src.URL
		src.URL, src.Modified, src.ETag = raw, "", ""
		if err := src.validate(); err != nil {
			return err
		}
		if src.Meta.Private {
			previous, _ := url.Parse(old)
			replacement, _ := url.Parse(raw)
			if previous.Host != replacement.Host {
				return domain.Fail(domain.Policy, "Private URL changes require the same approved address and port.")
			}
		}
		return nil
	})
	if err != nil {
		return Diff{}, err
	}
	return s.download(ctx, src, dry, viaProxy)
}

func (s Store) download(ctx context.Context, src source, dry, viaProxy bool) (Diff, error) {
	if src.Meta.Disabled {
		return Diff{}, domain.Fail(domain.Policy, "Subscription is disabled. Enable it before refreshing.")
	}
	p := subscriptions.Policy{Format: src.Meta.Format, Timeout: time.Duration(src.Meta.TimeoutSeconds) * time.Second, PrivateIP: src.PrivateIP}
	if viaProxy {
		st, err := engine.Status(s.Dir, false)
		if err != nil {
			return Diff{}, err
		}
		if st.Ports.Authenticated || st.Phase != "Connected" || st.Ports.Validate() != nil || st.Verified.IsZero() || time.Since(st.Verified) > time.Minute {
			return Diff{}, domain.Fail(domain.Policy, "This operation requires a verified session without local proxy authentication.")
		}
		p.Host = st.Ports.Host()
		p.SOCKS = st.Ports.SOCKS
	}
	return s.refresh(ctx, src, dry, p.Fetch)
}

func (s Store) Refresh(ctx context.Context, id string, dry, viaProxy bool) (Diff, error) {
	src, e := s.subscription(id)
	if e != nil {
		return Diff{}, e
	}
	return s.download(ctx, src, dry, viaProxy)
}

// Watch runs only while explicitly requested. Recheck the vault before each
// download so a removal or concurrent manual refresh supersedes a pending one.
func (s Store) Watch(ctx context.Context, id string, viaProxy bool, emit func(Diff)) error {
	var announced bool
	for ctx.Err() == nil {
		src, e := s.subscription(id)
		if e != nil {
			return e
		}
		if src.Meta.ViaProxy != viaProxy {
			return domain.Fail(domain.Policy, "Select the subscription's saved fetch route for scheduled checks.")
		}
		if !announced {
			emit(Diff{SourceID: id, NextCheck: src.Meta.NextCheck})
			announced = true
		}
		if delay := time.Until(src.Meta.NextCheck); delay > 0 {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(min(delay, 5*time.Minute)):
				continue
			}
		}
		diff, e := s.download(ctx, src, false, viaProxy)
		if e != nil {
			if ctx.Err() != nil {
				return nil
			}
			return e
		}
		emit(diff)
	}
	return nil
}

func nextCheck(now time.Time, interval time.Duration) time.Time {
	spread := interval / 20
	return now.Add(interval - spread + jitter.N(2*spread))
}

type fetcher func(context.Context, string, string, string) (subscriptions.Snapshot, error)

func (s Store) refresh(ctx context.Context, src source, dry bool, fetch fetcher) (Diff, error) {
	// Fetch outside the lock. A stale network response cannot overwrite a newer refresh.
	d := Diff{SourceID: src.Meta.ID, DryRun: dry}
	result, err := fetch(ctx, src.URL, src.ETag, src.Modified)
	if err != nil {
		return d, err
	}
	err = s.transaction(!dry, func(state *snapshot) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		idx := -1
		for i, v := range state.Sources {
			if v.Meta.ID == src.Meta.ID {
				idx = i
				continue
			}
			if v.URL == src.URL {
				return domain.Fail(domain.Invalid, "Subscription already exists.")
			}
		}
		if idx < 0 && !src.Meta.Updated.IsZero() || idx >= 0 && !state.Sources[idx].Meta.Updated.Equal(src.Meta.Updated) {
			return domain.Fail(domain.Policy, "Subscription changed during refresh. Retry.")
		}
		src.defaults()
		src.Meta.Updated = time.Now().UTC()
		src.Meta.NextCheck = nextCheck(src.Meta.Updated, time.Duration(src.Meta.IntervalSeconds)*time.Second)
		d.Unchanged = result.Unchanged
		if !dry {
			d.NextCheck = src.Meta.NextCheck
		}
		if result.Unchanged {
			if idx < 0 {
				return missing
			}
			q := &src.Meta.Quota
			if result.Quota.Upload != nil {
				q.Upload = result.Quota.Upload
			}
			if result.Quota.Download != nil {
				q.Download = result.Quota.Download
			}
			if result.Quota.Total != nil {
				q.Total = result.Quota.Total
			}
			if result.Quota.Expire != nil {
				q.Expire = result.Quota.Expire
			}
			if result.ETag != "" {
				src.ETag = result.ETag
			}
			if result.Modified != "" {
				src.Modified = result.Modified
			}
			state.Sources[idx] = src
			return nil
		}
		src.Meta.Quota = result.Quota
		src.ETag, src.Modified = result.ETag, result.Modified
		if idx < 0 {
			state.Sources = append(state.Sources, src)
		} else {
			state.Sources[idx] = src
		}
		return state.merge(src.Meta.ID, src.Meta.Group, result.Nodes, &d)
	})
	return d, err
}
