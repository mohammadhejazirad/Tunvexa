package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"tunvexa/internal/domain"
)

const socketName = "foreground.sock"

var controlError = domain.Fail(domain.Policy, "Cannot verify the foreground session. Check workspace ownership and socket access.")

func owned(c *net.UnixConn) bool {
	raw, e := c.SyscallConn()
	if e != nil {
		return false
	}
	verified := false
	err := raw.Control(func(fd uintptr) {
		cred, e := unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
		verified = e == nil && int(cred.Uid) == os.Geteuid()
	})
	return err == nil && verified
}

// The protocol is a two-byte request (version and operation) and one bounded
// response. No user-provided arguments or commands are passed to the core.
func serve(dir string, state *atomic.Value, traffic *atomic.Pointer[Traffic], cancel func()) (func(), error) {
	path := filepath.Join(dir, socketName)
	if info, e := os.Lstat(path); e == nil {
		if info.Mode()&os.ModeSocket == 0 || os.Remove(path) != nil {
			return nil, controlError
		}
	}
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if e != nil {
		return nil, controlError
	}
	if os.Chmod(path, 0600) != nil {
		l.Close()
		return nil, controlError
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			c, e := l.AcceptUnix()
			if e != nil {
				return
			}
			c.SetDeadline(time.Now().Add(time.Second))
			if owned(c) {
				if op := requestOp(c); op != 0 {
					value := state.Load().(State)
					value.Traffic = traffic.Load()
					if op == 2 {
						value.Phase = "Disconnecting"
						cancel()
					}
					_ = json.NewEncoder(c).Encode(value)
				}
			}
			c.Close()
		}
	}()
	return func() { l.Close(); <-done }, nil
}

func Status(dir string, stop bool) (State, error) {
	path := filepath.Join(dir, socketName)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) && !stop {
		return State{Phase: "Disconnected"}, nil
	}
	if err != nil || info.Mode()&os.ModeSocket == 0 || info.Mode().Perm()&0077 != 0 {
		return State{}, controlError
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Geteuid()) {
		return State{}, controlError
	}
	c, e := net.DialTimeout("unix", path, time.Second)
	if e != nil {
		return State{}, controlError
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	if !owned(c.(*net.UnixConn)) {
		return State{}, controlError
	}
	op := byte(1)
	if stop {
		op = 2
	}
	if _, e = c.Write([]byte{1, op}); e != nil || c.(*net.UnixConn).CloseWrite() != nil {
		return State{}, controlError
	}
	st, err := readState(c)
	if stop && st.Phase != "Disconnecting" {
		return State{}, controlError
	}
	return st, err
}

func requestOp(r io.Reader) byte {
	b, err := io.ReadAll(io.LimitReader(r, 3))
	if err != nil || len(b) != 2 || b[0] != 1 || b[1] != 1 && b[1] != 2 {
		return 0
	}
	return b[1]
}

func readState(r io.Reader) (State, error) {
	b, e := io.ReadAll(io.LimitReader(r, 2049))
	if e != nil || len(b) > 2048 {
		return State{}, controlError
	}
	var st State
	if json.Unmarshal(b, &st) != nil || st.Ports.Validate() != nil || len(st.ID) == 0 || len(st.ID) > 64 {
		return State{}, controlError
	}
	// The server emits exactly the canonical struct. Refuse duplicate keys,
	// unknown fields, extra frames and non-canonical representations.
	canonical, e := json.Marshal(st)
	if e != nil || !bytes.Equal(bytes.TrimSpace(b), canonical) {
		return State{}, controlError
	}
	for _, r := range st.ID {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z') {
			return State{}, controlError
		}
	}
	if st.Traffic != nil && (st.Traffic.Upload < 0 || st.Traffic.Download < 0 || st.Traffic.Sample.IsZero()) {
		return State{}, controlError
	}
	switch st.Phase {
	case "Validating", "Preparing", "Connecting", "Verifying", "Disconnecting", "Disconnected", "Degraded", "Failed":
	case "Connected":
		if st.Verified.IsZero() || st.ConnectedAt.IsZero() || st.Verified.Before(st.ConnectedAt) || st.ProbeMS < 0 || st.Verified.After(time.Now().Add(time.Second)) {
			return State{}, controlError
		}
	default:
		return State{}, controlError
	}
	return st, nil
}
