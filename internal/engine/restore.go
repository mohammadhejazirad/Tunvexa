package engine

import (
	"sync"
	"tunvexa/internal/storage"
)

// The session owner serializes verification with disconnect. A queued health
// result must never undo a stop or authorize another profile after a failure.
type restoreGuard struct {
	mu           sync.Mutex
	dir, binding string
}

func (s Spec) beginRestore() (*restoreGuard, error) {
	g := &restoreGuard{dir: s.Dir, binding: s.Binding}
	if g.binding != "" {
		if err := storage.WriteIntent(s.Dir, ""); err != nil {
			return nil, err
		}
		// Restoring without the original listener credentials would open access.
		if s.Auth != nil {
			g.binding = ""
		}
	}
	return g, nil
}

func (g *restoreGuard) verified() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.binding == "" {
		return nil
	}
	token := g.binding
	g.binding = ""
	return storage.WriteIntent(g.dir, token)
}

func (g *restoreGuard) stop() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.binding = ""
	return storage.WriteIntent(g.dir, "")
}
