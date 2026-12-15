package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"rsc.io/qr"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
)

func TestQRFrameLifetime(t *testing.T) {
	now := time.Unix(1800000000, 0)
	prompt := ipgw.QRCodePrompt{
		Provider: ipgw.QRProviderNEU, Payload: strings.Repeat("X", 8),
		ExpiresAt: now.Add(1500 * time.Millisecond),
	}
	q, err := newQRFrame(prompt)
	if err != nil {
		t.Fatal("synthetic prompt rejected")
	}
	for _, tc := range []struct {
		after time.Duration
		want  string
	}{
		{0, "2s"},
		{time.Second, "1s"},
		{1500 * time.Millisecond, "expired"},
	} {
		at := now.Add(tc.after)
		got := q.render(80, 24, at, false)
		if strings.Contains(got, prompt.Payload) || !strings.Contains(got, tc.want) {
			t.Fatal("invalid QR text")
		}
		if tc.want == "expired" {
			if !q.expired(at) || strings.ContainsAny(got, "█▀▄") {
				t.Fatal("expired bitmap remained visible")
			}
		} else if q.expired(at) || !strings.Contains(got, "智慧东大") || !strings.Contains(got, "NEU") {
			t.Fatal("missing provider")
		}
	}
	for _, payload := range []string{"", strings.Repeat("X", 5000)} {
		prompt.Payload = payload
		if frame, err := newQRFrame(prompt); err == nil || frame != nil || (payload != "" && strings.Contains(err.Error(), payload)) {
			t.Fatal("invalid prompt was not safely rejected")
		}
	}
}

func TestQRFrameGeometry(t *testing.T) {
	now := time.Unix(1800000000, 0)
	// A synthetic 21-module square. The first pair of rows exercises every
	// half-cell combination, including the white area surrounding the bitmap.
	code := &qr.Code{Size: 21, Stride: 3, Bitmap: make([]byte, 63)}
	code.Bitmap[0], code.Bitmap[3] = 0xc0, 0x60
	q := &qrFrame{code: code, provider: ipgw.QRProviderWeChat, expiresAt: now.Add(time.Minute)}
	for _, noColor := range []string{"1", ""} {
		t.Setenv("NO_COLOR", noColor)
		for _, blocks := range []bool{false, true} {
			for _, size := range [][2]int{{0, 0}, {1, 1}, {28, 30}, {29, 17}, {40, 12}, {58, 30}, {80, 24}, {100, 44}} {
				w, h := size[0], size[1]
				text := q.render(w, h, now, blocks)
				if h > 0 && strings.Count(text, "\n") >= h {
					t.Fatalf("QR height overflow at %dx%d", w, h)
				}
				for _, line := range strings.Split(text, "\n") {
					if ansi.StringWidth(line) > w {
						t.Fatalf("QR width overflow at %dx%d", w, h)
					}
				}
			}
		}
		half := q.render(29, 17, now, false)
		lines := strings.Split(ansi.Strip(half), "\n")
		if len(lines) != 17 || !strings.Contains(lines[0], "企业微信或微信") || !strings.Contains(lines[1], "[Esc]") ||
			lines[2] != strings.Repeat("█", 29) || lines[3] != lines[2] || lines[16] != lines[2] ||
			lines[4] != "████▄ ▀"+strings.Repeat("█", 22) {
			t.Fatal("incorrect half-block orientation, border or channel label")
		}
		if noColor != "" && strings.ContainsRune(half, '\x1b') {
			t.Fatal("half-block QR used color in monochrome mode")
		}
		full := q.render(58, 30, now, true)
		pattern := "\x1b[107m        \x1b[40m    \x1b[107m"
		if noColor != "" {
			pattern = "\x1b[7m        \x1b[27m    \x1b[7m"
		}
		if !strings.Contains(full, pattern) || !strings.Contains(full, "[B] Half") {
			t.Fatal("double-space QR lost its contrast or border")
		}
		for _, small := range []string{q.render(57, 30, now, true), q.render(58, 29, now, true)} {
			if !strings.Contains(small, "58x30") || strings.ContainsAny(small, "\x1b█▀▄") {
				t.Fatal("partial QR displayed or missing resize guidance")
			}
		}
	}
}
