package engine

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"time"
	"tunvexa/internal/anyconnect"

	"tunvexa/internal/domain"
)

const ocDigest = "bbb9f251b871b641a27f5138bd1a63fff379dac802f3a0c54c1eb810adc0463d"

var ocFailure = domain.Fail(domain.Connection, "OpenConnect failed. Verify the gateway certificate and credentials. Interactive MFA and browser-only SSO require an approved interactive client.")

func openConnectTool() (*os.File, error) {
	return checkedFile("/usr/sbin/openconnect", 71984, ocDigest)
}
func verifyOpenConnect() bool {
	f, e := openConnectTool()
	if e != nil {
		return false
	}
	f.Close()
	return true
}

// Run uses a fixed local configuration hook that does no routing. The
// supervisor must install and verify network policy independently.
func RunAnyConnect(ctx context.Context, a anyconnect.Profile, ca *os.File) error {
	if e := a.Validate(); e != nil {
		return e
	}
	f, e := openConnectTool()
	if e != nil {
		return e
	}
	defer f.Close()
	cfg, e := os.CreateTemp("", "tunvexa-oc-")
	if e != nil {
		return ocFailure
	}
	defer cfg.Close()
	if os.Remove(cfg.Name()) != nil {
		return ocFailure
	}
	var options strings.Builder
	fmt.Fprintf(&options, "user=%s\n", a.User)
	if a.Group != "" {
		fmt.Fprintf(&options, "authgroup=%s\n", a.Group)
	}
	if _, e = cfg.WriteString(options.String()); e != nil {
		return ocFailure
	}
	if _, e = cfg.Seek(0, 0); e != nil {
		return ocFailure
	}
	cmd := command(ctx, f, "--protocol=anyconnect")
	cmd.Args = []string{"openconnect", "--protocol=anyconnect", "--non-inter", "--no-proxy", "--passwd-on-stdin", "--config=/proc/self/fd/4", "--interface=tvxoc0", "--script=/usr/bin/true", "--no-dtls", "--reconnect-timeout=5"}
	cmd.ExtraFiles = append(cmd.ExtraFiles, cfg)
	if ca != nil {
		cmd.ExtraFiles = append(cmd.ExtraFiles, ca)
		cmd.Args = append(cmd.Args, "--cafile=/proc/self/fd/5", "--no-system-trust")
	}
	cmd.Args = append(cmd.Args, a.Server)
	input := append([]byte(a.Password), '\n')
	defer clear(input)
	cmd.Stdin = bytes.NewReader(input)
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 2 * time.Second
	_ = cmd.Run()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return ocFailure
}
