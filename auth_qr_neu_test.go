package ipgw

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoginNEUAppQRSuccess(t *testing.T) {
	const (
		tokenCanary = "NEU-QR-TOKEN-CANARY"
		qrURLCanary = "https://pass.neu.edu.cn/tpass/qrLogin?action=scan&t=" + tokenCanary
	)
	var (
		online   atomic.Bool
		pollStep atomic.Int32
	)
	rt := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/":
			return testResponse(r, http.StatusFound, "", "http://ipgw.neu.edu.cn/?ac_id=15"), nil
		case "/cgi-bin/rad_user_info":
			if online.Load() {
				return testResponse(r, http.StatusOK, `{"error":"ok","user_name":"20260001","online_ip":"10.0.0.10"}`, ""), nil
			}
			return testResponse(r, http.StatusOK, `not_online_error`, ""), nil
		case "/tpass/login":
			return testResponse(r, http.StatusOK, `<html><body><form id="loginForm" action="/tpass/login"></form></body></html>`, ""), nil
		case "/tpass/qrLogin":
			switch r.URL.Query().Get("action") {
			case "create":
				if r.URL.Query().Get("service") == "" {
					t.Errorf("expected service query param on action=create")
				}
				return testResponse(r, http.StatusOK, `{"status":"ok","token":"`+tokenCanary+`","qrUrl":"`+qrURLCanary+`"}`, ""), nil
			case "check":
				if r.URL.Query().Get("t") != tokenCanary {
					t.Errorf("unexpected token on action=check")
				}
				switch pollStep.Add(1) {
				case 1:
					return testResponse(r, http.StatusOK, `{"status":"waiting"}`, ""), nil
				case 2:
					return testResponse(r, http.StatusOK, `{"status":"scanned"}`, ""), nil
				default:
					return testResponse(r, http.StatusOK, `{"status":"ok","redirect_url":"http://ipgw.neu.edu.cn/srun_portal_sso?ac_id=15&ticket=ST-NEU-QR-1"}`, ""), nil
				}
			default:
				return testResponse(r, http.StatusNotFound, "", ""), nil
			}
		case "/v1/srun_portal_sso":
			if r.URL.Query().Get("ticket") != "ST-NEU-QR-1" {
				return testResponse(r, http.StatusBadRequest, "bad ticket", ""), nil
			}
			online.Store(true)
			return testResponse(r, http.StatusOK, `{"code":0,"message":"success"}`, ""), nil
		default:
			return testResponse(r, http.StatusNotFound, "", ""), nil
		}
	})

	var (
		mu             sync.Mutex
		events         []Event
		receivedPrompt QRCodePrompt
	)
	client, err := NewClient(
		WithRoundTripper(rt),
		WithObserver(ObserverFunc(func(_ context.Context, event Event) {
			mu.Lock()
			events = append(events, event)
			mu.Unlock()
		})),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	client.pollInterval = time.Millisecond

	result, err := client.Login(context.Background(), LoginRequest{
		Method:           AuthMethodTerminalQR,
		QRProvider:       QRProviderNEU,
		ExpectedUsername: "20260001",
		Interactions: InteractionHandlerFunc(func(_ context.Context, prompt QRCodePrompt) error {
			receivedPrompt = prompt
			return nil
		}),
	})
	if err != nil {
		t.Fatalf("Login(NEU QR) error = %v", err)
	}
	if result.Outcome != LoginLoggedIn || result.Status.Session != SessionOnline || result.Status.Username != "20260001" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if receivedPrompt.Provider != QRProviderNEU || receivedPrompt.Payload != qrURLCanary {
		t.Fatalf("unexpected QR prompt: provider=%q", receivedPrompt.Provider)
	}

	scannedEvents := 0
	for _, ev := range events {
		if ev.Phase == "qr_scanned" {
			scannedEvents++
		}
		if strings.Contains(ev.Phase, tokenCanary) || strings.Contains(ev.Outcome, tokenCanary) {
			t.Fatalf("token leaked into observer event: %#v", ev)
		}
	}
	if scannedEvents != 1 {
		t.Fatalf("expected 1 qr_scanned event, got %d", scannedEvents)
	}
}

func TestLoginNEUAppQRCanceledAndExpired(t *testing.T) {
	for _, tc := range []struct {
		name       string
		pollStatus string
	}{
		{name: "canceled", pollStatus: "cancel"},
		{name: "expired", pollStatus: "expired"},
		{name: "invalid", pollStatus: "invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const tokenCanary = "NEU-QR-SECRET-TOKEN"
			rt := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				switch r.URL.Path {
				case "/":
					return testResponse(r, http.StatusFound, "", "http://ipgw.neu.edu.cn/?ac_id=15"), nil
				case "/cgi-bin/rad_user_info":
					return testResponse(r, http.StatusOK, `not_online_error`, ""), nil
				case "/tpass/login":
					return testResponse(r, http.StatusOK, `<html><body><form id="loginForm" action="/tpass/login"></form></body></html>`, ""), nil
				case "/tpass/qrLogin":
					if r.URL.Query().Get("action") == "create" {
						return testResponse(r, http.StatusOK, `{"status":"ok","token":"`+tokenCanary+`","qrUrl":"https://pass.neu.edu.cn/tpass/scan?t=`+tokenCanary+`"}`, ""), nil
					}
					return testResponse(r, http.StatusOK, `{"status":"`+tc.pollStatus+`"}`, ""), nil
				default:
					return testResponse(r, http.StatusNotFound, "", ""), nil
				}
			})

			client, err := NewClient(WithRoundTripper(rt))
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}
			client.pollInterval = time.Millisecond

			_, err = client.Login(context.Background(), LoginRequest{
				Method:           AuthMethodTerminalQR,
				QRProvider:       QRProviderNEU,
				ExpectedUsername: "20260001",
				Interactions:     InteractionHandlerFunc(func(_ context.Context, _ QRCodePrompt) error { return nil }),
			})
			if CodeOf(err) != CodeInteractionRequired {
				t.Fatalf("CodeOf(err) = %q, want %q (err=%v)", CodeOf(err), CodeInteractionRequired, err)
			}
			if strings.Contains(err.Error(), tokenCanary) {
				t.Fatalf("token leaked in error: %v", err)
			}
		})
	}
}

func TestInvalidQRProviderRejected(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if _, err := client.Login(context.Background(), LoginRequest{
		Method:           AuthMethodTerminalQR,
		QRProvider:       QRProvider("unknown"),
		ExpectedUsername: "20260001",
	}); CodeOf(err) != CodeInvalidArgument {
		t.Fatalf("Login invalid QRProvider code = %q, want %q", CodeOf(err), CodeInvalidArgument)
	}
	if _, err := client.OpenDashboard(context.Background(), DashboardAuthRequest{
		Method:           AuthMethodTerminalQR,
		QRProvider:       QRProvider("unknown"),
		ExpectedUsername: "20260001",
	}); CodeOf(err) != CodeInvalidArgument {
		t.Fatalf("OpenDashboard invalid QRProvider code = %q, want %q", CodeOf(err), CodeInvalidArgument)
	}
}
