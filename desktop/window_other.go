//go:build !windows

package main

import "unsafe"

func nativeStartDrag(_ unsafe.Pointer)          {}
func nativeStartResize(_ unsafe.Pointer, _ string) {}
