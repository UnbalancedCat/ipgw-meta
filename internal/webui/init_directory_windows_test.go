package webui

import (
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"os"
	"path/filepath"
	"testing"
)

func TestExistingInheritedDirectoryIsNotRepaired(t *testing.T) {
	dir := filepath.Join(privateTestDir(t), "inherited")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if dataDirectoryState(dir) != "invalid" {
		t.Fatal("expected inherited DACL")
	}
	if config.EnsurePrivateDirectory(dir) == nil || SaveWebConfig(DefaultWebConfigPath(dir), DefaultWebConfig()) == nil || checkConfigDirWritable(dir) {
		t.Fatal("accepted inherited root")
	}
	if _, err := NewServer(Options{ConfigBaseDir: dir, Store: &config.Store{Path: filepath.Join(dir, "config.yaml")}, Gateway: &fakeGateway{}}); err != nil {
		t.Fatal(err)
	}
	if dataDirectoryState(dir) != "invalid" {
		t.Fatal("unexpected permission change")
	}
	if entries, e := os.ReadDir(dir); e != nil || len(entries) > 0 {
		t.Fatal("wrote to inherited root", e)
	}
}
