//go:build !windows

package updater

import "os"

func isManagedActiveLink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}

func installedHardLinks(_ string) ([]string, error) { return nil, nil }

func windowsRootCandidates(_ string) []string { return nil }
