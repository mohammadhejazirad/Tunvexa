package engine

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tunvexa/internal/profiles"
)

// Only the isolated test child trusts the test CA. The normal launcher
// deliberately does not inherit SSL_CERT_FILE from the calling environment.
func TestTLSLab(t *testing.T) {
	corePath := os.Getenv("TUNVEXA_TEST_CORE")
	if corePath == "" {
		t.Skip("locked core required")
	}
	var requests atomic.Int32
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer origin.Close()
	roots := x509.NewCertPool()
	roots.AddCert(origin.Certificate())
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: origin.Certificate().Raw})
	key, e := x509.MarshalPKCS8PrivateKey(origin.TLS.Certificates[0].PrivateKey)
	if e != nil {
		t.Fatal(e)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})
	ca := filepath.Join(t.TempDir(), "lab.pem")
	if e = os.WriteFile(ca, cert, 0600); e != nil {
		t.Fatal(e)
	}
	handshake := httptest.NewUnstartedServer(http.NotFoundHandler())
	handshake.EnableHTTP2 = true
	handshake.StartTLS()
	defer handshake.Close()
	for _, scheme := range []string{
		"vless-tls", "vless-tls-ws", "vless-tls-grpc", "vless-tls-httpupgrade",
		"vless-vision", "vless-reality", "vless-reality-vision",
		"vmess-tls", "vmess-tls-ws", "vmess-tls-grpc", "vmess-tls-httpupgrade",
		"trojan", "trojan-ws", "trojan-grpc", "trojan-httpupgrade", "anytls", "https", "hysteria2", "tuic",
		"wrong-password", "wrong-host", "vless-wrong-key", "vless-wrong-user", "vmess-wrong-user",
	} {
		t.Run(scheme, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			password := rand.Text()
			port, releasePeer := reserveLabPort(t)
			user := map[string]string{"password": password}
			auth := password
			protocol := scheme
			wrongUser := strings.HasSuffix(scheme, "-wrong-user")
			negative := wrongUser || scheme == "vless-wrong-key" || scheme == "wrong-password" || scheme == "wrong-host"
			sni := "example.com"
			switch scheme {
			case "https":
				user["username"] = "test"
				auth = "test:" + password
				protocol = "http"
			case "tuic":
				user["uuid"] = "00000000-0000-4000-8000-000000000001"
				auth = user["uuid"] + ":" + password
			case "wrong-password":
				protocol = "trojan"
				auth = rand.Text()
				scheme = protocol
			case "wrong-host":
				protocol = "trojan"
				sni = "wrong.invalid"
				scheme = protocol
			}
			in := map[string]any{"type": protocol, "listen": "127.0.0.1", "listen_port": port, "users": []any{user}, "tls": map[string]any{"enabled": true, "certificate": string(cert), "key": string(keyPEM)}}
			query := "sni=" + sni
			network, path := "tcp", ""
			for _, transport := range []string{"ws", "grpc", "httpupgrade"} {
				if prefix, ok := strings.CutSuffix(scheme, "-"+transport); ok {
					scheme, network = prefix, transport
					in["type"] = prefix
					query += "&type=" + transport
					if transport == "grpc" {
						path = "lab"
						query += "&serviceName=lab"
						in["transport"] = map[string]string{"type": transport, "service_name": path}
					} else {
						path = "/lab"
						query += "&path=%2Flab"
						in["transport"] = map[string]string{"type": transport, "path": path}
					}
					break
				}
			}
			if strings.HasPrefix(scheme, "vless-") || strings.HasPrefix(scheme, "vmess-") {
				kind := scheme
				scheme, _, _ = strings.Cut(kind, "-")
				auth = "00000000-0000-4000-8000-000000000001"
				user = map[string]string{"uuid": auth}
				in["type"], in["users"] = scheme, []any{user}
				if wrongUser {
					auth = "00000000-0000-4000-8000-000000000002"
				}
				if strings.Contains(kind, "reality") || kind == "vless-wrong-key" {
					// Both handshake and origin servers are local and separately owned.
					private, e := ecdh.X25519().GenerateKey(rand.Reader)
					if e != nil {
						t.Fatal(e)
					}
					in["tls"] = map[string]any{"enabled": true, "server_name": sni, "reality": map[string]any{
						"enabled": true, "handshake": map[string]any{"server": "127.0.0.1", "server_port": handshake.Listener.Addr().(*net.TCPAddr).Port},
						"private_key": base64.RawURLEncoding.EncodeToString(private.Bytes()), "short_id": []string{"aabbccdd"},
					}}
					if negative {
						private, e = ecdh.X25519().GenerateKey(rand.Reader)
						if e != nil {
							t.Fatal(e)
						}
					}
					query += "&security=reality&fp=chrome&sid=aabbccdd&pbk=" + base64.RawURLEncoding.EncodeToString(private.PublicKey().Bytes())
				} else {
					query += "&security=tls"
				}
				if strings.HasSuffix(kind, "vision") {
					user["flow"] = "xtls-rprx-vision"
					query += "&flow=" + user["flow"]
				}
			}
			config, e := peerConfig(in)
			if e != nil {
				t.Fatal(e)
			}
			server, e := openLab(os.Getenv("TUNVEXA_TEST_SERVER"))
			if e != nil {
				t.Fatal(e)
			}
			defer server.Close()
			remote := command(ctx, server, "run")
			remote.Stdin = bytes.NewReader(config)
			releasePeer()
			startLabServer(t, remote)
			defer func() { cancel(); _ = remote.Wait() }()

			uri := fmt.Sprintf("%s://%s@127.0.0.1:%d?%s", scheme, auth, port, query)
			if scheme == "vmess" {
				mode := "none"
				if network == "grpc" {
					mode = "gun"
				}
				body, err := json.Marshal(map[string]any{
					"v": 2, "add": "127.0.0.1", "port": port, "id": auth, "aid": 0, "scy": "auto",
					"net": network, "type": mode, "path": path, "tls": "tls", "sni": sni, "insecure": "0",
				})
				if err != nil {
					t.Fatal(err)
				}
				uri = "vmess://" + base64.StdEncoding.EncodeToString(body)
			}
			entries, e := profiles.Parse([]byte(uri))
			if e != nil {
				t.Fatal(e)
			}
			ports, releaseLocal := reserveLabListeners(t)
			spec := Spec{Core: corePath, Ports: ports, Probe: origin.URL, roots: roots, Out: entries[0].Out}
			request, e := spec.config()
			if e != nil {
				t.Fatal(e)
			}
			f, e := openCore(corePath)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			child, end := context.WithCancel(ctx)
			defer end()
			worker := command(child, f, "run")
			worker.Env = append(worker.Env, "SSL_CERT_FILE="+ca)
			worker.Stdin = bytes.NewReader(request)
			frames, e := worker.StdoutPipe()
			if e != nil {
				t.Fatal(e)
			}
			releaseLocal()
			if e = worker.Start(); e != nil {
				t.Fatal(e)
			}
			closeWorker := sync.OnceFunc(func() { end(); _ = worker.Wait() })
			defer closeWorker()
			if _, e = io.ReadFull(frames, make([]byte, 16)); e != nil {
				t.Fatal("worker startup", e)
			}
			before := requests.Load()
			e = spec.probe(ctx)
			delta := requests.Load() - before
			if negative {
				if e == nil || delta != 0 {
					t.Fatal("invalid credentials or certificate accepted")
				}
			} else if e != nil || delta != 2 {
				t.Fatal("expected two HTTPS requests", delta, e)
			} else {
				if spec.Out.Type != "http" {
					t.Run("udp4", func(t *testing.T) { udpRoundTrip(t, spec.Ports.SOCKS, false) })
					t.Run("udp6", func(t *testing.T) { udpRoundTrip(t, spec.Ports.SOCKS, true) })
				}
				t.Run("ipv6-origin", func(t *testing.T) { ipv6Destination(t, ctx, spec) })
				t.Run("remote-name", func(t *testing.T) { remoteDestination(t, ctx, spec) })
				t.Run("duplex", func(t *testing.T) { duplex(t, ctx, spec) })
				closeWorker()
				t.Run("reconnect", func(t *testing.T) { reopen(t, ctx, spec, ca, nil) })
			}
		})
	}
}
