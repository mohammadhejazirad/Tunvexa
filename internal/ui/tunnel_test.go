package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/network"
)

func TestTunnelReviewNavigation(t *testing.T) {
	m := &model{ctx: t.Context(), page: 1, w: 60, h: 16, mono: true, ascii: true}
	m.list.Profiles = []domain.Profile{{ID: "one", Label: "Selected"}}
	m.state = engine.State{Daemon: true, Phase: "Disconnected"}
	m.runtime.Managed = true
	if m.reviewTunnel() != nil {
		t.Fatal("proxy-only mode offered activation")
	}
	m.runtime.TunnelReview = true
	m.list.Profiles[0].Protocol = "http"
	if m.canReview() {
		t.Fatal("HTTP proxy offered tunnel activation")
	}
	m.list.Profiles[0].Protocol = "vless"
	m.list.Profiles[0].TLS = true
	m.list.Profiles[0].Transport = "tcp"
	p := network.Plan{Approval: strings.Repeat("a", 64), Interface: "tvx0", MTU: 1400, ManagementPort: 43210, ManagementDevice: "eth0", Confirmation: 60,
		Routes: strings.Repeat("Approved prefix. ", 22), DNS: "Tunnel DNS", Firewall: "Temporary rules", Probes: "Dual HTTPS", Management: "Verify SSH"}
	open := func() { m.Update(reviewResult{review: tunnelReview{id: "one", plan: p}}) }
	key := func(k rune) tea.Cmd { _, cmd := m.Update(tea.KeyPressMsg{Code: k, Text: string(k)}); return cmd }
	open()
	if m.review == nil || !strings.Contains(m.View().Content, "43210") || strings.Contains(m.View().Content, "y Apply") || key('y') != nil {
		t.Fatal("early confirmation")
	}
	m.Update(tea.PasteMsg{Content: "jy"})
	if m.review == nil || m.review.offset != 0 {
		t.Fatal("paste advanced a confirmation")
	}
	key('j')
	if m.review.offset == 0 {
		t.Fatal("no pagination")
	}
	m.Update(tea.WindowSizeMsg{Width: 57, Height: 14})
	if m.review.offset != 0 || key('y') != nil {
		t.Fatal("small terminal activated a tunnel")
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.review != nil {
		t.Fatal("review remained after cancellation")
	}
	open()
	m.Update(status(engine.State{Daemon: true, Phase: "Connecting"}))
	if m.review != nil {
		t.Fatal("stale review after session changed")
	}
	m.Update(status(engine.State{Daemon: true, Phase: "Disconnected"}))
	open()
	for range 4 {
		key('j')
	}
	if !strings.Contains(m.View().Content, "y Apply") || strings.Contains(m.View().Content, p.Approval) {
		t.Fatal("confirmation missing or digest exposed")
	}
	if cmd := key('y'); cmd == nil || m.review != nil || m.page != 0 || m.cancel == nil {
		t.Fatal("confirmed review did not dispatch")
	}
	m.cancel()
}
