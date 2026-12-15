package engine

import (
	"context"
	"errors"
	"net"
	"testing"
)

func TestSamplePortReservation(t *testing.T) {
	l, err := reserveSamplePort()
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	defer samplePorts.Delete(port)
	defer l.Close()
	s := Spec{Ports: Ports{Mixed: true, SOCKS: port, HTTP: port}}
	if s.collision() != portUnavailable {
		t.Fatal("kernel reservation did not prevent rebinding")
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if _, ok := samplePorts.Load(port); !ok {
		t.Fatal("claim lost before worker bind")
	}
	if err := s.collision(); err != nil {
		t.Fatal("reservation did not release for handoff")
	}
}

func TestSampleReleasesInvalidAndCanceledAttempts(t *testing.T) {
	s := Spec{Probe: "https://example.invalid"}
	if _, err := s.sampleOnce(t.Context()); err == nil {
		t.Fatal("accepted invalid outbound")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Sample(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	samplePorts.Range(func(_, _ any) bool {
		t.Fatal("port claim leaked")
		return false
	})
}
