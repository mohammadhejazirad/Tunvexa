package installation

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/packaging/linux/systemd"
)

const unitName = "tunvexad.service"

var (
	noManager  = domain.Fail(domain.Dependency, "A running local systemd user manager is required. Check XDG_RUNTIME_DIR or use daemon run.")
	unverified = domain.Fail(domain.Policy, "Cannot verify the user service change. Inspect systemctl --user status tunvexad.service before retrying.")
	wrongUnit  = domain.Fail(domain.Policy, "Use the verified user installation with default XDG paths and an unmodified tunvexad.service.")
)

type manager struct {
	home, runtimeDir, unit string
}

type limitedOutput struct{ bytes.Buffer }

func (w *limitedOutput) Write(p []byte) (int, error) {
	if w.Len()+len(p) > 16384 {
		return 0, unverified
	}
	return w.Buffer.Write(p)
}

func (m manager) run(ctx context.Context, args ...string) (string, error) {
	flags := []string{"--user", "--no-pager", "--no-ask-password"}
	cmd := exec.CommandContext(ctx, "/usr/bin/systemctl", append(flags, args...)...)
	cmd.Dir = "/"
	cmd.Env = []string{"LANG=C", "PATH=/usr/bin", "HOME=" + m.home, "XDG_RUNTIME_DIR=" + m.runtimeDir}
	cmd.WaitDelay = time.Second
	var out limitedOutput
	cmd.Stdout = struct{ io.Writer }{&out}
	if cmd.Run() != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", unverified
	}
	return out.String(), nil
}

func (m manager) read(ctx context.Context) (map[string]string, error) {
	const keys = "FragmentPath,DropInPaths,NeedDaemonReload,MainPID,ActiveState,UnitFileState,LoadState"
	raw, err := m.run(ctx, "show", "--all", "--property="+keys, unitName)
	if err != nil {
		return nil, err
	}
	fields := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSuffix(raw, "\n"), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if _, exists := fields[k]; !ok || exists {
			return nil, wrongUnit
		}
		fields[k] = v
	}
	for _, k := range strings.Split(keys, ",") {
		if _, ok := fields[k]; !ok {
			return nil, wrongUnit
		}
	}
	if fields["FragmentPath"] != m.unit || fields["DropInPaths"] != "" || fields["NeedDaemonReload"] != "no" ||
		fields["LoadState"] != "loaded" || !exact(m.unit, systemd.Unit) {
		return nil, wrongUnit
	}
	return fields, nil
}

// Manage exactly the installed unit's default.target link. A generic disable
// can remove other links created by the administrator or by the user.
func (m manager) autostart(ctx context.Context, enable bool) error {
	dir := filepath.Join(filepath.Dir(m.unit), "default.target.wants")
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) && enable {
		if os.Mkdir(dir, 0700) != nil {
			return conflict
		}
		info, err = os.Lstat(dir)
	}
	if err != nil && !os.IsNotExist(err) || err == nil && !safe(info, true) {
		return conflict
	}
	link := filepath.Join(dir, unitName)
	dst, err := os.Readlink(link)
	if err == nil && dst != m.unit && dst != "../"+unitName || err != nil && !os.IsNotExist(err) {
		return conflict
	}
	present := err == nil
	if enable != present {
		if enable {
			err = os.Symlink(m.unit, link)
		} else {
			err = os.Remove(link)
		}
		if err != nil {
			return conflict
		}
	}
	_, err = m.run(ctx, "daemon-reload")
	if err == nil {
		fields, e := m.read(ctx)
		if e == nil && (enable && fields["UnitFileState"] == "enabled" || !enable && fields["UnitFileState"] == "disabled") {
			return nil
		}
	}
	if enable != present {
		if enable {
			if target, e := os.Readlink(link); e == nil && target == m.unit {
				_ = os.Remove(link)
			}
		} else {
			_ = os.Symlink(dst, link)
		}
		_, _ = m.run(ctx, "daemon-reload")
	}
	return unverified
}

// Service controls only the current account's installed proxy. No workspace,
// unit name, binary path or environment override is taken from a request.
func Service(parent context.Context, op string) (string, error) {
	switch op {
	case "start", "restart", "stop", "enable", "disable":
	default:
		return "", unsupported
	}
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return "", unsupported
	}
	if err := engine.Unprivileged(); err != nil {
		return "", err
	}
	home, err := os.UserHomeDir()
	resolved, e := filepath.EvalSymlinks(home)
	if err != nil || e != nil || !filepath.IsAbs(home) || resolved != home || home == "/" || !domain.Text(home) ||
		parents(home, false) != nil {
		return "", conflict
	}
	for key, path := range map[string]string{"XDG_CONFIG_HOME": ".config", "XDG_DATA_HOME": ".local/share"} {
		if value := os.Getenv(key); value != "" && value != filepath.Join(home, path) {
			return "", wrongUnit
		}
	}
	lock, err := os.Open(home)
	if err != nil {
		return "", conflict
	}
	defer lock.Close()
	if unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB) != nil {
		return "", conflict
	}
	dir := filepath.Join(home, ".local/lib/tunvexa")
	m := manager{home, "/run/user/" + strconv.Itoa(os.Getuid()), filepath.Join(home, ".config/systemd/user", unitName)}
	installed, _, err := inspect(dir)
	if err != nil || !installed || !exact(m.unit, systemd.Unit) {
		return "", wrongUnit
	}
	running, e := os.Stat("/proc/self/exe")
	current, err := os.Lstat(filepath.Join(dir, "tunvexa"))
	if err != nil || e != nil || !os.SameFile(running, current) {
		return "", wrongUnit
	}
	if op != "stop" && op != "disable" {
		if err = engine.Verify(filepath.Join(dir, "tunvexa-core")); err != nil {
			return "", err
		}
	}
	info, err := os.Lstat(m.runtimeDir)
	if err != nil || !safe(info, true) || info.Mode().Perm() != 0700 || os.Getenv("XDG_RUNTIME_DIR") != m.runtimeDir {
		return "", noManager
	}
	ctx, cancel := context.WithTimeout(parent, 25*time.Second)
	defer cancel()
	if _, err := m.run(ctx, "daemon-reload"); err != nil {
		return "", noManager
	}
	before, err := m.read(ctx)
	if err != nil {
		return "", err
	}
	if op == "enable" || op == "disable" {
		if err := m.autostart(ctx, op == "enable"); err != nil {
			return "", err
		}
		if op == "enable" {
			return "User service autostart enabled.", nil
		}
		return "User service autostart disabled.", nil
	}
	if _, err := m.run(ctx, op, unitName); err != nil {
		return "", err
	}
	// Type=exec can report active before the daemon is ready. Require the
	// same PID to answer authenticated IPC in the default workspace.
	for attempt := 0; attempt < 30; attempt++ {
		state, err := m.read(ctx)
		if err != nil {
			return "", err
		}
		pid, e := strconv.Atoi(state["MainPID"])
		if op == "stop" {
			if e == nil && pid == 0 && state["ActiveState"] == "inactive" {
				return "User service stopped.", nil
			}
		} else if e == nil && pid > 1 && state["ActiveState"] == "active" &&
			(op != "restart" || before["MainPID"] != state["MainPID"]) &&
			engine.VerifyDaemon(filepath.Join(home, ".local/share/tunvexa"), pid) {
			return "User service running. Local control verified.", nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return "", unverified
}
