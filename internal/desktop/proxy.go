// Package desktop holds explicit, reversible desktop proxy operations.
package desktop

import (
	"context"
	"tunvexa/internal/domain"
)

var unsupported = domain.Fail(domain.Unsupported, "A local GNOME session with dconf and GSettings is required.")

// GNOME runs in a separate foreground process. The proxy session stays owned
// by the daemon. Portable workspaces never acquire a desktop lease.
func GNOME(ctx context.Context, dir string, restore bool) (string, error) {
	if err := gnome(ctx, dir, restore); err != nil {
		return "", err
	}
	return "GNOME proxy settings restored.", nil
}
