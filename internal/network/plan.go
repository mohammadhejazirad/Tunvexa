// Package network plans and supervises Linux TUN transactions. Public
// diagnostics intentionally omit client, gateway, resolver and peer IPs.
package network

import (
	"net/netip"
	"strconv"
	"strings"
	"tunvexa/internal/domain"
)

type Plan struct {
	Approval         string   `json:"plan_id,omitempty"`
	MTU              int      `json:"mtu,omitempty"`
	Confirmation     int      `json:"confirmation_seconds,omitempty"`
	Probes           string   `json:"probes,omitempty"`
	Interface        string   `json:"interface"`
	Routes           string   `json:"routes"`
	DNS              string   `json:"dns"`
	Firewall         string   `json:"firewall"`
	Management       string   `json:"management"`
	ManagementPort   uint16   `json:"management_port,omitempty"`
	ManagementDevice string   `json:"management_interface,omitempty"`
	Gateway          bool     `json:"via_gateway,omitempty"`
	Service          string   `json:"service"`
	Blockers         []string `json:"blockers"`
}
type Management struct{ Remote, Local netip.AddrPort }

const sshWarning = "Tunnel activation could interrupt your SSH session. Network safety checks must pass before continuing."

func parseSSH(raw string) (Management, error) {
	f := strings.Fields(raw)
	invalid := domain.Fail(domain.Policy, sshWarning)
	if len(f) != 4 || len(raw) > 256 || !domain.Text(raw) {
		return Management{}, invalid
	}
	parse := func(host, port string) netip.AddrPort {
		ip, e := netip.ParseAddr(host)
		n, err := strconv.ParseUint(port, 10, 16)
		if e != nil || err != nil || n == 0 || !ip.IsGlobalUnicast() || ip.Is4In6() || ip.Zone() != "" {
			return netip.AddrPort{}
		}
		return netip.AddrPortFrom(ip, uint16(n))
	}
	m := Management{parse(f[0], f[1]), parse(f[2], f[3])}
	if !m.Remote.IsValid() || !m.Local.IsValid() || m.Remote.Addr().BitLen() != m.Local.Addr().BitLen() || m.Local.Addr() == m.Remote.Addr() {
		return Management{}, invalid
	}
	return m, nil
}
