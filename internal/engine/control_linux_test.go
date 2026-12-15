package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"tunvexa/internal/profiles"
)

func TestStrictLocalControl(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	var state atomic.Value
	var counters atomic.Pointer[Traffic]
	var cancels atomic.Int32
	state.Store(State{ID: "test", Phase: "Validating", Ports: Ports{SOCKS: 10808, HTTP: 10809}})
	stop, err := serve(dir, &state, &counters, func() error { cancels.Add(1); return nil })
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	for _, request := range [][]byte{{}, {1}, {2, 2}, {1, 0}, {1, 9}, {1, 2, 0}, {1, 2, 1, 1}} {
		c, e := net.DialUnix("unix", nil, &net.UnixAddr{Name: filepath.Join(dir, socketName), Net: "unix"})
		if e != nil {
			t.Fatal(e)
		}
		c.SetDeadline(time.Now().Add(2 * time.Second))
		c.Write(request)
		c.CloseWrite()
		answer, _ := io.ReadAll(c)
		c.Close()
		if len(answer) != 0 || cancels.Load() != 0 {
			t.Fatal("invalid request accepted", request)
		}
	}
	if st, e := Status(dir, false); e != nil || st.Phase != "Validating" {
		t.Fatal(st, e)
	}
	if st, e := Status(dir, true); e != nil || st.Phase != "Disconnecting" || cancels.Load() != 1 {
		t.Fatal(st, e)
	}
	if VerifyDaemon(dir, os.Getpid()) {
		t.Fatal("foreground session treated as daemon")
	}
	state.Store(State{Phase: "Disconnected", Daemon: true})
	if !VerifyDaemon(dir, os.Getpid()) || VerifyDaemon(dir, os.Getpid()+1) || VerifyDaemon(dir, 0) {
		t.Fatal("daemon peer identity mismatch")
	}
	if err = os.Chmod(filepath.Join(dir, socketName), 0666); err != nil {
		t.Fatal(err)
	}
	if _, e := Status(dir, true); e == nil || cancels.Load() != 1 {
		t.Fatal("used untrusted socket")
	}
}

func FuzzManagedStart(f *testing.F) {
	out := profiles.Outbound{Type: "http", Server: "127.0.0.1", Port: 8080}
	proxy, err := json.Marshal(startRequest{
		ID: "abc", Ports: Ports{SOCKS: 10808, HTTP: 10809}, Probe: "https://origin.invalid", Out: out,
	})
	if _, ok := decodeStart(proxy); err != nil || !ok {
		f.Fatal("invalid proxy seed")
	}
	tunnel, err := json.Marshal(tunnelStart{
		ID: "def", Plan: fmt.Sprintf("%064x", 42), Retry: true,
		Out: profiles.Outbound{Type: "vless", Server: "192.0.2.2", Port: 443,
			UUID: "33333333-3333-4333-8333-333333333333", TLS: &profiles.TLS{Enabled: true, SNI: "peer.test"}},
	})
	if _, ok := decodeTunnel(tunnel); err != nil || !ok {
		f.Fatal("invalid tunnel seed")
	}
	for _, b := range [][]byte{proxy, tunnel} {
		f.Add(b)
		f.Add(bytes.Replace(b, []byte("{"), []byte(`{"ID":"duplicate",`), 1))
		f.Add(append(bytes.Clone(b), 0))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		p, proxyOK := decodeStart(b)
		v, tunnelOK := decodeTunnel(b)
		if !proxyOK && !tunnelOK {
			return
		}
		if proxyOK == tunnelOK || len(b) > maxStart {
			t.Fatal("ambiguous or oversized managed request")
		}
		var decoded any = p
		if tunnelOK {
			decoded = v
			if len(v.Plan) != 64 || v.Out.Validate() != nil {
				t.Fatal("invalid authorization or outbound")
			}
		} else if p.Ports.Validate() != nil || p.Ports.Authenticated != (p.Auth != nil) {
			t.Fatal("invalid listener policy")
		}
		raw, err := json.Marshal(decoded)
		if err != nil || !bytes.Equal(raw, b) {
			t.Fatal("noncanonical managed request")
		}
		extra := bytes.Replace(raw, []byte("{"), []byte(`{"Command":"invalid",`), 1)
		_, proxyOK = decodeStart(extra)
		_, tunnelOK = decodeTunnel(extra)
		if proxyOK || tunnelOK {
			t.Fatal("unknown field accepted")
		}
	})
}

func FuzzControl(f *testing.F) {
	state, _ := json.Marshal(State{ID: "test", Phase: "Validating", Ports: Ports{SOCKS: 10808, HTTP: 10809}})
	f.Add(state)
	f.Add([]byte{1, 1})
	f.Add([]byte{1, 2})
	f.Add([]byte(`{"state":"Connected","ports":{"http":10809,"socks":10808}}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		op := requestOp(bytes.NewReader(b))
		if op != 0 && (len(b) != 2 || b[0] != 1 || (op != 1 && op != 2) || b[1] != op) {
			t.Fatal("malformed request accepted")
		}
		s, e := readState(bytes.NewReader(b))
		if e == nil && (!validStateIdentity(s) || len(b) > 2048 || s.Phase == "Connected" && s.Verified.IsZero()) {
			t.Fatal("malformed state accepted")
		}
	})
}

func TestStartFrames(t *testing.T) {
	r := startRequest{ID: "abc", Ports: Ports{SOCKS: 10808, HTTP: 10809}, Probe: "https://origin.invalid"}
	r.Out.Type, r.Out.Server, r.Out.Port = "http", "127.0.0.1", 8080
	b, _ := json.Marshal(r)
	if _, ok := decodeStart(b); !ok {
		t.Fatal("valid start refused")
	}
	for _, bad := range [][]byte{
		nil, bytes.Repeat([]byte("X"), maxStart+1), append(b, 'x'),
		bytes.Replace(b, []byte("abc"), []byte("../abc"), 1),
		bytes.Replace(b, []byte("https:"), []byte("http:"), 1),
		bytes.Replace(b, []byte("{"), []byte(`{"ID":"def",`), 1),
		bytes.Replace(b, []byte("{"), []byte(`{"exec":"untrusted",`), 1),
	} {
		if _, ok := decodeStart(bad); ok {
			t.Fatal("unsafe start frame")
		}
	}
}

func TestTunnelStateIdentity(t *testing.T) {
	state := State{Phase: "Verifying", Tunnel: "tvx0", ID: "abc", Daemon: true}
	data, _ := json.Marshal(state)
	if _, err := readState(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	for _, alter := range []func(*State){
		func(s *State) { s.Ports = Ports{SOCKS: 10808, HTTP: 10809} },
		func(s *State) { s.Daemon = false }, func(s *State) { s.Tunnel = "eth0" },
		func(s *State) { s.Xray = true }, func(s *State) { s.ProbeMS = 1 },
		func(s *State) { s.Phase = "Connected" }, func(s *State) { s.Phase = "Disconnected" },
	} {
		next := state
		alter(&next)
		b, _ := json.Marshal(next)
		if _, err := readState(bytes.NewReader(b)); err == nil {
			t.Fatal("accepted mixed or invalid tunnel state")
		}
	}
}
