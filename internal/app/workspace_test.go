//go:build linux || darwin

package app

import (
	"os"
	"strings"
	"testing"
)

func TestWorkspaceRoundTrip(t *testing.T) {
	s := Store{t.TempDir(), []byte("synthetic passphrase")}
	if e := os.Chmod(s.Dir, 0700); e != nil {
		t.Fatal(e)
	}
	const secret = "synthetic-private"
	body := []byte("socks5://user:" + secret + "@example.com:1000#Alpha\nnot a link\nhttps://updates.example/sub\nsocks5://user:" + secret + "@example.com:1000#Alpha\n")
	report, err := s.ImportText(body, false, "Imported Servers")
	if err != nil || report.Added != 1 || report.Duplicates != 1 || report.Invalid != 1 || report.Subscriptions != 1 {
		t.Fatal(err, report)
	}
	if strings.Contains(report.Message(), secret) {
		t.Fatal("summary leaked a secret")
	}
	list, err := s.List()
	if err != nil || len(list.Profiles) != 1 || list.Profiles[0].Label == "" {
		t.Fatal(err, list.Profiles)
	}
	id := list.Profiles[0].ID
	addr, err := s.Address(id)
	if err != nil || addr != "example.com:1000" || strings.Contains(addr, secret) {
		t.Fatal(err, addr)
	}
	if e := s.RememberTest(id, "Available", 42); e != nil {
		t.Fatal(e)
	}
	if e := s.SetPref("auto-connect", "on"); e != nil || s.SetPref("restore-last", "on") != nil {
		t.Fatal(e)
	}
	if e := s.RememberSuccess(id); e != nil {
		t.Fatal(e)
	}
	if e := s.RememberEgress("DE Germany 203.0.113.8"); e != nil {
		t.Fatal(e)
	}
	list, err = s.List()
	if err != nil || list.Profiles[0].LatencyMS != 42 || !list.Session.AutoConnect || list.Session.LastOK != id || list.Session.Egress == "" {
		t.Fatal(err, list.Session, list.Profiles)
	}
	sorted, err := (Filter{Sort: "latency"}).Profiles(list.Profiles)
	if err != nil || sorted[0].ID != id {
		t.Fatal(err, sorted)
	}
	backup := s.Dir + "/redacted.json"
	n, err := s.DeleteProfiles(backup)
	if err != nil || n != 1 {
		t.Fatal(err, n)
	}
	b, err := os.ReadFile(backup)
	if err != nil || strings.Contains(string(b), secret) {
		t.Fatal("secret in redacted backup", err)
	}
	list, err = s.List()
	if err != nil || len(list.Profiles) != 0 || list.Session.LastOK != "" {
		t.Fatal(err, list)
	}
}
