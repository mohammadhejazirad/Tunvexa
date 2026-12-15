package network

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"time"

	"golang.org/x/sys/unix"
	"tunvexa/internal/domain"
)

const recoveryPath = "/run/tunvexa/network.sock"

// RequestRecovery trusts only a system listener under the root-managed run
// directory. Socket activation leaves the original listener's credentials
// on the client connection. The helper itself runs as a dedicated user.
func RequestRecovery(ctx context.Context) (string, error) {
	unavailable := domain.Fail(domain.Dependency, "The installed network recovery service is unavailable.")
	if os.Getuid() == 0 || os.Getuid() != os.Geteuid() {
		return "", denied
	}
	for _, dir := range []string{"/run", "/run/tunvexa"} {
		var st unix.Stat_t
		if unix.Lstat(dir, &st) != nil {
			return "", unavailable
		}
		if st.Uid != 0 || st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Mode&0022 != 0 {
			return "", denied
		}
	}
	var st unix.Stat_t
	if unix.Lstat(recoveryPath, &st) != nil {
		return "", unavailable
	}
	if st.Uid != 0 || st.Mode != unix.S_IFSOCK|0660 || st.Nlink != 1 {
		return "", denied
	}
	dialer := net.Dialer{Timeout: 3 * time.Second}
	conn, err := dialer.DialContext(ctx, "unixpacket", recoveryPath)
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return "", denied
		}
		return "", unavailable
	}
	defer conn.Close()
	raw, err := conn.(*net.UnixConn).SyscallConn()
	if err != nil {
		return "", denied
	}
	authorized := false
	if raw.Control(func(fd uintptr) {
		peer, e := unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
		authorized = e == nil && peer.Uid == 0 && peer.Pid == 1
	}) != nil || !authorized {
		return "", denied
	}
	return exchangeRecovery(ctx, conn)
}

func exchangeRecovery(ctx context.Context, conn net.Conn) (string, error) {
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	var hello, result [18]byte
	if conn.SetDeadline(time.Now().Add(5*time.Second)) != nil {
		return "", denied
	}
	n, err := conn.Read(hello[:])
	if err != nil || n != 17 || hello[0] != 1 {
		return "", denied
	}
	hello[0] = 'R'
	if n, err = conn.Write(hello[:17]); err != nil || n != 17 {
		return "", conflict
	}
	if conn.SetReadDeadline(time.Now().Add(90*time.Second)) != nil {
		return "", conflict
	}
	n, err = conn.Read(result[:])
	if err != nil || n != 17 || !bytes.Equal(result[1:17], hello[1:17]) {
		return "", domain.Fail(domain.Policy, "Recovery result unknown. Check the network service and preserve the journal.")
	}
	switch result[0] {
	case 'K':
		return "Recovered the service-owned network lease.", nil
	case 'N':
		return "No network recovery journal was present.", nil
	default:
		return "", conflict
	}
}
