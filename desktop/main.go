package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/webui"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	fullWindowWidth     = 1040
	fullWindowHeight    = 700
	fullWindowMinWidth  = 760
	fullWindowMinHeight = 520
	miniWindowWidth     = 332
	miniWindowHeight    = 360
)

var (
	version     = "dev"
	coreVersion = ""
)

func normalizeWindowMode(mode string) string {
	if strings.EqualFold(strings.TrimSpace(mode), "mini") {
		return "mini"
	}
	return "full"
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func shouldStartHidden(forceShow, startMinimized, silentStart bool) bool {
	return !forceShow && (startMinimized || silentStart)
}

func filterLaunchArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		// macOS LaunchServices may inject -psn_0_xxxxx when launching .app bundles.
		if strings.HasPrefix(a, "-psn_") {
			continue
		}
		out = append(out, a)
	}
	return out
}

func run(args []string) int {
	fs := flag.NewFlagSet("ipgw-gui", flag.ContinueOnError)
	configPath := fs.String("config", os.Getenv("IPGW_CONFIG"), "Path to ipgw-meta config.yaml")
	startMinimized := fs.Bool("minimized", false, "Start minimized in the system tray")
	forceShow := fs.Bool("show", false, "Show main window on startup, overriding silent start")
	waitPID := fs.Int("wait-pid", 0, "Wait for a previous ipgw-gui process ID to exit before starting")
	keepAliveEnabled := fs.Bool("keepalive", false, "Enable background gateway keep-alive on startup")
	showVersion := fs.Bool("version", false, "Print version and exit")
	showVersionShort := fs.Bool("V", false, "Print version and exit")

	if err := fs.Parse(filterLaunchArgs(args)); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *showVersion || *showVersionShort {
		_, _ = fmt.Fprintf(os.Stdout, "IPGW-Meta Desktop %s\n", version)
		return 0
	}

	if *waitPID > 0 {
		waitForParentExit(*waitPID, 10*time.Second)
	}
	webui.CleanupOldExecutable()

	paths, err := config.DefaultPaths()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "ipgw-gui: resolve config paths: %v\n", err)
		return 2
	}
	if *configPath != "" {
		paths = config.WithConfigPath(paths, *configPath)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "ipgw-gui: bind local loopback: %v\n", err)
		return 1
	}
	baseURL := "http://" + ln.Addr().String()

	svc := app.New(paths, nil, io.Discard)
	kaCfg := webui.DefaultKeepAliveConfig()
	kaCfg.Enabled = *keepAliveEnabled

	var mainWin *application.WebviewWindow
	var trayWin *application.WebviewWindow
	var autostartMenuItem *application.MenuItem
	var keepAliveMenuItem *application.MenuItem
	var statusMenuItem *application.MenuItem
	var quitting atomic.Bool
	var trayDetached atomic.Bool
	var prefsMu sync.Mutex
	var srv *webui.Server
	var wailsApp *application.App
	var systray *application.SystemTray

	showMainWindow := func() {
		if trayWin != nil && !trayDetached.Load() {
			trayWin.Hide()
		}
		if mainWin != nil {
			mainWin.Show()
			mainWin.UnMinimise()
			mainWin.Focus()
		}
	}

	showTrayPopover := func() {
		if trayWin == nil {
			return
		}
		if trayDetached.Load() {
			trayWin.Show()
			trayWin.Focus()
			return
		}
		if systray != nil {
			systray.ShowWindow()
		} else {
			trayWin.Show()
			trayWin.Focus()
		}
	}

	syncTrayAutostart := func(enabled bool) {
		if autostartMenuItem == nil {
			return
		}
		application.InvokeSync(func() {
			autostartMenuItem.SetChecked(enabled)
		})
	}

	syncTrayKeepAlive := func(enabled bool) {
		if keepAliveMenuItem == nil {
			return
		}
		application.InvokeSync(func() {
			keepAliveMenuItem.SetChecked(enabled)
		})
	}

	autostartCtrl := &desktopAutostartController{
		onSync: func(enabled bool, broadcast bool) {
			syncTrayAutostart(enabled)
			if broadcast && srv != nil {
				srv.Broker().Publish(webui.EventAutostart, map[string]any{
					"available": true,
					"enabled":   enabled,
				})
			}
		},
	}

	quitApp := func() {
		quitting.Store(true)
		if trayWin != nil {
			trayWin.Hide()
		}
		if mainWin != nil {
			mainWin.Hide()
		}
		if wailsApp != nil {
			wailsApp.Quit()
		}
	}

	applyMainWindowMode := func(mode string) {
		mode = normalizeWindowMode(mode)
		alwaysOnTop := false
		if srv != nil {
			prefsMu.Lock()
			cur := srv.StateStore().Preferences()
			cur.WindowMode = mode
			alwaysOnTop = cur.MiniAlwaysOnTop
			updated, err := srv.StateStore().SetPreferences(cur)
			prefsMu.Unlock()
			if err == nil {
				srv.Broker().Publish(webui.EventPreferences, updated)
			}
		}
		if mainWin == nil {
			return
		}
		application.InvokeSync(func() {
			if mode == "mini" {
				mainWin.UnMaximise()
				mainWin.SetResizable(false)
				mainWin.SetMinSize(miniWindowWidth, miniWindowHeight)
				mainWin.SetSize(miniWindowWidth, miniWindowHeight)
				mainWin.SetAlwaysOnTop(alwaysOnTop)
			} else {
				mainWin.SetAlwaysOnTop(false)
				mainWin.SetResizable(true)
				mainWin.SetMinSize(fullWindowMinWidth, fullWindowMinHeight)
				mainWin.SetSize(fullWindowWidth, fullWindowHeight)
			}
		})
	}

	applyMiniAlwaysOnTop := func(enabled bool) {
		isMini := false
		if srv != nil {
			prefsMu.Lock()
			cur := srv.StateStore().Preferences()
			cur.MiniAlwaysOnTop = enabled
			isMini = normalizeWindowMode(cur.WindowMode) == "mini"
			updated, err := srv.StateStore().SetPreferences(cur)
			prefsMu.Unlock()
			if err == nil {
				srv.Broker().Publish(webui.EventPreferences, updated)
			}
		}
		application.InvokeSync(func() {
			if mainWin != nil && isMini {
				mainWin.SetAlwaysOnTop(enabled)
			}
			if trayWin != nil && trayDetached.Load() {
				trayWin.SetAlwaysOnTop(enabled)
			}
		})
	}

	winCtrl := &desktopWindowController{
		getWin:     func() *application.WebviewWindow { return mainWin },
		getTrayWin: func() *application.WebviewWindow { return trayWin },
		shouldHideOnClose: func() bool {
			if srv == nil {
				return true
			}
			return srv.StateStore().Preferences().CloseToTray
		},
		onQuit:           quitApp,
		onSetMode:        applyMainWindowMode,
		onSetAlwaysOnTop: applyMiniAlwaysOnTop,
		onTrayDrag: func() {
			if trayWin == nil {
				return
			}
			trayDetached.Store(true)
			if srv != nil {
				alwaysOnTop := srv.StateStore().Preferences().MiniAlwaysOnTop
				application.InvokeSync(func() {
					trayWin.SetAlwaysOnTop(alwaysOnTop)
				})
			}
			startWindowDrag(trayWin)
		},
		onTrayClose: func() {
			trayDetached.Store(false)
			if trayWin != nil {
				application.InvokeSync(func() {
					trayWin.SetAlwaysOnTop(true)
					trayWin.Hide()
				})
			}
		},
		onTrayExpand: func() {
			trayDetached.Store(false)
			if trayWin != nil {
				application.InvokeSync(func() {
					trayWin.SetAlwaysOnTop(true)
					trayWin.Hide()
				})
			}
			applyMainWindowMode("full")
			showMainWindow()
		},
	}

	srv, err = webui.NewServer(webui.Options{
		ListenAddr:       ln.Addr().String(),
		Version:          version,
		CoreVersion:      webui.NormalizeCoreVersion(coreVersion),
		ConfigBaseDir:    paths.BaseDir,
		ConfigFilePath:   paths.ConfigFile,
		KeepAlive:        kaCfg,
		Gateway:          svc,
		Store:            svc.Store,
		OnOpenDashboard:  showMainWindow,
		OpenPath:         openLocalPath,
		OnRequestRestart: quitApp,
		Autostart:        autostartCtrl,
		Window:           winCtrl,
	})
	if err != nil {
		_ = ln.Close()
		_, _ = fmt.Fprintf(os.Stderr, "ipgw-gui: init webui server: %v\n", err)
		return 1
	}

	srvCtx, cancelSrv := context.WithCancel(context.Background())
	defer cancelSrv()

	srvDone := make(chan struct{})
	go func() {
		defer close(srvDone)
		_ = srv.ServeListener(srvCtx, ln)
	}()

	iconOffline := renderTrayIconPNG(trayIconOffline)
	iconOnline := renderTrayIconPNG(trayIconOnline)
	iconAlert := renderTrayIconPNG(trayIconAlert)

	wailsApp = application.New(application.Options{
		Name:        "IPGW-Meta",
		Description: "NEU Campus Network Gateway Client",
		Icon:        appIconPNG(),
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "io.github.unbalancedcat.ipgw-meta.desktop",
			OnSecondInstanceLaunch: func(_ application.SecondInstanceData) {
				showMainWindow()
			},
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})

	initialPrefs := srv.StateStore().Preferences()
	startMini := normalizeWindowMode(initialPrefs.WindowMode) == "mini"
	mainOpts := application.WebviewWindowOptions{
		Title:     "IPGW-Meta",
		Width:     fullWindowWidth,
		Height:    fullWindowHeight,
		MinWidth:  fullWindowMinWidth,
		MinHeight: fullWindowMinHeight,
		Frameless: true,
		Hidden:    shouldStartHidden(*forceShow, *startMinimized, initialPrefs.SilentStart),
		URL:       baseURL + "/",
	}
	if startMini {
		mainOpts.Width = miniWindowWidth
		mainOpts.Height = miniWindowHeight
		mainOpts.MinWidth = miniWindowWidth
		mainOpts.MinHeight = miniWindowHeight
		mainOpts.DisableResize = true
		mainOpts.AlwaysOnTop = initialPrefs.MiniAlwaysOnTop
	}

	// Primary Dashboard Window (supports full <-> mini mode with remembered last mode)
	mainWin = wailsApp.Window.NewWithOptions(mainOpts)
	mainWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !quitting.Load() && srv.StateStore().Preferences().CloseToTray {
			mainWin.Hide()
			e.Cancel()
		}
	})

	// Compact Tray Popover Window (managed focus-lost hide so tearing off converts to floating mini window)
	trayWin = wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:           "IPGW-Meta Quick Control",
		Width:           miniWindowWidth,
		Height:          miniWindowHeight,
		DisableResize:   true,
		Frameless:       true,
		AlwaysOnTop:     true,
		Hidden:          true,
		HideOnFocusLost: false,
		URL:             baseURL + "/tray",
	})
	trayWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !quitting.Load() {
			trayDetached.Store(false)
			trayWin.SetAlwaysOnTop(true)
			trayWin.Hide()
			e.Cancel()
		}
	})
	trayWin.OnWindowEvent(events.Common.WindowLostFocus, func(_ *application.WindowEvent) {
		if !quitting.Load() && !trayDetached.Load() {
			trayWin.Hide()
		}
	})

	// System Tray + Native Context Menu
	systray = wailsApp.SystemTray.New()
	applyTrayIcon := func(icon []byte) {
		systray.SetIcon(icon)
		systray.SetDarkModeIcon(icon)
	}
	applyTrayIcon(iconOffline)
	systray.SetTooltip("IPGW-Meta · 检测中")
	systray.AttachWindow(trayWin).WindowOffset(6)
	systray.OnClick(func() {
		if runtime.GOOS == "linux" {
			showMainWindow()
			return
		}
		if trayDetached.Load() {
			trayWin.Show()
			trayWin.Focus()
			return
		}
		systray.ToggleWindow()
	})
	systray.OnDoubleClick(func() {
		showMainWindow()
	})

	menu := wailsApp.NewMenu()
	statusMenuItem = menu.Add("状态：检测中…")
	statusMenuItem.SetEnabled(false)
	menu.AddSeparator()

	menu.Add("打开主面板").OnClick(func(_ *application.Context) {
		showMainWindow()
	})
	menu.Add("打开快控面板").OnClick(func(_ *application.Context) {
		showTrayPopover()
	})
	menu.Add("切换 Mini / 完整模式").OnClick(func(_ *application.Context) {
		curMode := normalizeWindowMode(srv.StateStore().Preferences().WindowMode)
		if curMode == "mini" {
			applyMainWindowMode("full")
		} else {
			applyMainWindowMode("mini")
		}
		showMainWindow()
	})
	menu.Add("刷新状态").OnClick(func(_ *application.Context) {
		go func() {
			ctx, cancel := context.WithTimeout(srvCtx, 15*time.Second)
			defer cancel()
			if st, err := svc.Status(ctx, app.RequestOptions{}); err == nil {
				srv.Broker().Publish(webui.EventStatus, st)
			}
		}()
	})
	menu.Add("托管登录").OnClick(func(_ *application.Context) {
		go func() {
			ctx, cancel := context.WithTimeout(srvCtx, 25*time.Second)
			defer cancel()
			if res, err := svc.Login(ctx, app.LoginOptions{Method: ipgw.AuthMethodPassword}); err == nil {
				srv.Broker().Publish(webui.EventStatus, res.Status)
				srv.Broker().RecordActivity("tray_login", string(res.Outcome), "", "logged in from tray")
			} else {
				srv.Broker().RecordActivity("tray_login", "failed", "", "tray login failed")
			}
		}()
	})
	menu.Add("注销当前账号").OnClick(func(_ *application.Context) {
		go func() {
			ctx, cancel := context.WithTimeout(srvCtx, 15*time.Second)
			defer cancel()
			if res, err := svc.Logout(ctx, app.RequestOptions{}); err == nil {
				srv.Broker().Publish(webui.EventStatus, res.Status)
				srv.Broker().RecordActivity("tray_logout", string(res.Outcome), "", "logged out from tray")
			}
		}()
	})
	menu.AddSeparator()

	keepAliveMenuItem = menu.AddCheckbox("自动重连", srv.KeepAlive().Snapshot().EnabledCount > 0)
	keepAliveMenuItem.OnClick(func(ctx *application.Context) {
		snap := srv.KeepAlive().SetAllEnabled(ctx.IsChecked())
		syncTrayKeepAlive(snap.EnabledCount > 0)
	})

	autostartInitial, _ := autostartCtrl.IsEnabled()
	autostartMenuItem = menu.AddCheckbox("开机自启", autostartInitial)
	autostartMenuItem.OnClick(func(ctx *application.Context) {
		if err := autostartCtrl.SetEnabled(ctx.IsChecked()); err != nil {
			srv.Broker().RecordActivity("autostart", "failed", "", "failed to update autostart")
		}
	})

	menu.AddSeparator()
	menu.Add("退出 IPGW-Meta").OnClick(func(_ *application.Context) {
		quitting.Store(true)
		if trayWin != nil {
			trayWin.Hide()
		}
		if mainWin != nil {
			mainWin.Hide()
		}
		cancelSrv()
		wailsApp.Quit()
	})
	systray.SetMenu(menu)

	setTrayStatus := func(icon []byte, label, detail string) {
		applyTrayIcon(icon)
		systray.SetTooltip("IPGW-Meta · " + label)
		if statusMenuItem != nil {
			application.InvokeSync(func() {
				statusMenuItem.SetLabel("状态：" + label + detail)
			})
		}
	}

	// Subscribe to SSE broker to keep tray icon, tooltip, and menu labels in sync
	// via in-place setters (avoids Wails v3.1.0 Menu.Update() clobbering Linux D-Bus bindings).
	eventCh, unsub := srv.Broker().Subscribe()
	defer unsub()

	go func() {
		for {
			select {
			case <-srvCtx.Done():
				return
			case ev, ok := <-eventCh:
				if !ok {
					return
				}
				switch ev.Type {
				case webui.EventStatus:
					if st, ok := webui.ExtractStatusPayload(ev.Data); ok {
						switch {
						case st.Session == ipgw.SessionOnline:
							label := "已在线"
							if st.Username != "" {
								label = fmt.Sprintf("已在线 (%s)", st.Username)
							}
							setTrayStatus(iconOnline, label, "")
						case st.LocalNetwork == webui.LocalNetworkNone:
							setTrayStatus(iconOffline, "无网络连接", "（等待网络恢复）")
						case st.Network == ipgw.NetworkUnreachable:
							setTrayStatus(iconOffline, "网络不可达", "（等待网络恢复）")
						default:
							setTrayStatus(iconOffline, "离线", "")
						}
					}
				case webui.EventKeepAlive:
					if snap, ok := ev.Data.(webui.KeepAliveSnapshot); ok {
						syncTrayKeepAlive(snap.EnabledCount > 0)
						switch {
						case snap.AlertCount > 0:
							setTrayStatus(iconAlert, "自动重连已暂停", "")
						case snap.EnabledCount > 0 && snap.OnlineCount == snap.EnabledCount:
							setTrayStatus(iconOnline, "已在线", "")
						case snap.EnabledCount > 0 && snap.State == webui.KeepAliveReconnecting:
							setTrayStatus(iconOffline, "自动重连中", "")
						}
					}
				}
			}
		}
	}()

	// Probe initial gateway status AFTER Wails finishes registering the OS tray
	// icon so ShellNotifyIcon(NIM_MODIFY) always updates the visible icon.
	wailsApp.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(_ *application.ApplicationEvent) {
		go func() {
			time.Sleep(250 * time.Millisecond)
			if !webui.HasActiveLocalIPv4() {
				srv.Broker().Publish(webui.EventStatus, webui.StatusPayload{
					Status: ipgw.Status{
						Network:    ipgw.NetworkUnreachable,
						Session:    ipgw.SessionUnknown,
						ObservedAt: time.Now().UTC(),
					},
					LocalNetwork: webui.LocalNetworkNone,
				})
				return
			}
			ctx, cancel := context.WithTimeout(srvCtx, 10*time.Second)
			defer cancel()
			st, err := svc.Status(ctx, app.RequestOptions{})
			if err != nil {
				srv.Broker().Publish(webui.EventStatus, webui.StatusPayload{
					Status: ipgw.Status{
						Network:    ipgw.NetworkUnreachable,
						Session:    ipgw.SessionUnknown,
						ObservedAt: time.Now().UTC(),
					},
					LocalNetwork: webui.LocalNetworkState(),
				})
				srv.Broker().RecordActivity("startup_status", "failed", "", "启动时无法探测网关状态")
				return
			}
			srv.Broker().Publish(webui.EventStatus, webui.StatusPayload{
				Status:       st,
				LocalNetwork: webui.LocalNetworkAvailable,
			})
		}()
	})

	if err := wailsApp.Run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "ipgw-gui: %v\n", err)
		cancelSrv()
		<-srvDone
		return 1
	}

	cancelSrv()
	<-srvDone
	return 0
}

type desktopAutostartController struct {
	mu     sync.Mutex
	onSync func(enabled bool, broadcast bool)
}

func (c *desktopAutostartController) IsEnabled() (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return isAutostartEnabled()
}

func (c *desktopAutostartController) SetEnabled(enabled bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := setAutostartEnabled(enabled); err != nil {
		if actual, readErr := isAutostartEnabled(); readErr == nil && c.onSync != nil {
			c.onSync(actual, false)
		}
		return err
	}
	actual := enabled
	if verified, readErr := isAutostartEnabled(); readErr == nil {
		actual = verified
	}
	if c.onSync != nil {
		c.onSync(actual, true)
	}
	return nil
}

type desktopWindowController struct {
	getWin            func() *application.WebviewWindow
	getTrayWin        func() *application.WebviewWindow
	shouldHideOnClose func() bool
	onQuit            func()
	onSetMode         func(mode string)
	onSetAlwaysOnTop  func(enabled bool)
	onTrayDrag        func()
	onTrayClose       func()
	onTrayExpand      func()
}

func (w *desktopWindowController) Minimize() {
	if win := w.getWin(); win != nil {
		win.Minimise()
	}
}

func (w *desktopWindowController) ToggleMaximise() {
	if win := w.getWin(); win != nil {
		win.ToggleMaximise()
	}
}

func (w *desktopWindowController) Close() {
	if w.shouldHideOnClose != nil && !w.shouldHideOnClose() {
		if w.onQuit != nil {
			w.onQuit()
		}
		return
	}
	if win := w.getWin(); win != nil {
		win.Hide()
	}
}

func wailsResizeBorder(edge string) (string, bool) {
	switch edge {
	case "n", "s", "w", "e", "nw", "ne", "sw", "se":
		return edge + "-resize", true
	default:
		return "", false
	}
}

func startWindowDrag(win *application.WebviewWindow) {
	if win == nil {
		return
	}
	win.HandleMessage("wails:drag")
}

func startWindowResize(win *application.WebviewWindow, edge string) {
	if win == nil {
		return
	}
	if border, ok := wailsResizeBorder(edge); ok {
		win.HandleMessage("wails:resize:" + border)
	}
}

func (w *desktopWindowController) StartDrag() {
	startWindowDrag(w.getWin())
}

func (w *desktopWindowController) StartResize(edge string) {
	startWindowResize(w.getWin(), edge)
}

func (w *desktopWindowController) SetMode(mode string) {
	if w.onSetMode != nil {
		w.onSetMode(mode)
	}
}

func (w *desktopWindowController) SetAlwaysOnTop(enabled bool) {
	if w.onSetAlwaysOnTop != nil {
		w.onSetAlwaysOnTop(enabled)
	}
}

func (w *desktopWindowController) TrayDrag() {
	if w.onTrayDrag != nil {
		w.onTrayDrag()
	}
}

func (w *desktopWindowController) TrayClose() {
	if w.onTrayClose != nil {
		w.onTrayClose()
	}
}

func (w *desktopWindowController) TrayExpand() {
	if w.onTrayExpand != nil {
		w.onTrayExpand()
	}
}
