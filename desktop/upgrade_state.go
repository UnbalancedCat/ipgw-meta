package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
)

// A best-effort UI hint only. The installer independently identifies the
// running process. No account, executable path or session data goes here.
func markTrayOnly(hidden bool) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		return
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return
	}
	dir := filepath.Join(cache, "ipgw-meta")
	path := filepath.Join(dir, "tray-"+strconv.Itoa(os.Getpid()))
	if !hidden {
		_ = os.Remove(path)
		return
	}
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err == nil {
		_ = f.Close()
	}
}
