package keepalive

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDockerUserConfigLocks(t *testing.T) {
	base := os.Getenv("IPGW_TEST_IMAGE_CONFIG")
	if base == "" {
		base = filepath.Join(t.TempDir(), ".config")
		t.Setenv("HOME", "/")
		t.Setenv("XDG_CONFIG_HOME", base)
	} else if os.Geteuid() != 1000 || os.Getenv("XDG_CONFIG_HOME") != base {
		t.Fatal("image did not select the expected unprivileged UID/config directory")
	}
	var ui, other Group
	for _, addr := range []string{"10.10.0.1", "10.10.0.2"} {
		release, err := ui.Acquire(addr)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(release)
	}
	if ui.dir != filepath.Join(base, "ipgw-meta-locks") {
		t.Fatal(ui.dir)
	}
	if info, err := os.Stat(ui.dir); err != nil || info.Mode().Perm() != 0700 {
		t.Fatalf("lock directory: %v %v", info, err)
	}
	if _, err := other.Acquire("10.10.0.1"); !errors.Is(err, ErrBusy) {
		t.Fatalf("same exit: %v", err)
	}
}
