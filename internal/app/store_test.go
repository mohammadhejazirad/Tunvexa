//go:build linux || darwin

package app

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
	"tunvexa/internal/subscriptions"
)

func TestReconciliation(t *testing.T) {
	s := Store{t.TempDir(), []byte("synthetic passphrase")}
	os.Chmod(s.Dir, 0700)
	src := source{Meta: domain.Subscription{ID: "one", Name: "source"}, URL: "https://example.invalid/secret"}
	parse := func(data string) fetcher {
		return func(context.Context, string, string, string) (subscriptions.Snapshot, error) {
			nodes, e := profiles.Parse([]byte(data))
			return subscriptions.Snapshot{Nodes: nodes, ETag: "token"}, e
		}
	}
	const first = "socks5://u:secret@host:1000#a"
	const second = "socks5://u:changed@host:1000#b"
	diff, err := s.refresh(t.Context(), src, false, parse(first+"\n"+first+"\n"+second))
	if err != nil || diff.Added != 2 || diff.Duplicates != 1 {
		t.Fatal(err, diff)
	}
	list, e := s.List()
	if e != nil {
		t.Fatal(e)
	}
	data, _ := json.Marshal(list)
	if strings.Contains(string(data), "secret") || strings.Contains(string(data), "token") {
		t.Fatal("secret in public data")
	}
	a, b := list.Profiles[0].ID, list.Profiles[1].ID
	src.Meta = list.Subscriptions[0]
	if e = s.Edit(a, "favorite", ""); e != nil {
		t.Fatal(e)
	}
	if e = s.Edit(a, "rename", "custom"); e != nil {
		t.Fatal(e)
	}
	if _, err = s.refresh(t.Context(), src, false, parse("bad")); err == nil {
		t.Fatal("bad refresh")
	}
	if d, e := s.refresh(t.Context(), src, true, parse(first)); e != nil || d.Removed != 1 {
		t.Fatal(d, e)
	}
	if _, e = s.Resolve(b); e != nil {
		t.Fatal(e)
	}
	if _, err = s.refresh(t.Context(), src, false, parse(first+"2")); err != nil {
		t.Fatal(err)
	}
	if _, e = s.Resolve(b); e == nil {
		t.Fatal("stale profile usable")
	}
	if _, err = s.refresh(t.Context(), src, false, parse(second)); err == nil {
		t.Fatal("stale refresh overwrote data")
	}
	list, e = s.List()
	if e != nil || list.Profiles[0].ID != a || !list.Profiles[0].Favorite || list.Profiles[0].Label != "custom" {
		t.Fatal(e)
	}
	if err = s.RemoveSubscription(src.Meta.ID); err != nil {
		t.Fatal(err)
	}
	if _, e = s.Resolve(a); e == nil {
		t.Fatal("removed profile usable")
	}
}

func TestBackupAndRestore(t *testing.T) {
	base := t.TempDir()
	s := Store{base + "/source", []byte("synthetic passphrase")}
	_, e := s.Import([]byte("socks5://u:synthetic-private@host:1000#a"), false)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Backup(base+"/public", false); e != nil {
		t.Fatal(e)
	}
	if e = s.Backup(base+"/public", true); e == nil {
		t.Fatal("overwrote backup")
	}
	if e = s.Backup(base+"/encrypted", true); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"public", "encrypted"} {
		b, e := os.ReadFile(base + "/" + name)
		if e != nil || strings.Contains(string(b), "synthetic-private") {
			t.Fatal("secret in backup", e)
		}
	}
	dst := Store{base + "/dest", s.Pass}
	if e = dst.Restore(base + "/public"); e == nil {
		t.Fatal("redacted export accepted")
	}
	if e = dst.Restore(base + "/encrypted"); e != nil {
		t.Fatal(e)
	}
	if e = dst.Restore(base + "/encrypted"); e == nil {
		t.Fatal("restored over existing vault")
	}
	if e = dst.Validate(); e != nil {
		t.Fatal(e)
	}
	list, e := dst.List()
	if e != nil || len(list.Profiles) != 1 {
		t.Fatal("restore failed", e)
	}
	out, e := dst.Resolve(list.Profiles[0].ID)
	if e != nil || out.Password != "synthetic-private" {
		t.Fatal("credential lost", e)
	}
}

func TestTunnelApprovalScope(t *testing.T) {
	key := []byte("test-only workspace key")
	offer := strings.Repeat("a", 64)
	r := record{Meta: domain.Profile{ID: "source-one"}, Out: profiles.Outbound{Type: "trojan", Server: "edge.example", Port: 443, Password: "test", TLS: &profiles.TLS{Enabled: true}}}
	binding := r.binding(key)
	original := tunnelApproval(offer, binding)
	if len(original) != 64 || original == offer || original == binding || original != tunnelApproval(offer, binding) {
		t.Fatal("invalid approval")
	}
	if tunnelApproval("", binding) != "" || tunnelApproval(offer, "") != "" {
		t.Fatal("missing binding accepted")
	}
	changed := r
	changed.Out.Password = "rotated"
	clone := r
	clone.Meta.ID = "source-two"
	for _, next := range []string{
		tunnelApproval(strings.Repeat("b", 64), binding), tunnelApproval(offer, changed.binding(key)),
		tunnelApproval(offer, clone.binding(key)), tunnelApproval(offer, r.binding([]byte("another workspace"))),
	} {
		if original == next {
			t.Fatal("approval survived a network, profile or workspace change")
		}
	}
}
