//go:build linux

package main

import (
	"strings"
	"testing"
)

func TestLinuxAutostartDesktopCommand(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{"/usr/bin/ipgw-gui", `"/usr/bin/ipgw-gui"`},
		{"/tmp/app folder/客户端/ipgw-gui", `"/tmp/app folder/客户端/ipgw-gui"`},
		{`/tmp/gui "$x" \path & (v1)/ipgw-gui`, `"/tmp/gui \\"\\$x\\" \\\\path & (v1)/ipgw-gui"`},
		{"/tmp/`test`/ipgw-gui", "\"/tmp/\\\\`test\\\\`/ipgw-gui\""},
		{"/tmp/new\nline\tend\r/ipgw-gui", `"/tmp/new\nline\tend\r/ipgw-gui"`},
		{"/tmp/GUI 100%u=v1/ipgw-gui", `/usr/bin/env -C "/tmp/GUI 100%%u=v1" "./ipgw-gui"`},
	} {
		content := string(renderLinuxDesktopEntry(tc.path))
		line := "Exec=" + tc.want + "\n"
		if strings.Count(content, "\nExec=") != 1 || !strings.Contains(content, "\n"+line) {
			t.Errorf("entry for %q should contain a single %q, got %q", tc.path, line, content)
		}
	}
}
