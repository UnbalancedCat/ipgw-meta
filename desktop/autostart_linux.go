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

func renderLinuxDesktopEntry(exePath string) []byte {
	escaped := strings.ReplaceAll(exePath, `"`, `\"`)
	return []byte(fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=%s
Comment=NEU Campus Network Gateway Client
Exec="%s"
Terminal=false
X-GNOME-Autostart-enabled=true
`, autostartAppName, escaped))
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
