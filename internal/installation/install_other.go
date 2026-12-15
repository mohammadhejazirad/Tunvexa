//go:build !linux

package installation

func User(operation, core, source string, dry bool) (Plan, error) { return Plan{}, unsupported }

func Hold() (func(), error) { return func() {}, nil }
