//go:build linux || darwin

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestStartTicks(t *testing.T) {
	for _, stat := range []string{"", "42 (short) S 0", "42 (bad) S 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 -1"} {
		if got := startTicks(stat); got != "" {
			t.Errorf("invalid start time %q", got)
		}
	}
	if got := startTicks("42 (a ) b) S 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 123456 23"); got != "123456" {
		t.Fatalf("start time = %q", got)
	}
}

func TestUpgradeHintLifecycle(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	if err := os.Mkdir(filepath.Join(home, "Library"), 0700); err != nil {
		t.Fatal(err)
	}
	h := newUpgradeHint()
	if h.start == "" || h.name != "tray-"+strconv.Itoa(os.Getpid()) {
		t.Fatal("missing process identity")
	}
	dir := filepath.Join(h.cache, "ipgw-meta", "upgrade")
	marker := filepath.Join(dir, h.name)
	h.setTrayOnly(false)
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unnecessary state created")
	}
	stale := h
	stale.start = "stale"
	stale.setTrayOnly(true)
	h.setTrayOnly(true)
	data, err := os.ReadFile(marker)
	if err != nil || string(data) != h.start+"\n" {
		t.Fatalf("marker content %q, %v", data, err)
	}
	for path, mode := range map[string]os.FileMode{dir: 0700, marker: 0600} {
		if st, err := os.Lstat(path); err != nil || st.Mode().Perm() != mode {
			t.Errorf("expected mode %o for %s", mode, path)
		}
	}
	h.setTrayOnly(false)
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("marker survived showing the main window")
	}
}

func TestUpgradeHintRejectsUnsafePaths(t *testing.T) {
	for _, kind := range []string{"cache link", "parent link", "directory link", "shared directory", "marker link", "hard link", "shared file"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			h := upgradeHint{cache: filepath.Join(root, "cache"), name: "tray-42", start: "12345"}
			app := filepath.Join(h.cache, "ipgw-meta")
			dir := filepath.Join(app, "upgrade")
			marker := filepath.Join(dir, h.name)
			target := filepath.Join(root, "other")
			check := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			check(os.MkdirAll(dir, 0700))
			check(os.WriteFile(marker, []byte("original"), 0600))
			switch kind {
			case "cache link", "parent link", "directory link", "marker link":
				path := map[string]string{"cache link": h.cache, "parent link": app, "directory link": dir, "marker link": marker}[kind]
				check(os.Rename(path, target))
				check(os.Symlink(target, path))
			case "hard link":
				check(os.Link(marker, target))
			case "shared directory":
				check(os.Chmod(dir, 0755))
			case "shared file":
				check(os.Chmod(marker, 0644))
			}
			for _, hidden := range []bool{true, false} {
				h.setTrayOnly(hidden)
				data, err := os.ReadFile(marker)
				if err != nil || string(data) != "original" {
					t.Fatalf("altered unsafe entry, hidden=%t, err=%v", hidden, err)
				}
			}
		})
	}
}
