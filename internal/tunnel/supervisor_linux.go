// Package tunnel supervises an unprivileged, previously verified worker on a
// TUN lease. The network coordinator retains ownership of both descriptors
// and must revoke the lease after Run returns.
package tunnel

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"tunvexa/internal/domain"
	"tunvexa/internal/network"
	"tunvexa/internal/profiles"
)

var (
	invalid = domain.Fail(domain.Policy, "The guarded tunnel configuration or process permissions could not be verified.")
	lost    = domain.Fail(domain.Connection, "Tunnel worker or data path lost.")
	revoked = domain.Fail(domain.Policy, "The management path or network lease could not be confirmed.")
)

// Session requires a worker opened by the engine digest verifier and an
// exclusive TUN received from the authorized network service. Confirm must
// verify SSH reachability and renew the guard challenge within its deadline.
type Session struct {
	Worker, Device *os.File
	Request        profiles.Request
	IPv4, IPv6     netip.AddrPort
	AutoReconnect  bool
	LiveCounters   bool
	Confirm        func(context.Context) error
}

type State struct {
	Phase            string
	WorkerPID        int
	Generation       int
	Verified, Sample time.Time
	Upload, Download uint64
}

// Confined is checked before asking the service to change networking and
// again before every worker launch and health probe.
func Confined() bool {
	if os.Getuid() == 0 || os.Getuid() != os.Geteuid() || os.Getgid() != os.Getegid() {
		return false
	}
	if enabled, err := unix.PrctlRetInt(unix.PR_GET_NO_NEW_PRIVS, 0, 0, 0, 0); err != nil || enabled != 1 {
		return false
	}
	header := unix.CapUserHeader{Version: unix.LINUX_CAPABILITY_VERSION_3}
	var caps [2]unix.CapUserData
	return unix.Capget(&header, &caps[0]) == nil && caps == [2]unix.CapUserData{}
}

func (s Session) valid() bool {
	if s.Worker == nil || s.Device == nil || s.Confirm == nil || s.Request.MTU == 0 || !Confined() {
		return false
	}
	server, err := netip.ParseAddr(s.Request.Out.Server)
	if err != nil || server.Zone() != "" || server.Is4In6() {
		return false
	}
	for i, target := range []netip.AddrPort{s.IPv4, s.IPv6} {
		a := target.Addr()
		if !a.IsGlobalUnicast() || a.Is4In6() || a.Zone() != "" || a.Is4() != (i == 0) || target.Port() == 0 || a == server {
			return false
		}
	}
	req, err := unix.NewIfreq("")
	if err != nil || unix.IoctlIfreq(int(s.Device.Fd()), unix.TUNGETIFF, req) != nil || req.Name() != profiles.Device ||
		req.Uint16()&(unix.IFF_TUN|unix.IFF_TAP|unix.IFF_NO_PI) != unix.IFF_TUN|unix.IFF_NO_PI {
		return false
	}
	dev, err := net.InterfaceByName(profiles.Device)
	return err == nil && dev.MTU == int(s.Request.MTU) && dev.Flags&net.FlagUp != 0
}

// IP literals avoid resolver bootstrap. Bind to the device before connecting,
// including split mode. Never inherit HTTP_PROXY or follow a redirect.
func (s Session) health(ctx context.Context) error {
	if !s.valid() {
		return invalid
	}
	dialer := net.Dialer{Control: func(_, _ string, raw syscall.RawConn) error {
		var cause error
		if err := raw.Control(func(fd uintptr) {
			cause = unix.SetsockoptString(int(fd), unix.SOL_SOCKET, unix.SO_BINDTODEVICE, profiles.Device)
		}); err != nil {
			return err
		}
		return cause
	}}
	tr := &http.Transport{DialContext: dialer.DialContext, DisableKeepAlives: true, DisableCompression: true,
		MaxResponseHeaderBytes: 32768, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
	defer tr.CloseIdleConnections()
	for _, target := range []netip.AddrPort{s.IPv4, s.IPv6} {
		req, e := http.NewRequestWithContext(ctx, http.MethodHead, "https://"+target.String()+"/", nil)
		if e != nil {
			return invalid
		}
		res, e := tr.RoundTrip(req)
		if e != nil {
			return lost
		}
		res.Body.Close()
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return lost
		}
	}
	err := s.Confirm(ctx)
	if errors.Is(err, network.ErrAwaitingManagement) && ctx.Err() == nil {
		return err
	}
	if err != nil || ctx.Err() != nil {
		return revoked
	}
	return nil
}

// Run restarts only a previously verified session, under the same lease.
// The retry budget is shared by all generations. Loss of authorization or
// failure to reverify never falls back to an unguarded path.
func (s Session) Run(ctx context.Context, emit func(State)) error {
	if emit == nil || !s.valid() {
		return invalid
	}
	compiled, err := s.Request.Configuration()
	clear(compiled)
	if err != nil {
		return err
	}
	config, err := json.Marshal(s.Request)
	defer clear(config)
	if err != nil || len(config) > 65536 {
		return invalid
	}
	// Pin the supervising thread for the lifetime of the workers. Linux
	// Pdeathsig is attached to the creating OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	state := State{Phase: "Validating"}
	emit(state)
	// The coordinator must confirm rollback before reporting Disconnected.
	defer func() { emit(State{Phase: "Disconnecting", Generation: state.Generation}) }()
	authorized := false
	for generation := 1; generation <= 4; generation++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		state = State{Phase: "Connecting", Generation: generation}
		emit(state)
		err = s.attempt(ctx, config, &state, emit)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		authorized = authorized || !state.Verified.IsZero()
		if !errors.Is(err, lost) || !authorized || !s.AutoReconnect || generation == 4 {
			emit(State{Phase: "Failed", Generation: generation})
			return err
		}
		emit(State{Phase: "Reconnecting", Generation: generation})
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second << (generation - 1)):
		}
	}
	return lost
}

func (s Session) attempt(parent context.Context, config []byte, state *State, emit func(State)) error {
	if !s.valid() {
		return invalid
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/proc/self/fd/3", "run", "-c", "stdin")
	cmd.ExtraFiles = []*os.File{s.Worker, s.Device}
	cmd.Dir = "/"
	cmd.Env = []string{"LANG=C"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	cmd.Stdin = bytes.NewReader(config)
	stream, err := cmd.StdoutPipe()
	if err != nil {
		return lost
	}
	defer stream.Close()
	if err = cmd.Start(); err != nil {
		return lost
	}
	ready, done := make(chan struct{}), make(chan struct{})
	type reading struct {
		frame [2]uint64
		at    time.Time
	}
	var updates chan struct{}
	if s.LiveCounters {
		updates = make(chan struct{}, 1)
	}
	var latest atomic.Pointer[reading]
	go func() {
		defer close(done)
		for {
			var frame [2]uint64
			if binary.Read(stream, binary.BigEndian, &frame) != nil {
				break
			}
			if latest.Swap(&reading{frame, time.Now().UTC()}) == nil {
				close(ready)
			} else {
				select {
				case updates <- struct{}{}:
				default:
				}
			}
		}
		cancel()
		_ = cmd.Wait()
	}()
	defer func() { cancel(); <-done }()
	select {
	case <-ctx.Done():
		return lost
	case <-time.After(6 * time.Second):
		return lost
	case <-ready:
	}
	state.WorkerPID = cmd.Process.Pid
	state.Phase = "Verifying"
	emit(*state)
	for {
		check, stop := context.WithTimeout(ctx, 6*time.Second)
		err = s.health(check)
		stop()
		if errors.Is(err, network.ErrAwaitingManagement) {
			select {
			case <-ctx.Done():
				return lost
			case <-time.After(time.Second):
				continue
			}
		}
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return lost
		}
		state.Verified = time.Now().UTC()
		state.Phase = "Connected"
		sample := latest.Load()
		state.Sample = sample.at
		state.Upload, state.Download = sample.frame[0], sample.frame[1]
		emit(*state)
		// A counter frame must never advance the health timestamp or
		// postpone verification. The worker emits at most one per second.
		renew := time.After(10 * time.Second)
	wait:
		for {
			select {
			case <-ctx.Done():
				return lost
			case <-renew:
				break wait
			case <-updates:
				next := latest.Load()
				if ctx.Err() == nil && next.at.After(state.Sample) {
					state.Sample = next.at
					state.Upload, state.Download = next.frame[0], next.frame[1]
					emit(*state)
				}
			}
		}
	}
}
