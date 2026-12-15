// Package migrate reads a v2rayN JSON export without modifying it.
// SQLite databases and custom core files are reported and skipped.
package migrate

import (
	"bytes"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

// Report contains counts only. It never includes passwords or subscription URLs.
type Report struct {
	Profiles      int      `json:"profiles"`
	Subscriptions int      `json:"subscriptions"`
	Skipped       int      `json:"skipped"`
	Notes         []string `json:"notes,omitempty"`
	Body          []byte   `json:"-"`
}

// ParseGUI reads guiNConfig.json content from v2rayN 7.25.6 field names.
// The source bytes are not retained except for accepted profile URIs in Body.
func ParseGUI(data []byte) (Report, error) {
	if len(data) == 0 || len(data) > profiles.MaxBytes || !utf8.Valid(data) {
		return Report{}, domain.Fail(domain.Invalid, "The v2rayN file could not be read.")
	}
	folded, err := fold(data)
	if err != nil {
		return Report{}, domain.Fail(domain.Invalid, "The v2rayN file is not the tested JSON export. SQLite guiNDB.db is not imported.")
	}
	var doc map[string]json.RawMessage
	if json.Unmarshal(folded, &doc) != nil {
		return Report{}, domain.Fail(domain.Invalid, "The v2rayN file is not the tested JSON export.")
	}
	var report Report
	report.Notes = append(report.Notes, "Read-only import of v2rayN 7.25.6 JSON fields. The source file was not modified.")
	var lines [][]byte
	for _, key := range []string{"profileitems", "vmess"} {
		raw, ok := doc[key]
		if !ok {
			continue
		}
		var items []map[string]any
		if json.Unmarshal(raw, &items) != nil {
			report.Skipped++
			report.Notes = append(report.Notes, "A profile list could not be read and was skipped.")
			continue
		}
		for _, item := range items {
			line, skip := profileURI(item)
			if skip != "" {
				report.Skipped++
				if !contains(report.Notes, skip) {
					report.Notes = append(report.Notes, skip)
				}
				continue
			}
			if _, err := profiles.Parse(line); err != nil {
				report.Skipped++
				continue
			}
			lines = append(lines, line)
			report.Profiles++
		}
	}
	for _, key := range []string{"subitem", "subs"} {
		raw, ok := doc[key]
		if !ok {
			continue
		}
		var items []map[string]any
		if json.Unmarshal(raw, &items) != nil {
			report.Notes = append(report.Notes, "A subscription list could not be read and was skipped.")
			continue
		}
		for _, item := range items {
			u, _ := item["url"].(string)
			if strings.HasPrefix(strings.ToLower(u), "https://") && !strings.Contains(u, "@") {
				report.Subscriptions++
			} else if u != "" {
				report.Skipped++
			}
		}
	}
	if report.Subscriptions > 0 {
		report.Notes = append(report.Notes, "Subscription URLs were counted and not fetched. Add each one with subs add after review.")
	}
	if report.Profiles == 0 && report.Subscriptions == 0 {
		return report, domain.Fail(domain.Invalid, "No supported v2rayN profiles were found.")
	}
	report.Body = bytes.Join(lines, []byte("\n"))
	return report, nil
}

func fold(data []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return json.Marshal(lower(v))
}

func lower(v any) any {
	switch t := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(t))
		for k, val := range t {
			m[strings.ToLower(k)] = lower(val)
		}
		return m
	case []any:
		for i := range t {
			t[i] = lower(t[i])
		}
		return t
	default:
		return v
	}
}

func profileURI(item map[string]any) ([]byte, string) {
	kind, _ := num(item["configtype"])
	if insecure(item["allowinsecure"]) {
		return nil, "Profiles that disable certificate checks were skipped."
	}
	switch kind {
	case 2:
		return nil, "Custom core files were skipped."
	case 9:
		return nil, "WireGuard entries were skipped. Import a .conf file instead."
	case 12, 13, 14, 101, 102:
		return nil, "Policy groups, chains, MASQUE, Naive and raw outbounds were skipped."
	}
	host, _ := item["address"].(string)
	port, _ := num(item["port"])
	pass, _ := item["password"].(string)
	user, _ := item["username"].(string)
	network, _ := item["network"].(string)
	path, _ := item["path"].(string)
	remarks, _ := item["remarks"].(string)
	sni, _ := item["sni"].(string)
	security, _ := item["streamsecurity"].(string)
	if !profiles.Host(host) || port < 1 || port > 65535 {
		return nil, "A profile with an unsupported address was skipped."
	}
	if !domain.Name(remarks) {
		remarks = ""
	}
	q := url.Values{}
	if network != "" && network != "tcp" {
		q.Set("type", network)
	}
	if path != "" {
		q.Set("path", path)
	}
	if sni != "" {
		q.Set("sni", sni)
	}
	var raw string
	switch kind {
	case 1:
		payload := map[string]string{"v": "2", "ps": remarks, "add": host, "port": strconv.Itoa(port), "id": pass, "aid": "0", "net": or(network, "tcp"), "type": "none", "host": "", "path": path, "tls": tlsName(security), "scy": "auto"}
		if sni != "" {
			payload["sni"] = sni
		}
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, "A VMess profile was skipped."
		}
		raw = "vmess://" + base64Std(b)
	case 3:
		method, _ := item["security"].(string)
		if method == "" {
			method = extra(item, "ssmethod")
		}
		if method == "" || pass == "" {
			return nil, "A Shadowsocks profile was missing a method and was skipped."
		}
		raw = "ss://" + url.UserPassword(method, pass).String() + "@" + hostPort(host, port)
	case 4:
		raw = "socks5://" + userinfo(user, pass) + hostPort(host, port)
	case 5:
		q.Set("encryption", "none")
		if security == "tls" || security == "reality" {
			q.Set("security", security)
		}
		raw = "vless://" + url.PathEscape(pass) + "@" + hostPort(host, port)
	case 6:
		q.Set("security", "tls")
		raw = "trojan://" + url.PathEscape(pass) + "@" + hostPort(host, port)
	case 7:
		raw = "hysteria2://" + url.PathEscape(pass) + "@" + hostPort(host, port)
	case 8:
		raw = "tuic://" + url.UserPassword(user, pass).String() + "@" + hostPort(host, port)
	case 10:
		scheme := "http"
		if security == "tls" {
			scheme = "https"
		}
		raw = scheme + "://" + userinfo(user, pass) + hostPort(host, port)
	case 11:
		raw = "anytls://" + url.PathEscape(pass) + "@" + hostPort(host, port)
	default:
		return nil, "An unrecognized profile type was skipped."
	}
	if q.Encode() != "" && kind != 1 && kind != 3 && kind != 4 && kind != 10 {
		raw += "?" + q.Encode()
	}
	if remarks != "" && kind != 1 {
		raw += "#" + url.PathEscape(remarks)
	}
	return []byte(raw), ""
}

func extra(item map[string]any, key string) string {
	box, _ := item["protoextraobj"].(map[string]any)
	if box == nil {
		box, _ = item["protocolextra"].(map[string]any)
	}
	s, _ := box[key].(string)
	return s
}

func insecure(v any) bool {
	s, _ := v.(string)
	return strings.EqualFold(s, "true") || s == "1"
}

func num(v any) (int, bool) {
	switch t := v.(type) {
	case json.Number:
		n, err := t.Int64()
		return int(n), err == nil
	case float64:
		return int(t), true
	default:
		return 0, false
	}
}

func hostPort(host string, port int) string {
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return host + ":" + strconv.Itoa(port)
}

func userinfo(user, pass string) string {
	if user == "" && pass == "" {
		return ""
	}
	return url.UserPassword(user, pass).String() + "@"
}

func tlsName(s string) string {
	if s == "tls" {
		return "tls"
	}
	return ""
}

func or(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

func contains(items []string, s string) bool {
	for _, item := range items {
		if item == s {
			return true
		}
	}
	return false
}

func base64Std(b []byte) string {
	const table = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var out strings.Builder
	for i := 0; i < len(b); i += 3 {
		var n uint32
		remain := len(b) - i
		switch {
		case remain >= 3:
			n = uint32(b[i])<<16 | uint32(b[i+1])<<8 | uint32(b[i+2])
			out.WriteByte(table[n>>18&63])
			out.WriteByte(table[n>>12&63])
			out.WriteByte(table[n>>6&63])
			out.WriteByte(table[n&63])
		case remain == 2:
			n = uint32(b[i])<<16 | uint32(b[i+1])<<8
			out.WriteByte(table[n>>18&63])
			out.WriteByte(table[n>>12&63])
			out.WriteByte(table[n>>6&63])
			out.WriteByte('=')
		default:
			n = uint32(b[i]) << 16
			out.WriteByte(table[n>>18&63])
			out.WriteByte(table[n>>12&63])
			out.WriteByte('=')
			out.WriteByte('=')
		}
	}
	return out.String()
}
