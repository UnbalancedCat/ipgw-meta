package tui

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
)

type localDevices struct {
	app.DashboardSession
	devices          []ipgw.OnlineSession
	closed           atomic.Bool
	refreshes, kicks int
}

func (s *localDevices) Close() error                  { s.closed.Store(true); return nil }
func (s *localDevices) Refresh(context.Context) error { s.refreshes++; return nil }
func (s *localDevices) ListSessions(context.Context) ([]ipgw.OnlineSession, error) {
	return s.devices, nil
}
func (s *localDevices) KickSessions(ctx context.Context, ids []string) (ipgw.SessionKickResult, error) {
	if len(ids) != 1 || ids[0] != s.devices[0].ID {
		return ipgw.SessionKickResult{}, &ipgw.Error{Code: ipgw.CodeInvalidArgument}
	}
	s.kicks++
	s.devices = nil
	return ipgw.SessionKickResult{Succeeded: 1, Items: []ipgw.SessionKickItem{{SessionID: ids[0], Outcome: ipgw.KickOutcomeKicked}}}, nil
}

func TestDevicePageSessionLifecycle(t *testing.T) {
	h := harnessFor(t)
	s := &localDevices{devices: exampleScreen().sessions}
	s.devices[0].ID = "101"
	h.temporary = "selected"
	h.g.open = func(ctx context.Context, o app.DashboardOptions) (app.DashboardSession, error) {
		if o.Method != ipgw.AuthMethodPassword || o.ExpectedUsername != "selected" || o.Credentials == nil {
			return nil, &ipgw.Error{Code: ipgw.CodeInvalidArgument}
		}
		return s, nil
	}
	h.press("3")
	if h.cancel != nil || h.dashboard != nil {
		t.Fatal("device page must not sign in on entry")
	}
	h.press("enter", "enter")
	h.deliver()
	if !h.authenticated || !strings.Contains(h.layout(), "宿舍区") {
		t.Fatal("device list")
	}
	h.press("h", "enter")
	if strings.Contains(h.layout(), "宿舍区") {
		t.Fatal("unmasked location")
	}
	h.press("esc", "h", "r")
	h.deliver()
	if s.refreshes != 1 {
		t.Fatal("did not force refresh")
	}
	h.task.active = true
	h.press("d")
	if h.popup != nil || !h.problem {
		t.Fatal("disconnect allowed during keepalive")
	}
	h.task.active = false
	h.press("d", "enter")
	if s.kicks != 0 {
		t.Fatal("default choice must not disconnect")
	}
	h.press("d", "down", "enter")
	h.deliver()
	if s.kicks != 1 || s.refreshes != 3 || len(h.sessions) != 0 {
		t.Fatal("must refresh both before and after disconnect")
	}
	h.press("2")
	h.workers.Wait()
	if !s.closed.Load() || h.authenticated || h.dashboard != nil {
		t.Fatal("dashboard outlived page")
	}
}
func TestDevicePageCancelDuringSignIn(t *testing.T) {
	h := harnessFor(t)
	session := new(localDevices)
	started := make(chan struct{})
	h.g.open = func(ctx context.Context, o app.DashboardOptions) (app.DashboardSession, error) {
		close(started)
		<-ctx.Done()
		return session, nil
	}
	h.temporary = "selected"
	h.press("3", "enter", "enter")
	<-started
	h.press("esc")
	h.deliver()
	h.workers.Wait()
	if !session.closed.Load() || h.authenticated || h.dashboard != nil {
		t.Fatal("accepted late self-service session")
	}
}
