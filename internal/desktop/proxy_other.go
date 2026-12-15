//go:build !linux

package desktop

import "context"

func gnome(context.Context, string, bool) error { return unsupported }
