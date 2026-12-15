package engine

import (
	"context"
	"io"
	"os"
	"testing"
	"time"
)

func TestNativeOpenVPN(t *testing.T) {
	dir := os.Getenv("TVX_LAB_DIR")
	if dir == "" || os.Getenv("TVX_OVPN") != "1" {
		t.Skip("requires make network-openvpn")
	}
	ns, e := os.Readlink("/proc/self/ns/net")
	if e != nil || os.Getenv("TVX_OUTSIDE") == "" || ns == os.Getenv("TVX_OUTSIDE") {
		t.Fatal("requires isolation")
	}
	raw, e := io.ReadAll(io.LimitReader(os.Stdin, 512<<10))
	if e != nil {
		t.Fatal(e)
	}
	defer clear(raw)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	ok := false
	err := OpenVPN(ctx, dir, dir+"/openvpn", raw, func() {
		ok = true
		if e := os.WriteFile(dir+"/client-ready", []byte("ready"), 0600); e != nil {
			t.Error(e)
		}
		for ctx.Err() == nil {
			if _, e := os.Stat(dir + "/client-stop"); e == nil {
				cancel()
				return
			}
			time.Sleep(40 * time.Millisecond)
		}
	})
	if os.Getenv("TVX_REJECT") == "1" {
		if ok || err == nil {
			t.Fatal("rejected session authenticated")
		}
		return
	}
	if !ok || err != nil {
		t.Fatal("native client failure", err)
	}
}
