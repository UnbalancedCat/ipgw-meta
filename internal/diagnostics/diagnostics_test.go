package diagnostics

import (
	"context"
	"errors"
	"net/netip"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

type gateway struct {
	requests []app.RequestOptions
	err      error
}

func (g *gateway) ListInterfaces(context.Context) ([]ipgw.Interface, error) {
	return []ipgw.Interface{
		{Name: "first", Index: 1, IP: netip.MustParseAddr("192.0.2.1")},
		{Name: "second", Index: 2, IP: netip.MustParseAddr("192.0.2.2")},
	}, nil
}

func (g *gateway) Status(_ context.Context, opts app.RequestOptions) (ipgw.Status, error) {
	g.requests = append(g.requests, opts)
	if len(g.requests) == 1 && g.err != nil {
		return ipgw.Status{}, g.err
	}
	return ipgw.Status{Network: ipgw.NetworkReachable, Session: ipgw.SessionOffline}, nil
}

func testStore(t *testing.T) *config.Store {
	t.Helper()
	store := &config.Store{Path: filepath.Join(t.TempDir(), "settings", "config.yaml")}
	cfg := config.Default()
	cfg.DefaultProfile = "campus"
	cfg.Profiles["campus"] = config.Profile{
		Username: "example-user", Network: config.Network{BindIP: "192.0.2.9"},
		Credential: config.CredentialRef{Provider: config.ProviderEnv, Reference: "EXAMPLE_REF"},
	}
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestDoctorChecksRespectExitPolicy(t *testing.T) {
	store := testStore(t)
	for _, tc := range []struct {
		request app.RequestOptions
		probe   bool
		want    string
	}{
		{app.RequestOptions{}, false, "warn"},
		{app.RequestOptions{Profile: "campus", BindPolicy: app.BindDefaultRoute}, true, "pass"},
		{app.RequestOptions{BindPolicy: app.BindExplicitIP, BindIP: "192.0.2.1"}, true, "pass"},
	} {
		g := &gateway{}
		var emitted []Check
		report, err := Doctor(t.Context(), g, DoctorOptions{
			Store: store, Request: tc.request, Version: "dev", Probe: tc.probe,
		}, func(c Check) {
			emitted = append(emitted, c)
			if strings.Contains(c.Summary, "example-user") || strings.Contains(c.Summary, "EXAMPLE_REF") || strings.Contains(c.Summary, "192.0.2.") {
				t.Fatal("unredacted profile or address")
			}
		})
		if err != nil || !slices.Equal(report.Checks, emitted) || len(emitted) < 4 || emitted[3].ID != "network" || emitted[3].Status != tc.want {
			t.Fatal("unexpected checks or binding result", err)
		}
		if tc.probe {
			if len(emitted) != 5 || emitted[4].Status != "pass" || len(g.requests) != 1 || g.requests[0] != tc.request {
				t.Fatal("probe must reuse the selected target exactly once")
			}
		} else if len(emitted) != 4 || len(g.requests) != 0 {
			t.Fatal("offline doctor performed a request")
		}
	}
}

func TestDoctorKeepsFirstFailureAndSupportsCancellation(t *testing.T) {
	opts := DoctorOptions{Store: testStore(t), Probe: true, Request: app.RequestOptions{Profile: "missing"}}
	g := &gateway{err: &ipgw.Error{Code: ipgw.CodeProtocolChanged, Details: ipgw.ErrorDetails{ProtocolPart: "gateway_status"}}}
	report, err := Doctor(t.Context(), g, opts, nil)
	if ipgw.CodeOf(err) != ipgw.CodeConfig || len(report.Checks) != 5 || report.Checks[4].FailureStage != "gateway_parse" {
		t.Fatal("doctor lost the initial profile error or gateway stage")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	g = &gateway{}
	report, err = Doctor(ctx, g, opts, func(c Check) {
		if c.ID == "network" {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || len(report.Checks) != 0 || len(g.requests) != 0 {
		t.Fatal("canceled doctor must stop before probe")
	}
}

func TestScanStreamsPinnedExitsAndIsolatesTimeouts(t *testing.T) {
	g := &gateway{err: context.DeadlineExceeded}
	opts := ScanOptions{Request: app.RequestOptions{Profile: "campus", BindPolicy: app.BindDefaultRoute}}
	var items []ScanResult
	opts.Progress = func(pos, total int, iface ipgw.Interface) {
		if total != 2 || pos != len(items)+1 || pos != iface.Index {
			t.Fatal("unexpected scan order")
		}
	}
	err := Scan(t.Context(), g, opts, func(item ScanResult) {
		items = append(items, item)
		last := g.requests[len(g.requests)-1]
		if last.Profile != "campus" || last.BindPolicy != app.BindExplicitIP || last.BindIP != item.Interface.IP.String() {
			t.Fatal("scan did not pin the enumerated exit")
		}
	})
	if err != nil || len(items) != 2 || !errors.Is(items[0].Err, context.DeadlineExceeded) || items[1].Err != nil || items[1].Status.Session != ipgw.SessionOffline {
		t.Fatal("interface timeout interrupted scan")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	g = &gateway{}
	err = Scan(ctx, g, ScanOptions{}, func(ScanResult) { cancel() })
	if !errors.Is(err, context.Canceled) || len(g.requests) != 1 {
		t.Fatal("expected scan to stop after the first item")
	}
}
