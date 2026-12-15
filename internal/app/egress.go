package app

import (
	"context"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/ipdetect"
)

type egress struct {
	Profile     string
	ConnectedAt time.Time
	Ports       engine.Ports
	Report      ipdetect.Report
}

func (e *egress) valid(st engine.State, now time.Time) bool {
	return e != nil && st.Phase == "Connected" && st.Tunnel == "" && !st.Ports.Authenticated && st.ID != "" &&
		st.ID == e.Profile && !st.ConnectedAt.IsZero() && st.ConnectedAt.Equal(e.ConnectedAt) &&
		st.Ports == e.Ports && !e.Report.Checked.Before(e.ConnectedAt) &&
		!now.Before(e.Report.Checked) && now.Sub(e.Report.Checked) < 5*time.Minute &&
		(e.Report.IPv4 != "" || e.Report.IPv6 != "") && domain.Text(e.Report.Display(false))
}

func (l List) Egress(st engine.State, ascii bool) string {
	if !l.cached.valid(st, time.Now()) {
		return ""
	}
	return l.cached.Report.Display(ascii)
}

var changed = domain.Fail(domain.Connection, "Proxy session changed during the IP check. Retry on a verified session.")

// PublicIP is an explicit user operation. Never sample on connect or on poll.
func (s Store) PublicIP(ctx context.Context, refresh, ascii bool) (ipdetect.Report, error) {
	var empty ipdetect.Report
	st, err := engine.Status(s.Dir, false)
	if err != nil || st.Phase != "Connected" || st.Tunnel != "" || st.Ports.Authenticated {
		return empty, domain.Fail(domain.Connection, "IP checks require a verified proxy without local authentication. No direct request was sent.")
	}
	// Unlock the vault before sending any request.
	var cache *egress
	err = s.transaction(false, func(v *snapshot) error { cache = v.Workspace.Cache; return nil })
	if err != nil {
		return empty, err
	}
	same := func() bool {
		now, e := engine.Status(s.Dir, false)
		return e == nil && now.Phase == "Connected" && st.ID == now.ID && st.ConnectedAt.Equal(now.ConnectedAt) && st.Ports == now.Ports
	}
	if !same() {
		return empty, changed
	}
	if !refresh && cache.valid(st, time.Now()) {
		report := cache.Report
		report.Summary = report.Display(ascii)
		report.Cached = true
		return report, nil
	}
	check, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	report, checkErr := ipdetect.ThroughProxy(check, st.Ports.Host(), st.Ports.SOCKS)
	if !same() {
		return empty, changed
	}
	next := &egress{st.ID, st.ConnectedAt, st.Ports, report}
	err = s.transaction(true, func(v *snapshot) error {
		if !same() {
			return changed
		}
		if checkErr != nil {
			if old := v.Workspace.Cache; old != nil && old.Profile == st.ID && old.ConnectedAt.Equal(st.ConnectedAt) && !old.Report.Checked.After(report.Checked) {
				v.Workspace.Cache = nil
			}
			return nil
		}
		if !next.valid(st, time.Now()) {
			return changed
		}
		v.Workspace.Cache = next
		return nil
	})
	if err != nil {
		return empty, err
	}
	if checkErr != nil {
		return empty, checkErr
	}
	if !same() {
		return empty, changed
	}
	report.Summary = report.Display(ascii)
	return report, nil
}
