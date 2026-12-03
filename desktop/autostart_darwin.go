//go:build darwin

package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
)

func darwinPlistPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", autostartBundle+".plist"), nil
}

func renderDarwinPlist(exePath string) ([]byte, error) {
	var escaped bytes.Buffer
	if err := xml.EscapeText(&escaped, []byte(exePath)); err != nil {
		return nil, err
	}
	content := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>` + autostartBundle + `</string>
  <key>ProgramArguments</key>
  <array>
    <string>` + escaped.String() + `</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
</dict>
</plist>
`
	return []byte(content), nil
}

func isAutostartEnabled() (bool, error) {
	path, err := darwinPlistPath()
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
	path, err := darwinPlistPath()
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
	data, err := renderDarwinPlist(exePath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
