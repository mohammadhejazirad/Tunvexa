package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"runtime"
	"runtime/debug"

	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/network"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
)

type Runtime struct {
	Auth         *profiles.LocalAuth
	Managed      bool
	TunnelReview bool
	Restore      bool
	Store        Store
	Core, Probe  string
	Ports        engine.Ports
}
type Report struct {
	Distribution string              `json:"distribution,omitempty"`
	Version      string              `json:"distribution_version,omitempty"`
	Like         []string            `json:"id_like,omitempty"`
	Init         string              `json:"init_system"`
	NetAdmin     string              `json:"cap_net_admin"`
	Check        *engine.Measurement `json:"network_check,omitempty"`
	OS           string              `json:"os"`
	Arch         string              `json:"arch"`
	Core         string              `json:"core"`
	TUN          string              `json:"tun_device"`
	Tunnel       string              `json:"tunnel"`
}

func (a Runtime) Doctor() Report {
	r := Report{OS: runtime.GOOS, Arch: runtime.GOARCH, Core: "Verified sing-box " + engine.Version, TUN: "Not checked", Tunnel: "Unavailable. No validated network service.", NetAdmin: "Unknown", Init: "Unknown"}
	if err := engine.Verify(a.Core); err != nil {
		r.Core = domain.Public(err).Message
	}
	inspectPlatform(&r)
	return r
}
func (a Runtime) Run(ctx context.Context, id string, dry bool, emit func(engine.State)) error {
	out, binding, err := a.connection(id)
	if err != nil {
		return err
	}
	spec := engine.Spec{Binding: binding, Auth: a.Auth, Core: a.Core, Dir: a.Store.Dir, Out: out, Ports: a.Ports, ID: id, Probe: a.Probe}
	if dry {
		return spec.Check(ctx)
	}
	// A vault read uses a 64 MiB Argon2id arena. Reclaim it once at
	// this transition into long-lived I/O, before the worker starts.
	// Keep the KDF cost independent of the proxy memory budget.
	debug.FreeOSMemory()
	return spec.Run(ctx, emit)
}

func (a Runtime) StartManaged(id string, retry bool) (engine.State, error) {
	out, binding, err := a.connection(id)
	if err != nil {
		return engine.State{}, err
	}
	return engine.StartManaged(engine.Spec{Binding: binding, Auth: a.Auth, Dir: a.Store.Dir, Out: out, Ports: a.Ports, ID: id, Probe: a.Probe}, retry)
}

func (a Runtime) connection(id string) (profiles.Outbound, string, error) {
	out, binding, err := a.Store.resolveBound(id)
	if err == nil && a.Restore {
		intent, e := storage.ReadIntent(a.Store.Dir)
		if e != nil || !intent.Allow || intent.Binding != binding {
			return profiles.Outbound{}, "", domain.Fail(domain.Policy, "Restore permission changed. Connect manually.")
		}
	}
	return out, binding, err
}

// The service offer intentionally contains no credentials. Bind the CLI's
// approval to the selected vault record as well, so a refresh, edit or
// different profile with the same approved endpoint requires a new review.
func tunnelApproval(offer, binding string) string {
	if !storage.ValidBinding(offer) || !storage.ValidBinding(binding) {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(binding))
	mac.Write([]byte("tunnel-approval-v1\x00" + offer))
	return hex.EncodeToString(mac.Sum(nil))
}

func (a Runtime) TunnelPlan(ctx context.Context, id string) (network.Plan, error) {
	out, binding, err := a.Store.resolveBound(id)
	if err != nil {
		return network.Plan{}, err
	}
	p, err := network.ReviewTunnel(ctx, out)
	if err != nil {
		return network.Plan{}, err
	}
	p.Approval = tunnelApproval(p.Approval, binding)
	if p.Approval == "" {
		return network.Plan{}, domain.Fail(domain.Policy, "Tunnel plan could not be verified.")
	}
	return p, nil
}
func (a Runtime) StartTunnel(ctx context.Context, id, plan string, retry bool) (engine.State, error) {
	out, binding, err := a.Store.resolveBound(id)
	if err != nil {
		return engine.State{}, err
	}
	current, e := network.ReviewTunnel(ctx, out)
	if e != nil {
		return engine.State{}, e
	}
	if ctx.Err() != nil || !storage.ValidBinding(plan) || !hmac.Equal([]byte(tunnelApproval(current.Approval, binding)), []byte(plan)) {
		return engine.State{}, domain.Fail(domain.Policy, "Tunnel plan changed. Review a fresh dry run before activation.")
	}
	return engine.StartTunnel(a.Store.Dir, id, current.Approval, out, retry)
}
