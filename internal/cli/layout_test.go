package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestDisplayWidthHandlesASCIIAndCJKAndANSI(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
	}{
		{"ascii", "online", 6},
		{"cjk", "阶段1：下行0～10G，免费", 22}, // 6 CJK/fullwidth*2=12 + 6? wait verify below
		{"ansi", "\x1b[32monline\x1b[0m", 6},
		{"ansi_cjk", "\x1b[1;36m中文\x1b[0m!", 5},
	}
	// Exact width check for "阶段1：下行0～10G，免费":
	// 阶(2)+段(2)+1(1)+：(2)+下(2)+行(2)+0(1)+～(2)+1(1)+0(1)+G(1)+，(2)+免(2)+费(2) = 23
	cases[1].want = 23

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := displayWidth(tc.in); got != tc.want {
				t.Fatalf("displayWidth(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestPaletteRespectsTTYModeAndNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")

	if p := newPalette(true, outputHuman); !p.enabled {
		t.Fatal("expected palette enabled on TTY human mode")
	}
	if p := newPalette(false, outputHuman); p.enabled {
		t.Fatal("expected palette disabled on non-TTY")
	}
	if p := newPalette(true, outputJSON); p.enabled {
		t.Fatal("expected palette disabled on JSON mode")
	}

	t.Setenv("NO_COLOR", "1")
	if p := newPalette(true, outputHuman); p.enabled {
		t.Fatal("expected palette disabled when NO_COLOR is set")
	}

	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if p := newPalette(true, outputHuman); p.enabled {
		t.Fatal("expected palette disabled when TERM=dumb")
	}
}

func TestRenderTableOpenRightNoTrailingSpaces(t *testing.T) {
	var buf bytes.Buffer
	p := palette{enabled: false}
	headers := []string{"SID", "IP", "LOCATION"}
	rows := [][]string{
		{"1001", "10.0.0.1", "阶段1：下行0～10G，免费"},
		{"295912807", "219.216.65.174", "宿舍区"},
	}
	renderTable(&buf, p, headers, rows, nil)
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3:\n%s", len(lines), buf.String())
	}
	for i, line := range lines {
		if strings.HasSuffix(line, " ") {
			t.Fatalf("line %d has trailing space: %q", i, line)
		}
	}
	// Check column 2 starts at exact same index on every line.
	col2Idx := strings.Index(lines[0], "IP")
	if strings.Index(lines[1], "10.0.0.1") != col2Idx || strings.Index(lines[2], "219.216.65.174") != col2Idx {
		t.Fatalf("IP column misaligned:\n%s", buf.String())
	}
	col3Idx := strings.Index(lines[0], "LOCATION")
	if strings.Index(lines[1], "阶段1") != col3Idx || strings.Index(lines[2], "宿舍区") != col3Idx {
		t.Fatalf("LOCATION column misaligned:\n%s", buf.String())
	}
}

func TestRenderKVAlignsLabels(t *testing.T) {
	var buf bytes.Buffer
	renderKV(&buf, palette{}, []kvRow{
		{Label: "Username", Value: "alice"},
		{Label: "Online Sessions", Value: "2"},
	})
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2", len(lines))
	}
	if strings.Index(lines[0], "alice") != strings.Index(lines[1], "2") {
		t.Fatalf("KV values misaligned:\n%s", buf.String())
	}
}
