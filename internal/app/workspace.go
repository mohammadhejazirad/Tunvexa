package app

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/ingest"
)

func endpointOf(r record) Endpoint {
	ep := Endpoint{ID: r.Meta.ID, Server: r.Out.Server, Port: r.Out.Port}
	if ep.Server == "" && r.WG != nil && len(r.WG.Peers) > 0 && r.WG.Peers[0].Endpoint.IsValid() {
		ep.Server = r.WG.Peers[0].Endpoint.Addr().String()
		ep.Port = r.WG.Peers[0].Endpoint.Port()
	}
	if ep.Server == "" && r.OC != nil {
		u, err := url.Parse(r.OC.Server)
		if err == nil {
			ep.Server = u.Hostname()
			if p := u.Port(); p != "" {
				n, _ := strconv.Atoi(p)
				ep.Port = uint16(n)
			}
		}
	}
	return ep
}

// ImportReport is safe to print. It does not include source text.
type ImportReport struct {
	Added, Duplicates, Invalid, Subscriptions, Ambiguous int
	Notes                                                []string
}

func (r ImportReport) Message() string {
	return fmt.Sprintf("Import summary: %d profiles stored, %d duplicates, %d invalid, %d subscriptions not fetched.", r.Added, r.Duplicates, r.Invalid, r.Subscriptions)
}

// ImportText stores valid profiles from a mixed file. Subscription URLs are
// counted and left unfetched. Invalid lines do not reject valid profiles.
func (s Store) ImportText(data []byte, dry bool, group string) (ImportReport, error) {
	scanned, err := ingest.Scan(data)
	defer clear(scanned.Body)
	report := ImportReport{Duplicates: scanned.Duplicates, Invalid: scanned.Invalid, Subscriptions: scanned.Subscriptions, Ambiguous: scanned.Ambiguous, Notes: scanned.Notes}
	if err != nil {
		return report, err
	}
	if scanned.Profiles == 0 {
		return report, nil
	}
	diff, err := s.ImportAs(scanned.Body, dry, scanned.Format, group)
	report.Added = diff.Added
	report.Duplicates += diff.Duplicates
	return report, err
}

// DeleteProfiles writes a redacted backup, then removes every profile.
// Subscriptions and their URLs stay in the vault.
func (s Store) DeleteProfiles(path string) (int, error) {
	if err := s.Backup(path, false); err != nil {
		return 0, err
	}
	var n int
	err := s.transaction(true, func(state *snapshot) error {
		n = len(state.Records)
		state.Records = nil
		state.Workspace.ActiveID = ""
		state.Workspace.LastOK = ""
		return nil
	})
	return n, err
}

// DeleteIDs removes the named profiles and leaves the others in place.
func (s Store) DeleteIDs(ids []string) error {
	if len(ids) == 0 || len(ids) > 10000 {
		return domain.Fail(domain.Invalid, "Select at least one profile.")
	}
	return s.transaction(true, func(state *snapshot) error {
		keep := state.Records[:0]
		found := map[string]bool{}
		for _, r := range state.Records {
			if slices.Contains(ids, r.Meta.ID) {
				found[r.Meta.ID] = true
				continue
			}
			keep = append(keep, r)
		}
		if len(found) != len(ids) {
			return missing
		}
		state.Records = keep
		if slices.Contains(ids, state.Workspace.ActiveID) {
			state.Workspace.ActiveID = ""
		}
		if slices.Contains(ids, state.Workspace.LastOK) {
			state.Workspace.LastOK = ""
		}
		return nil
	})
}

// ReleaseSubscription removes the source and keeps its profiles as local copies.
func (s Store) ReleaseSubscription(id string) error {
	return s.transaction(true, func(state *snapshot) error {
		for i, item := range state.Sources {
			if item.Meta.ID != id {
				continue
			}
			state.Sources = append(state.Sources[:i], state.Sources[i+1:]...)
			for j := range state.Records {
				if state.Records[j].Meta.Source == id {
					state.Records[j].Meta.Source = ""
					state.Records[j].Meta.Updated = time.Now().UTC()
				}
			}
			return nil
		}
		return missing
	})
}

func (s Store) SetSubscription(id string, disabled bool) error {
	return s.transaction(true, func(state *snapshot) error {
		for i := range state.Sources {
			if state.Sources[i].Meta.ID != id {
				continue
			}
			state.Sources[i].Meta.Disabled = disabled
			state.Sources[i].Meta.Updated = time.Now().UTC()
			return nil
		}
		return missing
	})
}

func (s Store) Address(id string) (string, error) {
	var addr string
	err := s.transaction(false, func(state *snapshot) error {
		for _, r := range state.Records {
			if r.Meta.ID != id {
				continue
			}
			ep := endpointOf(r)
			if ep.Server == "" || ep.Port == 0 {
				return domain.Fail(domain.Unsupported, "This profile has no stored server address.")
			}
			addr = fmt.Sprintf("%s:%d", ep.Server, ep.Port)
			return nil
		}
		return missing
	})
	return addr, err
}

func (s Store) RememberTest(id, status string, ms int) error {
	if !knownStatus(status) || status == "" || ms < 0 || ms > 600000 {
		return domain.Fail(domain.Invalid, "Invalid test result.")
	}
	return s.transaction(true, func(state *snapshot) error {
		for i := range state.Records {
			if state.Records[i].Meta.ID != id {
				continue
			}
			state.Records[i].Meta.TestStatus = status
			state.Records[i].Meta.LatencyMS = ms
			state.Records[i].Meta.Tested = time.Now().UTC()
			return nil
		}
		return missing
	})
}

func (s Store) RememberSuccess(id string) error {
	return s.transaction(true, func(state *snapshot) error {
		for _, r := range state.Records {
			if r.Meta.ID != id {
				continue
			}
			state.Workspace.ActiveID = id
			state.Workspace.LastOK = id
			return nil
		}
		return missing
	})
}

func (s Store) RememberEgress(summary string) error {
	if !domain.Text(summary) || len(summary) == 0 || len(summary) > 180 {
		return domain.Fail(domain.Invalid, "Invalid IP summary.")
	}
	return s.transaction(true, func(state *snapshot) error {
		state.Workspace.Egress = summary
		return nil
	})
}

func (s Store) SetPref(name, value string) error {
	return s.transaction(true, func(state *snapshot) error {
		switch name {
		case "auto-connect", "restore-last":
			on, ok := map[string]bool{"on": true, "off": false}[value]
			if !ok {
				return domain.Fail(domain.Invalid, "Use on or off.")
			}
			if name == "auto-connect" {
				state.Workspace.AutoConnect = on
			} else {
				state.Workspace.RestoreLast = on
			}
		case "theme":
			if value != "midnight" && value != "light" && value != "native" {
				return domain.Fail(domain.Invalid, "Use midnight, light or native.")
			}
			state.Workspace.Theme = value
		case "columns":
			if value != "compact" && value != "full" {
				return domain.Fail(domain.Invalid, "Use compact or full.")
			}
			state.Workspace.Columns = value
		default:
			return domain.Fail(domain.Invalid, "Unknown setting.")
		}
		return nil
	})
}
