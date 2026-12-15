// Package subscriptions retrieves bounded HTTPS snapshots without implicit proxies.
package subscriptions

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"math/rand/v2"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

type Snapshot struct {
	ETag, Modified string
	Quota          domain.Quota
	Unchanged      bool
	Nodes          []profiles.Node
}

var (
	blocked   = domain.Fail(domain.Policy, "Subscription address blocked. Use a public HTTPS URL with same-origin redirects.")
	failed    = domain.Fail(domain.Connection, "Subscription download failed. Check HTTPS, server status and access.")
	sizeError = domain.Fail(domain.Invalid, "Invalid subscription response or size limit exceeded.")
)
var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("168.63.129.16/32"), netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
}

// PublicAddress excludes private, reserved, transition and metadata ranges.
func PublicAddress(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" || ip.Is6() && ip.As16()[0]>>5 != 1 {
		return false
	}
	for _, prefix := range reserved {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}
func allowed(u *url.URL) bool {
	return u != nil && u.Scheme == "https" && profiles.Host(u.Hostname()) && u.User == nil && u.Fragment == "" && u.Opaque == ""
}

var errTransient = errors.New("temporary subscription failure")

func fetchAs(ctx context.Context, tr http.RoundTripper, raw, etag, modified, format string) (Snapshot, error) {
	for i := 0; ; i++ {
		if ctx.Err() != nil {
			return Snapshot{}, ctx.Err()
		}
		result, e := attempt(ctx, tr, raw, etag, modified, format)
		if ctx.Err() != nil {
			return Snapshot{}, ctx.Err()
		}
		if e != errTransient {
			return result, e
		}
		if i == 2 {
			return Snapshot{}, failed
		}
		delay := 200 * time.Millisecond << i
		select {
		case <-ctx.Done():
			return Snapshot{}, ctx.Err()
		case <-time.After(delay + rand.N(delay)):
		}
	}
}

func attempt(ctx context.Context, tr http.RoundTripper, raw, etag, modified, format string) (Snapshot, error) {
	var s Snapshot
	if len(raw) > 8192 {
		return s, blocked
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil || !allowed(req.URL) {
		return s, blocked
	}
	req.Header.Set("Accept-Encoding", "gzip")
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if modified != "" {
		req.Header.Set("If-Modified-Since", modified)
	}
	client := http.Client{Transport: tr, CheckRedirect: func(next *http.Request, via []*http.Request) error {
		if len(via) > 3 || len(next.URL.String()) > 8192 || !allowed(next.URL) || !strings.EqualFold(next.URL.Host, req.URL.Host) {
			return blocked
		}
		next.Header.Del("Referer")
		return nil
	}}
	res, err := client.Do(req)
	if err != nil {
		f := domain.Public(err)
		if f.Code == domain.Timeout || f == blocked {
			return s, f
		}
		return s, failed
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 408, 429, 500, 502, 503, 504:
		// Never retry earlier than a server-specified delay.
		if res.Header.Get("Retry-After") == "" {
			return s, errTransient
		}
		return s, failed
	}
	s.ETag = res.Header.Get("ETag")
	s.Modified = res.Header.Get("Last-Modified")
	s.Quota = quota(res.Header.Get("Subscription-Userinfo"))
	if res.StatusCode == 304 && (etag != "" || modified != "") {
		s.Unchanged = true
		return s, nil
	}
	if res.StatusCode != 200 {
		return s, failed
	}
	data, err := limited(res.Body)
	if err != nil {
		return s, err
	}
	defer clear(data)
	switch strings.ToLower(strings.Join(res.Header.Values("Content-Encoding"), ",")) {
	case "", "identity":
	case "gzip":
		z, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return s, sizeError
		}
		defer z.Close()
		data, err = limited(z)
		defer clear(data)
		if err != nil {
			return s, err
		}
	default:
		return s, sizeError
	}
	s.Nodes, err = profiles.ParseAs(data, format)
	if err != nil {
		return Snapshot{}, err
	}
	return s, nil
}
func limited(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, profiles.MaxBytes+1))
	if err != nil || len(b) > profiles.MaxBytes {
		return nil, sizeError
	}
	return b, nil
}
func quota(header string) (q domain.Quota) {
	for _, item := range strings.Split(header, ";") {
		k, v, ok := strings.Cut(strings.TrimSpace(item), "=")
		n, e := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
		if !ok || e != nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "upload":
			q.Upload = &n
		case "download":
			q.Download = &n
		case "total":
			q.Total = &n
		case "expire":
			if n <= 253402300799 {
				q.Expire = &n
			}
		}
	}
	return q
}
