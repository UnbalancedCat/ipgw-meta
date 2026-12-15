package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

func (s *screen) overview() []string {
	user, state, observed := "--", "Waiting", "--"
	traffic, elapsed, balance := "--", "--", "--"
	if st := s.status; st != nil {
		observed = st.ObservedAt.Local().Format("15:04:05")
		if st.Session == ipgw.SessionOnline {
			state = s.paint(green, "ONLINE")
			user = s.field(st.Username)
			if target := s.profile().Username; target != "" && target != st.Username {
				state = s.paint(amber, "ONLINE / Different account")
			}
		} else {
			state = s.paint(amber, "OFFLINE")
		}
		if info := st.Summary; info != nil {
			traffic = formatBytes(info.TrafficBytes)
			elapsed = fmt.Sprintf("%dh %02dm", info.DurationSeconds/3600, info.DurationSeconds/60%60)
			if money := info.Balance; money != nil {
				balance = fmt.Sprintf("%.2f %s", float64(money.MinorUnits)/100, clean(money.Currency))
			}
		}
	}
	if s.stale {
		state = s.paint(red, "Unavailable / stale")
	}
	ka := "Stopped"
	if s.task.active {
		ka = s.paint(teal, s.task.state+" / "+s.field(s.task.name))
	}
	session := []string{
		s.paint(cyan, "SESSION"),
		"  Target      " + s.target(),
		"  Online      " + user,
		"  Status      " + state,
		"  Route       " + s.route(),
		"  Keepalive   " + ka,
		"  Observed    " + observed,
	}
	usage := []string{
		s.paint(cyan, "USAGE"),
		"  Traffic     " + traffic,
		"  Duration    " + elapsed,
		"  Balance     " + balance,
	}
	// Avoid padding after variable-width values. Only compose the two columns
	// when the left cells are ASCII and leave enough space for the right column.
	split := s.wide()
	for _, line := range session {
		plain := ansi.Strip(line)
		if len(plain) > s.width/2-3 || ansi.StringWidth(plain) != len(plain) {
			split = false
		}
	}
	lines := session
	if split {
		for i, line := range usage {
			lines[i] += strings.Repeat(" ", s.width/2-ansi.StringWidth(lines[i])) + line
		}
	} else {
		lines = append(lines, usage...)
	}
	lines = append(lines, "")
	return append(lines, s.graph()...)
}

func formatBytes(n int64) string {
	value := float64(n)
	for _, unit := range []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"} {
		if value < 1024 {
			return fmt.Sprintf("%.2f %s", value, unit)
		}
		value /= 1024
	}
	return "--"
}
func (s *screen) body() ([]string, int, string) {
	// Labels and fixed numeric columns precede any potentially wide local data.
	lines := []string{s.paint(cyan, strings.ToUpper(pages[s.current]))}
	hints := ""
	focus := 0
	item := func(index int, prefix, tail string) {
		marker := "  "
		if index == s.cursor {
			focus = len(lines)
			marker = s.paint(cyan, "> ")
		}
		line := marker + prefix
		if tail != "" {
			if !s.compact() && ansi.StringWidth(line)+2+ansi.StringWidth(tail) <= s.width-2 {
				line += "  " + tail
			} else {
				line += "\n    " + tail
			}
		}
		for _, part := range strings.Split(line, "\n") {
			lines = append(lines, ansi.Truncate(part, s.width-2, "..."))
		}
		if index == s.cursor && len(lines) > focus+1 {
			focus = len(lines) - 1
		}
	}
	switch s.current {
	case home:
		lines = s.overview()
		hints = "[L] Login   [D] Logout   [R] Refresh   [Space] Pause"
	case accounts:
		lines = append(lines, "Target  "+s.target(), "")
		for i, name := range s.names() {
			p := s.cfg.Profiles[name]
			flags := ""
			if name == s.cfg.DefaultProfile {
				flags += " [default]"
			}
			if name == s.request.Profile {
				flags += " [selected]"
			}
			bind := "default"
			if p.Network.BindIP != "" {
				bind = s.field(p.Network.BindIP)
			}
			item(i, fmt.Sprintf("%02d  %-8s %s%s", i+1, p.Credential.Provider, s.field(name), flags), s.field(p.Username)+" / "+bind)
		}
		item(len(s.cfg.Profiles), "Temporary account", "")
		hints = "[Enter] Select   [I] Details   [R] Reload"
	case devices:
		lines = append(lines, "Account  "+s.target())
		if !s.authenticated {
			lines = append(lines, "", "Open self-service with a password.", "Gateway Key cannot access devices.")
			hints = "[Enter] Authenticate"
		} else {
			if len(s.sessions) == 0 {
				lines = append(lines, "No active devices.")
			}
			for i, d := range s.sessions {
				item(i, fmt.Sprintf("%02d  %-15s  %s", i+1, s.field(d.IP.String()), d.StartedAt.Local().Format("01-02 15:04")), s.field(d.Location))
			}
			hints = "[Enter] Details   [D] Disconnect   [R] Refresh"
		}
	case network:
		lines = append(lines, "Route  "+s.route(), "")
		item(0, "Follow profile", "")
		item(1, "Default route", "")
		for i, iface := range s.interfaces {
			addr := iface.IP.String()
			item(i+2, fmt.Sprintf("%-15s  %-10s", s.field(addr), s.results[addr]), s.field(iface.Name))
		}
		hints = "[Enter] Use   [S] Scan all   [P] Probe IP   [R] List   [I] Info"
	case doctor:
		lines = append(lines, "Local checks / anonymous gateway probe", "")
		for _, c := range s.checks {
			color := green
			if c.status == "warn" {
				color = amber
			} else if c.status == "fail" {
				color = red
			}
			lines = append(lines, s.paint(color, fmt.Sprintf("  %-6s", strings.ToUpper(c.status)))+c.id)
			if c.advice != "" {
				lines = append(lines, strings.Split(ansi.Wrap("         "+c.advice, s.width-3, ""), "\n")...)
			}
		}
		hints = "[R] Local checks   [P] Probe gateway"
	case keep:
		t := s.task
		lines = append(lines, "One foreground job / this TUI only", "")
		if t.active {
			lines = append(lines, "  Profile     "+s.field(t.name), "  Route       "+s.field(t.route), "  Method      "+t.method)
			hints = "[S] Stop"
		} else {
			lines = append(lines, "  Target      "+s.target(), "  Route       "+s.route())
			p := s.profile().Credential.Provider
			if p != config.ProviderEnv && p != config.ProviderFile {
				lines = append(lines, "Requires an env or file profile.")
			}
			hints = "[Enter] Start   [I] Set interval"
		}
		lines = append(lines, fmt.Sprintf("  Interval    %d s", t.interval), "  State       "+s.paint(teal, t.state))
		if !t.changed.IsZero() {
			lines = append(lines, "  Changed     "+t.changed.Local().Format("15:04:05"))
		}
	}
	return lines, focus, hints
}
