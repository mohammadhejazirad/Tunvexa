// Package ingest classifies untrusted text before anything is stored.
// It does not open network connections.
package ingest

import (
	"bytes"
	"encoding/base64"
	"net/url"
	"strings"
	"unicode/utf8"

	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
	"tunvexa/internal/subscriptions"
)

// Result counts what a later import may store. Body contains only accepted
// profile material and must be cleared by the caller.
type Result struct {
	Total, Profiles, Subscriptions, Duplicates, Invalid, Ambiguous int
	Format                                                         string
	Body                                                           []byte
	Notes                                                          []string
}

// Scan separates profiles from subscription URLs. HTTPS URLs without user
// info are reported as subscriptions and are not fetched. Invalid lines do
// not discard valid ones. Notes never include the input text.
func Scan(data []byte) (Result, error) {
	var r Result
	if len(data) > profiles.MaxBytes || !utf8.Valid(data) {
		return r, domain.Fail(domain.Invalid, "Invalid profile or subscription. Check the format, credentials and size limits.")
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	b := bytes.TrimSpace(data)
	if len(b) == 0 {
		return r, domain.Fail(domain.Invalid, "No profiles were found.")
	}
	if b[0] == '{' || bytes.HasPrefix(b, []byte("proxies:")) || !bytes.Contains(b, []byte("://")) {
		nodes, err := profiles.Parse(b)
		if err != nil {
			return r, err
		}
		r.Total = len(nodes)
		r.Profiles = len(nodes)
		r.Format = "auto"
		r.Body = append([]byte(nil), b...)
		return r, nil
	}
	seen := map[string]bool{}
	var lines [][]byte
	for line := range bytes.SplitSeq(b, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		if r.Total >= profiles.MaxRecords {
			return Result{}, domain.Fail(domain.Invalid, "Too many records.")
		}
		r.Total++
		if len(line) > 16384 {
			r.Invalid++
			continue
		}
		kind, body := classify(line)
		switch kind {
		case "profile":
			key := string(bytes.TrimSpace(body))
			if seen[key] {
				r.Duplicates++
				continue
			}
			seen[key] = true
			lines = append(lines, body)
			r.Profiles++
		case "subscription":
			r.Subscriptions++
			r.Ambiguous++
		default:
			r.Invalid++
		}
	}
	if r.Subscriptions > 0 {
		r.Notes = append(r.Notes, "HTTPS URLs without credentials were classified as subscriptions and were not fetched.")
	}
	if r.Invalid > 0 {
		r.Notes = append(r.Notes, "Invalid lines were skipped. Valid profiles can still be stored.")
	}
	if r.Profiles == 0 && r.Subscriptions == 0 {
		return r, domain.Fail(domain.Invalid, "No profiles were found.")
	}
	r.Format = "uri"
	r.Body = bytes.Join(lines, []byte("\n"))
	return r, nil
}

func classify(line []byte) (string, []byte) {
	s := string(line)
	if strings.Contains(s, "://") {
		return classifyURI(s)
	}
	raw, err := decode(s)
	defer clear(raw)
	if err != nil || !utf8.Valid(raw) || bytes.ContainsAny(raw, "\r\n") || !bytes.Contains(raw, []byte("://")) {
		return "invalid", nil
	}
	kind, body := classifyURI(string(bytes.TrimSpace(raw)))
	if kind != "profile" {
		return "invalid", nil
	}
	return kind, body
}

func classifyURI(s string) (string, []byte) {
	scheme, rest, ok := strings.Cut(s, "://")
	if !ok || rest == "" || strings.ContainsAny(scheme, " \t") {
		return "invalid", nil
	}
	switch strings.ToLower(scheme) {
	case "vless", "vmess", "trojan", "ss", "socks", "socks4", "socks4a", "socks5", "hysteria2", "hy2", "tuic", "anytls", "wireguard", "http":
		if _, err := profiles.Parse([]byte(s)); err != nil {
			return "invalid", nil
		}
		return "profile", []byte(s)
	case "https":
		u, e := url.Parse(s)
		if e != nil {
			return "invalid", nil
		}
		if u.User != nil {
			if _, err := profiles.Parse([]byte(s)); err != nil {
				return "invalid", nil
			}
			return "profile", []byte(s)
		}
		if !subscriptions.PublicURL(s) {
			return "invalid", nil
		}
		return "subscription", nil
	default:
		return "invalid", nil
	}
}

func decode(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if len(s) < 16 || strings.ContainsAny(s, " \t:#") {
		return nil, domain.Fail(domain.Invalid, "ignored")
	}
	enc := base64.StdEncoding
	if strings.ContainsAny(s, "-_") {
		enc = base64.URLEncoding
	}
	if len(s)%4 != 0 {
		enc = enc.WithPadding(base64.NoPadding)
	}
	return enc.Strict().DecodeString(s)
}
