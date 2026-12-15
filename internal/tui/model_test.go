package tui

import (
	"context"
	"errors"
	"net/netip"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/cli"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/sessionguard"
)

// All network methods used by these tests are local callbacks. An unexpected
// method panics instead of reaching a real service.
type consoleGateway struct {
	cli.Gateway
	status func(context.Context, app.RequestOptions) (ipgw.Status, error)
	login  func(context.Context, app.LoginOptions) (ipgw.LoginResult, error)
	logout func(context.Context, app.RequestOptions) (ipgw.LogoutResult, error)
	open   func(context.Context, app.DashboardOptions) (app.DashboardSession, error)
}

func (g *consoleGateway) Status(c context.Context, o app.RequestOptions) (ipgw.Status, error) {
	return g.status(c, o)
}
func (g *consoleGateway) Login(c context.Context, o app.LoginOptions) (ipgw.LoginResult, error) {
	return g.login(c, o)
}
func (g *consoleGateway) Logout(c context.Context, o app.RequestOptions) (ipgw.LogoutResult, error) {
	return g.logout(c, o)
}
func (g *consoleGateway) OpenDashboard(c context.Context, o app.DashboardOptions) (app.DashboardSession, error) {
	return g.open(c, o)
}
func (g *consoleGateway) ListInterfaces(context.Context) ([]ipgw.Interface, error) {
	return exampleScreen().interfaces, nil
}

type harness struct {
	*model
	t      *testing.T
	events chan tea.Msg
	g      *consoleGateway
}

func harnessFor(t *testing.T) *harness {
	t.Helper()
	g := new(consoleGateway)
	o := cli.TUIOptions{Gateway: g, Paths: config.Paths{ConfigFile: filepath.Join(t.TempDir(), "isolated", "profiles.yaml")}}
	m, err := newModel(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	events := make(chan tea.Msg, 32)
	m.post = func(msg tea.Msg) { events <- msg }
	m.width, m.height = 80, 24
	t.Cleanup(m.cleanup)
	return &harness{m, t, events, g}
}
func (h *harness) deliver() {
	h.t.Helper()
	select {
	case e := <-h.events:
		h.Update(e)
	case <-time.After(5 * time.Second):
		h.t.Fatal("missing UI event")
	}
}
func (h *harness) press(keys ...string) {
	h.t.Helper()
	special := map[string]rune{"up": tea.KeyUp, "down": tea.KeyDown, "enter": tea.KeyEnter, "esc": tea.KeyEscape, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown, "space": tea.KeySpace}
	for _, k := range keys {
		code, ok := special[k]
		if !ok {
			code = []rune(k)[0]
		}
		h.Update(tea.KeyPressMsg{Code: code, Text: k})
	}
}

func TestConsoleReadOnly(t *testing.T) {
	h := harnessFor(t)
	var calls atomic.Int32
	h.g.status = func(ctx context.Context, o app.RequestOptions) (ipgw.Status, error) {
		calls.Add(1)
		return ipgw.Status{Network: ipgw.NetworkReachable, Session: ipgw.SessionOffline, ObservedAt: time.Now()}, nil
	}
	h.Init()
	h.deliver()
	if h.status == nil || h.status.Session != ipgw.SessionOffline || calls.Load() != 1 {
		t.Fatal("expected initial observation")
	}
	h.press("space")
	h.Update(clockMsg(h.next.Add(time.Minute)))
	if !h.paused || h.cancel != nil {
		t.Fatal("pause did not suppress automatic check")
	}
	h.press("5")
	h.deliver()
	if len(h.checks) == 0 || calls.Load() != 1 {
		t.Fatal("local doctor contacted gateway")
	}
	h.press("p")
	h.deliver()
	if !strings.Contains(h.layout(), "Gateway reachable / offline") || calls.Load() != 2 {
		t.Fatal("expected one probe")
	}
	h.press("4")
	h.deliver()
	h.press("down", "down", "p")
	h.deliver()
	h.deliver()
	if !strings.Contains(h.layout(), "OFFLINE") || calls.Load() != 3 {
		t.Fatal("selected scan")
	}
	h.press("enter", "2", "enter")
	h.Update(tea.PasteMsg{Content: "temporary-user"})
	h.press("enter")
	if h.request.BindPolicy != app.BindExplicitIP || h.request.BindIP != "192.0.2.23" || h.profile().Username != "temporary-user" || h.current != home || calls.Load() != 3 {
		t.Fatal("target selection changed route or initiated authentication")
	}
	if h.samples != (history{}) || h.status != nil {
		t.Fatal("old observations survived target change")
	}
	h.press("r")
	h.deliver()
	if calls.Load() != 4 {
		t.Fatal("manual refresh")
	}
	h.request.BindIP = "192.0.2.200"
	h.press("r")
	h.deliver()
	if !h.stale || calls.Load() != 4 {
		t.Fatal("unexpected route fallback")
	}
}

func TestConsoleCancellationAndIsolation(t *testing.T) {
	h := harnessFor(t)
	h.g.status = func(ctx context.Context, _ app.RequestOptions) (ipgw.Status, error) {
		<-ctx.Done()
		return ipgw.Status{Session: ipgw.SessionOnline, Username: "previous-user"}, nil
	}
	h.Init()
	h.press("2")
	h.deliver()
	if h.status != nil || h.current != accounts {
		t.Fatal("stale response")
	}
	h.press("h", "enter")
	h.Update(tea.PasteMsg{Content: "temporary-user"})
	if strings.Contains(h.layout(), "temporary-user") {
		t.Fatal("unmasked temporary identity")
	}
	h.press("esc", "1")
	h.press("esc")
	h.deliver()
	h.start("test", func(ctx context.Context, _ emit) any {
		<-ctx.Done()
		return changeApproval{current: *exampleScreen().status}
	})
	h.exclusive = true
	h.press("esc")
	h.Update(delivery{h.serial, false, secretRequest{}})
	if h.popup != nil {
		t.Fatal("late prompt after cancel")
	}
	h.deliver()
	if h.popup != nil || h.cancel != nil {
		t.Fatal("late approval after cancel")
	}
}
func TestConsoleLoginAndGuard(t *testing.T) {
	h := harnessFor(t)
	h.temporary = "selected"
	old := ipgw.Status{Session: ipgw.SessionOnline, Username: "original", OnlineIP: netip.MustParseAddr("192.0.2.23")}
	h.g.status = func(context.Context, app.RequestOptions) (ipgw.Status, error) { return old, nil }
	calls := 0
	h.g.login = func(ctx context.Context, o app.LoginOptions) (ipgw.LoginResult, error) {
		calls++
		if calls == 1 && o.SwitchPolicy == app.SwitchForceRefuse {
			return ipgw.LoginResult{}, &ipgw.Error{Code: ipgw.CodeSessionConflict}
		}
		if o.SwitchPolicy != app.SwitchForceLogout || o.Method != ipgw.AuthMethodTerminalQR || o.QRProvider != ipgw.QRProviderNEU || o.ExpectedUsername != "selected" ||
			!sessionguard.Matches(ctx, true, old.Username, old.OnlineIP) || sessionguard.Matches(ctx, true, "changed", old.OnlineIP) {
			return ipgw.LoginResult{}, errors.New("not pinned")
		}
		return ipgw.LoginResult{Outcome: ipgw.LoginLoggedIn, Status: ipgw.Status{Session: ipgw.SessionOnline, Username: o.ExpectedUsername, OnlineIP: old.OnlineIP}}, nil
	}
	h.press("l", "enter")
	h.deliver()
	if h.popup == nil || !strings.Contains(h.layout(), "SWITCH ACCOUNT") || calls != 1 {
		t.Fatal("missing switch approval")
	}
	h.press("down", "enter")
	h.deliver()
	if calls != 2 || h.status.Username != "selected" || h.problem {
		t.Fatal("guarded switch failed")
	}
	h.g.logout = func(ctx context.Context, _ app.RequestOptions) (ipgw.LogoutResult, error) {
		if sessionguard.Matches(ctx, false, "", old.OnlineIP) || !sessionguard.Matches(ctx, true, old.Username, old.OnlineIP) {
			return ipgw.LogoutResult{}, errors.New("not pinned")
		}
		return ipgw.LogoutResult{Status: ipgw.Status{Session: ipgw.SessionOffline}}, nil
	}
	h.press("d")
	h.deliver()
	h.press("down", "enter")
	h.deliver()
	if h.status.Session != ipgw.SessionOffline || h.problem {
		t.Fatal("guarded logout")
	}
}
func TestConsoleCredentialCallback(t *testing.T) {
	h := harnessFor(t)
	h.temporary = "selected"
	h.g.login = func(ctx context.Context, opts app.LoginOptions) (ipgw.LoginResult, error) {
		if opts.Method != ipgw.AuthMethodKey {
			return ipgw.LoginResult{}, errors.New("wrong method")
		}
		_, err := opts.Credentials.Credential(ctx, ipgw.CredentialRequest{})
		if err != nil {
			return ipgw.LoginResult{}, err
		}
		return ipgw.LoginResult{Outcome: ipgw.LoginLoggedIn, Status: ipgw.Status{Session: ipgw.SessionOnline, Username: "wrong"}}, nil
	}
	h.press("l", "down", "down", "enter", "enter")
	h.deliver()
	if h.popup == nil || !h.popup.hidden {
		t.Fatal("no hidden prompt")
	}
	marker := t.Name()
	h.Update(tea.PasteMsg{Content: marker})
	if strings.Contains(h.layout(), marker) {
		t.Fatal("unmasked input")
	}
	backing := h.popup.value
	h.press("enter")
	h.deliver()
	for _, c := range backing {
		if c != 0 {
			t.Fatal("input buffer was retained")
		}
	}
	if !h.problem || h.status != nil || h.popup != nil {
		t.Fatal("accepted wrong identity")
	}
	h.press("l", "down", "down", "enter", "enter")
	h.deliver()
	h.press("esc")
	h.deliver()
	if h.busy != "" || h.exclusive || h.popup != nil {
		t.Fatal("input cancellation")
	}
}
func TestSmallConfirmationReview(t *testing.T) {
	h := harnessFor(t)
	h.width, h.height = 40, 12
	h.temporary = strings.Repeat("a", 64)
	h.authResult(changeApproval{current: *exampleScreen().status, next: &signIn{}})
	if !strings.Contains(h.layout(), "Online") {
		t.Fatal("confirmation must start at the identity")
	}
	h.press("pgdown", "pgup")
	if !strings.Contains(h.layout(), "Online") {
		t.Fatal("must be able to return to the beginning")
	}
	h.press("pgdown", "down", "pgup", "enter")
	if h.popup == nil || h.cancel != nil {
		t.Fatal("confirmed an invisible action")
	}
}
