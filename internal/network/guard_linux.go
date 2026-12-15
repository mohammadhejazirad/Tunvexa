package network

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
)

// The watchdog owns the network from before the first change until cleanup.
// Its only control channel is an inherited private Unix socket. The caller
// receives a TUN descriptor, never a reusable network capability.
type Policy struct {
	Endpoint netip.AddrPort
	// Carrier only describes the outer peer. Never grant a generic UDP
	// bypass to allow datagrams inside the tunnel. Empty retains TCP for
	// journals written before UDP endpoints were supported.
	Carrier      string `json:",omitempty"`
	MTU          int
	Include      []netip.Prefix
	Confirmation time.Duration
}

const (
	table    = "50721"
	protocol = "197"
	journal  = "network.json"
)

type Snapshot struct {
	Routes, Firewall, DNS []byte
	Rules                 [2][]byte
}

type lease struct {
	MAC                         string `json:",omitempty"`
	Retiring                    bool   `json:",omitempty"`
	Namespace, Generation, Boot string
	Owner                       int
	PeerUID                     uint32 `json:",omitempty"`
	Managed                     Management
	ManagementRoute, PeerRoute  route
	Policy                      Policy
	Before                      Snapshot
	Resolvers                   []netip.Addr
	FirewallDigest              string
	RouteDigest                 string
	AddressDigest               string `json:",omitempty"`
	Rules                       []rule
}
type rule struct {
	Family    string
	Priority  int
	Selectors []string
	Table     string
	Readback  []byte
}

var generation = regexp.MustCompile(`^tvx_[0-9a-f]{24}$`)

func readRules(f string) ([]byte, error) { return tool(ip, "", "-j", f, "rule", "show") }
func snapshot() (Snapshot, []netip.Addr, error) {
	var s Snapshot
	var e error
	var entries []json.RawMessage
	for _, family := range []string{"-4", "-6"} {
		b, err := tool(ip, "", "-j", family, "route", "show", "table", "all")
		var rows []json.RawMessage
		if err != nil || json.Unmarshal(b, &rows) != nil {
			return s, nil, unsafeNetwork
		}
		entries = append(entries, rows...)
	}
	s.Routes, e = json.Marshal(entries)
	if e != nil {
		return s, nil, e
	}
	s.Firewall, e = tool(nft, "", "-j", "-a", "list", "ruleset")
	if e != nil {
		return s, nil, e
	}
	for i, f := range []string{"-4", "-6"} {
		s.Rules[i], e = readRules(f)
		if e != nil {
			return s, nil, e
		}
	}
	var dns []netip.Addr
	s.DNS, dns, e = readDNS()
	return s, dns, e
}
func (p Policy) carriers() []string {
	switch p.Carrier {
	case "", "tcp":
		return []string{"tcp"}
	case "udp":
		return []string{"udp"}
	case "tcp+udp":
		return []string{"tcp", "udp"}
	default:
		return nil
	}
}

// A policy with two carriers must have an unambiguous single peer path.
func (p Policy) peerRoute() (route, error) {
	var path route
	for i, network := range p.carriers() {
		r, err := lookup(p.Endpoint.Addr(), "ipproto", network, "dport", port(p.Endpoint))
		if err != nil || i > 0 && r != path {
			return route{}, unsafeNetwork
		}
		path = r
	}
	if path.Dev == "" {
		return route{}, unsafeNetwork
	}
	return path, nil
}

func (p Policy) valid() bool {
	a := p.Endpoint.Addr()
	if len(p.carriers()) == 0 || !a.IsGlobalUnicast() || a.Zone() != "" || a.Is4In6() || p.Endpoint.Port() == 0 || p.Endpoint.Port() == 53 || p.Endpoint.Port() == 853 || p.MTU < 1280 || p.MTU > 1500 || p.Confirmation < time.Second || p.Confirmation > 5*time.Minute || len(p.Include) > 64 {
		return false
	}
	for i, x := range p.Include {
		if !x.IsValid() || x != x.Masked() || x.Addr().Is4In6() || x.Bits() == 0 || !x.Addr().IsGlobalUnicast() {
			return false
		}
		for _, y := range p.Include[:i] {
			if x.Overlaps(y) {
				return false
			}
		}
	}
	return true
}

func preflight(p Policy, ssh string, peerUID uint32) (*lease, error) {
	l := &lease{Policy: p, PeerUID: peerUID}
	if !p.valid() {
		return nil, unsafeNetwork
	}
	var e error
	l.Namespace, e = os.Readlink("/proc/self/ns/net")
	if e != nil {
		return nil, unsafeNetwork
	}
	boot, e := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if e != nil || !bootID.Match(boot) {
		return nil, unsafeNetwork
	}
	l.Boot = string(boot)
	l.Owner = os.Geteuid()
	var id [12]byte
	rand.Read(id[:])
	l.Generation = "tvx_" + hex.EncodeToString(id[:])
	l.Managed, l.ManagementRoute, e = verifiedManagement(ssh)
	// This transaction requires a live management session as a recovery path.
	if e != nil || !l.Managed.Local.IsValid() {
		return nil, unsafeNetwork
	}
	l.PeerRoute, e = p.peerRoute()
	if e != nil {
		return nil, e
	}
	l.Before, l.Resolvers, e = snapshot()
	if e != nil {
		return nil, e
	}
	for _, addr := range l.Resolvers {
		if addr == p.Endpoint.Addr() || addr == l.Managed.Remote.Addr() {
			return nil, unsafeNetwork
		}
	}
	if !deviceVacant() || bytes.Contains(l.Before.Firewall, []byte("tvx_")) {
		return nil, conflict
	}
	var routes []route
	if json.Unmarshal(l.Before.Routes, &routes) != nil {
		return nil, unsafeNetwork
	}
	for _, r := range routes {
		if r.Table == table || r.Dev == profiles.Device {
			return nil, conflict
		}
		dst, err := netip.ParsePrefix(r.Dst)
		if err != nil {
			a, e := netip.ParseAddr(r.Dst)
			if e != nil {
				continue
			}
			dst = netip.PrefixFrom(a, a.BitLen())
		}
		if dst.Bits() != 0 && (dst.Overlaps(netip.MustParsePrefix(profiles.Tunnel4)) || dst.Overlaps(netip.MustParsePrefix(profiles.Tunnel6))) {
			return nil, conflict
		}
	}
	for _, raw := range l.Before.Rules {
		var rules []struct {
			Priority int
			Table    string
		}
		if json.Unmarshal(raw, &rules) != nil {
			return nil, unsafeNetwork
		}
		for _, r := range rules {
			if !(r.Priority == 0 && r.Table == "local" || r.Priority == 32766 && r.Table == "main" || r.Priority == 32767 && r.Table == "default") {
				return nil, conflict
			}
		}
	}
	if _, e := tool(nft, l.firewall(), "-c", "-f", "-"); e != nil {
		return nil, e
	}
	return l, nil
}
func (l *lease) prefixes() []netip.Prefix {
	if len(l.Policy.Include) == 0 {
		return []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0"), netip.MustParsePrefix("::/0")}
	}
	out := append([]netip.Prefix(nil), l.Policy.Include...)
	for _, dns := range l.Resolvers {
		covered := false
		for _, p := range out {
			covered = covered || p.Contains(dns)
		}
		if !covered {
			out = append(out, netip.PrefixFrom(dns, dns.BitLen()))
		}
	}
	return out
}

func nftFamily(a netip.Addr) string {
	if a.Is4() {
		return "ip"
	}
	return "ip6"
}
func (l *lease) firewall() string {
	var b strings.Builder
	fmt.Fprintf(&b, "create table inet %s\n", l.Generation)
	fmt.Fprintf(&b, "add chain inet %s egress { type filter hook output priority -5; policy drop; }\n", l.Generation)
	add := func(v string) { fmt.Fprintf(&b, "add rule inet %s egress %s\n", l.Generation, v) }
	add(`oifname "lo" accept`)
	add(`oifname "` + profiles.Device + `" accept`)
	m := l.Managed
	f := nftFamily(m.Local.Addr())
	add(fmt.Sprintf("oifname %q %s saddr %s %s daddr %s tcp sport %d ct direction reply accept", l.ManagementRoute.Dev, f, m.Local.Addr(), f, m.Remote.Addr(), m.Local.Port()))
	peer := l.Policy.Endpoint
	for _, network := range l.Policy.carriers() {
		match := fmt.Sprintf("%s daddr %s %s dport %d", nftFamily(peer.Addr()), peer.Addr(), network, peer.Port())
		allow := fmt.Sprintf("oifname %q %s", l.PeerRoute.Dev, match)
		if l.PeerUID != 0 {
			allow += fmt.Sprintf(" meta skuid %d", l.PeerUID)
		}
		add(allow + " accept")
		if l.PeerUID != 0 && len(l.Policy.Include) > 0 {
			// A different owner must not reach this exception through the
			// general split-mode accept at the end of the chain.
			add(match + " drop")
		}
	}
	if len(l.Policy.Include) > 0 {
		add("meta l4proto { tcp, udp } th dport { 53, 853 } drop")
		for _, p := range l.prefixes() {
			add(fmt.Sprintf("%s daddr %s drop", nftFamily(p.Addr()), p))
		}
		add("accept")
	}
	return b.String()
}
func (l *lease) rules() []rule {
	m := l.Managed
	peer := l.Policy.Endpoint
	rules := []rule{
		{family(m.Local.Addr()), 18090, []string{"from", m.Local.Addr().String(), "to", m.Remote.Addr().String(), "ipproto", "tcp", "sport", port(m.Local)}, "main", nil},
	}
	for i, network := range l.Policy.carriers() {
		rules = append(rules, rule{family(peer.Addr()), 18091 + i, []string{"to", peer.Addr().String(), "ipproto", network, "dport", port(peer)}, "main", nil})
	}
	return append(rules, rule{"-4", 18100, nil, table, nil}, rule{"-6", 18100, nil, table, nil})
}

func (r rule) execute(op string) error {
	args := []string{r.Family, "rule", op, "priority", strconv.Itoa(r.Priority), "protocol", protocol, "table", r.Table}
	_, e := tool(ip, "", append(args, r.Selectors...)...)
	return e
}
func (r rule) read() ([]byte, error) {
	b, e := readRules(r.Family)
	var rows []json.RawMessage
	if e != nil || json.Unmarshal(b, &rows) != nil {
		return nil, unsafeNetwork
	}
	var match []byte
	for _, row := range rows {
		var item struct {
			Priority        int
			Protocol, Table string
		}
		if json.Unmarshal(row, &item) != nil {
			return nil, unsafeNetwork
		}
		if item.Priority == r.Priority {
			if match != nil || item.Protocol != protocol || item.Table != r.Table {
				return nil, conflict
			}
			match = row
		}
	}
	return match, nil
}
func (l *lease) digest() (string, error) {
	b, e := tool(nft, "", "-j", "-a", "list", "table", "inet", l.Generation)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}
func (l *lease) save(dir string) error {
	mac, e := l.journalMAC(dir, true)
	if e != nil {
		return e
	}
	l.MAC = mac
	data, e := json.Marshal(l)
	if e != nil || len(data) > 16<<20 {
		return unsafeNetwork
	}
	tmp := filepath.Join(dir, "."+rand.Text())
	if e = storage.WriteNew(tmp, data); e != nil {
		return e
	}
	defer os.Remove(tmp)
	if e = os.Rename(tmp, filepath.Join(dir, journal)); e != nil {
		return unsafeNetwork
	}
	d, e := os.Open(dir)
	if e != nil {
		return unsafeNetwork
	}
	defer d.Close()
	return d.Sync()
}
func openTun() (*os.File, error) {
	f, e := os.OpenFile("/dev/net/tun", os.O_RDWR|unix.O_NOFOLLOW, 0)
	if e != nil {
		return nil, unsafeNetwork
	}
	req, e := unix.NewIfreq(profiles.Device)
	if e != nil {
		f.Close()
		return nil, unsafeNetwork
	}
	req.SetUint16(unix.IFF_TUN | unix.IFF_NO_PI | unix.IFF_TUN_EXCL)
	if unix.IoctlIfreq(int(f.Fd()), unix.TUNSETIFF, req) != nil {
		f.Close()
		return nil, unsafeNetwork
	}
	return f, nil
}

func (l *lease) routeDigest() (string, error) {
	var all []byte
	for _, f := range []string{"-4", "-6"} {
		data, e := tool(ip, "", "-j", f, "route", "show", "table", table)
		if e != nil {
			return "", e
		}
		all = append(all, data...)
	}
	return fmt.Sprintf("%x", sha256.Sum256(all)), nil
}

// A foreign rule at a different priority can redirect traffic without
// touching any of our rules. Compare the complete ordered policy per family.
func (l *lease) verifyRules() error {
	for i, family := range []string{"-4", "-6"} {
		var original, current []json.RawMessage
		b, err := readRules(family)
		if err != nil || json.Unmarshal(l.Before.Rules[i], &original) != nil || json.Unmarshal(b, &current) != nil {
			return unsafeNetwork
		}
		var expected []json.RawMessage
		for _, r := range l.Rules {
			if r.Family == family {
				expected = append(expected, r.Readback)
			}
		}
		if len(current) != len(original)+len(expected) {
			return conflict
		}
		for _, raw := range current {
			if len(expected) > 0 && bytes.Equal(raw, expected[0]) {
				expected = expected[1:]
			} else if len(original) > 0 && bytes.Equal(raw, original[0]) {
				original = original[1:]
			} else {
				return conflict
			}
		}
	}
	return nil
}

func addressDigest() (string, error) {
	b, err := tool(ip, "", "-j", "address", "show", "dev", profiles.Device)
	if err != nil {
		return "", err
	}
	var rows []struct {
		Addresses []struct {
			Local  string
			Length int `json:"prefixlen"`
		} `json:"addr_info"`
	}
	if json.Unmarshal(b, &rows) != nil || len(rows) != 1 {
		return "", unsafeNetwork
	}
	var ipv4, ipv6 bool
	for _, addr := range rows[0].Addresses {
		switch addr.Local + "/" + strconv.Itoa(addr.Length) {
		case profiles.Tunnel4:
			ipv4 = true
		case profiles.Tunnel6:
			ipv6 = true
		}
	}
	if !ipv4 || !ipv6 {
		return "", unsafeNetwork
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

func (l *lease) apply(checkpoint func() error) error {
	for _, args := range [][]string{
		{"addr", "add", profiles.Tunnel4, "dev", profiles.Device},
		{"-6", "addr", "add", profiles.Tunnel6, "dev", profiles.Device, "nodad"},
		{"link", "set", "dev", profiles.Device, "mtu", strconv.Itoa(l.Policy.MTU), "up"},
	} {
		if _, e := tool(ip, "", args...); e != nil {
			return e
		}
	}
	for _, p := range l.prefixes() {
		if _, e := tool(ip, "", family(p.Addr()), "route", "add", p.String(), "dev", profiles.Device, "table", table, "proto", protocol); e != nil {
			return e
		}
	}
	digest, err := l.routeDigest()
	if err != nil {
		return err
	}
	l.RouteDigest = digest
	l.AddressDigest, err = addressDigest()
	if err != nil {
		return err
	}
	// Preserve management and upstream routes before changing traffic policy.
	for _, r := range l.rules() {
		if r.Table == table && l.FirewallDigest == "" {
			if _, e := tool(nft, l.firewall(), "-f", "-"); e != nil {
				return e
			}
			digest, e := l.digest()
			if e != nil {
				return e
			}
			l.FirewallDigest = digest
			if e = checkpoint(); e != nil {
				return e
			}
		}
		if e := r.execute("add"); e != nil {
			return e
		}
		data, e := r.read()
		if e != nil || len(data) == 0 {
			return conflict
		}
		r.Readback = data
		l.Rules = append(l.Rules, r)
		if e = checkpoint(); e != nil {
			return e
		}
	}
	return l.verify()
}

func (l *lease) verify() error {
	iface, err := net.InterfaceByName(profiles.Device)
	if err != nil || iface.MTU != l.Policy.MTU || iface.Flags&net.FlagUp == 0 {
		return unsafeNetwork
	}
	if d, e := l.routeDigest(); e != nil || d != l.RouteDigest {
		return conflict
	}
	b, _, e := readDNS()
	if e != nil || !bytes.Equal(b, l.Before.DNS) || !established(l.Managed) {
		return unsafeNetwork
	}
	r, e := managementRoute(l.Managed)
	if e != nil || r != l.ManagementRoute {
		return unsafeNetwork
	}
	if r, e := l.Policy.peerRoute(); e != nil || r != l.PeerRoute {
		return unsafeNetwork
	}
	for _, a := range l.Resolvers {
		r, e := lookup(a)
		if e != nil || r.Dev != profiles.Device || r.Table != table {
			return unsafeNetwork
		}
	}
	if d, e := l.digest(); e != nil || d != l.FirewallDigest {
		return conflict
	}
	if d, e := addressDigest(); e != nil || d != l.AddressDigest {
		return conflict
	}
	return l.verifyRules()
}

// Kernel routes and addresses share the lifetime of the nonpersistent TUN.
// Delete exact policy rules in reverse order. Release the firewall last.
func (l *lease) releaseNetwork(dir string) error {
	boot, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil || string(boot) != l.Boot || os.Geteuid() != l.Owner || !l.Managed.Local.IsValid() || !l.Managed.Remote.IsValid() {
		return conflict
	}
	ns, e := os.Readlink("/proc/self/ns/net")
	if e != nil || ns != l.Namespace || !generation.MatchString(l.Generation) || !l.Policy.valid() || len(l.Rules) > len(l.rules()) {
		return conflict
	}
	expected := l.rules()
	// A crash between a kernel acknowledgement and durable read-back
	// leaves ownership ambiguous. Do not lose that evidence or drop the guard.
	for _, pending := range expected[len(l.Rules):] {
		if b, e := pending.read(); e != nil || len(b) > 0 {
			return conflict
		}
	}
	tables, e := tool(nft, "", "-j", "list", "tables")
	if e != nil {
		return conflict
	}
	present := bytes.Contains(tables, []byte(l.Generation))
	if present {
		if digest, e := l.digest(); e != nil || digest != l.FirewallDigest {
			return conflict
		}
	} else if l.FirewallDigest != "" && !l.Retiring {
		return conflict
	}
	// Check all ownership claims before removing even the first rule.
	for i, record := range l.Rules {
		b, e := expected[i].read()
		if e != nil || len(record.Readback) == 0 || len(b) > 0 && (l.Retiring || !bytes.Equal(b, record.Readback)) {
			return conflict
		}
	}
	for i := len(l.Rules) - 1; i >= 0; i-- {
		r := expected[i]
		data, e := r.read()
		if e != nil {
			return conflict
		}
		if len(data) == 0 {
			continue
		}
		if !bytes.Equal(data, l.Rules[i].Readback) || r.execute("del") != nil {
			return conflict
		}
	}
	if present {
		// A crash after removing the firewall must be distinguishable from
		// losing an active guard. Only record retirement with no rules left.
		for _, r := range expected {
			if data, err := r.read(); err != nil || len(data) > 0 {
				return conflict
			}
		}
		if !l.Retiring {
			l.Retiring = true
			if err := l.save(dir); err != nil {
				return err
			}
		}
		digest, e := l.digest()
		if e != nil || digest != l.FirewallDigest {
			return conflict
		}
		if _, e = tool(nft, "", "delete", "table", "inet", l.Generation); e != nil {
			return conflict
		}
	}
	return nil
}

func (l *lease) rollback(dir string) error {
	if e := l.releaseNetwork(dir); e != nil {
		return e
	}
	if e := os.Remove(filepath.Join(dir, journal)); e != nil {
		return e
	}
	d, e := os.Open(dir)
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}

func deviceVacant() bool {
	links, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, link := range links {
		if link.Name == profiles.Device {
			return false
		}
	}
	return true
}

func recoverLease(dir string) (bool, error) {
	lock, e := storage.Acquire(dir, true)
	if e != nil {
		return false, e
	}
	defer lock.Close()
	l, e := loadLease(dir)
	if e != nil || l == nil {
		return false, e
	}
	// A surviving worker can still own the TUN after a watchdog crash.
	// Leave protection in place until its last descriptor has gone away.
	if !deviceVacant() {
		return true, conflict
	}
	return true, l.rollback(dir)
}

// CLOCK_MONOTONIC stops during suspend. Recheck boot time after a socket
// wakes up and after verification before granting a new lease.
func bootTime() (time.Duration, error) {
	var ts unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_BOOTTIME, &ts); err != nil {
		return 0, unsafeNetwork
	}
	return time.Duration(ts.Nano()), nil
}

// watch requires a fresh confirmation after setup and regular verified
// heartbeats thereafter. EOF, timeout and network drift revoke the lease.
func watch(dir string, p Policy, ssh string, control *guardChannel) (err error) {
	lock, e := storage.Acquire(dir, true)
	if e != nil {
		return e
	}
	defer lock.Close()
	previous, e := loadLease(dir)
	if e != nil {
		return e
	}
	var uid uint32
	if control.cookie != 0 {
		uid = control.peer.Uid
		if uid == 0 || uid == ^uint32(0) {
			return denied
		}
	}
	l, e := preflight(p, ssh, uid)
	if e != nil {
		return fmt.Errorf("preflight: %w", e)
	}
	if control.cookie != 0 {
		before, e := baseline(l.Managed)
		if e != nil || before.primary.cookie != control.cookie || l.approvalSnapshot() != control.snapshot {
			return unsafeNetwork
		}
	}
	if previous != nil {
		if e = l.archivePrevious(dir, previous); e != nil {
			return e
		}
	}
	if e = l.save(dir); e != nil {
		return e
	}
	defer func() {
		if e := l.rollback(dir); e != nil {
			err = e
		}
	}()
	tun, e := openTun()
	if e != nil {
		return fmt.Errorf("TUN: %w", e)
	}
	defer tun.Close()
	if e = l.apply(func() error { return l.save(dir) }); e != nil {
		return fmt.Errorf("apply: %w", e)
	}
	var proof managementProof
	if control.cookie != 0 {
		proof, e = baseline(l.Managed)
		if e != nil || proof.primary.cookie != control.cookie {
			return unsafeNetwork
		}
	}
	if e = control.challenge('T', tun); e != nil {
		return unsafeNetwork
	}
	now, e := bootTime()
	if e != nil {
		return e
	}
	deadline := now + p.Confirmation
	for {
		// Independently observe management loss and network drift even if the
		// controller stops sending frames while retaining an open socket.
		now, e = bootTime()
		if e != nil || now >= deadline {
			return unsafeNetwork
		}
		next := time.Now().Add(min(3*time.Second, deadline-now))
		if control.SetReadDeadline(next) != nil {
			return unsafeNetwork
		}
		op, e := control.receive()
		if os.IsTimeout(e) {
			if now, err := bootTime(); err != nil || now >= deadline || l.verify() != nil {
				return unsafeNetwork
			}
			continue
		}
		if e != nil {
			return unsafeNetwork
		}
		if op == 'D' {
			return nil
		}
		if op != 'C' || l.verify() != nil {
			return unsafeNetwork
		}
		now, e = bootTime()
		if e != nil || now >= deadline {
			return unsafeNetwork
		}
		if control.cookie != 0 {
			s, others, err := sampleManagement(l.Managed)
			if err != nil {
				return unsafeNetwork
			}
			now, e = bootTime()
			if e != nil || now >= deadline {
				return unsafeNetwork
			}
			ok, err := proof.check(s, others, now)
			if err != nil {
				return unsafeNetwork
			}
			if !ok {
				if control.challenge('W', nil) != nil {
					return unsafeNetwork
				}
				continue
			}
		}
		deadline = now + time.Minute
		if control.cookie != 0 {
			deadline = min(deadline, proof.progress+time.Minute)
		}
		if e = control.challenge('V', nil); e != nil {
			return unsafeNetwork
		}
	}
}
