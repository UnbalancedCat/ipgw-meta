package app

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

func TestResolveBindAndSwitchPolicies(t *testing.T) {
	if got, err := resolveBindIP(RequestOptions{BindPolicy: BindInherit}, "10.0.0.2"); err != nil || got != "10.0.0.2" {
		t.Fatalf("BindInherit fallback failed: got=%q err=%v", got, err)
	}
	if got, err := resolveBindIP(RequestOptions{BindPolicy: BindDefaultRoute}, "10.0.0.2"); err != nil || got != "" {
		t.Fatalf("BindDefaultRoute must ignore profile bind IP: got=%q err=%v", got, err)
	}
	if _, err := resolveBindIP(RequestOptions{BindPolicy: BindDefaultRoute, BindIP: "10.0.0.3"}, ""); err == nil {
		t.Fatalf("BindDefaultRoute with explicit BindIP must fail")
	}
	if _, err := resolveBindIP(RequestOptions{BindPolicy: BindExplicitIP}, "10.0.0.2"); err == nil {
		t.Fatalf("BindExplicitIP without BindIP must fail")
	}

	if got := resolveSwitchPolicy(LoginOptions{SwitchPolicy: SwitchForceRefuse, Switch: true}, config.SwitchLogoutCurrent); got != ipgw.SwitchRefuse {
		t.Fatalf("SwitchForceRefuse must override profile and legacy Switch bool, got %s", got)
	}
	if got := resolveSwitchPolicy(LoginOptions{SwitchPolicy: SwitchForceLogout}, config.SwitchRefuse); got != ipgw.SwitchLogoutExisting {
		t.Fatalf("SwitchForceLogout must enable switch, got %s", got)
	}
	if got := resolveSwitchPolicy(LoginOptions{SwitchPolicy: SwitchInherit}, config.SwitchLogoutCurrent); got != ipgw.SwitchLogoutExisting {
		t.Fatalf("SwitchInherit must preserve profile switch, got %s", got)
	}
}

func TestSameExitSerializesMutations(t *testing.T) {
	dir := t.TempDir()
	paths := config.Paths{BaseDir: dir, ConfigFile: filepath.Join(dir, "uninitialized", "config.yaml")}

	var inFlight atomic.Int32
	var maxInFlight atomic.Int32
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	errCh := make(chan error, 2)

	svc := NewObserved(paths, nil, io.Discard, func(http.RoundTripper) http.RoundTripper {
		return roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			cur := inFlight.Add(1)
			for {
				prev := maxInFlight.Load()
				if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
					break
				}
			}
			started <- struct{}{}
			<-release
			inFlight.Add(-1)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader("not_online_error")),
				Request:    req,
			}, nil
		})
	})

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err := svc.Logout(context.Background(), RequestOptions{BindPolicy: BindDefaultRoute})
		errCh <- err
	}()
	go func() {
		defer wg.Done()
		_, err := svc.Logout(context.Background(), RequestOptions{BindPolicy: BindDefaultRoute})
		errCh <- err
	}()

	select {
	case <-started:
	case <-time.After(3 * time.Second):
		close(release)
		t.Fatal("timed out waiting for first logout to enter transport")
	}
	select {
	case <-started:
		close(release)
		t.Fatal("second logout on same exit started while first was still in flight")
	case <-time.After(40 * time.Millisecond):
	}
	close(release)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatalf("unexpected logout error: %v", err)
		}
	}

	if maxInFlight.Load() != 1 {
		t.Fatalf("expected max 1 concurrent mutation per exit, got %d", maxInFlight.Load())
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
