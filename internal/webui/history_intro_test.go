package webui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDevPreviewScopeAndUpdateCheck(t *testing.T) {
	for _, version := range []string{"dev", "dev-local"} {
		s := testBillServer(t, privateTestDir(t), newFakeStore(), &fakeGateway{})
		s.opts.Version = version
		s.opts.UIReleasesURL = "invalid"
		w := httptest.NewRecorder()
		s.handleUpdateCheck(w, httptest.NewRequest("GET", "/", nil))
		var result struct{ Data DualUpdateCheckResult }
		if e := json.Unmarshal(w.Body.Bytes(), &result); e != nil || result.Data.UI.CurrentVersion != version || result.Data.UI.Error != "" || result.Data.UI.UpdateAvailable {
			t.Fatal("dev checked releases", e)
		}
		preview := func() bool {
			w := httptest.NewRecorder()
			s.handleDevPreview(w, httptest.NewRequest("POST", "/", nil))
			var resp struct{ Data struct{ Show bool } }
			if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &resp) != nil {
				t.Fatal("preview failed")
			}
			return resp.Data.Show
		}
		if !preview() || !preview() {
			t.Fatal("preview per web load")
		}
		prefs := s.stateStore.Preferences()
		prefs.DevHistoryPreview = boolPtr(false)
		if _, e := s.stateStore.SetPreferences(prefs); e != nil || preview() {
			t.Fatal("opt out", e)
		}
		prefs.DevHistoryPreview = nil
		if _, e := s.stateStore.SetPreferences(prefs); e != nil || preview() {
			t.Fatal("old client reset opt out", e)
		}
		s.opts.Window = &testDesktopWindow{}
		prefs.DevHistoryPreview = boolPtr(true)
		prefs.WindowMode = "mini"
		if _, e := s.stateStore.SetPreferences(prefs); e != nil || preview() {
			t.Fatal("mini consumed preview", e)
		}
		prefs.WindowMode = "full"
		if _, e := s.stateStore.SetPreferences(prefs); e != nil || !preview() || preview() {
			t.Fatal("expected one desktop preview", e)
		}
		if s.stateStore.LastSeenVersion() != "" {
			t.Fatal("preview modified release state")
		}
	}
}

func TestHistoryReleaseIntroOffline(t *testing.T) {
	for _, seen := range []string{"", "ui-v0.1.16-beta"} {
		s := testBillServer(t, privateTestDir(t), newFakeStore(), &fakeGateway{})
		s.opts.Version = "ui-v0.2.0-beta"
		s.opts.UIReleasesURL = "invalid"
		if e := s.stateStore.SetLastSeenVersion(seen); e != nil {
			t.Fatal(e)
		}
		check := func() bool {
			w := httptest.NewRecorder()
			s.handleUpdateChangelog(w, httptest.NewRequest("GET", "/?only_check=1", nil))
			var resp struct{ Data ChangelogResponse }
			if json.Unmarshal(w.Body.Bytes(), &resp) != nil || resp.Data.Error != "" || resp.Data.CurrentVersion != s.opts.Version {
				t.Fatal("intro unavailable offline")
			}
			return resp.Data.ShouldShowWhatsNew
		}
		if !check() {
			t.Fatal("missing release note")
		}
		s.handleUpdateChangelogSeen(httptest.NewRecorder(), httptest.NewRequest("POST", "/", nil))
		if check() {
			t.Fatal("repeated release note")
		}
	}
}
