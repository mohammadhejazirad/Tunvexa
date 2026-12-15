// Package wireguard reduces local wg-quick files to typed settings. Neither
// wg-quick nor imported commands are executed. Config and Peer are secret.
package wireguard

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"tunvexa/internal/domain"
)

type Config struct {
	PrivateKey string
	Addresses  []netip.Prefix
	DNS        []netip.Addr
	MTU        uint16
	ListenPort uint16
	Peers      []Peer
}
type Peer struct {
	PublicKey, PresharedKey string
	Endpoint                netip.AddrPort
	AllowedIPs              []netip.Prefix
	PersistentKeepalive     uint16
}

var invalid = domain.Fail(domain.Invalid, "Invalid WireGuard profile. Check keys, address prefixes, IP endpoints and duplicate settings.")
var unsupported = domain.Fail(domain.Unsupported, "Unsupported WireGuard configuration. Use numeric endpoints, static settings and no hooks or scripts.")

func key(s string) bool {
	b, e := base64.StdEncoding.Strict().DecodeString(s)
	defer clear(b)
	return len(s) == 44 && e == nil && len(b) == 32 && !bytes.Equal(b, make([]byte, 32))
}
func unicast(a netip.Addr) bool { return a.IsGlobalUnicast() && !a.Is4In6() && a.Zone() == "" }

func (c Config) Validate() error {
	if !key(c.PrivateKey) || len(c.Addresses) == 0 || len(c.Addresses) > 16 || len(c.Peers) == 0 || len(c.Peers) > 64 || len(c.DNS) > 8 || c.MTU < 1280 || c.MTU > 9000 {
		return invalid
	}
	for i, p := range c.Addresses {
		if !p.IsValid() || !unicast(p.Addr()) || p.Bits() == 0 || slices.Contains(c.Addresses[:i], p) {
			return invalid
		}
	}
	for i, a := range c.DNS {
		if !unicast(a) || slices.Contains(c.DNS[:i], a) {
			return invalid
		}
	}
	seen := map[string]bool{}
	routes := map[netip.Prefix]bool{}
	for _, p := range c.Peers {
		if !key(p.PublicKey) || seen[p.PublicKey] || p.PresharedKey != "" && !key(p.PresharedKey) || !unicast(p.Endpoint.Addr()) || p.Endpoint.Port() == 0 || len(p.AllowedIPs) == 0 {
			return invalid
		}
		seen[p.PublicKey] = true
		for _, prefix := range p.AllowedIPs {
			if !prefix.IsValid() || prefix.Addr().Is4In6() || prefix != prefix.Masked() || routes[prefix] || len(routes) >= 1024 {
				return invalid
			}
			routes[prefix] = true
		}
	}
	return nil
}

func Parse(b []byte) (Config, error) {
	if len(b) == 0 || len(b) > 256<<10 || !utf8.Valid(b) {
		return Config{}, invalid
	}
	c := Config{MTU: 1420}
	var p *Peer
	var keys map[string]bool
	for _, line := range strings.Split(string(b), "\n") {
		raw, _, _ := strings.Cut(strings.TrimSuffix(line, "\r"), "#")
		if len(line) > 8192 || !domain.Text(strings.ReplaceAll(raw, "\t", " ")) {
			return Config{}, invalid
		}
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		switch raw {
		case "[Interface]":
			if keys != nil {
				return Config{}, invalid
			}
			keys = map[string]bool{}
			continue
		case "[Peer]":
			if keys == nil || len(c.Peers) >= 64 {
				return Config{}, invalid
			}
			keys = map[string]bool{}
			c.Peers = append(c.Peers, Peer{})
			p = &c.Peers[len(c.Peers)-1]
			continue
		}
		name, v, ok := strings.Cut(raw, "=")
		name, v = strings.TrimSpace(name), strings.TrimSpace(v)
		if !ok || v == "" || keys == nil || keys[name] {
			return Config{}, invalid
		}
		keys[name] = true
		if p != nil {
			name = "Peer." + name
		}
		switch name {
		case "PrivateKey":
			c.PrivateKey = v
		case "Peer.PublicKey":
			p.PublicKey = v
		case "Peer.PresharedKey":
			p.PresharedKey = v
		case "MTU", "ListenPort", "Peer.PersistentKeepalive":
			n, e := strconv.ParseUint(v, 10, 16)
			if e != nil {
				return Config{}, invalid
			}
			switch name {
			case "MTU":
				c.MTU = uint16(n)
			case "ListenPort":
				c.ListenPort = uint16(n)
			default:
				p.PersistentKeepalive = uint16(n)
			}
		case "Peer.Endpoint":
			a, e := netip.ParseAddrPort(v)
			if e != nil {
				return Config{}, unsupported
			}
			p.Endpoint = a
		case "DNS", "Address", "Peer.AllowedIPs":
			for _, part := range strings.Split(v, ",") {
				item := strings.TrimSpace(part)
				if name == "DNS" {
					a, e := netip.ParseAddr(item)
					if e != nil {
						return Config{}, unsupported
					}
					c.DNS = append(c.DNS, a)
				} else {
					prefix, e := netip.ParsePrefix(item)
					if e != nil {
						return Config{}, invalid
					}
					if p == nil {
						c.Addresses = append(c.Addresses, prefix)
					} else {
						p.AllowedIPs = append(p.AllowedIPs, prefix)
					}
				}
			}
		default:
			return Config{}, unsupported
		}
	}
	if e := c.Validate(); e != nil {
		return Config{}, e
	}
	return c, nil
}

// DeviceConfig returns the subset accepted by wg setconf. Address, DNS,
// MTU and routes must be planned separately by the network supervisor.
func (c Config) DeviceConfig() ([]byte, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "[Interface]\nPrivateKey = %s\nListenPort = %d\n", c.PrivateKey, c.ListenPort)
	for _, p := range c.Peers {
		fmt.Fprintf(&b, "[Peer]\nPublicKey = %s\nEndpoint = %s\nPersistentKeepalive = %d\n", p.PublicKey, p.Endpoint, p.PersistentKeepalive)
		if p.PresharedKey != "" {
			fmt.Fprintf(&b, "PresharedKey = %s\n", p.PresharedKey)
		}
		var allowed []string
		for _, a := range p.AllowedIPs {
			allowed = append(allowed, a.String())
		}
		fmt.Fprintf(&b, "AllowedIPs = %s\n", strings.Join(allowed, ", "))
	}
	return b.Bytes(), nil
}
