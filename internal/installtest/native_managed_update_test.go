//go:build linux || darwin || windows

package installtest

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/UnbalancedCat/ipgw-meta/internal/cli"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/updater"
)

const (
	testUpdateRelease = "IPGW_INSTALLTEST_UPDATE_RELEASE"
	testUpdateCA      = "IPGW_INSTALLTEST_UPDATE_CA"
	testUpdateCurrent = "v1.0.0"
	testUpdateTarget  = "v2.0.0"
)

// The managed fixture installs a copy of this test executable as its CLI.
// The packaged launcher starts it through PATH. The test executable injects
// a loopback release client into the real CLI command.
func TestMain(m *testing.M) {
	releaseURL := os.Getenv(testUpdateRelease)
	if releaseURL == "" {
		os.Exit(m.Run())
	}
	ca, err := os.ReadFile(os.Getenv(testUpdateCA))
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(ca) {
		fmt.Fprintln(os.Stderr, "failed to load the release fixture CA")
		os.Exit(1)
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}
	client := updater.New(updater.Options{
		CurrentVersion:   testUpdateCurrent,
		LatestReleaseURL: releaseURL,
		HTTPClient:       &http.Client{Transport: transport},
		AllowCustomHosts: true,
	})
	os.Exit(cli.Execute(context.Background(), cli.Options{
		Mode:       cli.ModeMeta,
		Args:       os.Args[1:],
		NewGateway: func(config.Paths) cli.Gateway { return nil },
		Updater:    client,
		Input:      os.Stdin,
		Out:        os.Stdout,
		Err:        os.Stderr,
		Version:    testUpdateCurrent,
	}))
}

func nativeUpdaterHelper(t *testing.T) []byte {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}
	return readBoundedRegularFile(t, executable, 64<<20, "updater fixture executable")
}

func nativeManagedLauncher(t *testing.T, root, installer, name string, readEntry func(*testing.T, string, string) []byte) []byte {
	t.Helper()
	if nativeInstallArtifactConfigured() {
		return readEntry(t, prepareNativeInstallAsset(t, root).bundlePath, name)
	}
	if nativeInstallArtifactRequired() {
		t.Fatal("native install artifact is required but not configured")
	}
	launcher := filepath.Join(root, "fixture-"+name)
	command := exec.Command("go", "build", "-trimpath", "-o", launcher, "./cmd/ipgw")
	command.Dir = filepath.Dir(installer)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build the fixture launcher: %v\n%s", err, output)
	}
	return readBoundedRegularFile(t, launcher, 64<<20, "fixture launcher")
}

func nativeUpdateServer(t *testing.T, root, scriptPath, bundlePath, bundleHash string) map[string]string {
	t.Helper()
	assetName := "ipgw-meta-" + runtime.GOOS + "-" + runtime.GOARCH + ".tar.gz"
	scriptName := "install.sh"
	if runtime.GOOS == "windows" {
		assetName = "ipgw-meta-" + runtime.GOOS + "-" + runtime.GOARCH + ".zip"
		scriptName = "install.ps1"
	}
	script := readBoundedRegularFile(t, scriptPath, 1<<20, "update installer")
	bundle := readBoundedRegularFile(t, bundlePath, 128<<20, "update bundle")
	checksums := fmt.Sprintf("%s  %s\n%s  %s\n", bundleHash, assetName, hashNativeFile(t, scriptPath), scriptName)
	assets := map[string][]byte{
		assetName:    bundle,
		scriptName:   script,
		"SHA256SUMS": []byte(checksums),
	}
	type releaseAsset struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
		Size int    `json:"size"`
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latest" {
			release := struct {
				Tag    string         `json:"tag_name"`
				Assets []releaseAsset `json:"assets"`
			}{Tag: testUpdateTarget}
			for _, name := range []string{assetName, scriptName, "SHA256SUMS"} {
				release.Assets = append(release.Assets, releaseAsset{Name: name, URL: "https://" + r.Host + "/" + name, Size: len(assets[name])})
			}
			_ = json.NewEncoder(w).Encode(release)
			return
		}
		if content, exists := assets[r.URL.Path[1:]]; exists {
			_, _ = w.Write(content)
		} else {
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	caPath := filepath.Join(root, "fixture-release-ca.pem")
	if err := os.WriteFile(caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0o600); err != nil {
		t.Fatalf("write the test release CA: %v", err)
	}
	return map[string]string{testUpdateRelease: server.URL + "/latest", testUpdateCA: caPath}
}

func runNativeManagedUpdate(t *testing.T, root string, environment []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, "sh", "-c", "exec ipgw --json update --yes")
	if runtime.GOOS == "windows" {
		command = exec.CommandContext(ctx, "cmd.exe", "/d", "/c", "ipgw --json update --yes")
	}
	command.Dir = root
	command.Env = environment
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("run packaged launcher update via PATH: %v\n%s", err, output)
	}
	var result struct {
		OK   bool                `json:"ok"`
		Data updater.ApplyResult `json:"data"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatalf("decode PATH update output: %v\n%s", err, output)
	}
	if !result.OK || result.Data.Layout != "installer" || result.Data.Outcome != "updated" ||
		result.Data.TargetVersion != testUpdateTarget || result.Data.UpdatedEntries != 3 {
		t.Fatalf("unexpected PATH update result: %s", output)
	}
}
