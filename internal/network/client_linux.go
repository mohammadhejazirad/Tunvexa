package network

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"time"

	"golang.org/x/sys/unix"
	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

type serviceClient struct {
	*net.UnixConn
	offer serviceOffer
	nonce [16]byte
}

// Use recvmsg for the descriptor transfer only. The runtime uses
// MSG_CMSG_CLOEXEC on Linux. Reject truncated and extra descriptors and
// close everything delivered even when the envelope is invalid.
func receiveDevice(c *net.UnixConn, nonce *[16]byte) (*os.File, error) {
	var b [17]byte
	oob := make([]byte, unix.CmsgSpace(4))
	n, size, flags, _, err := c.ReadMsgUnix(b[:], oob)
	if err != nil {
		return nil, unsafeNetwork
	}
	messages, err := unix.ParseSocketControlMessage(oob[:size])
	var fds []int
	for _, msg := range messages {
		rights, e := unix.ParseUnixRights(&msg)
		if e != nil {
			err = e
		}
		fds = append(fds, rights...)
	}
	if err != nil || len(messages) != 1 || len(fds) != 1 || n != 17 || b[0] != 'T' || flags&(unix.MSG_TRUNC|unix.MSG_CTRUNC) != 0 {
		for _, fd := range fds {
			unix.Close(fd)
		}
		return nil, denied
	}
	copy(nonce[:], b[1:])
	return os.NewFile(uintptr(fds[0]), "tunnel"), nil
}

func (c *serviceClient) reply(op byte) error {
	n, e := c.Write(append([]byte{op}, c.nonce[:]...))
	if n != 17 || e != nil {
		return unsafeNetwork
	}
	return nil
}

func (c *serviceClient) read(op byte) error {
	var msg [18]byte
	n, e := c.Read(msg[:])
	if e != nil || n != 17 || msg[0] != op {
		return unsafeNetwork
	}
	copy(c.nonce[:], msg[1:17])
	return nil
}

func (c *serviceClient) negotiate(out profiles.Outbound) error {
	if c.SetDeadline(time.Now().Add(12*time.Second)) != nil || c.read(1) != nil || c.reply('P') != nil {
		return denied
	}
	b := make([]byte, maxOffer+1)
	n, e := c.Read(b)
	if e != nil || n > maxOffer || json.Unmarshal(b[:n], &c.offer) != nil || c.read('P') != nil {
		return unsafeNetwork
	}
	canonical, err := json.Marshal(c.offer)
	if err != nil || !bytes.Equal(b[:n], canonical) || c.offer.Config.UID != uint32(os.Getuid()) || !c.offer.matches(out) {
		return domain.Fail(domain.Policy, "The profile does not match the approved tunnel policy.")
	}
	return nil
}

func reviewed(ctx context.Context, out profiles.Outbound) (*serviceClient, error) {
	conn, err := dialService(ctx, domain.Fail(domain.Dependency, "The installed network service is unavailable."))
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	c := &serviceClient{UnixConn: conn}
	if err = c.negotiate(out); err != nil {
		conn.Close()
		return nil, err
	}
	return c, nil
}

// ReviewTunnel never sends an activation frame. Only a restricted plan,
// without the SSH tuple, endpoint or health addresses, crosses the UI boundary.
func ReviewTunnel(ctx context.Context, out profiles.Outbound) (Plan, error) {
	c, e := reviewed(ctx, out)
	if e != nil {
		return Plan{}, e
	}
	defer c.Close()
	// Wait for the read-only service instance to release the namespace
	// lock before the daemon negotiates its independent connection.
	var end [1]byte
	if c.reply('D') != nil {
		return Plan{}, denied
	}
	if n, err := c.Read(end[:]); n != 0 || err != io.EOF {
		return Plan{}, denied
	}
	o := c.offer
	p := o.Config.Policy
	m, _ := parseSSH(o.Config.SSH)
	current, err := parseSSH(os.Getenv("SSH_CONNECTION"))
	if err != nil || current != m {
		return Plan{}, unsafeNetwork
	}
	routes := "Full IPv4 and IPv6 tunnel. Preserve management replies."
	if len(p.Include) > 0 {
		routes = fmt.Sprintf("Split tunnel with %d approved prefixes and DNS routes. Other traffic may go directly.", len(p.Include))
	}
	if out.Type == "shadowsocks" {
		routes += fmt.Sprintf(" Peer exception for this user only, Shadowsocks %s without TLS, carrier %s.", out.Method, p.Carrier)
	} else {
		routes += fmt.Sprintf(" Peer exception for this user only, %s over %s, carrier %s.", out.Type, out.Network(), p.Carrier)
	}
	if out.Flow != "" {
		routes += " Flow " + out.Flow + "."
	}
	return Plan{
		Interface: profiles.Device, MTU: p.MTU, Approval: o.id(), Confirmation: int(p.Confirmation / time.Second),
		ManagementPort: m.Local.Port(), ManagementDevice: o.Device, Gateway: o.Gateway,
		Management: "Keep the original SSH stream active and open another SSH login from the same address during verification.",
		Routes:     routes, DNS: "Route current remote resolvers over the tunnel. Reject resolver changes.",
		Firewall: "Temporary nftables output policy. Roll back on loss of the lease. No always-on protection.",
		Probes:   "HTTPS over both IP families to service-approved addresses.",
		Service:  "Service preflight passed. Activation requires a separate confirmed daemon request.",
		Blockers: []string{},
	}, nil
}

type Grant struct {
	Device  *os.File
	Request profiles.Request
	Targets activation
	Confirm func(context.Context) error
}

// WithTunnel runs the unprivileged supervisor for exactly one service lease.
// One reader detects watchdog death even while no probe is in progress.
func WithTunnel(ctx context.Context, out profiles.Outbound, id string, run func(context.Context, Grant) error) error {
	c, e := reviewed(ctx, out)
	if e != nil {
		return e
	}
	defer c.Close()
	if id == "" || id != c.offer.id() || ctx.Err() != nil {
		return denied
	}
	cfg := c.offer.Config
	request := profiles.Request{MTU: uint16(cfg.Policy.MTU), Out: out}
	config, e := request.Configuration()
	clear(config)
	if e != nil {
		return e
	}
	if c.SetDeadline(time.Now().Add(15*time.Second)) != nil || c.reply('S') != nil {
		return conflict
	}
	device, e := receiveDevice(c.UnixConn, &c.nonce)
	if e != nil {
		return conflict
	}
	defer device.Close()
	if c.SetDeadline(time.Time{}) != nil {
		return conflict
	}
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	responses := make(chan [17]byte)
	done := make(chan struct{})
	defer close(done)
	go func() {
		defer cancel()
		defer close(responses)
		for {
			var packet [18]byte
			n, e := c.Read(packet[:])
			if e != nil || n != 17 {
				return
			}
			select {
			case responses <- [17]byte(packet[:17]):
			case <-done:
				return
			}
		}
	}()
	confirm := func(check context.Context) error {
		if check.Err() != nil || c.SetWriteDeadline(time.Now().Add(time.Second)) != nil || c.reply('C') != nil {
			return denied
		}
		select {
		case msg, ok := <-responses:
			if !ok || msg[0] != 'V' && msg[0] != 'W' || bytes.Equal(msg[1:], c.nonce[:]) {
				return denied
			}
			copy(c.nonce[:], msg[1:])
			if msg[0] == 'W' {
				return ErrAwaitingManagement
			}
			return nil
		case <-time.After(4 * time.Second):
			return denied
		}
	}
	e = run(child, Grant{Device: device, Request: request, Targets: *cfg.Activation, Confirm: confirm})
	if device.Close() != nil || c.SetWriteDeadline(time.Now().Add(time.Second)) != nil || c.reply('D') != nil {
		return conflict
	}
	select {
	case ack, ok := <-responses:
		if ok && ack[0] == 'K' && bytes.Equal(ack[1:], c.nonce[:]) {
			return e
		}
	case <-time.After(30 * time.Second):
	}
	return conflict
}

var ErrAwaitingManagement = domain.Fail(domain.Policy, "Waiting for traffic on the original SSH connection and a fresh management connection.")
