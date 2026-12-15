package tui

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/keepalive"
)

// A job outlives page changes. Its worker sends events and a single final
// message in order, and only the final message allows another job to start.
type keepMsg struct {
	event keepalive.Event
	final bool
	err   error
}

var (
	errKeepProfile = errors.New("keepalive selection changed")
	errKeepRoute   = errors.New("keepalive route unavailable")
)

func (m *model) keepKey(key string) {
	if m.task.active {
		if key == "s" && m.cancelJob != nil {
			m.task.state = "Stopping"
			m.task.changed = time.Now()
			m.cancelJob()
		}
		return
	}
	switch key {
	case "i":
		m.scroll = 0
		m.popup = &panel{
			title: "KEEPALIVE INTERVAL", input: true,
			lines: []string{fmt.Sprintf("Seconds (15-3600), currently %d", m.task.interval)},
			submit: func(value string) {
				seconds, err := strconv.ParseUint(value, 10, 16)
				if err != nil || seconds < 15 || seconds > 3600 {
					m.feedback("Enter 15 to 3600 seconds.", true)
					return
				}
				m.task.interval = int(seconds)
				m.feedback("Interval updated for this TUI.", false)
			},
		}
	case "enter":
		req, p := m.request, m.profile()
		if req.Profile == "" || m.temporary != "" ||
			(p.Credential.Provider != config.ProviderEnv && p.Credential.Provider != config.ProviderFile) {
			m.feedback("Choose an env or file profile.", true)
			return
		}
		m.scroll = 0
		m.feedback("", false)
		m.popup = &panel{
			title: "START KEEPALIVE",
			lines: []string{
				m.target(), m.route(), fmt.Sprintf("Every %d s / %s", m.task.interval, p.Credential.Provider),
				"Match the method to the stored credential. No account switching.",
			},
			choices: []string{"Start with Gateway Key", "Start with password"},
			choose: func(i int) {
				switch i {
				case 0:
					m.startKeepalive(req, p, ipgw.AuthMethodKey)
				case 1:
					m.startKeepalive(req, p, ipgw.AuthMethodPassword)
				}
			},
		}
	}
}

func (m *model) startKeepalive(req app.RequestOptions, profile config.Profile, method ipgw.AuthMethod) {
	if m.task.active || m.root.Err() != nil {
		return
	}
	bind, err := app.ResolveBindIP(req, profile.Network.BindIP)
	if err != nil {
		m.feedback("Select an available route in Network.", true)
		return
	}
	route := bind
	if route == "" {
		route = "Default route"
	}
	m.task = taskView{
		active: true, name: req.Profile, route: route, method: string(method),
		interval: m.task.interval, changed: time.Now(), state: "Starting",
	}
	ctx, cancel := context.WithCancel(m.root)
	m.cancelJob = cancel
	store, gateway, post := m.store, m.gateway, m.post
	interval := time.Duration(m.task.interval) * time.Second
	m.workers.Go(func() {
		defer cancel()
		target, err := keepalive.ResolveSelected(store, req, profile)
		if err != nil {
			err = errKeepProfile
		} else if bind != "" && ctx.Err() == nil {
			ifaces, listErr := gateway.ListInterfaces(ctx)
			matches := 0
			for _, iface := range ifaces {
				if iface.IP.String() == bind {
					matches++
				}
			}
			if listErr != nil || matches != 1 {
				err = errKeepRoute
			}
		}
		if err == nil {
			err = target.Run(ctx, store, gateway, method, interval, func(e keepalive.Event) {
				if ctx.Err() == nil && e.State != "stopped" {
					post(keepMsg{event: e})
				}
			})
		}
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		post(keepMsg{final: true, err: err})
	})
}

func (m *model) updateTask(ev keepMsg) {
	if !m.task.active {
		return
	}
	if !ev.final {
		if m.task.state == "Stopping" {
			return
		}
		switch ev.event.State {
		case "starting":
			m.task.state = "Checking"
		case "online":
			m.task.state = "Online"
		case "reconnected":
			m.task.state = "Reconnected"
		case "backoff":
			m.task.state = fmt.Sprintf("Backoff %s", ev.event.RetryAfter)
		default:
			return
		}
		m.task.changed = time.Now()
		return
	}
	m.cancelJob = nil
	m.task.active = false
	m.task.changed = time.Now()
	m.task.state = "Stopped"
	switch {
	case ev.err == nil || errors.Is(ev.err, context.Canceled):
		m.feedback("Stopped. No logout requested.", false)
	case errors.Is(ev.err, keepalive.ErrBusy):
		m.task.state = "Route busy"
		m.feedback("Stop the other keepalive and retry.", true)
	case errors.Is(ev.err, errKeepRoute):
		m.task.state = "Route unavailable"
		m.feedback("Select an available route in Network.", true)
	case errors.Is(ev.err, errKeepProfile):
		m.task.state = "Profile unavailable"
		m.feedback("Reload and select a profile in Accounts.", true)
	case ipgw.IsCode(ev.err, ipgw.CodeSessionConflict):
		m.task.state = "Account conflict"
		m.feedback("Other account online. No switch.", true)
	default:
		m.task.state = "Failed"
		m.fail(ev.err)
	}
}
