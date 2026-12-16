package network

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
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
	Version    int
	UID        uint32
	SSH        string
	Policy     Policy
	Activation *activation `json:",omitempty"`
}

var denied = domain.Fail(domain.Permission, "Network service authorization failed.")

// Only the standalone namespace coordinator uses a private v1 policy in
// its working directory. Installed service modes have no fallback to it.
func readGuardConfig(dir, mode string) (guardConfig, error) {
	var c guardConfig
	canonical, err := filepath.EvalSymlinks(dir)
	var st unix.Stat_t
	if err != nil || canonical != dir || !filepath.IsAbs(dir) || unix.Lstat(dir, &st) != nil ||
		st.Mode != unix.S_IFDIR|0700 || st.Uid != uint32(os.Geteuid()) {
		return c, denied
	}
	var data []byte
	switch mode {
	case "--system-recovery", "--approved-tunnel":
		if dir != "/var/lib/tunvexa-network" || os.Getegid() == 0 {
			return c, denied
		}
		data, err = readSystemPolicy()
	case "", "--recovery-only":
		if dir == "/var/lib/tunvexa-network" {
			return c, denied
		}
		data, err = storage.ReadPrivate(filepath.Join(dir, "policy.json"), 8192)
	default:
		return c, denied
	}
	if err != nil || json.Unmarshal(data, &c) != nil {
		return c, denied
	}
	encoded, err := json.Marshal(c)
	if err != nil || !bytes.Equal(data, encoded) || !(c.Version == 1 && c.Activation == nil || c.Version == 2 && c.Activation != nil) || c.UID == 0 || c.UID == ^uint32(0) {
		return c, denied
	}
	if c.Policy.Confirmation == 0 {
		c.Policy.Confirmation = time.Minute
	}
	if _, err = parseSSH(c.SSH); err != nil || !c.Policy.valid() || c.Version == 2 && !c.permitted() {
		return c, denied
	}
	return c, nil
}

// Pin each path component before opening its child. A compromised helper
// account can update its lease journal but cannot rewrite its authority.
func readSystemPolicy() ([]byte, error) {
	const flags = unix.O_CLOEXEC | unix.O_NOFOLLOW | unix.O_RDONLY | unix.O_NONBLOCK
	var st unix.Stat_t
	etc, err := unix.Open("/etc", flags|unix.O_DIRECTORY, 0)
	if err != nil {
		return nil, denied
	}
	defer unix.Close(etc)
	if unix.Fstat(etc, &st) != nil || st.Uid != 0 || st.Mode&0022 != 0 {
		return nil, denied
	}
	dir, err := unix.Openat(etc, "tunvexa-network", flags|unix.O_DIRECTORY, 0)
	if err != nil {
		return nil, denied
	}
	defer unix.Close(dir)
	gid := uint32(os.Getegid())
	if unix.Fstat(dir, &st) != nil || st.Uid != 0 || st.Gid != gid || st.Mode != unix.S_IFDIR|0750 {
		return nil, denied
	}
	fd, err := unix.Openat(dir, "policy.json", flags, 0)
	if err != nil {
		return nil, denied
	}
	f := os.NewFile(uintptr(fd), "policy.json")
	defer f.Close()
	if unix.Fstat(fd, &st) != nil || st.Uid != 0 || st.Gid != gid || st.Mode != unix.S_IFREG|0640 || st.Nlink != 1 || st.Size <= 0 || st.Size > 8192 {
		return nil, denied
	}
	data, err := io.ReadAll(io.LimitReader(f, 8193))
	if err != nil || int64(len(data)) != st.Size {
		return nil, denied
	}
	return data, nil
}

type guardChannel struct {
	*net.UnixConn
	snapshot [32]byte
	cookie   uint64
	peer     unix.Ucred
	nonce    [16]byte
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
func ServeGuard(ctx context.Context, dir string, socket *os.File, mode string) error {
	cfg, err := readGuardConfig(dir, mode)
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
	allowed := op == 'R' || op == 'S' && mode == "" && cfg.Version == 1 || op == 'P' && mode == "--approved-tunnel" && cfg.Version == 2
	if err != nil || !allowed || ctx.Err() != nil {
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
	if op == 'P' {
		planned, e := preflight(cfg.Policy, cfg.SSH, cfg.UID)
		if e != nil {
			return e
		}
		proof, e := baseline(planned.Managed)
		if e != nil {
			return e
		}
		offer := serviceOffer{Config: cfg, Snapshot: planned.approvalSnapshot(), Cookie: proof.primary.cookie, Device: planned.ManagementRoute.Dev, Gateway: planned.ManagementRoute.Gateway != ""}
		data, e := json.Marshal(offer)
		if e != nil || len(data) > maxOffer || control.SetDeadline(time.Now().Add(10*time.Second)) != nil {
			return denied
		}
		if n, e := control.Write(data); e != nil || n != len(data) || control.challenge('P', nil) != nil {
			return denied
		}
		op, e = control.receive()
		if e == nil && op == 'D' {
			return nil
		}
		if e != nil || op != 'S' || ctx.Err() != nil {
			return denied
		}
		control.cookie = offer.Cookie
		control.snapshot = offer.Snapshot
	}
	err = watch(dir, cfg.Policy, cfg.SSH, control)
	if err == nil && control.cookie != 0 {
		if !deviceVacant() || control.SetWriteDeadline(time.Now().Add(time.Second)) != nil {
			return conflict
		}
		if n, e := control.Write(append([]byte{'K'}, control.nonce[:]...)); e != nil || n != 17 {
			return conflict
		}
	}
	if errors.Is(err, unsafeNetwork) {
		return domain.Fail(domain.Connection, "Network safety checks failed or the lease was revoked.")
	}
	return err
}
