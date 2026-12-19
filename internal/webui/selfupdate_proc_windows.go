//go:build windows

package webui

import (
	"os/exec"
	"syscall"
)

const (
	winDetachedProcess        = 0x00000008
	winCreateNewProcessGroup  = 0x00000200
)

func configureDetachedLaunch(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: winCreateNewProcessGroup | winDetachedProcess,
	}
}
