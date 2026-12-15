package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"

	"golang.org/x/sys/unix"
	"tunvexa/internal/domain"
)

// Linux amd64 and arm64, tools/core/go.mod and build.sh. Changing the build requires
// reviewing its provenance and regenerating the digest and integration evidence.
func openCore(path string) (*os.File, error) {
	if runtime.GOARCH == "arm64" {
		return verifyLinuxFile(path, 22151328, "004be49440bf82630ed623613b28f7aab59009e5ca2ebc364e9bd17bd4392559")
	}
	return checkedFile(path, 24047776, "ef0c76066850d6dc1e39b7a0e1be3432e01e8b8307b2eecaf2d6e8f357943b70")
}
func checkedFile(path string, size int64, expected string) (*os.File, error) {
	if runtime.GOARCH != "amd64" {
		return nil, unavailable
	}
	return verifyLinuxFile(path, size, expected)
}

// Callers must select an exact pin for the current Linux architecture first.
func verifyLinuxFile(path string, size int64, expected string) (*os.File, error) {
	if !filepath.IsAbs(path) {
		return nil, missing
	}
	f, err := os.OpenFile(path, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, missing
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode()&0111 == 0 || info.Mode()&0022 != 0 || info.Mode()&(os.ModeSetuid|os.ModeSetgid) != 0 || info.Size() != size {
		f.Close()
		return nil, untrusted
	}
	uid := int(info.Sys().(*syscall.Stat_t).Uid)
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil || uid != os.Getuid() && uid != 0 || hex.EncodeToString(h.Sum(nil)) != expected {
		f.Close()
		return nil, untrusted
	}
	return f, nil
}
func command(ctx context.Context, f *os.File, op string) *exec.Cmd {
	// Retain the identity of the checked file across exec, even if renamed.
	cmd := exec.CommandContext(ctx, "/proc/self/fd/3", op, "-c", "stdin")
	cmd.ExtraFiles = []*os.File{f}
	cmd.Dir = "/"
	cmd.Env = []string{"LANG=C"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	return cmd
}
func Unprivileged() error {
	if os.Geteuid() == 0 || os.Getuid() != os.Geteuid() {
		return domain.Fail(domain.Permission, "Run the portable client as an unprivileged user.")
	}
	return nil
}

func openXray(path string) (*os.File, error) {
	f, e := checkedFile(path, 32333984, "c5e23c36992691134dc26681527b92ee31f16fc11d0e19522e30c32ab95c389e")
	if e == missing {
		return nil, domain.Fail(domain.Dependency, "XHTTP needs the verified tunvexa-xray binary beside tunvexa-core. Build the locked optional engine.")
	}
	return f, e
}
