package engine

import (
	"crypto/rand"
	"math/big"
	"net"
	"sync"
	"testing"
)

// Reserve both transports together. A TCP-only reservation misses a
// running QUIC peer. Keep all listeners until just before child handoff.
// Use ports below the default Linux ephemeral range to avoid competition
// with the thousands of outgoing connections in repeated lab trials.
func reserveLabPort(t *testing.T) (int, func()) {
	t.Helper()
	local := net.IPv4(127, 0, 0, 1)
	for range 32 {
		n, err := rand.Int(rand.Reader, big.NewInt(16384))
		if err != nil {
			t.Fatal(err)
		}
		port := 16384 + int(n.Int64())
		tcp, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: local, Port: port})
		if err != nil {
			continue
		}
		udp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: local, Port: port})
		if err != nil {
			tcp.Close()
			continue
		}
		release := sync.OnceFunc(func() { tcp.Close(); udp.Close() })
		t.Cleanup(release)
		return port, release
	}
	t.Fatal("no loopback TCP and UDP port pair available")
	return 0, nil
}

func reserveLabListeners(t *testing.T) (Ports, func()) {
	t.Helper()
	s, releaseSOCKS := reserveLabPort(t)
	h, releaseHTTP := reserveLabPort(t)
	return Ports{SOCKS: s, HTTP: h}, func() { releaseSOCKS(); releaseHTTP() }
}

func TestLabReservations(t *testing.T) {
	ports, release := reserveLabListeners(t)
	if ports.Validate() != nil {
		t.Fatal("overlapping listener ports")
	}
	for _, port := range []int{ports.SOCKS, ports.HTTP} {
		local := net.IPv4(127, 0, 0, 1)
		if listener, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: local, Port: port}); e == nil {
			listener.Close()
			t.Fatal("missing TCP reservation")
		}
		if listener, e := net.ListenUDP("udp4", &net.UDPAddr{IP: local, Port: port}); e == nil {
			listener.Close()
			t.Fatal("missing UDP reservation")
		}
	}
	release()
	if (Spec{Ports: ports}).collision() != nil {
		t.Fatal("reservations not released")
	}
}
