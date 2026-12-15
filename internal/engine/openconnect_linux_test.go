package engine

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
	"tunvexa/internal/anyconnect"
)

func TestAnyConnectValidation(t *testing.T) {
	for _, s := range []string{"", "a\nscript=x", "-username", "u x", "x;bad"} {
		a := anyconnect.Profile{Server: "https://192.0.2.2:443", User: s, Password: "lab"}
		if e := RunAnyConnect(t.Context(), a, nil); e == nil || e == ocFailure {
			t.Fatal("unsafe user")
		}
	}
}
func TestOCGateway(t *testing.T) {
	if os.Getenv("TVX_OC_VM") != "1" {
		t.Skip("requires isolated ocserv VM")
	}
	if b, e := os.ReadFile("/proc/cmdline"); e != nil || !bytes.Contains(b, []byte("tvxlab=ocserv")) {
		t.Fatal("isolated VM required")
	}
	password, e := os.ReadFile("/credential")
	if e != nil {
		t.Fatal(e)
	}
	defer clear(password)
	for _, trial := range []string{"untrusted", "valid", "reconnect", "wrong"} {
		a := anyconnect.Profile{Server: "https://192.0.2.2:14443", User: "tester", Group: "Lab", Password: string(password)}
		if trial == "wrong" {
			a.Password = rand.Text()
		}
		var ca *os.File
		if trial != "untrusted" {
			ca, e = os.Open("/cert")
			if e != nil {
				t.Fatal(e)
			}
			defer ca.Close()
		}
		ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
		done := make(chan error, 1)
		go func() { done <- RunAnyConnect(ctx, a, ca) }()
		if trial == "untrusted" || trial == "wrong" {
			err := <-done
			cancel()
			if !errors.Is(err, ocFailure) {
				t.Fatal(trial, err)
			}
			t.Log("rejected", trial)
			continue
		}
		for {
			if _, e = net.InterfaceByName("tvxoc0"); e == nil {
				break
			}
			select {
			case e := <-done:
				cancel()
				t.Fatal("session failed", trial, e)
			case <-time.After(100 * time.Millisecond):
			}
		}
		for _, args := range [][]string{{"addr", "add", "10.77.0.20/24", "dev", "tvxoc0"}, {"link", "set", "tvxoc0", "up"}} {
			if b, err := exec.Command("/usr/bin/ip", args...).CombinedOutput(); err != nil {
				cancel()
				t.Fatal(string(b), err)
			}
		}
		c, e := net.DialTimeout("tcp", "10.77.0.1:19876", 3*time.Second)
		if e != nil {
			cancel()
			t.Fatal(e)
		}
		c.SetDeadline(time.Now().Add(4 * time.Second))
		payload := make([]byte, 32768)
		rand.Read(payload)
		if _, e = c.Write(payload); e != nil {
			cancel()
			t.Fatal(e)
		}
		buf := make([]byte, len(payload))
		_, e = io.ReadFull(c, buf)
		c.Close()
		if e != nil || !bytes.Equal(buf, payload) {
			cancel()
			t.Fatal("payload", e)
		}
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		if _, e = net.InterfaceByName("tvxoc0"); e == nil {
			t.Fatal("interface retained")
		}
		t.Log("verified 32768 bytes and teardown", trial)
		time.Sleep(500 * time.Millisecond)
	}
}
