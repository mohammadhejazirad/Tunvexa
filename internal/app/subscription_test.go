//go:build linux

package app

import (
	"context"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"tunvexa/internal/domain"
)

func TestWatchTLS(t *testing.T) {
	// Keep the temporary CA out of the parent process's cached system roots.
	if os.Getenv("TUNVEXA_WATCH_TEST") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWatchTLS$")
		cmd.Env = append(os.Environ(), "TUNVEXA_WATCH_TEST=1", "GORACE=atexit_sleep_ms=0")
		if b, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("%v %s", e, b)
		}
		return
	}
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Header.Get("If-None-Match") == "known" {
			w.Header().Set("Subscription-Userinfo", "download=17; expire=1")
			w.Header().Set("ETag", "changed")
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("Subscription-Userinfo", "total=1000; upload=0")
		w.Header().Set("ETag", "known")
		io.WriteString(w, "socks5://example.invalid:1080#Office")
	}))
	defer server.Close()
	dir := t.TempDir()
	ca := filepath.Join(dir, "ca.pem")
	if e := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("SSL_CERT_FILE", ca)
	s := Store{Dir: filepath.Join(dir, "vault"), Pass: []byte("synthetic passphrase")}
	opts := SubscriptionOptions{Interval: 15 * time.Minute, Timeout: 5 * time.Second, PrivateIP: "127.0.0.1"}
	d, e := s.Subscribe(t.Context(), "Office", server.URL, opts)
	if e != nil || d.Added != 1 {
		t.Fatal(e, d)
	}
	if _, e = s.Subscribe(t.Context(), "Duplicate", server.URL, opts); e == nil {
		t.Fatal("duplicate accepted")
	}
	if requests.Load() != 1 {
		t.Fatal("redundant fetch")
	}
	list, e := s.List()
	if e != nil {
		t.Fatal(e)
	}
	id := list.Profiles[0].ID
	if _, e = s.Resolve(id); e != nil {
		t.Fatal(e)
	}
	if e = s.transaction(true, func(st *snapshot) error {
		st.Sources[0].Meta.NextCheck = time.Now().Add(-time.Hour)
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	var reports []Diff
	e = s.Watch(ctx, d.SourceID, false, func(report Diff) {
		reports = append(reports, report)
		if len(reports) == 2 {
			cancel()
		}
	})
	if e != nil || len(reports) != 2 || !reports[1].Unchanged || requests.Load() != 2 {
		t.Fatal(e, reports)
	}
	src, e := s.subscription(d.SourceID)
	q := src.Meta.Quota
	if e != nil || q.Total == nil || *q.Total != 1000 || q.Upload == nil || *q.Upload != 0 || q.Download == nil || *q.Download != 17 || src.ETag != "changed" {
		t.Fatal("304 metadata", e)
	}
	if delay := src.Meta.NextCheck.Sub(src.Meta.Updated); delay < 855*time.Second || delay > 945*time.Second {
		t.Fatal("jitter out of bounds", delay)
	}
	if _, e = s.Resolve(id); e == nil || domain.Public(e).Code != domain.Policy {
		t.Fatal("expired subscription allowed")
	}
	if e = s.Watch(t.Context(), d.SourceID, true, func(Diff) { t.Fatal("wrong watch route") }); e == nil {
		t.Fatal("changed route")
	}
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	if e = s.Watch(ctx, d.SourceID, false, func(Diff) { cancel() }); e != nil || requests.Load() != 2 {
		t.Fatal("early check", e)
	}
}

func TestSourcePolicy(t *testing.T) {
	s := Store{Dir: filepath.Join(t.TempDir(), "storage"), Pass: []byte("synthetic passphrase")}
	for _, opts := range []SubscriptionOptions{
		{ViaProxy: true}, {PrivateIP: "127.0.0.2"}, {Interval: time.Minute}, {Interval: -time.Second}, {Timeout: time.Hour}, {Timeout: time.Millisecond}, {PrivateIP: "127.0.0.1", ViaProxy: true},
	} {
		if _, e := s.Subscribe(t.Context(), "Office", "https://127.0.0.1", opts); e == nil {
			t.Fatal("accepted", opts)
		}
	}
	if _, e := s.Refresh(t.Context(), "missing", false, false); e == nil {
		t.Fatal("unknown ID")
	}
	if _, e := s.Subscribe(t.Context(), "", "https://127.0.0.1", SubscriptionOptions{}); e == nil {
		t.Fatal("empty name")
	}
	var legacy source
	legacy.Meta.Updated = time.Now()
	legacy.defaults()
	if legacy.Meta.NextCheck.Sub(legacy.Meta.Updated) != 24*time.Hour || legacy.Meta.TimeoutSeconds != 15 {
		t.Fatal("legacy defaults")
	}
}

func TestRotationRace(t *testing.T) {
	// Use a private trust store in the process running the HTTPS exchange.
	if os.Getenv("TUNVEXA_ROTATION_TEST") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRotationRace$")
		cmd.Env = append(os.Environ(), "TUNVEXA_ROTATION_TEST=1", "GORACE=atexit_sleep_ms=0")
		if b, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("%v %s", e, b)
		}
		return
	}
	dir := t.TempDir()
	s := Store{Dir: filepath.Join(dir, "vault"), Pass: []byte("synthetic passphrase")}
	var requests atomic.Int32
	arrived := make(chan struct{}, 1)
	resume := make(chan struct{})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path == "/replacement" && requests.Load() == 2 {
			select {
			case arrived <- struct{}{}:
			default:
			}
			select {
			case <-resume:
			case <-r.Context().Done():
				return
			}
		}
		io.WriteString(w, "socks5://example.invalid:1080#Office")
	}))
	defer server.Close()
	ca := filepath.Join(dir, "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SSL_CERT_FILE", ca)
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	opts := SubscriptionOptions{PrivateIP: "127.0.0.1"}
	d, e := s.Subscribe(ctx, "Office", server.URL, opts)
	if e != nil {
		t.Fatal(e)
	}
	target := server.URL + "/replacement"
	for _, input := range []struct {
		url string
		via bool
	}{{target, true}, {"https://127.0.0.1:1/path", false}} {
		if _, err := s.RotateSubscription(ctx, d.SourceID, input.url, false, input.via); err == nil || domain.Public(err).Code != domain.Policy {
			t.Fatal("route or private port change accepted")
		}
	}
	if requests.Load() != 1 {
		t.Fatal("unexpected provider contact")
	}
	result := make(chan error, 1)
	go func() { _, err := s.RotateSubscription(ctx, d.SourceID, target, false, false); result <- err }()
	select {
	case <-arrived:
	case <-ctx.Done():
		t.Fatal("rotation did not reach provider")
	}
	// The new URL is claimed by a second source while the first fetch is in flight.
	second, err := s.Subscribe(ctx, "Backup", target, opts)
	if err != nil {
		t.Fatal(err)
	}
	close(resume)
	if err := <-result; err == nil {
		t.Fatal("duplicate from in-flight rotation accepted")
	}
	original, err := s.subscription(d.SourceID)
	if err != nil || original.URL != server.URL {
		t.Fatal("original source lost")
	}
	other, err := s.subscription(second.SourceID)
	if err != nil || other.URL != target {
		t.Fatal("second source lost")
	}
	if _, err := s.RotateSubscription(ctx, d.SourceID, target, false, false); err == nil {
		t.Fatal("duplicate URL accepted")
	}
	if requests.Load() != 3 {
		t.Fatal("duplicate URL contacted")
	}
}
