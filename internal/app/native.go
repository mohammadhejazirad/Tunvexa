package app

import (
	"bytes"
	"crypto/rand"
	"reflect"
	"time"

	"tunvexa/internal/anyconnect"
	"tunvexa/internal/domain"
	"tunvexa/internal/openvpn"
	"tunvexa/internal/wireguard"
)

var ErrNative = domain.Fail(domain.Unsupported, "This profile requires a native tunnel adapter. Proxy Mode is unavailable.")

func native(format string) bool {
	return format == "anyconnect" || format == "wireguard" || format == "openvpn"
}

func localProfile(b []byte, format string) (record, error) {
	switch format {
	case "anyconnect":
		c, e := anyconnect.Parse(b)
		if e != nil {
			return record{}, e
		}
		return record{Meta: domain.Profile{Protocol: format, Label: "AnyConnect", Transport: "tcp", TLS: true}, OC: &c}, nil
	case "wireguard":
		c, e := wireguard.Parse(b)
		if e != nil {
			return record{}, e
		}
		return record{Meta: domain.Profile{Protocol: format, Label: "WireGuard", Transport: "udp"}, WG: &c}, nil
	case "openvpn":
		p, e := openvpn.Parse(b)
		if e != nil {
			return record{}, e
		}
		return record{Meta: domain.Profile{Protocol: format, Label: "OpenVPN", Transport: p.Proto, TLS: true}, OVPN: b}, nil
	}
	return record{}, ErrNative
}

func (s Store) importNative(b []byte, dry bool, group, format string) (Diff, error) {
	d := Diff{DryRun: dry}
	item, e := localProfile(b, format)
	if e != nil {
		d.Invalid = 1
		return d, e
	}
	e = s.transaction(!dry, func(st *snapshot) error {
		for _, r := range st.Records {
			if r.Meta.Protocol == format && reflect.DeepEqual(r.OC, item.OC) && reflect.DeepEqual(r.WG, item.WG) && bytes.Equal(r.OVPN, item.OVPN) {
				d.Duplicates++
				return nil
			}
		}
		now := time.Now().UTC()
		item.Meta.ID, item.Meta.Created, item.Meta.Updated = rand.Text(), now, now
		if group != "" {
			item.Meta.Groups = []string{group}
		}
		st.Records = append(st.Records, item)
		d.Added = 1
		return nil
	})
	return d, e
}

func (s Store) replaceNative(id string, b []byte, format string) error {
	item, e := localProfile(b, format)
	if e != nil {
		return e
	}
	return s.transaction(true, func(st *snapshot) error {
		for i := range st.Records {
			r := &st.Records[i]
			if r.Meta.ID == id && r.Meta.Source == "" {
				meta := r.Meta
				meta.Protocol, meta.Transport, meta.TLS = item.Meta.Protocol, item.Meta.Transport, item.Meta.TLS
				meta.Updated = time.Now().UTC()
				item.Meta, item.Override = meta, r.Override
				*r = item
				return nil
			}
		}
		return missing
	})
}
