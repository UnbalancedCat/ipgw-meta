package updater

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type bundleManifest struct {
	SchemaVersion int                   `json:"schema_version"`
	Product       string                `json:"product"`
	Module        string                `json:"module"`
	Layout        string                `json:"layout"`
	Version       string                `json:"version"`
	Platform      string                `json:"platform"`
	Entries       []bundleManifestEntry `json:"entries"`
}

type bundleManifestEntry struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

func expectedBinaryNames(goos string) []string {
	suffix := ""
	if goos == "windows" {
		suffix = ".exe"
	}
	return []string{"ipgw" + suffix, "ipgw-meta" + suffix, "ipgw-legacy" + suffix}
}

func allowedBundleMembers(goos string) map[string]bool {
	allowed := map[string]bool{
		"LICENSE":               true,
		"launcher-default.yaml": true,
		"bundle-manifest.json":  true,
		"SHA256SUMS":            true,
	}
	for _, bin := range expectedBinaryNames(goos) {
		allowed[bin] = true
	}
	return allowed
}

func cleanArchiveMemberName(raw string) (string, error) {
	if raw == "" || strings.ContainsAny(raw, "\\:\x00") {
		return "", ErrArchiveUnsafe
	}
	trimmed := strings.TrimPrefix(raw, "./")
	if strings.HasPrefix(trimmed, "/") || strings.Contains(trimmed, "..") {
		return "", ErrArchiveUnsafe
	}
	cleaned := path.Clean(trimmed)
	if cleaned == "." || cleaned == "" || strings.Contains(cleaned, "/") {
		return "", ErrArchiveUnsafe
	}
	return cleaned, nil
}

func extractAndVerifyBundle(archivePath, stageDir, expectedVersion, expectedPlatform, goos string) error {
	allowed := allowedBundleMembers(goos)
	seen := make(map[string]bool)

	if strings.HasSuffix(archivePath, ".zip") {
		if err := extractZipBounded(archivePath, stageDir, allowed, seen); err != nil {
			return err
		}
	} else if strings.HasSuffix(archivePath, ".tar.gz") {
		if err := extractTarGzBounded(archivePath, stageDir, allowed, seen); err != nil {
			return err
		}
	} else {
		return ErrArchiveUnsafe
	}

	// Ensure all required members exist.
	for name := range allowed {
		if !seen[name] {
			return ErrArchiveUnsafe
		}
	}

	// Verify inner SHA256SUMS.
	innerSumsRaw, err := os.ReadFile(filepath.Join(stageDir, "SHA256SUMS"))
	if err != nil {
		return ErrChecksumMismatch
	}
	innerSums, err := parseSHA256SUMS(innerSumsRaw)
	if err != nil {
		return err
	}
	for name, expectedHash := range innerSums {
		if !allowed[name] || name == "SHA256SUMS" {
			return ErrChecksumMismatch
		}
		gotHash, _, err := hashAndSizeFile(filepath.Join(stageDir, name))
		if err != nil || !strings.EqualFold(gotHash, expectedHash) {
			return ErrChecksumMismatch
		}
	}

	// Verify canonical bundle-manifest.json.
	manifestRaw, err := os.ReadFile(filepath.Join(stageDir, "bundle-manifest.json"))
	if err != nil {
		return ErrManifestInvalid
	}
	var manifest bundleManifest
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		return ErrManifestInvalid
	}
	if manifest.SchemaVersion != 1 || manifest.Product != "ipgw-meta" ||
		manifest.Version != expectedVersion || manifest.Platform != expectedPlatform {
		return ErrManifestInvalid
	}

	expectedBins := expectedBinaryNames(goos)
	if len(manifest.Entries) != len(expectedBins) {
		return ErrManifestInvalid
	}
	entryMap := make(map[string]bundleManifestEntry, len(manifest.Entries))
	for _, entry := range manifest.Entries {
		if _, dup := entryMap[entry.Path]; dup {
			return ErrManifestInvalid
		}
		entryMap[entry.Path] = entry
	}
	for _, binName := range expectedBins {
		entry, ok := entryMap[binName]
		if !ok {
			return ErrManifestInvalid
		}
		gotHash, gotSize, err := hashAndSizeFile(filepath.Join(stageDir, binName))
		if err != nil || gotSize != entry.Size || !strings.EqualFold(gotHash, entry.SHA256) {
			return ErrManifestInvalid
		}
	}
	return nil
}

func extractZipBounded(archivePath, stageDir string, allowed, seen map[string]bool) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return ErrArchiveUnsafe
	}
	defer zr.Close()

	if len(zr.File) == 0 || len(zr.File) > maxArchiveEntries {
		return ErrArchiveUnsafe
	}
	var total int64
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || f.Mode()&os.ModeSymlink != 0 || !f.Mode().IsRegular() {
			return ErrArchiveUnsafe
		}
		name, err := cleanArchiveMemberName(f.Name)
		if err != nil || !allowed[name] || seen[name] {
			return ErrArchiveUnsafe
		}
		seen[name] = true
		rc, err := f.Open()
		if err != nil {
			return err
		}
		written, writeErr := writeExtractedFile(filepath.Join(stageDir, name), rc, maxEntryBytes)
		_ = rc.Close()
		if writeErr != nil {
			return writeErr
		}
		total += written
		if total > maxExtractTotal {
			return ErrSizeLimitExceeded
		}
	}
	return nil
}

func extractTarGzBounded(archivePath, stageDir string, allowed, seen map[string]bool) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	gzr, err := gzip.NewReader(f)
	if err != nil {
		return ErrArchiveUnsafe
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	var total int64
	count := 0
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return ErrArchiveUnsafe
		}
		count++
		if count > maxArchiveEntries {
			return ErrArchiveUnsafe
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeRegA {
			return ErrArchiveUnsafe
		}
		name, err := cleanArchiveMemberName(hdr.Name)
		if err != nil || !allowed[name] || seen[name] {
			return ErrArchiveUnsafe
		}
		seen[name] = true
		written, err := writeExtractedFile(filepath.Join(stageDir, name), tr, maxEntryBytes)
		if err != nil {
			return err
		}
		total += written
		if total > maxExtractTotal {
			return ErrSizeLimitExceeded
		}
	}
	return nil
}

func writeExtractedFile(dest string, r io.Reader, limit int64) (int64, error) {
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	n, copyErr := io.Copy(out, io.LimitReader(r, limit+1))
	closeErr := out.Close()
	if copyErr != nil {
		return 0, copyErr
	}
	if closeErr != nil {
		return 0, closeErr
	}
	if n > limit {
		return 0, ErrSizeLimitExceeded
	}
	return n, nil
}

func hashAndSizeFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func copyFileMode(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func fmtSafeErr(msg string, err error) error {
	return fmt.Errorf("%s: %w", msg, err)
}
