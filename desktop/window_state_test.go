package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/UnbalancedCat/ipgw-meta/internal/webui"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type testDesktopFrame struct {
	application.Window
	bounds      application.Rect
	visible     bool
	minimised   bool
	maximised   bool
	resizable   bool
	alwaysOnTop bool
	showCount   int
	focusCount  int
}

func (f *testDesktopFrame) IsVisible() bool                   { return f.visible }
func (f *testDesktopFrame) IsMinimised() bool                 { return f.minimised }
func (f *testDesktopFrame) IsMaximised() bool                 { return f.maximised }
func (f *testDesktopFrame) IsFullscreen() bool                { return false }
func (f *testDesktopFrame) Bounds() application.Rect          { return f.bounds }
func (f *testDesktopFrame) PhysicalBounds() application.Rect  { return f.bounds }
func (f *testDesktopFrame) SetBounds(bounds application.Rect) { f.bounds = bounds }
func (f *testDesktopFrame) SetPhysicalBounds(bounds application.Rect) {
	f.bounds = bounds
}
func (f *testDesktopFrame) SetPosition(x, y int)                   { f.bounds.X, f.bounds.Y = x, y }
func (f *testDesktopFrame) UnMinimise()                            { f.minimised = false }
func (f *testDesktopFrame) UnMaximise()                            { f.maximised = false }
func (f *testDesktopFrame) UnFullscreen()                          {}
func (f *testDesktopFrame) Focus()                                 { f.focusCount++ }
func (f *testDesktopFrame) SetMinSize(_, _ int) application.Window { return f }
func (f *testDesktopFrame) SetSize(width, height int) application.Window {
	f.bounds.Width, f.bounds.Height = width, height
	return f
}
func (f *testDesktopFrame) SetResizable(resizable bool) application.Window {
	f.resizable = resizable
	return f
}
func (f *testDesktopFrame) SetAlwaysOnTop(enabled bool) application.Window {
	f.alwaysOnTop = enabled
	return f
}
func (f *testDesktopFrame) Show() application.Window {
	f.visible = true
	f.showCount++
	return f
}
func (f *testDesktopFrame) Hide() application.Window {
	f.visible = false
	return f
}
func (f *testDesktopFrame) Maximise() application.Window {
	f.maximised = true
	return f
}

func TestShowQuickUsesExistingWindows(t *testing.T) {
	for _, test := range []struct {
		name      string
		mode      string
		visible   bool
		minimised bool
		focusMain bool
	}{
		{name: "full visible", mode: "full", visible: true},
		{name: "full hidden", mode: "full"},
		{name: "full minimised", mode: "full", visible: true, minimised: true},
		{name: "mini visible", mode: "mini", visible: true, focusMain: true},
		{name: "mini hidden", mode: "mini"},
		{name: "mini minimised", mode: "mini", visible: true, minimised: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			mainFrame := &testDesktopFrame{visible: test.visible, minimised: test.minimised}
			tray := &testDesktopFrame{}
			positioned := 0
			controller := &desktopWindowController{
				main:         mainFrame,
				tray:         tray,
				mode:         test.mode,
				positionTray: func() { positioned++ },
			}
			controller.showQuick()
			controller.showQuick()
			if test.focusMain {
				if mainFrame.focusCount != 2 || tray.visible || positioned != 0 {
					t.Fatalf("visible Mini was not reused: main focus = %d, tray visible = %t, tray placements = %d", mainFrame.focusCount, tray.visible, positioned)
				}
				return
			}
			if !tray.visible || tray.showCount != 1 || tray.focusCount != 2 || positioned != 1 {
				t.Fatalf("tray was not reused: visible = %t, show = %d, focus = %d, placements = %d", tray.visible, tray.showCount, tray.focusCount, positioned)
			}
			if mainFrame.visible != test.visible || mainFrame.minimised != test.minimised || mainFrame.focusCount != 0 {
				t.Fatal("showing the quick panel changed the main window")
			}
		})
	}
}

func TestRepeatedTrayClickLeavesNoPendingReopen(t *testing.T) {
	tray := &testDesktopFrame{visible: true}
	controller := &desktopWindowController{mode: "full", main: &testDesktopFrame{}, tray: tray}
	controller.clickTray()
	controller.clickTray()
	if controller.clickTimer != nil || tray.showCount != 0 || tray.focusCount != 2 {
		t.Fatalf("visible popover should only receive focus, got show=%d focus=%d", tray.showCount, tray.focusCount)
	}
}

func TestTrayDropReusesMainAndRestoresFullGeometry(t *testing.T) {
	previousFull := application.Rect{X: -1200, Y: 70, Width: 1100, Height: 790}
	drop := application.Rect{X: 121, Y: 81, Width: miniWindowWidth, Height: miniWindowHeight}
	for _, test := range []struct {
		name        string
		mode        string
		mainVisible bool
		maximised   bool
		minimised   bool
	}{
		{name: "visible full", mode: "full", mainVisible: true},
		{name: "maximised full", mode: "full", mainVisible: true, maximised: true},
		{name: "minimised full", mode: "full", mainVisible: true, minimised: true},
		{name: "hidden mini", mode: "mini"},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := webui.NewStateStore("")
			onTop := true
			if _, err := store.UpdateWindowPreferences(test.mode, &onTop); err != nil {
				t.Fatal(err)
			}
			mainFrame := &testDesktopFrame{
				bounds: previousFull, visible: test.mainVisible,
				maximised: test.maximised, minimised: test.minimised,
			}
			if test.mode == "mini" {
				mainFrame.bounds.Width, mainFrame.bounds.Height = miniWindowWidth, miniWindowHeight
			}
			tray := &testDesktopFrame{}
			controller := &desktopWindowController{
				app:   &application.App{Screen: &application.ScreenManager{}},
				prefs: store, broker: webui.NewEventBroker(0), main: mainFrame, tray: tray,
				mode: test.mode, fullBounds: previousFull, positionTray: func() {},
			}
			controller.showQuick()
			if err := controller.applyTrayDrop(drop); err != nil {
				t.Fatal(err)
			}
			if !mainFrame.visible || mainFrame.minimised || mainFrame.maximised || tray.visible || mainFrame.focusCount != 1 {
				t.Fatalf("drop did not replace the tray with the same main window: main = %+v, tray = %+v", mainFrame, tray)
			}
			if mainFrame.bounds != drop || mainFrame.resizable || !mainFrame.alwaysOnTop || store.Preferences().WindowMode != "mini" {
				t.Fatalf("drop did not apply Mini geometry and preferences: main = %+v, mode = %s", mainFrame, store.Preferences().WindowMode)
			}
			controller.showQuick()
			if tray.visible || tray.showCount != 1 || mainFrame.bounds != drop || mainFrame.focusCount != 2 {
				t.Fatal("quick access opened a second window or resized the visible Mini")
			}
			if err := controller.openMain("full"); err != nil {
				t.Fatal(err)
			}
			if mainFrame.bounds != previousFull || mainFrame.maximised != test.maximised ||
				!mainFrame.resizable || mainFrame.alwaysOnTop || store.Preferences().WindowMode != "full" {
				t.Fatalf("expanding Mini did not restore Full geometry: main = %+v, mode = %s", mainFrame, store.Preferences().WindowMode)
			}
		})
	}
}

func TestTrayDropByOffsetDefersToAnActiveNativeMove(t *testing.T) {
	tray := &testDesktopFrame{visible: true, bounds: application.Rect{X: 20, Y: 20, Width: miniWindowWidth, Height: miniWindowHeight}}
	main := &testDesktopFrame{visible: true, bounds: application.Rect{Width: fullWindowWidth, Height: fullWindowHeight}}
	screen := application.Rect{Width: 1920, Height: 1080}
	screens := &application.ScreenManager{}
	if err := screens.LayoutScreens([]*application.Screen{{
		ID: "primary", IsPrimary: true, ScaleFactor: 1, Bounds: screen, PhysicalBounds: screen, WorkArea: screen, PhysicalWorkArea: screen,
	}}); err != nil {
		t.Fatal(err)
	}
	controller := &desktopWindowController{
		app: &application.App{Screen: screens}, prefs: webui.NewStateStore(""), broker: webui.NewEventBroker(1),
		main: main, tray: tray, mode: "full", drag: &trayDragSession{started: true},
	}
	if err := controller.dropTrayByOffset(25, 47); err != nil {
		t.Fatal(err)
	}
	if controller.mode != "full" || !tray.visible {
		t.Fatal("browser release replaced an active native move")
	}
	controller.drag = nil
	if err := controller.dropTrayByOffset(25, 47); err != nil {
		t.Fatal(err)
	}
	if controller.mode != "mini" || tray.visible || main.bounds.X != 45 || main.bounds.Y != 67 {
		t.Fatalf("browser release failed to place Mini: mode=%s tray=%t bounds=%+v", controller.mode, tray.visible, main.bounds)
	}
}

func TestMiniBoundsAtCursorScalesGrabPointOnDestination(t *testing.T) {
	got := miniBoundsAtCursor(application.Point{X: -900, Y: 300}, application.Point{X: 60, Y: 28}, 1.5)
	want := application.Rect{X: -990, Y: 258, Width: 498, Height: 540}
	if got != want {
		t.Fatalf("drop frame = %+v, want %+v", got, want)
	}
}

func TestTrayDropStateFailureLeavesWindowsInPlace(t *testing.T) {
	basePath := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(basePath, nil, 0600); err != nil {
		t.Fatal(err)
	}
	store := webui.NewStateStore(basePath)
	broker := webui.NewEventBroker(0)
	events, cancel := broker.Subscribe()
	defer cancel()
	bounds := application.Rect{X: 30, Y: 50, Width: fullWindowWidth, Height: fullWindowHeight}
	mainFrame := &testDesktopFrame{bounds: bounds, visible: true, resizable: true}
	tray := &testDesktopFrame{visible: true}
	controller := &desktopWindowController{
		prefs: store, broker: broker, main: mainFrame, tray: tray, mode: "full",
	}
	drop := application.Rect{X: 400, Y: 400, Width: miniWindowWidth, Height: miniWindowHeight}
	if err := controller.applyTrayDrop(drop); err == nil {
		t.Fatal("expected failure saving the mode")
	}
	if !mainFrame.visible || !tray.visible || mainFrame.focusCount != 0 ||
		mainFrame.bounds != bounds || controller.mode != "full" || store.Preferences().WindowMode != "full" {
		t.Fatal("failed drop changed a window or the saved mode")
	}
	select {
	case event := <-events:
		t.Fatalf("failed drop published an event: %+v", event)
	default:
	}
}

func TestTrayClickSequenceSuppressesTrailingClicks(t *testing.T) {
	start := time.Unix(100, 0)
	interval := 500 * time.Millisecond
	var clicks trayClickSequence
	first, accepted := clicks.single(start, interval)
	if !accepted || !clicks.double(start.Add(100*time.Millisecond), interval) || first == clicks.generation {
		t.Fatal("double click did not cancel the pending single click")
	}
	if _, accepted := clicks.single(start.Add(150*time.Millisecond), interval); accepted {
		t.Fatal("trailing mouse-up was treated as a new click")
	}
	if clicks.double(start.Add(250*time.Millisecond), interval) {
		t.Fatal("a rapid extra double-click was accepted")
	}
	if _, accepted := clicks.single(start.Add(750*time.Millisecond), interval); !accepted {
		t.Fatal("an isolated click after the quiet period was suppressed")
	}
}

func TestFitWindowUsesMatchingScreenCoordinates(t *testing.T) {
	screen := &application.Screen{
		ScaleFactor:      2,
		WorkArea:         application.Rect{X: -960, Y: 40, Width: 960, Height: 660},
		PhysicalWorkArea: application.Rect{X: -1920, Y: 80, Width: 1920, Height: 1320},
	}
	for _, test := range []struct {
		name     string
		physical bool
		bounds   application.Rect
		want     application.Rect
	}{
		{"logical", false, application.Rect{X: -1000, Y: 20, Width: 332, Height: 360}, application.Rect{X: -960, Y: 40, Width: 332, Height: 360}},
		{"physical", true, application.Rect{X: -1800, Y: 1300, Width: 664, Height: 720}, application.Rect{X: -1800, Y: 680, Width: 664, Height: 720}},
		{"oversized", false, application.Rect{X: -200, Y: 200, Width: 1100, Height: 900}, screen.WorkArea},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := fitWindow(test.bounds, screen, test.physical); got != test.want {
				t.Fatalf("window fit = %+v, want %+v", got, test.want)
			}
		})
	}
}
