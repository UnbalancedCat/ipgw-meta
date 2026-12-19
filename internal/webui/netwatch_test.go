package webui

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNetworkWatcherNoChangeDoesNotTrigger(t *testing.T) {
	var calls atomic.Int32
	w := &NetworkWatcher{
		pollInterval: 10 * time.Millisecond,
		debounce:     15 * time.Millisecond,
		listAddrs: func() ([]string, error) {
			return []string{"eth0=10.10.24.108"}, nil
		},
		onChange: func(context.Context) {
			calls.Add(1)
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	w.Run(ctx)
	if got := calls.Load(); got != 0 {
		t.Fatalf("expected 0 callbacks for stable interfaces, got %d", got)
	}
}

func TestNetworkWatcherDebounceCoalescesRapidChanges(t *testing.T) {
	var mu sync.Mutex
	snapshots := [][]string{
		{},
		{"wlan=10.10.32.10"},
		{"wlan=10.10.32.56"},
		{"wlan=10.10.32.56", "eth0=10.10.24.108"},
	}
	idx := 0
	var calls atomic.Int32
	triggered := make(chan struct{}, 4)

	w := &NetworkWatcher{
		pollInterval: 10 * time.Millisecond,
		debounce:     40 * time.Millisecond,
		listAddrs: func() ([]string, error) {
			mu.Lock()
			defer mu.Unlock()
			cur := snapshots[idx]
			if idx < len(snapshots)-1 {
				idx++
			}
			return cur, nil
		},
		onChange: func(context.Context) {
			calls.Add(1)
			triggered <- struct{}{}
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.Run(ctx)
	}()

	select {
	case <-triggered:
	case <-time.After(500 * time.Millisecond):
		cancel()
		<-done
		t.Fatal("timed out waiting for debounced network change callback")
	}

	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected rapid changes to coalesce into 1 callback, got %d", got)
	}
}

func TestKeepAliveNotifyNetworkChangedResetsBackoff(t *testing.T) {
	broker := NewEventBroker(10)
	mgr := NewKeepAliveManager(&fakeGateway{}, newFakeStore(), broker, DefaultKeepAliveConfig(), nil)

	snap, err := mgr.UpsertRule(KeepAliveRule{
		ID:              "wifi",
		Name:            "WLAN",
		Enabled:         true,
		IntervalSeconds: 60,
	})
	if err != nil {
		t.Fatalf("UpsertRule: %v", err)
	}
	if snap.EnabledCount != 1 {
		t.Fatalf("EnabledCount = %d, want 1", snap.EnabledCount)
	}

	// Simulate repeated offline failures causing backoff.
	mgr.mu.Lock()
	mgr.workers["wifi"].failures = 5
	mgr.workers["wifi"].state = KeepAliveError
	mgr.workers["wifi"].lastCode = "network_error"
	mgr.mu.Unlock()

	after := mgr.NotifyNetworkChanged()
	var wifi *KeepAliveRuleStatus
	for i := range after.Rules {
		if after.Rules[i].Rule.ID == "wifi" {
			wifi = &after.Rules[i]
			break
		}
	}
	if wifi == nil {
		t.Fatalf("wifi rule not found in snapshot (%d rules)", len(after.Rules))
	}
	if wifi.ConsecutiveFailures != 0 {
		t.Errorf("ConsecutiveFailures = %d, want 0", wifi.ConsecutiveFailures)
	}
	if wifi.State != KeepAliveReconnecting {
		t.Errorf("State = %q, want %q", wifi.State, KeepAliveReconnecting)
	}
}
