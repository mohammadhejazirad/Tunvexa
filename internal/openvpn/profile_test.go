package openvpn

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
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

// Issue fresh keys in memory. No private material enters fixtures or logs.
func inlineClient(t *testing.T) (string, string, string, string) {
	t.Helper()
	caPub, caKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ca := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test authority"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageCertSign, IsCA: true, BasicConstraintsValid: true,
	}
	client := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "lab"},
		NotBefore: ca.NotBefore, NotAfter: ca.NotAfter, KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	block := func(kind string, b []byte) string {
		return string(pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: b}))
	}
	cert := func(subject *x509.Certificate, public ed25519.PublicKey) string {
		der, err := x509.CreateCertificate(rand.Reader, subject, ca, public, caKey)
		if err != nil {
			t.Fatal(err)
		}
		return block("CERTIFICATE", der)
	}
	keyPEM := func(private ed25519.PrivateKey) string {
		der, err := x509.MarshalPKCS8PrivateKey(private)
		if err != nil {
			t.Fatal(err)
		}
		return block("PRIVATE KEY", der)
	}
	authority, leaf := cert(ca, caPub), cert(client, pub)
	profile := "# comment\nclient\ndev tun\nnobind\nproto udp\nremote 192.0.2.2 1194\nremote-cert-tls server\nverify-x509-name gateway name\n"
	profile += "<ca>\n" + authority + "</ca>\n<cert>\n" + leaf + "</cert>\n<key>\n" + keyPEM(key) + "</key>\n"
	return profile, authority, leaf, keyPEM(caKey)
}

func TestInlineClient(t *testing.T) {
	profile, authority, leaf, otherKey := inlineClient(t)
	login := "<auth-user-pass>\nlab\n" + rand.Text() + "\n</auth-user-pass>\n"
	for _, sample := range []string{profile, strings.ReplaceAll(profile+login, "\n", "\r\n"), strings.Replace(profile, "proto udp", "proto tcp-client", 1)} {
		buf, err := Render([]byte(sample))
		if err != nil {
			t.Fatal(err)
		}
		for _, required := range []string{"dev tvxovpn0\n", "route-nopull\n", "ifconfig-noexec\n", "route-noexec\n", "script-security 0\n", "auth-nocache\n", "tls-version-min 1.2\n", "remote-cert-tls server\n", "verify-x509-name gateway name\n"} {
			if !strings.Contains(string(buf), required) {
				t.Fatalf("missing directive %q", required)
			}
		}
		if strings.Contains(string(buf), "# comment") || strings.Contains(string(buf), login) != strings.Contains(sample, "<auth-user-pass>") {
			t.Fatal("incorrect normalization")
		}
	}
	invalid := []string{
		strings.Replace(profile, authority, leaf, 1),
		strings.Replace(profile, leaf, authority, 1),
		strings.Replace(profile, leaf, leaf+leaf, 1),
		profile[:strings.Index(profile, "<key>")] + "<key>\n" + otherKey + "</key>\n",
		strings.Replace(profile, "</key>", "", 1),
		strings.Replace(profile, "dev tun", "dev tap", 1),
		strings.Replace(profile, "proto udp", "proto tcp-server", 1),
		strings.Replace(profile, "nobind", "nobind extra", 1),
		strings.Replace(profile, "remote-cert-tls server\n", "", 1),
		strings.Replace(profile, "verify-x509-name gateway name", "verify-x509-name gateway name-prefix", 1),
		profile + "<auth-user-pass>\nlab\n</auth-user-pass>\n",
		profile + "<auth-user-pass>\nlab\n</key>\n</auth-user-pass>\n",
		profile + login + login,
		profile + "management /tmp/test unix\n",
		profile + "up bad\n",
	}
	for i, sample := range invalid {
		if raw, err := Render([]byte(sample)); err != rejected || len(raw) != 0 {
			t.Fatalf("invalid client %d was not rejected cleanly", i)
		}
	}
}
