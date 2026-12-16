package network

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestGuardServicePolicy(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "policy.json")
	cfg := guardConfig{Version: 1, UID: 1000, SSH: "192.0.2.2 34444 192.0.2.1 43210",
		Policy: Policy{Endpoint: netip.MustParseAddrPort("192.0.2.2:443"), MTU: 1400}}
	good, err := json.Marshal(cfg)
	if err != nil || os.Chmod(dir, 0700) != nil || os.WriteFile(file, good, 0600) != nil {
		t.Fatal("policy setup")
	}
	want, err := readGuardConfig(dir, "")
	if err != nil || want.UID != cfg.UID || want.Policy.Confirmation != time.Minute {
		t.Fatal("valid service policy", err)
	}
	for _, mode := range []string{"--system-recovery", "--approved-tunnel", "unknown"} {
		if _, err := readGuardConfig(dir, mode); !errors.Is(err, denied) {
			t.Fatal("installed mode accepted a standalone workspace", mode)
		}
	}
	refuse := func(path string) {
		t.Helper()
		if _, err := readGuardConfig(path, ""); !errors.Is(err, denied) {
			t.Fatal("unsafe policy accepted", err)
		}
	}
	for _, change := range [][2]string{
		{`"Version":1`, `"Version":2`}, {`"Version":1`, `"Version":1,"Version":1`},
		{`"UID":1000`, `"UID":0`}, {`"SSH"`, `"Shell":"x","SSH"`},
		{"43210", "0"}, {"1400", "100"}, {"192.0.2.2:443", "127.0.0.1:443"},
	} {
		bad := bytes.Replace(good, []byte(change[0]), []byte(change[1]), 1)
		if bytes.Equal(good, bad) || os.WriteFile(file, bad, 0600) != nil {
			t.Fatal("mutation setup")
		}
		refuse(dir)
	}
	if os.WriteFile(file, good, 0600) != nil || os.Chmod(file, 0644) != nil {
		t.Fatal("shared policy")
	}
	refuse(dir)
	if os.Chmod(file, 0600) != nil || os.Chmod(dir, 0755) != nil {
		t.Fatal("shared directory")
	}
	refuse(dir)
	link := filepath.Join(t.TempDir(), "state")
	if os.Chmod(dir, 0700) != nil || os.Symlink(dir, link) != nil {
		t.Fatal("alias")
	}
	refuse(link)
}

func socketPair(t *testing.T, kind int) (*os.File, *net.UnixConn) {
	t.Helper()
	pair, err := unix.Socketpair(unix.AF_UNIX, kind|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	first := os.NewFile(uintptr(pair[0]), "service")
	second := os.NewFile(uintptr(pair[1]), "client")
	t.Cleanup(func() { first.Close() })
	client, err := net.FileConn(second)
	second.Close()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return first, client.(*net.UnixConn)
}

func TestGuardPacketIdentity(t *testing.T) {
	uid := uint32(os.Geteuid())
	stream, _ := socketPair(t, unix.SOCK_STREAM)
	if _, err := guardSocket(stream, uid); !errors.Is(err, denied) {
		t.Fatal("stream accepted")
	}
	server, client := socketPair(t, unix.SOCK_SEQPACKET)
	if _, err := guardSocket(server, uid+1); !errors.Is(err, denied) {
		t.Fatal("foreign UID accepted")
	}
	ch, err := guardSocket(server, uid)
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()
	if ch.SetReadDeadline(time.Now().Add(3*time.Second)) != nil {
		t.Fatal("deadline")
	}
	for _, op := range []byte{'S', 'C', 'D'} {
		if err = ch.challenge('V', nil); err != nil {
			t.Fatal(err)
		}
		var buf [17]byte
		if n, e := client.Read(buf[:]); e != nil || n != len(buf) {
			t.Fatal("challenge")
		}
		buf[0] = op
		if _, err = client.Write(buf[:]); err != nil {
			t.Fatal(err)
		}
		got, e := ch.receive()
		if got != op || e != nil {
			t.Fatal("packet", e)
		}
		if err = ch.challenge('V', nil); err != nil {
			t.Fatal(err)
		}
		if _, err = client.Read(make([]byte, 17)); err != nil {
			t.Fatal(err)
		}
		if _, err = client.Write(buf[:]); err != nil {
			t.Fatal(err)
		}
		if _, e = ch.receive(); !errors.Is(e, denied) {
			t.Fatal("replay accepted")
		}
	}
}

func TestRecoveryExchange(t *testing.T) {
	for _, op := range []byte{'K', 'N', 'F', '?', 0} {
		server, client := socketPair(t, unix.SOCK_SEQPACKET)
		ch, err := guardSocket(server, uint32(os.Geteuid()))
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			defer ch.Close()
			if e := ch.challenge(1, nil); e != nil {
				done <- e
				return
			}
			if request, e := ch.receive(); e != nil || request != 'R' {
				done <- denied
				return
			}
			if op == 0 {
				ch.nonce[0] ^= 1
			}
			_, e := ch.Write(append([]byte{op}, ch.nonce[:]...))
			done <- e
		}()
		text, err := exchangeRecovery(t.Context(), client)
		if e := <-done; e != nil {
			t.Fatal(e)
		}
		good := op == 'K' || op == 'N'
		if (err == nil) != good || (text != "") != good {
			t.Fatalf("incorrect response for %q", op)
		}
	}
}
