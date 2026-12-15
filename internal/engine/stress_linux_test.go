package engine

import (
	"os"
	"runtime"
	"testing"
	"time"
)

// This test performs real connect, verified transfer and disconnect cycles.
// The warm-up allows the runtime and networking libraries to initialize.
func TestSessionResources(t *testing.T) {
	if os.Getenv("TUNVEXA_STRESS") != "1" || os.Getenv("TUNVEXA_TEST_CORE") == "" {
		t.Skip("requires the Linux lab and TUNVEXA_STRESS=1")
	}
	sample := func() (int, int) {
		runtime.GC()
		time.Sleep(150 * time.Millisecond)
		files, e := os.ReadDir("/proc/self/fd")
		if e != nil {
			t.Fatal(e)
		}
		return len(files), runtime.NumGoroutine()
	}
	t.Run("warmup", func(t *testing.T) { transfer(t, "vless") })
	fd0, g0 := sample()
	for i := range 100 {
		if !t.Run("cycle", func(t *testing.T) { transfer(t, "vless") }) {
			t.FailNow()
		}
		if (i+1)%25 == 0 {
			fd, g := sample()
			t.Logf("cycles=%d descriptors=%d (warm %d) goroutines=%d (warm %d)", i+1, fd, fd0, g, g0)
			if fd > fd0+2 || g > g0+3 {
				t.Fatal("resource count exceeded warm-up tolerance")
			}
		}
	}
}
