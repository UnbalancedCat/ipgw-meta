package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

func TestTransferCLI(t *testing.T) {
	root := t.TempDir()
	src := config.Store{Path: filepath.Join(root, "source", "config.yaml")}
	dst := config.Store{Path: filepath.Join(root, "target", "config.yaml")}
	file := filepath.Join(root, "profiles.json")
	cfg := config.Default()
	cfg.Profiles["a"] = config.Profile{Username: "original-user", Credential: config.CredentialRef{Provider: config.ProviderPrompt}}
	cfg.Profiles["b"] = cfg.Profiles["a"]
	cfg.DefaultProfile = "a"
	if err := src.Save(cfg); err != nil {
		t.Fatal(err)
	}
	gw := &recordingGateway{}
	run := func(path string, exit int, args ...string) map[string]any {
		t.Helper()
		code, out, diag := executeWithRecordingGateway(t.Context(), ModeMeta, append([]string{"--config", path, "--json", "profile"}, args...), false, gw)
		if code != exit || diag != "" || strings.Contains(out, "original-user") || strings.Contains(out, "LOCAL_REF") {
			t.Fatalf("exit=%d want %d", code, exit)
		}
		return decodeSingleEnvelope(t, []byte(out))
	}
	run(src.Path, 2, "export", file)
	run(src.Path, 2, "export", file, "--profile", "a", "--all")
	run(src.Path, 0, "export", file, "--all")
	run(dst.Path, 0, "import", file)
	run(dst.Path, 2, "import", file, "--yes", "--credential", "a=prompt")
	run(dst.Path, 2, "import", file, "--yes", "--credential", "a=keyring")
	if _, err := os.Stat(dst.Path); !os.IsNotExist(err) {
		t.Fatal("unexpected write")
	}
	delete(cfg.Profiles, "a")
	cfg.DefaultProfile = "b"
	if err := dst.Save(cfg); err != nil {
		t.Fatal(err)
	}
	run(dst.Path, 2, "import", file, "--credential", "a=env:LOCAL_REF", "--yes")
	result := run(dst.Path, 0, "import", file, "--skip-existing", "--credential", "a=env:LOCAL_REF", "--yes")
	if objectField(t, result, "data")["added"] != float64(1) {
		t.Fatal("missing addition")
	}
	got, _, err := dst.Load()
	if err != nil || got.DefaultProfile != "b" || got.Profiles["a"].Credential.Reference != "LOCAL_REF" {
		t.Fatal("wrong merge")
	}
	run(dst.Path, 0, "import", file, "--skip-existing", "--yes")
	if gw.totalCalls() != 0 {
		t.Fatal("unexpected network activity")
	}
}
