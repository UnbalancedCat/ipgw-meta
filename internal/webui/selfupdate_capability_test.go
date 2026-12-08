package webui

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectSelfUpdateCapability(t *testing.T) {
	docker, resolve, owner, writable, goos, arch := detectDockerFn, resolveExecutableFn, detectLinuxPkgOwnerFn, dirWritableFn, selfUpdateGOOS, selfUpdateGOARCH
	t.Cleanup(func() {
		detectDockerFn, resolveExecutableFn, detectLinuxPkgOwnerFn, dirWritableFn, selfUpdateGOOS, selfUpdateGOARCH = docker, resolve, owner, writable, goos, arch
	})
	for _, tc := range []struct {
		name, dir, owner, arch, method, reason, errorText string
		docker, writable, desktop                         bool
	}{
		{name: "docker desktop", docker: true, desktop: true, method: "docker", reason: "docker", errorText: "Docker"},
		{name: "dpkg", dir: "/usr/bin", owner: "deb", arch: "amd64", method: "deb", reason: "managed_by_dpkg", errorText: "deb"},
		{name: "rpm", dir: "/usr/bin", owner: "rpm", arch: "amd64", method: "rpm", reason: "managed_by_rpm", errorText: "rpm"},
		{name: "system directory", dir: "/usr/local/bin", arch: "amd64", method: "manual", reason: "install_dir_not_writable", errorText: "not writable"},
		{name: "user directory", dir: t.TempDir(), arch: "arm64", method: "in_place", writable: true},
		{name: "unsupported desktop", dir: "/usr/bin", arch: "arm64", desktop: true, method: "unsupported", reason: "unsupported_platform", errorText: "no prebuilt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.FromSlash(tc.dir)
			exe := filepath.Join(dir, "ipgw")
			selfUpdateGOOS, selfUpdateGOARCH = "linux", tc.arch
			detectDockerFn = func() bool { return tc.docker }
			resolveExecutableFn = func() (string, error) {
				if tc.docker {
					t.Fatal("resolved path in Docker")
				}
				return exe, nil
			}
			detectLinuxPkgOwnerFn = func(path string) string {
				if path != exe {
					t.Fatal(path)
				}
				return tc.owner
			}
			dirWritableFn = func(path string) bool {
				if path != dir || tc.owner != "" || tc.method == "unsupported" {
					t.Fatal("unexpected write check", path)
				}
				return tc.writable
			}
			cap := DetectSelfUpdateCapability(tc.desktop)
			if cap != (SelfUpdateCapability{CanSelfUpdate: tc.method == "in_place", UpdateMethod: tc.method, DisabledReason: tc.reason, InstallDir: dir}) {
				t.Fatal(cap)
			}
			if !cap.CanSelfUpdate {
				u := NewSelfUpdater(nil, nil, tc.desktop, nil)
				if _, err := u.Start("ui-v1.2.3"); err == nil || !strings.Contains(err.Error(), tc.errorText) || u.Status().State != UpdateIdle {
					t.Fatal(err, u.Status())
				}
			}
			opts := Options{Gateway: &fakeGateway{}, Store: &fakeStore{}}
			if tc.desktop {
				opts.OnOpenDashboard = func() {}
			}
			srv, err := NewServer(opts)
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/system/info", nil))
			var body struct{ Data map[string]any }
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != 200 {
				t.Fatal(err, rec.Code)
			}
			if body.Data["can_self_update"] != cap.CanSelfUpdate || body.Data["update_method"] != tc.method {
				t.Fatal(body.Data)
			}
			for key, want := range map[string]string{"self_update_disabled_reason": tc.reason, "install_dir": dir} {
				value, present := body.Data[key]
				if present != (want != "") || present && value != want {
					t.Fatalf("%s=%v, expected %q", key, value, want)
				}
			}
		})
	}
}
