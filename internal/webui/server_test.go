package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

type fakeGateway struct {
	mu           sync.Mutex
	status       ipgw.Status
	statusErr    error
	loginRes     ipgw.LoginResult
	loginErr     error
	logoutRes    ipgw.LogoutResult
	logoutErr    error
	loginCalls   int
	lastLoginOpt app.LoginOptions
	onLogin      func(context.Context, app.LoginOptions) (ipgw.LoginResult, error)
}

func (f *fakeGateway) Status(_ context.Context, _ app.RequestOptions) (ipgw.Status, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status, f.statusErr
}

func (f *fakeGateway) Login(ctx context.Context, opts app.LoginOptions) (ipgw.LoginResult, error) {
	f.mu.Lock()
	f.loginCalls++
	f.lastLoginOpt = opts
	cb := f.onLogin
	res, err := f.loginRes, f.loginErr
	f.mu.Unlock()
	if cb != nil {
		return cb(ctx, opts)
	}
	return res, err
}

func (f *fakeGateway) Logout(_ context.Context, _ app.RequestOptions) (ipgw.LogoutResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.logoutRes, f.logoutErr
}

func (f *fakeGateway) ListInterfaces(_ context.Context) ([]ipgw.Interface, error) {
	return []ipgw.Interface{{Name: "eth0", Index: 1, IP: netip.MustParseAddr("10.0.0.2")}}, nil
}

func (f *fakeGateway) OpenDashboard(_ context.Context, _ app.DashboardOptions) (app.DashboardSession, error) {
	return nil, &ipgw.Error{Code: ipgw.CodeUnsupported, Message: "mock dashboard"}
}

type fakeStore struct {
	mu  sync.Mutex
	cfg config.Config
}

func newFakeStore() *fakeStore {
	cfg := config.Default()
	cfg.DefaultProfile = "campus"
	cfg.Profiles["campus"] = config.Profile{
		Username: "20260001",
		Credential: config.CredentialRef{
			Provider:  config.ProviderEnv,
			Reference: "IPGW_PASS",
		},
	}
	return &fakeStore{cfg: cfg}
}

func (s *fakeStore) Load() (config.Config, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := config.Config{
		SchemaVersion:  s.cfg.SchemaVersion,
		DefaultProfile: s.cfg.DefaultProfile,
		Profiles:       make(map[string]config.Profile, len(s.cfg.Profiles)),
	}
	for k, v := range s.cfg.Profiles {
		cp.Profiles[k] = v
	}
	return cp, len(cp.Profiles) > 0, nil
}

func (s *fakeStore) Update(fn func(*config.Config) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return fn(&s.cfg)
}

func TestValidateListenPolicy(t *testing.T) {
	if loopback, err := ValidateListenPolicy("127.0.0.1:8765", ""); err != nil || !loopback {
		t.Fatalf("expected loopback without token to succeed, got loopback=%v err=%v", loopback, err)
	}
	if _, err := ValidateListenPolicy("0.0.0.0:8765", ""); err == nil {
		t.Fatal("expected non-loopback without token to fail closed")
	}
	if _, err := ValidateListenPolicy(":8765", "short"); err == nil {
		t.Fatal("expected non-loopback with short token to fail closed")
	}
	if loopback, err := ValidateListenPolicy("0.0.0.0:8765", "super-secret-admin-token-1234"); err != nil || loopback {
		t.Fatalf("expected non-loopback with strong token to succeed, got loopback=%v err=%v", loopback, err)
	}
}

func TestAuthAndPlaintextCredentialGuard(t *testing.T) {
	const token = "admin-token-0123456789"
	const pwCanary = "CANARY_PASSWORD_DO_NOT_LEAK_9911"

	gw := &fakeGateway{
		status: ipgw.Status{Network: ipgw.NetworkReachable, Session: ipgw.SessionOnline, Username: "20260001"},
		loginRes: ipgw.LoginResult{
			Outcome: ipgw.LoginLoggedIn,
			Status:  ipgw.Status{Network: ipgw.NetworkReachable, Session: ipgw.SessionOnline, Username: "20260001"},
		},
	}
	srv, err := NewServer(Options{
		ListenAddr:      "0.0.0.0:8765",
		AdminToken:      token,
		TrustProxyHTTPS: true,
		Gateway:         gw,
		Store:           newFakeStore(),
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// 1. Unauthenticated /api/v1/status -> 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// 2. Create session via Admin Token
	loginBody, _ := json.Marshal(map[string]string{"token": token})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/session", bytes.NewReader(loginBody))
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on auth session, got %d: %s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("expected HttpOnly SameSite=Strict session cookie, got %+v", cookies)
	}

	// 3. Cross-origin POST rejected -> 403
	req = httptest.NewRequest(http.MethodPost, "/api/v1/logout", nil)
	req.Host = "nas.local:8765"
	req.Header.Set("Origin", "http://evil.example")
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-origin POST, got %d", rec.Code)
	}

	// 4. Plaintext non-loopback HTTP password submission rejected -> 403 (SEC-TRANSPORT-001)
	pwBody, _ := json.Marshal(map[string]any{"profile": "campus", "password": pwCanary})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewReader(pwBody))
	req.RemoteAddr = "192.168.1.50:54321"
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on plaintext non-loopback password login, got %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), pwCanary) {
		t.Fatal("password canary leaked in error response")
	}

	// 5. Same request over trusted HTTPS proxy succeeds and never leaks canary
	req = httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewReader(pwBody))
	req.RemoteAddr = "192.168.1.50:54321"
	req.Header.Set("X-Forwarded-Proto", "https")
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 over trusted HTTPS proxy, got %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), pwCanary) {
		t.Fatal("password canary leaked in login response")
	}

	// Check activities endpoint has zero canary leakage
	req = httptest.NewRequest(http.MethodGet, "/api/v1/activities", nil)
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if strings.Contains(rec.Body.String(), pwCanary) {
		t.Fatal("password canary leaked in activities")
	}
}

func TestKeepAliveConflictAndAuthPause(t *testing.T) {
	store := newFakeStore()
	broker := NewEventBroker(20)

	// Case A: Another account is online & AutoSwitch=false -> pauses without calling Login
	gwConflict := &fakeGateway{
		status: ipgw.Status{
			Network:  ipgw.NetworkReachable,
			Session:  ipgw.SessionOnline,
			Username: "99999999",
		},
	}
	ka := NewKeepAliveManager(gwConflict, store, broker, KeepAliveConfig{
		Enabled:         true,
		IntervalSeconds: 15,
		AutoSwitch:      false,
	}, nil)
	w := ka.workers["default"]
	wait := ka.runRuleOnce(context.Background(), w, w.rule)
	if wait != 0 {
		t.Fatalf("expected pause (wait=0) on session conflict, got %v", wait)
	}
	if snap := ka.Snapshot(); snap.Rules[0].State != KeepAlivePausedConflict {
		t.Fatalf("expected state %q, got %q", KeepAlivePausedConflict, snap.Rules[0].State)
	}
	if gwConflict.loginCalls != 0 {
		t.Fatalf("expected 0 login calls on conflict pause, got %d", gwConflict.loginCalls)
	}

	// Case B: Offline + Authentication failure -> immediately pauses to prevent lockout
	gwAuthFail := &fakeGateway{
		status:   ipgw.Status{Network: ipgw.NetworkReachable, Session: ipgw.SessionOffline},
		loginErr: &ipgw.Error{Code: ipgw.CodeAuthentication, Message: "invalid credentials"},
	}
	ka2 := NewKeepAliveManager(gwAuthFail, store, broker, KeepAliveConfig{
		Enabled:         true,
		IntervalSeconds: 15,
	}, nil)
	w2 := ka2.workers["default"]
	wait = ka2.runRuleOnce(context.Background(), w2, w2.rule)
	if wait != 0 {
		t.Fatalf("expected pause (wait=0) on auth failure, got %v", wait)
	}
	if snap := ka2.Snapshot(); snap.Rules[0].State != KeepAlivePausedAuthError {
		t.Fatalf("expected state %q, got %q", KeepAlivePausedAuthError, snap.Rules[0].State)
	}

	// Case C: Offline + Interaction required -> immediately pauses
	gwInteract := &fakeGateway{
		status:   ipgw.Status{Network: ipgw.NetworkReachable, Session: ipgw.SessionOffline},
		loginErr: &ipgw.Error{Code: ipgw.CodeInteractionRequired, Message: "captcha required"},
	}
	ka3 := NewKeepAliveManager(gwInteract, store, broker, KeepAliveConfig{
		Enabled:         true,
		IntervalSeconds: 15,
	}, nil)
	w3 := ka3.workers["default"]
	wait = ka3.runRuleOnce(context.Background(), w3, w3.rule)
	if wait != 0 {
		t.Fatalf("expected pause (wait=0) on interaction required, got %v", wait)
	}
	if snap := ka3.Snapshot(); snap.Rules[0].State != KeepAlivePausedInteraction {
		t.Fatalf("expected state %q, got %q", KeepAlivePausedInteraction, snap.Rules[0].State)
	}
}

func TestQRPayloadNeverLeaksIntoStatusOrActivities(t *testing.T) {
	const qrCanary = "https://pass.neu.edu.cn/qr?secret=CANARY_QR_PAYLOAD_8822"
	broker := NewEventBroker(20)
	ch, cancel := broker.Subscribe()
	defer cancel()

	gw := &fakeGateway{
		onLogin: func(ctx context.Context, opts app.LoginOptions) (ipgw.LoginResult, error) {
			if err := opts.Interactions.PromptQRCode(ctx, ipgw.QRCodePrompt{
				Payload:      qrCanary,
				ExpiresAt:    time.Now().Add(2 * time.Minute),
				PollInterval: 2 * time.Second,
			}); err != nil {
				return ipgw.LoginResult{}, err
			}
			return ipgw.LoginResult{
				Outcome: ipgw.LoginLoggedIn,
				Status:  ipgw.Status{Network: ipgw.NetworkReachable, Session: ipgw.SessionOnline, Username: "20260001"},
			}, nil
		},
	}
	coord := NewQRLoginCoordinator(gw, broker)
	if _, err := coord.Start(context.Background(), app.LoginOptions{}); err != nil {
		t.Fatalf("Start: %v", err)
	}

	// Wait for transient qr_prompt and succeeded status
	sawPrompt := false
	sawDone := false
	deadline := time.After(3 * time.Second)
	for !sawPrompt || !sawDone {
		select {
		case ev := <-ch:
			if ev.Type == EventQRPrompt {
				sawPrompt = true
			}
			if ev.Type == EventQRStatus {
				if st, ok := ev.Data.(QRLoginStatus); ok && st.State == QRStateSucceeded {
					sawDone = true
				}
			}
		case <-deadline:
			t.Fatalf("timed out waiting for QR events (sawPrompt=%v, sawDone=%v)", sawPrompt, sawDone)
		}
	}

	statusBytes, _ := json.Marshal(coord.Status())
	if strings.Contains(string(statusBytes), qrCanary) {
		t.Fatal("QR canary leaked into QRLoginStatus")
	}
	actBytes, _ := json.Marshal(broker.Activities())
	if strings.Contains(string(actBytes), qrCanary) {
		t.Fatal("QR canary leaked into activities history")
	}
}

func TestLoginAlreadyOnlineDoesNotRecordActivity(t *testing.T) {
	gw := &fakeGateway{
		onLogin: func(_ context.Context, _ app.LoginOptions) (ipgw.LoginResult, error) {
			return ipgw.LoginResult{
				Outcome: ipgw.LoginAlreadyOnline,
				Status:  ipgw.Status{Network: ipgw.NetworkReachable, Session: ipgw.SessionOnline, Username: "20260001"},
			}, nil
		},
	}
	srv, err := NewServer(Options{
		ListenAddr: "127.0.0.1:19234",
		Gateway:    gw,
		Store:      newFakeStore(),
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", strings.NewReader(`{"method":"key"}`))
	req.RemoteAddr = "127.0.0.1:54321"
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d (%s)", rec.Code, rec.Body.String())
	}
	for _, act := range srv.Broker().Activities() {
		if act.Action == "login" {
			t.Fatalf("expected already_online login not to record activity, got %+v", act)
		}
	}
}
