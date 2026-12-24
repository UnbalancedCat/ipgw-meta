package updater

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestProgressResize(t *testing.T) {
	for _, total := range []int64{10000000, -1} {
		var out bytes.Buffer
		cols := 120
		p := progressWriter{w: &out, label: "ipgw-meta-linux-amd64.tar.gz", written: 5000000, total: total, start: time.Now().Add(-time.Second), width: func() int { return cols }}
		for _, cols = range []int{120, 80, 40, 8, 2, 0, 80, 120} {
			out.Reset()
			p.render(false)
			s := strings.TrimPrefix(out.String(), "\r")
			if cols > 0 && len(s) >= cols || strings.ContainsAny(s, "\n\r") {
				t.Fatalf("%d: %q", cols, s)
			}
			if cols >= 40 && !strings.Contains(s, "MB/s") {
				t.Fatalf("lost speed %q", s)
			}
		}
		out.Reset()
		p.finish()
		if strings.Count(out.String(), "\n") != 1 || !strings.HasSuffix(out.String(), "\n") {
			t.Fatal(out.String())
		}
	}
}

func TestProgressClearsShorterSpeed(t *testing.T) {
	var out bytes.Buffer
	p := progressWriter{w: &out, width: func() int { return 80 }, label: "archive", total: -1, written: 10000000, start: time.Now().Add(-time.Second)}
	p.render(false)
	prev := out.Len()
	out.Reset()
	p.written = 500
	p.render(false)
	if out.Len() != prev || !strings.Contains(out.String(), " B/s") || !strings.HasSuffix(out.String(), " ") {
		t.Fatalf("uncleared frame %q", out.String())
	}
}
