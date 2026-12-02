package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	"golang.org/x/text/width"
)

type palette struct {
	enabled bool
}

func newPalette(isTTY bool, mode outputMode) palette {
	if !isTTY || mode != outputHuman {
		return palette{}
	}
	if os.Getenv("NO_COLOR") != "" {
		return palette{}
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("TERM")), "dumb") {
		return palette{}
	}
	return palette{enabled: true}
}

func (p palette) wrap(code, s string) string {
	if !p.enabled || s == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (p palette) bold(s string) string   { return p.wrap("1", s) }
func (p palette) dim(s string) string    { return p.wrap("2", s) }
func (p palette) red(s string) string    { return p.wrap("31", s) }
func (p palette) green(s string) string  { return p.wrap("32", s) }
func (p palette) yellow(s string) string { return p.wrap("33", s) }
func (p palette) cyan(s string) string   { return p.wrap("36", s) }

// stripANSI removes ANSI CSI escape sequences (e.g. SGR color codes) so
// display-width calculations measure only visible terminal cells.
func stripANSI(s string) string {
	if !strings.ContainsRune(s, '\x1b') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
				j++
			}
			if j < len(s) {
				i = j + 1
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// displayWidth computes the terminal cell width of s using Unicode East Asian
// Width rules while ignoring ANSI escape sequences and zero-width marks.
func displayWidth(s string) int {
	plain := stripANSI(s)
	total := 0
	for _, r := range plain {
		if r == '\r' || r == '\n' {
			continue
		}
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) || unicode.IsControl(r) {
			continue
		}
		switch width.LookupRune(r).Kind() {
		case width.EastAsianWide, width.EastAsianFullwidth:
			total += 2
		default:
			total++
		}
	}
	return total
}

func padRight(s string, targetWidth int) string {
	w := displayWidth(s)
	if w >= targetWidth {
		return s
	}
	return s + strings.Repeat(" ", targetWidth-w)
}

func padLeft(s string, targetWidth int) string {
	w := displayWidth(s)
	if w >= targetWidth {
		return s
	}
	return strings.Repeat(" ", targetWidth-w) + s
}

type kvRow struct {
	Label string
	Value string
}

// renderKV writes a left-aligned key-value block with pure ASCII labels and
// values on the right so CJK values at line end never shift surrounding layout.
func renderKV(w io.Writer, p palette, rows []kvRow) {
	maxLabel := 0
	for _, row := range rows {
		if lw := displayWidth(row.Label) + 1; lw > maxLabel { // +1 for ':'
			maxLabel = lw
		}
	}
	for _, row := range rows {
		labelWithColon := row.Label + ":"
		paddedLabel := padRight(labelWithColon, maxLabel)
		if p.enabled {
			paddedLabel = p.dim(paddedLabel)
		}
		_, _ = fmt.Fprintf(w, "%s  %s\n", paddedLabel, row.Value)
	}
}

// renderTable writes an open-right borderless table (gh/docker style):
//   - No vertical borders or right border, avoiding CJK non-2:1 font drift.
//   - 2-space column gutter.
//   - Last column is never right-padded, avoiding trailing whitespace.
func renderTable(w io.Writer, p palette, headers []string, rows [][]string, rightAlign []bool) {
	if len(headers) == 0 {
		return
	}
	colCount := len(headers)
	widths := make([]int, colCount)
	for i, h := range headers {
		widths[i] = displayWidth(h)
	}
	for _, row := range rows {
		for i := 0; i < colCount && i < len(row); i++ {
			if cw := displayWidth(row[i]); cw > widths[i] {
				widths[i] = cw
			}
		}
	}

	writeRow := func(cells []string, isHeader bool) {
		var line strings.Builder
		for i := 0; i < colCount; i++ {
			cell := ""
			if i < len(cells) {
				cell = cells[i]
			}
			isLast := i == colCount-1
			alignRight := i < len(rightAlign) && rightAlign[i]

			var formatted string
			switch {
			case isLast && !alignRight:
				formatted = cell
			case alignRight:
				formatted = padLeft(cell, widths[i])
			default:
				formatted = padRight(cell, widths[i])
			}
			if isHeader {
				formatted = p.bold(p.dim(formatted))
			}
			if i > 0 {
				line.WriteString("  ")
			}
			line.WriteString(formatted)
		}
		_, _ = fmt.Fprintln(w, strings.TrimRight(line.String(), " "))
	}

	writeRow(headers, true)
	for _, row := range rows {
		writeRow(row, false)
	}
}

// ttyProgress prints a transient status line on stderr when running in an
// interactive human TTY. Call clearTTYProgress before writing final output.
func (r commandRuntime) ttyProgress(format string, args ...any) {
	if !r.isTTY || r.render.mode != outputHuman {
		return
	}
	msg := fmt.Sprintf(format, args...)
	p := r.palette()
	_, _ = fmt.Fprintf(r.render.err, "\r\x1b[K%s", p.dim(msg))
}

func (r commandRuntime) clearTTYProgress() {
	if !r.isTTY || r.render.mode != outputHuman {
		return
	}
	_, _ = fmt.Fprint(r.render.err, "\r\x1b[K")
}
