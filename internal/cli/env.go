package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
)

var variables = []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "all_proxy", "no_proxy"}

func environment(ports engine.Ports) []string {
	socks, http := ports.URLs()
	return []string{http, http, socks, "localhost,127.0.0.1,::1", http, http, socks, "localhost,127.0.0.1,::1"}
}
func shellEnv(shell string, p engine.Ports) (string, error) {
	var b strings.Builder
	for i, v := range environment(p) {
		name := variables[i]
		switch shell {
		case "bash", "zsh":
			fmt.Fprintf(&b, "export %s='%s'\n", name, v)
		case "fish":
			fmt.Fprintf(&b, "set -gx %s '%s'\n", name, v)
		case "powershell":
			fmt.Fprintf(&b, "$env:%s = '%s'\n", name, v)
		default:
			return "", invalid
		}
	}
	return b.String(), nil
}
func execute(ctx context.Context, dir string, args []string) (int, error) {
	state, err := engine.Status(dir, false)
	if err != nil {
		return 0, err
	}
	if state.Ports.Authenticated || state.Phase != "Connected" || state.Ports.Validate() != nil {
		return 0, domain.Fail(domain.Connection, "This operation requires a verified session without local proxy authentication.")
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
	cmd.Env = os.Environ()
	for i, v := range environment(state.Ports) {
		cmd.Env = append(cmd.Env, variables[i]+"="+v)
	}
	if e := cmd.Run(); e != nil {
		if status, ok := e.(*exec.ExitError); ok && status.ExitCode() >= 0 {
			return status.ExitCode(), nil
		}
		return 0, domain.Fail(domain.Connection, "Could not execute child command.")
	}
	return 0, nil
}
