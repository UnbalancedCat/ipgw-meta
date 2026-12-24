package updater

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDirectoryProbe(t *testing.T) {
	dir := t.TempDir()
	if err := probeDirectory("binary directory", dir); err != nil {
		t.Fatal(err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatalf("left probe files: %v %v", files, err)
	}
	var local *LocalError
	if err := probeDirectory("installation root", filepath.Join(dir, "missing")); !errors.As(err, &local) || strings.Contains(local.Hint(), dir) {
		t.Fatal(err)
	}
	if os.Chmod(dir, 0555) != nil {
		t.Skip("no chmod")
	}
	defer os.Chmod(dir, 0700)
	if err := probeDirectory("binary directory", dir); err == nil {
		t.Skip("filesystem or user allows writes")
	} else if !errors.Is(err, os.ErrPermission) || !errors.As(err, &local) || !strings.Contains(local.Hint(), "permission denied") {
		t.Fatal(err)
	}
}

func TestManagedPermissionsBeforeDownload(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs unprivileged POSIX process")
	}
	for _, stage := range []string{"installation root", "binary directory"} {
		t.Run(stage, func(t *testing.T) {
			f := newManagedLayout(t, false)
			f.mark(t)
			dir := f.root
			if stage == "binary directory" {
				dir = f.bin
			}
			if err := os.Chmod(dir, 0555); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(dir, 0755)
			entry := filepath.Join(f.bin, expectedBinaryNames(runtime.GOOS)[1])
			c := New(Options{ExecutablePath: entry, InvokedPath: entry})
			// Invalid download URLs guarantee that reaching the download phase fails the test.
			_, err := c.Apply(t.Context(), CheckResult{UpdateAvailable: true, Platform: testPlatform(), assetURL: "invalid", checksumsURL: "invalid", installerURL: "invalid"})
			var local *LocalError
			if !errors.As(err, &local) || !errors.Is(err, os.ErrPermission) || local.stage != stage {
				t.Fatalf("wrong failure: %v", err)
			}
			for _, name := range expectedBinaryNames(runtime.GOOS) {
				path, err := filepath.EvalSymlinks(filepath.Join(f.bin, name))
				if err != nil || path != filepath.Join(f.version, name) {
					t.Fatalf("entry changed: %s %v", path, err)
				}
			}
		})
	}
}
