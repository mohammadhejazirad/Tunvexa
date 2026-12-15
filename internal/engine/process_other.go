//go:build !linux

package engine

import (
	"context"
	"os"
	"os/exec"
	"sync/atomic"
	"tunvexa/internal/profiles"
)

func openCore(string) (*os.File, error) { return nil, unavailable }

// No process can be constructed before openCore succeeds.
func command(context.Context, *os.File, string) *exec.Cmd { return nil }

func serve(string, *atomic.Value, *atomic.Pointer[Traffic], func() error) (func(), error) {
	return nil, unavailable
}
func Status(string, bool) (State, error)           { return State{}, unavailable }
func Daemon(context.Context, string, string) error { return unavailable }
func StartManaged(Spec, bool) (State, error)       { return State{}, unavailable }
func Reconnect(string) (State, error)              { return State{}, unavailable }

func VerifyWireGuard(context.Context, string) error { return unavailable }

func verifyOpenVPN() bool { return false }

func verifyOpenConnect() bool           { return false }
func openXray(string) (*os.File, error) { return nil, unavailable }

func StartTunnel(string, string, string, profiles.Outbound, bool) (State, error) {
	return State{}, unavailable
}
