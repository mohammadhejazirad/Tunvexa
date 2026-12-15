package engine

import (
	"context"
	"crypto/tls"
	"net/http/httptrace"
	"net/url"
	"sync"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

type Timing struct {
	// ConnectStart/Done includes only the TCP connection to the local listener.
	// The upstream TCP leg is opaque to this HTTP client.
	ListenerTCP int64 `json:"listener_tcp_us"`
	TLS         int64 `json:"tls_us"`
	FirstByte   int64 `json:"request_to_first_byte_us"`
	Total       int64 `json:"total_us"`
}

type Measurement struct {
	SOCKS Timing `json:"socks5"`
	HTTP  Timing `json:"http_connect"`
}

// Tracing callbacks can outlive a canceled request. Publish only a synchronized
// copy after the complete successful response.
type traceTimes struct {
	mu                                                    sync.Mutex
	start, tcp, connected, tls, handshake, request, first time.Time
}

func (t *traceTimes) trace() *httptrace.ClientTrace {
	mark := func(dest *time.Time) { t.mu.Lock(); *dest = time.Now(); t.mu.Unlock() }
	t.start = time.Now()
	return &httptrace.ClientTrace{
		ConnectStart: func(_, _ string) { mark(&t.tcp) },
		ConnectDone: func(_, _ string, e error) {
			if e == nil {
				mark(&t.connected)
			}
		},
		TLSHandshakeStart: func() { mark(&t.tls) },
		TLSHandshakeDone: func(_ tls.ConnectionState, e error) {
			if e == nil {
				mark(&t.handshake)
			}
		},
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			if info.Err == nil {
				mark(&t.request)
			}
		},
		GotFirstResponseByte: func() { mark(&t.first) },
	}
}
func (t *traceTimes) result() (Timing, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.tcp.IsZero() || t.connected.Before(t.tcp) || t.tls.IsZero() || t.handshake.Before(t.tls) || t.request.IsZero() || t.first.Before(t.request) {
		return Timing{}, domain.Fail(domain.Connection, "Proxy measurement incomplete.")
	}
	return Timing{t.connected.Sub(t.tcp).Microseconds(), t.handshake.Sub(t.tls).Microseconds(), t.first.Sub(t.request).Microseconds(), time.Since(t.start).Microseconds()}, nil
}

func validateProbe(raw string) error {
	u, e := url.Parse(raw)
	if e != nil || len(raw) > 4096 || u.Scheme != "https" || !profiles.Host(u.Hostname()) || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return domain.Fail(domain.Invalid, "Set --probe to a user-controlled HTTPS endpoint without credentials or query.")
	}
	return nil
}

// CheckActive measures the existing session only. It never dials the probe
// directly or uses a proxy from the caller's environment.
func CheckActive(ctx context.Context, dir, raw string) (Measurement, error) {
	if e := validateProbe(raw); e != nil {
		return Measurement{}, e
	}
	state, e := Status(dir, false)
	if e != nil {
		return Measurement{}, e
	}
	if state.Ports.Authenticated || state.Phase != "Connected" || state.Ports.Validate() != nil {
		return Measurement{}, domain.Fail(domain.Connection, "This operation requires a verified session without local proxy authentication.")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var result Measurement
	e = (Spec{Ports: state.Ports, Probe: raw}).measure(ctx, &result)
	if ctx.Err() != nil {
		return Measurement{}, ctx.Err()
	}
	if e != nil {
		return Measurement{}, e
	}
	current, e := Status(dir, false)
	if e != nil || current.ID != state.ID || current.Ports != state.Ports || !current.ConnectedAt.Equal(state.ConnectedAt) || current.Phase != "Connected" {
		return Measurement{}, lost
	}
	return result, nil
}
