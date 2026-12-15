package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"tunvexa/internal/app"
	"tunvexa/internal/domain"
	"tunvexa/internal/network"
)

type tunnelReview struct {
	id     string
	plan   network.Plan
	offset int
}

type reviewResult struct {
	review tunnelReview
	err    error
}

func (m *model) canReview() bool {
	if !m.runtime.Managed || !m.runtime.TunnelReview || m.locked || !m.state.Daemon ||
		m.state.Phase != "Disconnected" || m.page != 1 || m.selected() == "" || m.session {
		return false
	}
	p := m.items()[m.row]
	if p.Stale || p.Transport == "xhttp" || !p.TLS && p.Protocol != "shadowsocks" {
		return false
	}
	switch p.Protocol {
	case "vless", "vmess", "anytls", "tuic", "hysteria2", "shadowsocks":
		return true
	case "trojan":
		return p.Transport != "httpupgrade"
	}
	return false
}

func (m *model) reviewTunnel() tea.Cmd {
	if !m.canReview() {
		m.notice = "Use --daemon with an idle service and an unlocked profile."
		if m.runtime.TunnelReview && !m.locked && m.state.Daemon && m.state.Phase == "Disconnected" {
			m.notice = "Select an eligible TLS or Shadowsocks profile."
		}
		return nil
	}
	id, r := m.selected(), m.runtime
	r.Store.Pass = append([]byte(nil), r.Store.Pass...)
	ctx, cancel := context.WithTimeout(m.ctx, 18*time.Second)
	m.cancel = cancel
	m.notice = "Checking tunnel policy and SSH access..."
	return func() tea.Msg {
		defer cancel()
		defer finishVaultCommand(r.Store.Pass)
		p, e := r.TunnelPlan(ctx, id)
		if ctx.Err() != nil {
			e = domain.Fail(domain.Policy, "Tunnel review cancelled or timed out.")
		}
		return reviewResult{review: tunnelReview{id: id, plan: p}, err: e}
	}
}

// Keep all policy text readable on a small terminal. A resize starts the
// review again. Activation requires reaching the last page and pressing y.
func (m *model) reviewLines() ([]string, int) {
	r := m.review
	p := r.plan
	retry := "Off"
	if m.retry {
		retry = "Same profile, up to three attempts"
	}
	rows := []string{
		"Profile / " + m.plain(m.items()[m.row].Label),
		fmt.Sprintf("%s   MTU %d   SSH port %d on %s", p.Interface, p.MTU, p.ManagementPort, p.ManagementDevice),
		p.Routes, p.DNS, p.Firewall, p.Probes, p.Management,
		fmt.Sprintf("Confirmation window %d seconds. Loss of SSH triggers rollback.", p.Confirmation),
		"Auto reconnect / " + retry,
	}
	return strings.Split(ansi.Wrap(strings.Join(rows, "\n"), min(136, m.w)-6, ""), "\n"), min(40, m.h) - 7
}

func (m *model) reviewView() tea.View {
	rows, n := m.reviewLines()
	start := m.review.offset
	stop := min(start+n, len(rows))
	help := "Down Next page   Esc Cancel"
	if stop == len(rows) {
		help = "y Apply tunnel   Up Previous   Esc Cancel"
	}
	w := min(136, m.w) - 2
	lines := m.panel("REVIEW TUNNEL", rows[start:stop], w, n+2)
	lines = append(lines, m.paint(fit(help, w), warning, midnight, true))
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	return v
}

func (m *model) reviewKey(key string) tea.Cmd {
	if key == "esc" || key == "ctrl+c" || key == "q" || !m.canReview() || m.review.id != m.selected() {
		m.review = nil
		m.notice = "Review cancelled. No network changes requested."
		return nil
	}
	if m.w < 60 || m.h < 16 {
		return nil
	}
	rows, n := m.reviewLines()
	next := m.review.offset + n
	switch key {
	case "down", "j", "enter", "pgdown":
		if next < len(rows) {
			m.review.offset = next
		}
	case "up", "k", "pgup":
		m.review.offset = max(0, m.review.offset-n)
	case "y":
		if next < len(rows) {
			return nil
		}
		id, token, retry := m.review.id, m.review.plan.Approval, m.retry
		m.review = nil
		m.page, m.row = 0, 0
		return m.work("Rechecking tunnel plan...", func(ctx context.Context, r app.Runtime) (string, error) {
			_, err := r.StartTunnel(ctx, id, token, retry)
			return "", err
		})
	}
	return nil
}
