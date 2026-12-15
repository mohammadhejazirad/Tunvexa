// Package app implements the same operations for interactive and headless clients.
package app

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"time"

	"tunvexa/internal/anyconnect"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
	"tunvexa/internal/wireguard"
)

type Store struct {
	Dir  string
	Pass []byte
}
type record struct {
	OC       *anyconnect.Profile `json:",omitempty"`
	OVPN     []byte              `json:",omitempty"`
	WG       *wireguard.Config   `json:",omitempty"`
	Meta     domain.Profile
	Out      profiles.Outbound
	Override string
}
type source struct {
	Meta                           domain.Subscription
	URL, ETag, Modified, PrivateIP string
}
type workspace struct {
	AutoConnect bool    `json:"auto_connect,omitempty"`
	RestoreLast bool    `json:"restore_last,omitempty"`
	Theme       string  `json:"theme,omitempty"`
	Columns     string  `json:"columns,omitempty"`
	Cache       *egress `json:"egress_check,omitempty"`
}
type snapshot struct {
	Schema    int
	Key       []byte
	Records   []record
	Sources   []source
	Workspace workspace `json:"workspace,omitempty"`
}
type Endpoint struct {
	ID     string `json:"id"`
	Server string `json:"server,omitempty"`
	Port   uint16 `json:"port,omitempty"`
}
type SessionInfo struct {
	ActiveID    string `json:"active_profile,omitempty"`
	LastOK      string `json:"last_success,omitempty"`
	AutoConnect bool   `json:"auto_connect"`
	RestoreLast bool   `json:"restore_last"`
	Theme       string `json:"theme,omitempty"`
	Columns     string `json:"columns,omitempty"`
	Intent      string `json:"connection_intent"`
}
type List struct {
	cached        *egress
	Profiles      []domain.Profile      `json:"profiles"`
	Subscriptions []domain.Subscription `json:"subscriptions"`
	Endpoints     []Endpoint            `json:"endpoints,omitempty"`
	Session       SessionInfo           `json:"session"`
}
type Diff struct {
	SourceID   string    `json:"source_id,omitempty"`
	Added      int       `json:"added"`
	Updated    int       `json:"updated"`
	Removed    int       `json:"removed"`
	Invalid    int       `json:"invalid"`
	Duplicates int       `json:"duplicates"`
	DryRun     bool      `json:"dry_run"`
	Unchanged  bool      `json:"unchanged,omitempty"`
	NextCheck  time.Time `json:"next_check,omitzero"`
}

var missing = domain.Fail(domain.Invalid, "No matching profile or subscription.")

func (s Store) transaction(save bool, action func(*snapshot) error) error {
	return storage.WithVault(s.Dir, s.Pass, func(b []byte) ([]byte, error) {
		state := snapshot{Schema: 1, Key: make([]byte, 32)}
		if b == nil {
			rand.Read(state.Key)
		} else if json.Unmarshal(b, &state) != nil || state.Schema != 1 || len(state.Key) != 32 {
			return nil, domain.Fail(domain.Unsupported, "Unsupported vault schema. Preserve the original file.")
		}
		if err := action(&state); err != nil || !save {
			return nil, err
		}
		return json.Marshal(state)
	})
}
func (s Store) List() (list List, err error) {
	list = List{Profiles: []domain.Profile{}, Subscriptions: []domain.Subscription{}}
	err = s.transaction(false, func(state *snapshot) error {
		intent, err := storage.ReadIntent(s.Dir)
		if err != nil {
			return err
		}
		list.Session.Intent = "stop"
		counts := map[string][3]int{}
		for _, r := range state.Records {
			if intent.Binding != "" && r.binding(state.Key) == intent.Binding && state.usable(r.Meta) == nil {
				list.Session.LastOK = r.Meta.ID
				if intent.Allow {
					list.Session.Intent = "allow"
				}
			}
			list.Profiles = append(list.Profiles, r.Meta)
			list.Endpoints = append(list.Endpoints, endpointOf(r))
			if r.Meta.Source == "" {
				continue
			}
			c := counts[r.Meta.Source]
			c[0]++
			switch {
			case r.Meta.Stale || failedStatus(r.Meta.TestStatus):
				c[2]++
			case r.Meta.TestStatus == "Available" || r.Meta.TestStatus == "Connected":
				c[1]++
			}
			counts[r.Meta.Source] = c
		}
		for _, r := range state.Sources {
			r.defaults()
			c := counts[r.Meta.ID]
			r.Meta.ProfileCount, r.Meta.WorkingCount, r.Meta.FailedCount = c[0], c[1], c[2]
			list.Subscriptions = append(list.Subscriptions, r.Meta)
		}
		list.cached = state.Workspace.Cache
		list.Session = SessionInfo{
			LastOK: list.Session.LastOK, Intent: list.Session.Intent,
			AutoConnect: state.Workspace.AutoConnect, RestoreLast: state.Workspace.RestoreLast,
			Theme: state.Workspace.Theme, Columns: state.Workspace.Columns,
		}
		return nil
	})
	if err == nil {
		if current, e := engine.Status(s.Dir, false); e == nil && current.Phase == "Connected" {
			list.Session.ActiveID = current.ID
		}
	}
	return
}

func failedStatus(s string) bool {
	switch s {
	case "Unreachable", "Timeout", "Authentication Failed", "DNS Failed", "TLS Error":
		return true
	default:
		return false
	}
}
func (s Store) Resolve(id string) (out profiles.Outbound, err error) {
	out, _, err = s.resolveBound(id)
	return
}

func (r record) binding(key []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("restore-v1\x00" + r.Meta.ID + "\x00"))
	_ = json.NewEncoder(mac).Encode(r.Out)
	return hex.EncodeToString(mac.Sum(nil))
}

func (s Store) resolveBound(id string) (out profiles.Outbound, binding string, err error) {
	err = s.transaction(false, func(state *snapshot) error {
		for _, r := range state.Records {
			if r.Meta.ID == id {
				if err := state.usable(r.Meta); err != nil {
					return err
				}
				if r.OC != nil || r.WG != nil || len(r.OVPN) > 0 {
					return ErrNative
				}
				out = r.Out
				binding = r.binding(state.Key)
				return out.Validate()
			}
		}
		return missing
	})
	return
}

func (s Store) Edit(id, action, value string) error {
	return s.transaction(true, func(state *snapshot) error {
		for i := range state.Records {
			r := &state.Records[i]
			if r.Meta.ID != id {
				continue
			}
			switch action {
			case "favorite":
				r.Meta.Favorite = !r.Meta.Favorite
			case "rename":
				if !domain.Name(value) {
					return domain.Fail(domain.Invalid, "Invalid profile label.")
				}
				r.Meta.Label = value
				r.Override = value
			case "tag":
				if !domain.Name(value) {
					return domain.Fail(domain.Invalid, "Choose a tag of 1 to 160 bytes.")
				}
				if i := slices.Index(r.Meta.Tags, value); i >= 0 {
					r.Meta.Tags = slices.Delete(r.Meta.Tags, i, i+1)
				} else if len(r.Meta.Tags) >= 64 {
					return domain.Fail(domain.Invalid, "A profile can have at most 64 tags.")
				} else {
					r.Meta.Tags = append(r.Meta.Tags, value)
				}
			case "group":
				if r.Meta.Source != "" {
					return domain.Fail(domain.Policy, "Subscription groups are managed by the source. Use tags for local organization.")
				}
				if !domain.Name(value) {
					return domain.Fail(domain.Invalid, "Choose a group of 1 to 160 bytes.")
				}
				r.Meta.Groups = []string{value}
			case "delete":
				state.Records = append(state.Records[:i], state.Records[i+1:]...)
				return nil
			default:
				return domain.Fail(domain.Invalid, "Unknown edit.")
			}
			r.Meta.Updated = time.Now().UTC()
			return nil
		}
		return missing
	})
}
func (s Store) Import(data []byte, dry bool) (d Diff, err error) {
	return s.ImportAs(data, dry, "auto", "")
}
func (s Store) ImportAs(data []byte, dry bool, format, group string) (d Diff, err error) {
	if group != "" && !domain.Name(group) {
		return d, domain.Fail(domain.Invalid, "Invalid group name.")
	}
	if native(format) {
		return s.importNative(data, dry, group, format)
	}
	nodes, e := profiles.ParseAs(data, format)
	if e != nil {
		return Diff{Invalid: 1, DryRun: dry}, e
	}
	d.DryRun = dry
	err = s.transaction(!dry, func(state *snapshot) error {
		return state.merge("", group, nodes, &d)
	})
	return
}

// Fingerprints exist only during reconciliation. Stable public IDs are random.
func (s *snapshot) merge(src, group string, nodes []profiles.Node, d *Diff) error {
	key := func(o profiles.Outbound) string {
		mac := hmac.New(sha256.New, s.Key)
		_ = json.NewEncoder(mac).Encode(o)
		return string(mac.Sum(nil))
	}
	now := time.Now().UTC()
	index := map[string]int{}
	seen := map[string]bool{}
	memberships := make(map[string][]string)
	keys := make([]string, len(nodes))
	for i, n := range nodes {
		k := key(n.Out)
		keys[i] = k
		items := memberships[k]
		if len(items) == 0 && group != "" {
			items = append(items, group)
		}
		for _, name := range n.Groups {
			if !slices.Contains(items, name) {
				items = append(items, name)
			}
		}
		if len(items) > 64 {
			return domain.Fail(domain.Invalid, "Too many groups for a profile.")
		}
		memberships[k] = items
	}
	for i, r := range s.Records {
		if r.Meta.Source == src {
			index[key(r.Out)] = i
		}
	}
	for j, n := range nodes {
		k := keys[j]
		n.Groups = memberships[k]
		if seen[k] {
			d.Duplicates++
			continue
		}
		seen[k] = true
		if i, ok := index[k]; ok {
			if src == "" {
				d.Duplicates++
				continue
			}
			r := &s.Records[i]
			if r.Override != "" {
				n.Label = r.Override
			}
			if r.Meta.Stale || r.Meta.Label != n.Label || !slices.Equal(r.Meta.Groups, n.Groups) {
				r.Meta.Groups = n.Groups
				r.Meta.Stale = false
				r.Meta.Label = n.Label
				r.Meta.Updated = now
				d.Updated++
			}
			continue
		}
		meta := domain.Profile{Groups: n.Groups, ID: rand.Text(), Source: src, Label: n.Label, Protocol: protocolName(n.Out), Transport: n.Out.Network(), TLS: n.Out.TLS != nil, Created: now, Updated: now}
		s.Records = append(s.Records, record{Meta: meta, Out: n.Out})
		d.Added++
	}
	if src != "" {
		for k, i := range index {
			if !seen[k] && !s.Records[i].Meta.Stale {
				s.Records[i].Meta.Stale = true
				s.Records[i].Meta.Updated = now
				d.Removed++
			}
		}
	}
	return nil
}
func (s Store) RemoveSubscription(id string) error {
	return s.transaction(true, func(state *snapshot) error {
		for i, item := range state.Sources {
			if item.Meta.ID != id {
				continue
			}
			state.Sources = append(state.Sources[:i], state.Sources[i+1:]...)
			kept := state.Records[:0]
			for _, r := range state.Records {
				if r.Meta.Source != id {
					kept = append(kept, r)
				}
			}
			state.Records = kept
			return nil
		}
		return missing
	})
}

func protocolName(out profiles.Outbound) string {
	switch out.Type {
	case "socks":
		return "socks" + out.Version
	case "http":
		if out.TLS != nil {
			return "https"
		}
	}
	return out.Type
}
