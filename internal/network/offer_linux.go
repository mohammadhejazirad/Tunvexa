package network

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/netip"
	"time"

	"tunvexa/internal/profiles"
)

// Version 2 has a deliberately narrow transport contract. No user-supplied
// resolver, route, firewall expression, server command or secret goes to the
// service. It offers a previously approved policy to the authorized UID.
type activation struct {
	Protocol, SNI string
	IPv4, IPv6    netip.AddrPort
	Transport     string `json:",omitempty"`
	Flow          string `json:",omitempty"`
	Method        string `json:",omitempty"`
}

// The outer carrier is a firewall exception. Only one protocol and carrier
// pair can be approved, independently of what the user profile requests.
func (a activation) permitsCarrier(carrier string) bool {
	if a.Protocol == "shadowsocks" {
		return carrier == "tcp+udp" && a.Transport == "" && a.Flow == "" && a.SNI == "" &&
			(a.Method == "aes-256-gcm" || a.Method == "2022-blake3-aes-128-gcm")
	}
	if a.Method != "" {
		return false
	}
	if a.Flow != "" {
		return a.Protocol == "vless" && a.Flow == "xtls-rprx-vision" && a.Transport == "" && carrier == "tcp"
	}
	switch a.Protocol {
	case "vless", "vmess", "trojan":
		switch a.Transport {
		case "", "ws", "grpc":
			return carrier == "tcp"
		case "httpupgrade":
			// Stock Trojan HTTPUpgrade has an unresolved interop failure.
			return a.Protocol != "trojan" && carrier == "tcp"
		}
	case "anytls":
		return a.Transport == "" && carrier == "tcp"
	case "hysteria2", "tuic":
		return a.Transport == "" && carrier == "udp"
	}
	return false
}

type serviceOffer struct {
	Config   guardConfig
	Cookie   uint64
	Device   string
	Gateway  bool
	Snapshot [32]byte
}

const maxOffer = 16384

func (c guardConfig) permitted() bool {
	a, p := c.Activation, c.Policy
	if a == nil || c.Version != 2 || !p.valid() || p.Confirmation > time.Minute ||
		!a.permitsCarrier(p.Carrier) || a.Protocol != "shadowsocks" && !profiles.Host(a.SNI) {
		return false
	}
	m, err := parseSSH(c.SSH)
	if err != nil {
		return false
	}
	for i, target := range []netip.AddrPort{a.IPv4, a.IPv6} {
		addr := target.Addr()
		if target.Port() == 0 || !addr.IsGlobalUnicast() || addr.Is4In6() || addr.Zone() != "" ||
			addr.Is4() != (i == 0) || addr == p.Endpoint.Addr() || addr == m.Local.Addr() || addr == m.Remote.Addr() {
			return false
		}
		covered := len(p.Include) == 0
		for _, prefix := range p.Include {
			covered = covered || prefix.Contains(addr)
		}
		if !covered {
			return false
		}
	}
	return true
}

func (o serviceOffer) matches(out profiles.Outbound) bool {
	c := o.Config
	if !c.permitted() || o.Cookie == 0 || !deviceName.MatchString(o.Device) || out.Validate() != nil {
		return false
	}
	a := c.Activation
	if out.Type != a.Protocol || out.Server != c.Policy.Endpoint.Addr().String() || out.Port != c.Policy.Endpoint.Port() {
		return false
	}
	if a.Protocol == "shadowsocks" {
		return out.Method == a.Method && out.TLS == nil && out.Transport == nil
	}
	transport := ""
	if out.Transport != nil {
		transport = out.Transport.Type
	}
	return (out.Type != "vmess" || out.Security == "auto") &&
		transport == a.Transport && out.Flow == a.Flow && out.TLS != nil && out.TLS.Enabled && out.TLS.SNI == a.SNI &&
		out.TLS.Reality == nil && out.TLS.UTLS == nil && len(out.TLS.ALPN) == 0
}

func (o serviceOffer) id() string {
	b, err := json.Marshal(o)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// The approval covers the live route decisions, policy rules, DNS and
// firewall too. A changed gateway or resolver requires a fresh dry run.
func (l *lease) approvalSnapshot() [32]byte {
	h := sha256.New()
	enc := json.NewEncoder(h)
	_ = enc.Encode(l.ManagementRoute)
	_ = enc.Encode(l.PeerRoute)
	_ = enc.Encode(l.Before)
	return [32]byte(h.Sum(nil))
}
