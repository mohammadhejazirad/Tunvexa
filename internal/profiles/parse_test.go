package profiles

import (
	"encoding/base64"
	"strings"
	"testing"
)

const id = "00000000-0000-4000-8000-000000000001"
const socks = "socks5://u:p@EXAMPLE.com:1080#Office"
const yamlList = "proxies:\n  - name: A\n    type: socks5\n    server: example.com\n    port: 1080\n"

func TestFormats(t *testing.T) {
	for _, s := range []string{
		socks, "http://[::1]:8080", "https://example.com:443", "socks4a://example.com:1080",
		"ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-256-gcm:p")) + "@example.com:8080",
		"ss://" + base64.StdEncoding.EncodeToString([]byte("aes-128-gcm:p@example.com:456")),
		"ss://2022-blake3-aes-128-gcm:" + base64.StdEncoding.EncodeToString(make([]byte, 16)) + "@example.com:443",
		"trojan://p@example.com:443?sni=example.com&alpn=h2,http%2F1.1&type=grpc&serviceName=test",
		"vless://" + id + "@example.com:443?security=tls&encryption=none&type=ws&path=%2Fa&host=example.com",
		"vless://" + id + "@example.com:443?security=tls&type=httpupgrade&host=example.com&path=%2Fa", "hy2://p@example.com:443", "tuic://" + id + ":p@example.com:443", "anytls://p@example.com:443",
		"vmess://" + base64.StdEncoding.EncodeToString([]byte(`{"v":"2","id":"`+id+`","add":"example.com","port":"443","net":"tcp","tls":"tls","alpn":"h2"}`)),
		yamlList,
		`{"outbounds":[{"type":"socks","tag":"A","server":"example.com","server_port":80,"version":"5"}]}`,
		`{"outbounds":[{"protocol":"socks","settings":{"servers":[{"address":"example.com","port":80,"users":[{"user":"a","pass":"b"}]}]}}]}`,
	} {
		got, err := Parse([]byte(s))
		if err != nil || len(got) != 1 {
			t.Errorf("%s %v", s, err)
		}
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		got, err := Parse([]byte(enc.EncodeToString([]byte(socks + "\r\n" + socks))))
		if err != nil || len(got) != 2 || got[0].Out.Server != "example.com" || got[0].Label != "Office" {
			t.Fatal(err)
		}
	}
}
func TestReject(t *testing.T) {
	for _, s := range []string{
		"", "%%%", "\xff", strings.Repeat("x", MaxBytes+1), strings.Repeat(socks+"\n", MaxRecords+1),
		socks + "%1b]3", "http://host:0", "http://host:65536", "http://host:80/path", "http://:x@host:80",
		"socks5://example.com:1080?type=ws", "ftp://host:22", "vless://bad@host:443", "trojan://p@host:443?insecure=1",
		"trojan://p@host:443?security=none", "trojan://p@host:443?type=xhttp", "trojan://p@host:443?type=ws&host=%0D",
		"http://host:80?foo=a", "http://host:80?sni=a", "http://host:80?sni=a&sni=b", "ss://bad", "ss://none:x@host:80",
		"vmess://x", "vmess://e30=", "tuic://no@host:443", "socks4://u:p@host:80", "hy2://a:b@host:443",
		"proxies: &a [*a]", yamlList + "    skip-cert-verify: true", yamlList + "---\nproxies:", yamlList + "proxy-groups: []",
		`{"outbounds":[],"OUTBOUNDS":[]}`, `{"outbounds":[{"type":"direct"}]}`, `{"outbounds":[]}{}`, `{"a":null}`,
		`{"outbounds":[{"type":"http","server":"example.com","server_port":80,"tls":{"enabled":true,"insecure":true}}]}`,
		`{"a":` + strings.Repeat("[", 30) + strings.Repeat("]", 30) + "}", socks + "\ninvalid",
	} {
		if _, e := Parse([]byte(s)); e == nil {
			t.Errorf("accepted %.80s", s)
		}
	}
}
func FuzzParse(f *testing.F) {
	for _, s := range []string{socks, yamlList, `{"outbounds":[]}`, "ss://xx"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		nodes, e := Parse(b)
		if e == nil {
			for _, n := range nodes {
				if n.Out.Validate() != nil {
					t.Fatal("unvalidated node")
				}
			}
		}
	})
}

func TestManualFormat(t *testing.T) {
	valid := map[string]string{
		"base64": base64.RawURLEncoding.EncodeToString([]byte(socks)),
		"uri":    socks, "clash": yamlList,
		"sing-box": `{"outbounds":[{"type":"http","server":"example.com","server_port":80}]}`,
		"xray":     `{"outbounds":[{"protocol":"http","settings":{"servers":[{"address":"example.invalid","port":8080}]}}]}`,
	}
	for kind, s := range valid {
		for format := range valid {
			_, err := ParseAs([]byte(s), format)
			if (kind == format) != (err == nil) {
				t.Errorf("%s as %s got %v", kind, format, err)
			}
		}
	}
	if _, e := ParseAs([]byte(socks), "unknown"); e == nil {
		t.Fatal("unknown format")
	}
	nodes, e := Parse([]byte(strings.Repeat(socks+"\n", MaxRecords)))
	if e != nil || len(nodes) != MaxRecords {
		t.Fatal(e, len(nodes))
	}
}

func TestClashManualGroups(t *testing.T) {
	const group = "proxy-groups:\n  - name: Team\n    type: select\n    proxies:\n      - A\n"
	nodes, e := Parse([]byte(yamlList + group))
	if e != nil || len(nodes[0].Groups) != 1 || nodes[0].Groups[0] != "Team" {
		t.Fatal(e)
	}
	for _, bad := range []string{
		strings.Replace(group, "select", "fallback", 1),
		strings.Replace(group, "Team", "A", 1),
		strings.Replace(group, "Team", "GLOBAL", 1),
		strings.Replace(group, "- A", "- DIRECT", 1),
		strings.Replace(group, "- A", "- Missing", 1),
		group + "      - A\n",
		group + "  - name: Team\n    type: select\n    proxies:\n      - A\n",
		group + "    url: https://example.invalid\n",
		"proxy-providers:\n  group:\n    type: http\n",
	} {
		if _, err := Parse([]byte(yamlList + bad)); err == nil {
			t.Fatal("unsafe group", bad)
		}
	}
}

func TestVLESSAuthenticatedTLS(t *testing.T) {
	base := "vless://" + id + "@example.invalid:443?security="
	key := base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	params := "reality&fp=chrome&sni=example.com&pbk=" + key + "&sid=abcdef"
	for _, query := range []string{"tls&flow=xtls-rprx-vision", params, params + "&flow=xtls-rprx-vision"} {
		nodes, e := Parse([]byte(base + query))
		if e != nil || nodes[0].Out.TLS == nil {
			t.Fatal(e)
		}
	}
	for _, query := range []string{"none&flow=xtls-rprx-vision", "tls&flow=invalid", "tls&sid=aabb", "tls&fp=chrome", "tls&flow=xtls-rprx-vision&type=ws",
		params + "a", params + "xx", params + "00aa00aa00aa", params + "&alpn=h2", params + "&type=ws", strings.Replace(params, key, "invalid", 1),
		strings.Replace(params, "chrome", "test", 1), strings.Replace(params, "example.com", "127.0.0.1", 1), strings.Replace(params, "&fp=chrome", "", 1), strings.Replace(params, "&sni=example.com", "", 1)} {
		if _, e := Parse([]byte(base + query)); e == nil {
			t.Errorf("accepted %q", query)
		}
	}
}

func TestVMessV2GRPC(t *testing.T) {
	const valid = `{"v":2,"port":443,"id":"` + id + `","aid":0,"add":"edge.example","scy":"auto","net":"grpc","type":"gun","path":"lab.Service","host":"","sni":"peer.example","tls":"tls","alpn":"h2","fp":"","insecure":"0","vcn":"","pcs":""}`
	link := func(raw string) []byte {
		return []byte("vmess://" + base64.RawURLEncoding.EncodeToString([]byte(raw)))
	}
	for _, mode := range []string{"gun", "none", ""} {
		nodes, err := Parse(link(strings.Replace(valid, "gun", mode, 1)))
		if err != nil || len(nodes) != 1 {
			t.Fatal("VMess import", err)
		}
		o := nodes[0].Out
		if o.Network() != "grpc" || o.Transport.Service != "lab.Service" || o.Transport.Path != "" ||
			o.TLS == nil || o.TLS.SNI != "peer.example" || len(o.TLS.ALPN) != 1 || o.TLS.ALPN[0] != "h2" {
			t.Fatal("lost VMess transport or TLS options")
		}
	}
	for _, bad := range [][2]string{
		{"gun", "multi"}, {"lab.Service", ""}, {"grpc", "ws"}, {`"v":2`, `"v":2.0`},
		{`"host":""`, `"host":"else.example"`}, {`"insecure":"0"`, `"insecure":"1"`},
		{`"insecure":"0"`, `"insecure":true`}, {`"vcn":""`, `"vcn":"peer.example"`},
		{`"pcs":""`, `"pcs":"pin"`}, {`"fp":""`, `"fp":"chrome"`}, {`"aid":0`, `"aid":1`},
	} {
		if _, err := Parse(link(strings.Replace(valid, bad[0], bad[1], 1))); err == nil {
			t.Fatal("unsafe or lossy VMess conversion", bad[0])
		}
	}
}
