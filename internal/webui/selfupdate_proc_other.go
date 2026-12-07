//go:build !windows

package webui

import (
	"os/exec"
	"syscall"
)

func configureDetachedLaunch(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
}
