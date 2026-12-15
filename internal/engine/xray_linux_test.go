package engine

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"tunvexa/internal/profiles"
)

func TestXHTTP(t *testing.T) {
	if os.Getenv("TUNVEXA_XRAY_LAB") != "1" {
		t.Skip("make xray builds the pinned optional binary")
	}
	const id = "00000000-0000-4000-8000-000000000001"
	payload := make([]byte, 32768)
	rand.Read(payload)
	var hits atomic.Int32
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method == "GET" {
			_, _ = w.Write(payload)
		}
	}))
	defer origin.Close()
	pool := x509.NewCertPool()
	pool.AddCert(origin.Certificate())
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: origin.Certificate().Raw})
	key, e := x509.MarshalPKCS8PrivateKey(origin.TLS.Certificates[0].PrivateKey)
	if e != nil {
		t.Fatal(e)
	}
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if e = os.WriteFile(ca, cert, 0600); e != nil {
		t.Fatal(e)
	}
	lines := func(b []byte) []string { return strings.Split(strings.TrimSpace(string(b)), "\n") }
	pair := map[string]any{"certificate": lines(cert), "key": lines(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}))}
	port, releasePeer := reserveLabPort(t)
	uri := fmt.Sprintf("vless://%s@127.0.0.1:%d?encryption=none&security=tls&sni=example.com&alpn=h2&type=xhttp&mode=packet-up&host=example.com&path=%%2Flab", id, port)
	entries, e := profiles.Parse([]byte(uri))
	if e != nil {
		t.Fatal(e)
	}
	base := Spec{Core: os.Getenv("TUNVEXA_TEST_CORE"), Probe: origin.URL, roots: pool, Out: entries[0].Out}
	f, e := base.openWorker()
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	stream := map[string]any{"network": "xhttp", "security": "tls", "tlsSettings": map[string]any{"certificates": []any{pair}, "alpn": []string{"h2"}}, "xhttpSettings": map[string]string{"mode": "packet-up", "host": "example.com", "path": "/lab"}}
	inbound := map[string]any{"listen": "127.0.0.1", "port": port, "protocol": "vless", "settings": map[string]any{"clients": []any{map[string]string{"id": id}}, "decryption": "none"}, "streamSettings": stream}
	// Limit the server to the test origin and its ephemeral port.
	rules := []any{map[string]any{"action": "allow", "network": "tcp", "ip": []string{"127.0.0.1/32"}, "port": origin.Listener.Addr().(*net.TCPAddr).Port}, map[string]string{"action": "block"}}
	cfg, e := json.Marshal(map[string]any{"inbounds": []any{inbound}, "outbounds": []any{map[string]any{"protocol": "freedom", "settings": map[string]any{"finalRules": rules}}}})
	if e != nil {
		t.Fatal(e)
	}
	server := base.worker(ctx, f, "run")
	server.Stdin = bytes.NewReader(cfg)
	releasePeer()
	if e = server.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { cancel(); _ = server.Wait() }()
	waitListening := func(t *testing.T, port int) {
		t.Helper()
		for until := time.Now().Add(3 * time.Second); time.Now().Before(until); {
			c, e := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 200*time.Millisecond)
			if e == nil {
				c.Close()
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatal("listener did not start")
	}
	waitListening(t, port)
	for _, tc := range []string{"separate", "mixed-auth", "wrong-id", "untrusted-ca", "reconnect"} {
		t.Run(tc, func(t *testing.T) {
			attempt, stop := context.WithTimeout(ctx, 7*time.Second)
			defer stop()
			s := base
			ports, releaseLocal := reserveLabListeners(t)
			s.Ports = ports
			if tc == "wrong-id" {
				s.Out.UUID = "00000000-0000-4000-8000-000000000002"
			}
			if tc == "mixed-auth" {
				s.Ports.Mixed = true
				s.Ports.HTTP = s.Ports.SOCKS
				s.Auth = &profiles.LocalAuth{Username: "lab", Password: rand.Text()}
				s.Ports.Authenticated = true
			}
			if e := s.Check(attempt); e != nil {
				t.Fatal(e)
			}
			cfg, e := s.config()
			if e != nil {
				t.Fatal(e)
			}
			child := s.worker(attempt, f, "run")
			child.Stdin = bytes.NewReader(cfg)
			// This test process alone adds a trust anchor. Production inherits no SSL variables.
			if tc != "untrusted-ca" {
				child.Env = append(child.Env, "SSL_CERT_FILE="+ca)
			}
			releaseLocal()
			if e = child.Start(); e != nil {
				t.Fatal(e)
			}
			defer func() {
				stop()
				_ = child.Wait()
				if s.collision() != nil {
					t.Error("listeners remained open")
				}
			}()
			waitListening(t, s.Ports.SOCKS)
			before := hits.Load()
			e = s.probe(attempt)
			if tc == "wrong-id" || tc == "untrusted-ca" {
				if e == nil || hits.Load() != before || attempt.Err() != nil {
					t.Fatal("authentication failure not proven", e, attempt.Err())
				}
				return
			}
			if e != nil || hits.Load() != before+2 {
				t.Fatal("dual verification failed", e)
			}
			socks, h := s.Ports.URLs()
			for _, address := range []string{socks, h} {
				u, _ := url.Parse(address)
				if s.Auth != nil {
					u.User = url.UserPassword(s.Auth.Username, s.Auth.Password)
				}
				tr := &http.Transport{DisableKeepAlives: true, Proxy: http.ProxyURL(u), TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}
				req, _ := http.NewRequestWithContext(attempt, "GET", origin.URL, nil)
				res, err := tr.RoundTrip(req)
				if err != nil {
					t.Fatal(err)
				}
				got, err := io.ReadAll(io.LimitReader(res.Body, int64(len(payload)+1)))
				res.Body.Close()
				if err != nil || !bytes.Equal(got, payload) {
					t.Fatal("payload mismatch")
				}
				if s.Auth != nil {
					u.User = nil
					if res, err = tr.RoundTrip(req.Clone(attempt)); err == nil {
						res.Body.Close()
						t.Fatal("unauthenticated client accepted")
					}
				}
			}
		})
	}
}
