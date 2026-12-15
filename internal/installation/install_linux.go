package installation

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"

	"golang.org/x/sys/unix"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/packaging/linux/systemd"
)

const marker = "Tunvexa user proxy installation v1\n"

var conflict = domain.Fail(domain.Policy, "Installation conflict. Check ownership, permissions, unexpected files and the existing user unit.")
var failed = domain.Fail(domain.Policy, "Installation could not finish. Inspect the private installation and user unit before retrying.")
var absent = domain.Fail(domain.Dependency, "User installation missing. Run install --user --dry-run to review the plan.")

func safe(info os.FileInfo, dir bool) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid() && info.Mode().Perm()&0022 == 0 &&
		(dir && info.IsDir() || !dir && info.Mode().IsRegular() && st.Nlink == 1 && info.Mode()&(os.ModeSetuid|os.ModeSetgid) == 0)
}

// Reject symlinks before descending. Existing parent directories are never chmodded.
func parents(home string, create bool) error {
	for _, part := range []string{"", ".local", ".local/lib", ".config", ".config/systemd", ".config/systemd/user"} {
		dir := filepath.Join(home, part)
		st, e := os.Lstat(dir)
		if os.IsNotExist(e) && part != "" {
			if !create {
				continue
			}
			if os.Mkdir(dir, 0700) != nil {
				return failed
			}
			st, e = os.Lstat(dir)
		}
		if e != nil || !safe(st, true) {
			return conflict
		}
	}
	return nil
}

func exact(file, content string) bool {
	st, e := os.Lstat(file)
	if e != nil || !safe(st, false) || st.Size() != int64(len(content)) {
		return false
	}
	b, e := os.ReadFile(file)
	return e == nil && bytes.Equal(b, []byte(content))
}

func inspect(dir string) (installed, xray bool, err error) {
	info, e := os.Lstat(dir)
	if os.IsNotExist(e) {
		return false, false, nil
	}
	if e != nil || !safe(info, true) || info.Mode().Perm() != 0700 || !exact(filepath.Join(dir, ".managed"), marker) {
		return false, false, conflict
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		return false, false, conflict
	}
	for _, entry := range entries {
		info, e := entry.Info()
		if e != nil || !safe(info, false) {
			return false, false, conflict
		}
		switch entry.Name() {
		case ".managed", "tunvexa", "tunvexa-core":
		case engine.XrayBinary:
			xray = true
		default:
			return false, false, conflict
		}
	}
	return true, xray, nil
}

func copyTo(file, src string) error {
	in, e := os.Open(src)
	if e != nil {
		return failed
	}
	defer in.Close()
	out, e := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if e != nil {
		return failed
	}
	n, e := io.Copy(out, io.LimitReader(in, 50_000_001))
	if e != nil || n < 1 || n > 50_000_000 || out.Sync() != nil {
		out.Close()
		return failed
	}
	if out.Close() != nil {
		return failed
	}
	return nil
}

func rename(old, new string, flag uint) error {
	return unix.Renameat2(unix.AT_FDCWD, old, unix.AT_FDCWD, new, flag)
}

func storeUnit(dir, unit string) error {
	f, e := os.CreateTemp(dir, ".tunvexad-*")
	if e != nil {
		return failed
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(systemd.Unit)
	synced := f.Sync()
	if f.Close() != nil || e != nil || synced != nil || rename(f.Name(), unit, unix.RENAME_NOREPLACE) != nil {
		return failed
	}
	return nil
}

// User never runs systemctl, starts services or opens a vault. Only managed
// files are removed. A failed stage leaves the previous pair in place.
func User(operation, core, source string, dry bool) (Plan, error) {
	plan := Plan{Operation: operation, Result: "Preview only. No changes made."}
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return plan, unsupported
	}
	if e := engine.Unprivileged(); e != nil {
		return plan, e
	}
	home, e := os.UserHomeDir()
	resolved, err := filepath.EvalSymlinks(home)
	if e != nil || err != nil || !filepath.IsAbs(home) || resolved != home || home == "/" {
		return plan, conflict
	}
	lib := filepath.Join(home, ".local/lib")
	units := filepath.Join(home, ".config/systemd/user")
	plan.Directory = filepath.Join(lib, "tunvexa")
	plan.Unit = filepath.Join(units, "tunvexad.service")
	if e = parents(home, false); e != nil {
		return plan, e
	}
	lock, e := os.Open(home)
	if e != nil {
		return plan, conflict
	}
	defer lock.Close()
	if unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB) != nil {
		return plan, conflict
	}
	installed, hasX, e := inspect(plan.Directory)
	if e != nil {
		return plan, e
	}
	_, e = os.Lstat(plan.Unit)
	hasUnit := e == nil
	if hasUnit && (!installed || !exact(plan.Unit, systemd.Unit)) || e != nil && !os.IsNotExist(e) {
		return plan, conflict
	}
	if operation == "uninstall" && !installed && !hasUnit {
		plan.Result = "User installation already absent. No changes made."
		return plan, nil
	}
	if operation != "install" && !installed {
		return plan, absent
	}
	if installed && !dry {
		f, e := os.Open(filepath.Join(plan.Directory, "tunvexa"))
		if e == nil {
			defer f.Close()
			if unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB) != nil {
				return plan, domain.Fail(domain.Policy, "Stop the installed dashboard, sessions and daemon before modifying the installation.")
			}
		} else if !os.IsNotExist(e) {
			return plan, conflict
		}
	}
	switch operation {
	case "install":
		if installed {
			return plan, domain.Fail(domain.Policy, "Already installed. Use repair --user to replace the managed files.")
		}
	case "repair":
	case "uninstall":
		if _, e = os.Lstat(filepath.Join(units, "default.target.wants/tunvexad.service")); !os.IsNotExist(e) {
			return plan, domain.Fail(domain.Policy, "Disable the user service before uninstalling.")
		}
	case "import":
		if e = engine.VerifyXray(source); e != nil {
			return plan, e
		}
		hasX = true
	case "remove":
		if !hasX {
			return plan, domain.Fail(domain.Dependency, "The optional Xray engine is absent.")
		}
		hasX = false
	default:
		return plan, unsupported
	}
	controller := "/proc/self/exe"
	if operation == "import" || operation == "remove" {
		if !hasUnit {
			return plan, conflict
		}
		controller = filepath.Join(plan.Directory, "tunvexa")
		core = filepath.Join(plan.Directory, "tunvexa-core")
		if st, e := os.Lstat(controller); e != nil || st.Mode().Perm() != 0700 {
			return plan, conflict
		}
	}
	if operation != "uninstall" {
		if e = engine.Verify(core); e != nil {
			return plan, e
		}
		if hasX && operation != "import" {
			source = filepath.Join(plan.Directory, engine.XrayBinary)
			if e = engine.VerifyXray(source); e != nil {
				return plan, e
			}
		}
	}
	if dry {
		return plan, nil
	}
	if operation == "uninstall" {
		if hasUnit && os.Remove(plan.Unit) != nil {
			return plan, failed
		}
		if e = removeManaged(plan.Directory); e != nil {
			return plan, e
		}
		plan.Result = "Removed the user installation. Profiles and credentials were preserved."
		return plan, nil
	}
	if e = parents(home, true); e != nil {
		return plan, e
	}
	stage, e := os.MkdirTemp(lib, ".tunvexa-stage-*")
	if e != nil {
		return plan, failed
	}
	defer func() { _ = removeManaged(stage) }()
	if os.WriteFile(filepath.Join(stage, ".managed"), []byte(marker), 0600) != nil {
		return plan, failed
	}
	for _, pair := range [][2]string{{"tunvexa", controller}, {"tunvexa-core", core}, {engine.XrayBinary, source}} {
		if pair[0] == engine.XrayBinary && !hasX {
			continue
		}
		dest := filepath.Join(stage, pair[0])
		if e = copyTo(dest, pair[1]); e != nil {
			return plan, e
		}
		if pair[0] == "tunvexa-core" {
			e = engine.Verify(dest)
		}
		if pair[0] == engine.XrayBinary {
			e = engine.VerifyXray(dest)
		}
		if e != nil {
			return plan, e
		}
	}
	if !hasUnit {
		if e = storeUnit(units, plan.Unit); e != nil {
			return plan, e
		}
	}
	flag := uint(unix.RENAME_NOREPLACE)
	if installed {
		flag = unix.RENAME_EXCHANGE
	}
	if rename(stage, plan.Directory, flag) != nil {
		if !hasUnit && exact(plan.Unit, systemd.Unit) {
			_ = os.Remove(plan.Unit)
		}
		return plan, failed
	}
	plan.Result = "Verified the user installation. Service state and profiles were left unchanged."
	return plan, nil
}

func removeManaged(dir string) error {
	for _, name := range []string{"tunvexa", "tunvexa-core", engine.XrayBinary, ".managed"} {
		if e := os.Remove(filepath.Join(dir, name)); e != nil && !errors.Is(e, os.ErrNotExist) {
			return failed
		}
	}
	if e := os.Remove(dir); e != nil && !os.IsNotExist(e) {
		return failed
	}
	return nil
}

// Hold a shared lease for the lifetime of an installed session, even when
// the command selected a non-default workspace.
func Hold() (func(), error) {
	release := func() {}
	path, e := os.Executable()
	if e != nil {
		return release, failed
	}
	dir := filepath.Dir(path)
	if !exact(filepath.Join(dir, ".managed"), marker) {
		return release, nil
	}
	f, e := os.Open("/proc/self/exe")
	if e != nil {
		return release, failed
	}
	running, e := f.Stat()
	current, statErr := os.Stat(path)
	if e != nil || statErr != nil || !os.SameFile(running, current) || unix.Flock(int(f.Fd()), unix.LOCK_SH|unix.LOCK_NB) != nil {
		f.Close()
		return release, conflict
	}
	return func() { f.Close() }, nil
}
