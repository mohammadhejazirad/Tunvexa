package network

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func TestManagementIdentity(t *testing.T) {
	for _, raw := range []string{"", "10.1.1.2 1 10.1.1.1", "127.0.0.1 33 10.0.0.1 22", "10.1.1.2 0 10.1.1.1 22", "10.1.1.2 33 10.1.1.1 65536", "10.1.1.2 32 10.1.1.1 22\n", "fd00::1 32 10.0.0.1 22", "10.0.0.2 321 10.0.0.2 123"} {
		if _, e := parseSSH(raw); e == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	for _, raw := range []string{"192.0.2.2 33333 192.0.2.1 43210", "fd00::1 33333 fd00::2 43210"} {
		if m, e := parseSSH(raw); e != nil || m.Local.Port() != 43210 {
			t.Fatal(e)
		}
	}
	t.Setenv("SSH_CONNECTION", "192.0.2.2 1 192.0.2.1 44444")
	if _, e := Preview(); e == nil {
		t.Fatal("unverified management path")
	}
}
func TestNetworkPolicy(t *testing.T) {
	p := Policy{Endpoint: netip.MustParseAddrPort("192.0.2.2:443"), MTU: 1400, Confirmation: time.Minute}
	if !p.valid() {
		t.Fatal("valid policy")
	}
	for _, carrier := range []string{"udp", "tcp", "tcp+udp", "tcp udp", "any", "udp\naccept"} {
		p.Carrier = carrier
		if p.valid() != (carrier == "udp" || carrier == "tcp" || carrier == "tcp+udp") {
			t.Fatal("carrier policy")
		}
	}
	p.Carrier = ""
	p.Include = []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("10.1.1.0/24")}
	if p.valid() {
		t.Fatal("overlap")
	}
	p.Include = nil
	p.MTU = 1279
	if p.valid() {
		t.Fatal("unsafe MTU")
	}
}

func isolated(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("TVX_LAB_DIR")
	if dir == "" {
		t.Skip("run make network in disposable namespaces")
	}
	ns, e := os.Readlink("/proc/self/ns/net")
	if e != nil || ns == os.Getenv("TVX_OUTSIDE") || os.Getenv("TVX_OUTSIDE") == "" || os.Geteuid() == 0 {
		t.Fatal("isolation required")
	}
	if _, err := net.InterfaceByName("tvxlab"); err != nil {
		t.Fatal("lab veth absent")
	}
	return dir
}

func TestNamespaceGuard(t *testing.T) {
	dir := isolated(t)
	mode := os.Getenv("TVX_TRIAL")
	if n, ok := strings.CutPrefix(mode, "checkpoint-"); ok {
		crashAtCheckpoint(t, dir, n)
		return
	}
	if mode == "reject-journal" {
		if !errors.Is(Recover(dir), conflict) {
			t.Fatal("untrusted journal accepted")
		}
		return
	}
	if mode == "recover" {
		if e := Recover(dir); e != nil {
			t.Fatal(e)
		}
		return
	}
	fd, e := strconv.Atoi(os.Getenv("TVX_FD"))
	if e != nil {
		t.Fatal(e)
	}
	f := os.NewFile(uintptr(fd), "lease")
	c, e := net.FileConn(f)
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	p := Policy{Endpoint: netip.MustParseAddrPort("192.0.2.2:14443"), MTU: 1400}
	switch mode {
	case "vision":
		p.Endpoint = netip.MustParseAddrPort("192.0.2.2:14445")
	case "trojan":
		p.Endpoint = netip.MustParseAddrPort("192.0.2.2:14446")
	case "anytls":
		p.Endpoint = netip.MustParseAddrPort("192.0.2.2:14447")
	case "hysteria2":
		p.Endpoint, p.Carrier = netip.MustParseAddrPort("192.0.2.2:14448"), "udp"
	case "tuic":
		p.Endpoint, p.Carrier = netip.MustParseAddrPort("192.0.2.2:14449"), "udp"
	case "shadowsocks":
		p.Endpoint, p.Carrier = netip.MustParseAddrPort("192.0.2.2:14450"), "tcp+udp"
	case "ss2022":
		p.Endpoint, p.Carrier = netip.MustParseAddrPort("192.0.2.2:14451"), "tcp+udp"
	}
	for i, protocol := range []string{"vless", "vmess", "trojan"} {
		for j, kind := range []string{"ws", "grpc", "httpupgrade"} {
			if mode == protocol+"-"+kind {
				p.Endpoint = netip.AddrPortFrom(p.Endpoint.Addr(), uint16(14452+3*i+j))
			}
		}
	}
	if mode == "timeout" {
		p.Confirmation = 2 * time.Second
	}
	if mode == "split" {
		p.Endpoint = netip.MustParseAddrPort("192.0.2.2:14444")
		p.Include = []netip.Prefix{netip.MustParsePrefix("198.18.1.0/24"), netip.MustParsePrefix("2001:db8:1::/64")}
	}
	e = Watch(dir, p, c.(*net.UnixConn))
	if mode == "blocked-restart" {
		if !errors.Is(e, conflict) {
			t.Fatal("expected blocked restart", e)
		}
	} else if mode == "timeout" || mode == "eof" || mode == "gateway" || mode == "dns" || mode == "ssh-loss" || mode == "link-down" || mode == "address" || mode == "foreign-rule" {
		if !errors.Is(e, unsafeNetwork) {
			t.Fatal("expected revoked lease", e)
		}
	} else if mode == "conflict" {
		if !errors.Is(e, conflict) {
			t.Fatal("expected conflict", e)
		}
	} else if e != nil {
		t.Fatal(e)
	}
}

// A key-authenticated SSH echo service for management reachability checks.
// Only one constant exec request is accepted. No shell is started.
func TestNamespaceSSH(t *testing.T) {
	dir := isolated(t)
	key, e := os.ReadFile(filepath.Join(dir, "identity.pub"))
	if e != nil {
		t.Fatal(e)
	}
	authorized, _, _, _, e := ssh.ParseAuthorizedKey(key)
	if e != nil {
		t.Fatal(e)
	}
	config := &ssh.ServerConfig{PublicKeyCallback: func(m ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
		if m.User() == "lab" && ssh.FingerprintSHA256(k) == ssh.FingerprintSHA256(authorized) {
			return &ssh.Permissions{}, nil
		}
		return nil, os.ErrPermission
	}}
	_, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	signer, e := ssh.NewSignerFromKey(priv)
	if e != nil {
		t.Fatal(e)
	}
	config.AddHostKey(signer)
	l, e := net.Listen("tcp4", "192.0.2.1:43210")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	if e = os.WriteFile(filepath.Join(dir, "known_hosts"), append([]byte("[192.0.2.1]:43210 "), ssh.MarshalAuthorizedKey(signer.PublicKey())...), 0600); e != nil {
		t.Fatal(e)
	}
	for {
		conn, e := l.Accept()
		if e != nil {
			t.Fatal(e)
		}
		go func() {
			defer conn.Close()
			c, chans, requests, e := ssh.NewServerConn(conn, config)
			if e != nil {
				return
			}
			defer c.Close()
			go ssh.DiscardRequests(requests)
			for ch := range chans {
				if ch.ChannelType() != "session" {
					ch.Reject(ssh.Prohibited, "session required")
					continue
				}
				stream, reqs, e := ch.Accept()
				if e != nil {
					return
				}
				defer stream.Close()
				for r := range reqs {
					var v struct{ Command string }
					if r.Type != "exec" || ssh.Unmarshal(r.Payload, &v) != nil || v.Command != "verify" {
						r.Reply(false, nil)
						continue
					}
					r.Reply(true, nil)
					io.Copy(stream, stream)
					stream.SendRequest("exit-status", false, ssh.Marshal(struct{ Code uint32 }{0}))
					return
				}
			}
		}()
	}
}
