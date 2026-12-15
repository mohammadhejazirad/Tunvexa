//go:build !linux

package network

import (
	"context"
	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

func Preview() (Plan, error) {
	return Plan{}, domain.Fail(domain.Unsupported, "No validated network service for this platform.")
}

func RequestRecovery(context.Context) (string, error) {
	return "", domain.Fail(domain.Unsupported, "No validated recovery service for this platform.")
}

func ReviewTunnel(context.Context, profiles.Outbound) (Plan, error) { return Preview() }
