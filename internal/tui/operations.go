package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/diagnostics"
)

type observation struct {
	status   ipgw.Status
	at       time.Time
	duration time.Duration
	err      error
}
type routeError struct{}
type scanned struct{}
type localList []ipgw.Interface

// Resolve inheritance before dispatch so a new default account or changed
// profile cannot silently redirect an action halfway through a dialog.
func (m *model) pinned() app.RequestOptions {
	r := m.request
	if r.BindPolicy == app.BindInherit {
		r.BindPolicy = app.BindDefaultRoute
		if ip := m.profile().Network.BindIP; ip != "" {
			r.BindPolicy = app.BindExplicitIP
			r.BindIP = ip
		}
	}
	return r
}
func (m *model) validRoute(ctx context.Context, r app.RequestOptions) bool {
	if r.BindPolicy != app.BindExplicitIP {
		return true
	}
	ifaces, err := m.gateway.ListInterfaces(ctx)
	return err == nil && slices.ContainsFunc(ifaces, func(i ipgw.Interface) bool { return i.IP.String() == r.BindIP })
}
func (m *model) refresh() {
	if m.cancel != nil {
		return
	}
	switch m.current {
	case home:
		r := m.pinned()
		m.next = time.Now().Add(refreshPeriod)
		m.start("Checking gateway", func(ctx context.Context, _ emit) any {
			if !m.validRoute(ctx, r) {
				return routeError{}
			}
			start := time.Now()
			st, err := m.gateway.Status(ctx, r)
			now := time.Now()
			return observation{st, now, now.Sub(start), err}
		})
	case accounts:
		m.start("Loading profiles", func(ctx context.Context, _ emit) any {
			cfg, _, err := m.store.Load()
			if err != nil {
				return &ipgw.Error{Code: ipgw.CodeConfig}
			}
			return cfg
		})
	case devices:
		if m.authenticated {
			m.listDevices(nil)
		}
	case network:
		m.start("Listing interfaces", func(ctx context.Context, _ emit) any {
			ifaces, err := m.gateway.ListInterfaces(ctx)
			if err != nil {
				return err
			}
			return localList(ifaces)
		})
	case doctor:
		m.diagnose(false)
	}
}

func (m *model) receive(value any) {
	switch v := value.(type) {
	case observation:
		m.now = v.at
		m.observe(v)
		if v.err != nil {
			m.fail(v.err)
		} else {
			m.feedback("", false)
		}
	case routeError:
		m.stale = true
		m.feedback("Route unavailable. Re-select in Network.", true)
	case config.Config:
		m.cfg = v
		if m.request.Profile != "" {
			if _, ok := v.Profiles[m.request.Profile]; !ok {
				m.request.Profile = ""
			}
		}
		m.cursor = 0
		m.clearHistory()
		m.feedback("Profiles reloaded.", false)
	case localList:
		m.interfaces = v
		m.cursor = 0
		m.results = nil
		m.feedback("", false)
	case diagnostics.ScanResult:
		state := strings.ToUpper(string(v.Status.Session))
		if v.Err != nil {
			state = "ERROR"
		}
		m.results[v.Interface.IP.String()] = state
		if !slices.ContainsFunc(m.interfaces, func(i ipgw.Interface) bool { return i.IP == v.Interface.IP }) {
			m.interfaces = append(m.interfaces, v.Interface)
		}
	case scanned:
		m.feedback("Scan completed.", false)
	case diagnostics.Report:
		m.checks = nil
		for _, c := range v.Checks {
			m.checks = append(m.checks, describeCheck(c))
		}
	case error:
		m.fail(v)
	default:
		m.authResult(value)
	}
}
func (m *model) observe(v observation) {
	if v.err == nil {
		old := m.status
		if old != nil &&
			(old.Username != v.status.Username || old.OnlineIP != v.status.OnlineIP) {
			m.samples = history{}
		}
		m.status = &v.status
	}
	m.stale = v.err != nil
	m.samples.add(v.at, v.duration, v.err == nil)
}
func (m *model) clearHistory() {
	m.samples = history{}
	m.status = nil
	m.stale = false
	m.results = nil
	m.checks = nil
}
func (m *model) selectTarget(name, temp string) {
	m.request.Profile = name
	m.temporary = temp
	m.clearHistory()
	m.change(home)
}
func (m *model) accountKey(key string) {
	names := m.names()
	if m.cursor >= len(names) {
		if key == "enter" {
			m.popup = &panel{title: "TEMPORARY ACCOUNT", lines: []string{"Username (not saved)"}, input: true, hidden: m.privacy, submit: func(value string) {
				value = strings.TrimSpace(value)
				if value == "" || clean(value) != value {
					m.feedback("Invalid username.", true)
					return
				}
				m.selectTarget("", value)
			}}
		}
		return
	}
	name := names[m.cursor]
	if key == "enter" {
		m.selectTarget(name, "")
	}
	if key == "i" {
		p := m.cfg.Profiles[name]
		m.popup = &panel{title: "PROFILE", lines: []string{m.field(name), m.field(p.Username), "Provider  " + string(p.Credential.Provider), "Bound IP  " + m.field(p.Network.BindIP)}}
	}
}
func (m *model) networkKey(key string) {
	r := m.request
	var iface ipgw.Interface
	if m.cursor >= 2 && m.cursor < len(m.interfaces)+2 {
		iface = m.interfaces[m.cursor-2]
	}
	switch key {
	case "enter":
		r.BindIP = ""
		switch m.cursor {
		case 0:
			r.BindPolicy = app.BindInherit
		case 1:
			r.BindPolicy = app.BindDefaultRoute
		default:
			if !iface.IP.IsValid() {
				return
			}
			r.BindIP = iface.IP.String()
			r.BindPolicy = app.BindExplicitIP
		}
		m.request = r
		m.clearHistory()
		m.change(home)
	case "i":
		if iface.IP.IsValid() {
			m.popup = &panel{title: "INTERFACE", lines: []string{fmt.Sprintf("Index %d", iface.Index), m.field(iface.IP.String()), m.field(iface.Name)}}
		}
	case "s", "p":
		opts := diagnostics.ScanOptions{Request: r, Scope: "all"}
		if key == "p" {
			if !iface.IP.IsValid() {
				m.feedback("Choose an IPv4 address first.", true)
				return
			}
			opts.Scope = "bound"
			opts.Request.BindIP = iface.IP.String()
			opts.Request.BindPolicy = app.BindExplicitIP
		}
		m.results = map[string]string{}
		m.start("Scanning", func(ctx context.Context, send emit) any {
			err := diagnostics.Scan(ctx, m.gateway, opts, func(item diagnostics.ScanResult) { send(item) })
			if err != nil {
				return err
			}
			return scanned{}
		})
	}
}

func (m *model) diagnose(probe bool) {
	opts := diagnostics.DoctorOptions{Store: m.store, Version: m.version, Request: m.pinned(), Probe: probe}
	m.checks = nil
	m.start("Checking", func(ctx context.Context, _ emit) any {
		report, err := diagnostics.Doctor(ctx, m.gateway, opts, nil)
		if err != nil && len(report.Checks) == 0 {
			return err
		}
		return report
	})
}

// Doctor never copies a path, raw error or server-provided text into the UI.
func describeCheck(c diagnostics.Check) check {
	entry := check{id: c.ID, status: c.Status}
	if c.ID == "gateway" {
		if c.Status == "pass" {
			entry.advice = "Gateway reachable"
			if c.Session == ipgw.SessionOffline {
				entry.advice += " / offline"
			}
		} else {
			hints := map[string]string{"dns": "Check DNS resolution.", "tcp": "Check routing and firewall.", "tls": "Check time and certificate trust.", "http": "Check gateway HTTP service.", "gateway_parse": "Check gateway protocol compatibility."}
			advice := hints[c.FailureStage]
			if advice == "" {
				advice = "Check the gateway and local network."
			}
			entry.advice = c.FailureStage + " / " + advice
			if c.SuspectedFakeIP {
				entry.advice += " Possible Fake-IP. Check DNS and TUN rules."
			}
		}
	} else if c.Status != "pass" {
		entry.advice = map[string]string{"config": "Check configuration and pending migration.", "profiles": "Check profiles and credential file permissions.", "network": "Check local addresses and selected route."}[c.ID]
	}
	return entry
}

func (m *model) action(key string) {
	if m.cancel != nil {
		if m.current != home || (key != "l" && key != "d" && key != "space" && key != " ") {
			return
		}
		m.abort()
	}
	m.feedback("", false)
	if m.task.active && (m.current == home && (key == "l" || key == "d") || m.current == devices && key == "d") {
		m.feedback("Stop keepalive before changing sessions.", true)
		return
	}
	switch m.current {
	case home:
		switch key {
		case "space", " ":
			m.paused = !m.paused
			if !m.paused {
				m.refresh()
			}
		case "l":
			m.loginMenu()
		case "d":
			m.beforeLogout()
		}
	case accounts:
		m.accountKey(key)
	case network:
		m.networkKey(key)
	case doctor:
		if key == "p" {
			m.diagnose(true)
		}
	case devices:
		m.deviceKey(key)
	case keep:
		m.keepKey(key)
	}
}
