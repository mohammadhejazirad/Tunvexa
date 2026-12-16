package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestExplicitOptIn(t *testing.T) {
	for _, args := range [][]string{nil, {"install"}, {"install", "--force"}, {"uninstall", "yes"}, {"install", "--yes", "/tmp"}, {"other", "--dry-run"}} {
		if run(args) == nil {
			t.Fatalf("accepted invalid request %q", args)
		}
	}
	if os.Geteuid() != 0 && run([]string{"install", "--yes"}) == nil {
		t.Fatal("ordinary account accepted")
	}
	for _, p := range []string{"", "relative", "/tmp/unsafe", "/tmp/../etc/value"} {
		if trustedParent(p) {
			t.Fatal("unsafe parent accepted", p)
		}
	}
}

func TestNoClobber(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "unit")
	original := item{dest, 0600, []byte("original")}
	if err := original.put(); err != nil {
		t.Fatal(err)
	}
	replacement := item{dest, 0600, []byte("new")}
	if replacement.put() == nil {
		t.Fatal("overwrote a file")
	}
	b, err := os.ReadFile(dest)
	if err != nil || string(b) != "original" {
		t.Fatal("lost original")
	}
	link := filepath.Join(dir, "link")
	if err = os.Symlink(dest, link); err != nil {
		t.Fatal(err)
	}
	replacement.path = link
	if replacement.put() == nil {
		t.Fatal("overwrote a symlink")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatal("unremoved staging files")
	}
}

func TestPinnedFiles(t *testing.T) {
	dir := "../../packaging/linux/systemd"
	paths := map[string]string{
		filepath.Join(dir, "tunvexa-network@.service"): servicePin,
		filepath.Join(dir, "tunvexa-network.socket"):   socketPin,
	}
	if path := os.Getenv("TUNVEXA_CHECK_HELPER"); path != "" {
		paths[path] = map[string]string{"amd64": amd64Pin, "arm64": arm64Pin}[runtime.GOARCH]
	}
	for name, pin := range paths {
		b, err := os.ReadFile(name)
		if err != nil || len(b) > limit || fmt.Sprintf("%x", sha256.Sum256(b)) != pin {
			t.Fatal("review offline provisioning digest", name)
		}
	}
}
