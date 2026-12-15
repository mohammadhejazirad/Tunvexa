//go:build !linux

package network

import "tunvexa/internal/domain"

func Preview() (Plan, error) {
	return Plan{}, domain.Fail(domain.Unsupported, "No validated network service for this platform.")
}
