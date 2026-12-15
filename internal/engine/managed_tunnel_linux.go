package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"

	"tunvexa/internal/domain"
	"tunvexa/internal/network"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
	"tunvexa/internal/tunnel"
)

type tunnelStart struct {
	ID, Plan string
	Out      profiles.Outbound
	Retry    bool
}

func decodeTunnel(data []byte) (tunnelStart, bool) {
	var r tunnelStart
	if len(data) > maxStart || json.Unmarshal(data, &r) != nil || !validID(r.ID) || !storage.ValidBinding(r.Plan) || r.Out.Validate() != nil {
		return tunnelStart{}, false
	}
	b, err := json.Marshal(r)
	defer clear(b)
	return r, err == nil && bytes.Equal(data, b)
}

func StartTunnel(dir, id, plan string, out profiles.Outbound, retry bool) (State, error) {
	b, e := json.Marshal(tunnelStart{id, plan, out, retry})
	defer clear(b)
	if e != nil || len(b) > maxStart {
		return State{}, controlError
	}
	req := append([]byte{2, 3}, b...)
	defer clear(req)
	st, e := exchange(dir, req)
	if e != nil || !st.Daemon || st.Tunnel != profiles.Device || st.ID != id || st.Phase != "Validating" {
		return State{}, domain.Fail(domain.Policy, "Tunnel start refused. Check the approved policy and the idle user daemon.")
	}
	return st, nil
}

func (r tunnelStart) supervise(ctx context.Context, core string, emit func(State)) {
	base := State{Daemon: true, Tunnel: profiles.Device, ID: r.ID}
	run := func() error {
		if !tunnel.Confined() {
			return domain.Fail(domain.Permission, "The daemon requires NoNewPrivileges and zero capabilities.")
		}
		worker, e := openCore(core)
		if e != nil {
			return e
		}
		defer worker.Close()
		state := base
		state.Phase = "Preparing"
		emit(state)
		return network.WithTunnel(ctx, r.Out, r.Plan, func(child context.Context, g network.Grant) error {
			supervisor := tunnel.Session{Worker: worker, Device: g.Device, Request: g.Request,
				IPv4: g.Targets.IPv4, IPv6: g.Targets.IPv6, AutoReconnect: r.Retry, LiveCounters: true, Confirm: g.Confirm}
			var since time.Time
			return supervisor.Run(child, func(update tunnel.State) {
				if update.Phase == "Validating" || update.Phase == "Failed" {
					return
				}
				st := base
				st.Phase = update.Phase
				if update.Phase == "Connecting" {
					since = time.Time{}
				}
				if update.Phase == "Connected" {
					if child.Err() != nil {
						return
					}
					if since.IsZero() {
						since = update.Verified
					}
					st.ConnectedAt, st.Verified = since, update.Verified
					st.Traffic = &Traffic{Upload: int64(update.Upload), Download: int64(update.Download), Sample: update.Sample}
				}
				emit(st)
			})
		})
	}
	err := run()
	// Cancellation alone is insufficient. WithTunnel propagates cancellation
	// only after an authenticated successful rollback response.
	if errors.Is(err, context.Canceled) && ctx.Err() != nil {
		emit(State{Daemon: true, Phase: "Disconnected"})
		return
	}
	base.Phase, base.FailureCode = "Failed", domain.Policy
	if f := domain.Public(err); f != nil {
		base.FailureCode = f.Code
	}
	emit(base)
}
