package app

import (
	"reflect"
	"testing"
	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

func TestShareCredentialsAndTransport(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"
	for i, uri := range []string{
		"trojan://a%3Ab%40c@edge.example:443?sni=one.example&alpn=h2,http%2F1.1&type=ws&host=ws.example&path=%2Fa",
		"tuic://" + id + ":a%3Ab%40c@[2001:db8::1]:443?sni=two.example&alpn=h3",
		"https://u:abc%40d@edge.example:443?sni=one.example&alpn=http%2F1.1",
		"vless://" + id + "@edge.example:443?security=tls&type=grpc&serviceName=myService&alpn=h2",
		"socks4a://[2001:db8::1]:1080",
		"ss://aes-256-gcm:a%3Ab%40c@edge.example:1080",
		"hy2://a%40b%3Ac@edge.example:443",
		"anytls://a%40b%3Ac@edge.example:443",
	} {
		nodes, e := profiles.Parse([]byte(uri))
		if e != nil {
			t.Fatal(i, e)
		}
		r := record{Out: nodes[0].Out, Meta: domain.Profile{Label: "Unit #1 / %"}}
		roundTrip(t, r)
	}
}

func roundTrip(t *testing.T, r record) {
	t.Helper()
	uri, e := shareURI(r)
	if e != nil {
		t.Fatal(e)
	}
	nodes, e := profiles.Parse([]byte(uri))
	if e != nil || len(nodes) != 1 || !reflect.DeepEqual(nodes[0].Out, r.Out) || nodes[0].Label != r.Meta.Label {
		t.Fatal("share link changed profile")
	}
}

func TestVMessShare(t *testing.T) {
	r := record{Meta: domain.Profile{Label: "Lab"}, Out: profiles.Outbound{Type: "vmess", UUID: "11111111-1111-4111-8111-111111111111", Server: "example.org", Port: 443, Security: "auto", TLS: &profiles.TLS{Enabled: true, ALPN: []string{"h2", "http/1.1"}, SNI: "edge.example"}, Transport: &profiles.Transport{Type: "ws", Path: "/ws", Headers: map[string]string{"Host": "edge.example"}}}}
	roundTrip(t, r)
	r.Out.Transport = &profiles.Transport{Type: "grpc", Service: "lab"}
	if raw, err := shareURI(r); err == nil || raw != "" {
		t.Fatal("lossy VMess conversion")
	}
	r.Out.Transport = nil
	r.Out.TLS.ALPN = []string{"comma,in-token"}
	if raw, err := shareURI(r); err == nil || raw != "" {
		t.Fatal("ambiguous ALPN conversion")
	}
}
