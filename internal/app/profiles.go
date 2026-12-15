package app

import (
	"cmp"
	"crypto/rand"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
)

type Filter struct {
	Query, Group, Tag, Sort string
	Favorites               bool
}

// Profiles returns a new slice so sorting cannot change a dashboard selection
// in the underlying workspace list.
func (f Filter) Profiles(all []domain.Profile) ([]domain.Profile, error) {
	result := make([]domain.Profile, 0, len(all))
	q := strings.ToLower(f.Query)
	for _, p := range all {
		if f.Favorites && !p.Favorite || f.Group != "" && !slices.Contains(p.Groups, f.Group) || f.Tag != "" && !slices.Contains(p.Tags, f.Tag) {
			continue
		}
		if q != "" {
			words := p.Label + " " + p.Protocol + " " + p.Transport + " " + strings.Join(p.Groups, " ") + " " + strings.Join(p.Tags, " ")
			if !strings.Contains(strings.ToLower(words), q) {
				continue
			}
		}
		result = append(result, p)
	}
	switch f.Sort {
	case "":
	case "label", "protocol", "updated", "latency":
		slices.SortStableFunc(result, func(a, b domain.Profile) int {
			switch f.Sort {
			case "updated":
				return b.Updated.Compare(a.Updated)
			case "latency":
				ak, bk := tested(a), tested(b)
				if ak != bk {
					if ak {
						return -1
					}
					return 1
				}
				if ak && a.LatencyMS != b.LatencyMS {
					return cmp.Compare(a.LatencyMS, b.LatencyMS)
				}
			case "protocol":
				if c := cmp.Compare(a.Protocol, b.Protocol); c != 0 {
					return c
				}
			}
			return cmp.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label))
		})
	default:
		return nil, domain.Fail(domain.Invalid, "Sort by label, protocol, updated or latency.")
	}
	return result, nil
}

func tested(p domain.Profile) bool {
	return p.TestStatus != "" && p.TestStatus != "Not Tested"
}

func (s *snapshot) usable(p domain.Profile) error {
	if p.Stale {
		return domain.Fail(domain.Policy, "Profile was removed by its subscription. Select another profile.")
	}
	if p.Source == "" {
		return nil
	}
	for _, src := range s.Sources {
		if src.Meta.ID == p.Source {
			if expired(src.Meta, time.Now()) {
				return domain.Fail(domain.Policy, "Subscription expired. Refresh the source or choose another profile.")
			}
			return nil
		}
	}
	return missing
}

func (s Store) Clone(id, label string) (domain.Profile, error) {
	if !domain.Name(label) {
		return domain.Profile{}, domain.Fail(domain.Invalid, "Invalid profile label.")
	}
	var copy domain.Profile
	err := s.transaction(true, func(st *snapshot) error {
		for _, r := range st.Records {
			if r.Meta.ID != id {
				continue
			}
			if e := st.usable(r.Meta); e != nil {
				return e
			}
			copy = r.Meta
			copy.ID, copy.Source, copy.Label = rand.Text(), "", label
			copy.Created = time.Now().UTC()
			copy.Updated = copy.Created
			copy.Favorite = false
			st.Records = append(st.Records, record{Meta: copy, Out: r.Out, WG: r.WG, OVPN: r.OVPN, OC: r.OC})
			return nil
		}
		return missing
	})
	return copy, err
}

func (s Store) Replace(id string, data []byte, format string) error {
	if native(format) {
		return s.replaceNative(id, data, format)
	}
	nodes, e := profiles.ParseAs(data, format)
	if e != nil {
		return e
	}
	if len(nodes) != 1 {
		return domain.Fail(domain.Invalid, "Provide exactly one replacement profile.")
	}
	n := nodes[0]
	return s.transaction(true, func(st *snapshot) error {
		for i := range st.Records {
			r := &st.Records[i]
			if r.Meta.ID != id {
				continue
			}
			if r.Meta.Source != "" {
				return domain.Fail(domain.Policy, "Subscription profiles are managed by the source. Clone to edit a local copy.")
			}
			r.OC = nil
			r.WG = nil
			r.OVPN = nil
			r.Out = n.Out
			r.Meta.Protocol = protocolName(r.Out)
			r.Meta.Transport = r.Out.Network()
			r.Meta.TLS = r.Out.TLS != nil
			r.Meta.Updated = time.Now().UTC()
			return nil
		}
		return missing
	})
}

func (s Store) Export(id, path string, encrypted bool) error {
	return s.transaction(false, func(st *snapshot) error {
		for _, r := range st.Records {
			if r.Meta.ID != id {
				continue
			}
			if !encrypted {
				data, e := json.MarshalIndent(struct {
					Version  int            `json:"schema_version"`
					Redacted bool           `json:"redacted"`
					Profile  domain.Profile `json:"profile"`
				}{1, true, r.Meta}, "", "  ")
				if e != nil {
					return e
				}
				return storage.WriteNew(path, append(data, '\n'))
			}
			if e := st.usable(r.Meta); e != nil {
				return e
			}
			// A standalone export contains no subscription URL, vault HMAC key or
			// credentials for any other record.
			r.Meta.Source = ""
			key := make([]byte, 32)
			rand.Read(key)
			defer clear(key)
			data, e := json.Marshal(snapshot{Schema: 1, Key: key, Records: []record{r}})
			if e != nil {
				return e
			}
			defer clear(data)
			return storage.WriteEncrypted(path, s.Pass, data)
		}
		return missing
	})
}

func validLabels(set []string) bool {
	if len(set) > 64 {
		return false
	}
	for i, item := range set {
		if !domain.Name(item) || slices.Contains(set[:i], item) {
			return false
		}
	}
	return true
}
