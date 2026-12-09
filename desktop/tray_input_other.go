//go:build !windows

package main

import "time"

func trayDoubleClickTime() time.Duration { return 0 }

func trayLeftButtonDown() bool { return false }

func trayCursorPosition() (int, int, bool) { return 0, 0, false }
