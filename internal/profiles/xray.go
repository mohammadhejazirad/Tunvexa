package profiles

import (
	"encoding/json"
	"strings"
)

// Decode only reviewed single-endpoint dial settings. This adapter cannot
// preserve Xray routing, managed DNS, inbound listeners or balancing rules.
type xStream struct {
	Network, Security string
	TLSSettings       *struct {
		AllowInsecure bool
		ServerName    string
		ALPN          []string
	}
	RealitySettings *struct{ Fingerprint, ServerName, PublicKey, Password, ShortID string }
	WSSettings      *struct {
		Host, Path string
		Headers    map[string]string
	}
	XHTTPSettings       *struct{ Host, Path, Mode string }
	GRPCSettings        *struct{ ServiceName string }
	HTTPUpgradeSettings *struct{ Host, Path string }
}

func (s xStream) apply(out *Outbound) error {
	if s.TLSSettings != nil && s.Security != "tls" || s.RealitySettings != nil && s.Security != "reality" {
		return unsupported
	}
	switch s.Security {
	case "", "none":
	case "tls":
		out.TLS = &TLS{Enabled: true}
		if v := s.TLSSettings; v != nil {
			if v.AllowInsecure {
				return unsafe
			}
			out.TLS.SNI, out.TLS.ALPN = v.ServerName, v.ALPN
		}
	case "reality":
		v := s.RealitySettings
		if v == nil || v.PublicKey != "" && v.Password != "" {
			return unsupported
		}
		pub := v.PublicKey
		if pub == "" {
			pub = v.Password
		}
		out.TLS = &TLS{Enabled: true, SNI: v.ServerName, UTLS: &UTLS{Enabled: true, Fingerprint: v.Fingerprint}, Reality: &Reality{Enabled: true, PublicKey: pub, ShortID: v.ShortID}}
	default:
		return unsupported
	}
	if s.XHTTPSettings != nil && s.Network != "xhttp" || s.WSSettings != nil && s.Network != "ws" || s.GRPCSettings != nil && s.Network != "grpc" || s.HTTPUpgradeSettings != nil && s.Network != "httpupgrade" {
		return unsupported
	}
	var host, path, service string
	switch s.Network {
	case "", "raw", "tcp":
		return nil
	case "xhttp":
		v := s.XHTTPSettings
		if v == nil {
			return unsupported
		}
		out.Transport = &Transport{Type: "xhttp", Host: v.Host, Path: v.Path, Mode: v.Mode}
		return nil
	case "ws":
		if v := s.WSSettings; v != nil {
			host, path = v.Host, v.Path
			for k, h := range v.Headers {
				if !strings.EqualFold(k, "host") || host != "" || h == "" {
					return unsupported
				}
				host = h
			}
		}
	case "httpupgrade":
		if v := s.HTTPUpgradeSettings; v != nil {
			host, path = v.Host, v.Path
		}
	case "grpc":
		if s.GRPCSettings == nil {
			return unsupported
		}
		service = s.GRPCSettings.ServiceName
	default:
		return unsupported
	}
	if strings.Contains(path, "?") {
		return unsupported
	}
	var err error
	out.Transport, err = transport(s.Network, path, host, service)
	return err
}

type xUser struct {
	ID         string
	Encryption *string
	Flow       *string
	Security   *string
	AlterID    *int
}

type xEndpoint struct {
	Address string
	Port    uint16
}

func xTarget(protocol string, data json.RawMessage) (Outbound, error) {
	o := Outbound{Type: protocol}
	switch protocol {
	case "vless", "vmess":
		var cfg struct {
			xEndpoint
			xUser
			VNext []struct {
				xEndpoint
				Users []xUser
			}
		}
		if strictJSON(data, &cfg) != nil {
			return o, unsupported
		}
		addr, user := cfg.xEndpoint, cfg.xUser
		if cfg.VNext != nil {
			if len(cfg.VNext) != 1 || len(cfg.VNext[0].Users) != 1 || addr != (xEndpoint{}) || user != (xUser{}) {
				return o, unsupported
			}
			addr, user = cfg.VNext[0].xEndpoint, cfg.VNext[0].Users[0]
		}
		o.Server, o.Port, o.UUID = addr.Address, addr.Port, user.ID
		if protocol == "vless" {
			if user.Encryption == nil || *user.Encryption != "none" || user.Security != nil || user.AlterID != nil {
				return o, unsupported
			}
			if user.Flow != nil {
				o.Flow = *user.Flow
			}
		} else {
			if user.Encryption != nil || user.Flow != nil || user.AlterID != nil && *user.AlterID != 0 {
				return o, unsupported
			}
			o.Security = "auto"
			if user.Security != nil {
				o.Security = *user.Security
			}
		}
	case "shadowsocks", "trojan":
		type target struct {
			xEndpoint
			Method, Password string
		}
		var cfg struct {
			target
			Servers []target
		}
		if strictJSON(data, &cfg) != nil {
			return o, unsupported
		}
		v := cfg.target
		if cfg.Servers != nil {
			if len(cfg.Servers) != 1 || v != (target{}) {
				return o, unsupported
			}
			v = cfg.Servers[0]
		}
		o.Server, o.Port, o.Method, o.Password = v.Address, v.Port, v.Method, v.Password
	case "socks", "http":
		var cfg struct {
			Servers []struct {
				xEndpoint
				Users []struct{ User, Pass string }
			}
		}
		if strictJSON(data, &cfg) != nil || len(cfg.Servers) != 1 {
			return o, unsupported
		}
		v := cfg.Servers[0]
		o.Server, o.Port = v.Address, v.Port
		if protocol == "socks" {
			o.Version = "5"
		}
		if len(v.Users) > 1 {
			return o, unsupported
		}
		if len(v.Users) == 1 {
			o.Username, o.Password = v.Users[0].User, v.Users[0].Pass
			if o.Username == "" {
				return o, invalid
			}
		}
	default:
		return o, unsupported
	}
	return o, nil
}

func parseXray(b []byte) ([]Node, error) {
	var config struct {
		Outbounds []struct {
			Tag, Protocol  string
			Settings       json.RawMessage
			StreamSettings xStream
		}
	}
	if e := strictJSON(b, &config); e != nil {
		return nil, e
	}
	if len(config.Outbounds) > MaxRecords {
		return nil, invalid
	}
	nodes := make([]Node, 0, len(config.Outbounds))
	for _, entry := range config.Outbounds {
		out, e := xTarget(entry.Protocol, entry.Settings)
		if e != nil {
			return nil, e
		}
		if e = entry.StreamSettings.apply(&out); e != nil {
			return nil, e
		}
		nodes = append(nodes, Node{Label: entry.Tag, Out: out})
	}
	return nodes, nil
}
