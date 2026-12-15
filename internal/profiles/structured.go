package profiles

import (
	"bytes"
	"encoding/json"
	"go.yaml.in/yaml/v3"
	"io"
	"strings"
	"tunvexa/internal/domain"
)

// Check structure before decoding into a struct. encoding/json otherwise merges
// duplicate keys and matches field names without regard to case.
func strictJSON(b []byte, dst any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	var visit func(int) error
	count := 0
	visit = func(depth int) error {
		count++
		if depth > 16 || count > 150000 {
			return invalid
		}
		tok, e := d.Token()
		if e != nil {
			return invalid
		}
		if tok == nil {
			return invalid
		}
		if tok != json.Delim('{') && tok != json.Delim('[') {
			return nil
		}
		keys := map[string]bool{}
		for d.More() {
			if tok == json.Delim('{') {
				k, e := d.Token()
				name, ok := k.(string)
				key := strings.ToLower(name)
				if e != nil || !ok || keys[key] {
					return invalid
				}
				keys[key] = true
			}
			if e := visit(depth + 1); e != nil {
				return e
			}
		}
		_, e = d.Token()
		return e
	}
	if visit(0) != nil {
		return invalid
	}
	if _, err := d.Token(); err != io.EOF {
		return invalid
	}
	d = json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(dst) != nil {
		return unsupported
	}
	return nil
}

func parseJSON(b []byte, format string) ([]Node, error) {
	var native struct {
		Outbounds []struct {
			Tag string `json:"tag"`
			Outbound
		} `json:"outbounds"`
	}
	if err := strictJSON(b, &native); err == nil && format != "xray" {
		nodes := make([]Node, 0, len(native.Outbounds))
		for _, o := range native.Outbounds {
			nodes = append(nodes, Node{Label: o.Tag, Out: o.Outbound})
		}
		return nodes, nil
	}
	if format == "sing-box" {
		return nil, unsupported
	}
	return parseXray(b)
}

func parseYAML(b []byte) ([]Node, error) {
	// A deliberately small block-style subset. Bound input before AST allocation.
	if len(b) > 1_000_000 || bytes.Count(b, []byte("\n")) > 60000 || bytes.ContainsAny(b, "*&!{}[]|>") {
		return nil, unsupported
	}
	for line := range bytes.Lines(b) {
		if len(line) > 8192 || len(line)-len(bytes.TrimLeft(line, " ")) > 12 {
			return nil, invalid
		}
	}
	var doc struct {
		Groups []struct {
			Name, Type string
			Proxies    []string
		} `yaml:"proxy-groups"`
		Proxies []struct {
			Name, Type, Server, Username, Password, UUID, Cipher, SNI string
			Port                                                      uint16
			TLS                                                       bool
		}
	}
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if d.Decode(&doc) != nil || d.Decode(new(any)) != io.EOF {
		return nil, unsupported
	}
	if len(doc.Proxies) > MaxRecords || len(doc.Groups) > 512 {
		return nil, invalid
	}
	var nodes []Node
	names := map[string]int{}
	for _, p := range doc.Proxies {
		if len(doc.Groups) > 0 {
			if _, exists := names[p.Name]; exists || !domain.Name(p.Name) || reservedName(p.Name) {
				return nil, unsupported
			}
			names[p.Name] = len(nodes)
		}
		o := Outbound{Type: p.Type, Server: p.Server, Port: p.Port, Username: p.Username, Password: p.Password, UUID: p.UUID, Method: p.Cipher}
		switch p.Type {
		case "socks5":
			o.Type = "socks"
			o.Version = "5"
		case "ss":
			o.Type = "shadowsocks"
		case "http", "vless", "trojan":
		default:
			return nil, unsupported
		}
		if p.TLS {
			o.TLS = &TLS{Enabled: true, SNI: p.SNI}
		} else if p.SNI != "" {
			return nil, unsupported
		}
		nodes = append(nodes, Node{Label: p.Name, Out: o})
	}
	// A select group represents manual choice among known proxy names.
	// Nested groups, implicit direct routes and provider references fail closed.
	groups := map[string]bool{}
	for _, g := range doc.Groups {
		_, collision := names[g.Name]
		if g.Type != "select" || len(g.Proxies) == 0 || groups[g.Name] || collision || !domain.Name(g.Name) || reservedName(g.Name) {
			return nil, unsupported
		}
		groups[g.Name] = true
		members := map[string]bool{}
		for _, ref := range g.Proxies {
			i, ok := names[ref]
			if !ok || members[ref] || len(nodes[i].Groups) >= 32 {
				return nil, unsupported
			}
			members[ref] = true
			nodes[i].Groups = append(nodes[i].Groups, g.Name)
		}
	}
	return nodes, nil
}

func reservedName(name string) bool {
	switch strings.ToUpper(name) {
	case "DIRECT", "REJECT", "REJECT-DROP", "COMPATIBLE", "PASS", "GLOBAL":
		return true
	default:
		return false
	}
}
