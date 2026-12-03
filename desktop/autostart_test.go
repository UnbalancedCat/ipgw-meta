package main

import (
	"strings"
	"testing"
)

func TestResolvedExecutablePath(t *testing.T) {
	p, err := resolvedExecutablePath()
	if err != nil {
		t.Fatalf("resolvedExecutablePath failed: %v", err)
	}
	if strings.TrimSpace(p) == "" {
		t.Fatal("expected non-empty executable path")
	}
}

func TestIsAutostartEnabledReadable(t *testing.T) {
	// Read-only check that querying OS autostart state succeeds cleanly
	// without mutating the developer's machine settings.
	if _, err := isAutostartEnabled(); err != nil {
		t.Fatalf("isAutostartEnabled failed: %v", err)
	}
}
