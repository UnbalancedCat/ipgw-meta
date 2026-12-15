// Package tui implements the interactive, human-only terminal console.
package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/cli"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

type page int

const (
	home page = iota
	accounts
	devices
	network
	doctor
	keep
)

var pages = [...]string{"Home", "Accounts", "Devices", "Network", "Doctor", "Keepalive"}

const (
	cyan  = "39"
	teal  = "43"
	green = "42"
	red   = "203"
	amber = "215"
	gray  = "245"
)

type check struct{ id, status, advice string }
type taskView struct {
	active                     bool
	name, route, method, state string
	changed                    time.Time
	interval                   int
}
type panel struct {
	title    string
	lines    []string
	choices  []string
	selected int
	input    bool
	hidden   bool
	value    []rune
	choose   func(int)
	submit   func(string)
}
type screen struct {
	width, height                  int
	version                        string
	current                        page
	cursor, scroll                 int
	color, single, privacy, paused bool
	plot                           int
	now                            time.Time
	cfg                            config.Config
	request                        app.RequestOptions
	temporary                      string
	status                         *ipgw.Status
	stale                          bool
	samples                        history
	interfaces                     []ipgw.Interface
	results                        map[string]string
	sessions                       []ipgw.OnlineSession
	authenticated                  bool
	checks                         []check
	task                           taskView
	busy, notice                   string
	problem                        bool
	popup                          *panel
}

// External values are data, never terminal instructions (including bidi
// overrides and line breaks). Apply styles only after sanitizing them.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) && r != '\u200d' {
			return ' '
		}
		return r
	}, s)
}
func (s *screen) paint(color, text string) string {
	if !s.color || text == "" {
		return text
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(text)
}
func (s *screen) compact() bool { return s.single || s.width < 80 || s.height < 24 }
func (s *screen) wide() bool    { return !s.single && s.width >= 100 && s.height >= 32 }
func (s *screen) field(value string) string {
	if value == "" {
		return "--"
	}
	if s.privacy {
		return "****"
	}
	return clean(value)
}
func (s *screen) profile() config.Profile {
	if s.temporary != "" {
		return config.Profile{Username: s.temporary}
	}
	return s.cfg.Profiles[s.request.Profile]
}
func (s *screen) target() string {
	if s.temporary != "" {
		return "Temporary / " + s.field(s.temporary)
	}
	if s.request.Profile == "" {
		return "Choose in Accounts"
	}
	return s.field(s.request.Profile) + " / " + s.field(s.profile().Username)
}
func (s *screen) route() string {
	switch s.request.BindPolicy {
	case app.BindExplicitIP:
		return s.field(s.request.BindIP)
	case app.BindDefaultRoute:
		return "Default route"
	}
	if bind := s.profile().Network.BindIP; bind != "" {
		return "Profile / " + s.field(bind)
	}
	return "Follow profile / Default"
}
func (s *screen) names() []string {
	names := make([]string, 0, len(s.cfg.Profiles))
	for name := range s.cfg.Profiles {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
func (s *screen) count() int {
	switch s.current {
	case accounts:
		return len(s.cfg.Profiles) + 1
	case network:
		return len(s.interfaces) + 2
	case devices:
		return len(s.sessions)
	}
	return 0
}
func (s *screen) move(delta int) {
	s.cursor = max(0, min(s.cursor+delta, s.count()-1))
	s.scroll = 0
}
func (s *screen) navigate(key string) bool {
	switch key {
	case "v":
		s.single = !s.single
		s.scroll = 0
	case "h":
		s.privacy = !s.privacy
	case "g":
		s.plot = (s.plot + 1) % 3
	case "up", "down":
		by := 1
		if key == "up" {
			by = -1
		}
		if s.count() > 0 && s.popup == nil {
			s.move(by)
		} else {
			s.shift(by, false)
		}
	case "pgup":
		s.shift(-1, true)
	case "pgdown":
		s.shift(1, true)
	default:
		return false
	}
	return true
}
func (s *screen) destination(key string) (page, bool) {
	switch key {
	case "1", "2", "3", "4", "5", "6":
		return page(key[0] - '1'), true
	case "left":
		return (s.current + page(len(pages)) - 1) % page(len(pages)), true
	case "right":
		return (s.current + 1) % page(len(pages)), true
	}
	return s.current, false
}
func (s *screen) tabs() string {
	if s.width < 70 || s.single {
		return fmt.Sprintf("[%d %s]  < >  1-6", s.current+1, pages[s.current])
	}
	names := make([]string, len(pages))
	for i, name := range pages {
		label := fmt.Sprintf("%d %s", i+1, name)
		if page(i) == s.current {
			label = s.paint(cyan, "["+label+"]")
		}
		names[i] = label
	}
	return strings.Join(names, "  ")
}

func (s *screen) keyHints(line string) string {
	if !s.color {
		return line
	}
	var b strings.Builder
	for {
		prefix, rest, ok := strings.Cut(line, "[")
		b.WriteString(prefix)
		if !ok {
			break
		}
		key, tail, ok := strings.Cut(rest, "]")
		if !ok {
			b.WriteString("[" + rest)
			break
		}
		b.WriteString(s.paint(cyan, "["+key+"]"))
		line = tail
	}
	return b.String()
}

// scroll == 0 follows the selection. Manual positions are one-based so
// scrolling back to the very first row never snaps to the last choice.
type viewport struct {
	head, body, footer           []string
	focus, start, end, available int
}

func (s *screen) shift(delta int, byPage bool) {
	v := s.viewport()
	if byPage {
		delta *= max(1, v.available-1)
	}
	s.scroll = 1 + max(0, min(v.start+delta, len(v.body)-v.available))
}
func (s *screen) focusVisible() bool {
	if s.scroll == 0 {
		return true
	}
	v := s.viewport()
	return v.focus >= v.start && v.focus < v.end
}
func (s *screen) viewport() viewport {
	head := []string{}
	if s.wide() && s.current == home && s.popup == nil {
		for i, line := range cli.ASCIIWordmark(s.color) {
			if i == 1 {
				line += "     " + clean(s.version)
			}
			if i == 3 {
				if s.paused {
					line += "     " + s.paint(amber, "PAUSED")
				} else {
					line += "     AUTO 30s"
				}
			}
			head = append(head, line)
		}
	} else {
		title := s.paint(cyan, "IPGW Meta") + "  " + clean(s.version)
		if s.current == home {
			if s.paused {
				title += "    PAUSED"
			} else {
				title += "    AUTO 30s"
			}
		}
		head = append(head, title)
	}
	head = append(head, s.tabs(), "")
	var body []string
	var focus int
	var actions string
	if s.popup != nil {
		body, focus, actions = s.dialog()
	} else {
		body, focus, actions = s.body()
	}
	footer := []string{}
	if s.busy != "" && s.popup == nil {
		footer = append(footer, s.paint(amber, s.busy+"...   [Esc] Cancel"))
	}
	if s.notice != "" {
		c := green
		if s.problem {
			c = amber
		}
		footer = append(footer, s.paint(c, s.notice))
	}
	if s.popup == nil {
		if s.compact() {
			footer = append(footer, s.keyHints("[?] Help   [V] Layout   [Q] Quit"))
		} else {
			footer = append(footer, s.keyHints("[H] Privacy   [V] Layout   [G] Graph   [?] Help   [Q] Quit"))
		}
	}
	if actions != "" {
		hints := strings.Split(ansi.Wrap(s.keyHints(actions), s.width-2, ""), "\n")
		footer = append(hints, footer...)
	}
	available := max(1, s.height-len(head)-len(footer))
	start := max(0, focus-available+1)
	if s.scroll > 0 {
		start = min(max(0, len(body)-available), s.scroll-1)
	}
	end := min(len(body), start+available)
	return viewport{head, body, footer, focus, start, end, available}
}
func (s *screen) layout() string {
	if s.width < 40 || s.height < 12 {
		return ansi.Truncate("Resize to 40x12 | Ctrl-C Quit", max(0, s.width-1), "")
	}
	v := s.viewport()
	lines := append(v.head, v.body[v.start:v.end]...)
	for len(lines) < s.height-len(v.footer) {
		lines = append(lines, "")
	}
	if v.end < len(v.body) || v.start > 0 {
		lines[len(v.head)-1] = s.paint(gray, "[PgUp/PgDn] Scroll")
	}
	lines = append(lines, v.footer...)
	for i, line := range lines {
		lines[i] = " " + ansi.Truncate(line, s.width-2, "...")
	}
	return strings.Join(lines[:min(len(lines), s.height)], "\n")
}
func (s *screen) dialog() ([]string, int, string) {
	p := s.popup
	body := []string{s.paint(cyan, p.title)}
	for _, line := range p.lines {
		body = append(body, strings.Split(ansi.Wrap(line, s.width-3, ""), "\n")...)
	}
	focus := 0
	if p.input {
		text := ""
		if p.hidden {
			text = strings.Repeat("*", min(len(p.value), s.width-8))
		} else {
			text = clean(string(p.value))
		}
		body = append(body, "> "+ansi.TruncateLeft(text, max(0, ansi.StringWidth(text)-(s.width-7)), "")+"_")
		focus = len(body) - 1
	}
	for i, c := range p.choices {
		if p.selected == i {
			focus = len(body)
			body = append(body, s.paint(cyan, "> "+c))
		} else {
			body = append(body, "  "+c)
		}
	}
	hints := "[Enter] Select   [Esc] Back"
	if len(p.choices) == 0 && !p.input {
		hints = "[Up/Down] Scroll   [Esc] Back"
	}
	return body, focus, hints
}

func view(content string) tea.View {
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}
