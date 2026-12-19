package webui

import (
	"reflect"
	"testing"
)

func TestBuildLaunchUpdatedAppCommand(t *testing.T) {
	tests := []struct {
		name        string
		goos        string
		exePath     string
		desktopMode bool
		waitPID     int
		wantName    string
		wantArgs    []string
	}{
		{
			name:        "windows desktop passes --show and --wait-pid",
			goos:        "windows",
			exePath:     "C:/Users/demo/AppData/Local/IPGW-Meta/ipgw-gui.exe",
			desktopMode: true,
			waitPID:     4242,
			wantName:    "C:/Users/demo/AppData/Local/IPGW-Meta/ipgw-gui.exe",
			wantArgs:    []string{"--show", "--wait-pid", "4242"},
		},
		{
			name:        "linux desktop passes --show and --wait-pid",
			goos:        "linux",
			exePath:     "/home/demo/.local/bin/ipgw-gui",
			desktopMode: true,
			waitPID:     1337,
			wantName:    "/home/demo/.local/bin/ipgw-gui",
			wantArgs:    []string{"--show", "--wait-pid", "1337"},
		},
		{
			name:        "macos app bundle desktop passes --args --show --wait-pid",
			goos:        "darwin",
			exePath:     "/Applications/IPGW-Meta.app/Contents/MacOS/ipgw-gui",
			desktopMode: true,
			waitPID:     9981,
			wantName:    "open",
			wantArgs:    []string{"-n", "/Applications/IPGW-Meta.app", "--args", "--show", "--wait-pid", "9981"},
		},
		{
			name:        "headless ipgw-web passes no args",
			goos:        "linux",
			exePath:     "/usr/local/bin/ipgw-web",
			desktopMode: false,
			waitPID:     4242,
			wantName:    "/usr/local/bin/ipgw-web",
			wantArgs:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotName, gotArgs := buildLaunchUpdatedAppCommand(tt.goos, tt.exePath, tt.desktopMode, tt.waitPID)
			if gotName != tt.wantName || !reflect.DeepEqual(gotArgs, tt.wantArgs) {
				t.Errorf("buildLaunchUpdatedAppCommand(%q, %q, %v, %d) = (%q, %v), want (%q, %v)",
					tt.goos, tt.exePath, tt.desktopMode, tt.waitPID, gotName, gotArgs, tt.wantName, tt.wantArgs)
			}
		})
	}
}
