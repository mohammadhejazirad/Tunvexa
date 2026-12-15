package engine

import (
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The pinned reference server writes its startup marker only after starting
// the inbound listeners. In particular a failed negative test must never pass
// simply because the gateway had not yet bound its ports. Never retain or
// report raw server output. A marker is only a prerequisite for data probes.
type labStartup struct {
	ready   chan struct{}
	matched int
	started bool
	short   atomic.Bool
}

func (l *labStartup) Write(p []byte) (int, error) {
	// The markers can share a write or cross any number of pipe reads.
	// Retain only the matched prefix length, never any server output.
	for _, b := range p {
		marker := "sing-box started ("
		if l.started {
			marker = "bad request size"
		}
		for l.matched > 0 && b != marker[l.matched] {
			seen := marker[:l.matched]
			l.matched--
			for !strings.HasSuffix(seen, marker[:l.matched]) {
				l.matched--
			}
		}
		if b == marker[l.matched] {
			l.matched++
		}
		if l.matched == len(marker) {
			l.matched = 0
			if l.started {
				l.short.Store(true)
			} else {
				l.started = true
				close(l.ready)
			}
		}
	}
	return len(p), nil
}

func TestLabMarkerFragments(t *testing.T) {
	const stream = "noise sing-box sing-box started (test) bad request size"
	for step := 1; step <= len(stream); step++ {
		report := &labStartup{ready: make(chan struct{})}
		for i := 0; i < len(stream); i += step {
			_, _ = report.Write([]byte(stream[i:min(i+step, len(stream))]))
		}
		select {
		case <-report.ready:
		default:
			t.Fatalf("startup marker missed at width %d", step)
		}
		if !report.short.Load() {
			t.Fatalf("protocol error missed at width %d", step)
		}
	}
}

func startLabServer(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	report := &labStartup{ready: make(chan struct{})}
	t.Cleanup(func() {
		if report.short.Load() {
			t.Error("reference server reported a short protocol header")
		}
	})
	// os/exec serializes writes when Stdout and Stderr share the same writer.
	cmd.Stdout, cmd.Stderr = report, report
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-report.ready:
	case <-time.After(3 * time.Second):
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		t.Fatal("reference server did not report startup")
	}
}
