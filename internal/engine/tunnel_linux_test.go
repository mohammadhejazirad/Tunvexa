package engine

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"strconv"
	"testing"
	"time"

	"tunvexa/internal/profiles"
	"tunvexa/internal/tunnel"
)

// The namespace coordinator retains the original watchdog endpoint and SSH
// client. It can kill an observed worker, but cannot launch its replacement.
func TestGuardedTunnelRestart(t *testing.T) {
	mode := os.Getenv("TVX_TUN_TRIAL")
	if mode == "" {
		t.Skip("requires the isolated TUN coordinator")
	}
	ns, err := os.Readlink("/proc/self/ns/net")
	if err != nil || ns == os.Getenv("TVX_OUTSIDE") || os.Getenv("TVX_OUTSIDE") == "" || Unprivileged() != nil {
		t.Fatal("isolated user namespace required")
	}
	worker, err := openCore(os.Getenv("TUNVEXA_TEST_CORE"))
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	file := func(name string) *os.File {
		n, err := strconv.Atoi(os.Getenv(name))
		if err != nil || n < 3 {
			t.Fatal("missing inherited descriptor")
		}
		f := os.NewFile(uintptr(n), name)
		t.Cleanup(func() { f.Close() })
		return f
	}
	ctl, err := net.FileConn(file("TVX_TUN_CTL"))
	if err != nil {
		t.Fatal(err)
	}
	defer ctl.Close()
	var req profiles.Request
	if json.NewDecoder(io.LimitReader(os.Stdin, 65536)).Decode(&req) != nil {
		t.Fatal("invalid input")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	exchange := func(event tunnel.State, limit time.Time) error {
		data, _ := json.Marshal(event)
		if ctl.SetDeadline(limit) != nil {
			return io.ErrClosedPipe
		}
		if _, err := ctl.Write(data); err != nil {
			return err
		}
		var ack [2]byte
		n, err := ctl.Read(ack[:])
		if err != nil || n != 1 || ack[0] != 'V' {
			return io.ErrUnexpectedEOF
		}
		return nil
	}
	s := tunnel.Session{
		Worker: worker, Device: file("TVX_TUN_FD"), Request: req, AutoReconnect: mode != "manual",
		IPv4: netip.MustParseAddrPort("198.18.1.10:18443"), IPv6: netip.MustParseAddrPort("[2001:db8:1::10]:18443"),
		Confirm: func(c context.Context) error {
			limit, _ := c.Deadline()
			return exchange(tunnel.State{Phase: "Confirm"}, limit)
		},
	}
	var count, retries int
	err = s.Run(ctx, func(st tunnel.State) {
		if exchange(st, time.Now().Add(5*time.Second)) != nil {
			t.Error("lost test controller")
			cancel()
			return
		}
		switch st.Phase {
		case "Connected":
			count++
			if count == 2 && (mode == "restart" || mode == "renew") {
				cancel()
			}
		case "Reconnecting":
			retries++
		}
	})
	switch mode {
	case "renew":
		if !errors.Is(err, context.Canceled) || count != 2 || retries != 0 {
			t.Fatal("periodic verification failed", err)
		}
	case "restart":
		if !errors.Is(err, context.Canceled) || count != 2 || retries != 1 {
			t.Fatal("automatic restart failed", err)
		}
	case "budget":
		if err == nil || count != 4 || retries != 3 {
			t.Fatal("restart budget", err)
		}
	case "denied-renewal":
		if err == nil || count != 1 || retries != 1 {
			t.Fatal("lost lease did not halt restart", err)
		}
	case "manual":
		if err == nil || count != 1 || retries != 0 {
			t.Fatal("unexpected automatic restart")
		}
	case "refuse", "bad-trust":
		if err == nil || count != 0 || retries != 0 {
			t.Fatal("failed verification authorized a restart")
		}
	default:
		t.Fatal("unknown trial")
	}
}
