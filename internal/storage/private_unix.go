//go:build linux || darwin

package storage

import (
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

const safeOpen = unix.O_NOFOLLOW | unix.O_NONBLOCK

func private(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(stat.Uid) == os.Geteuid() && info.Mode().Perm()&0077 == 0 && (info.IsDir() || info.Mode().IsRegular() && stat.Nlink == 1)
}
func lock(f *os.File) error { return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB) }
