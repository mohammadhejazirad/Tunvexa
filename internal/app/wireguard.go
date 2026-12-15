package app

import (
	"crypto/rand"
	"reflect"
	"time"
	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
	"tunvexa/internal/wireguard"
)

func (s Store) importWG(b []byte, dry bool, group string) (Diff, error) {
	d := Diff{DryRun: dry}
	c, e := wireguard.Parse(b)
	if e != nil {
		d.Invalid = 1
		return d, e
	}
	e = s.transaction(!dry, func(st *snapshot) error {
		for _, r := range st.Records {
			if reflect.DeepEqual(r.WG, &c) {
				d.Duplicates++
				return nil
			}
		}
		now := time.Now().UTC()
		meta := domain.Profile{ID: rand.Text(), Label: "WireGuard", Protocol: "wireguard", Transport: "udp", Created: now, Updated: now}
		if group != "" {
			meta.Groups = []string{group}
		}
		st.Records = append(st.Records, record{Meta: meta, WG: &c})
		d.Added = 1
		return nil
	})
	return d, e
}

func (s Store) replaceWG(id string, b []byte) error {
	c, e := wireguard.Parse(b)
	if e != nil {
		return e
	}
	return s.transaction(true, func(st *snapshot) error {
		for i := range st.Records {
			r := &st.Records[i]
			if r.Meta.ID == id && r.Meta.Source == "" {
				r.WG = &c
				r.Out = profiles.Outbound{}
				r.Meta.Protocol, r.Meta.Transport, r.Meta.TLS = "wireguard", "udp", false
				r.Meta.Updated = time.Now().UTC()
				return nil
			}
		}
		return missing
	})
}

var ErrWireGuard = domain.Fail(domain.Unsupported, "WireGuard requires an installed tunnel service. Proxy Mode is unavailable for this profile.")
