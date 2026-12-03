package webui

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
)

func TestKeepAliveTriggerDoesNotFlipOnlineState(t *testing.T) {
	store := newFakeStore()
	broker := NewEventBroker(20)
	gw := &fakeGateway{
		status: ipgw.Status{
			Network:  ipgw.NetworkReachable,
			Session:  ipgw.SessionOnline,
			Username: "20260001",
		},
	}

	ka := NewKeepAliveManager(gw, store, broker, KeepAliveConfig{
		Enabled:         true,
		IntervalSeconds: 60,
	}, nil)

	// Mark default rule online first
	w := ka.workers["default"]
	ka.runRuleOnce(context.Background(), w, w.rule)
	if snap := ka.Snapshot(); snap.Rules[0].State != KeepAliveOnline {
		t.Fatalf("expected online state before trigger, got %q", snap.Rules[0].State)
	}

	// TriggerNow on an already-online rule MUST keep state as KeepAliveOnline (no color flicker!)
	snap := ka.TriggerNow("default")
	if snap.Rules[0].State != KeepAliveOnline {
		t.Fatalf("expected TriggerNow to keep online state without flickering, got %q", snap.Rules[0].State)
	}
}

func TestQRReuseBeforeExpiryAndClearOnCancel(t *testing.T) {
	const qrCanary = "https://pass.neu.edu.cn/qr?secret=CANARY_REUSE_5511"
	broker := NewEventBroker(20)

	blockCh := make(chan struct{})
	promptDelivered := make(chan struct{}, 1)
	gw := &fakeGateway{
		onLogin: func(ctx context.Context, opts app.LoginOptions) (ipgw.LoginResult, error) {
			if err := opts.Interactions.PromptQRCode(ctx, ipgw.QRCodePrompt{
				Provider:     ipgw.QRProviderNEU,
				Payload:      qrCanary,
				ExpiresAt:    time.Now().Add(2 * time.Minute),
				PollInterval: 2 * time.Second,
			}); err != nil {
				return ipgw.LoginResult{}, err
			}
			select {
			case promptDelivered <- struct{}{}:
			default:
			}
			select {
			case <-ctx.Done():
				return ipgw.LoginResult{}, ctx.Err()
			case <-blockCh:
				return ipgw.LoginResult{Outcome: ipgw.LoginLoggedIn}, nil
			}
		},
	}

	coord := NewQRLoginCoordinator(gw, broker)
	opts := app.LoginOptions{
		RequestOptions: app.RequestOptions{Profile: "campus"},
		QRProvider:     ipgw.QRProviderNEU,
	}

	// 1. Start first QR session
	if _, err := coord.StartWithOptions(context.Background(), opts, false); err != nil {
		t.Fatalf("first Start: %v", err)
	}
	select {
	case <-promptDelivered:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for QR prompt")
	}

	// 2. Calling StartWithOptions again with same params & forceRefresh=false MUST reuse active QR
	st, err := coord.StartWithOptions(context.Background(), opts, false)
	if err != nil {
		t.Fatalf("second Start: %v", err)
	}
	if st.State != QRStateWaitingScan {
		t.Fatalf("expected reused waiting_scan state, got %q", st.State)
	}
	gw.mu.Lock()
	calls := gw.loginCalls
	gw.mu.Unlock()
	if calls != 1 {
		t.Fatalf("expected 1 gateway login call (QR reused), got %d", calls)
	}

	// 3. Cancel must clear transient in-memory lastPrompt immediately and never leak canary
	coord.Cancel()
	coord.mu.Lock()
	leakedPrompt := coord.lastPrompt != nil
	coord.mu.Unlock()
	if leakedPrompt {
		t.Fatal("expected lastPrompt to be cleared on Cancel()")
	}
	statusBytes, _ := json.Marshal(coord.Status())
	if strings.Contains(string(statusBytes), qrCanary) {
		t.Fatal("QR canary leaked into QRLoginStatus")
	}
}

func TestSimpleSemVerPrereleaseComparison(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.1.0-beta.1", "0.1.0-beta.2", -1},
		{"0.1.0-beta.2", "0.1.0-beta.10", -1},
		{"0.1.0-beta.1", "0.1.0", -1},
		{"0.1.0", "0.1.0-beta.1", 1},
		{"0.1.0-beta.1", "0.1.0-beta.1", 0},
		{"0.1.0-beta.1", "0.1.0-rc.1", -1},
		{"0.2.0-beta.1", "0.1.9", 1},
	}
	for _, tc := range cases {
		va, okA := parseSimpleSemVer(tc.a)
		vb, okB := parseSimpleSemVer(tc.b)
		if !okA || !okB {
			t.Fatalf("failed to parse %q or %q", tc.a, tc.b)
		}
		if got := compareSimpleSemVer(va, vb); got != tc.want {
			t.Fatalf("compare(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}
