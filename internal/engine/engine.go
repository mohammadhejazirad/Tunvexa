// Package engine supervises the pinned foreground core. No OS settings change.
package engine

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"os"
	"sync/atomic"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
)

const Version = "1.14.9"

var (
	portUnavailable = domain.Fail(domain.Connection, "Loopback port unavailable. Choose different ports.")
	missing         = domain.Fail(domain.Dependency, "Core missing. Build the locked tunvexa-core executable and supply its absolute path with --core.")
	untrusted       = domain.Fail(domain.Policy, "Core verification failed. Check the digest, owner and file permissions.")
	unavailable     = domain.Fail(domain.Unsupported, "Unsupported configuration. No validated core for this platform.")
	lost            = domain.Fail(domain.Connection, "Proxy verification failed. Check the profile, TLS certificate and probe endpoint.")
	stopped         = domain.Fail(domain.Connection, "The proxy engine exited unexpectedly.")
)

type Ports struct {
	Listen        string `json:"listen,omitempty"`
	Mixed         bool   `json:"mixed,omitempty"`
	Authenticated bool   `json:"authenticated,omitempty"`
	SOCKS         int    `json:"socks"`
	HTTP          int    `json:"http"`
}

func (p Ports) Validate() error {
	if p.SOCKS < 1024 || p.HTTP < 1024 || p.HTTP > 65535 || p.SOCKS > 65535 || (p.SOCKS == p.HTTP) != p.Mixed || p.Listen != "" && p.Listen != "127.0.0.1" && p.Listen != "::1" {
		return domain.Fail(domain.Invalid, "Choose loopback 127.0.0.1 or ::1 and ports from 1024 to 65535. Separate listeners require distinct ports.")
	}
	return nil
}
func (p Ports) Host() string {
	if p.Listen == "" {
		return "127.0.0.1"
	}
	return p.Listen
}
func (p Ports) URLs() (string, string) {
	host := p.Host()
	if host == "::1" {
		host = "[::1]"
	}
	return fmt.Sprintf("socks5h://%s:%d", host, p.SOCKS), fmt.Sprintf("http://%s:%d", host, p.HTTP)
}

type Spec struct {
	Auth                 *profiles.LocalAuth
	Dir, Core, ID, Probe string
	Binding              string
	Out                  profiles.Outbound
	Ports                Ports
	roots                *x509.CertPool
}
type Traffic struct {
	Upload   int64     `json:"upload_bytes"`
	Download int64     `json:"download_bytes"`
	Sample   time.Time `json:"sampled_at"`
}
type State struct {
	Tunnel      string       `json:"tunnel_interface,omitempty"`
	Xray        bool         `json:"xray,omitempty"`
	Daemon      bool         `json:"daemon,omitempty"`
	FailureCode int          `json:"failure_code,omitempty"`
	Timings     *Measurement `json:"timings,omitempty"`
	ConnectedAt time.Time    `json:"connected_at,omitzero"`
	Traffic     *Traffic     `json:"traffic,omitempty"`
	Phase       string       `json:"state"`
	ID          string       `json:"profile_id"`
	Ports       Ports        `json:"ports"`
	Verified    time.Time    `json:"verified_at,omitzero"`
	ProbeMS     int64        `json:"dual_https_probe_ms,omitempty"`
}

func Verify(path string) error {
	f, err := openCore(path)
	if err == nil {
		f.Close()
	}
	return err
}
func (s Spec) config() ([]byte, error) {
	if err := s.Ports.Validate(); err != nil {
		return nil, err
	}
	if err := s.Out.Validate(); err != nil {
		return nil, err
	}
	if s.Ports.Authenticated != (s.Auth != nil) || !s.Auth.Valid() {
		return nil, domain.Fail(domain.Invalid, "Invalid local proxy credentials.")
	}
	if s.xray() {
		return s.xrayConfig()
	}
	return json.Marshal(profiles.Request{Auth: s.Auth, Mixed: s.Ports.Mixed, Listen: s.Ports.Listen, SOCKS: uint16(s.Ports.SOCKS), HTTP: uint16(s.Ports.HTTP), Out: s.Out})
}
func (s Spec) Check(ctx context.Context) error {
	cfg, err := s.config()
	if err != nil {
		return err
	}
	defer clear(cfg)
	f, err := s.openWorker()
	if err != nil {
		return err
	}
	defer f.Close()
	return s.check(ctx, f, cfg)
}
func (s Spec) check(ctx context.Context, f *os.File, cfg []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	cmd := s.worker(ctx, f, "check")
	cmd.Stdin = bytes.NewReader(cfg)
	if e := cmd.Run(); e != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return domain.Fail(domain.Unsupported, "Unsupported configuration. The pinned core could not validate the profile.")
	}
	return nil
}
func (s Spec) probe(ctx context.Context) error {
	return s.measure(ctx, nil)
}
func (s Spec) measure(ctx context.Context, timings *Measurement) error {
	socks, httpURL := s.Ports.URLs()
	for _, proxy := range []string{socks, httpURL} {
		u, _ := url.Parse(proxy)
		if s.Auth != nil {
			u.User = url.UserPassword(s.Auth.Username, s.Auth.Password)
		}
		tr := &http.Transport{Proxy: http.ProxyURL(u), DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: 32768, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: s.roots}}
		req, e := http.NewRequestWithContext(ctx, "HEAD", s.Probe, nil)
		if e != nil {
			return lost
		}
		var trace traceTimes
		if timings != nil {
			req = req.WithContext(httptrace.WithClientTrace(ctx, trace.trace()))
		}
		res, e := tr.RoundTrip(req)
		if e != nil {
			return lost
		}
		res.Body.Close()
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return lost
		}
		if timings != nil {
			sample, e := trace.result()
			if e != nil {
				return e
			}
			if proxy == socks {
				timings.SOCKS = sample
			} else {
				timings.HTTP = sample
			}
		}
	}
	return nil
}
func (s Spec) collision() error {
	for _, port := range []int{s.Ports.SOCKS, s.Ports.HTTP} {
		l, e := net.ListenTCP("tcp", &net.TCPAddr{IP: net.ParseIP(s.Ports.Host()), Port: port})
		if e != nil {
			return portUnavailable
		}
		l.Close()
	}
	return nil
}
func (s Spec) Run(parent context.Context, emit func(State)) (err error) {
	if err = Unprivileged(); err != nil {
		return err
	}
	if err = validateProbe(s.Probe); err != nil {
		return err
	}
	l, e := storage.Acquire(s.Dir, true)
	if e != nil {
		return e
	}
	defer l.Close()
	guard, e := s.beginRestore()
	if e != nil {
		return e
	}
	state := State{Phase: "Validating", Xray: s.xray(), ID: s.ID, Ports: s.Ports}
	var current atomic.Value
	var traffic atomic.Pointer[Traffic]
	current.Store(state)
	parent, finish := context.WithCancel(parent)
	defer finish()
	closeControl, e := serve(s.Dir, &current, &traffic, func() error {
		finish()
		return guard.stop()
	})
	if e != nil {
		return e
	}
	defer closeControl()
	var saveErr error
	err = s.session(parent, &traffic, nil, func(st State) {
		if st.Phase == "Connected" && parent.Err() == nil {
			if saveErr = guard.verified(); saveErr != nil {
				finish()
				return
			}
		}
		current.Store(st)
		emit(st)
	})
	if parent.Err() != nil && s.Binding != "" {
		if e := guard.stop(); e != nil {
			return e
		}
	}
	if saveErr != nil {
		return saveErr
	}
	return err
}

// session owns one worker attempt. Its caller owns the workspace lock and IPC
// endpoint, which must remain live during a supervised restart.
func (s Spec) session(parent context.Context, traffic *atomic.Pointer[Traffic], reserved *net.TCPListener, emit func(State)) (err error) {
	state := State{Phase: "Validating", Xray: s.xray(), ID: s.ID, Ports: s.Ports}
	traffic.Store(nil)
	change := func(phase string) {
		state.Phase = phase
		state.Traffic = traffic.Load()
		emit(state)
	}
	change("Validating")
	defer func() {
		if err != nil {
			change("Failed")
		} else {
			change("Disconnected")
		}
	}()
	cfg, e := s.config()
	if e != nil {
		return e
	}
	defer clear(cfg)
	f, e := s.openWorker()
	if e != nil {
		return e
	}
	defer f.Close()
	if e = s.check(parent, f, cfg); e != nil {
		return e
	}
	change("Preparing")
	if reserved == nil {
		if e = s.collision(); e != nil {
			return e
		}
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	cmd := s.worker(ctx, f, "run")
	cmd.Stdin = bytes.NewReader(cfg)
	var stream io.ReadCloser
	if !s.xray() {
		stream, e = cmd.StdoutPipe()
		if e != nil {
			return stopped
		}
	}
	change("Connecting")
	if reserved != nil && reserved.Close() != nil {
		return portUnavailable
	}
	if e = cmd.Start(); e != nil {
		return domain.Fail(domain.Connection, "Cannot start the verified proxy engine.")
	}
	done := make(chan struct{})
	ready := make(chan struct{})
	go func() {
		defer close(done)
		defer cancel()
		if stream == nil {
			// Xray emits no counter frames. Verification must still pass both listeners.
			close(ready)
			_ = cmd.Wait()
			return
		}
		var frame [2]int64
		for binary.Read(stream, binary.BigEndian, &frame) == nil {
			sample := &Traffic{frame[0], frame[1], time.Now().UTC()}
			if traffic.Swap(sample) == nil {
				close(ready)
			}
		}
		cancel()
		_ = cmd.Wait()
	}()
	defer func() { change("Disconnecting"); cancel(); <-done }()
	select {
	case <-ready:
	case <-ctx.Done():
		if parent.Err() != nil {
			return nil
		}
		return stopped
	case <-time.After(6 * time.Second):
		return domain.Fail(domain.Timeout, "Proxy listener startup timed out.")
	}
	change("Verifying")
	startup := time.Now()
	for {
		select {
		case <-ctx.Done():
			if parent.Err() != nil {
				return nil
			}
			return stopped
		case <-time.After(150 * time.Millisecond):
		}
		begin := time.Now()
		checkCtx, stop := context.WithTimeout(ctx, 5*time.Second)
		var timings Measurement
		e = s.measure(checkCtx, &timings)
		stop()
		if parent.Err() != nil {
			return nil
		}
		if ctx.Err() != nil {
			return stopped
		}
		if e != nil {
			if !state.Verified.IsZero() {
				change("Degraded")
				return lost
			}
			if time.Since(startup) > 8*time.Second {
				return lost
			}
			continue
		}
		state.Verified = time.Now().UTC()
		if state.ConnectedAt.IsZero() {
			state.ConnectedAt = state.Verified
		}
		state.Timings = &timings
		state.ProbeMS = time.Since(begin).Milliseconds()
		change("Connected")
		select {
		case <-ctx.Done():
			if parent.Err() != nil {
				return nil
			}
			return stopped
		case <-time.After(30 * time.Second):
		}
	}
}
