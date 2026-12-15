// Package clipboard reads and writes the OS clipboard without logging contents.
// SSH sessions without a clipboard tool must use a file or standard input.
package clipboard

import (
	"bytes"
	"context"
	"os/exec"
	"runtime"
	"time"

	"tunvexa/internal/domain"
)

const maxBytes = 1 << 20

// Read returns clipboard text. Missing tools are reported without their output,
// because that output can be the clipboard itself.
func Read(ctx context.Context) ([]byte, error) {
	commands := readCommands()
	if len(commands) == 0 {
		return nil, unavailable
	}
	var last error
	for _, args := range commands {
		if _, err := exec.LookPath(args[0]); err != nil {
			last = err
			continue
		}
		cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		cmd := exec.CommandContext(cctx, args[0], args[1:]...)
		out, err := cmd.Output()
		cancel()
		if err != nil {
			last = err
			continue
		}
		if len(out) > maxBytes {
			return nil, domain.Fail(domain.Invalid, "Clipboard contents exceed the import size limit.")
		}
		return out, nil
	}
	if last != nil {
		return nil, unavailable
	}
	return nil, unavailable
}

// Write copies data the user explicitly asked to copy.
func Write(ctx context.Context, data []byte) error {
	if len(data) == 0 || len(data) > maxBytes {
		return domain.Fail(domain.Invalid, "Nothing was copied.")
	}
	commands := writeCommands()
	for _, args := range commands {
		if _, err := exec.LookPath(args[0]); err != nil {
			continue
		}
		cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		cmd := exec.CommandContext(cctx, args[0], args[1:]...)
		cmd.Stdin = bytes.NewReader(data)
		err := cmd.Run()
		cancel()
		if err == nil {
			return nil
		}
	}
	return unavailable
}

var unavailable = domain.Fail(domain.Dependency, "No clipboard tool is available. Paste with import --stdin or import --file. On Linux, wl-paste, xclip or xsel can be installed. Remote terminals are not assumed to support OSC 52.")

func readCommands() [][]string {
	switch runtime.GOOS {
	case "linux":
		return [][]string{{"wl-paste", "--no-newline"}, {"xclip", "-selection", "clipboard", "-o"}, {"xsel", "--clipboard", "--output"}}
	case "darwin":
		return [][]string{{"pbpaste"}}
	case "windows":
		return [][]string{{"powershell", "-NoProfile", "-Command", "Get-Clipboard -Raw"}}
	default:
		return nil
	}
}

func writeCommands() [][]string {
	switch runtime.GOOS {
	case "linux":
		return [][]string{{"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}}
	case "darwin":
		return [][]string{{"pbcopy"}}
	case "windows":
		return [][]string{{"clip"}}
	default:
		return nil
	}
}
