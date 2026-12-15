//go:build !linux

package network

import (
	"context"
	"tunvexa/internal/domain"
)

func Preview() (Plan, error) {
	return Plan{}, domain.Fail(domain.Unsupported, "No validated network service for this platform.")
}

func RequestRecovery(context.Context) (string, error) {
	return "", domain.Fail(domain.Unsupported, "No validated recovery service for this platform.")
}
