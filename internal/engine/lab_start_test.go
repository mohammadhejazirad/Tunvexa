package engine

import (
	"bytes"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"
)

// The pinned reference server writes its startup marker only after starting
// the inbound listeners. In particular a failed negative test must never pass
// simply because the gateway had not yet bound its ports. Never retain or
// report raw server output. A marker is only a prerequisite for data probes.
type labStartup struct {
	ready chan struct{}
	tail  []byte
	short atomic.Bool
}

func (l *labStartup) Write(p []byte) (int, error) {
	select {
	case <-l.ready:
		if bytes.Contains(p, []byte("bad request size")) {
			l.short.Store(true)
		}
		return len(p), nil
	default:
	}
	const marker = "sing-box started ("
	data := append(l.tail, p...)
	if bytes.Contains(data, []byte(marker)) {
		close(l.ready)
		l.tail = nil
	} else {
		l.tail = bytes.Clone(data[max(0, len(data)-len(marker)+1):])
	}
	clear(data)
	return len(p), nil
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
