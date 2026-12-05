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
