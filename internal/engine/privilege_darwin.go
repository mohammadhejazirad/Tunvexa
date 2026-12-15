package engine

import (
	"os"
	"tunvexa/internal/domain"
)

func Unprivileged() error {
	if os.Geteuid() == 0 || os.Getuid() != os.Geteuid() {
		return domain.Fail(domain.Permission, "Use an unprivileged account.")
	}
	return nil
}
