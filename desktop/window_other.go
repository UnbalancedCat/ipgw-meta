//go:build !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func nativeStartDrag(win *application.WebviewWindow) {
	if win == nil {
		return
	}
	win.HandleMessage("wails:drag")
}

func nativeStartResize(win *application.WebviewWindow, edge string) {
	if win == nil {
		return
	}
	border, ok := wailsResizeBorder(edge)
	if !ok {
		return
	}
	win.HandleMessage("wails:resize:" + border)
}
