package webui

import (
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// t.TempDir may have inherited permissions on Windows. Use an explicit private root.
func privateTestDir(t testing.TB) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "cfg")
	if err := config.EnsurePrivateDirectory(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestColdConfigPaths(t *testing.T) {
	for _, first := range []string{"desktop", "web", "cli", "concurrent"} {
		t.Run(first, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "empty", "cfg")
			store := &config.Store{Path: filepath.Join(dir, "config.yaml")}
			if checkConfigDirWritable(dir) || dataDirectoryState(dir) != "uninitialized" {
				t.Fatal("missing is not empty")
			}
			if _, e := os.Stat(dir); !os.IsNotExist(e) {
				t.Fatal("probe created directory")
			}
			var wg sync.WaitGroup
			for _, action := range []string{"desktop", "web", "cli"} {
				if first != "concurrent" && first != action {
					continue
				}
				wg.Go(func() {
					var err error
					switch action {
					case "desktop":
						_, err = NewServer(Options{ConfigBaseDir: dir, Gateway: &fakeGateway{}, Store: store, Window: &testDesktopWindow{}})
					case "web":
						err = SaveWebConfig(DefaultWebConfigPath(dir), DefaultWebConfig())
					case "cli":
						err = store.Save(config.Default())
					}
					if err != nil {
						t.Error(err)
					}
				})
			}
			wg.Wait()
			if !checkConfigDirWritable(dir) {
				t.Fatal("expected initialized private directory")
			}
			if err := store.Save(config.Default()); err != nil {
				t.Fatal(err)
			}
			if _, ok, e := store.Load(); e != nil || !ok {
				t.Fatal(ok, e)
			}
		})
	}
}
