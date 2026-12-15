// Package openvpn parses a closed subset of local inline client profiles.
// It never forwards an original directive, file name or script to OpenVPN.
package openvpn

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"tunvexa/internal/domain"
)

var (
	rejected = domain.Fail(domain.Unsupported, "Unsupported OpenVPN profile. Use a single numeric remote, strict server identity, inline CA and client certificate pair. Hooks and paths are prohibited.")
	identity = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
)

type Profile struct {
	Proto          string
	Remote         netip.AddrPort
	ServerName     string
	ca, cert, key  []byte
	user, password string
}

func decode(raw, kind string) ([]byte, error) {
	if !strings.HasPrefix(raw, "-----BEGIN ") {
		return nil, rejected
	}
	p, extra := pem.Decode([]byte(raw))
	if p == nil || len(bytes.TrimSpace(extra)) != 0 || len(p.Headers) != 0 {
		return nil, rejected
	}
	if kind == "key" {
		if p.Type != "PRIVATE KEY" && p.Type != "RSA PRIVATE KEY" && p.Type != "EC PRIVATE KEY" {
			return nil, rejected
		}
	} else {
		c, e := x509.ParseCertificate(p.Bytes)
		if e != nil || p.Type != "CERTIFICATE" || (kind == "ca") != c.IsCA {
			return nil, rejected
		}
	}
	return pem.EncodeToMemory(p), nil
}

func Parse(b []byte) (Profile, error) {
	var p Profile
	if len(b) == 0 || len(b) > 512<<10 || !utf8.Valid(b) {
		return Profile{}, rejected
	}
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	seen := map[string]bool{}
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		w := strings.Fields(line)
		if len(line) > 8192 || !domain.Text(line) || seen[w[0]] {
			return Profile{}, rejected
		}
		seen[w[0]] = true
		switch w[0] {
		case "client", "nobind":
			if len(w) != 1 {
				return Profile{}, rejected
			}
		case "dev":
			if line != "dev tun" {
				return Profile{}, rejected
			}
		case "proto":
			if len(w) != 2 || (w[1] != "udp" && w[1] != "tcp-client") {
				return Profile{}, rejected
			}
			p.Proto = w[1]
		case "remote":
			if len(w) != 3 {
				return Profile{}, rejected
			}
			a, e := netip.ParseAddr(w[1])
			port, err := strconv.ParseUint(w[2], 10, 16)
			if e != nil || err != nil || port == 0 || !a.IsGlobalUnicast() || a.Zone() != "" || a.Is4In6() {
				return Profile{}, rejected
			}
			p.Remote = netip.AddrPortFrom(a, uint16(port))
		case "remote-cert-tls":
			if line != "remote-cert-tls server" {
				return Profile{}, rejected
			}
		case "verify-x509-name":
			if len(w) != 3 || w[2] != "name" || !identity.MatchString(w[1]) {
				return Profile{}, rejected
			}
			p.ServerName = w[1]
		case "<ca>", "<cert>", "<key>", "<auth-user-pass>":
			if len(w) != 1 {
				return Profile{}, rejected
			}
			kind := strings.Trim(w[0], "<>")
			end := "</" + kind + ">"
			start := i + 1
			for i++; i < len(lines) && lines[i] != end; i++ {
			}
			if i >= len(lines) {
				return Profile{}, rejected
			}
			raw := lines[start:i]
			if kind == "auth-user-pass" {
				if len(raw) != 2 {
					return Profile{}, rejected
				}
				for _, v := range raw {
					if !domain.Text(v) || len(v) == 0 || len(v) > 127 || strings.TrimSpace(v) != v || strings.ContainsAny(v, "<>") {
						return Profile{}, rejected
					}
				}
				p.user, p.password = raw[0], raw[1]
			} else {
				block, e := decode(strings.Join(raw, "\n"), kind)
				if e != nil {
					return Profile{}, e
				}
				switch kind {
				case "ca":
					p.ca = block
				case "cert":
					p.cert = block
				case "key":
					p.key = block
				}
			}
		default:
			return Profile{}, rejected
		}
	}
	if !seen["client"] || !seen["dev"] || !seen["remote-cert-tls"] || p.Proto == "" || !p.Remote.IsValid() || p.ServerName == "" || p.ca == nil {
		return Profile{}, rejected
	}
	if _, e := tls.X509KeyPair(p.cert, p.key); e != nil {
		return Profile{}, rejected
	}
	return p, nil
}

func Render(raw []byte) ([]byte, error) {
	p, e := Parse(raw)
	if e != nil {
		return nil, e
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "client\ndev tvxovpn0\ndev-type tun\nproto %s\nremote %s %d\n", p.Proto, p.Remote.Addr(), p.Remote.Port())
	fmt.Fprintf(&b, "remote-cert-tls server\nverify-x509-name %s name\n", p.ServerName)
	b.WriteString("nobind\ndisable-dco\nroute-nopull\nifconfig-noexec\nroute-noexec\nscript-security 0\nauth-nocache\nauth-retry none\ntls-version-min 1.2\nconnect-retry-max 1\nverb 0\n")
	fmt.Fprintf(&b, "<ca>\n%s</ca>\n<cert>\n%s</cert>\n<key>\n%s</key>\n", p.ca, p.cert, p.key)
	if p.user != "" {
		fmt.Fprintf(&b, "<auth-user-pass>\n%s\n%s\n</auth-user-pass>\n", p.user, p.password)
	}
	return b.Bytes(), nil
}
