package subscriptions

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Exercise destination policy before resolution. No corpus input is dialed.
func FuzzSubscriptionURL(f *testing.F) {
	for _, raw := range []string{
		"https://provider.invalid/sub?key=test", "https://user@provider.invalid/",
		"https://[::1]:443/", "https://127.0.0.1:8443/list", "https://169.254.169.254/",
		"https://[fd00::1]/private", "https://[::ffff:127.0.0.1]/", "file:///local",
	} {
		f.Add(raw)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		u, err := url.Parse(raw)
		if PublicURL(raw) {
			if err != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" ||
				len(raw) > 8192 || strings.ContainsAny(raw, " #\r\n") {
				t.Fatal("unsafe public URL")
			}
			if ip, e := netip.ParseAddr(u.Hostname()); e == nil && !PublicAddress(ip) {
				t.Fatal("nonpublic literal accepted")
			}
		}
		if err != nil {
			return
		}
		pin := u.Hostname()
		if pin == "" || (Policy{PrivateIP: pin}).Validate(raw) != nil {
			return
		}
		ip, err := netip.ParseAddr(pin)
		if err != nil || !ip.IsPrivate() && !ip.IsLoopback() || ip.Is4In6() || ip.Zone() != "" ||
			(Policy{PrivateIP: pin, SOCKS: 10808}).Validate(raw) == nil || PublicURL(raw) {
			t.Fatal("private subscription escaped its direct-only exception")
		}
	})
}

func TestPolicy(t *testing.T) {
	for _, tc := range []struct {
		p   Policy
		raw string
	}{
		{Policy{SOCKS: 80}, "https://example.invalid/"},
		{Policy{Timeout: 3 * time.Minute}, "https://example.invalid/"},
		{Policy{PrivateIP: "127.0.0.1"}, "https://localhost/"},
		{Policy{PrivateIP: "127.0.0.1", SOCKS: 1080}, "https://127.0.0.1/"},
		{Policy{PrivateIP: "169.254.169.254"}, "https://169.254.169.254/"},
		{Policy{PrivateIP: "168.63.129.16"}, "https://168.63.129.16/"},
		{Policy{PrivateIP: "100.100.100.200"}, "https://100.100.100.200/"},
		{Policy{PrivateIP: "fc00::1"}, "https://[fc00::2]/"},
		{Policy{}, "https://host:99999/"},
		{Policy{}, "https://host:0/"},
		{Policy{}, "https://host:/"},
	} {
		if tc.p.Validate(tc.raw) == nil {
			t.Errorf("accepted %q", tc.raw)
		}
	}
	for _, ip := range []string{"127.0.0.1", "::1", "10.0.0.1", "fc00::1"} {
		if e := (Policy{PrivateIP: ip}).Validate("https://" + net.JoinHostPort(ip, "443")); e != nil {
			t.Fatal(e)
		}
	}
}

func TestRetryAndCancel(t *testing.T) {
	var count atomic.Int32
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := count.Add(1)
		switch r.URL.Path {
		case "/busy":
			w.Header().Set("Retry-After", "600")
		case "/cancel":
			cancel()
		case "/retry":
			if n == 3 {
				io.WriteString(w, "socks5://example.invalid:1080")
				return
			}
		}
		w.WriteHeader(503)
	}))
	defer srv.Close()
	tr := srv.Client().Transport
	if _, e := fetch(t.Context(), tr, srv.URL+"/retry", "", ""); e != nil || count.Load() != 3 {
		t.Fatal(e, count.Load())
	}
	count.Store(0)
	if _, e := fetch(t.Context(), tr, srv.URL+"/busy", "", ""); e != failed || count.Load() != 1 {
		t.Fatal(e, count.Load())
	}
	count.Store(0)
	if _, e := fetch(ctx, tr, srv.URL+"/cancel", "", ""); !errors.Is(e, context.Canceled) || count.Load() != 1 {
		t.Fatal(e, count.Load())
	}
	if _, e := (Policy{PrivateIP: "127.0.0.1"}).Fetch(t.Context(), srv.URL+"/private-token", "", ""); e != failed {
		t.Fatal("untrusted certificate accepted", e)
	}
}

// A loopback-only SOCKS endpoint terminates TLS itself. Verify the destination
// bytes without sending a single packet to the address returned by the fixture.
func TestPinnedSOCKSHTTPS(t *testing.T) {
	for _, rebind := range []bool{false, true} {
		t.Run(fmt.Sprint(rebind), func(t *testing.T) {
			cert := httptest.NewTLSServer(nil)
			defer cert.Close()
			l, e := net.Listen("tcp4", "127.0.0.1:0")
			if e != nil {
				t.Fatal(e)
			}
			defer l.Close()
			peer := make(chan error, 1)
			go func() { peer <- serveTLSOverSOCKS(l, cert.TLS, rebind) }()
			var calls atomic.Int32
			lookup := func(_ context.Context, _, host string) ([]netip.Addr, error) {
				if host != "example.com" {
					return nil, failed
				}
				result := []netip.Addr{netip.MustParseAddr("1.1.1.1")}
				if calls.Add(1) > 1 {
					result = append(result, netip.MustParseAddr("127.0.0.1"))
				}
				return result, nil
			}
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			p := Policy{SOCKS: l.Addr().(*net.TCPAddr).Port}
			tr, e := p.transport(ctx, lookup)
			if e != nil {
				t.Fatal(e)
			}
			tr.TLSClientConfig.RootCAs = x509.NewCertPool()
			tr.TLSClientConfig.RootCAs.AddCert(cert.Certificate())
			snap, e := fetch(ctx, tr, "https://example.com/feed?token=hidden", "", "")
			l.Close()
			if err := <-peer; err != nil {
				t.Fatal(err)
			}
			if rebind {
				if e != blocked || calls.Load() != 2 {
					t.Fatal("redirect rebind", calls.Load(), e)
				}
			} else if e != nil || len(snap.Nodes) != 1 || calls.Load() != 1 {
				t.Fatal("pinned proxy", e, calls.Load())
			}
			_, e = fetch(ctx, tr, "https://example.com/feed", "", "")
			if e != blocked {
				t.Fatal(e)
			}
		})
	}
}

func serveTLSOverSOCKS(l net.Listener, cfg *tls.Config, redirect bool) error {
	c, e := l.Accept()
	if e != nil {
		return e
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	read := func(want string) error {
		buf := make([]byte, len(want))
		if _, e := io.ReadFull(c, buf); e != nil {
			return e
		}
		if string(buf) != want {
			return errors.New("unexpected SOCKS destination or method")
		}
		return nil
	}
	if e = read("\x05\x01\x00"); e != nil {
		return e
	}
	if _, e = c.Write([]byte{5, 0}); e != nil {
		return e
	}
	if e = read("\x05\x01\x00\x01\x01\x01\x01\x01\x01\xbb"); e != nil {
		return e
	}
	if _, e = c.Write([]byte{5, 0, 0, 1, 127, 0, 0, 1, 1, 1}); e != nil {
		return e
	}
	tlsConn := tls.Server(c, cfg)
	defer tlsConn.Close()
	req, e := http.ReadRequest(bufio.NewReader(tlsConn))
	if e != nil {
		return e
	}
	defer req.Body.Close()
	if req.Host != "example.com" || tlsConn.ConnectionState().ServerName != "example.com" || !strings.HasPrefix(req.RequestURI, "/feed?") {
		return errors.New("wrong HTTPS origin")
	}
	if redirect {
		_, e = io.WriteString(tlsConn, "HTTP/1.1 302 Found\r\nLocation: /next\r\nContent-Length: 0\r\n\r\n")
	} else {
		_, e = io.WriteString(tlsConn, "HTTP/1.1 200 OK\r\nConnection: close\r\n\r\nsocks5://example.invalid:1080")
	}
	return e
}
