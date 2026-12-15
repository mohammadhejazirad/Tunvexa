package engine

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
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
