//go:build linux || darwin

package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"tunvexa/internal/domain"
)

const grouped = `proxies:
  - name: West
    type: socks5
    server: one.invalid
    username: user
    password: private-value
    port: 1080
  - name: East
    type: http
    server: two.invalid
    port: 8080
proxy-groups:
  - name: Work
    type: select
    proxies:
      - West
      - East
`

func TestManagement(t *testing.T) {
	base := t.TempDir()
	s := Store{filepath.Join(base, "data"), []byte("synthetic passphrase")}
	d, err := s.ImportAs([]byte(grouped), false, "clash", "Sites")
	if err != nil || d.Added != 2 {
		t.Fatal(d, err)
	}
	l, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	west := l.Profiles[0].ID
	if len(l.Profiles[0].Groups) != 2 {
		t.Fatal(l)
	}
	for _, k := range []string{"favorite", "tag"} {
		if err = s.Edit(west, k, "Home"); err != nil {
			t.Fatal(err)
		}
	}
	clone, err := s.Clone(west, "Copy")
	if err != nil || clone.Favorite || clone.ID == west || clone.Source != "" {
		t.Fatal(err, clone)
	}
	if err = s.Edit(clone.ID, "group", "Archive"); err != nil {
		t.Fatal(err)
	}
	if err = s.Edit(clone.ID, "tag", "Home"); err != nil {
		t.Fatal(err)
	}
	if err = s.Replace(clone.ID, []byte(grouped), "clash"); err == nil {
		t.Fatal("multi-row edit")
	}
	if err = s.Replace(clone.ID, []byte("https://three.invalid:443"), "uri"); err != nil {
		t.Fatal(err)
	}
	l, err = s.List()
	if err != nil || len(l.Profiles) != 3 || !l.Profiles[2].TLS || l.Profiles[2].Protocol != "https" || l.Profiles[2].Label != "Copy" {
		t.Fatal(err, l)
	}
	filtered, err := (Filter{Favorites: true, Tag: "Home", Group: "Work", Query: "sites", Sort: "label"}).Profiles(l.Profiles)
	if err != nil || len(filtered) != 1 || filtered[0].ID != west {
		t.Fatal(err, filtered)
	}
	for _, sort := range []string{"protocol", "label", "updated"} {
		rows, e := (Filter{Sort: sort}).Profiles(l.Profiles)
		if e != nil || len(rows) != 3 || rows[0].ID == west || l.Profiles[0].ID != west {
			t.Fatal(sort, e, rows)
		}
	}
	if _, e := (Filter{Sort: "invalid"}).Profiles(l.Profiles); e == nil {
		t.Fatal("bad order")
	}
	if err = s.Validate(); err != nil {
		t.Fatal(err)
	}
	for i, encrypted := range []bool{false, true} {
		dest := filepath.Join(base, []string{"metadata", "encrypted"}[i])
		if err = s.Export(west, dest, encrypted); err != nil {
			t.Fatal(err)
		}
		b, e := os.ReadFile(dest)
		if e != nil || strings.Contains(string(b), "private-value") || strings.Contains(string(b), "one.invalid") {
			t.Fatal("unsafe export", e)
		}
		if encrypted {
			other := Store{filepath.Join(base, "restore"), s.Pass}
			if e = other.Restore(dest); e != nil {
				t.Fatal(e)
			}
			list, e := other.List()
			if e != nil || len(list.Profiles) != 1 || len(list.Subscriptions) != 0 {
				t.Fatal("extra records", e)
			}
			out, e := other.Resolve(west)
			if e != nil || out.Password != "private-value" {
				t.Fatal("missing credential", e)
			}
		}
	}
}

func TestFilter(t *testing.T) {
	catalog := []domain.Profile{{Label: "Zulu", Protocol: "http", Tags: []string{"Blue"}}, {Label: "Alpha", Protocol: "http", Groups: []string{"Team"}}}
	for _, f := range []Filter{{Query: "alpha"}, {Group: "Team"}, {Tag: "Blue"}} {
		if got, e := f.Profiles(catalog); e != nil || len(got) != 1 {
			t.Fatal(e, got)
		}
	}
	rows, e := (Filter{Sort: "protocol"}).Profiles(catalog)
	if e != nil || rows[0].Label != "Alpha" {
		t.Fatal(e, rows)
	}
}
