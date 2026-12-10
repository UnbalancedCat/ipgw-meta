package cli

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

func TestNetworkScanSingleInterfaceDeadlineDoesNotAbortBatch(t *testing.T) {
	gw := &recordingGateway{
		interfaces: []ipgw.Interface{
			{Name: "eth0", Index: 1, IP: netip.MustParseAddr("192.0.2.10")},
			{Name: "eth1", Index: 2, IP: netip.MustParseAddr("198.51.100.20")},
		},
		statusFunc: func(_ context.Context, opts app.RequestOptions) (ipgw.Status, error) {
			if opts.BindIP == "192.0.2.10" {
				return ipgw.Status{}, context.DeadlineExceeded
			}
			return testOfflineStatus(), nil
		},
	}

	exit, stdout, stderr := executeWithRecordingGateway(context.Background(), ModeMeta, []string{"--json", "network", "scan"}, false, gw)
	if exit != 0 {
		t.Fatalf("exit = %d, want 0; stderr=%q stdout=%q", exit, stderr, stdout)
	}
	env := decodeSingleEnvelope(t, []byte(stdout))
	assertEnvelopeXOR(t, env, true)
	data := objectField(t, env, "data")
	results, ok := data["results"].([]any)
	if !ok || len(results) != 2 {
		t.Fatalf("expected 2 scan results, got %#v", data["results"])
	}
	first := results[0].(map[string]any)
	if first["error"] == nil {
		t.Fatalf("expected first interface to record timeout error, got %#v", first)
	}
	second := results[1].(map[string]any)
	if second["status"] == nil {
		t.Fatalf("expected second interface to succeed, got %#v", second)
	}
}

func TestAccountSummarySMSRequiresTTY(t *testing.T) {
	gw := &recordingGateway{}
	exit, stdout, _ := executeWithRecordingGateway(context.Background(), ModeMeta, []string{"--json", "account", "summary", "--method", "sms"}, false, gw)
	if exit != 7 {
		t.Fatalf("exit = %d, want 7 (interaction_required); stdout=%q", exit, stdout)
	}
	if gw.totalCalls() != 0 {
		t.Fatalf("expected zero gateway calls on SMS precheck failure, got %d", gw.totalCalls())
	}
}

func TestReadCancelableLineRespondsToContextCancel(t *testing.T) {
	pr, pw := io.Pipe()
	defer pw.Close()
	defer pr.Close()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(25 * time.Millisecond)
		cancel()
	}()

	_, err := readCancelableLine(ctx, bufio.NewReader(pr), io.Discard, "prompt: ")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestLogoutAllValidationAndPartialFailure(t *testing.T) {
	t.Run("rejects bind-ip combination", func(t *testing.T) {
		gw := &recordingGateway{}
		exit, stdout, _ := executeWithRecordingGateway(context.Background(), ModeMeta, []string{"--json", "--bind-ip", "192.0.2.10", "logout", "--all", "--yes"}, false, gw)
		if exit != 2 {
			t.Fatalf("exit = %d, want 2; stdout=%q", exit, stdout)
		}
		if gw.totalCalls() != 0 {
			t.Fatalf("expected zero gateway calls, got %d", gw.totalCalls())
		}
	})

	t.Run("requires --yes in JSON mode", func(t *testing.T) {
		gw := &recordingGateway{}
		exit, stdout, _ := executeWithRecordingGateway(context.Background(), ModeMeta, []string{"--json", "logout", "--all"}, false, gw)
		if exit != 2 {
			t.Fatalf("exit = %d, want 2; stdout=%q", exit, stdout)
		}
	})

	t.Run("partial failure returns first error code and details.logout_all", func(t *testing.T) {
		st := testOfflineStatus()
		gw := &recordingGateway{
			logoutAllFunc: func(context.Context) (app.LogoutAllResult, error) {
				netErr := &ipgw.Error{Code: ipgw.CodeNetwork, Message: "failed", Retryable: true}
				return app.LogoutAllResult{
					Items: []app.LogoutAllItem{
						{Interface: ipgw.Interface{Name: "eth0", Index: 1, IP: netip.MustParseAddr("192.0.2.10")}, Outcome: ipgw.LogoutLoggedOut, Status: &st},
						{Interface: ipgw.Interface{Name: "eth1", Index: 2, IP: netip.MustParseAddr("198.51.100.20")}, Error: netErr},
					},
					Succeeded: 1,
					Failed:    1,
				}, netErr
			},
		}
		exit, stdout, _ := executeWithRecordingGateway(context.Background(), ModeMeta, []string{"--json", "logout", "--all", "--yes"}, false, gw)
		if exit != 3 {
			t.Fatalf("exit = %d, want 3; stdout=%q", exit, stdout)
		}
		env := decodeSingleEnvelope(t, []byte(stdout))
		assertEnvelopeXOR(t, env, false)
		if env["command"] != "logout.all" {
			t.Fatalf("command = %#v, want logout.all", env["command"])
		}
		errObj := objectField(t, env, "error")
		details := objectField(t, errObj, "details")
		logoutAll := objectField(t, details, "logout_all")
		items, ok := logoutAll["items"].([]any)
		if !ok || len(items) != 2 {
			t.Fatalf("expected 2 logout_all items, got %#v", logoutAll["items"])
		}
	})
}

func TestDoctorOfflineAndProbe(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "uninitialized", "config.yaml")

	t.Run("offline without config returns 0 with warn", func(t *testing.T) {
		gw := &recordingGateway{
			interfaces: []ipgw.Interface{{Name: "eth0", Index: 1, IP: netip.MustParseAddr("192.0.2.10")}},
		}
		var stdout, stderr bytes.Buffer
		exit := Execute(context.Background(), Options{
			Mode:       ModeMeta,
			Args:       []string{"--config", cfgPath, "--json", "doctor"},
			NewGateway: func(config.Paths) Gateway { return gw },
			Out:        &stdout,
			Err:        &stderr,
			Version:    "v1.8.0-test",
		})
		if exit != 0 {
			t.Fatalf("exit = %d, want 0; stdout=%q stderr=%q", exit, stdout.String(), stderr.String())
		}
		if gw.statusCalls != 0 {
			t.Fatalf("offline doctor must not call Status, got %d", gw.statusCalls)
		}
		env := decodeSingleEnvelope(t, stdout.Bytes())
		assertEnvelopeXOR(t, env, true)
		if env["command"] != "doctor" {
			t.Fatalf("command = %#v, want doctor", env["command"])
		}
	})

	t.Run("probe failure returns 3 with details.doctor", func(t *testing.T) {
		gw := &recordingGateway{
			interfaces: []ipgw.Interface{{Name: "eth0", Index: 1, IP: netip.MustParseAddr("192.0.2.10")}},
			statusFunc: func(context.Context, app.RequestOptions) (ipgw.Status, error) {
				return ipgw.Status{}, &ipgw.Error{Code: ipgw.CodeNetwork, Message: "unreachable", Retryable: true}
			},
		}
		var stdout, stderr bytes.Buffer
		exit := Execute(context.Background(), Options{
			Mode:       ModeMeta,
			Args:       []string{"--config", cfgPath, "--json", "doctor", "--probe"},
			NewGateway: func(config.Paths) Gateway { return gw },
			Out:        &stdout,
			Err:        &stderr,
			Version:    "v1.8.0-test",
		})
		if exit != 3 {
			t.Fatalf("exit = %d, want 3; stdout=%q", exit, stdout.String())
		}
		if gw.statusCalls != 1 {
			t.Fatalf("doctor --probe must call Status once, got %d", gw.statusCalls)
		}
		env := decodeSingleEnvelope(t, stdout.Bytes())
		assertEnvelopeXOR(t, env, false)
		errObj := objectField(t, env, "error")
		details := objectField(t, errObj, "details")
		doc := objectField(t, details, "doctor")
		if doc["probed"] != true {
			t.Fatalf("expected probed=true, got %#v", doc["probed"])
		}
	})
}

func TestProfileEditArgumentValidation(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")

	cases := []struct {
		name string
		args []string
	}{
		{name: "no change flags", args: []string{"--config", cfgPath, "--json", "profile", "edit", "campus"}},
		{name: "conflicting bind ip flags", args: []string{"--config", cfgPath, "--json", "profile", "edit", "campus", "--clear-bind-ip", "--network-bind-ip", "192.0.2.10"}},
		{name: "conflicting qr flags", args: []string{"--config", cfgPath, "--json", "profile", "edit", "campus", "--clear-qr-provider", "--qr-provider", "neu"}},
		{name: "forbidden password flag", args: []string{"--config", cfgPath, "--json", "profile", "edit", "campus", "--password", "secret"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gw := &recordingGateway{}
			var stdout, stderr bytes.Buffer
			exit := Execute(context.Background(), Options{
				Mode:       ModeMeta,
				Args:       tc.args,
				NewGateway: func(config.Paths) Gateway { return gw },
				Out:        &stdout,
				Err:        &stderr,
			})
			if exit != 2 {
				t.Fatalf("exit = %d, want 2; stdout=%q stderr=%q", exit, stdout.String(), stderr.String())
			}
			if strings.Contains(stdout.String(), "secret") {
				t.Fatalf("secret leaked in stdout: %q", stdout.String())
			}
		})
	}
}

func TestLogoutAllTTYConfirmationDeclinedReturns130(t *testing.T) {
	rFile, wFile, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer rFile.Close()
	_, _ = wFile.WriteString("n\n")
	_ = wFile.Close()

	gw := &recordingGateway{
		interfaces: []ipgw.Interface{{Name: "eth0", Index: 1, IP: netip.MustParseAddr("192.0.2.10")}},
	}
	var stdout, stderr bytes.Buffer
	exit := Execute(context.Background(), Options{
		Mode:       ModeMeta,
		Args:       []string{"logout", "--all"},
		NewGateway: func(config.Paths) Gateway { return gw },
		Input:      rFile,
		Out:        &stdout,
		Err:        &stderr,
		IsTTY:      true,
	})
	if exit != 130 {
		t.Fatalf("exit = %d, want 130; stdout=%q stderr=%q", exit, stdout.String(), stderr.String())
	}
	if gw.logoutAllCalls != 0 {
		t.Fatalf("declined logout --all must not call LogoutAll, got %d", gw.logoutAllCalls)
	}
}
