package wireguard

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
)

func TestImport(t *testing.T) {
	gen := func() string { b := make([]byte, 32); rand.Read(b); return base64.StdEncoding.EncodeToString(b) }
	profile := "[Interface]\nPrivateKey = " + gen() + "\nAddress=10.0.0.1/24,fd00::1/64\nDNS=10.0.0.53\nMTU=1400\nListenPort=51820\n[Peer]\nPublicKey=" + gen() + "\nPresharedKey=" + gen() + "\nEndpoint=192.0.2.1:2345\nAllowedIPs=10.0.1.0/24\nPersistentKeepalive=20\n[Peer]\nPublicKey=" + gen() + "\nAllowedIPs=::/0\nEndpoint=[2001:db8::1]:2345\n"
	c, e := Parse([]byte(profile))
	if e != nil || len(c.Peers) != 2 || len(c.DNS) != 1 || c.MTU != 1400 {
		t.Fatal(e)
	}
	data, e := c.DeviceConfig()
	if e != nil || strings.Contains(string(data), "Address") || strings.Contains(string(data), "DNS") || strings.Contains(string(data), "MTU") || strings.Count(string(data), "[Peer]") != 2 {
		t.Fatal("device config")
	}
	for _, bad := range []string{"", "[Peer]", profile + "PostUp = something", profile + "Table=123", profile + "Endpoint=192.0.2.2:400", strings.Replace(profile, "192.0.2.1", "unsafe.invalid", 1), strings.Replace(profile, "10.0.1.0", "10.0.1.2", 1), strings.Replace(profile, "1400", "100", 1), strings.Replace(profile, "::/0", "10.0.1.0/24", 1), strings.Replace(profile, c.PrivateKey, "bad", 1), profile + "\x00"} {
		if _, e := Parse([]byte(bad)); e == nil {
			t.Fatal("unsafe profile accepted")
		}
	}
}
func FuzzWireGuard(f *testing.F) {
	f.Add([]byte("[Interface]\nPrivateKey = invalid\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if c, e := Parse(b); e == nil {
			if _, e := c.DeviceConfig(); e != nil {
				t.Fatal(e)
			}
		}
	})
}
