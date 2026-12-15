package app

import (
	"context"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
)

// Test connects only to a caller-selected probe through both listeners.
// The foreground lock protects existing sessions from interruption.
func (a Runtime) Test(ctx context.Context, id string) (engine.State, error) {
	var sample engine.State
	probe, cancel := context.WithCancel(ctx)
	defer cancel()
	err := a.Run(probe, id, false, func(s engine.State) {
		if s.Phase == "Connected" {
			sample = s
			cancel()
		}
	})
	if err != nil {
		return engine.State{}, err
	}
	if sample.Verified.IsZero() {
		return engine.State{}, domain.Fail(domain.Connection, "No verified measurement was obtained.")
	}
	sample.Phase = "Disconnected"
	return sample, nil
}
