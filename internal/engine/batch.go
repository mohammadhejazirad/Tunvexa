package engine

import (
	"context"
	"crypto/rand"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

type Observation struct {
	ID       string          `json:"profile_id"`
	Verified time.Time       `json:"verified_at,omitzero"`
	Timings  *Measurement    `json:"timings,omitempty"`
	Failure  *domain.Failure `json:"error,omitempty"`
}

// Keep the kernel reservation during validation. A process-local claim also
// covers the handoff gap between Close and the external worker's bind.
var samplePorts sync.Map

func reserveSamplePort() (*net.TCPListener, error) {
	for range 16 {
		l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			break
		}
		port := l.Addr().(*net.TCPAddr).Port
		if _, taken := samplePorts.LoadOrStore(port, struct{}{}); !taken {
			return l, nil
		}
		l.Close()
	}
	return nil, portUnavailable
}

// Sample uses a per-attempt random local password and a single ephemeral
// loopback listener. It cannot replace or stop a user's managed session.
func (s Spec) Sample(ctx context.Context) (Observation, error) {
	var result Observation
	if err := Unprivileged(); err != nil {
		return result, err
	}
	if err := validateProbe(s.Probe); err != nil {
		return result, err
	}
	attempt, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	for range 3 {
		if err := attempt.Err(); err != nil {
			return result, err
		}
		result, err := s.sampleOnce(attempt)
		if err != portUnavailable {
			return result, err
		}
	}
	return result, portUnavailable
}

func (s Spec) sampleOnce(ctx context.Context) (Observation, error) {
	var result Observation
	l, e := reserveSamplePort()
	if e != nil {
		return result, e
	}
	port := l.Addr().(*net.TCPAddr).Port
	defer samplePorts.Delete(port)
	defer l.Close()
	s.Ports = Ports{Mixed: true, Authenticated: true, SOCKS: port, HTTP: port}
	s.Auth = &profiles.LocalAuth{Username: "measure", Password: rand.Text()}
	attempt, cancel := context.WithCancel(ctx)
	defer cancel()
	var traffic atomic.Pointer[Traffic]
	verifying := false
	e = s.session(attempt, &traffic, l, func(st State) {
		if st.Phase == "Verifying" {
			verifying = true
		}
		if st.Phase == "Connected" {
			result = Observation{ID: s.ID, Verified: st.Verified, Timings: st.Timings}
			cancel()
		}
	})
	if result.Timings != nil {
		return result, nil
	}
	if attempt.Err() != nil {
		return result, attempt.Err()
	}
	// Retry only a confirmed bind conflict during startup. Health, TLS,
	// remote authentication and policy errors retain their original result.
	if e == stopped && !verifying && s.collision() == portUnavailable {
		return result, portUnavailable
	}
	if e == nil {
		e = lost
	}
	return result, e
}
