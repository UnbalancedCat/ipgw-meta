//go:build linux || darwin

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestUpgradeHintTracksMainWindowNotQuickPanel(t *testing.T) {
	controller := &desktopWindowController{
		main:         &testDesktopFrame{visible: true},
		tray:         &testDesktopFrame{},
		positionTray: func() {},
		upgrade:      upgradeHint{cache: t.TempDir(), name: "tray-42", start: "12345"},
	}
	marker := filepath.Join(controller.upgrade.cache, "ipgw-meta", "upgrade", controller.upgrade.name)
	controller.hideToTray()
	controller.showQuick()
	if _, err := os.Stat(marker); err != nil || controller.main.IsVisible() || !controller.tray.IsVisible() {
		t.Fatalf("quick panel must keep the tray-only hint, err=%v", err)
	}
	controller.showMain()
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) || !controller.main.IsVisible() {
		t.Fatalf("showing the main window must clear the hint, err=%v", err)
	}
}
