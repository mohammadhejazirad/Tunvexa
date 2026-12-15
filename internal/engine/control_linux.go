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
	"tunvexa/internal/profiles"
)

const socketName = "foreground.sock"

var controlError = domain.Fail(domain.Policy, "Cannot verify the foreground session. Check workspace ownership and socket access.")

func owned(c *net.UnixConn) bool { return verifiedPeer(c, 0) }

func verifiedPeer(c *net.UnixConn, pid int) bool {
	raw, e := c.SyscallConn()
	if e != nil {
		return false
	}
	verified := false
	err := raw.Control(func(fd uintptr) {
		cred, e := unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
		verified = e == nil && int(cred.Uid) == os.Geteuid() && (pid == 0 || int(cred.Pid) == pid)
	})
	return err == nil && verified
}

// The protocol is a two-byte request (version and operation) and one bounded
// response. No user-provided arguments or commands are passed to the core.
func serve(dir string, state *atomic.Value, traffic *atomic.Pointer[Traffic], cancel func() error) (func(), error) {
	return listen(dir, func(c *net.UnixConn) {
		if op := requestOp(c); op != 0 {
			value := state.Load().(State)
			value.Traffic = traffic.Load()
			if op == 2 {
				value.Phase = "Disconnecting"
				if cancel() != nil {
					return
				}
			}
			_ = json.NewEncoder(c).Encode(value)
		}
	})
}

func listen(dir string, handle func(*net.UnixConn)) (func(), error) {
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
				handle(c)
			}
			c.Close()
		}
	}()
	return func() { l.Close(); <-done }, nil
}

func Status(dir string, stop bool) (State, error) {
	op := byte(1)
	if stop {
		op = 2
	}
	return exchange(dir, []byte{1, op})
}

func VerifyDaemon(dir string, pid int) bool {
	if pid <= 1 {
		return false
	}
	state, err := exchangeWithPeer(dir, []byte{1, 1}, pid)
	return err == nil && state.Daemon
}

func exchange(dir string, req []byte) (State, error) {
	return exchangeWithPeer(dir, req, 0)
}

func exchangeWithPeer(dir string, req []byte, pid int) (State, error) {
	stop := len(req) == 2 && req[0] == 1 && req[1] == 2
	path := filepath.Join(dir, socketName)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) && len(req) == 2 && req[1] == 1 {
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
	if !verifiedPeer(c.(*net.UnixConn), pid) {
		return State{}, controlError
	}
	if _, e = c.Write(req); e != nil || c.(*net.UnixConn).CloseWrite() != nil {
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
	if json.Unmarshal(b, &st) != nil || !validStateIdentity(st) || st.FailureCode != 0 && (st.Phase != "Failed" || st.FailureCode < 2 || st.FailureCode > 8) {
		return State{}, controlError
	}
	// The server emits exactly the canonical struct. Refuse duplicate keys,
	// unknown fields, extra frames and non-canonical representations.
	canonical, e := json.Marshal(st)
	if e != nil || !bytes.Equal(bytes.TrimSpace(b), canonical) {
		return State{}, controlError
	}
	if st.Traffic != nil && (st.Traffic.Upload < 0 || st.Traffic.Download < 0 || st.Traffic.Sample.IsZero()) {
		return State{}, controlError
	}
	switch st.Phase {
	case "Reconnecting", "Validating", "Preparing", "Connecting", "Verifying", "Disconnecting", "Disconnected", "Degraded", "Failed":
	case "Connected":
		if st.Verified.IsZero() || st.ConnectedAt.IsZero() || st.Verified.Before(st.ConnectedAt) || st.ProbeMS < 0 || st.Verified.After(time.Now().Add(time.Second)) {
			return State{}, controlError
		}
	default:
		return State{}, controlError
	}
	return st, nil
}

func validStateIdentity(st State) bool {
	if st.Tunnel != "" {
		return st.Tunnel == profiles.Device && st.Daemon && !st.Xray && validID(st.ID) && st.Ports == (Ports{}) && st.Timings == nil && st.ProbeMS == 0 && st.Phase != "Disconnected"
	}
	if st.Daemon && st.Phase == "Disconnected" && st.ID == "" && st.Ports == (Ports{}) {
		return true
	}
	return validID(st.ID) && st.Ports.Validate() == nil
}

func validID(id string) bool {
	if len(id) < 1 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return true
}
