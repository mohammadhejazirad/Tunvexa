package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"sync/atomic"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
)

// Only the connecting user unlocks the vault. The service receives one
// validated outbound, never a passphrase, file path or executable argument.
type startRequest struct {
	ID      string
	Ports   Ports
	Probe   string
	Out     profiles.Outbound
	Retry   bool
	Auth    *profiles.LocalAuth
	Binding string
}

const maxStart = 65536

func StartManaged(s Spec, retry bool) (State, error) {
	if err := validateProbe(s.Probe); err != nil {
		return State{}, err
	}
	if err := s.Ports.Validate(); err != nil {
		return State{}, err
	}
	b, e := json.Marshal(startRequest{s.ID, s.Ports, s.Probe, s.Out, retry, s.Auth, s.Binding})
	if e != nil || len(b) > maxStart {
		return State{}, controlError
	}
	defer clear(b)
	req := append([]byte{2, 1}, b...)
	defer clear(req)
	st, e := exchange(s.Dir, req)
	if e != nil || !st.Daemon || st.ID != s.ID || st.Phase != "Validating" {
		return State{}, domain.Fail(domain.Policy, "Cannot start a managed connection. Check that the workspace daemon is running and idle.")
	}
	return st, nil
}

func Reconnect(dir string) (State, error) {
	st, e := exchange(dir, []byte{2, 2})
	if e != nil || !st.Daemon || st.Phase != "Reconnecting" {
		return State{}, domain.Fail(domain.Policy, "Reconnect requires an active managed session.")
	}
	return st, nil
}

func decodeStart(b []byte) (startRequest, bool) {
	var r startRequest
	if len(b) > maxStart || json.Unmarshal(b, &r) != nil || r.Binding != "" && !storage.ValidBinding(r.Binding) || !validID(r.ID) || r.Ports.Validate() != nil || validateProbe(r.Probe) != nil || r.Out.Validate() != nil || r.Ports.Authenticated != (r.Auth != nil) || !r.Auth.Valid() {
		return startRequest{}, false
	}
	canonical, e := json.Marshal(r)
	defer clear(canonical)
	if e != nil || !bytes.Equal(b, canonical) {
		return startRequest{}, false
	}
	return r, true
}

// Daemon keeps a single control endpoint even when the worker is down.
// The listener goroutine serializes all mutations. A replacement is never
// started before the previous worker has exited.
func Daemon(ctx context.Context, dir, core string) error {
	if err := Unprivileged(); err != nil {
		return err
	}
	if err := Verify(core); err != nil {
		return err
	}
	lock, err := storage.Acquire(dir, true)
	if err != nil {
		return err
	}
	defer lock.Close()
	var current atomic.Value
	var traffic atomic.Pointer[Traffic]
	idle := State{Phase: "Disconnected", Daemon: true}
	current.Store(idle)
	var guard *restoreGuard
	var stop context.CancelFunc
	var done chan struct{}
	var restart chan struct{}
	closeIPC, err := listen(dir, func(c *net.UnixConn) {
		b, e := io.ReadAll(io.LimitReader(c, maxStart+3))
		defer clear(b)
		if e != nil || len(b) < 2 || len(b) > maxStart+2 {
			return
		}
		st := current.Load().(State)
		if st.Tunnel == "" {
			st.Traffic = traffic.Load()
		}
		switch {
		case len(b) == 2 && b[0] == 1 && b[1] == 1:
		case len(b) == 2 && b[0] == 1 && b[1] == 2:
			if done == nil || closed(done) {
				return
			}
			st.Phase = "Disconnecting"
			stop()
			if guard.stop() != nil {
				return
			}
		case len(b) == 2 && b[0] == 2 && b[1] == 2:
			if done == nil || closed(done) || st.Tunnel != "" || st.Phase != "Connected" {
				return
			}
			select {
			case restart <- struct{}{}:
				st.Phase = "Reconnecting"
			default:
				return
			}
		case b[0] == 2 && b[1] == 3:
			if done != nil && !closed(done) {
				return
			}
			r, ok := decodeTunnel(b[2:])
			if !ok || storage.WriteIntent(dir, "") != nil {
				return
			}
			guard = &restoreGuard{dir: dir}
			if stop != nil {
				stop()
			}
			var child context.Context
			child, stop = context.WithCancel(ctx)
			done = make(chan struct{})
			restart = nil
			st = State{Daemon: true, ID: r.ID, Tunnel: profiles.Device, Phase: "Validating"}
			current.Store(st)
			go func(finished chan struct{}) {
				defer close(finished)
				r.supervise(child, core, func(s State) { current.Store(s) })
			}(done)
		case b[0] == 2 && b[1] == 1:
			if done != nil && !closed(done) {
				return
			}
			r, ok := decodeStart(b[2:])
			if !ok {
				return
			}
			spec := Spec{Auth: r.Auth, Dir: dir, Core: core, ID: r.ID, Out: r.Out, Ports: r.Ports, Probe: r.Probe, Binding: r.Binding}
			next, err := spec.beginRestore()
			if err != nil {
				return
			}
			guard = next
			if stop != nil {
				stop()
			}
			var child context.Context
			child, stop = context.WithCancel(ctx)
			restart = make(chan struct{}, 1)
			done = make(chan struct{})
			st = State{Daemon: true, ID: r.ID, Ports: r.Ports, Phase: "Validating"}
			current.Store(st)
			go func(done chan struct{}, again chan struct{}) {
				defer close(done)
				defer traffic.Store(nil)
				var saveErr error
				spec.supervise(child, r.Retry, again, &traffic, func(st State) {
					if st.Phase == "Connected" && child.Err() == nil {
						if saveErr = next.verified(); saveErr != nil {
							stop()
							return
						}
					}
					st.Daemon = true
					current.Store(st)
				})
				if saveErr != nil {
					current.Store(State{Daemon: true, Phase: "Failed", ID: r.ID, Ports: r.Ports, FailureCode: domain.Policy})
				}
			}(done, restart)
		default:
			return
		}
		_ = json.NewEncoder(c).Encode(st)
	})
	if err != nil {
		return err
	}
	<-ctx.Done()
	closeIPC()
	if stop != nil {
		stop()
		<-done
	}
	return nil
}

func closed(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}

func (s Spec) supervise(ctx context.Context, retry bool, again <-chan struct{}, traffic *atomic.Pointer[Traffic], emit func(State)) {
	state := State{ID: s.ID, Ports: s.Ports}
	for failures := 0; ; {
		child, cancel := context.WithCancel(ctx)
		result := make(chan error, 1)
		start := time.Now()
		go func() {
			result <- s.session(child, traffic, nil, func(st State) {
				if st.Phase != "Failed" && st.Phase != "Disconnected" {
					emit(st)
				}
			})
		}()
		manual := false
		var err error
		select {
		case <-again:
			manual = true
			cancel()
			<-result
		case err = <-result:
		}
		cancel()
		traffic.Store(nil)
		if ctx.Err() != nil {
			emit(State{Phase: "Disconnected"})
			return
		}
		if time.Since(start) > 2*time.Minute {
			failures = 0
		}
		if !manual {
			failure := domain.Public(err)
			if failure == nil {
				failure = stopped
			}
			if !retry || failures >= 5 || failure.Code != domain.Connection && failure.Code != domain.Timeout {
				state.Phase = "Failed"
				state.FailureCode = failure.Code
				emit(state)
				return
			}
		}
		state.Phase = "Reconnecting"
		emit(state)
		if !manual {
			select {
			case <-ctx.Done():
				emit(State{Phase: "Disconnected"})
				return
			case <-time.After(time.Second << failures):
			}
			failures++
		}
	}
}
