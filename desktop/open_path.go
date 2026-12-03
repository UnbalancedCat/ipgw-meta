package main

import (
	"fmt"
	"os/exec"
	"runtime"
)

func openLocalPath(path string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", path).Start()
	case "darwin":
		return exec.Command("open", path).Start()
	case "linux":
		return exec.Command("xdg-open", path).Start()
	default:
		return fmt.Errorf("opening local paths is not supported on %s", runtime.GOOS)
	}
}
