package tui

import (
	"fmt"
	"strings"
	"time"
)

const refreshPeriod = 30 * time.Second
const slots = 30

type sample struct {
	tick        int64
	ms          int64
	ok, present bool
}
type history [slots]sample

// A wall-clock slot is overwritten on manual refresh. A missing observation
// must never look like either zero latency or a failed request.
func (h *history) add(now time.Time, d time.Duration, ok bool) {
	tick := now.Unix() / int64(refreshPeriod/time.Second)
	h[tick%slots] = sample{tick, d.Milliseconds(), ok, true}
}

func (s *screen) graph() []string {
	end := s.now.Unix() / int64(refreshPeriod/time.Second)
	var points [slots]sample
	var peak int64
	last := "--"
	any := false
	for i := range points {
		tick := end - slots + 1 + int64(i)
		if tick < 0 {
			continue
		}
		p := s.samples[tick%slots]
		if p.present && p.tick == tick {
			points[i] = p
			if !p.ok {
				last = "failed"
				continue
			}
			any = true
			last = fmt.Sprintf("%d ms", p.ms)
			peak = max(p.ms, peak)
		}
	}
	title := s.paint(cyan, "GATEWAY QUERY")
	if !any && last == "failed" {
		title += "   Last failed"
	} else if !any {
		title += "   Waiting for samples"
	} else {
		title += fmt.Sprintf("   Last %s    Peak %d ms    15 min", last, peak)
	}
	if s.width < 65 && any {
		return []string{s.paint(cyan, "GATEWAY QUERY / 15 min"), fmt.Sprintf("  Last %s  Peak %d ms", last, peak)}
	}
	if s.compact() || s.plot == 2 {
		return []string{title}
	}
	rows := 4
	if s.height < 26 {
		rows = 3
	}
	step := max(int64(1), (peak+int64(rows)-1)/int64(rows))
	// Widen the plot without inventing intermediate observations. Leave a
	// whole slot blank at each missing reading and never bridge a failure.
	stride := min(4, (s.width-12)/slots)
	gutter := strings.Repeat(" ", stride-1)
	lines := []string{title}
	for y := rows - 1; y >= 0; y-- {
		var b strings.Builder
		fmt.Fprintf(&b, "%6d | ", int64(y+1)*step)
		for i, p := range points {
			if i > 0 {
				prev := points[i-1]
				if s.plot == 0 && p.ok && prev.ok {
					from, to := int(max(prev.ms-1, 0)/step), int(max(p.ms-1, 0)/step)
					mid := (from + to) / 2
					switch {
					case y == from && y == to:
						b.WriteString(strings.Repeat("-", stride-1))
					case y == mid && to > from:
						b.WriteString("/" + gutter[1:])
					case y == mid && to < from:
						b.WriteString("\\" + gutter[1:])
					default:
						b.WriteString(gutter)
					}
				} else {
					b.WriteString(gutter)
				}
			}
			switch {
			case !p.present:
				b.WriteByte(' ')
			case !p.ok:
				if y == 0 {
					b.WriteString(s.paint(red, "x"))
				} else {
					b.WriteByte(' ')
				}
			case s.plot == 1:
				n := min(8, max(0, int((p.ms*8+step-1)/step)-y*8))
				if y == 0 {
					n = max(1, n)
				}
				b.WriteRune([]rune(" ▁▂▃▄▅▆▇█")[n])
			case int(max(p.ms-1, 0)/step) == y:
				b.WriteByte('*')
			default:
				b.WriteByte(' ')
			}
		}
		lines = append(lines, s.paint(teal, b.String()))
	}
	return append(lines, s.paint(gray, "    ms   -15m"+strings.Repeat(" ", (slots-1)*stride-6)+"now"))
}
