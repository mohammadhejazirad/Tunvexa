package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/storage"
)

const root = "/system/proxy/"

var (
	conflict     = domain.Fail(domain.Policy, "GNOME proxy settings changed. Inspect the desktop settings before running proxy gnome-restore --yes.")
	inactive     = domain.Fail(domain.Connection, "A verified daemon proxy on 127.0.0.1 without listener authentication is required.")
	occupied     = domain.Fail(domain.Policy, "GNOME proxy settings are already configured or managed. Use proxy env instead.")
	journalError = domain.Fail(domain.Policy, "GNOME proxy recovery record unavailable or invalid. Check the original user workspace.")
)

type lease struct {
	Version      int
	HTTP, SOCKS  int
	ExplicitNone bool
}

type field struct{ name, before, after string }

func (l lease) fields() []field {
	mode := ""
	if l.ExplicitNone {
		mode = "'none'"
	}
	f := []field{{"mode", mode, "'manual'"}}
	for _, name := range []string{"http", "https", "socks"} {
		port := l.HTTP
		if name == "socks" {
			port = l.SOCKS
		}
		f = append(f, field{name + "/host", "", "'127.0.0.1'"}, field{name + "/port", "", strconv.Itoa(port)})
	}
	return f
}

func invoke(ctx context.Context, input, tool string, args ...string) (string, error) {
	child, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(child, "/usr/bin/"+tool, args...)
	cmd.Dir = "/"
	cmd.Env = []string{"LANG=C", "PATH=/usr/bin:/bin", "GSETTINGS_BACKEND=dconf"}
	for _, k := range []string{"HOME", "DBUS_SESSION_BUS_ADDRESS", "XDG_RUNTIME_DIR", "XDG_CONFIG_HOME"} {
		if v := os.Getenv(k); v != "" {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.Output()
	if err != nil || len(out) > 256 {
		return "", unsupported
	}
	return strings.TrimSpace(string(out)), nil
}

func read(ctx context.Context, name string) (string, error) {
	return invoke(ctx, "", "dconf", "read", root+name)
}

func setting(ctx context.Context, op, name string) (string, error) {
	schema := "org.gnome.system.proxy"
	if section, key, found := strings.Cut(name, "/"); found {
		schema += "." + section
		name = key
	}
	return invoke(ctx, "", "gsettings", op, schema, name)
}

// Only claim a disabled configuration with unused endpoints. Never dump a
// subtree, read credentials, change the bypass list, or activate an old FTP proxy.
func (l *lease) preflight(ctx context.Context) error {
	for _, f := range l.fields() {
		v, err := read(ctx, f.name)
		if err != nil {
			return err
		}
		if f.name == "mode" && v == "'none'" {
			l.ExplicitNone = true
		} else if v != "" {
			return occupied
		}
		if w, err := setting(ctx, "writable", f.name); err != nil || w != "true" {
			return occupied
		}
	}
	for k, want := range map[string]string{"mode": "'none'", "http/use-authentication": "false", "ftp/host": "''", "http/host": "''", "https/host": "''", "socks/host": "''"} {
		if v, err := setting(ctx, "get", k); err != nil || v != want {
			return occupied
		}
	}
	return nil
}

func (l lease) apply(ctx context.Context) error {
	var body strings.Builder
	body.WriteString("[/]\nmode='manual'\n")
	for _, f := range l.fields() {
		if proto, _, ok := strings.Cut(f.name, "/"); ok && strings.HasSuffix(f.name, "/port") {
			fmt.Fprintf(&body, "[%s]\nhost='127.0.0.1'\nport=%s\n", proto, f.after)
		}
	}
	if _, err := invoke(ctx, body.String(), "dconf", "load", root); err != nil {
		return err
	}
	for _, f := range l.fields() {
		if v, err := setting(ctx, "get", f.name); err != nil || v != f.after {
			return conflict
		}
	}
	return nil
}

func restore(path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	data, err := storage.ReadPrivate(path, 512)
	var l lease
	if err != nil || json.Unmarshal(data, &l) != nil || l.Version != 1 || l.HTTP < 1024 || l.HTTP > 65535 || l.SOCKS < 1024 || l.SOCKS > 65535 {
		return journalError
	}
	// Refuse to reset another application's edits. Accept already restored
	// keys so interruption between individual resets is recoverable.
	for _, f := range l.fields() {
		v, err := read(ctx, f.name)
		if err != nil || v != f.after && v != f.before {
			return conflict
		}
	}
	for _, f := range l.fields() {
		v, err := read(ctx, f.name)
		if err != nil {
			return conflict
		}
		if v == f.before {
			continue
		}
		if v != f.after {
			return conflict
		}
		if f.before == "" {
			_, err = invoke(ctx, "", "dconf", "reset", root+f.name)
		} else {
			_, err = invoke(ctx, "", "dconf", "write", root+f.name, f.before)
		}
		if err != nil {
			return conflict
		}
		if v, err = read(ctx, f.name); err != nil || v != f.before {
			return conflict
		}
	}
	if v, err := setting(ctx, "get", "mode"); err != nil || v != "'none'" {
		return conflict
	}
	if os.Remove(path) != nil {
		return journalError
	}
	return nil
}

func active(dir string) (engine.State, error) {
	s, err := engine.Status(dir, false)
	if err != nil || !s.Daemon || s.Phase != "Connected" || s.Tunnel != "" || s.Ports.Authenticated || s.Ports.Host() != "127.0.0.1" || s.Ports.Validate() != nil {
		return s, inactive
	}
	return s, nil
}

func gnome(ctx context.Context, dir string, recoverOnly bool) (result error) {
	if err := engine.Unprivileged(); err != nil {
		return err
	}
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" || os.Getenv("DCONF_PROFILE") != "" || os.Getenv("SSH_CONNECTION") != "" || !slices.Contains(strings.Split(strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP")), ":"), "GNOME") {
		return unsupported
	}
	// A per-user lock independent of any daemon data directory.
	home, err := os.UserHomeDir()
	if err != nil {
		return storage.ErrPrivate
	}
	folder := filepath.Join(home, ".local", "state", "tunvexa", "gnome")
	lock, err := storage.Acquire(folder, true)
	if err != nil {
		return err
	}
	defer lock.Close()
	path := filepath.Join(folder, "lease.json")
	if recoverOnly {
		return restore(path)
	}
	if _, err = os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return conflict
	}
	start, err := active(dir)
	if err != nil {
		return err
	}
	l := lease{Version: 1, HTTP: start.Ports.HTTP, SOCKS: start.Ports.SOCKS}
	if err = l.preflight(ctx); err != nil {
		return err
	}
	b, err := json.Marshal(l)
	if err != nil || storage.WriteNew(path, b) != nil {
		return journalError
	}
	d, err := os.Open(folder)
	if err != nil {
		return journalError
	}
	defer d.Close()
	if d.Sync() != nil {
		return journalError
	}
	defer func() {
		if e := restore(path); e != nil {
			result = e
		}
	}()
	// Do not kill dconf halfway through a transaction. Complete read-back
	// under an independent deadline even if the foreground receives SIGINT.
	if ctx.Err() != nil {
		return nil
	}
	commit, cancel := context.WithTimeout(context.WithoutCancel(ctx), 8*time.Second)
	defer cancel()
	if err = l.apply(commit); err != nil {
		return err
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		now, e := active(dir)
		if e != nil || !now.ConnectedAt.Equal(start.ConnectedAt) || now.Ports != start.Ports || now.ID != start.ID {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}
