package engine

import (
	"bytes"
	"crypto/rand"
	"io"
	"net"
	"os"
	"testing"
	"time"

	"tunvexa/internal/wireguard"
)

func TestKernelWireGuard(t *testing.T) {
	path := os.Getenv("TVX_WG")
	if path == "" || os.Getenv("TVX_LAB_DIR") == "" {
		t.Skip("requires make network-wg")
	}
	ns, e := os.Readlink("/proc/self/ns/net")
	if e != nil || os.Getenv("TVX_OUTSIDE") == "" || ns == os.Getenv("TVX_OUTSIDE") {
		t.Fatal("isolated namespace required")
	}
	if _, err := net.InterfaceByName("tvxlab"); err != nil {
		t.Fatal("missing veth")
	}
	w := WireGuard{Path: path}
	if e = w.Verify(t.Context()); e != nil {
		t.Fatal(e)
	}
	data, e := io.ReadAll(io.LimitReader(os.Stdin, 256<<10))
	if e != nil {
		t.Fatal(e)
	}
	defer clear(data)
	c, e := wireguard.Parse(data)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Configure(t.Context(), c); e != nil {
		t.Fatal(e)
	}
	for _, host := range []string{"198.18.1.10", "2001:db8:1::10"} {
		conn, e := net.DialTimeout("udp", net.JoinHostPort(host, "13000"), time.Second)
		if e != nil {
			t.Fatal(e)
		}
		payload := make([]byte, 1024)
		rand.Read(payload)
		buf := make([]byte, 2048)
		conn.SetDeadline(time.Now().Add(3 * time.Second))
		_, e = conn.Write(payload)
		n, readErr := conn.Read(buf)
		conn.Close()
		if e != nil || readErr != nil || !bytes.Equal(payload, buf[:n]) {
			t.Fatal("UDP payload failed", e, readErr)
		}
	}
	s, e := w.Stats(t.Context())
	if e != nil || s.Peers != 1 || s.Received < 2048 || s.Sent < 2048 || s.LastHandshake.IsZero() {
		t.Fatal("missing measured handshake or traffic", s, e)
	}
	t.Logf("kernel handshake and traffic verified, sent=%d received=%d", s.Sent, s.Received)
}
