package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"os"
	"strings"
	"testing"
	"time"
	"tunvexa/internal/app"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
)

func TestLayouts(t *testing.T) {
	for _, mono := range []bool{false, true} {
		m := model{ctx: t.Context(), ascii: mono, mono: mono, locked: true, state: engine.State{Phase: "Disconnected"}, runtime: app.Runtime{Ports: engine.Ports{SOCKS: 10808, HTTP: 10809}}}
		for _, size := range [][2]int{{0, 0}, {42, 12}, {60, 16}, {80, 24}, {100, 28}, {120, 32}} {
			m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			for p := range pages {
				m.page = p
				content := m.View().Content
				if mono && (strings.Contains(content, "\x1b") || len(content) != len([]rune(content))) {
					t.Fatal("non-ASCII output")
				}
				if len(strings.Split(content, "\n")) > max(1, m.h) {
					t.Fatal("height", size)
				}
				for _, line := range strings.Split(content, "\n") {
					if ansi.StringWidth(line) > m.w {
						t.Fatalf("%v %d %q", size, p, line)
					}
				}
				if mono && m.w == 100 && p == 0 {
					const path = "testdata/dashboard.txt"
					lines := strings.Split(content, "\n")
					for i := range lines {
						lines[i] = strings.TrimRight(lines[i], " ")
					}
					content = strings.Join(lines, "\n")
					if os.Getenv("UPDATE_GOLDEN") == "1" {
						if e := os.WriteFile(path, []byte(content+"\n"), 0644); e != nil {
							t.Fatal(e)
						}
					}
					b, e := os.ReadFile(path)
					if e != nil || content+"\n" != string(b) {
						t.Fatal("dashboard golden mismatch", e)
					}
				}
			}
		}
	}
}
func TestMeter(t *testing.T) {
	m := model{w: 100, h: 28, mono: true}
	for i := range 80 {
		m.observe(engine.State{Phase: "Connected", ID: "test", Traffic: &engine.Traffic{Upload: int64(500 * i), Download: int64(2000 * i), Sample: time.Unix(int64(i), 0)}})
	}
	if s := m.View().Content; !strings.Contains(s, "2.0 kB/s") || !strings.Contains(s, "500.0 B/s") || len(m.history) != 60 {
		t.Fatal(s)
	}
	m.observe(engine.State{Phase: "Disconnected"})
	if len(m.history) != 0 {
		t.Fatal("stale data")
	}
}
func TestKeys(t *testing.T) {
	m := model{ctx: t.Context(), w: 80, h: 24, locked: true}
	m.Update(tea.KeyPressMsg{Code: 'u', Text: "u"})
	m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if m.input.Value() != "q" || m.field != unlock {
		t.Fatal("shortcut leaked into entry")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.locked = false
	m.list.Profiles = []domain.Profile{{Label: "東京"}, {Label: "London Office"}}
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	m.input.SetValue("office")
	m.submit()
	if len(m.items()) != 1 {
		t.Fatal("search")
	}
}

func TestTunnelDashboard(t *testing.T) {
	for _, phase := range []string{"Verifying", "Connected", "Disconnecting", "Failed"} {
		m := model{ctx: t.Context(), w: 100, h: 28, mono: true, ascii: true, state: engine.State{Phase: phase, Tunnel: "tvx0", Daemon: true, Verified: time.Now()}}
		view := m.View().Content
		if !strings.Contains(view, "TUNNEL MODE") || !strings.Contains(view, "tvx0") {
			t.Fatal(view)
		}
		for _, stale := range []string{"Proxy connected", "SOCKS5", "No route or DNS changes", "Local proxy only", "g Refresh", "127.0.0.1:0"} {
			if strings.Contains(view, stale) {
				t.Fatal(phase, stale)
			}
		}
	}
}
