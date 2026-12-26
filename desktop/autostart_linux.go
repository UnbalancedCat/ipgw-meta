//go:build linux

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func linuxAutostartPath() (string, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfgDir, "autostart", "ipgw-meta.desktop"), nil
}

// Keep the system launcher and install-ui.sh in agreement. Exec quoting
// is decoded after the outer Desktop Entry string has been unescaped.
func linuxDesktopExec(exePath string) string {
	quote := func(arg string) string {
		arg = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "`", "\\`", "%", "%%").Replace(arg)
		arg = strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\r", `\r`, "\t", `\t`).Replace(arg)
		return `"` + arg + `"`
	}
	// GIO looks up the executable before expanding %% field escapes.
	// The Desktop Entry specification also excludes '=' from that field.
	if strings.ContainsAny(filepath.Dir(exePath), "%=") && filepath.Base(exePath) == "ipgw-gui" {
		return "/usr/bin/env -C " + quote(filepath.Dir(exePath)) + ` "./ipgw-gui"`
	}
	return quote(exePath)
}

func renderLinuxDesktopEntry(exePath string) []byte {
	return []byte(fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=%s
Comment=NEU Campus Network Gateway Client
Exec=%s
Terminal=false
X-GNOME-Autostart-enabled=true
`, autostartAppName, linuxDesktopExec(exePath)))
}

func isAutostartEnabled() (bool, error) {
	path, err := linuxAutostartPath()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func setAutostartEnabled(enabled bool) error {
	path, err := linuxAutostartPath()
	if err != nil {
		return err
	}
	if !enabled {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	exePath, err := resolvedExecutablePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, renderLinuxDesktopEntry(exePath), 0o644)
}
