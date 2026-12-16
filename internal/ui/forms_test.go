package ui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"tunvexa/internal/app"
	"tunvexa/internal/domain"
)

func key(m *model, k rune) tea.Cmd {
	_, cmd := m.Update(tea.KeyPressMsg{Code: k, Text: string(k)})
	return cmd
}

func TestWizardPrivacy(t *testing.T) {
	for _, route := range []rune{'a', 'p'} {
		m := model{ctx: t.Context(), w: 60, h: 16, page: 2, mono: true}
		key(&m, route)
		for _, step := range [][2]string{{subName, "Office"}, {subGroup, "Team"}, {subFormat, "clash"}, {subInterval, "2s"}, {subInterval, "24h"}, {subTimeout, "15s"}} {
			if m.field != step[0] {
				t.Fatalf("missing field %s got %s", step[0], m.field)
			}
			m.input.SetValue(step[1])
			m.submit()
		}
		if m.subOptions.Interval != 24*time.Hour || m.subOptions.Timeout != 15*time.Second || m.subOptions.Group != "Team" || m.subOptions.Format != "clash" || m.subOptions.ViaProxy != (route == 'p') {
			t.Fatal(m.subOptions)
		}
		if m.field != subURL && m.field != proxyURL {
			t.Fatal(m.field)
		}
		m.input.SetValue("https://example.invalid/private-value")
		if strings.Contains(m.View().Content, "private-value") {
			t.Fatal("subscription disclosure")
		}
		m.input.SetValue(strings.Repeat("x", 9000))
		if m.submit() != nil || m.field == "" {
			t.Fatal("oversized input was submitted")
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
		if m.field != "" || m.input.Value() != "" {
			t.Fatal("uncleared input")
		}
	}
}

func TestProfileFlow(t *testing.T) {
	workspace := app.Store{Dir: filepath.Join(t.TempDir(), "state"), Pass: []byte("synthetic passphrase")}
	m := model{ctx: t.Context(), w: 80, h: 24, page: 1, mono: true, runtime: app.Runtime{Store: workspace}}
	complete := func(cmd tea.Cmd) {
		t.Helper()
		if cmd == nil {
			t.Fatal("no command")
		}
		result := cmd().(update)
		if result.err != nil {
			t.Fatal(result.err)
		}
		m.Update(result)
	}
	field := func(k rune, v string) tea.Cmd {
		t.Helper()
		key(&m, k)
		if m.field == "" {
			t.Fatal("field missing")
		}
		m.input.SetValue(v)
		if strings.Contains(m.View().Content, "private-value") {
			t.Fatal("visible credential")
		}
		return m.submit()
	}
	complete(field('a', "socks5://u:private-value@host.invalid:1080#Office"))
	complete(field('n', "Renamed"))
	complete(field('b', "Tag"))
	complete(field('g', "Group"))
	complete(key(&m, 'f'))
	complete(field('y', "Second"))
	if len(m.items()) != 2 || !strings.Contains(m.View().Content, "#Tag") {
		t.Fatal(m.View().Content)
	}
	key(&m, '*')
	if len(m.items()) != 1 || m.items()[0].Label != "Renamed" {
		t.Fatal("favorites")
	}
	key(&m, '*')
	key(&m, 's')
	if m.sort != "label" {
		t.Fatal("sort")
	}
	key(&m, 'x')
	if !strings.Contains(m.View().Content, "Renamed") {
		t.Fatal("missing summary")
	}
	m.input.SetValue("no")
	if m.submit() != nil || len(m.items()) != 2 {
		t.Fatal("deleted without confirmation")
	}
	complete(field('x', "DELETE"))
	if len(m.items()) != 1 {
		t.Fatal("did not remove")
	}
	key(&m, 'u')
	if !m.locked || m.items() != nil || m.runtime.Store.Pass != nil || strings.Trim(string(workspace.Pass), "\x00") != "" {
		t.Fatal("still unlocked")
	}
}

func TestThemesAndLongLabels(t *testing.T) {
	m := model{ctx: t.Context(), w: 100, h: 28, page: 1}
	m.list.Profiles = []domain.Profile{{Label: strings.Repeat("東京", 40), Groups: []string{"Team"}, Protocol: "http"}}
	m.list.Subscriptions = []domain.Subscription{{Name: strings.Repeat("X", 120), Group: "Group"}}
	distinct := map[string]bool{}
	for range 3 {
		key(&m, 't')
		m.page = 1
		m.w, m.h = 100, 28
		distinct[m.View().Content] = true
		for _, w := range []int{60, 80, 100, 120} {
			m.w = w
			for _, page := range []int{1, 2} {
				m.page = page
				for _, line := range strings.Split(m.View().Content, "\n") {
					if ansi.StringWidth(line) > w {
						t.Fatal("overflow", w)
					}
				}
			}
		}
	}
	if len(distinct) != 3 {
		t.Fatal("themes indistinguishable")
	}
}

func TestRotateSourcePrivacy(t *testing.T) {
	m := model{ctx: t.Context(), w: 80, h: 24, page: 2, mono: true}
	m.list.Subscriptions = []domain.Subscription{{ID: "source", Name: "Office", ViaProxy: true}}
	key(&m, 'e')
	if m.field != confirmURL || !strings.Contains(m.View().Content, "Verified proxy / Office") {
		t.Fatal("missing route review", m.field, m.View().Content)
	}
	m.input.SetValue("cancel")
	if m.submit() != nil || m.field != "" {
		t.Fatal("unconfirmed rotation")
	}
	key(&m, 'e')
	m.input.SetValue("CHANGE")
	m.submit()
	if m.field != replaceURL {
		t.Fatal("missing masked URL field")
	}
	m.input.SetValue("https://example.invalid/private-value")
	if strings.Contains(m.View().Content, "private-value") {
		t.Fatal("URL visible")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.input.Value() != "" || m.field != "" {
		t.Fatal("secret retained after cancel")
	}
	m.list.Subscriptions[0].Disabled = true
	key(&m, 'e')
	if m.field != "" {
		t.Fatal("disabled source accepted")
	}
}
