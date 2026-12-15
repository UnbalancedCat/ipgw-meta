package tui

import (
	"context"
	"sync"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
)

// A session belongs to one visit. Close waits for the worker, never for a
// terminal event, and cannot race a pending self-service request.
type devicePage struct {
	mu      sync.Mutex
	session app.DashboardSession
	closed  bool
}
type deviceResult struct {
	records      []ipgw.OnlineSession
	err          error
	disconnected bool
}

func (m *model) leaveDevices() {
	page := m.dashboard
	m.dashboard = nil
	m.sessions = nil
	m.authenticated = false
	if page != nil {
		m.workers.Go(func() {
			page.mu.Lock()
			defer page.mu.Unlock()
			page.closed = true
			if page.session != nil {
				_ = page.session.Close()
				page.session = nil
			}
		})
	}
}
func (m *model) openDevices(a signIn) {
	m.leaveDevices()
	page := new(devicePage)
	m.dashboard = page
	t := m.authTarget()
	m.start("Opening devices", func(ctx context.Context, send emit) any {
		page.mu.Lock()
		defer page.mu.Unlock()
		if page.closed {
			return context.Canceled
		}
		if err := m.checkTarget(ctx, t); err != nil {
			return deviceResult{err: err}
		}
		session, err := m.gateway.OpenDashboard(ctx, app.DashboardOptions{
			RequestOptions: t.request, ExpectedUsername: t.profile.Username, Method: ipgw.AuthMethodPassword,
			Credentials: m.credentials(t, a, send),
		})
		if err != nil {
			return deviceResult{err: err}
		}
		page.session = session
		records, err := session.ListSessions(ctx)
		return deviceResult{records: records, err: err}
	})
	m.exclusive = true
}

func (m *model) listDevices(selected *ipgw.OnlineSession) {
	page := m.dashboard
	if page == nil {
		return
	}
	t := m.authTarget()
	label := "Refreshing devices"
	if selected != nil {
		label = "Verifying device"
	}
	m.start(label, func(ctx context.Context, _ emit) any {
		page.mu.Lock()
		defer page.mu.Unlock()
		if page.closed || page.session == nil {
			return context.Canceled
		}
		if err := m.checkTarget(ctx, t); err != nil {
			return deviceResult{err: err}
		}
		if selected != nil {
			if err := app.DisconnectDevice(ctx, page.session, *selected); err != nil {
				return deviceResult{err: err}
			}
		}
		records, err := app.RefreshSessions(ctx, page.session)
		return deviceResult{records, err, selected != nil}
	})
	m.exclusive = selected != nil
}
func (m *model) deviceResult(result deviceResult) {
	if result.err != nil {
		m.leaveDevices()
		m.fail(result.err)
		if result.disconnected {
			m.feedback("Disconnected. Sign in again to refresh.", true)
		}
		return
	}
	m.authenticated = true
	m.sessions = result.records
	m.cursor = 0
	if result.disconnected {
		m.feedback("Disconnected.", false)
	}
}
func (m *model) deviceKey(key string) {
	if !m.authenticated {
		if key != "enter" {
			return
		}
		if m.profile().Username == "" {
			m.change(accounts)
			m.feedback("Choose the account first.", true)
			return
		}
		m.source(ipgw.AuthMethodPassword, m.openDevices)
		return
	}
	if m.cursor >= len(m.sessions) {
		return
	}
	d := m.sessions[m.cursor]
	lines := []string{m.target(), "IP       " + m.field(d.IP.String()), "Started  " + d.StartedAt.Local().Format("2006-01-02 15:04:05"), m.field(d.Location)}
	switch key {
	case "enter":
		m.popup = &panel{title: "DEVICE", lines: lines}
	case "d":
		m.confirm("DISCONNECT DEVICE?", append(lines, "Disconnecting may interrupt SSH.", "下线该设备可能中断 SSH 连接。"), func() { m.listDevices(&d) })
	}
}
