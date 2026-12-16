// Command tunvexa-provision installs the inactive system recovery files.
// Account and administrator policy provisioning are separate operations.
package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"

	"golang.org/x/sys/unix"
)

const (
	helper     = "/usr/libexec/tunvexa-helper"
	units      = "/etc/systemd/system/"
	marker     = "/usr/libexec/.tunvexa-recovery-v1"
	amd64Pin   = "72894a13f09a3247528f79d7731ec90442b26b5891bd1fc3826c8d864786edfc"
	arm64Pin   = "0b9914c993f9b8e33c4b6fd96ee7454202dcd6a9fe8bb2ff47ec006dc919fc56"
	servicePin = "d202ff8c1f28865685418c413672120d690323533bcbef9080639cac0959e7a1"
	socketPin  = "6ecae53ceb0edbbbb514397fdf49af2a4ff3c7ce9894b57cb6af8ef51e847a79"
	limit      = 5_000_000
)

type item struct {
	path    string
	mode    os.FileMode
	content []byte
}

var errConflict = errors.New("unsafe path, unverified payload, active service or conflicting installation")

func trustedParent(path string) bool {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return false
	}
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		var st unix.Stat_t
		if unix.Lstat(dir, &st) != nil || st.Uid != 0 || st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Mode&0022 != 0 {
			return false
		}
		if dir == "/" {
			return true
		}
	}
}

func read(path string, mode os.FileMode) ([]byte, error) {
	if !trustedParent(path) {
		return nil, errConflict
	}
	file, err := os.OpenFile(path, os.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var st unix.Stat_t
	if unix.Fstat(int(file.Fd()), &st) != nil || st.Mode != unix.S_IFREG|uint32(mode) || st.Uid != 0 || st.Gid != 0 || st.Nlink != 1 || st.Size <= 0 || st.Size > limit {
		return nil, errConflict
	}
	b, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || int64(len(b)) != st.Size {
		return nil, errConflict
	}
	return b, nil
}

func payload(src string) ([]item, error) {
	pin := map[string]string{"amd64": amd64Pin, "arm64": arm64Pin}[runtime.GOARCH]
	files := []item{{helper, 0755, nil}, {units + "tunvexa-network@.service", 0644, nil}, {units + "tunvexa-network.socket", 0644, nil}}
	for index, expected := range []string{pin, servicePin, socketPin} {
		file := &files[index]
		b, err := read(filepath.Join(src, filepath.Base(file.path)), file.mode)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != expected {
			return nil, errConflict
		}
		file.content = b
	}
	return append(files, item{marker, 0600, []byte("tunvexa-recovery-v1 " + pin + "\n")}), nil
}

func absent(path string) bool {
	_, err := os.Lstat(path)
	return errors.Is(err, os.ErrNotExist)
}

func (i item) matches() bool {
	b, err := read(i.path, i.mode)
	return err == nil && bytes.Equal(i.content, b)
}

func (i item) put() error {
	f, err := os.CreateTemp(filepath.Dir(i.path), ".tunvexa-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(i.content); err == nil {
		err = f.Chmod(i.mode)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	return unix.Renameat2(unix.AT_FDCWD, f.Name(), unix.AT_FDCWD, i.path, unix.RENAME_NOREPLACE)
}

func apply(items []item, remove, dry bool) (ret error) {
	matched := 0
	for _, i := range items {
		if !trustedParent(i.path) {
			return errConflict
		}
		if !absent(i.path) {
			if !i.matches() {
				return errConflict
			}
			matched++
		}
	}
	if matched != 0 && matched != len(items) {
		return errConflict
	}
	if dry || (remove && matched == 0) || (!remove && matched == len(items)) {
		return nil
	}
	// Keep the ownership marker until the other files are removed.
	if remove {
		slices.Reverse(items[:len(items)-1])
	}
	var done []item
	defer func() {
		if ret == nil {
			return
		}
		for _, i := range slices.Backward(done) {
			if remove {
				ret = errors.Join(ret, i.put())
			} else if i.matches() {
				ret = errors.Join(ret, os.Remove(i.path))
			} else {
				ret = errors.Join(ret, errConflict)
			}
		}
	}()
	for _, i := range items {
		if remove {
			if !i.matches() {
				return errConflict
			}
			if err := os.Remove(i.path); err != nil {
				return err
			}
		} else if err := i.put(); err != nil {
			return err
		}
		done = append(done, i)
		if !remove && !i.matches() {
			return errConflict
		}
	}
	return nil
}

func run(args []string) error {
	if len(args) != 2 || (args[0] != "install" && args[0] != "uninstall") || (args[1] != "--yes" && args[1] != "--dry-run") {
		return errors.New("usage: tunvexa-provision install|uninstall --dry-run|--yes")
	}
	if os.Getuid() != 0 || os.Geteuid() != 0 || os.Getegid() != 0 {
		return errors.New("administrator account required")
	}
	unix.Umask(0077)
	exe, err := os.Executable()
	if err != nil || !trustedParent(exe) || filepath.Dir(exe) == "/usr/libexec" || filepath.Dir(exe) == filepath.Clean(units) {
		return errConflict
	}
	if _, err := read(exe, 0755); err != nil {
		return errConflict
	}
	if !trustedParent(helper) {
		return errConflict
	}
	dir, err := os.Open("/usr/libexec")
	if err != nil {
		return err
	}
	defer dir.Close()
	if unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB) != nil {
		return errConflict
	}
	for _, path := range []string{
		"/run/tunvexa/network.sock", "/var/lib/tunvexa-network/network.json",
		"/run/systemd/system/tunvexa-network.socket", "/run/systemd/system/tunvexa-network@.service",
		"/run/systemd/system/tunvexa-network.socket.d", "/run/systemd/system/tunvexa-network@.service.d",
		"/run/systemd/system/sockets.target.wants/tunvexa-network.socket",
		units + "sockets.target.wants/tunvexa-network.socket", units + "tunvexa-network@.service.d", units + "tunvexa-network.socket.d",
	} {
		if !absent(path) {
			return errConflict
		}
	}
	if args[0] == "install" {
		if err := localIdentities(); err != nil {
			return err
		}
	}
	items, err := payload(filepath.Dir(exe))
	if err != nil {
		return err
	}
	if err = apply(items, args[0] == "uninstall", args[1] == "--dry-run"); err != nil {
		return err
	}
	fmt.Println("Verified recovery files for", args[0], args[1])
	for _, i := range items {
		fmt.Println(i.path)
	}
	fmt.Println("No service activation, account, policy or network changes requested.")
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
