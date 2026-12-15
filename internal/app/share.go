package app

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"

	"tunvexa/internal/clipboard"
	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

// CopyShare writes one share link to the clipboard. The link is not returned.
func (s Store) CopyShare(ctx context.Context, id string) error {
	var line string
	err := s.transaction(false, func(state *snapshot) error {
		for _, r := range state.Records {
			if r.Meta.ID != id {
				continue
			}
			if r.OC != nil || r.WG != nil || len(r.OVPN) > 0 {
				return domain.Fail(domain.Unsupported, "Export this profile as an encrypted file instead of a share link.")
			}
			built, e := shareURI(r)
			if e != nil {
				return e
			}
			line = built
			return nil
		}
		return missing
	})
	if err != nil {
		return err
	}
	b := []byte(line)
	defer clear(b)
	if e := clipboard.Write(ctx, b); e != nil {
		return domain.Fail(domain.Dependency, "Clipboard unavailable. The share link was not printed.")
	}
	return nil
}

func shareURI(r record) (string, error) {
	o := r.Out
	host := o.Server
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	hp := host + ":" + strconv.Itoa(int(o.Port))
	q := url.Values{}
	var raw string
	switch o.Type {
	case "vless":
		q.Set("encryption", "none")
		if o.TLS == nil {
			q.Set("security", "none")
		} else if o.TLS.Reality != nil {
			q.Set("security", "reality")
			q.Set("pbk", o.TLS.Reality.PublicKey)
			q.Set("sid", o.TLS.Reality.ShortID)
			if o.TLS.UTLS != nil {
				q.Set("fp", o.TLS.UTLS.Fingerprint)
			}
		} else {
			q.Set("security", "tls")
		}
		if o.TLS != nil && o.TLS.SNI != "" {
			q.Set("sni", o.TLS.SNI)
		}
		if o.Flow != "" {
			q.Set("flow", o.Flow)
		}
		transportQuery(q, o.Transport)
		raw = "vless://" + o.UUID + "@" + hp + "?" + q.Encode()
	case "trojan", "hysteria2", "anytls":
		if o.TLS != nil && o.TLS.SNI != "" {
			q.Set("sni", o.TLS.SNI)
		}
		transportQuery(q, o.Transport)
		raw = o.Type + "://" + url.PathEscape(o.Password) + "@" + hp
		if enc := q.Encode(); enc != "" {
			raw += "?" + enc
		}
	case "shadowsocks":
		raw = "ss://" + url.UserPassword(o.Method, o.Password).String() + "@" + hp
	case "socks":
		raw = "socks" + o.Version + "://" + url.UserPassword(o.Username, o.Password).String() + "@" + hp
	case "http":
		scheme := "http"
		if o.TLS != nil {
			scheme = "https"
		}
		raw = scheme + "://" + url.UserPassword(o.Username, o.Password).String() + "@" + hp
	case "vmess":
		netName := "tcp"
		path := ""
		if o.Transport != nil {
			netName = o.Transport.Type
			path = o.Transport.Path
		}
		tls := ""
		sni := ""
		if o.TLS != nil {
			tls = "tls"
			sni = o.TLS.SNI
		}
		payload, e := json.Marshal(map[string]string{"v": "2", "ps": r.Meta.Label, "add": o.Server, "port": strconv.Itoa(int(o.Port)), "id": o.UUID, "aid": "0", "net": netName, "type": "none", "host": "", "path": path, "tls": tls, "sni": sni, "scy": o.Security})
		if e != nil {
			return "", domain.Fail(domain.Unsupported, "This profile cannot be copied as a share link.")
		}
		raw = "vmess://" + base64Encode(payload)
	default:
		return "", domain.Fail(domain.Unsupported, "This profile cannot be copied as a share link.")
	}
	if o.Type != "vmess" && domain.Name(r.Meta.Label) {
		raw += "#" + url.PathEscape(r.Meta.Label)
	}
	if _, err := profiles.Parse([]byte(raw)); err != nil {
		return "", domain.Fail(domain.Unsupported, "This profile cannot be copied as a share link.")
	}
	return raw, nil
}

func transportQuery(q url.Values, t *profiles.Transport) {
	if t == nil || t.Type == "" || t.Type == "tcp" {
		return
	}
	q.Set("type", t.Type)
	if t.Path != "" {
		q.Set("path", t.Path)
	}
	if t.Host != "" {
		q.Set("host", t.Host)
	}
	if t.Service != "" {
		q.Set("serviceName", t.Service)
	}
	if t.Mode != "" {
		q.Set("mode", t.Mode)
	}
}

func base64Encode(b []byte) string {
	const table = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var out strings.Builder
	for i := 0; i < len(b); i += 3 {
		var n uint32
		remain := len(b) - i
		switch {
		case remain >= 3:
			n = uint32(b[i])<<16 | uint32(b[i+1])<<8 | uint32(b[i+2])
		case remain == 2:
			n = uint32(b[i])<<16 | uint32(b[i+1])<<8
		default:
			n = uint32(b[i]) << 16
		}
		out.WriteByte(table[n>>18&63])
		out.WriteByte(table[n>>12&63])
		if remain == 1 {
			out.WriteString("==")
			break
		}
		out.WriteByte(table[n>>6&63])
		if remain == 2 {
			out.WriteByte('=')
			break
		}
		out.WriteByte(table[n&63])
	}
	return out.String()
}
