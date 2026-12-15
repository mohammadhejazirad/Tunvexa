//go:build linux || darwin

package clipboard

import (
	"os"
	"runtime"
)

func commands(write bool) [][]string {
	if runtime.GOOS == "darwin" {
		if write {
			return [][]string{{"/usr/bin/pbcopy"}}
		}
		return [][]string{{"/usr/bin/pbpaste"}}
	}
	var list [][]string
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		if write {
			list = append(list, []string{"/usr/bin/wl-copy"})
		} else {
			list = append(list, []string{"/usr/bin/wl-paste", "--no-newline"})
		}
	}
	if os.Getenv("DISPLAY") != "" {
		if write {
			list = append(list, []string{"/usr/bin/xclip", "-selection", "clipboard"}, []string{"/usr/bin/xsel", "--clipboard", "--input"})
		} else {
			list = append(list, []string{"/usr/bin/xclip", "-selection", "clipboard", "-o"}, []string{"/usr/bin/xsel", "--clipboard", "--output"})
		}
	}
	return list
}
