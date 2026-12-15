//go:build !linux

package engine

import "os"

func openLab(string) (*os.File, error) { return nil, unavailable }
