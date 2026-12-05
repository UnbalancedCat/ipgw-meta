package webui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNormalizeCoreVersion(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "", want: DefaultCoreVersion},
		{in: "   ", want: DefaultCoreVersion},
		{in: "dev", want: DefaultCoreVersion},
		{in: " v1.7.1 ", want: "v1.7.1"},
		{in: "v1.8.0", want: "v1.8.0"},
	}
	for _, tt := range tests {
		if got := NormalizeCoreVersion(tt.in); got != tt.want {
			t.Errorf("NormalizeCoreVersion(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNewServerCoreVersionNormalization(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty defaults to DefaultCoreVersion", in: "", want: DefaultCoreVersion},
		{name: "dev defaults to DefaultCoreVersion", in: "dev", want: DefaultCoreVersion},
		{name: "explicit injected version preserved", in: "v1.9.0", want: "v1.9.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, err := NewServer(Options{
				ListenAddr:    "127.0.0.1:0",
				ConfigBaseDir: t.TempDir(),
				Version:       "ui-v0.1.6-beta",
				CoreVersion:   tt.in,
				Gateway:       &fakeGateway{},
				Store:         newFakeStore(),
			})
			if err != nil {
				t.Fatalf("NewServer: %v", err)
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/status", nil)
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET /api/v1/auth/status = %d, want 200", rec.Code)
			}
			var body struct {
				Data struct {
					CoreVersion string `json:"core_version"`
				} `json:"data"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Data.CoreVersion != tt.want {
				t.Errorf("core_version = %q, want %q", body.Data.CoreVersion, tt.want)
			}
		})
	}
}
