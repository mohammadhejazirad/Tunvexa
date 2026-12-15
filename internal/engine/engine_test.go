package engine

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"tunvexa/internal/profiles"
)

func TestPorts(t *testing.T) {
	for _, p := range []Ports{{SOCKS: 10, HTTP: 1080}, {SOCKS: 8080, HTTP: 8080}, {SOCKS: 1080, HTTP: 65536}} {
		if p.Validate() == nil {
			t.Fatal(p)
		}
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	s := Spec{Ports: Ports{SOCKS: l.Addr().(*net.TCPAddr).Port, HTTP: 10000}}
	if s.collision() == nil {
		t.Fatal("missed collision")
	}
}
func TestUntrusted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "core")
	if e := os.WriteFile(path, []byte("not an executable"), 0700); e != nil {
		t.Fatal(e)
	}
	if Verify(path) == nil {
		t.Fatal("executed untrusted file")
	}
}
func free(t *testing.T) int {
	t.Helper()
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}
func TestDataPlane(t *testing.T) {
	for _, variant := range []string{"shadowsocks", "ss2022", "socks4", "socks4a", "socks5", "http", "vmess", "vmess-ws", "vmess-grpc", "vmess-httpupgrade", "vless", "vless-ws", "vless-grpc", "vless-httpupgrade"} {
		t.Run(variant, func(t *testing.T) { transfer(t, variant) })
	}
}

func transfer(t *testing.T, variant string) {
	path := os.Getenv("TUNVEXA_TEST_CORE")
	if path == "" {
		t.Skip("Set TUNVEXA_TEST_CORE to the locked Linux amd64 executable")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	var hits atomic.Int32
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "HEAD" || r.URL.Path != "/ready" {
			http.Error(w, "bad request", 400)
			return
		}
		hits.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer target.Close()
	pool := x509.NewCertPool()
	pool.AddCert(target.Certificate())
	serverPort := free(t)
	pass := rand.Text()
	server, err := openLab(os.Getenv("TUNVEXA_TEST_SERVER"))
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	in := map[string]any{"type": "shadowsocks", "listen": "127.0.0.1", "listen_port": serverPort, "method": "aes-256-gcm", "password": pass}
	out := profiles.Outbound{Type: "shadowsocks", Server: "127.0.0.1", Port: uint16(serverPort), Method: "aes-256-gcm", Password: pass}
	switch variant {
	case "ss2022":
		key := make([]byte, 16)
		rand.Read(key)
		out.Method = "2022-blake3-aes-128-gcm"
		out.Password = base64.StdEncoding.EncodeToString(key)
		in["method"], in["password"] = out.Method, out.Password
	case "socks4", "socks4a":
		out.Type = "socks"
		out.Version = variant[5:]
		out.Method = ""
		out.Password = ""
		in = map[string]any{"type": "socks", "listen": out.Server, "listen_port": serverPort}
	case "socks5", "http":
		out.Type = variant
		out.Method = ""
		out.Username = "lab"
		if variant == "socks5" {
			out.Type = "socks"
			out.Version = "5"
		}
		in = map[string]any{"type": out.Type, "listen": out.Server, "listen_port": serverPort, "users": []any{map[string]string{"username": out.Username, "password": pass}}}
	case "vmess", "vmess-ws", "vmess-grpc", "vmess-httpupgrade", "vless", "vless-ws", "vless-grpc", "vless-httpupgrade":
		out.Method = ""
		out.Password = ""
		out.UUID = "00000000-0000-4000-8000-000000000001"
		out.Type = "vless"
		if strings.HasPrefix(variant, "vmess") {
			out.Type = "vmess"
			out.Security = "auto"
		}
		in = map[string]any{"type": out.Type, "listen": out.Server, "listen_port": serverPort, "users": []any{map[string]string{"uuid": out.UUID}}}
		if strings.HasSuffix(variant, "-httpupgrade") {
			out.Transport = &profiles.Transport{Type: "httpupgrade", Path: "/lab", Host: "example.com"}
			in["transport"] = out.Transport
		}
		if strings.HasSuffix(variant, "-grpc") {
			out.Transport = &profiles.Transport{Type: "grpc", Service: "lab"}
			in["transport"] = out.Transport
		}
		if strings.HasSuffix(variant, "-ws") {
			out.Transport = &profiles.Transport{Type: "ws", Path: "/lab"}
			in["transport"] = out.Transport
		}
	}
	cfg, err := peerConfig(in)
	if err != nil {
		t.Fatal(err)
	}
	labCtx, stop := context.WithCancel(ctx)
	defer stop()
	cmd := command(labCtx, server, "run")
	cmd.Stdin = bytes.NewReader(cfg)
	startLabServer(t, cmd)
	defer func() { stop(); _ = cmd.Wait() }()
	dir := t.TempDir()
	os.Chmod(dir, 0700)
	spec := Spec{Core: path, Dir: dir, ID: "lab", Ports: Ports{SOCKS: free(t), HTTP: free(t)}, Probe: target.URL + "/ready", roots: pool,
		Out: out}
	if e := spec.Check(ctx); e != nil {
		t.Fatal(e)
	}
	var states []string
	err = spec.Run(ctx, func(s State) {
		states = append(states, s.Phase)
		if s.Phase == "Connected" {
			if hits.Load() != 2 {
				t.Error("both listeners must reach TLS server")
			}
			if variant != "socks4" && variant != "socks4a" {
				if variant != "http" {
					t.Run("udp4", func(t *testing.T) { udpRoundTrip(t, spec.Ports.SOCKS, false) })
					t.Run("udp6", func(t *testing.T) { udpRoundTrip(t, spec.Ports.SOCKS, true) })
				}
				t.Run("ipv6-origin", func(t *testing.T) { ipv6Destination(t, ctx, spec) })
			}
			if variant == "shadowsocks" {
				time.Sleep(time.Second)
				live, e := Status(dir, false)
				if e != nil || live.Phase != "Connected" || live.Traffic == nil || live.Traffic.Upload <= 0 || live.Traffic.Download <= 0 {
					t.Error("missing live traffic", e, live)
				}
				bad := spec
				bad.roots = x509.NewCertPool()
				if bad.probe(ctx) == nil {
					t.Error("untrusted CA accepted")
				}
			}
			if variant != "socks4" {
				t.Run("remote-name", func(t *testing.T) { remoteDestination(t, ctx, spec) })
			}
			t.Run("duplex", func(t *testing.T) { duplex(t, ctx, spec) })
			if v, e := Status(dir, true); e != nil || v.Phase != "Disconnecting" {
				t.Error("disconnect failed", e)
				cancel()
			}
		}
	})
	t.Log(states)
	if err != nil || len(states) != 7 || states[4] != "Connected" || states[6] != "Disconnected" {
		t.Fatal(err)
	}
	if e := spec.collision(); e != nil {
		t.Fatal("listeners left open")
	}
	t.Run("reconnect", func(t *testing.T) { reopen(t, ctx, spec, "", stop) })
}

func TestCoreSchema(t *testing.T) {
	path := os.Getenv("TUNVEXA_TEST_CORE")
	if path == "" {
		t.Skip("locked core required")
	}
	const id = "00000000-0000-4000-8000-000000000001"
	for _, uri := range []string{"socks4a://127.0.0.1:1080", "socks5://127.0.0.1:1080", "https://127.0.0.1:443", "http://127.0.0.1:80", "vless://" + id + "@127.0.0.1:443?security=tls&type=ws", "vmess://" + base64.StdEncoding.EncodeToString([]byte(`{"v":"2","id":"`+id+`","add":"127.0.0.1","port":"443","net":"tcp"}`)), "trojan://synthetic@127.0.0.1:443", "hy2://synthetic@127.0.0.1:443", "anytls://synthetic@127.0.0.1:443", "tuic://" + id + ":synthetic@127.0.0.1:443"} {
		n, e := profiles.Parse([]byte(uri))
		if e != nil {
			t.Fatal(e)
		}
		s := Spec{Core: path, Out: n[0].Out, Ports: Ports{SOCKS: 10808, HTTP: 10809}}
		if e = s.Check(t.Context()); e != nil {
			t.Error(n[0].Out.Type, e)
		} else {
			t.Log(n[0].Out.Type, "schema accepted")
		}
	}
}
