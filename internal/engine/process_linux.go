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

// Linux amd64, tools/core/go.mod and build.sh. Changing the build requires
// reviewing its provenance and regenerating the digest and integration evidence.
const digest = "3fcdf17ad40dd844e914b4268efe951383659078290510974cd81dae4200f7c2"

func openCore(path string) (*os.File, error) {
	return checkedFile(path, 24035488, digest)
}
func checkedFile(path string, size int64, expected string) (*os.File, error) {
	if runtime.GOARCH != "amd64" {
		return nil, unavailable
	}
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
