package cli

import (
	"context"
	"io"
	"os"
	"strings"

	"tunvexa/internal/clipboard"
	"tunvexa/internal/domain"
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
	if e := o.unlock(); e != nil {
		return nil, e
	}
	return o.Store.PublicIP(ctx, o.has("refresh"), o.has("ascii") || o.has("no-color") || os.Getenv("NO_COLOR") != "")
}
