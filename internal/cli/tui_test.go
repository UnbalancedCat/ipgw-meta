package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

func TestTUIPreflight(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		tty  bool
		term string
		want int
	}{
		{"piped", []string{"tui"}, false, "xterm", 2},
		{"dumb", []string{"tui"}, true, "dumb", 2},
		{"extra argument", []string{"tui", "start"}, true, "xterm", 2},
		{"unknown flag", []string{"tui", "--switch"}, true, "xterm", 2},
		{"JSON", []string{"tui", "--json"}, true, "xterm", 2},
		{"JSON without TTY", []string{"--output=json", "tui"}, false, "dumb", 2},
		{"short help", []string{"tui", "-h"}, false, "dumb", 0},
		{"long help", []string{"tui", "--help"}, false, "dumb", 0},
		{"topic help", []string{"help", "tui"}, false, "dumb", 0},
		{"JSON help", []string{"--json", "tui", "--help"}, false, "dumb", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TERM", tc.term)
			var out, diag bytes.Buffer
			code := Execute(t.Context(), Options{
				Mode: ModeMeta, Args: tc.args, Out: &out, Err: &diag, IsTTY: tc.tty,
				ResolvePaths: func() (config.Paths, error) {
					t.Fatal("preflight resolved user configuration")
					return config.Paths{}, nil
				},
				NewGateway: func(config.Paths) Gateway {
					t.Fatal("preflight constructed gateway")
					return nil
				},
				RunTUI: func(context.Context, TUIOptions) error {
					t.Fatal("preflight started a terminal session")
					return nil
				},
			})
			if code != tc.want {
				t.Fatalf("exit=%d, want %d", code, tc.want)
			}
			if preparseOutputMode(tc.args) == outputJSON {
				msg := decodeSingleEnvelope(t, out.Bytes())
				assertEnvelopeXOR(t, msg, tc.want == 0)
				if diag.Len() != 0 || bytes.ContainsRune(out.Bytes(), '\x1b') {
					t.Fatal("JSON output contained terminal diagnostics")
				}
				if tc.want == 0 {
					if msg["command"] != "help" || objectField(t, msg, "data")["topic"] != "tui" {
						t.Fatal("missing TUI help topic")
					}
				} else if msg["command"] != "tui" || objectField(t, msg, "error")["code"] != "invalid_argument" {
					t.Fatal("wrong TUI rejection")
				}
			} else if tc.want == 0 {
				if diag.Len() != 0 || !strings.Contains(out.String(), "ipgw-meta [global flags] tui") {
					t.Fatal("missing TUI help")
				}
			} else if out.Len() != 0 || diag.Len() == 0 {
				t.Fatal("expected a diagnostic on stderr only")
			}
		})
	}
}

func TestTUIDispatch(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "1")
	path := filepath.Join(t.TempDir(), "custom.yaml")
	paths := config.WithConfigPath(config.Paths{}, path)
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{"quit", nil, 0},
		{"canceled", context.Canceled, 130},
		{"internal error", errors.New(wireCanary), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, diag bytes.Buffer
			gw := &recordingGateway{}
			calls := 0
			code := Execute(t.Context(), Options{
				Mode: ModeMeta, IsTTY: true, Input: os.Stdin, Out: &out, Err: &diag, Version: "dev-test",
				Args: []string{"--config", path, "--profile", "campus", "tui", "--bind-ip", "192.0.2.10"},
				NewGateway: func(got config.Paths) Gateway {
					if got != paths {
						t.Fatal("gateway path override lost")
					}
					return gw
				},
				RunTUI: func(ctx context.Context, opts TUIOptions) error {
					calls++
					if ctx != t.Context() || opts.Gateway != gw || opts.Input != os.Stdin || opts.Output != &diag ||
						opts.Version != "dev-test" || opts.Profile != "campus" || opts.BindIP != "192.0.2.10" || opts.Paths != paths {
						t.Fatal("incorrect TUI runtime options")
					}
					return tc.err
				},
			})
			if calls != 1 || gw.totalCalls() != 0 || code != tc.want || out.Len() != 0 || strings.Contains(diag.String(), wireCanary) {
				t.Fatalf("calls=%d gateway=%d exit=%d", calls, gw.totalCalls(), code)
			}
		})
	}
}

func TestTUIIsOptInAndMetaOnly(t *testing.T) {
	for _, tc := range []struct {
		mode Mode
		args []string
		want int
	}{
		{ModeMeta, nil, 0},
		{ModeLegacy, []string{"tui"}, 2},
		{ModeLegacy, []string{"--help"}, 0},
	} {
		var out, diag bytes.Buffer
		gw := &recordingGateway{}
		code := Execute(t.Context(), Options{
			Mode: tc.mode, Args: tc.args, Out: &out, Err: &diag, IsTTY: true,
			Paths:      config.WithConfigPath(config.Paths{}, filepath.Join(t.TempDir(), "config.yaml")),
			NewGateway: func(config.Paths) Gateway { return gw },
			RunTUI: func(context.Context, TUIOptions) error {
				t.Fatal("unexpected TUI invocation")
				return nil
			},
		})
		if code != tc.want || strings.Contains(out.String(), "tui") || (tc.mode == ModeMeta && gw.statusCalls != 1) {
			t.Fatalf("mode=%s exit=%d status calls=%d", tc.mode, code, gw.statusCalls)
		}
	}
}
