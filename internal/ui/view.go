package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"tunvexa/internal/engine"
)

const (
	midnight = "#0B1425"
	surface  = "#121F33"
	border   = "#2D4058"
	mint     = "#24DCC2"
	indigo   = "#818CF8"
	text     = "#F1F5F9"
	muted    = "#94A3B8"
	warning  = "#FBBF24"
)

var lightColors = map[string]string{
	midnight: "#F3F7FC", surface: "#FFFFFF", border: "#63748A", mint: "#006F64",
	indigo: "#4844AE", text: "#10243B", muted: "#465D74", warning: "#944800", "#163F42": "#DBF7F1",
}

func (m *model) paint(s, fg, bg string, bold bool) string {
	if m.mono {
		return s
	}
	switch m.theme {
	case "light":
		fg, bg = lightColors[fg], lightColors[bg]
	case "native":
		return lipgloss.NewStyle().Bold(bold).Render(s)
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fg)).Background(lipgloss.Color(bg)).Bold(bold).Render(s)
}
func (m *model) plain(s string) string {
	if !m.ascii {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r > 127 {
			return '?'
		}
		return r
	}, s)
}
func fit(s string, n int) string {
	s = ansi.Truncate(s, n, "")
	return s + strings.Repeat(" ", max(0, n-ansi.StringWidth(s)))
}
func (m *model) panel(title string, body []string, w, h int) []string {
	edge, v, tl, tr, bl, br := "─", "│", "╭", "╮", "╰", "╯"
	if m.ascii {
		edge, v, tl, tr, bl, br = "-", "|", "+", "+", "+", "+"
	}
	line := func(s string) string { return m.paint(s, border, midnight, false) }
	out := []string{line(tl+edge) + m.paint(" "+title+" ", muted, surface, true) + line(strings.Repeat(edge, max(0, w-len(title)-5))+tr)}
	for i := 0; i < h-2; i++ {
		s := ""
		if i < len(body) {
			s = body[i]
		}
		out = append(out, line(v)+m.paint(" "+fit(s, w-4)+" ", text, surface, false)+line(v))
	}
	return append(out, line(bl+strings.Repeat(edge, w-2)+br))
}
func (m *model) menu(w, h int) []string {
	var rows []string
	for i, page := range pages {
		name := fmt.Sprintf("  %02d   %s", i+1, page)
		if i == m.page {
			name = m.paint(fit(">"+name[1:], w-4), mint, "#163F42", true)
		}
		rows = append(rows, name)
		if len(pages) <= 8 {
			rows = append(rows, "")
		}
	}

	for len(rows) < h-5 {
		rows = append(rows, "")
	}
	vault := "Vault unlocked"
	if m.locked {
		vault = "Vault locked"
	}
	rows = append(rows, m.paint(vault, indigo, surface, true), "Local workspace")
	return m.panel("WORKSPACE", rows, w, h)
}

func (m *model) content(w, h int) []string {
	var rows []string
	title := strings.ToUpper(pages[m.page])
	if m.field == exitPrompt {
		rows := []string{"Enter  Exit interface and keep the background connection", "2  Disconnect and exit", "Esc  Cancel"}
		if m.session {
			rows = []string{"Foreground session stops when this screen closes.", "Install the background service to stay connected.", "Enter  Disconnect and exit", "Esc  Cancel"}
		}
		return m.panel("EXIT", rows, w, h)
	}
	if m.field != "" {
		view := m.input.View()
		if m.mono || m.theme == "native" {
			view = ansi.Strip(view)
		}
		if m.field == commands {
			choices := m.palette()
			rows := []string{"Type to filter. Enter opens the first match.", view}
			if len(choices) > 0 {
				choices[0] = "> " + choices[0]
			}
			return m.panel("COMMANDS", append(rows, choices...), w, h)
		}
		summary := ""
		if m.field == removeProfile {
			summary = "Profile / " + m.plain(m.items()[m.row].Label)
		}
		if m.field == removeSource {
			sub := m.list.Subscriptions[m.row]
			n := 0
			for _, p := range m.list.Profiles {
				if p.Source == sub.ID {
					n++
				}
			}
			summary = fmt.Sprintf("%d profiles / %s", n, m.plain(sub.Name))
		}
		if m.field == testProbe {
			summary = "Opens both listeners briefly. Use your own endpoint."
		}
		if (m.field == confirmURL || m.field == replaceURL) && m.selected() != "" {
			sub := m.list.Subscriptions[m.row]
			route := "Direct"
			if sub.ViaProxy {
				route = "Verified proxy"
			} else if sub.Private {
				route = "Private direct"
			}
			summary = route + " / " + m.plain(sub.Name)
		}
		if m.field == subURL || m.field == proxyURL {
			summary = "Only submit an HTTPS subscription you trust."
		}
		return m.panel("INPUT", []string{"", m.field, summary, "", view, "", "Enter  Submit     Esc  Cancel"}, w, h)
	}
	switch m.page {
	case 0:
		phase := m.state.Phase
		active := phase == "Connected"
		color := muted
		if active {
			color = mint
		} else if phase != "Disconnected" {
			color = warning
		}
		mode := "PROXY MODE"
		if m.state.Tunnel != "" {
			mode = "TUNNEL MODE"
		}
		rows = []string{m.paint(strings.ToUpper(phase), color, surface, true) + "   /   " + mode}
		if m.state.Daemon {
			rows[0] += "   /   DAEMON"
		}
		if active {
			if m.state.Tunnel != "" {
				rows = append(rows, "Network lease verified on "+m.state.Tunnel)
			} else {
				rows = append(rows, "Proxy connected - apps must use proxy")
			}
			for _, p := range m.list.Profiles {
				if p.ID == m.state.ID {
					rows = append(rows, m.plain(p.Label)+" / "+strings.ToUpper(p.Protocol))
					break
				}
			}
			if m.state.Tunnel != "" {
				rows = append(rows, "IPv4 and IPv6 HTTPS   "+m.state.Verified.Format("15:04:05 UTC"))
			} else {
				rows = append(rows, fmt.Sprintf("Dual HTTPS check  %d ms   %s UTC", m.state.ProbeMS, m.state.Verified.Format("15:04:05")))
				egress := m.list.Egress(m.state, m.ascii || m.mono)
				if egress == "" {
					egress = "Public IP: Not tested"
					if !m.state.Ports.Authenticated && !m.session && !m.locked {
						egress += "   g Refresh through proxy"
					}
				}
				rows = append(rows, egress)
			}
			if !m.state.ConnectedAt.IsZero() {
				name := "sing-box " + engine.Version
				if m.state.Xray {
					name = "Xray " + engine.XrayVersion
				}
				rows = append(rows, name+"   /   Uptime "+time.Since(m.state.ConnectedAt).Truncate(time.Second).String())
			}
		} else if m.state.Tunnel != "" {
			hint := "Waiting for the network service."
			switch phase {
			case "Failed":
				hint = "Check recovery before retrying."
			case "Disconnecting":
				hint = "Waiting for network rollback."
			case "Verifying":
				hint = "Keep SSH active and open a fresh login."
			}
			rows = append(rows, hint)
		} else if m.locked {
			rows = append(rows, "", "Welcome to Tunvexa.", "Press u to create or unlock your vault.")
		} else {
			rows = append(rows, "", fmt.Sprintf("%d profiles    %d subscriptions", len(m.list.Profiles), len(m.list.Subscriptions)), "Open Profiles to select an endpoint.")
		}
		ports := m.runtime.Ports
		label := "CONFIGURED PORTS"
		if active {
			ports = m.state.Ports
			label = "LOCAL ENDPOINTS"
		}
		socks, http := ports.URLs()
		endpoints := []string{"SOCKS5    " + strings.TrimPrefix(socks, "socks5h://"), "HTTP      " + strings.TrimPrefix(http, "http://")}
		if ports.Authenticated {
			label += " / AUTH"
		}
		scope := []string{"No route or DNS changes.", "Apps must use the proxy."}
		if m.state.Tunnel != "" {
			label = "TUNNEL INTERFACE"
			endpoints = []string{m.state.Tunnel, "No local proxy listeners."}
			scope = []string{"Service-managed routes.", "No always-on protection."}
		}
		if w >= 68 && h >= 19 {
			top := m.panel("SESSION", rows, w, 7)
			left := m.panel(label, endpoints, w/2-1, 5)
			right := m.panel("SCOPE", scope, w-w/2, 5)
			for i := range left {
				top = append(top, left[i]+" "+right[i])
			}
			actions := []string{"1 Dashboard     2 Profiles     3 Subscriptions     d Doctor", "i Import file   / Search       ? Keyboard help"}
			if m.locked {
				actions = []string{"u Create or unlock vault      d Local checks and setup", "? Keyboard help"}
			}
			if m.session {
				actions = []string{"c Disconnect this foreground session"}
			}
			if active && m.state.Traffic != nil {
				return append(top, m.traffic(w, h-12)...)
			}
			return append(top, m.panel("QUICK ACTIONS", actions, w, h-12)...)
		}
		if len(rows) >= 5 {
			rows = append(rows, m.paint(label, indigo, surface, true))
		} else {
			rows = append(rows, "", m.paint(label, indigo, surface, true))
		}
		rows = append(rows, endpoints...)
		if h >= 13 {
			if active && m.state.Traffic != nil {
				rows = append(rows, fmt.Sprintf("Down %d B    Up %d B", m.state.Traffic.Download, m.state.Traffic.Upload))
			} else {
				rows = append(rows, "", scope[1])
			}
		}
	case 1, 2:
		if m.locked {
			rows = []string{"Press u to unlock your vault."}
			break
		}
		count := max(1, h-6)
		start := (m.row / count) * count
		if m.page == 1 {
			entries := m.items()
			order := m.sort
			if order == "" {
				order = "saved"
			}
			if m.favorites {
				order += " *"
			}
			rows = append(rows, fmt.Sprintf("%d entries    s Sort / %s     * Favorites", len(entries), order),
				"a URI   i File   / Search   f Star   n Rename   v Test",
				"Space Select   Ctrl+A All   Delete   o Columns   Enter Connect")
			if m.canReview() {
				rows = append(rows, "Enter Proxy    m Review tunnel plan")
			}
			for i := start; i < min(start+count, len(entries)); i++ {
				p := entries[i]
				flag := " "
				if m.picked[p.ID] {
					flag = "+"
				} else if p.Favorite {
					flag = "*"
				}
				if p.Stale {
					flag = "!"
				}
				s := fmt.Sprintf(" %s  %-12s  %s", flag, strings.ToUpper(p.Protocol), m.plain(p.Label))
				if m.fullCols {
					lat := "not tested"
					if p.LatencyMS > 0 {
						lat = fmt.Sprintf("%d ms", p.LatencyMS)
					} else if p.TestStatus != "" {
						lat = p.TestStatus
					}
					s = fmt.Sprintf(" %s %-5s %-4s %s %s %s", flag, strings.ToUpper(p.Protocol), p.Transport, m.endpoint(p.ID), lat, m.plain(p.Label))
				}
				if len(p.Groups) > 0 {
					s += "  / " + m.plain(strings.Join(p.Groups, ", "))
				}
				if len(p.Tags) > 0 {
					s += "  #" + m.plain(strings.Join(p.Tags, " #"))
				}
				if m.row == i {
					s = m.paint(">"+s[1:], mint, surface, true)
				}
				rows = append(rows, s)
			}
		} else {
			rows = append(rows, "a Add directly   p Add via verified proxy", "r Refresh   v Preview   e Change URL   x Remove", "")
			if m.row < len(m.list.Subscriptions) {
				sub := m.list.Subscriptions[m.row]
				detail := sub.Format + " / " + sub.NextCheck.UTC().Format("2006-01-02 15:04 UTC")
				if sub.Group != "" {
					detail += " / " + m.plain(sub.Group)
				}
				rows[2] = "Watch due / " + detail
			}
			for i := start; i < min(start+count, len(m.list.Subscriptions)); i++ {
				sub := m.list.Subscriptions[i]
				route := "Direct"
				if sub.ViaProxy {
					route = "Proxy"
				} else if sub.Private {
					route = "Private"
				}
				s := "  " + route + "   " + m.plain(sub.Name) + "   " + sub.Updated.UTC().Format("2006-01-02 15:04 UTC")
				if sub.Quota.Total != nil {
					s += fmt.Sprintf("    %d bytes", *sub.Quota.Total)
				}
				if sub.Quota.Expire != nil && *sub.Quota.Expire != 0 {
					s += "   expires " + time.Unix(int64(*sub.Quota.Expire), 0).UTC().Format("2006-01-02")
				}
				if m.row == i {
					s = m.paint(">"+s[1:], mint, surface, true)
				}
				rows = append(rows, s)
			}
		}
	case 5, 6, 7, 8:
		rows = m.console(h)
	case 3:
		rows = []string{"Local diagnostics and portable setup", "", "Check platform, core integrity and TUN device.", "No gateway or public IP requests.", "", "Enter  Open doctor"}
	case 9:
		rows = []string{"Import from Clipboard          v", "Paste links manually           a on Profiles", "Import from TXT file           i", "OpenVPN .ovpn, WireGuard .conf, AnyConnect", "Preview counts invalid lines without storing them.", "Subscriptions found in a file are not fetched.", "v2rayN guiNConfig.json: tunvexa migrate --file"}
	case 4:
		rows = []string{
			"Tab / Shift+Tab   Switch pages    j/k Move",
			"u  Lock or unlock the vault       t Theme",
			"i  Import private file            / Search",
			"c  Select or stop a local proxy   d Doctor",
			"2  Profiles        a Add URI      v Test",
			"3  Subscriptions   a Direct       p Via proxy",
			"Esc  Back or cancel    q Exit    10 Import",
			"Ctrl+P Commands    6 Routes    7 Engines    8 Settings",
			"Use an HTTPS probe you control. No telemetry.",
		}
	}
	return m.panel(title, rows, w, h)
}

func (m *model) endpoint(id string) string {
	for _, ep := range m.list.Endpoints {
		if ep.ID == id && ep.Server != "" && ep.Port != 0 {
			return ep.Server + ":" + fmt.Sprintf("%d", ep.Port)
		}
	}
	return "—"
}

func (m *model) View() tea.View {
	if m.w < 60 || m.h < 16 {
		v := tea.NewView(ansi.Truncate("Resize to 60x16 or use tunvexa --help. q Quit", max(0, m.w), ""))
		v.AltScreen = true
		return v
	}
	if m.review != nil {
		return m.reviewView()
	}
	w := min(136, m.w) - 2
	h := min(40, m.h) - 5
	brand := "TUNVEXA   /   Connect. Route. Protect."
	stamp := "INTERNAL BUILD"
	lines := []string{m.paint(" "+fit(brand, w-len(stamp)), mint, midnight, true) + m.paint(stamp+" ", indigo, midnight, true)}
	wide := m.w >= 100 && m.h >= 28
	if wide {
		lines = append(lines, m.paint(strings.Repeat(" ", w+2), text, midnight, false))
		nav := m.menu(25, h)
		for i, s := range m.content(w-26, h) {
			lines = append(lines, " "+nav[i]+" "+s)
		}
	} else {
		var tabs []string
		start := max(0, min(m.page-1, len(pages)-3))
		for i := start; i < start+3; i++ {
			p := fmt.Sprintf("%d %s", i+1, pages[i])
			if i == m.page {
				p = m.paint("["+p+"]", mint, midnight, true)
			}
			tabs = append(tabs, p)
		}
		lines = append(lines, " "+fit(strings.Join(tabs, "  "), w))
		for _, s := range m.content(w, h) {
			lines = append(lines, " "+s)
		}
	}
	note := m.notice
	if note == "" {
		note = "Local proxy only. No telemetry."
		if m.state.Tunnel != "" {
			note = "Tunnel Mode requires live SSH management."
		}
	}
	if m.state.Tunnel != "" && m.state.Phase == "Verifying" && m.runtime.Managed && m.page == 0 && !m.locked {
		note = "Keep SSH active. Open a second login. c Cancel."
	}
	if m.session && m.state.Phase == "Connected" {
		note = "Verified through SOCKS and HTTP. Press c to disconnect."
	}
	lines = append(lines, m.paint(" "+fit(note, w), warning, midnight, false), m.paint(" "+fit("Tab Navigate   Ctrl+P Commands   d Doctor   ? Help   q Quit", w), muted, midnight, false))
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	if m.mouse {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}
