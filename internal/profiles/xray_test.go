package profiles

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

func TestXrayImport(t *testing.T) {
	const addr = `"address":"example.invalid","port":443`
	const vless = `{"vnext":[{` + addr + `,"users":[{"id":"` + id + `","encryption":"none"}]}]}`
	const vmess = `{` + addr + `,"id":"` + id + `","security":"auto","alterId":0}`
	const secret = `{` + addr + `,"password":"synthetic"}`
	const tls = `"security":"tls","tlsSettings":{"serverName":"example.invalid","alpn":["h2"]}`
	pub := base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	reality := `"security":"reality","realitySettings":{"serverName":"example.invalid","fingerprint":"chrome","publicKey":"` + pub + `","shortId":"ab"}`
	for _, tc := range []struct{ proto, data, stream, network string }{
		{"vless", vless, tls, "tcp"},
		{"vless", vless, reality, "tcp"},
		{"vless", vless, strings.Replace(reality, "publicKey", "password", 1), "tcp"},
		{"vmess", vmess, `"network":"ws","wsSettings":{"path":"/lab","headers":{"Host":"example.invalid"}}`, "ws"},
		{"vmess", vmess, `"network":"grpc","grpcSettings":{"serviceName":"lab"}`, "grpc"},
		{"trojan", `{"servers":[` + secret + `]}`, tls + `,"network":"httpupgrade","httpupgradeSettings":{"host":"example.invalid","path":"/lab"}`, "httpupgrade"},
		{"shadowsocks", `{` + addr + `,"password":"synthetic","method":"aes-256-gcm"}`, "", "tcp"},
		{"vless", strings.Replace(vless, "none", "unsupported", 1), tls, ""},
		{"vless", vless, `"network":"xhttp"`, ""},
		{"vless", vless, `"security":"reality"`, ""},
		{"vless", vless, `"security":"tls","tlsSettings":{"allowInsecure":true}`, ""},
		{"vless", vless, `"security":"none","tlsSettings":{}`, ""},
		{"vless", vless, `"security":"unknown"`, ""},
		{"vmess", strings.Replace(vmess, "0}", "1}", 1), tls, ""},
		{"vmess", vmess, `"network":"grpc"`, ""},
		{"vmess", vmess, `"network":"ws","wsSettings":{"headers":{"X-Key":"x"}}`, ""},
		{"vmess", vmess, `"network":"ws","wsSettings":{"path":"/?ed=80"}`, ""},
		{"vmess", vmess, `"grpcSettings":{}`, ""},
		{"trojan", secret, "", ""},
		{"trojan", `{"servers":[` + secret + `,` + secret + `]}`, tls, ""},
		{"socks", `{"servers":[]}`, "", ""},
		{"http", `{"servers":[{` + addr + `,"users":[{"user":"a"},{"user":"b"}]}]}`, "", ""},
		{"freedom", `{}`, "", ""},
	} {
		raw := fmt.Sprintf(`{"outbounds":[{"protocol":"%s","settings":%s,"streamSettings":{%s}}]}`, tc.proto, tc.data, tc.stream)
		nodes, e := ParseAs([]byte(raw), "xray")
		if tc.network == "" {
			if e == nil {
				t.Errorf("accepted incompatible %s", tc.proto)
			}
			continue
		}
		if e != nil || len(nodes) != 1 || nodes[0].Out.Network() != tc.network {
			t.Errorf("%s %s %v", tc.proto, tc.network, e)
		}
	}
}
