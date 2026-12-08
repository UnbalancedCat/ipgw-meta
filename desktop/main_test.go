package main

import "testing"

func TestShouldStartHidden(t *testing.T) {
	for _, tc := range []struct{ show, minimized, silent, hidden bool }{
		{false, false, false, false},
		{false, false, true, true},
		{false, true, false, true},
		{false, true, true, true},
		{true, false, false, false},
		{true, false, true, false},
		{true, true, false, false},
		{true, true, true, false},
	} {
		if got := shouldStartHidden(tc.show, tc.minimized, tc.silent); got != tc.hidden {
			t.Errorf("shouldStartHidden(%t, %t, %t) = %t, want %t", tc.show, tc.minimized, tc.silent, got, tc.hidden)
		}
	}
}

func TestWailsResizeBorder(t *testing.T) {
	valid := map[string]string{
		"n":  "n-resize",
		"s":  "s-resize",
		"w":  "w-resize",
		"e":  "e-resize",
		"nw": "nw-resize",
		"ne": "ne-resize",
		"sw": "sw-resize",
		"se": "se-resize",
	}
	for edge, want := range valid {
		got, ok := wailsResizeBorder(edge)
		if !ok || got != want {
			t.Errorf("wailsResizeBorder(%q) = (%q, %t), want (%q, true)", edge, got, ok, want)
		}
	}
	for _, invalid := range []string{"", "top", "n-resize", "center", "NW"} {
		if got, ok := wailsResizeBorder(invalid); ok || got != "" {
			t.Errorf("wailsResizeBorder(%q) = (%q, %t), want (\"\", false)", invalid, got, ok)
		}
	}
}
