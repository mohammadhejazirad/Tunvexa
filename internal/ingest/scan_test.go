package ingest

import (
	"strings"
	"testing"
)

func TestMixedFile(t *testing.T) {
	const secret = "synthetic-private"
	body := strings.Join([]string{
		"\ufeff# comment",
		"socks5://user:" + secret + "@example.com:1000#Alpha",
		"",
		"socks5://user:" + secret + "@example.com:1000#Alpha",
		"this is not a profile",
		"https://updates.example/sub",
		"vless://not-a-uuid@example.com:443",
	}, "\n")
	got, err := Scan([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	defer clear(got.Body)
	if got.Profiles != 1 || got.Duplicates != 1 || got.Invalid != 2 || got.Subscriptions != 1 || got.Ambiguous != 1 {
		t.Fatalf("%+v", got)
	}
	if strings.Contains(strings.Join(got.Notes, " "), secret) || strings.Contains(strings.Join(got.Notes, " "), "updates.example") {
		t.Fatal("note leaked input")
	}
	if !strings.Contains(string(got.Body), secret) {
		t.Fatal("accepted profile missing")
	}
}

func TestFragmentIsNotAComment(t *testing.T) {
	got, err := Scan([]byte("socks5://user:synthetic-private@example.com:1000#edge node\n"))
	if err != nil || got.Profiles != 1 || got.Invalid != 0 {
		t.Fatal(err, got.Profiles, got.Invalid)
	}
}
