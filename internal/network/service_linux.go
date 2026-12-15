package network

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"
	"tunvexa/internal/domain"
	"tunvexa/internal/storage"
)

// Network configuration is service-owned. The client may only request the
// reviewed policy or recovery. Never load a user-supplied path or SSH hint.
type guardConfig struct {
	Version int
	UID     uint32
	SSH     string
	Policy  Policy
}

var denied = domain.Fail(domain.Permission, "Network service authorization failed.")

func readGuardConfig(dir string) (guardConfig, error) {
	var c guardConfig
	canonical, err := filepath.EvalSymlinks(dir)
	var st unix.Stat_t
	if err != nil || canonical != dir || !filepath.IsAbs(dir) || unix.Lstat(dir, &st) != nil ||
		st.Mode != unix.S_IFDIR|0700 || st.Uid != uint32(os.Geteuid()) {
		return c, denied
	}
	data, err := storage.ReadPrivate(filepath.Join(dir, "policy.json"), 8192)
	if err != nil || json.Unmarshal(data, &c) != nil {
		return c, denied
	}
	encoded, err := json.Marshal(c)
	if err != nil || !bytes.Equal(data, encoded) || c.Version != 1 || c.UID == 0 || c.UID == ^uint32(0) {
		return c, denied
	}
	if c.Policy.Confirmation == 0 {
		c.Policy.Confirmation = time.Minute
	}
	if _, err = parseSSH(c.SSH); err != nil || !c.Policy.valid() {
		return c, denied
	}
	return c, nil
}

type guardChannel struct {
	*net.UnixConn
	peer  unix.Ucred
	nonce [16]byte
}

func guardSocket(file *os.File, uid uint32) (*guardChannel, error) {
	fd := int(file.Fd())
	kind, err := unix.GetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_TYPE)
	if err != nil || kind != unix.SOCK_SEQPACKET {
		return nil, denied
	}
	addr, err := unix.Getpeername(fd)
	if _, ok := addr.(*unix.SockaddrUnix); err != nil || !ok {
		return nil, denied
	}
	peer, err := unix.GetsockoptUcred(fd, unix.SOL_SOCKET, unix.SO_PEERCRED)
	if err != nil || peer.Uid != uid || peer.Pid <= 0 ||
		unix.SetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_PASSCRED, 1) != nil {
		return nil, denied
	}
	conn, err := net.FileConn(file)
	if err != nil {
		return nil, denied
	}
	socket, ok := conn.(*net.UnixConn)
	if !ok {
		conn.Close()
		return nil, denied
	}
	return &guardChannel{UnixConn: socket, peer: *peer}, nil
}

// Challenge each request, including renewals, so queued packets cannot
// confirm a future lease. The TUN descriptor only accompanies a successful
// preflight and verified installation.
func (c *guardChannel) challenge(op byte, tun *os.File) error {
	rand.Read(c.nonce[:])
	var rights []byte
	if tun != nil {
		rights = unix.UnixRights(int(tun.Fd()))
	}
	if err := c.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		return err
	}
	n, oob, err := c.WriteMsgUnix(append([]byte{op}, c.nonce[:]...), rights, nil)
	if err != nil || n != 17 || oob != len(rights) {
		return denied
	}
	return nil
}

func (c *guardChannel) receive() (byte, error) {
	var data [17]byte
	// Linux supplies credentials first. Extra rights exceed this buffer,
	// causing MSG_CTRUNC and automatic close of the discarded descriptors.
	oob := make([]byte, unix.CmsgSpace(unix.SizeofUcred))
	n, size, flags, _, err := c.ReadMsgUnix(data[:], oob)
	if err != nil {
		return 0, err
	}
	msgs, err := unix.ParseSocketControlMessage(oob[:size])
	if err != nil || len(msgs) != 1 || flags&(unix.MSG_TRUNC|unix.MSG_CTRUNC) != 0 ||
		n != len(data) || !bytes.Equal(data[1:], c.nonce[:]) {
		return 0, denied
	}
	sender, err := unix.ParseUnixCredentials(&msgs[0])
	if err != nil || *sender != c.peer {
		return 0, denied
	}
	return data[0], nil
}

// ServeGuard handles one inherited connection. The abstract socket is never
// listened on. Its bind reserves a single owner per network namespace even
// when independent service instances have different working directories.
func ServeGuard(ctx context.Context, dir string, socket *os.File, recoveryOnly bool) error {
	cfg, err := readGuardConfig(dir)
	if err != nil {
		return err
	}
	control, err := guardSocket(socket, cfg.UID)
	if err != nil {
		return err
	}
	defer control.Close()
	stop := context.AfterFunc(ctx, func() { control.Close() })
	defer stop()
	if control.challenge(1, nil) != nil || control.SetReadDeadline(time.Now().Add(5*time.Second)) != nil {
		return denied
	}
	op, err := control.receive()
	if err != nil || (op != 'R' && (op != 'S' || recoveryOnly)) || ctx.Err() != nil {
		return denied
	}
	fd, err := unix.Socket(unix.AF_UNIX, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return conflict
	}
	defer unix.Close(fd)
	if unix.Bind(fd, &unix.SockaddrUnix{Name: "@tunvexa.network.owner.v1"}) != nil {
		return conflict
	}
	if op == 'R' {
		found, result := recoverLease(dir)
		status := byte('N')
		if result != nil {
			status = 'F'
		} else if found {
			status = 'K'
		}
		if control.SetWriteDeadline(time.Now().Add(time.Second)) != nil {
			return conflict
		}
		if n, err := control.Write(append([]byte{status}, control.nonce[:]...)); err != nil || n != 17 {
			return conflict
		}
		return result
	}
	err = watch(dir, cfg.Policy, cfg.SSH, control)
	if errors.Is(err, unsafeNetwork) {
		return domain.Fail(domain.Connection, "Network safety checks failed or the lease was revoked.")
	}
	return err
}
