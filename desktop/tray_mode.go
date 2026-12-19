package main

import (
	"context"
	"errors"
	"runtime"
	"sync"

	"github.com/UnbalancedCat/ipgw-meta/internal/webui"
)

type desktopTrayModeController struct {
	mu                sync.Mutex
	store             *webui.StateStore
	mode              webui.TrayMode
	gnomeHost         bool
	onEffectiveChange func(compat bool)
}

func newDesktopTrayModeController(onEffectiveChange func(compat bool)) *desktopTrayModeController {
	if runtime.GOOS != "linux" {
		return nil
	}
	return &desktopTrayModeController{mode: webui.TrayModeAuto, onEffectiveChange: onEffectiveChange}
}

// SetStore loads local settings before the native tray is initialized.
func (c *desktopTrayModeController) SetStore(store *webui.StateStore) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store = store
	c.mode = store.DesktopTrayMode()
}

func (c *desktopTrayModeController) Run(ctx context.Context) {
	go watchTrayHost(ctx, c.setGNOMEHost)
}

func (c *desktopTrayModeController) Compatibility() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.compatibilityLocked()
}

func (c *desktopTrayModeController) compatibilityLocked() bool {
	return c.mode == webui.TrayModeMainWindow || (c.mode == webui.TrayModeAuto && c.gnomeHost)
}

func (c *desktopTrayModeController) Status() webui.TrayModeStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.statusLocked()
}

func (c *desktopTrayModeController) statusLocked() webui.TrayModeStatus {
	effective := webui.TrayModePopover
	if c.compatibilityLocked() {
		effective = webui.TrayModeMainWindow
	}
	return webui.TrayModeStatus{Available: true, Mode: c.mode, Effective: effective}
}

func (c *desktopTrayModeController) SetMode(mode webui.TrayMode) (webui.TrayModeStatus, error) {
	c.mu.Lock()
	if c.store == nil {
		c.mu.Unlock()
		return webui.TrayModeStatus{}, errors.New("tray mode settings are unavailable")
	}
	if err := c.store.SetDesktopTrayMode(mode); err != nil {
		c.mu.Unlock()
		return webui.TrayModeStatus{}, err
	}
	wasCompatible := c.compatibilityLocked()
	c.mode = mode
	status := c.statusLocked()
	isCompatible := c.compatibilityLocked()
	c.mu.Unlock()
	c.reportChange(wasCompatible, isCompatible)
	return status, nil
}

func (c *desktopTrayModeController) setGNOMEHost(active bool) {
	c.mu.Lock()
	wasCompatible := c.compatibilityLocked()
	c.gnomeHost = active
	isCompatible := c.compatibilityLocked()
	c.mu.Unlock()
	c.reportChange(wasCompatible, isCompatible)
}

func (c *desktopTrayModeController) reportChange(wasCompatible, isCompatible bool) {
	// The callback may dispatch to the UI thread and read the controller again.
	if wasCompatible != isCompatible && c.onEffectiveChange != nil {
		c.onEffectiveChange(isCompatible)
	}
}
