// Package clipboard exchanges text only with installed system utilities.
// Contents and tool diagnostics never enter command arguments or errors.
package clipboard

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"tunvexa/internal/domain"
)

const maxBytes = 1 << 20

var unavailable = domain.Fail(domain.Dependency, "Clipboard unavailable. Use import --stdin or import --file. Linux requires wl-paste, xclip or xsel and an active display.")
var tooLarge = domain.Fail(domain.Invalid, "Clipboard contents exceed the import size limit.")

func command(ctx context.Context, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = filepath.Dir(args[0])
	cmd.Env = []string{"LANG=C.UTF-8"}
	for _, key := range []string{"HOME", "DISPLAY", "XAUTHORITY", "WAYLAND_DISPLAY", "XDG_RUNTIME_DIR", "SystemRoot", "USERPROFILE"} {
		if v, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+v)
		}
	}
	cmd.WaitDelay = 250 * time.Millisecond
	return cmd
}

func Read(ctx context.Context) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	for _, args := range commands(false) {
		cmd := command(ctx, args)
		pipe, err := cmd.StdoutPipe()
		if err != nil {
			continue
		}
		if err = cmd.Start(); err != nil {
			pipe.Close()
			continue
		}
		// Bound both the read and the wait, even if a descendant holds the pipe.
		stop := context.AfterFunc(ctx, func() { pipe.Close() })
		b, readErr := io.ReadAll(io.LimitReader(pipe, maxBytes+1))
		stop()
		pipe.Close()
		if len(b) > maxBytes {
			clear(b)
			cancel()
			_ = cmd.Wait()
			return nil, tooLarge
		}
		if err := cmd.Wait(); err == nil && readErr == nil && ctx.Err() == nil {
			return b, nil
		}
		clear(b)
	}
	return nil, unavailable
}

func Write(ctx context.Context, data []byte) error {
	if len(data) == 0 || len(data) > maxBytes {
		return domain.Fail(domain.Invalid, "Nothing was copied.")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	for _, args := range commands(true) {
		cmd := command(ctx, args)
		cmd.Stdin = bytes.NewReader(data)
		if cmd.Run() == nil {
			return nil
		}
	}
	return unavailable
}
