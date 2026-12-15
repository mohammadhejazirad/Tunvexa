package engine

import (
	"golang.org/x/sys/windows"
	"tunvexa/internal/domain"
)

func Unprivileged() error {
	if windows.GetCurrentProcessToken().IsElevated() {
		return domain.Fail(domain.Permission, "Use an unprivileged account.")
	}
	return nil
}
