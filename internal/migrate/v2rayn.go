// Package migrate reads a v2rayN JSON export without modifying it.
// SQLite databases and custom core files are reported and skipped.
package migrate

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
	"tunvexa/internal/subscriptions"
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
	doc, err := document(data)
	if err != nil {
		return Report{}, err
	}
	count, size := 0, 0
	var report Report
	report.Notes = append(report.Notes, "Read-only import of v2rayN 7.25.6 JSON fields. The source file was not modified.")
	var lines [][]byte
	for _, key := range []string{"profileitems", "vmess"} {
		raw, ok := doc[key]
		if !ok {
			continue
		}
		items, valid := raw.([]any)
		if !valid {
			report.Skipped++
			report.Notes = append(report.Notes, "A profile list could not be read and was skipped.")
			continue
		}
		count += len(items)
		if count > profiles.MaxRecords {
			return Report{}, malformed
		}
		for _, v := range items {
			item, ok := v.(map[string]any)
			if !ok {
				report.Skipped++
				continue
			}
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
			size += len(line) + 1
			if size > profiles.MaxBytes+1 {
				return Report{}, malformed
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
		items, valid := raw.([]any)
		if !valid {
			report.Notes = append(report.Notes, "A subscription list could not be read and was skipped.")
			continue
		}
		count += len(items)
		if count > profiles.MaxRecords {
			return Report{}, malformed
		}
		for _, v := range items {
			item, ok := v.(map[string]any)
			if !ok {
				report.Skipped++
				continue
			}
			u, _ := item["url"].(string)
			if subscriptions.PublicURL(u) {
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

func profileURI(item map[string]any) ([]byte, string) {
	kind, ok := num(item["configtype"])
	if !ok {
		return nil, "An invalid profile type was skipped."
	}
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
	const incompatible = "A profile had unsupported security, credentials or transport settings and was skipped."
	for k, v := range item {
		if v == nil || v == "" {
			continue
		}
		switch k {
		case "configtype", "port", "allowinsecure", "indexid", "subid", "sort", "issub", "configversion":
		case "protoextraobj", "protocolextra":
			box, ok := v.(map[string]any)
			if !ok || len(box) > 1 {
				return nil, incompatible
			}
			for name, x := range box {
				if name != "ssmethod" || kind != 3 {
					return nil, incompatible
				}
				if _, ok := x.(string); !ok {
					return nil, incompatible
				}
			}
		case "address", "password", "username", "network", "path", "remarks", "sni", "streamsecurity", "security", "requesthost", "alpn", "flow", "publickey", "shortid", "fingerprint":
			if _, ok := v.(string); !ok {
				return nil, incompatible
			}
		default:
			return nil, incompatible
		}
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
	field := func(k string) string { v, _ := item[k].(string); return v }
	if security != "" && security != "none" && security != "tls" && security != "reality" {
		return nil, incompatible
	}
	if security == "reality" && kind != 5 || security == "tls" && (kind == 3 || kind == 4) ||
		security == "none" && (kind == 6 || kind == 7 || kind == 8 || kind == 11) {
		return nil, incompatible
	}
	if user != "" && kind != 4 && kind != 8 && kind != 10 {
		return nil, incompatible
	}
	if field("security") != "" && kind != 1 && kind != 3 && !(kind == 5 && field("security") == "none") {
		return nil, incompatible
	}
	if network != "" && network != "tcp" && kind != 1 && kind != 5 && kind != 6 {
		return nil, incompatible
	}
	if (kind == 7 || kind == 8) && network != "" {
		return nil, incompatible
	}
	q := url.Values{}
	if network != "" && network != "tcp" {
		q.Set("type", network)
	}
	for key, value := range map[string]string{"sni": sni, "path": path, "host": field("requesthost"), "alpn": field("alpn"), "flow": field("flow"), "pbk": field("publickey"), "sid": field("shortid"), "fp": field("fingerprint")} {
		if value != "" {
			q.Set(key, value)
		}
	}
	if q.Has("flow") && kind != 5 || security != "reality" && (q.Has("pbk") || q.Has("sid") || q.Has("fp")) {
		return nil, incompatible
	}
	if network == "grpc" && kind != 1 {
		q.Del("path")
		q.Set("serviceName", path)
	}
	var raw string
	switch kind {
	case 1:
		payload := map[string]string{"v": "2", "ps": remarks, "add": host, "port": strconv.Itoa(port), "id": pass, "aid": "0", "net": or(network, "tcp"), "type": "none", "host": field("requesthost"), "alpn": field("alpn"), "path": path, "tls": tlsName(security), "scy": or(field("security"), "auto")}
		if sni != "" {
			payload["sni"] = sni
		}
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, "A VMess profile was skipped."
		}
		raw = "vmess://" + base64.StdEncoding.EncodeToString(b)
	case 3:
		method, _ := item["security"].(string)
		if a, b := methodFrom(item, "protoextraobj"), methodFrom(item, "protocolextra"); a != "" && b != "" && a != b {
			return nil, incompatible
		} else if x := or(a, b); method == "" {
			method = x
		} else if x != "" && x != method {
			return nil, incompatible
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
		raw = "vless://" + url.User(pass).String() + "@" + hostPort(host, port)
	case 6:
		q.Set("security", "tls")
		raw = "trojan://" + url.User(pass).String() + "@" + hostPort(host, port)
	case 7:
		raw = "hysteria2://" + url.User(pass).String() + "@" + hostPort(host, port)
	case 8:
		raw = "tuic://" + url.UserPassword(user, pass).String() + "@" + hostPort(host, port)
	case 10:
		scheme := "http"
		if security == "tls" {
			scheme = "https"
		}
		raw = scheme + "://" + userinfo(user, pass) + hostPort(host, port)
	case 11:
		raw = "anytls://" + url.User(pass).String() + "@" + hostPort(host, port)
	default:
		return nil, "An unrecognized profile type was skipped."
	}
	if q.Encode() != "" && kind != 1 {
		raw += "?" + q.Encode()
	}
	if remarks != "" && kind != 1 {
		raw += "#" + url.PathEscape(remarks)
	}
	return []byte(raw), ""
}

func methodFrom(item map[string]any, boxName string) string {
	box, _ := item[boxName].(map[string]any)
	method, _ := box["ssmethod"].(string)
	return method
}

func insecure(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case json.Number:
		return x.String() != "0"
	case string:
		return x != "" && x != "0" && !strings.EqualFold(x, "false")
	default:
		return true
	}
}

func num(v any) (int, bool) {
	x, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	n, e := strconv.ParseUint(x.String(), 10, 16)
	return int(n), e == nil
}

func hostPort(host string, port int) string { return net.JoinHostPort(host, strconv.Itoa(port)) }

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
