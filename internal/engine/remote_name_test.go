package engine

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

const remoteName = "tunvexa-origin.invalid"

// Only the upstream test peer knows the address behind this reserved name.
// The worker and the HTTP client receive no hosts override or resolver.
func peerConfig(in map[string]any) ([]byte, error) {
	resolver := map[string]any{"type": "hosts", "tag": "peer-hosts", "predefined": map[string]string{remoteName: "127.0.0.1"}}
	return json.Marshal(map[string]any{
		"inbounds":  []any{in},
		"dns":       map[string]any{"servers": []any{resolver}},
		"outbounds": []any{map[string]string{"type": "direct", "domain_resolver": "peer-hosts"}},
	})
}

func remoteDestination(t *testing.T, ctx context.Context, s Spec) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	leaf := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{remoteName},
		NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, leaf, leaf, public, private)
	if err != nil {
		t.Fatal(err)
	}
	root, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	s.roots = x509.NewCertPool()
	s.roots.AddCert(root)
	var hits atomic.Int32
	origin := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead || r.TLS == nil || r.TLS.ServerName != remoteName {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		hits.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	origin.TLS = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: private}}}
	origin.StartTLS()
	defer origin.Close()
	s.Probe = "https://" + net.JoinHostPort(remoteName, strconv.Itoa(origin.Listener.Addr().(*net.TCPAddr).Port)) + "/"
	if err = s.probe(ctx); err != nil || hits.Load() != 2 {
		t.Fatal("remote-only hostname did not reach TLS origin on both listeners", err)
	}
}
