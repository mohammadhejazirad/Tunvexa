package engine

import (
	"context"
	"crypto/rand"
	"net"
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
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		return result, lost
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	s.Ports = Ports{Mixed: true, Authenticated: true, SOCKS: port, HTTP: port}
	s.Auth = &profiles.LocalAuth{Username: "measure", Password: rand.Text()}
	attempt, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	var traffic atomic.Pointer[Traffic]
	e = s.session(attempt, &traffic, func(st State) {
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
	if e == nil {
		e = lost
	}
	return result, e
}
