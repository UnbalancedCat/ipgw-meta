package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type managedLayoutFixture struct {
	root    string
	bin     string
	version string
}

func newManagedLayout(t *testing.T, standardPaths bool) managedLayoutFixture {
	t.Helper()
	temp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(temp, "custom install")
	bin := filepath.Join(temp, "custom bin")
	if standardPaths {
		t.Setenv("LOCALAPPDATA", temp)
		root = filepath.Join(temp, "Programs", "IPGW-Meta")
		bin = filepath.Join(temp, "IPGW-Meta", "bin")
	}
	t.Setenv("IPGW_BIN_DIR", "")
	t.Setenv("IPGW_INSTALL_ROOT", "")
	t.Setenv("IPGW_LAUNCH_BIN_DIR", "")
	versionID := "30878745dd393faa-20261210010100-1473"
	if runtime.GOOS == "windows" {
		versionID = "30878745dd393faa-20261210010100-b2144be5"
	}
	version := filepath.Join(root, "versions", versionID)
	for _, dir := range []string{bin, version} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	active := filepath.Join(root, "active")
	if runtime.GOOS == "windows" {
		command := exec.Command("powershell.exe", "-NoProfile", "-Command",
			"[void](New-Item -ErrorAction Stop -ItemType Junction -Path $env:IPGW_TEST_CLI_ACTIVE -Target $env:IPGW_TEST_CLI_VERSION)")
		command.Env = append(os.Environ(), "IPGW_TEST_CLI_ACTIVE="+active, "IPGW_TEST_CLI_VERSION="+version)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("create active junction: %v (%s)", err, output)
		}
	} else if err := os.Symlink("versions/"+versionID, active); err != nil {
		t.Fatal(err)
	}

	manifest := bundleManifest{
		SchemaVersion: 1,
		Product:       "ipgw-meta",
		Module:        "github.com/UnbalancedCat/ipgw-meta",
		Layout:        "versioned-bundle-v1",
		Version:       "v1.6.0",
		Platform:      testPlatform(),
	}
	for _, name := range expectedBinaryNames(runtime.GOOS) {
		binary := filepath.Join(version, name)
		if err := os.WriteFile(binary, []byte("fixture executable "+name), 0o755); err != nil {
			t.Fatal(err)
		}
		hash, size, err := hashAndSizeFile(binary)
		if err != nil {
			t.Fatal(err)
		}
		manifest.Entries = append(manifest.Entries, bundleManifestEntry{Path: name, SHA256: hash, Size: size})

		destination := filepath.Join(bin, name)
		if runtime.GOOS == "windows" {
			err = os.Link(binary, destination)
		} else {
			err = os.Symlink(filepath.Join(active, name), destination)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	content, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(version, "bundle-manifest.json"), content, 0o644); err != nil {
		t.Fatal(err)
	}
	return managedLayoutFixture{root: root, bin: bin, version: version}
}

func testPlatform() string { return runtime.GOOS + "-" + runtime.GOARCH }

func (f managedLayoutFixture) mark(t *testing.T) {
	t.Helper()
	record := fmt.Sprintf("schema_version=1\ninstall_root=%s\nbin_dir=%s\npath_owned=0\n", f.root, f.bin)
	for _, dir := range []string{f.version, f.bin} {
		if dir == f.bin && runtime.GOOS != "windows" {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, layoutMarker), []byte(record), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func locateFixtureLayout(t *testing.T, executable string, invoked string) (*installerLayout, error) {
	t.Helper()
	client := New(Options{ExecutablePath: executable, InvokedPath: invoked})
	raw, resolved, err := client.executablePaths()
	if err != nil {
		t.Fatal(err)
	}
	return client.detectInstallerLayout(raw, resolved, testPlatform())
}

func TestDetectInstallerLayout(t *testing.T) {
	name := expectedBinaryNames(runtime.GOOS)[1]
	t.Run("both direct CLI entries in a legacy split installation", func(t *testing.T) {
		f := newManagedLayout(t, false)
		for _, entryName := range expectedBinaryNames(runtime.GOOS)[1:] {
			entry := filepath.Join(f.bin, entryName)
			layout, err := locateFixtureLayout(t, entry, entry)
			if err != nil || layout == nil || !samePath(layout.installRoot, f.root, runtime.GOOS) ||
				!samePath(layout.binDir, f.bin, runtime.GOOS) || layout.activeVersion != filepath.Base(f.version) {
				t.Errorf("%s layout = %+v, %v; want %q, %q and %q", entryName, layout, err, f.root, f.bin, filepath.Base(f.version))
			}
		}
	})
	t.Run("legacy Windows executable invoked outside PATH", func(t *testing.T) {
		if runtime.GOOS != "windows" {
			t.Skip("Windows NTFS hard links")
		}
		f := newManagedLayout(t, false)
		t.Setenv("PATH", "")
		layout, err := locateFixtureLayout(t, filepath.Join(f.version, name), "")
		if err != nil || layout == nil || !samePath(layout.binDir, f.bin, runtime.GOOS) {
			t.Fatalf("layout = %+v, %v; want NTFS-linked bin %q", layout, err, f.bin)
		}
	})
	t.Run("ordinary directory named versions stays standalone", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "versions", "local-copy")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		executable := filepath.Join(dir, name)
		if err := os.WriteFile(executable, []byte("standalone"), 0o755); err != nil {
			t.Fatal(err)
		}
		layout, err := locateFixtureLayout(t, executable, "")
		if layout != nil || err != nil {
			t.Fatalf("layout = %+v, %v; want standalone", layout, err)
		}
	})
	t.Run("recorded install invoked outside PATH", func(t *testing.T) {
		f := newManagedLayout(t, false)
		f.mark(t)
		t.Setenv("PATH", "")
		layout, err := locateFixtureLayout(t, filepath.Join(f.version, name), "")
		if err != nil || layout == nil || !samePath(layout.installRoot, f.root, runtime.GOOS) ||
			!samePath(layout.binDir, f.bin, runtime.GOOS) || layout.activeVersion != filepath.Base(f.version) {
			t.Fatalf("layout = %+v, %v; want %q, %q and %q", layout, err, f.root, f.bin, filepath.Base(f.version))
		}
	})
	t.Run("damaged managed active", func(t *testing.T) {
		f := newManagedLayout(t, false)
		f.mark(t)
		if err := os.Remove(filepath.Join(f.root, "active")); err != nil {
			t.Fatal(err)
		}
		layout, err := locateFixtureLayout(t, filepath.Join(f.version, name), "")
		if layout != nil || err == nil || !strings.Contains(err.Error(), "active link") {
			t.Fatalf("layout = %+v, %v; want failure for a missing active link", layout, err)
		}
	})
	t.Run("legacy Windows drift at default paths", func(t *testing.T) {
		if runtime.GOOS != "windows" {
			t.Skip("Windows NTFS hard links")
		}
		f := newManagedLayout(t, true)
		for _, name := range expectedBinaryNames(runtime.GOOS) {
			entry := filepath.Join(f.bin, name)
			if err := os.Remove(entry); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(entry, []byte("replaced by old standalone updater"), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		layout, err := locateFixtureLayout(t, filepath.Join(f.bin, name), "")
		if layout != nil || err == nil || !strings.Contains(err.Error(), "does not belong to the active version") {
			t.Fatalf("layout = %+v, %v; want failure for a detached CLI entry", layout, err)
		}
	})
	t.Run("legacy Unix physical executable and launcher path", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Unix symbolic links")
		}
		f := newManagedLayout(t, false)
		t.Setenv("PATH", "")
		t.Setenv("IPGW_LAUNCH_BIN_DIR", f.bin)
		layout, err := locateFixtureLayout(t, filepath.Join(f.version, name), "")
		if err != nil || layout == nil || layout.binDir != f.bin {
			t.Fatalf("layout = %+v, %v; want original launcher directory %q", layout, err, f.bin)
		}
	})
}

func TestManagedUpdateRequiresInstallerAsset(t *testing.T) {
	f := newManagedLayout(t, false)
	executable := filepath.Join(f.bin, expectedBinaryNames(runtime.GOOS)[1])
	client := New(Options{ExecutablePath: executable})
	_, err := client.Apply(context.Background(), CheckResult{
		UpdateAvailable: true,
		Platform:        testPlatform(),
		assetURL:        "https://github.com/verified-release/example",
		checksumsURL:    "https://github.com/verified-release/checksums",
	})
	if !errors.Is(err, ErrAssetNotFound) {
		t.Fatalf("Apply error = %v, want missing installer asset", err)
	}
}

func TestStandaloneLockGuardsRecheck(t *testing.T) {
	target, stage := t.TempDir(), t.TempDir()
	lock := filepath.Join(target, layoutLock)
	if err := os.Mkdir(lock, 0o700); err != nil {
		t.Fatal(err)
	}
	called := false
	blocked := errors.New("managed files appeared")
	check := func() error {
		called = true
		if _, err := os.Stat(lock); err != nil {
			t.Fatalf("standalone update should hold its lock for recheck: %v", err)
		}
		return blocked
	}
	if _, err := applyStandaloneDirectory(target, stage, runtime.GOOS, 0, check); err == nil || called {
		t.Fatalf("standalone recheck ran while lock held: %v", err)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if _, err := applyStandaloneDirectory(target, stage, runtime.GOOS, 0, check); !errors.Is(err, blocked) || !called {
		t.Fatalf("standalone did not honor locked recheck: %v", err)
	}
	if _, err := os.Stat(lock); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("standalone lock was not released after recheck failure: %v", err)
	}
}
