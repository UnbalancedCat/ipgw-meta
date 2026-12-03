package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"--version"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%q)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "IPGW-Meta WebUI") {
		t.Fatalf("unexpected version output: %q", out.String())
	}
}

func TestRunRejectsNonLoopbackWithoutToken(t *testing.T) {
	t.Setenv("IPGW_WEB_TOKEN", "")
	var out, errBuf bytes.Buffer
	code := run([]string{"--listen", "0.0.0.0:18765"}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("expected exit 2 on non-loopback without token, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "admin token") {
		t.Fatalf("expected admin token error message, got %q", errBuf.String())
	}
}
