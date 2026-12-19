//go:build windows

package main

import (
	"syscall"
	"time"
)

const winSynchronizeAccess = 0x00100000

func waitForParentExit(pid int, timeout time.Duration) {
	if pid <= 0 || timeout <= 0 {
		return
	}
	handle, err := syscall.OpenProcess(winSynchronizeAccess, false, uint32(pid))
	if err != nil {
		// Process already exited or cannot be opened; proceed immediately.
		return
	}
	defer syscall.CloseHandle(handle)
	ms := uint32(timeout / time.Millisecond)
	_, _ = syscall.WaitForSingleObject(handle, ms)
}
