package app

import (
	"encoding/json"
	"reflect"
	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
)

func (s Store) Backup(path string, encrypted bool) error {
	if encrypted {
		return storage.Backup(s.Dir, s.Pass, path)
	}
	return s.transaction(false, func(state *snapshot) error { return state.redactedBackup(path) })
}

// Only public metadata may enter an unencrypted backup. List also carries
// live UI data, including endpoint addresses, and must never be serialized here.
func (state *snapshot) redactedBackup(path string) error {
	report := struct {
		Version  int                   `json:"schema_version"`
		Redacted bool                  `json:"redacted"`
		Profiles []domain.Profile      `json:"profiles"`
		Sources  []domain.Subscription `json:"subscriptions"`
	}{1, true, []domain.Profile{}, []domain.Subscription{}}
	for _, r := range state.Records {
		report.Profiles = append(report.Profiles, r.Meta)
	}
	for _, src := range state.Sources {
		report.Sources = append(report.Sources, src.Meta)
	}
	data, e := json.MarshalIndent(report, "", "  ")
	if e != nil {
		return e
	}
	return storage.WriteNew(path, append(data, '\n'))
}
func (s Store) Restore(path string) error {
	return storage.Restore(s.Dir, s.Pass, path, func(data []byte) error {
		var state snapshot
		if e := json.Unmarshal(data, &state); e != nil || state.Schema != 1 || len(state.Key) != 32 {
			return domain.Fail(domain.Unsupported, "Unsupported backup schema.")
		}
		return validate(&state)
	})
}
func (s Store) Validate() error { return s.transaction(false, validate) }
func validate(state *snapshot) error {
	ids := map[string]bool{}
	sources := map[string]bool{"": true}
	malformed := domain.Fail(domain.Invalid, "Invalid snapshot metadata.")
	for _, item := range state.Sources {
		if sources[item.Meta.ID] || !domain.Text(item.Meta.Name) || !domain.Text(item.Meta.ID) || item.validate() != nil {
			return malformed
		}
		sources[item.Meta.ID] = true
	}
	for _, r := range state.Records {
		p := r.Meta
		if !validLabels(p.Groups) || !validLabels(p.Tags) || p.ID == "" || ids[p.ID] || !sources[p.Source] || !domain.Text(p.ID+p.Label+p.Transport+p.Protocol+r.Override+p.TestStatus) || !knownStatus(p.TestStatus) {
			return malformed
		}
		if r.OC != nil {
			if len(r.OVPN) > 0 || r.WG != nil || r.OC.Validate() != nil || p.Protocol != "anyconnect" || p.Transport != "tcp" || !p.TLS || p.Source != "" || !reflect.DeepEqual(r.Out, profiles.Outbound{}) {
				return malformed
			}
			ids[p.ID] = true
			continue
		}
		if len(r.OVPN) > 0 {
			item, e := localProfile(r.OVPN, "openvpn")
			if e != nil || p.Protocol != item.Meta.Protocol || p.Transport != item.Meta.Transport || !p.TLS || p.Source != "" || r.WG != nil || !reflect.DeepEqual(r.Out, profiles.Outbound{}) {
				return malformed
			}
			ids[p.ID] = true
			continue
		}
		if r.WG != nil {
			if p.Source != "" || p.Protocol != "wireguard" || p.Transport != "udp" || p.TLS || !reflect.DeepEqual(r.Out, profiles.Outbound{}) || r.WG.Validate() != nil {
				return malformed
			}
			ids[p.ID] = true
			continue
		}
		if p.Protocol != protocolName(r.Out) || p.Transport != r.Out.Network() || p.TLS != (r.Out.TLS != nil) {
			return malformed
		}
		if err := r.Out.Validate(); err != nil {
			return err
		}
		ids[p.ID] = true
	}
	return nil
}

func knownStatus(s string) bool {
	switch s {
	case "", "Available", "Connected", "Unreachable", "Timeout", "Authentication Failed", "DNS Failed", "TLS Error", "Unsupported", "Not Tested":
		return true
	default:
		return false
	}
}
