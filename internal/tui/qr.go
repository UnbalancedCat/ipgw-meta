package tui

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"rsc.io/qr"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
)

// Only the current frame owns the transient bitmap. Neither the original
// prompt nor the encoder's errors are retained in the UI.
type qrFrame struct {
	code      *qr.Code
	provider  ipgw.QRProvider
	expiresAt time.Time
}

func newQRFrame(prompt ipgw.QRCodePrompt) (*qrFrame, error) {
	if prompt.Payload == "" || prompt.ExpiresAt.IsZero() ||
		(prompt.Provider != ipgw.QRProviderNEU && prompt.Provider != ipgw.QRProviderWeChat) {
		return nil, errors.New("invalid QR prompt")
	}
	code, err := qr.Encode(prompt.Payload, qr.L)
	if err != nil {
		return nil, errors.New("cannot encode QR prompt")
	}
	return &qrFrame{code: code, provider: prompt.Provider, expiresAt: prompt.ExpiresAt}, nil
}

func (q *qrFrame) expired(now time.Time) bool { return !now.Before(q.expiresAt) }

func (q *qrFrame) render(width, height int, now time.Time, blocks bool) string {
	if width < 1 || height < 1 {
		return ""
	}
	if q.expired(now) {
		return ansi.Truncate("QR expired   [Esc] Back", width, "")
	}
	provider := "NEU / 智慧东大 App"
	if q.provider == ipgw.QRProviderWeChat {
		provider = "WeChat / 企业微信或微信"
	}
	seconds := 1 + (q.expiresAt.Sub(now)-1)/time.Second
	title := fmt.Sprintf("%3ds %s", seconds, provider)
	keys := "[B] Blocks   [Esc] Cancel"
	const quiet = 4
	size := q.code.Size + 2*quiet
	cols, rows, step := size, (size+1)/2, 2
	if blocks {
		cols, rows, step = 2*size, size, 1
		keys = "[B] Half   [Esc] Cancel"
	}
	// A single heading saves one row on standard 80x24 terminals. Reserve
	// both rows when the channel name and controls cannot fit side by side.
	header := keys + "   " + title
	needCols, needRows := max(cols, ansi.StringWidth(header)), rows+1
	if needCols > max(cols, width) {
		header = title + "\n" + keys
		needCols = max(cols, ansi.StringWidth(title), ansi.StringWidth(keys))
		needRows++
	}
	if width < needCols || height < needRows {
		message := ansi.Truncate(fmt.Sprintf("Resize to %dx%d", needCols, needRows), width, "")
		if height >= 3 {
			message += "\n" + ansi.Truncate(title, width, "")
		}
		if height >= 2 {
			message += "\n" + ansi.Truncate(keys, width, "")
		}
		return message
	}
	var b strings.Builder
	b.WriteString(header)
	indent := strings.Repeat(" ", (width-cols)/2)
	color := os.Getenv("NO_COLOR") == ""
	for y := -quiet; y < q.code.Size+quiet; y += step {
		b.WriteByte('\n')
		b.WriteString(indent)
		if blocks {
			q.writeBlocks(&b, y, quiet, color)
			continue
		}
		if color {
			b.WriteString("\x1b[97;40m")
		}
		for x := -quiet; x < q.code.Size+quiet; x++ {
			top, bottom := q.code.Black(x, y), q.code.Black(x, y+1)
			switch {
			case top && bottom:
				b.WriteByte(' ')
			case top:
				b.WriteRune('▄')
			case bottom:
				b.WriteRune('▀')
			default:
				b.WriteRune('█')
			}
		}
		if color {
			b.WriteString("\x1b[0m")
		}
	}
	return b.String()
}

func (q *qrFrame) writeBlocks(b *strings.Builder, y, quiet int, color bool) {
	white, black := "\x1b[107m", "\x1b[40m"
	if !color {
		white, black = "\x1b[7m", "\x1b[27m"
	}
	var previous bool
	for x := -quiet; x < q.code.Size+quiet; x++ {
		dark := q.code.Black(x, y)
		if x == -quiet || dark != previous {
			if dark {
				b.WriteString(black)
			} else {
				b.WriteString(white)
			}
			previous = dark
		}
		b.WriteString("  ")
	}
	b.WriteString("\x1b[0m")
}
