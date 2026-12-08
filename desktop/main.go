package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/webui"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

var (
	version     = "dev"
	coreVersion = ""
)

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
	var trayMenu *application.Menu
	var quitting atomic.Bool

	showMainWindow := func() {
		if trayWin != nil {
			trayWin.Hide()
		}
		if mainWin != nil {
			mainWin.Show()
			mainWin.UnMinimise()
			mainWin.Focus()
		}
	}

	autostartCtrl := &desktopAutostartController{
		onChange: func(enabled bool) {
			if autostartMenuItem != nil && trayMenu != nil {
				autostartMenuItem.SetChecked(enabled)
				trayMenu.Update()
			}
		},
	}

	var srv *webui.Server
	var wailsApp *application.App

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

	winCtrl := &desktopWindowController{
		getWin: func() *application.WebviewWindow { return mainWin },
		shouldHideOnClose: func() bool {
			if srv == nil {
				return true
			}
			return srv.StateStore().Preferences().CloseToTray
		},
		onQuit: quitApp,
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

	// Primary Dashboard Window (immersive frameless with native drag & 8-way resize)
	mainWin = wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "IPGW-Meta",
		Width:     1040,
		Height:    700,
		MinWidth:  760,
		MinHeight: 520,
		Frameless: true,
		Hidden:    shouldStartHidden(*forceShow, *startMinimized, initialPrefs.SilentStart),
		URL:       baseURL + "/",
	})
	mainWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !quitting.Load() && srv.StateStore().Preferences().CloseToTray {
			mainWin.Hide()
			e.Cancel()
		}
	})

	// Compact Tray Popover Window (CC Switch inspired, compact height)
	trayWin = wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:           "IPGW-Meta Quick Control",
		Width:           332,
		Height:          340,
		DisableResize:   true,
		Frameless:       true,
		AlwaysOnTop:     true,
		Hidden:          true,
		HideOnFocusLost: true,
		URL:             baseURL + "/tray",
	})
	trayWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !quitting.Load() {
			trayWin.Hide()
			e.Cancel()
		}
	})

	// System Tray + Native Context Menu
	systray := wailsApp.SystemTray.New()
	applyTrayIcon := func(icon []byte) {
		systray.SetIcon(icon)
		systray.SetDarkModeIcon(icon)
	}
	applyTrayIcon(iconOffline)
	systray.SetTooltip("IPGW-Meta · 检测中")
	systray.AttachWindow(trayWin).WindowOffset(6)
	systray.OnDoubleClick(func() {
		showMainWindow()
	})

	menu := wailsApp.NewMenu()
	trayMenu = menu
	statusMenuItem := menu.Add("状态：检测中…")
	statusMenuItem.SetEnabled(false)
	menu.AddSeparator()

	menu.Add("打开主面板").OnClick(func(_ *application.Context) {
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

	keepAliveMenuItem := menu.AddCheckbox("自动重连", srv.KeepAlive().Snapshot().EnabledCount > 0)
	keepAliveMenuItem.OnClick(func(_ *application.Context) {
		snap := srv.KeepAlive().Snapshot()
		next := snap.Config
		next.Enabled = snap.EnabledCount == 0
		srv.KeepAlive().UpdateConfig(next)
	})

	autostartInitial, _ := autostartCtrl.IsEnabled()
	autostartMenuItem = menu.AddCheckbox("开机自启", autostartInitial)
	autostartMenuItem.OnClick(func(_ *application.Context) {
		cur, _ := autostartCtrl.IsEnabled()
		if err := autostartCtrl.SetEnabled(!cur); err != nil {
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
		statusMenuItem.SetLabel("状态：" + label + detail)
	}

	// Subscribe to SSE broker to keep tray icon, tooltip, and menu labels in sync.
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
						menu.Update()
					}
				case webui.EventKeepAlive:
					if snap, ok := ev.Data.(webui.KeepAliveSnapshot); ok {
						keepAliveMenuItem.SetChecked(snap.EnabledCount > 0)
						switch {
						case snap.AlertCount > 0:
							setTrayStatus(iconAlert, "自动重连已暂停", "")
						case snap.EnabledCount > 0 && snap.OnlineCount == snap.EnabledCount:
							setTrayStatus(iconOnline, "已在线", "")
						case snap.EnabledCount > 0 && snap.State == webui.KeepAliveReconnecting:
							setTrayStatus(iconOffline, "自动重连中", "")
						}
						menu.Update()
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
	onChange func(enabled bool)
}

func (c *desktopAutostartController) IsEnabled() (bool, error) {
	return isAutostartEnabled()
}

func (c *desktopAutostartController) SetEnabled(enabled bool) error {
	if err := setAutostartEnabled(enabled); err != nil {
		return err
	}
	if c.onChange != nil {
		c.onChange(enabled)
	}
	return nil
}

type desktopWindowController struct {
	getWin            func() *application.WebviewWindow
	shouldHideOnClose func() bool
	onQuit            func()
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

func (w *desktopWindowController) StartDrag() {
	if win := w.getWin(); win != nil {
		nativeStartDrag(win)
	}
}

func (w *desktopWindowController) StartResize(edge string) {
	if win := w.getWin(); win != nil {
		nativeStartResize(win, edge)
	}
}
