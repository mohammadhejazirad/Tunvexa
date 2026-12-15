package openvpn

import (
	"strings"
	"testing"
)

func TestUnsafe(t *testing.T) {
	for _, v := range []string{"up /bin/false", "down evil", "script-security 2", "plugin a", "management 127.0.0.1 22", "ca ../ca.crt", "auth-user-pass secret", "<auth-user-pass>\ntest\n</auth-user-pass>\nup bad", "remote example.org 443", "remote 127.0.0.1 1194", "verify-x509-name * name", "remote-cert-tls client", "<key>\nunknown\n</key>", "client\nclient", strings.Repeat("x", 600000)} {
		if _, e := Render([]byte(v)); e == nil {
			t.Fatal("untrusted configuration accepted")
		}
	}
}
func FuzzOpenVPN(f *testing.F) {
	f.Add([]byte("client\ndev tun\n"))
	f.Fuzz(func(t *testing.T, b []byte) { _, _ = Render(b) })
}
