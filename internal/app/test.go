package app

import (
	"context"
	"slices"
	"sync"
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

// TestGroup takes one consistent vault snapshot. Results retain profile order
// even when probes finish out of order. Never select an alternative profile.
func (a Runtime) TestGroup(ctx context.Context, group string) ([]engine.Observation, error) {
	if !domain.Name(group) || a.Probe == "" {
		return nil, domain.Fail(domain.Invalid, "Specify a group and an HTTPS probe you control.")
	}
	var specs []engine.Spec
	var results []engine.Observation
	e := a.Store.transaction(false, func(s *snapshot) error {
		for _, r := range s.Records {
			if !slices.Contains(r.Meta.Groups, group) {
				continue
			}
			if len(specs) >= 64 {
				return domain.Fail(domain.Policy, "Choose a test group with at most 64 profiles.")
			}
			specs = append(specs, engine.Spec{Core: a.Core, Out: r.Out, ID: r.Meta.ID, Probe: a.Probe})
			err := s.usable(r.Meta)
			if r.OC != nil || r.WG != nil || len(r.OVPN) > 0 {
				err = ErrNative
			}
			results = append(results, engine.Observation{ID: r.Meta.ID, Failure: domain.Public(err)})
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	if len(specs) == 0 {
		return nil, missing
	}
	var wg sync.WaitGroup
	work := make(chan int)
	for range min(4, len(specs)) {
		wg.Go(func() {
			for i := range work {
				if results[i].Failure != nil {
					continue
				}
				sample, e := specs[i].Sample(ctx)
				if e != nil {
					results[i].Failure = domain.Public(e)
				} else {
					results[i] = sample
				}
			}
		})
	}
	for i := range specs {
		select {
		case work <- i:
		case <-ctx.Done():
			close(work)
			wg.Wait()
			return nil, ctx.Err()
		}
	}
	close(work)
	wg.Wait()
	return results, ctx.Err()
}
