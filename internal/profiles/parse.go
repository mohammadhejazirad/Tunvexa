// Package profiles reduces untrusted input to an allowlist of outbound fields.
// It never accepts a complete executable engine configuration.
package profiles

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"tunvexa/internal/domain"
)

const MaxBytes = 5_000_000
const MaxRecords = 10_000

var (
	invalid     = domain.Fail(domain.Invalid, "Invalid profile or subscription. Check the format, credentials and size limits.")
	unsupported = domain.Fail(domain.Unsupported, "Unsupported configuration. Check protocol, security and transport options.")
	unsafe      = domain.Fail(domain.Policy, "Insecure TLS settings are prohibited.")
	uuid        = regexp.MustCompile("(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")
	dnsLabel    = regexp.MustCompile("^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$")
)

// Node and Outbound contain secrets. Only domain.Profile may cross the UI boundary.
type Node struct {
	Groups []string
	Label  string
	Out    Outbound
}
type Outbound struct {
	Flow      string     `json:"flow,omitempty"`
	Type      string     `json:"type"`
	Server    string     `json:"server"`
	Port      uint16     `json:"server_port"`
	Username  string     `json:"username,omitempty"`
	Password  string     `json:"password,omitempty"`
	UUID      string     `json:"uuid,omitempty"`
	Version   string     `json:"version,omitempty"`
	Method    string     `json:"method,omitempty"`
	Security  string     `json:"security,omitempty"`
	TLS       *TLS       `json:"tls,omitempty"`
	Transport *Transport `json:"transport,omitempty"`
}
type Reality struct {
	Enabled   bool   `json:"enabled"`
	PublicKey string `json:"public_key"`
	ShortID   string `json:"short_id"`
}
type UTLS struct {
	Enabled     bool   `json:"enabled"`
	Fingerprint string `json:"fingerprint"`
}
type TLS struct {
	Reality *Reality `json:"reality,omitempty"`
	UTLS    *UTLS    `json:"utls,omitempty"`
	Enabled bool     `json:"enabled"`
	SNI     string   `json:"server_name,omitempty"`
	ALPN    []string `json:"alpn,omitempty"`
}
type Transport struct {
	Mode    string            `json:"mode,omitempty"`
	Host    string            `json:"host,omitempty"`
	Type    string            `json:"type"`
	Path    string            `json:"path,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Service string            `json:"service_name,omitempty"`
}

func (o Outbound) Network() string {
	if o.Transport != nil {
		return o.Transport.Type
	}
	if o.Type == "hysteria2" || o.Type == "tuic" {
		return "quic"
	}
	return "tcp"
}
func Host(s string) bool {
	if addr, err := netip.ParseAddr(s); err == nil {
		return addr.Zone() == "" && !addr.IsUnspecified() && !addr.IsMulticast()
	}
	if len(s) > 253 {
		return false
	}
	for _, part := range strings.Split(s, ".") {
		if !dnsLabel.MatchString(part) {
			return false
		}
	}
	return true
}
func (o Outbound) Validate() error {
	if !Host(o.Server) || o.Port == 0 || len(o.Password) > 4096 || len(o.Username) > 255 || !domain.Text(o.Username+o.Password) {
		return invalid
	}
	if o.Flow != "" && (o.Type != "vless" || o.Flow != "xtls-rprx-vision" || o.TLS == nil || o.Transport != nil) {
		return unsupported
	}
	if o.TLS != nil {
		if fp := o.TLS.UTLS; fp != nil && (o.Type != "vless" || !fp.Enabled || fp.Fingerprint != "chrome" || o.TLS.Reality == nil) {
			return unsupported
		}
		if r := o.TLS.Reality; r != nil {
			if !r.Enabled || o.TLS.SNI == "" || o.TLS.UTLS == nil || o.Transport != nil || len(o.TLS.ALPN) != 0 {
				return unsupported
			}
			if len(r.PublicKey) != 43 || len(r.ShortID) == 0 || len(r.ShortID) > 16 {
				return invalid
			}
			pub, e := base64.RawURLEncoding.Strict().DecodeString(r.PublicKey)
			if e != nil || len(pub) != 32 || bytes.Equal(pub, make([]byte, 32)) {
				return invalid
			}
			if _, e = hex.DecodeString(r.ShortID); e != nil {
				return invalid
			}
			if _, e := netip.ParseAddr(o.TLS.SNI); e == nil {
				return invalid
			}
		}
		if !o.TLS.Enabled || o.TLS.SNI != "" && !Host(o.TLS.SNI) || len(o.TLS.ALPN) > 16 {
			return invalid
		}
		for _, s := range o.TLS.ALPN {
			if s == "" || len(s) > 255 || !domain.Text(s) {
				return invalid
			}
		}
	}
	if t := o.Transport; t != nil {
		if o.Type != "vless" && o.Type != "vmess" && o.Type != "trojan" {
			return unsupported
		}
		if !domain.Text(t.Path+t.Service) || len(t.Path+t.Service) > 4096 {
			return invalid
		}
		if t.Mode != "" && t.Type != "xhttp" || t.Host != "" && (t.Type != "httpupgrade" && t.Type != "xhttp" || !Host(t.Host)) {
			return unsupported
		}
		switch t.Type {
		case "xhttp":
			if o.Type != "vless" || o.TLS == nil || o.TLS.SNI == "" || t.Mode != "packet-up" || t.Host == "" || t.Service != "" || len(t.Headers) != 0 || !strings.HasPrefix(t.Path, "/") || strings.ContainsAny(t.Path, "?# ") {
				return unsupported
			}
			if alpn := o.TLS.ALPN; len(alpn) > 0 && (len(alpn) != 1 || alpn[0] != "h2") {
				return unsupported
			}
		case "ws", "httpupgrade":
			if t.Type == "httpupgrade" && len(t.Headers) > 0 {
				return unsupported
			}
			if t.Service != "" || t.Path != "" && !strings.HasPrefix(t.Path, "/") {
				return invalid
			}
			for k, v := range t.Headers {
				if k != "Host" || !Host(v) {
					return unsupported
				}
			}
		case "grpc":
			if t.Service == "" || t.Path != "" || len(t.Headers) > 0 {
				return invalid
			}
		default:
			return unsupported
		}
	}
	if o.Type != "shadowsocks" && o.Method != "" || o.Type != "vmess" && o.Security != "" || o.Type != "socks" && o.Version != "" {
		return unsupported
	}
	if o.Type != "socks" && o.Type != "http" && o.Username != "" {
		return unsupported
	}
	if o.Type != "vless" && o.Type != "vmess" && o.Type != "tuic" && o.UUID != "" {
		return unsupported
	}
	switch o.Type {
	case "socks", "http":
		if o.Username == "" && o.Password != "" || strings.Contains(o.Username, ":") {
			return invalid
		}
		if o.Type == "socks" && (o.TLS != nil || o.Version != "4" && o.Version != "4a" && o.Version != "5" || o.Version != "5" && o.Password != "" || len(o.Password) > 255) {
			return unsupported
		}
	case "vless", "vmess":
		if !uuid.MatchString(o.UUID) || o.Password != "" {
			return invalid
		}
		if o.Type == "vmess" && o.Security != "auto" && o.Security != "aes-128-gcm" && o.Security != "chacha20-poly1305" {
			return unsupported
		}
	case "trojan", "hysteria2", "tuic", "anytls":
		if o.TLS == nil || o.Password == "" || o.Type == "tuic" && !uuid.MatchString(o.UUID) {
			return invalid
		}
	case "shadowsocks":
		if o.Password == "" || o.TLS != nil {
			return invalid
		}
		switch o.Method {
		case "aes-128-gcm", "aes-256-gcm", "chacha20-ietf-poly1305":
		case "2022-blake3-aes-128-gcm", "2022-blake3-aes-256-gcm", "2022-blake3-chacha20-poly1305":
			size := 32
			if strings.Contains(o.Method, "128") {
				size = 16
			}
			for _, key := range strings.Split(o.Password, ":") {
				b, e := base64.StdEncoding.Strict().DecodeString(key)
				if e != nil || len(b) != size {
					return invalid
				}
			}
		default:
			return unsupported
		}
	default:
		return unsupported
	}
	return nil
}

func decode(s string) ([]byte, error) {
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if b, e := enc.Strict().DecodeString(s); e == nil && utf8.Valid(b) {
			return b, nil
		}
	}
	return nil, invalid
}

func FormatValid(format string) bool {
	switch format {
	case "", "auto", "uri", "base64", "clash", "sing-box", "xray":
		return true
	default:
		return false
	}
}

func Parse(input []byte) ([]Node, error) { return ParseAs(input, "auto") }

func ParseAs(input []byte, format string) ([]Node, error) {
	if !FormatValid(format) {
		return nil, unsupported
	}
	auto := format == "auto" || format == ""
	if len(input) > MaxBytes || !utf8.Valid(input) {
		return nil, invalid
	}
	b := bytes.TrimSpace(input)
	if format == "base64" || auto && !bytes.Contains(b, []byte("://")) && !bytes.HasPrefix(b, []byte("{")) && !bytes.HasPrefix(b, []byte("proxies:")) {
		raw, e := decode(string(b))
		if e != nil {
			return nil, e
		}
		defer clear(raw)
		b = bytes.TrimSpace(raw)
	}
	if len(b) == 0 {
		return nil, invalid
	}
	var nodes []Node
	var err error
	switch {
	case format == "sing-box" || format == "xray" || auto && b[0] == '{':
		nodes, err = parseJSON(b, format)
	case format == "clash" || auto && bytes.HasPrefix(b, []byte("proxies:")):
		nodes, err = parseYAML(b)
	default:
		for line := range bytes.Lines(b) {
			line = bytes.TrimSpace(line)
			if len(line) == 0 {
				continue
			}
			if len(nodes) >= MaxRecords || len(line) > 16384 {
				return nil, invalid
			}
			n, e := uri(string(line))
			if e != nil {
				return nil, e
			}
			nodes = append(nodes, n)
		}
	}
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 || len(nodes) > MaxRecords {
		return nil, invalid
	}
	for i, n := range nodes {
		nodes[i].Out.Server = strings.ToLower(n.Out.Server)
		if e := nodes[i].Out.Validate(); e != nil {
			return nil, e
		}
		if !domain.Text(n.Label) || len(n.Label) > 160 || strings.Contains(n.Label, "://") {
			return nil, invalid
		}
		if n.Label == "" {
			nodes[i].Label = strings.ToUpper(n.Out.Type)
		}
	}
	return nodes, nil
}

func uri(s string) (Node, error) {
	var n Node
	if strings.HasPrefix(s, "vmess://") {
		return vmess(s[8:])
	}
	if strings.HasPrefix(s, "ss://") && !strings.Contains(strings.SplitN(s, "#", 2)[0], "@") {
		data, label, _ := strings.Cut(s[5:], "#")
		raw, e := decode(data)
		if e != nil {
			return n, e
		}
		cut := bytes.LastIndexByte(raw, '@')
		if cut < 1 {
			return n, invalid
		}
		s = "ss://" + base64.RawURLEncoding.EncodeToString(raw[:cut]) + string(raw[cut:]) + "#" + label
	}
	u, e := url.Parse(s)
	if e != nil || u.Opaque != "" || u.Path != "" && u.Path != "/" {
		return n, invalid
	}
	p, e := strconv.ParseUint(u.Port(), 10, 16)
	if e != nil {
		return n, invalid
	}
	q, e := url.ParseQuery(u.RawQuery)
	if e != nil {
		return n, invalid
	}
	for k, values := range q {
		if len(values) != 1 || values[0] == "" {
			return n, invalid
		}
		switch k {
		case "allowInsecure", "insecure", "skip-cert-verify":
			return n, unsafe
		case "mode", "flow", "fp", "pbk", "sid", "sni", "security", "alpn", "type", "path", "host", "serviceName", "encryption":
		default:
			return n, unsupported
		}
	}
	o := Outbound{Server: u.Hostname(), Port: uint16(p), Type: u.Scheme}
	user := u.User.Username()
	pass, has := u.User.Password()
	tls := false
	switch u.Scheme {
	case "http", "https", "socks4", "socks4a", "socks5":
		o.Username, o.Password = user, pass
		if strings.HasPrefix(u.Scheme, "socks") {
			o.Type = "socks"
			o.Version = u.Scheme[5:]
		} else {
			o.Type = "http"
			tls = u.Scheme == "https"
		}
	case "ss":
		if !has {
			b, err := decode(user)
			if err != nil {
				return n, err
			}
			user, pass, has = strings.Cut(string(b), ":")
			if !has {
				return n, invalid
			}
		}
		o.Type = "shadowsocks"
		o.Method = user
		o.Password = pass
	case "vless":
		if has {
			return n, invalid
		}
		o.UUID = user
		tls = q.Get("security") == "tls" || q.Get("security") == "reality"
	case "tuic":
		o.UUID = user
		o.Password = pass
		tls = true
	case "trojan", "hy2", "hysteria2", "anytls":
		if has {
			return n, unsupported
		}
		if o.Type == "hy2" {
			o.Type = "hysteria2"
		}
		o.Password = user
		tls = true
	default:
		return n, unsupported
	}
	o.Flow = q.Get("flow")
	reality := q.Get("security") == "reality"
	if reality && o.Type != "vless" || !reality && (q.Has("fp") || q.Has("pbk") || q.Has("sid")) {
		return n, unsupported
	}
	if enc := q.Get("encryption"); enc != "" && (o.Type != "vless" || enc != "none") {
		return n, unsupported
	}
	if sec := q.Get("security"); sec != "" && !(reality || sec == "tls" && tls || sec == "none" && o.Type == "vless") {
		return n, unsupported
	}
	if tls {
		o.TLS = &TLS{Enabled: true, SNI: q.Get("sni")}
		if reality {
			o.TLS.UTLS = &UTLS{Enabled: true, Fingerprint: q.Get("fp")}
			o.TLS.Reality = &Reality{Enabled: true, PublicKey: q.Get("pbk"), ShortID: q.Get("sid")}
		}
		if a := q.Get("alpn"); a != "" {
			o.TLS.ALPN = strings.Split(a, ",")
		}
	} else if q.Has("sni") || q.Has("alpn") {
		return n, unsupported
	}
	if q.Has("type") && o.Type != "vless" && o.Type != "trojan" {
		return n, unsupported
	}
	o.Transport, e = transport(q.Get("type"), q.Get("path"), q.Get("host"), q.Get("serviceName"))
	if q.Has("mode") {
		if e != nil || o.Transport == nil || o.Transport.Type != "xhttp" {
			return n, unsupported
		}
		o.Transport.Mode = q.Get("mode")
	}
	return Node{Label: u.Fragment, Out: o}, e
}
func transport(kind, path, host, service string) (*Transport, error) {
	if kind == "" || kind == "tcp" {
		if path+host+service != "" {
			return nil, unsupported
		}
		return nil, nil
	}
	t := &Transport{Type: kind, Path: path, Service: service}
	if kind == "httpupgrade" || kind == "xhttp" {
		t.Host = host
	} else if host != "" {
		t.Headers = map[string]string{"Host": host}
	}
	return t, nil
}

func vmess(data string) (Node, error) {
	b, err := decode(data)
	if err != nil {
		return Node{}, err
	}
	defer clear(b)
	var v struct {
		Ps, Add, ID, Net, Type, Host, Path, TLS, SNI, Scy, Alpn string
		Insecure, FP, VCN, PCS                                  string
		V, Port, Aid                                            json.Number
	}
	if strictJSON(b, &v) != nil || v.V != "2" || v.Aid != "" && v.Aid != "0" {
		return Node{}, unsupported
	}
	if v.Insecure != "" && v.Insecure != "0" {
		return Node{}, unsafe
	}
	if v.FP != "" || v.VCN != "" || v.PCS != "" {
		return Node{}, unsupported
	}
	// VMess v2 encodes the gRPC service in path. Authority and
	// multi-stream mode cannot be represented by this adapter.
	service := ""
	if v.Net == "grpc" {
		if v.Host != "" || v.Type != "" && v.Type != "none" && v.Type != "gun" {
			return Node{}, unsupported
		}
		service, v.Path = v.Path, ""
	} else if v.Type != "" && v.Type != "none" {
		return Node{}, unsupported
	}
	p, e := strconv.ParseUint(v.Port.String(), 10, 16)
	if e != nil {
		return Node{}, invalid
	}
	o := Outbound{Type: "vmess", UUID: v.ID, Server: v.Add, Port: uint16(p), Security: v.Scy}
	if o.Security == "" {
		o.Security = "auto"
	}
	if v.TLS == "tls" {
		o.TLS = &TLS{Enabled: true, SNI: v.SNI}
		if v.Alpn != "" {
			o.TLS.ALPN = strings.Split(v.Alpn, ",")
		}
	} else if v.TLS != "" && v.TLS != "none" || v.SNI+v.Alpn != "" {
		return Node{}, unsupported
	}
	o.Transport, e = transport(v.Net, v.Path, v.Host, service)
	return Node{Label: v.Ps, Out: o}, e
}
