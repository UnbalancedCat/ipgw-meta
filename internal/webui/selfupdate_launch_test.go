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
		wantName    string
		wantArgs    []string
	}{
		{
			name:        "windows desktop passes --show",
			goos:        "windows",
			exePath:     "C:/Users/demo/AppData/Local/IPGW-Meta/ipgw-gui.exe",
			desktopMode: true,
			wantName:    "C:/Users/demo/AppData/Local/IPGW-Meta/ipgw-gui.exe",
			wantArgs:    []string{"--show"},
		},
		{
			name:        "linux desktop passes --show",
			goos:        "linux",
			exePath:     "/home/demo/.local/bin/ipgw-gui",
			desktopMode: true,
			wantName:    "/home/demo/.local/bin/ipgw-gui",
			wantArgs:    []string{"--show"},
		},
		{
			name:        "macos app bundle desktop passes --args --show",
			goos:        "darwin",
			exePath:     "/Applications/IPGW-Meta.app/Contents/MacOS/ipgw-gui",
			desktopMode: true,
			wantName:    "open",
			wantArgs:    []string{"-n", "/Applications/IPGW-Meta.app", "--args", "--show"},
		},
		{
			name:        "headless ipgw-web passes no args",
			goos:        "linux",
			exePath:     "/usr/local/bin/ipgw-web",
			desktopMode: false,
			wantName:    "/usr/local/bin/ipgw-web",
			wantArgs:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotName, gotArgs := buildLaunchUpdatedAppCommand(tt.goos, tt.exePath, tt.desktopMode)
			if gotName != tt.wantName || !reflect.DeepEqual(gotArgs, tt.wantArgs) {
				t.Errorf("buildLaunchUpdatedAppCommand(%q, %q, %v) = (%q, %v), want (%q, %v)",
					tt.goos, tt.exePath, tt.desktopMode, gotName, gotArgs, tt.wantName, tt.wantArgs)
			}
		})
	}
}
