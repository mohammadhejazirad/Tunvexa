package network

import (
	"fmt"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
	"tunvexa/internal/profiles"
)

func FuzzSSHManagement(f *testing.F) {
	f.Add("192.0.2.2 34444 192.0.2.1 43210")
	f.Add("2001:db8::2 12345 2001:db8::1 2200")
	f.Add("::ffff:192.0.2.2 12345 192.0.2.1 22")
	f.Add("192.0.2.2 34444 192.0.2.1 0")
	f.Fuzz(func(t *testing.T, raw string) {
		m, err := parseSSH(raw)
		if err != nil {
			if m != (Management{}) || err.Error() != sshWarning {
				t.Fatal("invalid tuple leaked data")
			}
			return
		}
		if len(raw) > 256 || m.Local.Addr() == m.Remote.Addr() || m.Local.Addr().Is4() != m.Remote.Addr().Is4() {
			t.Fatal("ambiguous management path")
		}
		for _, end := range []netip.AddrPort{m.Local, m.Remote} {
			ip := end.Addr()
			if !ip.IsGlobalUnicast() || ip.Zone() != "" || ip.Is4In6() || end.Port() == 0 {
				t.Fatal("invalid management endpoint")
			}
		}
		canonical := fmt.Sprintf("%s %d %s %d", m.Remote.Addr(), m.Remote.Port(), m.Local.Addr(), m.Local.Port())
		if n, err := parseSSH(canonical); err != nil || n != m {
			t.Fatal("changed management address or port")
		}
		if _, err := parseSSH(canonical + " extra"); err == nil {
			t.Fatal("unexpected management tuple field")
		}
	})
}

func TestApprovalScope(t *testing.T) {
	out := profiles.Outbound{Type: "vless", Server: "192.0.2.2", Port: 443, UUID: "33333333-3333-4333-8333-333333333333", TLS: &profiles.TLS{Enabled: true, SNI: "peer.test"}}
	cfg := guardConfig{Version: 2, UID: 1000, SSH: "192.0.2.2 34444 192.0.2.1 43210",
		Policy:     Policy{Endpoint: netip.MustParseAddrPort("192.0.2.2:443"), MTU: 1400, Carrier: "tcp", Confirmation: time.Minute},
		Activation: &activation{Protocol: "vless", SNI: "peer.test", IPv4: netip.MustParseAddrPort("198.18.1.10:18443"), IPv6: netip.MustParseAddrPort("[2001:db8:1::10]:18443")}}
	o := serviceOffer{Config: cfg, Device: "eth0", Cookie: 1}
	if !o.matches(out) || len(o.id()) != 64 {
		t.Fatal("valid profile refused")
	}
	for _, alter := range []func(*profiles.Outbound){
		func(p *profiles.Outbound) { p.Server = "192.0.2.3" }, func(p *profiles.Outbound) { p.Port++ },
		func(p *profiles.Outbound) { p.TLS = nil }, func(p *profiles.Outbound) { p.TLS = &profiles.TLS{Enabled: true, SNI: "else.test"} },
		func(p *profiles.Outbound) { p.Flow = "xtls-rprx-vision" }, func(p *profiles.Outbound) { p.Transport = &profiles.Transport{Type: "ws"} },
		func(p *profiles.Outbound) { p.Type = "vmess"; p.Security = "auto" },
	} {
		v := out
		alter(&v)
		if o.matches(v) {
			t.Fatal("unapproved profile accepted")
		}
	}
	for _, alter := range []func(*serviceOffer){
		func(v *serviceOffer) { v.Cookie++ }, func(v *serviceOffer) { v.Device = "eth1" },
		func(v *serviceOffer) { v.Snapshot[0]++ }, func(v *serviceOffer) { v.Config.Policy.MTU++ },
		func(v *serviceOffer) { v.Config.UID++ }, func(v *serviceOffer) { v.Config.Policy.Confirmation-- },
	} {
		v := o
		alter(&v)
		if v.id() == o.id() {
			t.Fatal("plan change did not invalidate approval")
		}
	}
	o.Config.Policy.Include = []netip.Prefix{netip.MustParsePrefix("198.18.1.0/24")}
	if o.matches(out) {
		t.Fatal("IPv6 probe outside split routes")
	}
	o.Config.Policy.Include = append(o.Config.Policy.Include, netip.MustParsePrefix("2001:db8:1::/64"))
	if !o.matches(out) {
		t.Fatal("split policy refused")
	}
	o.Config.Policy.Carrier = "tcp+udp"
	if o.matches(out) {
		t.Fatal("additional carrier bypass accepted")
	}
}

func TestManagementProgress(t *testing.T) {
	m, e := parseSSH("192.0.2.2 34444 192.0.2.1 43210")
	if e != nil {
		t.Fatal(e)
	}
	row := "0 0 192.0.2.1:43210 192.0.2.2:34444 sk:aa cubic bytes_received:31 bytes_acked:21\n"
	primary, others, e := streams(m, []byte(row+strings.NewReplacer("34444", "34445", "sk:aa", "sk:bb").Replace(row)))
	if e != nil || primary.cookie != 0xaa || len(others) != 1 {
		t.Fatal("TCP observation")
	}
	proof := managementProof{primary: primary, existing: map[uint64]bool{0xbb: true}}
	live := primary
	live.received++
	if ok, e := proof.check(live, []streamSample{{0xcc, 1, 2}}, time.Second); ok || e != nil {
		t.Fatal("one-way accepted")
	}
	live.acked++
	if ok, e := proof.check(live, others, 2*time.Second); ok || e != nil {
		t.Fatal("existing stream counted as new")
	}
	if ok, e := proof.check(live, []streamSample{{0xcc, 1, 2}}, 3*time.Second); !ok || e != nil {
		t.Fatal("fresh stream rejected")
	}
	if _, e = proof.check(live, nil, 62*time.Second); e == nil {
		t.Fatal("stalled session allowed")
	}
	live.cookie++
	if _, e = proof.check(live, nil, 4*time.Second); e == nil {
		t.Fatal("reused tuple allowed")
	}
	for _, bad := range []string{row + row, row + strings.Replace(row, "192.0.2.2", "192.0.2.3", 1), strings.Replace(row, "sk:aa", "sk:0", 1), strings.Replace(row, "31", "18446744073709551616", 1)} {
		if _, _, e = streams(m, []byte(bad)); e == nil {
			t.Fatal("unsafe observation accepted")
		}
	}
}

func TestTunnelDescriptorBoundary(t *testing.T) {
	for _, count := range []int{0, 1, 2, 8} {
		server, client := socketPair(t, unix.SOCK_SEQPACKET)
		var fds []int
		for range count {
			fds = append(fds, int(server.Fd()))
		}
		var rights []byte
		if count > 0 {
			rights = unix.UnixRights(fds...)
		}
		raw := append([]byte{'T'}, make([]byte, 16)...)
		before, _ := os.ReadDir("/proc/self/fd")
		if err := unix.Sendmsg(int(server.Fd()), raw, rights, nil, 0); err != nil {
			t.Fatal(err)
		}
		var nonce [16]byte
		f, err := receiveDevice(client, &nonce)
		if (err == nil) != (count == 1) {
			t.Fatal("incorrect rights acceptance", count)
		}
		if f != nil {
			flags, e := unix.FcntlInt(f.Fd(), unix.F_GETFD, 0)
			if e != nil || flags&unix.FD_CLOEXEC == 0 {
				t.Fatal("inheritable descriptor")
			}
			f.Close()
		}
		after, _ := os.ReadDir("/proc/self/fd")
		if len(before) != len(after) {
			t.Fatal("descriptor leak")
		}
	}
}

func TestApprovedTunnelCarriers(t *testing.T) {
	for _, profile := range []struct {
		protocol, transport, flow, allowed string
	}{
		{"vless", "", "xtls-rprx-vision", "tcp"}, {"vless", "grpc", "", "tcp"},
		{"vmess", "ws", "", "tcp"}, {"vmess", "httpupgrade", "", "tcp"},
		{"trojan", "", "", "tcp"}, {"trojan", "grpc", "", "tcp"}, {"anytls", "", "", "tcp"},
		{"hysteria2", "", "", "udp"}, {"tuic", "", "", "udp"},
		{"vmess", "", "xtls-rprx-vision", ""}, {"vless", "ws", "xtls-rprx-vision", ""},
		{"vless", "xhttp", "", ""}, {"anytls", "ws", "", ""}, {"tuic", "grpc", "", ""},
		{"trojan", "httpupgrade", "", "tcp"}, {"trojan", "httpupgrade", "xtls-rprx-vision", ""},
		{"trojan", "xhttp", "", ""}, {"socks", "", "", ""}, {"http", "", "", ""},
		{"vless", "", "other", ""}, {"unknown", "", "", ""},
	} {
		a := activation{Protocol: profile.protocol, Transport: profile.transport, Flow: profile.flow}
		for _, carrier := range []string{"tcp", "udp", "tcp+udp", "", "sctp"} {
			if a.permitsCarrier(carrier) != (carrier != "" && carrier == profile.allowed) {
				t.Errorf("wrong carrier decision for %v / %q", profile, carrier)
			}
		}
	}
}

func TestShadowsocksApproval(t *testing.T) {
	a := activation{Protocol: "shadowsocks", Method: "aes-256-gcm", IPv4: netip.MustParseAddrPort("198.18.1.10:18443"), IPv6: netip.MustParseAddrPort("[2001:db8:1::10]:18443")}
	cfg := guardConfig{Version: 2, UID: 1000, SSH: "192.0.2.2 34444 192.0.2.1 43210",
		Policy: Policy{Endpoint: netip.MustParseAddrPort("192.0.2.2:443"), MTU: 1400, Carrier: "tcp+udp", Confirmation: time.Minute}, Activation: &a}
	o := serviceOffer{Config: cfg, Device: "eth0", Cookie: 1}
	out := profiles.Outbound{Type: "shadowsocks", Server: "192.0.2.2", Port: 443, Method: a.Method, Password: "temporary"}
	if !o.matches(out) {
		t.Fatal("approved method refused")
	}
	for _, alter := range []func(*activation){
		func(p *activation) { p.Method = "2022-blake3-aes-128-gcm" },
		func(p *activation) { p.Method = "" },
		func(p *activation) { p.SNI = "example.com" },
		func(p *activation) { p.Transport = "ws" },
		func(p *activation) { p.Protocol = "vless" },
	} {
		changed := a
		alter(&changed)
		o.Config.Activation = &changed
		if o.matches(out) {
			t.Fatal("unexpected method or cross-protocol approval")
		}
	}
	o.Config.Activation = &a
	o.Config.Policy.Carrier = "udp"
	if o.matches(out) {
		t.Fatal("incomplete policy")
	}
}

func TestTrojanHTTPUpgradeApproval(t *testing.T) {
	cfg := guardConfig{
		Version: 2, UID: 1000, SSH: "192.0.2.2 34444 192.0.2.1 43210",
		Policy: Policy{Endpoint: netip.MustParseAddrPort("192.0.2.2:443"), MTU: 1400, Carrier: "tcp", Confirmation: time.Minute},
		Activation: &activation{
			Protocol: "trojan", SNI: "peer.test", Transport: "httpupgrade",
			IPv4: netip.MustParseAddrPort("198.18.1.10:18443"), IPv6: netip.MustParseAddrPort("[2001:db8:1::10]:18443"),
		},
	}
	offer := serviceOffer{Config: cfg, Device: "eth0", Cookie: 1}
	out := profiles.Outbound{Type: "trojan", Server: "192.0.2.2", Port: 443, Password: "temporary",
		TLS: &profiles.TLS{Enabled: true, SNI: "peer.test"}, Transport: &profiles.Transport{Type: "httpupgrade", Path: "/lab"}}
	if !offer.matches(out) {
		t.Fatal("approved Trojan transport refused")
	}
	for _, change := range []func(*profiles.Outbound){
		func(v *profiles.Outbound) { v.TLS = nil },
		func(v *profiles.Outbound) { v.TLS = &profiles.TLS{Enabled: true, SNI: "other.test"} },
		func(v *profiles.Outbound) { v.Transport = nil },
		func(v *profiles.Outbound) { v.Transport = &profiles.Transport{Type: "ws", Path: "/lab"} },
		func(v *profiles.Outbound) { v.Port++ },
	} {
		candidate := out
		change(&candidate)
		if offer.matches(candidate) {
			t.Fatal("unapproved change accepted")
		}
	}
	id := offer.id()
	offer.Config.Activation.Transport = ""
	if offer.id() == id || offer.matches(out) {
		t.Fatal("prior TCP approval covered HTTPUpgrade")
	}
}
