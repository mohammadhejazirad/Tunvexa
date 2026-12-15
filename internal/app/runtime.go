package app

import (
	"context"
	"runtime"
	"runtime/debug"

	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/network"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
)

type Runtime struct {
	Auth        *profiles.LocalAuth
	Managed     bool
	Restore     bool
	Store       Store
	Core, Probe string
	Ports       engine.Ports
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

func (a Runtime) TunnelPlan(ctx context.Context, id string) (network.Plan, error) {
	out, err := a.Store.Resolve(id)
	if err != nil {
		return network.Plan{}, err
	}
	return network.ReviewTunnel(ctx, out)
}
func (a Runtime) StartTunnel(ctx context.Context, id, plan string, retry bool) (engine.State, error) {
	out, err := a.Store.Resolve(id)
	if err != nil {
		return engine.State{}, err
	}
	current, e := network.ReviewTunnel(ctx, out)
	if e != nil {
		return engine.State{}, e
	}
	if current.Approval == "" || current.Approval != plan {
		return engine.State{}, domain.Fail(domain.Policy, "Tunnel plan changed. Review a fresh dry run before activation.")
	}
	return engine.StartTunnel(a.Store.Dir, id, plan, out, retry)
}
