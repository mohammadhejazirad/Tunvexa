package engine

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A loopback-only RFC 1928 client exercises the worker's UDP relay. The
// application itself delegates all proxy protocols to the pinned library.
func udpRoundTrip(t *testing.T, port int) {
	t.Helper()
	local := net.IPv4(127, 0, 0, 1)
	destination, e := net.ListenUDP("udp4", &net.UDPAddr{IP: local})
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
	packet := binary.BigEndian.AppendUint16([]byte{0, 0, 0, 1, 127, 0, 0, 1}, uint16(destination.LocalAddr().(*net.UDPAddr).Port))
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
