package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/network"
)

const (
	commands   = "Find a page or action"
	portsField = "SOCKS and HTTP ports, or one mixed port"
)

type inspection struct {
	page int
	rows []string
}
type navigation struct {
	reports              [2][]string
	pending              [2]bool
	events               []string
	mouse, reduce, retry bool
}

func (m *model) navigate(page int) tea.Cmd {
	m.page, m.row = page, 0
	if page != 5 && page != 6 || m.pending[page-5] {
		return nil
	}
	m.pending[page-5] = true
	core, ctx := m.runtime.Core, m.ctx
	return func() tea.Msg {
		var rows []string
		if page == 5 {
			plan, e := network.Preview()
			if e != nil {
				rows = []string{domain.Public(e).Message}
			} else {
				rows = []string{"Tunnel service / " + plan.Service, plan.Management}
				if plan.ManagementPort != 0 {
					rows = append(rows, fmt.Sprintf("SSH / TCP %d on %s", plan.ManagementPort, plan.ManagementDevice))
				}
				rows = append(rows, plan.Routes, plan.DNS, plan.Firewall)
				rows = append(rows, plan.Blockers...)
			}
		} else {
			for _, v := range engine.Inventory(ctx, core) {
				state := "Unverified"
				if v.Verified {
					state = "Verified"
				}
				rows = append(rows, fmt.Sprintf("%-16s %-19s %s", v.Engine, v.Pin, state))
			}
			rows = append(rows, "Native VPN adapters are restricted to the lab.", "Xray requires a separate verified offline import.")
		}
		return inspection{page, rows}
	}
}
func (m *model) logEvent(s string) {
	m.events = append(m.events, time.Now().UTC().Format("15:04:05 UTC")+"   "+s)
	if len(m.events) > 64 {
		m.events = m.events[1:]
	}
}

func (m *model) console(h int) []string {
	switch m.page {
	case 5, 6:
		i := m.page - 5
		if m.pending[i] {
			return []string{"Checking local state..."}
		}
		title := "r  Recheck   /   Read-only tunnel preflight"
		if i == 1 {
			title = "r  Recheck   /   Binary integrity and version pins"
		}
		return append([]string{title, ""}, m.reports[i]...)
	case 7:
		theme := m.theme
		if theme == "" {
			theme = "midnight"
		}
		if m.mono {
			theme = "No color"
		}
		flag := func(on bool) string {
			if on {
				return "on"
			}
			return "off"
		}
		socks, http := m.runtime.Ports.URLs()
		rows := []string{"Current dashboard only", "t   Theme             " + theme, "a   ASCII             " + flag(m.ascii), "m   Mouse             " + flag(m.mouse), "r   Reduced motion    " + flag(m.reduce), "p   Edit ports        " + strings.TrimPrefix(socks, "socks5h://") + "  " + strings.TrimPrefix(http, "http://")}
		if m.runtime.Managed {
			rows = append(rows, "b   Retry same profile on failure    "+flag(m.retry))
		}
		return rows
	case 8:
		rows := []string{"Session history in memory   /   x Clear"}
		if len(m.events) == 0 {
			return append(rows, "No state changes recorded.")
		}
		for i := len(m.events) - 1; i >= 0 && len(rows) < h-2; i-- {
			rows = append(rows, m.events[i])
		}
		return rows
	}
	return nil
}

func (m *model) setPorts(value string) {
	fields := strings.Fields(value)
	p := m.runtime.Ports
	if len(fields) != 1 && len(fields) != 2 {
		m.notice = "Enter one mixed port or two separate ports."
		return
	}
	p.Mixed = len(fields) == 1
	p.SOCKS, _ = strconv.Atoi(fields[0])
	p.HTTP, _ = strconv.Atoi(fields[len(fields)-1])
	if e := p.Validate(); e != nil {
		m.notice = domain.Public(e).Message
		return
	}
	m.runtime.Ports = p
	m.notice = "Listener settings updated for the next connection."
}

func (m *model) palette() []string {
	var items []string
	for _, label := range append(append([]string(nil), pages...), "Open Doctor and installation", "Search profiles", "Quick connect", "Import from Clipboard", "Delete all profiles") {
		if strings.Contains(strings.ToLower(label), strings.ToLower(m.input.Value())) {
			items = append(items, label)
		}
	}
	return items
}

func (m *model) chooseCommand() tea.Cmd {
	items := m.palette()
	if len(items) == 0 {
		m.notice = "No matching action."
		return nil
	}
	choice := items[0]
	m.field = ""
	m.input.Reset()
	m.notice = ""
	for i, page := range pages {
		if choice == page {
			return m.navigate(i)
		}
	}
	if choice == "Delete all profiles" {
		if m.locked {
			return m.ask(unlock)
		}
		return m.ask(deleteAll)
	}
	if choice == "Import from Clipboard" {
		if m.locked {
			return m.ask(unlock)
		}
		return m.clipboardImport()
	}
	if choice == "Open Doctor and installation" {
		if m.cancel != nil {
			m.notice = "Stop the foreground session before opening the wizard."
			return nil
		}
		m.doctor = true
		return tea.Quit
	}
	m.navigate(1)
	if m.locked {
		return m.ask(unlock)
	}
	if choice == "Search profiles" {
		return m.ask(filter)
	}
	m.notice = "Select a profile, then press Enter to connect."
	return nil
}
