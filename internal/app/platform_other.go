//go:build !linux

package app

// Leave host-specific fields unverified until a native inspector exists.
func inspectPlatform(*Report) {}
