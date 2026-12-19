package webui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type testDesktopWindow struct {
	WindowController
	dragCalls int
	anchorX   *int32
	anchorY   *int32
	dropCalls int
	dropX     int
	dropY     int
	err       error
}

func (w *testDesktopWindow) SetMode(string) error      { return w.err }
func (w *testDesktopWindow) SetAlwaysOnTop(bool) error { return w.err }
func (w *testDesktopWindow) TrayExpand() error         { return w.err }
func (w *testDesktopWindow) TrayDrag(anchorX, anchorY *int32) {
	w.dragCalls++
	w.anchorX, w.anchorY = anchorX, anchorY
}
func (w *testDesktopWindow) TrayDrop(dx, dy int) error {
	w.dropCalls++
	w.dropX, w.dropY = dx, dy
	return w.err
}

func TestHandleDesktopWindowTrayDrop(t *testing.T) {
	for _, test := range []struct {
		name   string
		body   string
		status int
	}{
		{"signed offsets", `{"action":"tray_drop","dx":-29,"dy":0}`, http.StatusOK},
		{"missing offset", `{"action":"tray_drop","dx":-29}`, http.StatusBadRequest},
		{"null offset", `{"action":"tray_drop","dx":null,"dy":0}`, http.StatusBadRequest},
		{"fractional offset", `{"action":"tray_drop","dx":1.25,"dy":0}`, http.StatusBadRequest},
		{"out of range offset", `{"action":"tray_drop","dx":2147483648,"dy":0}`, http.StatusBadRequest},
	} {
		t.Run(test.name, func(t *testing.T) {
			window := &testDesktopWindow{}
			server := &Server{opts: Options{Window: window}}
			response := httptest.NewRecorder()
			server.handleDesktopWindow(response, httptest.NewRequest(http.MethodPost, "/api/v1/desktop/window", strings.NewReader(test.body)))
			if response.Code != test.status {
				t.Fatalf("unexpected status %d: %s", response.Code, response.Body)
			}
			if test.status == http.StatusOK {
				if window.dropCalls != 1 || window.dropX != -29 || window.dropY != 0 {
					t.Fatalf("unexpected drop (%d, %d), calls = %d", window.dropX, window.dropY, window.dropCalls)
				}
			} else if window.dropCalls != 0 {
				t.Fatal("invalid payload reached the window controller")
			}
		})
	}
}

func TestHandleDesktopWindowTrayDrag(t *testing.T) {
	for _, test := range []struct {
		name   string
		body   string
		status int
	}{
		{"legacy", `{"action":"tray_drag"}`, http.StatusOK},
		{"anchored", `{"action":"tray_drag","anchor_x":39,"anchor_y":0}`, http.StatusOK},
		{"missing coordinate", `{"action":"tray_drag","anchor_x":39}`, http.StatusBadRequest},
		{"fractional anchor", `{"action":"tray_drag","anchor_x":1.25,"anchor_y":0}`, http.StatusBadRequest},
	} {
		t.Run(test.name, func(t *testing.T) {
			window := &testDesktopWindow{}
			server := &Server{opts: Options{Window: window}}
			response := httptest.NewRecorder()
			server.handleDesktopWindow(response, httptest.NewRequest(http.MethodPost, "/api/v1/desktop/window", strings.NewReader(test.body)))
			if response.Code != test.status {
				t.Fatalf("unexpected status %d: %s", response.Code, response.Body)
			}
			switch test.name {
			case "legacy":
				if window.dragCalls != 1 || window.anchorX != nil || window.anchorY != nil {
					t.Fatal("legacy drag did not start without an anchor")
				}
			case "anchored":
				if window.dragCalls != 1 || window.anchorX == nil || window.anchorY == nil ||
					*window.anchorX != 39 || *window.anchorY != 0 {
					t.Fatal("drag did not preserve the supplied anchor")
				}
			default:
				if window.dragCalls != 0 {
					t.Fatal("invalid payload reached the window controller")
				}
			}
		})
	}
}

func TestHandleDesktopWindowStateFailure(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
	}{
		{"mode", `{"action":"set_mode","mode":"mini"}`},
		{"always on top", `{"action":"set_always_on_top","enabled":false}`},
		{"tray drop", `{"action":"tray_drop","dx":4,"dy":8}`},
		{"tray expand", `{"action":"tray_expand"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := &Server{opts: Options{Window: &testDesktopWindow{err: errors.New("private state write failure")}}}
			response := httptest.NewRecorder()
			server.handleDesktopWindow(response, httptest.NewRequest(http.MethodPost, "/api/v1/desktop/window", strings.NewReader(test.body)))
			var payload apiEnvelope
			if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if response.Code != http.StatusInternalServerError || payload.OK || payload.Error == nil ||
				payload.Error.Code != "state_error" || payload.Error.Message != "could not update desktop window" {
				t.Fatalf("unexpected state failure: %d %s", response.Code, response.Body)
			}
		})
	}
}

type windowSnapshotRecorder struct {
	*httptest.ResponseRecorder
	cancel context.CancelFunc
}

func (r windowSnapshotRecorder) Flush() {
	r.ResponseRecorder.Flush()
	if strings.Contains(r.Body.String(), "event: preferences\n") {
		r.cancel()
	}
}

func TestDesktopEventStreamResendsWindowPreferences(t *testing.T) {
	state := NewStateStore("")
	server, err := NewServer(Options{Gateway: &fakeGateway{}, Store: newFakeStore(), StateStore: state, Window: &testDesktopWindow{}})
	if err != nil {
		t.Fatal(err)
	}

	for _, mode := range []string{"mini", "full"} {
		pinned := true
		if _, err := state.UpdateWindowPreferences(mode, &pinned); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/events", nil).WithContext(ctx)
		response := windowSnapshotRecorder{httptest.NewRecorder(), cancel}
		server.handleEvents(response, req)
		cancel()
		body := response.Body.String()
		if !strings.Contains(body, "event: preferences\n") || !strings.Contains(body, `"window_mode":"`+mode+`"`) || !strings.Contains(body, `"mini_always_on_top":true`) {
			t.Fatalf("missing current desktop preferences in handshake for %s", mode)
		}
	}
}
