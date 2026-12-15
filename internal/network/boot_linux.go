package network

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"golang.org/x/sys/unix"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
)

// loadLease is called with the session lock held. Refuse ambiguous encodings,
// including unknown fields, duplicate keys and trailing data.
func loadLease(dir string) (*lease, error) {
	path := filepath.Join(dir, journal)
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return nil, nil
	}
	b, err := storage.ReadPrivate(path, 16<<20)
	var l lease
	if err != nil || json.Unmarshal(b, &l) != nil {
		return nil, conflict
	}
	canonical, err := json.Marshal(l)
	if err != nil || !bytes.Equal(canonical, b) || !l.authentic(dir) {
		return nil, conflict
	}
	return &l, nil
}

// Linux emits a canonical version 4 UUID with a final newline.
var bootID = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}\n$`)
var networkNamespace = regexp.MustCompile(`^net:\[[1-9][0-9]{0,19}\]$`)

// Only fully recorded installations are eligible for automatic retirement.
// An interrupted write or a foreign journal still requires operator review.
func (l *lease) complete() bool {
	if l.Retiring || !bootID.MatchString(l.Boot) || l.Owner != os.Geteuid() || !generation.MatchString(l.Generation) || !l.Policy.valid() {
		return false
	}
	if !networkNamespace.MatchString(l.Namespace) || !json.Valid(l.Before.Firewall) ||
		!json.Valid(l.Before.Routes) || !json.Valid(l.Before.Rules[0]) || !json.Valid(l.Before.Rules[1]) ||
		len(l.Before.DNS) == 0 || len(l.Resolvers) == 0 {
		return false
	}
	m := l.Managed
	if parsed, err := parseSSH(fmt.Sprintf("%s %d %s %d", m.Remote.Addr(), m.Remote.Port(), m.Local.Addr(), m.Local.Port())); err != nil || parsed != m {
		return false
	}
	for _, digest := range []string{l.FirewallDigest, l.RouteDigest, l.AddressDigest} {
		if len(digest) != 64 {
			return false
		}
		if _, err := hex.DecodeString(digest); err != nil {
			return false
		}
	}
	expected := l.rules()
	if len(l.Rules) != len(expected) {
		return false
	}
	for i, r := range expected {
		saved := l.Rules[i]
		var row struct {
			Priority        int
			Table, Protocol string
		}
		if r.Priority != saved.Priority || r.Table != saved.Table || r.Family != saved.Family ||
			!slices.Equal(r.Selectors, saved.Selectors) || json.Unmarshal(saved.Readback, &row) != nil ||
			row.Priority != r.Priority || row.Table != r.Table || row.Protocol != protocol {
			return false
		}
	}
	return true
}

// A boot ID change invalidates every old namespace identity. Never replay any
// network operation from that boot. The new lease has already passed a fresh
// SSH and network preflight, including checks for existing routes and rules.
func (l *lease) archivePrevious(dir string, previous *lease) error {
	if !bootID.MatchString(l.Boot) || previous.Boot == l.Boot || !previous.complete() ||
		bytes.Contains(l.Before.Firewall, []byte("tvx_")) {
		return conflict
	}
	links, err := net.Interfaces()
	if err != nil {
		return conflict
	}
	for _, link := range links {
		if link.Name == profiles.Device {
			return conflict
		}
	}
	// Retain the original bytes and permissions. A repeated generation or an
	// unsupported atomic rename is a conflict, never permission to overwrite.
	d, err := os.Open(dir)
	if err != nil {
		return conflict
	}
	defer d.Close()
	fd := int(d.Fd())
	if unix.Renameat2(fd, journal, fd, previous.Generation+".json", unix.RENAME_NOREPLACE) != nil {
		return conflict
	}
	return d.Sync()
}
