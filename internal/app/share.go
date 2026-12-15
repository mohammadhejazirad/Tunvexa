package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/url"
	"reflect"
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
	unsupported := domain.Fail(domain.Unsupported, "This profile cannot be copied as a share link without losing settings.")
	if o.Validate() != nil {
		return "", unsupported
	}
	hp := net.JoinHostPort(o.Server, strconv.Itoa(int(o.Port)))
	q := url.Values{}
	if t := o.TLS; t != nil {
		if t.SNI != "" {
			q.Set("sni", t.SNI)
		}
		if len(t.ALPN) > 0 {
			q.Set("alpn", strings.Join(t.ALPN, ","))
		}
	}
	transportQuery(q, o.Transport)
	scheme := o.Type
	var auth *url.Userinfo
	switch o.Type {
	case "vless":
		auth = url.User(o.UUID)
		q.Set("encryption", "none")
		if o.TLS == nil {
			q.Set("security", "none")
		} else if r := o.TLS.Reality; r != nil {
			q.Set("security", "reality")
			q.Set("pbk", r.PublicKey)
			q.Set("sid", r.ShortID)
			q.Set("fp", o.TLS.UTLS.Fingerprint)
		} else {
			q.Set("security", "tls")
		}
		if o.Flow != "" {
			q.Set("flow", o.Flow)
		}
	case "tuic":
		auth = url.UserPassword(o.UUID, o.Password)
	case "trojan", "hysteria2", "anytls":
		auth = url.User(o.Password)
	case "shadowsocks":
		scheme = "ss"
		auth = url.UserPassword(o.Method, o.Password)
	case "socks", "http":
		if o.Type == "socks" {
			scheme += o.Version
		} else if o.TLS != nil {
			scheme = "https"
		}
		if o.Username != "" {
			auth = url.UserPassword(o.Username, o.Password)
		}
	case "vmess":
	default:
		return "", unsupported
	}
	u := url.URL{Scheme: scheme, Host: hp, User: auth, RawQuery: q.Encode(), Fragment: r.Meta.Label}
	raw := u.String()
	if o.Type == "vmess" {
		tls := ""
		if o.TLS != nil {
			tls = "tls"
		}
		mode, path := "none", q.Get("path")
		if o.Network() == "grpc" {
			mode, path = "gun", o.Transport.Service
		}
		payload, e := json.Marshal(map[string]string{
			"v": "2", "ps": r.Meta.Label, "add": o.Server, "port": strconv.Itoa(int(o.Port)),
			"id": o.UUID, "aid": "0", "net": o.Network(), "type": mode, "host": q.Get("host"),
			"path": path, "tls": tls, "sni": q.Get("sni"), "alpn": q.Get("alpn"), "scy": o.Security,
		})
		if e != nil {
			return "", unsupported
		}
		raw = "vmess://" + base64.StdEncoding.EncodeToString(payload)
	}
	nodes, e := profiles.ParseAs([]byte(raw), "uri")
	if e != nil || len(nodes) != 1 || !reflect.DeepEqual(o, nodes[0].Out) || nodes[0].Label != r.Meta.Label {
		return "", unsupported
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
	} else if host := t.Headers["Host"]; host != "" {
		q.Set("host", host)
	}
	if t.Service != "" {
		q.Set("serviceName", t.Service)
	}
	if t.Mode != "" {
		q.Set("mode", t.Mode)
	}
}
