package subscriptions

import (
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestDestination(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "::1", "10.0.0.1", "172.16.0.1", "192.168.1.1", "100.100.100.200", "169.254.169.254", "::ffff:127.0.0.1", "fc00::1", "fe80::1", "64:ff9b::a00:1", "192.0.2.1", "0.1.2.3", "2002::1", "168.63.129.16"} {
		if PublicAddress(netip.MustParseAddr(s)) {
			t.Fatal(s)
		}
	}
	if !PublicAddress(netip.MustParseAddr("2606:4700:4700::1111")) || !PublicAddress(netip.MustParseAddr("1.1.1.1")) {
		t.Fatal("public address rejected")
	}
	for _, s := range []string{"file:///secret", "http://host/secret", "https://u:secret@host/path", "https://127.0.0.1/secret", "https://[::1]/secret", "https://169.254.169.254/secret"} {
		_, e := Fetch(t.Context(), s, "", "")
		if e != blocked || strings.Contains(e.Error(), "secret") {
			t.Fatalf("unexpected error %v", e)
		}
	}
}
func TestHTTPS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == "known" {
			w.WriteHeader(304)
			return
		}
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/ok", http.StatusFound)
			return
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
			return
		case "/wrong":
			http.Redirect(w, r, "https://other.invalid/", http.StatusFound)
			return
		case "/failed":
			w.WriteHeader(500)
			return
		case "/bad":
			w.Header().Set("Content-Encoding", "gzip")
			w.Write([]byte("bad"))
			return
		case "/invalid":
			w.Write([]byte("garbage"))
			return
		case "/large":
			w.Write([]byte(strings.Repeat("x", 5_000_001)))
			return
		}
		w.Header().Set("ETag", "known")
		w.Header().Set("Subscription-Userinfo", "upload=0; download=4; total=100; expire=1; bad=x")
		w.Header().Set("Content-Encoding", "gzip")
		z := gzip.NewWriter(w)
		defer z.Close()
		if r.URL.Path == "/bomb" {
			z.Write([]byte(strings.Repeat("x", 5_000_001)))
			return
		}
		z.Write([]byte("socks5://example.com:1080"))
	}))
	defer server.Close()
	tr := server.Client().Transport
	s, e := fetch(t.Context(), tr, server.URL+"/redirect?secret", "", "")
	if e != nil || len(s.Nodes) != 1 || *s.Quota.Upload != 0 || *s.Quota.Total != 100 || *s.Quota.Expire != 1 || *s.Quota.Download != 4 {
		t.Fatal(e)
	}
	s, e = fetch(t.Context(), tr, server.URL, s.ETag, "last")
	if e != nil || !s.Unchanged {
		t.Fatal(e)
	}
	for _, path := range []string{"loop", "wrong", "failed", "invalid", "bad", "bomb", "large"} {
		if _, e := fetch(t.Context(), tr, server.URL+"/"+path+"?secret", "", ""); e == nil || strings.Contains(e.Error(), "secret") {
			t.Fatal(path, e)
		}
	}
}

func fetch(ctx context.Context, tr http.RoundTripper, raw, etag, modified string) (Snapshot, error) {
	return fetchAs(ctx, tr, raw, etag, modified, "auto")
}
