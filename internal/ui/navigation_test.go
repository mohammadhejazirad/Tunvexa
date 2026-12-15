package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
)

func TestNavigationInspection(t *testing.T) {
	m := model{ctx: t.Context(), w: 110, h: 30, locked: true, mono: true, ascii: true, state: engine.State{Phase: "Disconnected"}}
	key := func(r rune) tea.Cmd { _, cmd := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)}); return cmd }
	m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	if m.field != commands {
		t.Fatal("command palette")
	}
	m.input.SetValue("engine")
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || m.page != 6 {
		t.Fatal("missing verification command")
	}
	m.Update(cmd())
	if !strings.Contains(m.View().Content, "Unverified") {
		t.Fatal("missing worker was trusted")
	}
	cmd = key('6')
	if cmd == nil {
		t.Fatal("no preflight")
	}
	m.Update(cmd())
	if m.pending[0] || len(m.reports[0]) == 0 {
		t.Fatal("no preflight result")
	}
	key('8')
	key('a')
	key('m')
	key('r')
	if m.ascii || !m.reduce || m.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("settings not applied")
	}
	key('p')
	m.input.SetValue("10800")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.runtime.Ports.Mixed || m.runtime.Ports.HTTP != 10800 {
		t.Fatal("mixed settings")
	}
	m.setPorts("999 65536")
	if !m.runtime.Ports.Mixed || m.runtime.Ports.HTTP != 10800 {
		t.Fatal("invalid options applied")
	}
	m.Update(tea.MouseClickMsg{X: 5, Y: 4, Button: tea.MouseLeft})
	m.locked = false
	m.list.Profiles = []domain.Profile{{Label: "First"}, {Label: "Second"}}
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if m.page != 1 || m.row != 1 {
		t.Fatal("mouse navigation")
	}
	m.Update(status(engine.State{Phase: "Validating", ID: "redact"}))
	key('9')
	v := m.View().Content
	if strings.Contains(v, "redact") || !strings.Contains(v, "Validating") {
		t.Fatal("unsafe history")
	}
	key('x')
	if len(m.events) > 0 {
		t.Fatal("clear")
	}
}
