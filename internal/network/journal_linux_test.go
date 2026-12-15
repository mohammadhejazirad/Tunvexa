package network

import (
	"bytes"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"tunvexa/internal/storage"
)

func TestJournalAuthentication(t *testing.T) {
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("permissions")
	}
	l := lease{Generation: "tvx_121212121212121212121212", Policy: Policy{MTU: 1400}}
	if e := l.save(dir); e != nil {
		t.Fatal(e)
	}
	valid, e := loadLease(dir)
	if e != nil || valid.Generation != l.Generation {
		t.Fatal("signed journal not accepted", e)
	}
	file := filepath.Join(dir, journal)
	data, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	edited := bytes.Replace(data, []byte("1400"), []byte("1401"), 1)
	if bytes.Equal(data, edited) || os.WriteFile(file, edited, 0600) != nil {
		t.Fatal("tamper test")
	}
	if _, e = loadLease(dir); !errors.Is(e, conflict) {
		t.Fatal("accepted valid JSON with a modified policy")
	}
	key := filepath.Join(dir, keyFile)
	if os.WriteFile(file, data, 0600) != nil || os.Chmod(key, 0644) != nil {
		t.Fatal("prepare key")
	}
	if _, e = loadLease(dir); !errors.Is(e, conflict) {
		t.Fatal("accepted shared key")
	}
	if os.Remove(key) != nil || l.save(dir) == nil {
		t.Fatal("regenerated a lost key")
	}
	if _, e = os.Stat(key); !os.IsNotExist(e) {
		t.Fatal("missing key replaced")
	}
}

// Only compiled into the namespace test binary. Hard-kill the process at
// each durable intermediate checkpoint, without running deferred cleanup.
func crashAtCheckpoint(t *testing.T, dir, number string) {
	t.Helper()
	step, e := strconv.Atoi(number)
	if e != nil || step < 0 || step > 6 {
		t.Fatal("checkpoint")
	}
	lock, e := storage.Acquire(dir, true)
	if e != nil {
		t.Fatal(e)
	}
	defer lock.Close()
	p := Policy{Endpoint: netip.MustParseAddrPort("192.0.2.2:14443"), MTU: 1400, Confirmation: time.Minute}
	l, e := preflight(p, os.Getenv("SSH_CONNECTION"), 0)
	if e != nil {
		t.Fatal(e)
	}
	count := 0
	save := func() error {
		if err := l.save(dir); err != nil {
			return err
		}
		if count == step {
			return syscall.Kill(os.Getpid(), syscall.SIGKILL)
		}
		count++
		return nil
	}
	if e = save(); e != nil {
		t.Fatal(e)
	}
	tun, e := openTun()
	if e != nil {
		t.Fatal(e)
	}
	defer tun.Close()
	if e = l.apply(save); e != nil {
		t.Fatal(e)
	}
	if step == 6 {
		if e = tun.Close(); e != nil {
			t.Fatal(e)
		}
		if e = l.releaseNetwork(dir); e != nil {
			t.Fatal(e)
		}
		if e = syscall.Kill(os.Getpid(), syscall.SIGKILL); e != nil {
			t.Fatal(e)
		}
	}
	t.Fatal("checkpoint not reached")
}
