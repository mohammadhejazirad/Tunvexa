package network

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// Use the installed binary on a kernel PTY in the detached systemd guest.
// Never emit screen contents (a profile label or path could be sensitive).
func TestServiceTerminal(t *testing.T) {
	systemdGuest(t)
	isolated(t)
	pt, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer pt.Close()
	fd := int(pt.Fd())
	number, e := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if e != nil || unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0) != nil {
		t.Fatal("could not unlock guest PTY")
	}
	tty, e := os.OpenFile(fmt.Sprintf("/dev/pts/%d", number), os.O_RDWR|unix.O_NOCTTY, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer tty.Close()
	if e = unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, &unix.Winsize{Row: 32, Col: 120}); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/home/lab/.local/lib/tunvexa/tunvexa", "--data-dir", "/home/lab/vless", "--daemon", "--ascii", "--no-color", "--passphrase-file", "/home/lab/unlock")
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { cancel(); _ = cmd.Wait() }()
	tty.Close()
	expect := func(text, send string) {
		t.Helper()
		buf := make([]byte, 8192)
		var seen []byte
		deadline := time.Now().Add(6 * time.Second)
		for !bytes.Contains(seen, []byte(text)) {
			if time.Now().After(deadline) || len(seen) > 256*1024 {
				for _, hint := range []string{"entries", "subscriptions", "unlocked", "locked", "TUNVEXA", "Review", "PROFILES", "tunnel plan", "Connecting", "Checking", "DISCONNECTED", "Failed", "DAEMON", "TUNNEL", "VERIF", "Network lease", "network service", "cancelled", "Tunnel", "Verifying", "Review cancelled", "Second login"} {
					if bytes.Contains(seen, []byte(hint)) {
						t.Log("observed marker", hint)
					}
				}
				t.Fatal("missing guest screen marker", text)
			}
			polls := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
			if n, e := unix.Poll(polls, 100); e == unix.EINTR || e == nil && n == 0 {
				continue
			} else if e != nil {
				t.Fatal(e)
			}
			n, e := pt.Read(buf)
			if e != nil {
				t.Fatal("terminal closed before marker", text)
			}
			seen = append(seen, buf[:n]...)
		}
		if send != "" {
			if _, err := pt.WriteString(send); err != nil {
				t.Fatal(err)
			}
		}
	}
	expect("subscriptions", "2")
	expect("m Review tunnel plan", "m")
	expect("y Apply tunnel", "\x1b")
	expect("Review cancelled", "m")
	expect("y Apply tunnel", "y")
	expect("Network lease verified", "")
	// The caller checks that both data paths survive the loss of this PTY.
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
}
