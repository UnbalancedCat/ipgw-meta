package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	autostartAppName = "IPGW-Meta"
	autostartBundle  = "io.github.unbalancedcat.ipgw-meta"
)

func resolvedExecutablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve executable path: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(exe)
	if err == nil && resolved != "" {
		return resolved, nil
	}
	return exe, nil
}
