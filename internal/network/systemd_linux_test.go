package network

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func systemdGuest(t *testing.T) {
	t.Helper()
	cmd, err := os.ReadFile("/proc/cmdline")
	if err != nil || !strings.Contains(string(cmd), "tvxlab=systemd") {
		t.Skip("requires the detached systemd guest")
	}
	if os.Geteuid() == 0 {
		t.Fatal("requires a regular account")
	}
}

func TestServiceOrigin(t *testing.T) {
	systemdGuest(t)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "HEAD" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, _ = io.Copy(w, io.LimitReader(r.Body, 32768))
	})
	errs := make(chan error, 4)
	for _, host := range []string{"198.18.1.10", "2001:db8:1::10"} {
		go func() {
			server := &http.Server{Addr: net.JoinHostPort(host, "18443"), Handler: handler, ReadHeaderTimeout: 3 * time.Second}
			errs <- server.ListenAndServeTLS("/etc/ssl/certs/ca-certificates.crt", "/run/peer-key")
		}()
		go func() {
			conn, e := net.ListenPacket("udp", net.JoinHostPort(host, "13000"))
			if e != nil {
				errs <- e
				return
			}
			defer conn.Close()
			buf := make([]byte, 2048)
			for {
				n, peer, e := conn.ReadFrom(buf)
				if e != nil {
					errs <- e
					return
				}
				if _, e = conn.WriteTo(buf[:n], peer); e != nil {
					errs <- e
					return
				}
			}
		}()
	}
	t.Fatal(<-errs)
}

func TestServiceTransfer(t *testing.T) {
	systemdGuest(t)
	isolated(t)
	payload := make([]byte, 32768)
	rand.Read(payload)
	for _, host := range []string{"198.18.1.10", "2001:db8:1::10"} {
		ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, "POST", "https://"+net.JoinHostPort(host, "18443")+"/", bytes.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		response, err := (&http.Transport{}).RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		body, e := io.ReadAll(io.LimitReader(response.Body, 32769))
		response.Body.Close()
		if e != nil || !bytes.Equal(body, payload) {
			t.Fatal("HTTPS echo mismatch")
		}
		c, e := net.DialTimeout("udp", net.JoinHostPort(host, "13000"), time.Second)
		if e != nil {
			t.Fatal(e)
		}
		defer c.Close()
		if c.SetDeadline(time.Now().Add(3*time.Second)) != nil {
			t.Fatal("UDP timeout setup")
		}
		if _, e = c.Write(payload[:512]); e != nil {
			t.Fatal(e)
		}
		reply := make([]byte, 513)
		n, e := c.Read(reply)
		if e != nil || !bytes.Equal(reply[:n], payload[:512]) {
			t.Fatal("UDP echo mismatch", e)
		}
	}
}

// The unprivileged second account must be able to open the test peer before
// and after each lease. A timeout only counts during the lease itself.
func TestServicePeerOwner(t *testing.T) {
	systemdGuest(t)
	isolated(t)
	mode := os.Getenv("TVX_PEER_ACCESS")
	port := os.Getenv("TVX_PEER_PORT")
	if os.Geteuid() != 1001 || (mode != "open" && mode != "blocked") || (port != "14443" && port != "14444") {
		t.Fatal("invalid guest peer check")
	}
	conn, e := net.DialTimeout("tcp4", "192.0.2.2:"+port, 750*time.Millisecond)
	if e == nil {
		conn.Close()
		if mode != "open" {
			t.Fatal("a second account reached the protected peer")
		}
		return
	}
	if ne, ok := e.(net.Error); mode != "blocked" || !ok || !ne.Timeout() {
		t.Fatal("unexpected peer reachability", e)
	}
}
