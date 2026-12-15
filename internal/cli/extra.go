package cli

import (
	"context"
	"io"
	"os"
	"strings"
	"time"

	"tunvexa/internal/clipboard"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/ipdetect"
	"tunvexa/internal/migrate"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
)

func clipboardWrite(ctx context.Context, text string) error {
	return clipboard.Write(ctx, []byte(text))
}

func (o *options) importMixed(ctx context.Context) (any, error) {
	n := 0
	if o.has("stdin") {
		n++
	}
	if o.has("file") {
		n++
	}
	if o.has("clipboard") {
		n++
	}
	if n != 1 {
		return nil, invalid
	}
	if e := o.unlock(); e != nil {
		return nil, e
	}
	var b []byte
	var err error
	switch {
	case o.has("stdin"):
		b, err = io.ReadAll(io.LimitReader(os.Stdin, profiles.MaxBytes+1))
		if err == nil && len(b) > profiles.MaxBytes {
			err = invalid
		}
	case o.has("clipboard"):
		b, err = clipboard.Read(ctx)
	default:
		b, err = storage.ReadPrivate(o.flags["file"], profiles.MaxBytes)
	}
	defer clear(b)
	if err != nil {
		return nil, err
	}
	group := o.flags["group"]
	if group == "" {
		group = "Imported Servers"
	}
	report, err := o.Store.ImportText(b, o.has("dry-run"), group)
	if report.Added == 0 && report.Subscriptions == 0 && err != nil {
		return nil, err
	}
	if err != nil {
		return report, err
	}
	return report, nil
}

func (o *options) migrateFile() (any, error) {
	if !o.has("file") {
		return nil, invalid
	}
	if strings.HasSuffix(strings.ToLower(o.flags["file"]), ".db") {
		return nil, domain.Fail(domain.Unsupported, "SQLite v2rayN databases are not imported. Export guiNConfig.json and try again.")
	}
	b, err := storage.ReadPrivate(o.flags["file"], profiles.MaxBytes)
	if err != nil {
		return nil, err
	}
	defer clear(b)
	report, err := migrate.ParseGUI(b)
	defer clear(report.Body)
	if err != nil {
		return nil, err
	}
	if o.has("dry-run") || report.Profiles == 0 {
		report.Body = nil
		return report, nil
	}
	if e := o.unlock(); e != nil {
		return nil, e
	}
	diff, e := o.Store.ImportAs(report.Body, false, "uri", "Imported Servers")
	report.Body = nil
	return struct {
		migrate.Report
		Added int `json:"added"`
	}{report, diff.Added}, e
}

func (o *options) publicIP(ctx context.Context) (any, error) {
	st, err := engine.Status(o.Store.Dir, false)
	if err != nil || st.Phase != "Connected" {
		return nil, domain.Fail(domain.Connection, "Public IP checks require a connected loopback proxy. No direct request was sent.")
	}
	if st.Ports.Authenticated {
		return nil, domain.Fail(domain.Policy, "IP checks do not support an authenticated local proxy. No direct request was sent.")
	}
	if e := o.unlock(); e != nil {
		return nil, e
	}
	if !o.has("refresh") {
		list, e := o.Store.List()
		if e == nil && list.Session.Egress != "" {
			return map[string]string{"summary": list.Session.Egress, "source": "cache"}, nil
		}
	}
	check, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	report, _ := ipdetect.ThroughProxy(check, st.Ports.Host(), st.Ports.SOCKS)
	summary := report.Summary
	if report.CountryCode != "" {
		label := ipdetect.Label(report.CountryCode, report.Country, o.has("ascii"))
		summary = strings.TrimSpace(label + " " + report.IPv4 + " " + report.IPv6)
	}
	if domain.Text(summary) && summary != "" && len(summary) <= 180 {
		report.Summary = summary
		_ = o.Store.RememberEgress(summary)
	}
	return report, nil
}
