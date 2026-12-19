package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderBannerStylesWide(t *testing.T) {
	const version = "v1.8.0-test"
	for _, st := range []bannerStyle{bannerStylePixel, bannerStyleShade, bannerStyleASCII} {
		t.Run(string(st), func(t *testing.T) {
			var buf bytes.Buffer
			renderBannerWithStyle(&buf, palette{enabled: true}, version, 100, st)
			got := buf.String()
			if !strings.Contains(got, "38;2;") {
				t.Fatalf("expected 24-bit rainbow ANSI sequences for style %s", st)
			}
			if !strings.HasSuffix(got, "\n\n") {
				t.Fatalf("banner must end with a blank line")
			}
			lines := strings.Split(strings.TrimSuffix(got, "\n\n"), "\n")
			wantRows := 13
			if st == bannerStylePixel {
				wantRows = 12
			}
			if len(lines) != wantRows {
				t.Fatalf("got %d lines, want %d rows", len(lines), wantRows)
			}
			plainAll := stripANSI(got)
			if !strings.Contains(plainAll, "IPGW-Meta "+version+" · NEU Campus Network CLI") {
				t.Errorf("missing expected subtitle:\n%s", plainAll)
			}
			for _, line := range lines {
				if w := displayWidth(line); w > 100 {
					t.Errorf("wide banner line exceeded 100 cells (%d): %q", w, line)
				}
			}
		})
	}
}

func TestRenderBannerMediumAndNarrow(t *testing.T) {
	const version = "v1.8.0-test"
	var med bytes.Buffer
	renderBanner(&med, palette{enabled: true}, version, 74)
	medLines := strings.Split(strings.TrimSuffix(med.String(), "\n\n"), "\n")
	if len(medLines) != 7 {
		t.Fatalf("medium banner got %d lines, want 7", len(medLines))
	}

	var narrow bytes.Buffer
	renderBanner(&narrow, palette{enabled: true}, version, 40)
	narrowLines := strings.Split(strings.TrimSuffix(narrow.String(), "\n\n"), "\n")
	if len(narrowLines) != 1 {
		t.Fatalf("narrow banner got %d lines, want 1", len(narrowLines))
	}
	if plain := stripANSI(narrowLines[0]); plain != "IPGW-Meta "+version {
		t.Fatalf("narrow banner = %q, want %q", plain, "IPGW-Meta "+version)
	}
}

func TestRenderBannerDisabled(t *testing.T) {
	cases := []struct {
		name    string
		isTTY   bool
		mode    outputMode
		noColor string
		term    string
	}{
		{name: "non-TTY", isTTY: false, mode: outputHuman, term: "xterm"},
		{name: "NO_COLOR", isTTY: true, mode: outputHuman, noColor: "1", term: "xterm"},
		{name: "TERM=dumb", isTTY: true, mode: outputHuman, term: "dumb"},
		{name: "--json", isTTY: true, mode: outputJSON, term: "xterm"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", tc.noColor)
			t.Setenv("TERM", tc.term)

			var buf bytes.Buffer
			renderBanner(&buf, newPalette(tc.isTTY, tc.mode), "v1.8.0-test", 80)
			if buf.Len() != 0 {
				t.Fatalf("expected empty banner when disabled, got %q", buf.String())
			}
		})
	}
}

func TestExecuteBannerAndLogoCommand(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm")
	t.Setenv("COLUMNS", "100")
	configArgs := []string{"--config", filepath.Join(t.TempDir(), "uninitialized", "config.yaml")}
	ctx := context.Background()

	for _, command := range []string{"help", "doctor"} {
		t.Run(command+" human", func(t *testing.T) {
			args := append(configArgs, command)
			exit, stdout, stderr := executeWithRecordingGateway(ctx, ModeMeta, args, true, &recordingGateway{})
			if exit != 0 {
				t.Fatalf("exit = %d, want 0; stdout=%q stderr=%q", exit, stdout, stderr)
			}
			banner, _, ok := strings.Cut(stdout, "\n\n")
			if !ok || !strings.Contains(banner, "38;2;") || !strings.Contains(stripANSI(banner), "IPGW-Meta dev · NEU Campus Network CLI") {
				t.Fatalf("expected rainbow banner before command output: %q", stdout)
			}
		})
		t.Run(command+" JSON", func(t *testing.T) {
			args := append(configArgs, "--json", command)
			exit, stdout, stderr := executeWithRecordingGateway(ctx, ModeMeta, args, true, &recordingGateway{})
			if exit != 0 {
				t.Fatalf("exit = %d, want 0; stdout=%q stderr=%q", exit, stdout, stderr)
			}
			if strings.ContainsRune(stdout, '\x1b') || strings.Contains(stdout, "\\u001b") || strings.ContainsRune(stderr, '\x1b') {
				t.Fatalf("JSON mode emitted ANSI escapes: stdout=%q stderr=%q", stdout, stderr)
			}
			env := decodeSingleEnvelope(t, []byte(stdout))
			assertEnvelopeXOR(t, env, true)
		})
	}

	t.Run("logo --style all human", func(t *testing.T) {
		exit, stdout, stderr := executeWithRecordingGateway(ctx, ModeMeta, []string{"logo", "--style", "all"}, true, &recordingGateway{})
		if exit != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%q", exit, stderr)
		}
		for _, want := range []string{"Style A: pixel", "Style B: shade", "Style C: ascii"} {
			if !strings.Contains(stdout, want) {
				t.Fatalf("logo --style all missing %q", want)
			}
		}
	})

	t.Run("logo JSON is ANSI-free", func(t *testing.T) {
		exit, stdout, stderr := executeWithRecordingGateway(ctx, ModeMeta, []string{"--json", "logo", "--style", "shade"}, true, &recordingGateway{})
		if exit != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%q", exit, stderr)
		}
		if strings.ContainsRune(stdout, '\x1b') {
			t.Fatalf("logo JSON emitted ANSI escapes: %q", stdout)
		}
		env := decodeSingleEnvelope(t, []byte(stdout))
		assertEnvelopeXOR(t, env, true)
	})
}
