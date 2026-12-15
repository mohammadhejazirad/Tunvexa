package clipboard

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestUntrustedEnvironment(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("LD_PRELOAD", "untrusted")
	t.Setenv("DISPLAY", ":0")
	t.Setenv("WAYLAND_DISPLAY", "synthetic")
	for _, write := range []bool{true, false} {
		for _, args := range commands(write) {
			cmd := command(t.Context(), args)
			if filepath.Dir(cmd.Path) != "/usr/bin" || slices.Contains(cmd.Env, "LD_PRELOAD=untrusted") {
				t.Fatal("unsafe utility")
			}
		}
	}
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	if _, e := Read(t.Context()); e != unavailable || Write(t.Context(), []byte("test")) != unavailable {
		t.Fatal("headless clipboard")
	}
	if Write(t.Context(), make([]byte, maxBytes+1)) == nil {
		t.Fatal("oversize")
	}
}
