// Package installation manages a private, unprivileged Linux proxy installation.
package installation

import (
	"tunvexa/internal/domain"
)

type Plan struct {
	Operation string `json:"operation"`
	Directory string `json:"directory"`
	Unit      string `json:"unit"`
	Result    string `json:"result"`
}

var unsupported = domain.Fail(domain.Unsupported, "User installation requires Linux amd64 or arm64 with a trusted private home.")
