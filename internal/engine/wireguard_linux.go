package engine

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/wireguard"
)

// Ubuntu resolute amd64 wireguard-tools 1.0.20250521-1ubuntu1.
const wgSHA = "8f29ae52cfbd6b394de57a867286cbf19fa4fdae1dbccbf683420511a95efcd4"

func VerifyWireGuard(ctx context.Context, path string) error { return (WireGuard{path}).Verify(ctx) }

var wgError = domain.Fail(domain.Dependency, "WireGuard tool missing, unverified or unavailable. Check the pinned version and device access.")

type WireGuard struct{ Path string }

func (w WireGuard) invoke(parent context.Context, input []byte, args ...string) ([]byte, error) {
	f, e := checkedFile(w.Path, 97648, wgSHA)
	if e != nil {
		return nil, wgError
	}
	defer f.Close()
	ctx, cancel := context.WithTimeout(parent, 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/proc/self/fd/3", args...)
	cmd.ExtraFiles = []*os.File{f}
	cmd.Dir = "/"
	cmd.Env = []string{"LANG=C"}
	cmd.Stdin = bytes.NewReader(input)
	var out bytes.Buffer
	cmd.Stdout = &out
	if e = cmd.Run(); e != nil {
		return nil, wgError
	}
	return out.Bytes(), nil
}
func (w WireGuard) Verify(ctx context.Context) error {
	b, e := w.invoke(ctx, nil, "--version")
	if e != nil || !strings.HasPrefix(string(b), "wireguard-tools v"+WGVersion+" ") {
		return wgError
	}
	return nil
}

// Configure applies a strict config to the caller's freshly created device.
// The network owner is responsible for interface lifetime and routing.
func (w WireGuard) Configure(ctx context.Context, c wireguard.Config) error {
	data, e := c.DeviceConfig()
	if e != nil {
		return e
	}
	defer clear(data)
	_, e = w.invoke(ctx, data, "setconf", "tvxwg0", "/dev/stdin")
	return e
}

type WireGuardStats struct {
	Peers          int
	LastHandshake  time.Time
	Received, Sent uint64
}

func (w WireGuard) Stats(ctx context.Context) (WireGuardStats, error) {
	var s WireGuardStats
	for _, op := range []string{"latest-handshakes", "transfer"} {
		data, e := w.invoke(ctx, nil, "show", "tvxwg0", op)
		if e != nil {
			return WireGuardStats{}, e
		}
		rows := strings.Split(strings.TrimSpace(string(data)), "\n")
		if len(rows) > 64 || s.Peers != 0 && len(rows) != s.Peers {
			return WireGuardStats{}, wgError
		}
		s.Peers = len(rows)
		for _, line := range rows {
			fields := strings.Fields(line)
			if len(fields) != 2 && op == "latest-handshakes" || len(fields) != 3 && op == "transfer" {
				return WireGuardStats{}, wgError
			}
			x, e := strconv.ParseUint(fields[1], 10, 63)
			if e != nil {
				return WireGuardStats{}, wgError
			}
			if op == "transfer" {
				y, e := strconv.ParseUint(fields[2], 10, 63)
				if e != nil {
					return WireGuardStats{}, wgError
				}
				s.Received += x
				s.Sent += y
			} else if x > 0 && int64(x) > s.LastHandshake.Unix() {
				s.LastHandshake = time.Unix(int64(x), 0).UTC()
			}
		}
	}
	return s, nil
}
