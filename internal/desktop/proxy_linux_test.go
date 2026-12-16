package desktop

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLeaseScope(t *testing.T) {
	l := lease{Version: 1, HTTP: 10809, SOCKS: 10808, ExplicitNone: true}
	want := []field{{"mode", "'none'", "'manual'"}, {"http/host", "", "'127.0.0.1'"}, {"http/port", "", "10809"}, {"https/host", "", "'127.0.0.1'"}, {"https/port", "", "10809"}, {"socks/host", "", "'127.0.0.1'"}, {"socks/port", "", "10808"}}
	f := l.fields()
	if len(f) != len(want) {
		t.Fatal(f)
	}
	for i := range f {
		if f[i] != want[i] {
			t.Fatal(f[i])
		}
	}
}

func TestRefuseInvalidLease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lease.json")
	for _, data := range []string{"{", `{"Version":2,"HTTP":10809,"SOCKS":10808}`, `{"Version":1,"HTTP":0,"SOCKS":10808}`, `{"Version":1,"HTTP":10809,"SOCKS":65536}`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if err := restore(path); err != journalError {
			t.Fatal(err)
		}
	}
}
