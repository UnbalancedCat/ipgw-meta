package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/updater"
)

type stubUpdater struct {
	checkRes updater.CheckResult
	checkErr error
	applyRes updater.ApplyResult
	applyErr error
	checks   int
	applies  int
}

func (s *stubUpdater) Check(context.Context) (updater.CheckResult, error) {
	s.checks++
	return s.checkRes, s.checkErr
}

func (s *stubUpdater) Apply(context.Context, updater.CheckResult) (updater.ApplyResult, error) {
	s.applies++
	return s.applyRes, s.applyErr
}

func TestUpdateCommandModesAndGuards(t *testing.T) {
	avail := updater.CheckResult{
		CurrentVersion:  "v1.4.0",
		LatestVersion:   "v1.5.0",
		UpdateAvailable: true,
		Platform:        "windows-amd64",
		AssetName:       "ipgw-meta-windows-amd64.zip",
	}
	applied := updater.ApplyResult{
		Outcome:        "updated",
		CurrentVersion: "v1.4.0",
		TargetVersion:  "v1.5.0",
		Platform:       "windows-amd64",
		Layout:         "standalone",
		UpdatedEntries: 3,
	}

	t.Run("meta update --check --json", func(t *testing.T) {
		up := &stubUpdater{checkRes: avail}
		gw := &recordingGateway{}
		var stdout, stderr bytes.Buffer
		exit := Execute(context.Background(), Options{
			Mode:       ModeMeta,
			Args:       []string{"update", "--check", "--json"},
			NewGateway: func(config.Paths) Gateway { return gw },
			Updater:    up,
			Out:        &stdout,
			Err:        &stderr,
		})
		if exit != 0 || up.checks != 1 || up.applies != 0 || gw.totalCalls() != 0 {
			t.Fatalf("exit=%d checks=%d applies=%d gw=%d stderr=%q", exit, up.checks, up.applies, gw.totalCalls(), stderr.String())
		}
		env := decodeSingleEnvelope(t, stdout.Bytes())
		if env["command"] != "update" || env["ok"] != true {
			t.Fatalf("unexpected envelope: %#v", env)
		}
	})

	t.Run("non-TTY update without --yes fails with exit 2", func(t *testing.T) {
		up := &stubUpdater{checkRes: avail}
		var stdout, stderr bytes.Buffer
		exit := Execute(context.Background(), Options{
			Mode:       ModeMeta,
			Args:       []string{"update"},
			NewGateway: func(config.Paths) Gateway { return &recordingGateway{} },
			Updater:    up,
			IsTTY:      false,
			Out:        &stdout,
			Err:        &stderr,
		})
		if exit != 2 || up.checks != 0 || up.applies != 0 {
			t.Fatalf("exit=%d checks=%d applies=%d", exit, up.checks, up.applies)
		}
	})

	for _, mode := range []Mode{ModeMeta, ModeLegacy} {
		t.Run(string(mode)+" update -y applies update", func(t *testing.T) {
			up := &stubUpdater{checkRes: avail, applyRes: applied}
			var stdout, stderr bytes.Buffer
			exit := Execute(context.Background(), Options{
				Mode:       mode,
				Args:       []string{"update", "-y"},
				NewGateway: func(config.Paths) Gateway { return &recordingGateway{} },
				Updater:    up,
				Out:        &stdout,
				Err:        &stderr,
			})
			if exit != 0 || up.checks != 1 || up.applies != 1 || !strings.Contains(stdout.String(), "v1.5.0") {
				t.Fatalf("exit=%d checks=%d applies=%d stdout=%q stderr=%q", exit, up.checks, up.applies, stdout.String(), stderr.String())
			}
		})
	}

	t.Run("legacy update --check reuses updater", func(t *testing.T) {
		up := &stubUpdater{checkRes: avail}
		var stdout, stderr bytes.Buffer
		exit := Execute(context.Background(), Options{
			Mode:       ModeLegacy,
			Args:       []string{"update", "--check"},
			NewGateway: func(config.Paths) Gateway { return &recordingGateway{} },
			Updater:    up,
			Out:        &stdout,
			Err:        &stderr,
		})
		if exit != 0 || up.checks != 1 || up.applies != 0 || !strings.Contains(stdout.String(), "update_available") {
			t.Fatalf("exit=%d stdout=%q stderr=%q", exit, stdout.String(), stderr.String())
		}
	})

	t.Run("checksum mismatch maps to exit 6 protocol_changed", func(t *testing.T) {
		up := &stubUpdater{checkRes: avail, applyErr: updater.ErrChecksumMismatch}
		var stdout, stderr bytes.Buffer
		exit := Execute(context.Background(), Options{
			Mode:       ModeMeta,
			Args:       []string{"update", "-y", "--json"},
			NewGateway: func(config.Paths) Gateway { return &recordingGateway{} },
			Updater:    up,
			Out:        &stdout,
			Err:        &stderr,
		})
		if exit != 6 {
			t.Fatalf("exit=%d, want 6; stdout=%q", exit, stdout.String())
		}
	})

	t.Run("update -h shows help without touching updater", func(t *testing.T) {
		up := &stubUpdater{}
		var stdout, stderr bytes.Buffer
		exit := Execute(context.Background(), Options{
			Mode:       ModeMeta,
			Args:       []string{"update", "-h"},
			NewGateway: func(config.Paths) Gateway { return &recordingGateway{} },
			Updater:    up,
			Out:        &stdout,
			Err:        &stderr,
		})
		if exit != 0 || up.checks != 0 || !strings.Contains(stdout.String(), "--check") {
			t.Fatalf("exit=%d checks=%d stdout=%q", exit, up.checks, stdout.String())
		}
	})
}

func TestUpdateErrorClassification(t *testing.T) {
	for _, tc := range []struct {
		err   error
		code  string
		retry bool
	}{
		{&os.PathError{Op: "open", Path: "private-path", Err: os.ErrPermission}, "config", false},
		{errors.New("network offline"), "network", true},
		{updater.ErrChecksumMismatch, "protocol_changed", false},
	} {
		var out, stderr bytes.Buffer
		stub := &stubUpdater{checkRes: updater.CheckResult{UpdateAvailable: true}, applyErr: tc.err}
		exit := Execute(context.Background(), Options{
			Mode:       ModeMeta,
			Args:       []string{"update", "-y", "--json"},
			NewGateway: func(config.Paths) Gateway { return &recordingGateway{} },
			Updater:    stub, Out: &out, Err: &stderr,
		})
		env := decodeSingleEnvelope(t, out.Bytes())
		failure, ok := env["error"].(map[string]any)
		if exit == 0 || (tc.code == "config" && exit != 2) || !ok || failure["code"] != tc.code || failure["retryable"] != tc.retry ||
			strings.Contains(out.String(), "private-path") || stderr.Len() != 0 {
			t.Fatalf("exit %d: %s %s", exit, out.String(), stderr.String())
		}
	}
}
