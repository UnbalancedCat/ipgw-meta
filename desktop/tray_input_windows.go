package main

import (
	"time"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

var (
	trayUser32             = windows.NewLazySystemDLL("user32.dll")
	trayGetDoubleClickTime = trayUser32.NewProc("GetDoubleClickTime")
	trayGetAsyncKeyState   = trayUser32.NewProc("GetAsyncKeyState")
	trayGetSystemMetrics   = trayUser32.NewProc("GetSystemMetrics")
)

func trayDoubleClickTime() time.Duration {
	millis, _, _ := trayGetDoubleClickTime.Call()
	if millis == 0 {
		millis = 500
	}
	return time.Duration(millis) * time.Millisecond
}

func trayLeftButtonDown() bool {
	const smSwapButton = 23
	button := uintptr(0x01) // VK_LBUTTON
	if swapped, _, _ := trayGetSystemMetrics.Call(smSwapButton); swapped != 0 {
		button = 0x02 // VK_RBUTTON is the primary button when swapped.
	}
	state, _, _ := trayGetAsyncKeyState.Call(button)
	return state&0x8000 != 0
}

func trayCursorPosition() (x, y int, ok bool) { return w32.GetCursorPos() }
