package tui

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/cli"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

// Only the Bubble Tea update loop may change the screen. Work gets immutable
// targets and returns typed messages. A cancelled generation cannot repaint.
type model struct {
	screen
	root        context.Context
	gateway     cli.Gateway
	store       *config.Store
	post        func(tea.Msg)
	workers     sync.WaitGroup
	serial      uint64
	cancel      context.CancelFunc
	next        time.Time
	interrupted bool
	quitting    bool
	cancelling  bool
	exclusive   bool
	cancelJob   context.CancelFunc
	dashboard   *devicePage
	qr          *qrFrame
	blocks      bool
}
type clockMsg time.Time
type delivery struct {
	id    uint64
	final bool
	value any
}
type emit func(any)
type job func(context.Context, emit) any

func newModel(ctx context.Context, o cli.TUIOptions) (*model, error) {
	m := &model{root: ctx, gateway: o.Gateway, store: &config.Store{Path: o.Paths.ConfigFile, MigrationJournal: o.Paths.MigrationJournal}}
	m.version = o.Version
	m.now = time.Now()
	m.color = os.Getenv("NO_COLOR") == ""
	m.task = taskView{interval: 60, state: "Stopped"}
	cfg, _, err := m.store.Load()
	if err != nil {
		return nil, &ipgw.Error{Code: ipgw.CodeConfig}
	}
	m.cfg = cfg
	m.request.Profile = o.Profile
	if o.Profile == "" {
		m.request.Profile = cfg.DefaultProfile
	} else if _, ok := cfg.Profiles[o.Profile]; !ok {
		return nil, &ipgw.Error{Code: ipgw.CodeConfig}
	}
	if o.BindIP != "" {
		ip, err := netip.ParseAddr(o.BindIP)
		if err != nil || !ip.Is4() || ip.IsUnspecified() || ip.IsMulticast() {
			return nil, &ipgw.Error{Code: ipgw.CodeInvalidArgument}
		}
		m.request.BindIP = ip.String()
		m.request.BindPolicy = app.BindExplicitIP
	}
	return m, nil
}

func Run(ctx context.Context, opts cli.TUIOptions) error {
	root, stop := context.WithCancel(ctx)
	defer stop()
	m, err := newModel(root, opts)
	if err != nil {
		return err
	}
	p := tea.NewProgram(m, tea.WithInput(opts.Input), tea.WithOutput(opts.Output), tea.WithContext(root), tea.WithoutSignalHandler())
	m.post = p.Send
	_, err = p.Run()
	stop()
	m.cleanup()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if m.interrupted {
		return context.Canceled
	}
	if err != nil {
		return &ipgw.Error{Code: ipgw.CodeInternal}
	}
	return nil
}
func (m *model) cleanup() {
	m.stop()
	m.leaveDevices()
	m.workers.Wait()
}

func (m *model) stop() {
	m.quitting = true
	m.abort()
	if m.cancelJob != nil {
		m.cancelJob()
	}
}

func (m *model) start(label string, run job) {
	if m.cancel != nil || m.popup != nil {
		m.abort()
	} else {
		m.serial++
	}
	m.busy = label
	ctx, cancel := context.WithCancel(m.root)
	m.cancel = cancel
	epoch, post := m.serial, m.post
	m.workers.Go(func() {
		defer cancel()
		value := run(ctx, func(v any) {
			if ctx.Err() == nil {
				post(delivery{epoch, false, v})
			}
		})
		post(delivery{epoch, true, value})
	})
}
func (m *model) abort() {
	m.serial++
	m.cancelling = false
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.busy = ""
	m.exclusive = false
	m.qr = nil
	m.dismiss()
}
func (m *model) dismiss() {
	if m.popup != nil {
		clear(m.popup.value)
		m.popup = nil
	}
	m.scroll = 0
}
func (m *model) feedback(text string, bad bool) { m.notice = text; m.problem = bad }
func (m *model) fail(err error) {
	switch {
	case errors.Is(err, context.Canceled):
		m.feedback("Cancelled. Refresh to check current state.", true)
	case ipgw.IsCode(err, ipgw.CodeConfig):
		m.feedback("Check profile, credentials or local route.", true)
	case ipgw.IsCode(err, ipgw.CodeAuthentication):
		m.feedback("Sign-in failed. Check method and credentials.", true)
	case ipgw.IsCode(err, ipgw.CodeSessionConflict):
		m.feedback("Session changed. Refresh and confirm again.", true)
	case ipgw.IsCode(err, ipgw.CodeInteractionRequired):
		m.feedback("Verification required. Use the official portal.", true)
	case ipgw.IsCode(err, ipgw.CodeProtocolChanged):
		m.feedback("Unexpected response. Check client version.", true)
	case ipgw.IsCode(err, ipgw.CodeNetwork), errors.Is(err, context.DeadlineExceeded):
		m.feedback("Network error. Check route or run Doctor.", true)
	default:
		m.feedback("Operation failed. Check settings and retry.", true)
	}
}
func tick() tea.Cmd            { return tea.Tick(time.Second, func(t time.Time) tea.Msg { return clockMsg(t) }) }
func (m *model) Init() tea.Cmd { m.refresh(); return tick() }
func (m *model) View() tea.View {
	if m.qr != nil {
		return view(m.qr.render(m.width, m.height, m.now, m.blocks))
	}
	return view(m.layout())
}
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.quitting {
		return m, tea.Quit
	}
	switch ev := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = ev.Width, ev.Height
		m.scroll = 0
	case tea.PasteMsg:
		if m.popup != nil && m.popup.input {
			m.typeValue(ev.Content)
		}
	case tea.KeyPressMsg:
		return m, m.key(ev)
	case clockMsg:
		m.now = time.Time(ev)
		if m.qr != nil && m.qr.expired(m.now) {
			m.cancelAction()
			m.feedback("Code expired. Start again.", true)
		}
		if m.current == home && m.popup == nil && m.cancel == nil && !m.paused && !m.now.Before(m.next) {
			m.refresh()
		}
		return m, tick()
	case delivery:
		if ev.id != m.serial {
			return m, nil
		}
		if m.cancelling {
			if ev.final {
				m.abort()
				if m.current == devices {
					m.leaveDevices()
				}
				m.stale = true
				m.fail(context.Canceled)
			}
			return m, nil
		}
		if ev.final {
			m.cancel = nil
			m.busy = ""
			if m.exclusive {
				m.dismiss()
			}
			m.exclusive = false
			m.qr = nil
		}
		m.receive(ev.value)
	case keepMsg:
		m.updateTask(ev)
	}
	return m, nil
}
func (m *model) cancelAction() {
	if m.exclusive && m.cancel != nil {
		m.cancelling = true
		m.cancel()
		m.dismiss()
		m.qr = nil
		m.busy = "Cancelling"
	} else {
		m.abort()
	}
}
func (m *model) key(k tea.KeyPressMsg) tea.Cmd {
	key := strings.ToLower(k.String())
	if key == "ctrl+c" {
		m.interrupted = true
		m.stop()
		return tea.Quit
	}
	if m.qr != nil {
		switch key {
		case "b":
			m.blocks = !m.blocks
		case "esc":
			m.cancelAction()
		}
		return nil
	}
	if m.width < 40 || m.height < 12 {
		if key == "esc" {
			m.cancelAction()
		}
		if key == "q" && m.popup == nil && !m.task.active {
			m.stop()
			return tea.Quit
		}
		return nil
	}
	if m.popup != nil {
		return m.panelKey(k, key)
	}
	if key == "esc" {
		if m.cancel != nil {
			m.cancelAction()
		} else if m.current != home {
			m.change(home)
		} else {
			m.feedback("", false)
		}
		return nil
	}
	if m.exclusive {
		return nil
	}
	if key == "q" {
		if !m.task.active {
			m.stop()
			return tea.Quit
		}
		m.confirm("QUIT", []string{"Stop this keepalive job and exit?", "You will stay signed in."}, m.stop)
		return nil
	}
	if m.navigate(key) {
		return nil
	}
	if next, ok := m.destination(key); ok {
		m.change(next)
		return nil
	}
	if key == "?" {
		m.popup = &panel{title: "HELP", lines: []string{
			"[1-6] Open page    [Left/Right] Change page", "[Up/Down] Select   [Enter] Choose", "[PgUp/PgDn] Scroll [Esc] Back or cancel", "[R] Refresh        [H] Privacy", "[G] Graph mode     [V] Single column", "[Q] Quit           [Ctrl-C] Interrupt", "",
			"Home      L login, D logout, Space pause", "Accounts  Enter select, I details", "Devices   Enter open/details, D disconnect", "Network   S scan all, P probe, I details", "Doctor    R local, P gateway probe", "Keepalive Enter start, I interval, S stop", "",
			"Gateway query (ms) / last 15 minutes", "x failed, blank not sampled. Not a ping.", "Visibility affects this session only.",
		}}
		m.scroll = 0
		return nil
	}
	if key == "r" {
		if m.cancel == nil {
			m.refresh()
		}
		return nil
	}
	if m.count() > 0 && !m.focusVisible() {
		m.scroll = 0
		return nil
	}
	m.scroll = 0
	m.action(key)
	return nil
}

func (m *model) change(p page) {
	if p == m.current {
		return
	}
	m.abort()
	m.leaveDevices()
	m.current = p
	m.cursor = 0
	m.feedback("", false)
	if p == home && !m.paused || p == network || p == doctor {
		m.refresh()
	}
}
func (m *model) typeValue(text string) {
	p := m.popup
	if len(p.value)+len(text) > 16384 || strings.IndexFunc(text, unicode.IsControl) >= 0 {
		return
	}
	p.value = append(p.value, []rune(text)...)
}
func (m *model) panelKey(k tea.KeyPressMsg, key string) tea.Cmd {
	p := m.popup
	switch key {
	case "esc":
		if m.exclusive {
			m.cancelAction()
		} else {
			m.dismiss()
		}
	case "enter":
		if !m.focusVisible() {
			m.scroll = 0
			return nil
		}
		if p.input {
			if len(p.value) == 0 {
				return nil
			}
			text := string(p.value)
			m.dismiss()
			p.submit(text)
		} else if p.choose != nil {
			m.dismiss()
			p.choose(p.selected)
			if m.quitting {
				return tea.Quit
			}
		} else {
			m.dismiss()
		}
	case "backspace":
		if len(p.value) > 0 {
			n := len(p.value) - 1
			p.value[n] = 0
			p.value = p.value[:n]
		}
	case "up", "down", "pgup", "pgdown":
		if len(p.choices) > 0 && (key == "up" || key == "down") {
			if !m.focusVisible() {
				m.shift(1, true)
				return nil
			}
			step := 1
			if key == "up" {
				step = -1
			}
			p.selected = (p.selected + step + len(p.choices)) % len(p.choices)
			m.scroll = 0
		} else {
			m.navigate(key)
		}
	default:
		if p.input {
			m.typeValue(k.Text)
		} else if key == "h" {
			m.dismiss()
			m.privacy = !m.privacy
		}
	}
	return nil
}
func (m *model) confirm(title string, lines []string, yes func()) {
	m.scroll = 1
	m.popup = &panel{title: title, lines: lines, choices: []string{"Cancel", "Confirm"}, choose: func(i int) {
		if i == 1 {
			yes()
		}
	}}
}
