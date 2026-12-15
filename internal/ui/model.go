// Package ui owns the Bubble Tea dashboard and dispatches to go-tui only
// after Bubble Tea has restored the terminal.
package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"tunvexa/internal/app"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
	"tunvexa/internal/ui/wizard"
)

var pages = []string{"Dashboard", "Profiles", "Subscriptions", "Diagnostics", "Help", "Routing & DNS", "Engine Manager", "Settings", "Logs"}

type model struct {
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
	favorites                      bool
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
func (m *model) work(message string, op func(context.Context, app.Runtime) (string, error)) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	m.notice = message
	r := m.runtime
	r.Store.Pass = append([]byte(nil), r.Store.Pass...)
	return func() tea.Msg {
		defer clear(r.Store.Pass)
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
	if label == subURL || label == proxyURL {
		m.input.CharLimit = 8192
	}
	if label == manualURI {
		m.input.CharLimit = 16384
	}
	if label == unlock || label == subURL || label == proxyURL || label == manualURI {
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
			diff, e := a.Store.ImportAs(data, false, format, "")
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
func (m *model) connect() tea.Cmd {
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
			_, e := a.StartManaged(id, retry)
			return "Daemon accepted the request. Check session status.", e
		})
	}
	m.session = true
	return m.work("Starting proxy...", func(ctx context.Context, r app.Runtime) (string, error) {
		return "Session ended.", r.Run(ctx, id, false, func(engine.State) {})
	})
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = v.Width, v.Height
		if m.field != "" {
			m.input.SetWidth(max(10, min(m.w-10, 52)))
		}
		return m, nil
	case inspection:
		if v.page == 5 || v.page == 6 {
			m.reports[v.page-5] = v.rows
			m.pending[v.page-5] = false
		}
		return m, nil
	case tea.MouseClickMsg:
		if m.mouse && m.field == "" && v.Button == tea.MouseLeft && m.w >= 100 && m.h >= 28 && v.X >= 1 && v.X <= 25 && v.Y >= 3 && (v.Y-3)%2 == 0 && (v.Y-3)/2 < len(pages) {
			return m, m.navigate((v.Y - 3) / 2)
		}
		return m, nil
	case tea.MouseWheelMsg:
		if m.mouse && m.field == "" && (v.Button == tea.MouseWheelDown || v.Button == tea.MouseWheelUp) {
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
		return m, tea.Tick(time.Second, func(time.Time) tea.Msg { return tick{} })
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
			m.applyFilter()
			m.locked = false
			if m.selected() == "" {
				m.row = 0
			}
		}
		return m, nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if m.field != "" {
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
	case "d", "enter", "u", "/", "c", "i", "a", "r", "f", "p", "n", "x", "y", "b", "g", "*", "s", "v":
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
		if key == "/" {
			m.page = 1
			return m, m.ask(filter)
		}
		if key == "c" && m.page == 0 && m.runtime.Managed && m.state.Daemon && m.state.Phase == "Connected" {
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
