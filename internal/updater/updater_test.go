package updater

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func buildSyntheticBundle(t *testing.T, version, goos, goarch string, asZip bool, binaryPayload string) ([]byte, string) {
	t.Helper()
	platform := goos + "-" + goarch
	bins := expectedBinaryNames(goos)

	files := map[string][]byte{
		"LICENSE":               []byte("MIT License\n"),
		"launcher-default.yaml": []byte("schema_version: 1\nmode: meta\ncohort: new-install\n"),
	}
	entries := make([]bundleManifestEntry, 0, len(bins))
	for _, b := range bins {
		content := []byte(binaryPayload + ":" + b)
		files[b] = content
		sum := sha256.Sum256(content)
		entries = append(entries, bundleManifestEntry{
			Path:   b,
			SHA256: hex.EncodeToString(sum[:]),
			Size:   int64(len(content)),
		})
	}
	manifestBytes, err := json.Marshal(bundleManifest{
		SchemaVersion: 1,
		Product:       "ipgw-meta",
		Module:        "github.com/UnbalancedCat/ipgw-meta",
		Version:       version,
		Platform:      platform,
		Entries:       entries,
	})
	if err != nil {
		t.Fatal(err)
	}
	files["bundle-manifest.json"] = manifestBytes

	var sumsBuf bytes.Buffer
	for name, data := range files {
		sum := sha256.Sum256(data)
		fmt.Fprintf(&sumsBuf, "%s  %s\n", hex.EncodeToString(sum[:]), name)
	}
	files["SHA256SUMS"] = sumsBuf.Bytes()

	var out bytes.Buffer
	if asZip {
		zw := zip.NewWriter(&out)
		for name, data := range files {
			w, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write(data); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		gzw := gzip.NewWriter(&out)
		tw := tar.NewWriter(gzw)
		for name, data := range files {
			if err := tw.WriteHeader(&tar.Header{
				Name: name,
				Mode: 0o644,
				Size: int64(len(data)),
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := tw.Write(data); err != nil {
				t.Fatal(err)
			}
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gzw.Close(); err != nil {
			t.Fatal(err)
		}
	}
	raw := out.Bytes()
	h := sha256.Sum256(raw)
	return raw, hex.EncodeToString(h[:])
}

func TestUpdaterCheckAndStandaloneApplyAndRollback(t *testing.T) {
	goos := runtime.GOOS
	goarch := runtime.GOARCH
	archiveName := platformArchiveName(goos, goarch)
	bundleBytes, bundleHash := buildSyntheticBundle(t, "v1.5.0", goos, goarch, goos == "windows", "NEW-V1.5.0")

	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "v1.5.0",
				HTMLURL: srv.URL + "/releases/v1.5.0",
				Assets: []githubAsset{
					{Name: archiveName, BrowserDownloadURL: srv.URL + "/" + archiveName, Size: int64(len(bundleBytes))},
					{Name: "SHA256SUMS", BrowserDownloadURL: srv.URL + "/SHA256SUMS"},
				},
			})
		case "/SHA256SUMS":
			fmt.Fprintf(w, "%s  %s\n", bundleHash, archiveName)
		case "/" + archiveName:
			_, _ = w.Write(bundleBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// 1. Standalone apply succeeds and replaces all three entries.
	dir := t.TempDir()
	bins := expectedBinaryNames(goos)
	for _, b := range bins {
		if err := os.WriteFile(filepath.Join(dir, b), []byte("OLD-V1.4.0:"+b), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	client := New(Options{
		CurrentVersion:   "v1.4.0",
		GOOS:             goos,
		GOARCH:           goarch,
		LatestReleaseURL: srv.URL + "/latest",
		ExecutablePath:   filepath.Join(dir, bins[1]),
		HTTPClient:       srv.Client(),
		AllowCustomHosts: true,
	})
	check, err := client.Check(context.Background())
	if err != nil || !check.UpdateAvailable || check.LatestVersion != "v1.5.0" {
		t.Fatalf("Check = (%#v, %v)", check, err)
	}
	res, err := client.Apply(context.Background(), check)
	if err != nil || res.Outcome != "updated" || res.Layout != "standalone" || res.UpdatedEntries != 3 {
		t.Fatalf("Apply = (%#v, %v)", res, err)
	}
	for _, b := range bins {
		got, err := os.ReadFile(filepath.Join(dir, b))
		if err != nil || string(got) != "NEW-V1.5.0:"+b {
			t.Fatalf("binary %s = %q (err=%v), want NEW-V1.5.0:%s", b, string(got), err, b)
		}
	}

	// 2. Rollback restores every original binary byte-for-byte on mid-apply failure.
	rbDir := t.TempDir()
	for _, b := range bins {
		if err := os.WriteFile(filepath.Join(rbDir, b), []byte("ORIG:"+b), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	failClient := New(Options{
		CurrentVersion:   "v1.4.0",
		GOOS:             goos,
		GOARCH:           goarch,
		LatestReleaseURL: srv.URL + "/latest",
		ExecutablePath:   filepath.Join(rbDir, bins[1]),
		HTTPClient:       srv.Client(),
		AllowCustomHosts: true,
		FailAfterEntry:   2,
	})
	if _, err := failClient.Apply(context.Background(), check); err == nil {
		t.Fatal("expected injected failure")
	}
	for _, b := range bins {
		got, err := os.ReadFile(filepath.Join(rbDir, b))
		if err != nil || string(got) != "ORIG:"+b {
			t.Fatalf("rollback binary %s = %q (err=%v), want ORIG:%s", b, string(got), err, b)
		}
	}

	t.Run("directory loses write access during download", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("requires unprivileged POSIX permissions")
		}
		defer os.Chmod(rbDir, 0755)
		late := New(Options{
			ExecutablePath: filepath.Join(rbDir, bins[1]), HTTPClient: srv.Client(), AllowCustomHosts: true,
			Progress: io.Discard,
			ProgressWidth: func() int {
				if err := os.Chmod(rbDir, 0555); err != nil {
					t.Fatal(err)
				}
				return 80
			},
		})
		if _, err := late.Apply(t.Context(), check); !errors.Is(err, os.ErrPermission) {
			t.Fatalf("expected permission error, got %v", err)
		}
		for _, b := range bins {
			if got, err := os.ReadFile(filepath.Join(rbDir, b)); err != nil || string(got) != "ORIG:"+b {
				t.Fatalf("entry changed: %s", b)
			}
		}
	})

	// 3. Up-to-date check reports UpdateAvailable=false.
	upClient := New(Options{
		CurrentVersion:   "v1.5.0",
		GOOS:             goos,
		GOARCH:           goarch,
		LatestReleaseURL: srv.URL + "/latest",
		HTTPClient:       srv.Client(),
		AllowCustomHosts: true,
	})
	upCheck, err := upClient.Check(context.Background())
	if err != nil || upCheck.UpdateAvailable {
		t.Fatalf("up-to-date Check = (%#v, %v)", upCheck, err)
	}
}

func TestUpdaterRejectsInsecureURLAndBadChecksum(t *testing.T) {
	client := New(Options{
		CurrentVersion:   "v1.4.0",
		LatestReleaseURL: "http://api.github.com/repos/UnbalancedCat/ipgw-meta/releases/latest",
	})
	if _, err := client.Check(context.Background()); !errors.Is(err, ErrInsecureURL) {
		t.Fatalf("http URL err = %v, want ErrInsecureURL", err)
	}

	untrusted := New(Options{
		CurrentVersion:   "v1.4.0",
		LatestReleaseURL: "https://evil.example/releases/latest",
	})
	if _, err := untrusted.Check(context.Background()); !errors.Is(err, ErrInsecureURL) {
		t.Fatalf("untrusted host err = %v, want ErrInsecureURL", err)
	}

	// Tampered checksum rejected before touching target directory.
	goos, goarch := "linux", "amd64"
	archiveName := platformArchiveName(goos, goarch)
	bundleBytes, _ := buildSyntheticBundle(t, "v1.5.0", goos, goarch, false, "PAYLOAD")
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "v1.5.0",
				Assets: []githubAsset{
					{Name: archiveName, BrowserDownloadURL: srv.URL + "/" + archiveName},
					{Name: "SHA256SUMS", BrowserDownloadURL: srv.URL + "/SHA256SUMS"},
				},
			})
		case "/SHA256SUMS":
			fmt.Fprintf(w, "0000000000000000000000000000000000000000000000000000000000000000  %s\n", archiveName)
		case "/" + archiveName:
			_, _ = w.Write(bundleBytes)
		}
	}))
	defer srv.Close()

	c := New(Options{
		CurrentVersion:   "v1.4.0",
		GOOS:             goos,
		GOARCH:           goarch,
		LatestReleaseURL: srv.URL + "/latest",
		HTTPClient:       srv.Client(),
		AllowCustomHosts: true,
	})
	chk, err := c.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Apply(context.Background(), chk); !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("tampered checksum err = %v, want ErrChecksumMismatch", err)
	}
}
