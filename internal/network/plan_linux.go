package network

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

const (
	ip  = "/usr/bin/ip"
	nft = "/usr/sbin/nft"
	ss  = "/usr/bin/ss"
)

var (
	unsafeNetwork = domain.Fail(domain.Policy, "Network safety checks failed. Use Proxy Mode until the network plan can be verified.")
	conflict      = domain.Fail(domain.Policy, "Network ownership conflict. Preserve the journal and review the system configuration.")
	deviceName    = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,15}$`)
)

type bounded struct{ bytes.Buffer }

func (b *bounded) Write(p []byte) (int, error) {
	if b.Len()+len(p) > 2<<20 {
		return 0, unsafeNetwork
	}
	return b.Buffer.Write(p)
}
func tool(path, stdin string, args ...string) ([]byte, error) {
	if path != ip && path != ss && path != nft {
		return nil, unsafeNetwork
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = "/"
	cmd.Env = []string{"LANG=C", "PATH=/usr/bin:/usr/sbin"}
	cmd.Stdin = strings.NewReader(stdin)
	var b bounded
	// Hide bytes.Buffer.ReadFrom so that os/exec cannot bypass the bound.
	cmd.Stdout = struct{ io.Writer }{&b}
	if err := cmd.Run(); err != nil {
		return nil, unsafeNetwork
	}
	return b.Bytes(), nil
}

type route struct {
	Dev     string
	Gateway string
	Dst     string
	Table   string
}

func family(a netip.Addr) string {
	if a.Is4() {
		return "-4"
	}
	return "-6"
}
func lookup(a netip.Addr, args ...string) (route, error) {
	b, e := tool(ip, "", append([]string{"-j", family(a), "route", "get", a.String()}, args...)...)
	var routes []route
	if e != nil || json.Unmarshal(b, &routes) != nil || len(routes) != 1 || !deviceName.MatchString(routes[0].Dev) || routes[0].Dev == "lo" {
		return route{}, unsafeNetwork
	}
	return routes[0], nil
}
func port(v netip.AddrPort) string { return strconv.Itoa(int(v.Port())) }
func managementRoute(m Management) (route, error) {
	return lookup(m.Remote.Addr(), "from", m.Local.Addr().String(), "ipproto", "tcp", "sport", port(m.Local), "dport", port(m.Remote))
}
func endpoint(raw string) netip.AddrPort {
	a, _ := netip.ParseAddrPort(raw)
	if a.IsValid() {
		return netip.AddrPortFrom(a.Addr().Unmap(), a.Port())
	}
	return netip.AddrPort{}
}
func established(m Management) bool {
	b, e := tool(ss, "", "-Htn", "state", "established")
	if e != nil {
		return false
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) == 4 && endpoint(f[2]) == m.Local && endpoint(f[3]) == m.Remote {
			return true
		}
	}
	return false
}
func management() (Management, route, error) {
	raw, ok := os.LookupEnv("SSH_CONNECTION")
	if !ok && os.Getenv("SSH_CLIENT") == "" && os.Getenv("SSH_TTY") == "" {
		return Management{}, route{}, nil
	}
	return verifiedManagement(raw)
}

func verifiedManagement(raw string) (Management, route, error) {
	m, e := parseSSH(raw)
	if e != nil || !established(m) {
		return Management{}, route{}, domain.Fail(domain.Policy, sshWarning)
	}
	r, e := managementRoute(m)
	if e != nil {
		return Management{}, route{}, domain.Fail(domain.Policy, sshWarning)
	}
	return m, r, nil
}

func Preview() (Plan, error) {
	p := Plan{Interface: profiles.Device, Routes: "Dedicated IPv4 and IPv6 policy table. Keep the existing main routes.", DNS: "Inspect resolver addresses. Require tunnel routes for remote DNS.", Firewall: "Dedicated nftables output chain. Limit direct traffic to the endpoint and verified management path.", Management: "No SSH environment detected. Remote access unverified.", Service: "Unavailable", Blockers: []string{"A validated installed network service is required."}}
	m, r, e := management()
	if e != nil {
		return Plan{}, e
	}
	if m.Local.IsValid() {
		p.Management = "Live TCP tuple matches SSH_CONNECTION. A new SSH login still needs verification."
		p.ManagementDevice = r.Dev
		p.ManagementPort = m.Local.Port()
		p.Gateway = r.Gateway != ""
	}
	if _, e := tool(nft, "", "-j", "list", "ruleset"); e != nil {
		p.Blockers = append(p.Blockers, "Firewall inspection unavailable.")
	}
	if _, e := tool(ip, "", "-j", "route", "show", "table", "all"); e != nil {
		p.Blockers = append(p.Blockers, "Route inspection unavailable.")
	}
	if _, _, e := readDNS(); e != nil {
		p.Blockers = append(p.Blockers, "Direct resolver addresses could not be verified.")
	}
	if _, e := os.Stat("/dev/net/tun"); errors.Is(e, os.ErrNotExist) {
		p.Blockers = append(p.Blockers, "TUN device missing. Ask the administrator to enable it.")
	}
	return p, nil
}
func readDNS() ([]byte, []netip.Addr, error) {
	data, e := os.ReadFile("/etc/resolv.conf")
	var addresses []netip.Addr
	if e != nil || len(data) > 65536 {
		return nil, nil, unsafeNetwork
	}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || f[0] != "nameserver" {
			continue
		}
		if len(f) < 2 {
			return nil, nil, unsafeNetwork
		}
		addr, e := netip.ParseAddr(f[1])
		if e != nil || !addr.IsGlobalUnicast() || addr.Is4In6() || addr.Zone() != "" {
			return nil, nil, unsafeNetwork
		}
		addresses = append(addresses, addr)
	}
	if len(addresses) == 0 || len(addresses) > 3 {
		return nil, nil, unsafeNetwork
	}
	return data, addresses, nil
}
