package tui

import (
	"context"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/cli"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/keepalive"
)

type keepGateway struct {
	cli.Gateway
	calls chan app.LoginOptions
	err   error
	block bool
}

func (*keepGateway) ListInterfaces(context.Context) ([]ipgw.Interface, error) {
	return []ipgw.Interface{{Index: 1, IP: netip.MustParseAddr("192.0.2.8")}}, nil
}

func (g *keepGateway) Login(ctx context.Context, opts app.LoginOptions) (ipgw.LoginResult, error) {
	g.calls <- opts
	if g.block {
		<-ctx.Done()
		return ipgw.LoginResult{}, ctx.Err()
	}
	return ipgw.LoginResult{
		Outcome: ipgw.LoginAlreadyOnline,
		Status:  ipgw.Status{Session: ipgw.SessionOnline, Username: opts.ExpectedUsername},
	}, g.err
}

func keepModel(t *testing.T) (*model, *keepGateway, <-chan keepMsg) {
	t.Helper()
	base := t.TempDir()
	for _, key := range []string{"XDG_CONFIG_HOME", "HOME", "AppData"} {
		t.Setenv(key, base)
	}
	store := &config.Store{Path: filepath.Join(base, "settings", "config.yaml")}
	cfg := config.Default()
	cfg.DefaultProfile = "campus"
	cfg.Profiles["campus"] = config.Profile{
		Username: "test-user", Network: config.Network{BindIP: "192.0.2.8"}, Switch: config.SwitchLogoutCurrent,
		Credential: config.CredentialRef{Provider: config.ProviderEnv, Reference: "EXAMPLE_REF"},
	}
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	g := &keepGateway{calls: make(chan app.LoginOptions, 4)}
	m, err := newModel(t.Context(), cli.TUIOptions{Gateway: g, Paths: config.Paths{ConfigFile: store.Path}})
	if err != nil {
		t.Fatal(err)
	}
	events := make(chan keepMsg, 32)
	m.post = func(msg tea.Msg) { events <- msg.(keepMsg) }
	m.current, m.width, m.height = keep, 80, 24
	t.Cleanup(m.cleanup)
	return m, g, events
}

func chooseKeepalive(t *testing.T, m *model, choice int) {
	t.Helper()
	m.keepKey("enter")
	if m.popup == nil || m.popup.choose == nil || m.task.active {
		t.Fatal("starting requires an explicit method")
	}
	m.popup.selected = choice
	m.panelKey(tea.KeyPressMsg{}, "enter")
}

func waitKeepalive(t *testing.T, m *model, events <-chan keepMsg, want string) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case event := <-events:
			m.updateTask(event)
			if m.task.state == want {
				return
			}
			if event.final {
				t.Fatalf("job ended in %s, want %s", m.task.state, want)
			}
		case <-deadline:
			t.Fatalf("timed out waiting for %s", want)
		}
	}
}

func TestKeepaliveInputs(t *testing.T) {
	m, g, _ := keepModel(t)
	for _, tc := range []struct {
		value string
		want  int
	}{
		{"14", 60}, {"15", 15}, {"3601", 15}, {"3600", 3600}, {"1m", 3600},
	} {
		m.keepKey("i")
		m.typeValue(tc.value)
		m.panelKey(tea.KeyPressMsg{}, "enter")
		if m.task.interval != tc.want {
			t.Fatal("unexpected interval")
		}
	}
	for _, provider := range []config.CredentialProvider{config.ProviderPrompt, config.ProviderKeyring, config.ProviderEnv} {
		m.cfg.Profiles["campus"] = config.Profile{Credential: config.CredentialRef{Provider: provider}}
		if provider == config.ProviderEnv {
			m.temporary = "temporary"
		}
		m.keepKey("enter")
		if m.popup != nil || m.task.active || len(g.calls) != 0 {
			t.Fatal("unsupported identity reached the method selector")
		}
	}
}

func TestKeepalivePinsTaskAcrossSelectionAndStopsWithoutLogout(t *testing.T) {
	m, g, events := keepModel(t)
	chooseKeepalive(t, m, 0)
	m.request = app.RequestOptions{Profile: "other", BindPolicy: app.BindDefaultRoute}
	waitKeepalive(t, m, events, "Online")
	opts := <-g.calls
	if opts.BindPolicy != app.BindExplicitIP || opts.BindIP != "192.0.2.8" || opts.SwitchPolicy != app.SwitchForceRefuse ||
		opts.Method != ipgw.AuthMethodKey || opts.Profile != "campus" || opts.ExpectedUsername != "test-user" {
		t.Fatal("job did not use the confirmed target")
	}
	if !m.task.active || m.task.name != "campus" || m.task.route != opts.BindIP || m.task.method != "key" {
		t.Fatal("running task followed the current selection")
	}
	m.privacy = true
	if view := m.layout(); strings.Contains(view, "campus") || strings.Contains(view, opts.BindIP) {
		t.Fatal("unmasked job in private mode")
	}
	m.keepKey("s")
	m.keepKey("enter")
	if !m.task.active || m.popup != nil {
		t.Fatal("job can restart before the old lock is released")
	}
	waitKeepalive(t, m, events, "Stopped")
	if m.task.active || m.cancelJob != nil || len(g.calls) != 0 {
		t.Fatal("unexpected work after stopping")
	}
}

func TestKeepaliveRejectsDriftAndMissingExit(t *testing.T) {
	m, g, events := keepModel(t)
	m.request.BindPolicy, m.request.BindIP = app.BindExplicitIP, "192.0.2.99"
	chooseKeepalive(t, m, 0)
	waitKeepalive(t, m, events, "Route unavailable")
	m.request.BindPolicy, m.request.BindIP = app.BindDefaultRoute, ""
	m.keepKey("enter")
	if err := m.store.Update(func(cfg *config.Config) error {
		p := cfg.Profiles["campus"]
		p.Credential.Reference = "OTHER_REF"
		cfg.Profiles["campus"] = p
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	m.panelKey(tea.KeyPressMsg{}, "enter")
	waitKeepalive(t, m, events, "Profile unavailable")
	if len(g.calls) != 0 || !m.problem {
		t.Fatal("accepted a stale selection")
	}
}

func TestKeepaliveDistinguishesLocalAndGatewayConflicts(t *testing.T) {
	m, g, events := keepModel(t)
	m.request.BindPolicy = app.BindDefaultRoute
	var other keepalive.Group
	release, err := other.Acquire("192.0.2.8")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	chooseKeepalive(t, m, 1)
	waitKeepalive(t, m, events, "Route busy")
	if len(g.calls) != 0 {
		t.Fatal("attempted login despite busy exit")
	}
	release()
	g.err = &ipgw.Error{Code: ipgw.CodeSessionConflict}
	chooseKeepalive(t, m, 1)
	waitKeepalive(t, m, events, "Account conflict")
	opts := <-g.calls
	if opts.BindIP != "" || opts.BindPolicy != app.BindDefaultRoute || opts.Method != ipgw.AuthMethodPassword {
		t.Fatal("password or forced default route not preserved")
	}
}

func TestKeepaliveCancelsInFlightOnExit(t *testing.T) {
	m, g, events := keepModel(t)
	ctx, cancel := context.WithCancel(m.root)
	defer cancel()
	m.root = ctx
	g.block = true
	chooseKeepalive(t, m, 0)
	select {
	case <-g.calls:
	case <-time.After(5 * time.Second):
		t.Fatal("job did not start")
	}
	cancel()
	waitKeepalive(t, m, events, "Stopped")
	if m.task.active || m.problem {
		t.Fatal("job did not stop with the console")
	}
}
