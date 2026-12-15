package ingest

import (
	"encoding/base64"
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

func TestSubscriptionClassification(t *testing.T) {
	for _, s := range []string{"https://localhost/sub", "https://[::ffff:127.0.0.1]/sub", "https://127.0.0.1:80", "https://10.2.3.4/sub", "https://host:65536", "https://host:/", "https://host/%ZZ", "https://host/a b", "https://host/#bad", "https://foo.localhost/sub", "https://169.254.169.254/", "https://host/" + strings.Repeat("a", 8192)} {
		if _, e := Scan([]byte(s)); e == nil {
			t.Fatal("accepted invalid subscription candidate")
		}
	}
	r, e := Scan([]byte("https://updates.example/u@domain?token=a@b\nhttps://u:pw@edge.example:443\nhttps://localhost.example/sub"))
	if e != nil || r.Profiles != 1 || r.Subscriptions != 2 || r.Invalid != 0 {
		t.Fatal("userinfo classification", e)
	}
	if _, e = Scan([]byte(strings.Repeat("not-uri\n", 10000) + "http://host:80")); e == nil {
		t.Fatal("record budget ignored")
	}
}

func TestMixedEncodings(t *testing.T) {
	for _, b := range [][]byte{nil, {0xff}, []byte("bad"), make([]byte, 5000001)} {
		if _, e := Scan(b); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
	s := "http://example.org:8080"
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		encoded := enc.EncodeToString([]byte(s))
		r, e := Scan([]byte(encoded))
		if e != nil || r.Profiles != 1 {
			t.Fatal("base64", e)
		}
		r, e = Scan([]byte(s + "\n" + encoded + "\nnot:a:uri\nftp://host/"))
		if e != nil || r.Profiles != 1 || r.Invalid != 2 || r.Duplicates != 1 {
			t.Fatal("mixed", e)
		}
	}
}
