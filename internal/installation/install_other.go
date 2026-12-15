//go:build !linux

package installation

import "context"

func User(operation, core, source string, dry bool) (Plan, error) { return Plan{}, unsupported }

func Hold() (func(), error) { return func() {}, nil }

func Service(context.Context, string) (string, error) { return "", unsupported }
