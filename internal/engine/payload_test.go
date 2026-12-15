package engine

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

// A loopback-only RFC 1928 client exercises the worker's UDP relay. The
// application itself delegates all proxy protocols to the pinned library.
func udpRoundTrip(t *testing.T, port int, ipv6 bool) {
	t.Helper()
	local := net.IPv4(127, 0, 0, 1)
	network, origin, header := "udp4", local, []byte{0, 0, 0, 1, 127, 0, 0, 1}
	if ipv6 {
		network, origin = "udp6", net.IPv6loopback
		header = append([]byte{0, 0, 0, 4}, origin.To16()...)
	}
	destination, e := net.ListenUDP(network, &net.UDPAddr{IP: origin})
	if e != nil {
		t.Fatal(e)
	}
	defer destination.Close()
	control, e := net.DialTimeout("tcp4", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
	if e != nil {
		t.Fatal(e)
	}
	defer control.Close()
	deadline := time.Now().Add(4 * time.Second)
	control.SetDeadline(deadline)
	destination.SetDeadline(deadline)
	if _, e = control.Write([]byte{5, 1, 0}); e != nil {
		t.Fatal(e)
	}
	var method [2]byte
	if _, e = io.ReadFull(control, method[:]); e != nil || method != [2]byte{5, 0} {
		t.Fatal("SOCKS negotiation", e)
	}
	if _, e = control.Write([]byte{5, 3, 0, 1, 0, 0, 0, 0, 0, 0}); e != nil {
		t.Fatal(e)
	}
	var reply [10]byte
	if _, e = io.ReadFull(control, reply[:]); e != nil || reply[0] != 5 || reply[1] != 0 || reply[3] != 1 || !net.IP(reply[4:8]).Equal(local) {
		t.Fatal("UDP association", reply, e)
	}
	relay, e := net.DialUDP("udp4", nil, &net.UDPAddr{IP: local, Port: int(binary.BigEndian.Uint16(reply[8:]))})
	if e != nil {
		t.Fatal(e)
	}
	defer relay.Close()
	relay.SetDeadline(deadline)
	payload := make([]byte, 1024)
	rand.Read(payload)
	packet := binary.BigEndian.AppendUint16(header, uint16(destination.LocalAddr().(*net.UDPAddr).Port))
	packet = append(packet, payload...)
	if _, e = relay.Write(packet); e != nil {
		t.Fatal(e)
	}
	buf := make([]byte, 2048)
	n, from, e := destination.ReadFromUDP(buf)
	if e != nil || !bytes.Equal(buf[:n], payload) {
		t.Fatal("UDP receive", e)
	}
	if _, e = destination.WriteToUDP(payload, from); e != nil {
		t.Fatal(e)
	}
	n, e = relay.Read(buf)
	if e != nil || !bytes.Equal(buf[:n], packet) {
		t.Fatal("UDP response", e, n)
	}
}

func ipv6Destination(t *testing.T, ctx context.Context, s Spec) {
	t.Helper()
	listener, e := net.Listen("tcp6", "[::1]:0")
	if e != nil {
		t.Fatal("IPv6 loopback unavailable", e)
	}
	origin := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	origin.Listener.Close()
	origin.Listener = listener
	origin.StartTLS()
	defer origin.Close()
	s.Probe = origin.URL
	s.roots.AddCert(origin.Certificate())
	if e = s.probe(ctx); e != nil {
		t.Fatal("IPv6 origin", e)
	}
}

// Exercise actual body integrity in both directions, independently of HEAD
// health checks. Each path gets fresh data and a new connection.
func duplex(t *testing.T, ctx context.Context, s Spec) {
	t.Helper()
	const size = 32768
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(io.LimitReader(r.Body, size+1))
		if err != nil || len(data) != size || r.Method != http.MethodPost {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		w.Write(data)
	}))
	defer origin.Close()
	pool := x509.NewCertPool()
	pool.AddCert(origin.Certificate())
	socks, httpProxy := s.Ports.URLs()
	for _, proxy := range []string{socks, httpProxy} {
		addr, err := url.Parse(proxy)
		if err != nil {
			t.Fatal(err)
		}
		tr := &http.Transport{Proxy: http.ProxyURL(addr), DisableKeepAlives: true,
			TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}
		payload := make([]byte, size)
		rand.Read(payload)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, origin.URL, bytes.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		res, err := tr.RoundTrip(req)
		if err != nil {
			t.Fatal("proxy transfer", err)
		}
		got, err := io.ReadAll(io.LimitReader(res.Body, size+1))
		res.Body.Close()
		if err != nil || res.StatusCode != 200 || !bytes.Equal(payload, got) {
			t.Fatal("corrupt payload on", addr.Scheme)
		}
	}
}

// Start the exact same profile with the original ports and a fresh worker.
// Only this test process can supply a private PKI for the upstream proxy.
func reopen(t *testing.T, ctx context.Context, s Spec, ca string, stopRemote func()) {
	t.Helper()
	if err := s.collision(); err != nil {
		t.Fatal("first worker retained a listener")
	}
	cfg, err := s.config()
	if err != nil {
		t.Fatal(err)
	}
	f, err := openCore(s.Core)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := command(child, f, "run")
	if ca != "" {
		cmd.Env = append(cmd.Env, "SSL_CERT_FILE="+ca)
	}
	cmd.Stdin = bytes.NewReader(cfg)
	frames, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		cmd.Wait()
		if s.collision() != nil {
			t.Error("second worker retained a listener")
		}
	}()
	if _, err = io.ReadFull(frames, make([]byte, 16)); err != nil {
		t.Fatal("second worker did not start")
	}
	if err = s.probe(ctx); err != nil {
		t.Fatal("second dual probe failed")
	}
	duplex(t, ctx, s)
	if stopRemote != nil {
		stopRemote()
		if s.probe(ctx) == nil {
			t.Error("traffic bypassed stopped lab server")
		}
	}
}
