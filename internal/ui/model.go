// Package ui owns the Bubble Tea dashboard and dispatches to go-tui only
// after Bubble Tea has restored the terminal.
package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"tunvexa/internal/app"
	"tunvexa/internal/clipboard"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
	"tunvexa/internal/ui/wizard"
)

var pages = []string{"Dashboard", "Profiles", "Subscriptions", "Diagnostics", "Help", "Routing & DNS", "Engine Manager", "Settings", "Logs", "Import"}

type model struct {
	review *tunnelReview
	navigation
	ctx                            context.Context
	runtime                        app.Runtime
	w, h, page, row                int
	ascii, mono, doctor, quitting  bool
	state                          engine.State
	history                        []rates
	list                           app.List
	locked                         bool
	notice, field, search, subName string
	input                          textinput.Model
	cancel                         context.CancelFunc
	session                        bool
	subOptions                     app.SubscriptionOptions
	matches                        []domain.Profile
	sort, theme                    string
	favorites, fullCols, triedAuto bool
	picked                         map[string]bool
	pendingIDs                     []string
}
type update struct {
	list app.List
	note string
	err  error
}
type status engine.State
type tick struct{}

func Run(parent context.Context, a app.Runtime, ascii, mono bool, theme string) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	m := &model{theme: theme, ctx: ctx, runtime: a, ascii: ascii, mono: mono, locked: true, state: engine.State{Phase: "Checking"}}
	defer func() { clear(m.runtime.Store.Pass) }()
	for {
		opts := []tea.ProgramOption{tea.WithContext(ctx), tea.WithFPS(30)}
		if mono {
			opts = append(opts, tea.WithColorProfile(colorprofile.ASCII))
		}
		_, e := tea.NewProgram(m, opts...).Run()
		if ctx.Err() != nil {
			return nil
		}
		if e != nil {
			return e
		}
		if !m.doctor {
			return nil
		}
		m.doctor = false
		m.page = 0
		prepared, e := wizard.Run(ctx, m.runtime)
		if e != nil {
			m.notice = domain.Public(e).Message
		} else if prepared != "" {
			m.notice = prepared
		}
	}
}
func (m *model) Init() tea.Cmd {
	if m.locked && len(m.runtime.Store.Pass) > 0 {
		return tea.Batch(m.poll(), m.work("Unlocking...", nil))
	}
	return m.poll()
}
func (m *model) poll() tea.Cmd {
	dir := m.runtime.Store.Dir
	return func() tea.Msg {
		st, e := engine.Status(dir, false)
		if e != nil {
			st.Phase = "Unknown"
		}
		return status(st)
	}
}

// A vault operation can leave the 64 MiB Argon2id arena resident until
// the next GC. Release it as the command returns to an idle dashboard.
// Keep this out of the render, input and status polling paths.
func finishVaultCommand(pass []byte) {
	clear(pass)
	debug.FreeOSMemory()
}

func (m *model) work(message string, op func(context.Context, app.Runtime) (string, error)) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	m.notice = message
	r := m.runtime
	r.Store.Pass = append([]byte(nil), r.Store.Pass...)
	return func() tea.Msg {
		defer finishVaultCommand(r.Store.Pass)
		defer cancel()
		var result update
		if op != nil {
			result.note, result.err = op(ctx, r)
		}
		if result.err == nil {
			result.list, result.err = r.Store.List()
		}
		return result
	}
}

const (
	unlock     = "Vault passphrase (12+ bytes)"
	importFile = "Private profile file path"
	filter     = "Find labels, protocols, groups or tags"
	subName    = "Subscription name"
	subURL     = "HTTPS URL - fetch directly"
	probe      = "Your HTTPS probe URL"
)

func (m *model) ask(label string) tea.Cmd {
	m.field = label
	m.input = textinput.New()
	m.input.CharLimit = 4096
	m.input.SetWidth(max(10, min(m.w-10, 52)))
	m.input.Prompt = "> "
	if label == subURL || label == proxyURL || label == replaceURL {
		m.input.CharLimit = 8192
	}
	if label == manualURI {
		m.input.CharLimit = 16384
	}
	if label == unlock || label == subURL || label == proxyURL || label == replaceURL || label == manualURI {
		m.input.EchoMode = textinput.EchoPassword
	}
	// Reserve a sentinel character to reject oversize pastes instead of using a truncated secret.
	m.input.CharLimit++
	return m.input.Focus()
}
func (m *model) items() []domain.Profile {
	if m.matches != nil {
		return m.matches
	}
	return m.list.Profiles
}
func (m *model) selected() string {
	if m.page == 2 {
		if m.row < len(m.list.Subscriptions) {
			return m.list.Subscriptions[m.row].ID
		}
		return ""
	}
	if items := m.items(); m.row < len(items) {
		return items[m.row].ID
	}
	return ""
}
func (m *model) submit() tea.Cmd {
	label, value := m.field, m.input.Value()
	if len(value) >= m.input.CharLimit {
		m.notice = "Input is too long. Shorten it or press Esc."
		return nil
	}
	m.field = ""
	m.notice = ""
	m.input = textinput.Model{}
	if !domain.Text(value) {
		m.notice = "Control characters are not allowed."
		return nil
	}
	switch label {
	case portsField:
		m.setPorts(value)
	case unlock:
		m.runtime.Store.Pass = []byte(value)
		return m.work("Unlocking...", nil)
	case importFile:
		m.page = 1
		m.search = ""
		m.favorites = false
		m.applyFilter()
		m.row = 0
		return m.work("Reading private file...", func(_ context.Context, a app.Runtime) (string, error) {
			data, e := storage.ReadPrivate(value, profiles.MaxBytes)
			if e != nil {
				return "", e
			}
			defer clear(data)
			format := map[string]string{".conf": "wireguard", ".ovpn": "openvpn", ".anyconnect": "anyconnect"}[strings.ToLower(filepath.Ext(value))]
			if format == "" {
				report, e := a.Store.ImportText(data, false, "Imported Servers")
				return report.Message(), e
			}
			diff, e := a.Store.ImportAs(data, false, format, "Imported Servers")
			return fmt.Sprintf("%d added, %d duplicates.", diff.Added, diff.Duplicates), e
		})
	case filter:
		m.search = value
		m.row = 0
		m.applyFilter()
	case probe:
		if value == "" {
			m.notice = "Provide an HTTPS probe."
			return nil
		}
		m.runtime.Probe = value
		return m.connect()
	default:
		return m.form(label, value)
	}
	return nil
}
func (m *model) connect() tea.Cmd { return m.start(false) }
func (m *model) start(restore bool) tea.Cmd {
	id := m.selected()
	if id == "" {
		m.notice = "Select a profile first."
		return nil
	}
	for _, p := range m.list.Profiles {
		if p.ID == id && (p.Protocol == "anyconnect" || p.Protocol == "wireguard" || p.Protocol == "openvpn") {
			m.notice = app.ErrNative.Message
			return nil
		}
	}
	if m.runtime.Probe == "" {
		return m.ask(probe)
	}
	m.page = 0
	if m.runtime.Managed {
		retry := m.retry
		return m.work("Requesting managed connection...", func(_ context.Context, a app.Runtime) (string, error) {
			a.Restore = restore
			_, e := a.StartManaged(id, retry)
			return "Daemon accepted the request. Check session status.", e
		})
	}
	m.session = true
	return m.work("Starting proxy...", func(ctx context.Context, r app.Runtime) (string, error) {
		r.Restore = restore
		err := r.Run(ctx, id, false, func(engine.State) {})
		return "Session ended.", err
	})
}

func (m *model) maybeAuto() tea.Cmd {
	if m.triedAuto || m.locked || m.state.Phase == "Checking" {
		return nil
	}
	m.triedAuto = true
	if m.cancel != nil || m.runtime.Probe == "" || m.state.Phase != "Disconnected" {
		return nil
	}
	if m.list.Session.Intent != "allow" || (!m.list.Session.AutoConnect && !m.list.Session.RestoreLast) || m.list.Session.LastOK == "" {
		return nil
	}
	for i, p := range m.items() {
		if p.ID == m.list.Session.LastOK && !p.Stale {
			m.page = 1
			m.row = i
			return m.start(true)
		}
	}
	return nil
}

func (m *model) refreshIP() tea.Cmd {
	ascii := m.ascii || m.mono
	return m.work("Checking public IP through the proxy...", func(ctx context.Context, a app.Runtime) (string, error) {
		report, e := a.Store.PublicIP(ctx, true, ascii)
		return report.Summary, e
	})
}

func (m *model) clipboardImport() tea.Cmd {
	m.page = 9
	return m.work("Reading clipboard...", func(ctx context.Context, a app.Runtime) (string, error) {
		b, e := clipboard.Read(ctx)
		if e != nil {
			return "", e
		}
		defer clear(b)
		report, e := a.Store.ImportText(b, false, "Imported Servers")
		return report.Message(), e
	})
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = v.Width, v.Height
		if m.review != nil {
			m.review.offset = 0
		}
		if m.field != "" {
			m.input.SetWidth(max(10, min(m.w-10, 52)))
		}
		return m, nil
	case reviewResult:
		m.cancel = nil
		if m.quitting {
			return m, tea.Quit
		}
		switch {
		case v.err != nil:
			m.notice = domain.Public(v.err).Message
		case !m.canReview() || v.review.id != m.selected() || v.review.plan.Approval == "" || len(v.review.plan.Blockers) > 0:
			m.notice = "Tunnel unavailable. Recheck the selected profile and service."
		default:
			m.review = &v.review
			m.notice = ""
		}
		return m, nil
	case inspection:
		if v.page == 5 || v.page == 6 {
			m.reports[v.page-5] = v.rows
			m.pending[v.page-5] = false
		}
		return m, nil
	case tea.MouseClickMsg:
		if m.mouse && m.review == nil && m.cancel == nil && m.field == "" && v.Button == tea.MouseLeft && m.w >= 100 && m.h >= 28 && v.X >= 1 && v.X <= 25 && v.Y >= 3 {
			index := v.Y - 3
			if len(pages) <= 8 {
				if index%2 != 0 {
					return m, nil
				}
				index /= 2
			}
			if index < len(pages) {
				return m, m.navigate(index)
			}
		}
		return m, nil
	case tea.MouseWheelMsg:
		if m.mouse && m.review == nil && m.cancel == nil && m.field == "" && (v.Button == tea.MouseWheelDown || v.Button == tea.MouseWheelUp) {
			key := 'j'
			if v.Button == tea.MouseWheelUp {
				key = 'k'
			}
			return m.Update(tea.KeyPressMsg{Code: key, Text: string(key)})
		}
		return m, nil
	case tick:
		return m, m.poll()
	case status:
		if m.state.Phase != v.Phase {
			m.logEvent(v.Phase)
		}
		m.observe(engine.State(v))
		if m.review != nil && !m.canReview() {
			m.review = nil
			m.notice = "Session changed. Review the plan again."
		}
		next := tea.Tick(time.Second, func(time.Time) tea.Msg { return tick{} })
		if cmd := m.maybeAuto(); cmd != nil {
			return m, tea.Batch(cmd, next)
		}
		return m, next
	case update:
		m.cancel = nil
		m.session = false
		if m.quitting {
			return m, tea.Quit
		}
		if v.err != nil {
			m.notice = domain.Public(v.err).Message
			m.logEvent(fmt.Sprintf("Operation failed (code %d)", domain.Public(v.err).Code))
			if m.locked {
				clear(m.runtime.Store.Pass)
				m.runtime.Store.Pass = nil
			}
		} else {
			m.notice = v.note
			m.list = v.list
			if m.locked {
				if m.theme == "" {
					m.theme = m.list.Session.Theme
				}
				m.fullCols = m.list.Session.Columns == "full"
			}
			m.applyFilter()
			m.locked = false
			if cmd := m.maybeAuto(); cmd != nil {
				return m, cmd
			}
			if m.selected() == "" {
				m.row = 0
			}
		}
		return m, nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if m.review != nil {
		if !ok {
			return m, nil
		}
		return m, m.reviewKey(k.String())
	}
	if m.field != "" {
		if ok && m.field == exitPrompt {
			switch k.String() {
			case "enter", "1":
				if m.session {
					m.quitting = true
					if m.cancel != nil {
						m.cancel()
					}
					return m, nil
				}
				return m, tea.Quit
			case "2":
				m.quitting = true
				if m.session {
					if m.cancel != nil {
						m.cancel()
					}
					return m, nil
				}
				return m, m.work("Disconnecting...", func(_ context.Context, a app.Runtime) (string, error) {
					_, e := engine.Status(a.Store.Dir, true)
					return "Disconnected.", e
				})
			case "esc", "3", "ctrl+c":
				m.field = ""
				return m, nil
			}
			return m, nil
		}
		if ok {
			switch k.String() {
			case "esc", "ctrl+c":
				m.field = ""
				m.input = textinput.Model{}
				return m, nil
			case "enter":
				if m.field == commands {
					return m, m.chooseCommand()
				}
				return m, m.submit()
			}
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	if !ok {
		return m, nil
	}
	key := k.String()
	if key == "q" && (m.session || m.state.Daemon && m.state.Phase == "Connected") {
		m.field = exitPrompt
		return m, nil
	}
	if key == "q" || key == "ctrl+c" {
		if m.cancel != nil {
			m.quitting = key == "q"
			m.cancel()
			m.notice = "Stopping..."
			return m, nil
		}
		return m, tea.Quit
	}
	if m.cancel != nil {
		if key == "esc" || key == "c" && m.session {
			m.cancel()
			m.notice = "Stopping..."
		}
		if !m.session || key == "c" || key == "esc" {
			return m, nil
		}
	}
	if m.w < 60 || m.h < 16 {
		return m, nil
	}
	if key == "m" && m.page == 1 && m.cancel == nil {
		return m, m.reviewTunnel()
	}
	if key == "ctrl+p" && m.cancel == nil {
		return m, m.ask(commands)
	}
	if (m.page == 5 || m.page == 6) && (key == "r" || key == "enter") {
		return m, m.navigate(m.page)
	}
	if m.page == 8 && key == "x" {
		m.events = nil
		return m, nil
	}
	if m.page == 7 {
		switch key {
		case "m":
			m.mouse = !m.mouse
			return m, nil
		case "r":
			m.reduce = !m.reduce
			return m, nil
		case "a":
			m.ascii = !m.ascii
			return m, nil
		case "p":
			if m.cancel != nil || m.state.Phase != "Disconnected" {
				m.notice = "Disconnect before changing listener ports."
				return m, nil
			}
			return m, m.ask(portsField)
		case "b":
			if m.runtime.Managed {
				m.retry = !m.retry
			}
			return m, nil
		}
	}
	switch key {
	case "t":
		if m.mono {
			m.notice = "Colors are disabled."
			return m, nil
		}
		m.theme = map[string]string{"": "light", "midnight": "light", "light": "native", "native": "midnight"}[m.theme]
		m.notice = "Theme / " + m.theme
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		return m, m.navigate(int(key[0] - '1'))
	case "tab", "right":
		return m, m.navigate((m.page + 1) % len(pages))
	case "shift+tab", "left":
		return m, m.navigate((m.page + len(pages) - 1) % len(pages))
	case "?":
		m.page = 4
		m.row = 0
	case "esc":
		m.page = 0
		m.search = ""
		m.favorites = false
		m.applyFilter()
		m.row = 0
	case "j", "down", "k", "up":
		n := len(m.items())
		if m.page == 2 {
			n = len(m.list.Subscriptions)
		}
		if m.page != 1 && m.page != 2 || n == 0 {
			return m, nil
		}
		step := 1
		if key == "up" || key == "k" {
			step = -1
		}
		m.row = (m.row + step + n) % n
	case " ":
		if m.page != 1 || m.locked {
			return m, nil
		}
		id := m.selected()
		if id == "" {
			return m, nil
		}
		if m.picked == nil {
			m.picked = map[string]bool{}
		}
		if m.picked[id] {
			delete(m.picked, id)
		} else {
			m.picked[id] = true
		}
		return m, nil
	case "ctrl+a":
		if m.page != 1 || m.locked {
			return m, nil
		}
		m.picked = map[string]bool{}
		for _, p := range m.items() {
			m.picked[p.ID] = true
		}
		return m, nil
	case "o":
		if m.page == 1 {
			m.fullCols = !m.fullCols
		}
		return m, nil
	case "delete":
		if m.page != 1 || m.locked || len(m.picked) == 0 {
			return m, nil
		}
		for id := range m.picked {
			if id == m.state.ID && (m.state.Phase == "Connected" || m.state.Phase == "Validating" || m.state.Phase == "Reconnecting") {
				m.notice = "Disconnect the active profile before deleting it."
				return m, nil
			}
		}
		m.pendingIDs = m.pendingIDs[:0]
		for id := range m.picked {
			m.pendingIDs = append(m.pendingIDs, id)
		}
		return m, m.ask(removeSelected)
	case "d", "enter", "e", "u", "/", "c", "i", "a", "r", "f", "p", "n", "x", "y", "b", "g", "*", "s", "v":
		if m.cancel != nil {
			m.notice = "Stop the foreground session before editing."
			return m, nil
		}
		if key == "d" || key == "enter" && m.page == 3 {
			m.doctor = true
			return m, tea.Quit
		}
		if m.locked {
			return m, m.ask(unlock)
		}
		if key == "u" {
			m.lock()
			return m, nil
		}
		if key == "i" {
			return m, m.ask(importFile)
		}
		if key == "v" && m.page == 9 {
			return m, m.clipboardImport()
		}
		if key == "g" && m.page == 0 && m.state.Phase == "Connected" && m.state.Tunnel == "" {
			if m.state.Ports.Authenticated {
				m.notice = "IP checks do not support an authenticated local proxy."
				return m, nil
			}
			return m, m.refreshIP()
		}
		if key == "/" {
			m.page = 1
			return m, m.ask(filter)
		}
		if key == "c" && m.page == 0 && m.runtime.Managed && m.state.Daemon && (m.state.Phase == "Connected" || m.state.Tunnel != "" && m.state.Phase != "Failed" && m.state.Phase != "Disconnecting") {
			return m, m.work("Disconnecting...", func(_ context.Context, a app.Runtime) (string, error) {
				_, e := engine.Status(a.Store.Dir, true)
				return "Disconnect requested.", e
			})
		}
		if key == "c" && m.page == 0 {
			m.page = 1
			m.notice = "Select a profile to connect."
			return m, nil
		}
		if key == "c" && m.page == 1 {
			return m, m.connect()
		}
		if key == "enter" && m.page == 0 {
			m.page = 1
			return m, nil
		}
		if key == "enter" && m.page == 1 {
			return m, m.connect()
		}
		if m.page == 1 && key != "r" {
			return m, m.profileKey(key)
		}
		if (key == "a" || key == "p") && m.page == 2 {
			m.subOptions = app.SubscriptionOptions{ViaProxy: key == "p"}
			return m, m.ask(subName)
		}
		id := m.selected()
		if key == "e" && m.page == 2 && id != "" {
			if m.list.Subscriptions[m.row].Disabled {
				m.notice = "Enable this subscription before changing its URL."
				return m, nil
			}
			return m, m.ask(confirmURL)
		}
		if key == "x" && m.page == 2 && id != "" {
			return m, m.ask(removeSource)
		}
		if (key == "r" || key == "v") && m.page == 2 && id != "" {
			dry := key == "v"
			via := m.list.Subscriptions[m.row].ViaProxy
			note := "Refreshing directly..."
			if via {
				note = "Refreshing via the verified local proxy..."
			}
			return m, m.work(note, func(ctx context.Context, r app.Runtime) (string, error) {
				d, e := r.Store.Refresh(ctx, id, dry, via)
				if dry {
					return fmt.Sprintf("Preview / %d added, %d updated, %d stale.", d.Added, d.Updated, d.Removed), e
				}
				return fmt.Sprintf("%d added, %d updated, %d stale.", d.Added, d.Updated, d.Removed), e
			})
		}
		if key == "r" {
			return m, m.work("Reloading...", nil)
		}
	}
	return m, nil
}
