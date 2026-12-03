package main

import (
	"bytes"
	"image/png"
	"testing"
)

func TestIconsRenderValidPNGs(t *testing.T) {
	if len(appIconPNG()) == 0 {
		t.Fatal("appIconPNG returned empty bytes")
	}
	if _, err := png.Decode(bytes.NewReader(appIconPNG())); err != nil {
		t.Fatalf("appIconPNG is not a valid PNG: %v", err)
	}

	states := []trayIconState{trayIconOffline, trayIconOnline, trayIconAlert}
	rendered := make([][]byte, 0, len(states))
	for _, st := range states {
		raw := renderTrayIconPNG(st)
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("tray icon state %d invalid PNG: %v", st, err)
		}
		if b := img.Bounds(); b.Dx() != 64 || b.Dy() != 64 {
			t.Fatalf("expected 64x64 tray icon, got %dx%d", b.Dx(), b.Dy())
		}
		rendered = append(rendered, raw)
	}

	if bytes.Equal(rendered[0], rendered[1]) {
		t.Fatal("expected offline and online tray icons to differ visually")
	}
	if bytes.Equal(rendered[1], rendered[2]) {
		t.Fatal("expected online and alert tray icons to differ visually")
	}
}
