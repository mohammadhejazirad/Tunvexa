package profiles

import (
	"encoding/json"
	"net/netip"
	"strings"
	"tunvexa/internal/domain"
)

const (
	Device  = "tvx0"
	Tunnel4 = "172.31.253.1/30"
	Tunnel6 = "fd73:7476:7800::1/126"
)

type LocalAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *LocalAuth) Valid() bool {
	return a == nil || len(a.Username) > 0 && len(a.Username) <= 255 && !strings.Contains(a.Username, ":") && len(a.Password) >= 12 && len(a.Password) <= 255 && domain.Text(a.Username+a.Password)
}

type Request struct {
	SOCKS, HTTP uint16
	Listen      string
	Mixed       bool
	Auth        *LocalAuth
	MTU         uint16
	Out         Outbound
}

func (r Request) Configuration() ([]byte, error) {
	if err := r.Out.Validate(); err != nil {
		return nil, err
	}
	if r.Out.Network() == "xhttp" {
		return nil, unsupported
	}
	if r.Listen == "" {
		r.Listen = "127.0.0.1"
	}
	if r.Listen != "127.0.0.1" && r.Listen != "::1" || !r.Auth.Valid() {
		return nil, invalid
	}
	listener := func(protocol string, port uint16) map[string]any {
		v := map[string]any{"type": protocol, "tag": protocol, "listen": r.Listen, "listen_port": port}
		if r.Auth != nil {
			v["users"] = []*LocalAuth{r.Auth}
		}
		return v
	}
	var listeners []any
	switch {
	case r.MTU != 0:
		ip, e := netip.ParseAddr(r.Out.Server)
		if e != nil || !ip.IsGlobalUnicast() || ip.Is4In6() || r.MTU < 1280 || r.MTU > 1500 || r.HTTP != 0 || r.SOCKS != 0 || r.Mixed || r.Auth != nil || r.Out.Type == "http" || r.Out.Type == "socks" && r.Out.Version != "5" {
			return nil, unsupported
		}
		listeners = []any{map[string]any{"type": "tun", "interface_name": Device, "address": []string{Tunnel4, Tunnel6}, "stack": "system", "mtu": r.MTU, "auto_route": false, "dns_mode": "disabled"}}
	case r.SOCKS < 1024 || r.HTTP < 1024 || (r.HTTP == r.SOCKS) != r.Mixed:
		return nil, invalid
	case r.Mixed:
		listeners = []any{listener("mixed", r.HTTP)}
	default:
		listeners = []any{listener("socks", r.SOCKS), listener("http", r.HTTP)}
	}
	type tagged struct {
		Tag string `json:"tag"`
		Outbound
	}
	return json.Marshal(map[string]any{
		"log":       map[string]bool{"disabled": true},
		"inbounds":  listeners,
		"outbounds": []tagged{{"proxy", r.Out}},
		"route":     map[string]string{"final": "proxy"},
	})
}
