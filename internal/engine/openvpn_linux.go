package engine

import (
	"bufio"
	"bytes"
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/openvpn"
)

const ovpnDigest = "06d101129eec1816fe2f79910c292a33da2779e06e073dbc4de295ad6dc93ff6"

var ovpnFailed = domain.Fail(domain.Connection, "OpenVPN setup failed. Verify the pinned tool, certificates, authentication and private management channel.")

func openVPN(path string) (*os.File, error) {
	return checkedFile(path, 998240, ovpnDigest)
}

func verifyOpenVPN() bool {
	f, e := openVPN("/usr/sbin/openvpn")
	if e != nil {
		return false
	}
	f.Close()
	return true
}

// OpenVPN runs the fixed client through an inherited verified descriptor.
// The caller owns addresses, route and data-plane verification. Only the
// management state transition is acknowledged here.
func OpenVPN(ctx context.Context, dir, tool string, raw []byte, ready func()) error {
	cfg, e := openvpn.Render(raw)
	if e != nil {
		return e
	}
	defer clear(cfg)
	f, e := openVPN(tool)
	if e != nil {
		return e
	}
	defer f.Close()
	work, e := os.MkdirTemp(dir, "ovpn-")
	if e != nil {
		return ovpnFailed
	}
	path := filepath.Join(work, "management")
	defer os.Remove(work)
	defer os.Remove(path)
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := command(child, f, "--config")
	cmd.Args = []string{"openvpn", "--config", "stdin", "--management", path, "unix", "--management-hold"}
	cmd.Stdin = bytes.NewReader(cfg)
	if e = cmd.Start(); e != nil {
		return ovpnFailed
	}
	done := make(chan struct{})
	go func() { cmd.Wait(); close(done) }()
	defer func() { cancel(); <-done }()
	deadline := time.Now().Add(15 * time.Second)
	var conn net.Conn
	for time.Now().Before(deadline) {
		conn, e = net.DialTimeout("unix", path, 100*time.Millisecond)
		if e == nil {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-done:
			return ovpnFailed
		case <-time.After(30 * time.Millisecond):
		}
	}
	if conn == nil {
		return ovpnFailed
	}
	defer conn.Close()
	conn.SetDeadline(deadline)
	if !owned(conn.(*net.UnixConn)) {
		return ovpnFailed
	}
	if _, e = conn.Write([]byte("state on\nhold release\n")); e != nil {
		return ovpnFailed
	}
	scan := bufio.NewScanner(conn)
	for scan.Scan() {
		line := scan.Text()
		if strings.HasPrefix(line, ">STATE:") && strings.Contains(line, ",CONNECTED,SUCCESS,") {
			ready()
			select {
			case <-ctx.Done():
				return nil
			case <-done:
				return ovpnFailed
			}
		}
	}
	return ovpnFailed
}
