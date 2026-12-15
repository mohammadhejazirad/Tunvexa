//go:build linux || darwin

package storage

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestVault(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	pass := []byte("synthetic passphrase")
	store := func(b []byte) ([]byte, error) { return []byte("private payload"), nil }
	if err := WithVault(dir, pass, store); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, filename)
	saved, err := ReadPrivate(path, 4096)
	if err != nil || bytes.Contains(saved, []byte("private payload")) {
		t.Fatal("plaintext or permission error", err)
	}
	if err = WithVault(dir, []byte("different passphrase"), store); err != errUnlock {
		t.Fatal(err)
	}
	abort := errors.New("abort")
	if err = WithVault(dir, pass, func(b []byte) ([]byte, error) {
		if string(b) != "private payload" {
			t.Fatal("unexpected data")
		}
		return []byte("bad"), abort
	}); err != abort {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(saved, got) {
		t.Fatal("aborted update replaced snapshot")
	}
	got[len(got)-1] ^= 1
	if _, err = unseal(pass, got); err != errUnlock {
		t.Fatal(err)
	}
	if _, err = unseal(pass, got[:10]); err != errUnlock {
		t.Fatal(err)
	}
	if err = os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if err = WithVault(dir, pass, store); err != ErrPrivate {
		t.Fatal(err)
	}
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink("vault.lock", path); err != nil {
		t.Fatal(err)
	}
	if err = WithVault(dir, pass, store); err != ErrPrivate {
		t.Fatal(err)
	}
}
func TestLock(t *testing.T) {
	dir := t.TempDir()
	os.Chmod(dir, 0700)
	l, err := Acquire(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if _, err = Acquire(dir, true); err == nil {
		t.Fatal("double lock")
	}
	os.Chmod(dir, 0777)
	if _, err = Acquire(dir, false); err != ErrPrivate {
		t.Fatal(err)
	}
}
func TestArchive(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "data")
	path := filepath.Join(base, "archive")
	target := filepath.Join(base, "new")
	pass := []byte("synthetic passphrase")
	init := func([]byte) ([]byte, error) { return []byte("private data"), nil }
	valid := func(data []byte) error {
		if string(data) != "private data" {
			return errors.New("validation failed")
		}
		return nil
	}
	if e := Backup(dir, pass, path); e == nil {
		t.Fatal("empty vault accepted")
	}
	if e := WithVault(dir, pass, init); e != nil {
		t.Fatal(e)
	}
	if e := Backup(dir, pass, path); e != nil {
		t.Fatal(e)
	}
	if e := Backup(dir, pass, path); e == nil {
		t.Fatal("overwritten export")
	}
	if _, e := ReadPrivate(path, 2); e == nil {
		t.Fatal("oversized file accepted")
	}
	if e := Restore(target, nil, path, valid); e == nil {
		t.Fatal("empty passphrase")
	}
	if e := Restore(target, pass, path+"-missing", valid); e == nil {
		t.Fatal("missing source")
	}
	if e := Restore(target, []byte("wrong passphrase"), path, valid); e == nil {
		t.Fatal("incorrect passphrase")
	}
	if e := Restore(target, pass, path, func([]byte) error { return errUnlock }); e != errUnlock {
		t.Fatal("did not validate")
	}
	if e := Restore(target, pass, path, valid); e != nil {
		t.Fatal(e)
	}
	if e := Restore(target, pass, path, valid); e == nil {
		t.Fatal("overwritten vault")
	}
}
func TestWorkspaceLinkDoesNotCreateChildren(t *testing.T) {
	base := t.TempDir()
	link := filepath.Join(base, "link")
	target := filepath.Join(base, "other")
	if e := os.Mkdir(target, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(target, link); e != nil {
		t.Fatal(e)
	}
	if _, e := Acquire(filepath.Join(link, "data"), false); e != ErrPrivate {
		t.Fatal(e)
	}
	if _, e := os.Lstat(filepath.Join(target, "data")); !os.IsNotExist(e) {
		t.Fatal("created a directory via symlink")
	}
}

func TestIntent(t *testing.T) {
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	token := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	file := dir + "/intent"
	check := func(want Intent) {
		t.Helper()
		if got, e := ReadIntent(dir); e != nil || got != want {
			t.Fatal("unexpected restore state", e)
		}
	}
	check(Intent{})
	if e := os.WriteFile(file, []byte("allow\n"), 0600); e != nil {
		t.Fatal(e)
	}
	check(Intent{})
	if WriteIntent(dir, "allow") == nil {
		t.Fatal("unbound permission accepted")
	}
	if e := WriteIntent(dir, token); e != nil {
		t.Fatal(e)
	}
	check(Intent{true, token})
	if e := WriteIntent(dir, ""); e != nil {
		t.Fatal(e)
	}
	check(Intent{false, token})
	if os.Chmod(file, 0644) != nil || WriteIntent(dir, token) == nil {
		t.Fatal("replaced insecure intent")
	}
	if os.Remove(file) != nil || os.Symlink("vault.lock", file) != nil || WriteIntent(dir, token) == nil {
		t.Fatal("replaced symlink")
	}
	if got, e := ReadIntent(dir); e == nil || got.Allow {
		t.Fatal("unsafe intent")
	}
}
