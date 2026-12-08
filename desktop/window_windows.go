//go:build windows

package main

import (
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var (
	user32DLL      = syscall.NewLazyDLL("user32.dll")
	releaseCapture = user32DLL.NewProc("ReleaseCapture")
	postMessageW   = user32DLL.NewProc("PostMessageW")
)

const (
	wmNCLButtonDown = 0x00A1
	htCaption       = 2
	htLeft          = 10
	htRight         = 11
	htTop           = 12
	htTopLeft       = 13
	htTopRight      = 14
	htBottom        = 15
	htBottomLeft    = 16
	htBottomRight   = 17
)

func nativeStartDrag(win *application.WebviewWindow) {
	if win == nil {
		return
	}
	nativeWin := win.NativeWindow()
	if nativeWin == nil {
		return
	}
	hwnd := uintptr(nativeWin)
	application.InvokeSync(func() {
		_, _, _ = releaseCapture.Call()
		_, _, _ = postMessageW.Call(hwnd, wmNCLButtonDown, htCaption, 0)
	})
}

func nativeStartResize(win *application.WebviewWindow, edge string) {
	if win == nil {
		return
	}
	nativeWin := win.NativeWindow()
	if nativeWin == nil {
		return
	}
	var ht uintptr
	switch edge {
	case "w":
		ht = htLeft
	case "e":
		ht = htRight
	case "n":
		ht = htTop
	case "nw":
		ht = htTopLeft
	case "ne":
		ht = htTopRight
	case "s":
		ht = htBottom
	case "sw":
		ht = htBottomLeft
	case "se":
		ht = htBottomRight
	default:
		return
	}
	hwnd := uintptr(nativeWin)
	application.InvokeSync(func() {
		_, _, _ = releaseCapture.Call()
		_, _, _ = postMessageW.Call(hwnd, wmNCLButtonDown, ht, 0)
	})
}
