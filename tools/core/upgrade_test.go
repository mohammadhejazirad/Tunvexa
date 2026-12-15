package main

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

func TestUpgradeHandoff(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	left, right := net.Pipe()
	defer right.Close()
	cancel()
	c, err := handoff(ctx, left, nil)
	if !errors.Is(err, context.Canceled) || c != nil {
		t.Fatal("canceled transport was returned")
	}
	if _, err = right.Write([]byte("x")); err == nil {
		t.Fatal("canceled transport was left open")
	}
	if c, err = handoff(t.Context(), net.Conn(nil), net.ErrClosed); c != nil || !errors.Is(err, net.ErrClosed) {
		t.Fatal("dial error lost")
	}
	left, right = net.Pipe()
	defer right.Close()
	defer left.Close()
	start := time.Now()
	c, err = handoff(t.Context(), left, nil)
	if c != left || err != nil || time.Since(start) < upgradeHandoff {
		t.Fatal("early handoff")
	}
}
