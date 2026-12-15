// Package systemd provides the same user unit used for package staging.
package systemd

import _ "embed"

//go:embed tunvexad.service
var Unit string
