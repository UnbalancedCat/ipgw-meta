package ipgw

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"testing"

	"github.com/UnbalancedCat/ipgw-meta/internal/sessionguard"
)

func TestGatewaySessionConfirmation(t *testing.T) {
	confirmedIP := netip.MustParseAddr("192.0.2.11")
	const offline = "not_online_error"
	for _, tc := range []struct {
		name, status string
		match        bool
	}{
		{"offline", offline, false},
		{"changed-user", "different,0,0,0,0,0,0,0,192.0.2.11", false},
		{"changed-ip", "confirmed,0,0,0,0,0,0,0,192.0.2.12", false},
		{"now-target", "target,0,0,0,0,0,0,0,192.0.2.11", false},
		{"unchanged", "confirmed,0,0,0,0,0,0,0,192.0.2.11", true},
	} {
		for _, action := range []string{"logout", "switch"} {
			t.Run(action+"/"+tc.name, func(t *testing.T) {
				statuses, logouts, reads := 0, 0, 0
				client, err := NewClient(WithRoundTripper(roundTripFunc(func(req *http.Request) (*http.Response, error) {
					switch req.URL.Path {
					case "/cgi-bin/rad_user_info":
						statuses++
						if logouts != 0 {
							return testResponse(req, http.StatusOK, offline, ""), nil
						}
						return testResponse(req, http.StatusOK, tc.status, ""), nil
					case "/cgi-bin/srun_portal":
						logouts++
						if !tc.match || req.URL.Query().Get("username") != "confirmed" {
							t.Fatal("unconfirmed logout")
						}
						return testResponse(req, http.StatusOK, `{"ecode":0}`, ""), nil
					default:
						t.Fatal("unexpected gateway operation")
						return nil, nil
					}
				})))
				if err != nil {
					t.Fatal(err)
				}
				ctx := sessionguard.WithExpected(t.Context(), "confirmed", confirmedIP)
				if action == "switch" {
					_, err = client.Login(ctx, LoginRequest{
						ExpectedUsername: "target", Switch: SwitchLogoutExisting, Method: AuthMethodKey,
						Credentials: CredentialProviderFunc(func(context.Context, CredentialRequest) (Credential, error) {
							reads++
							return Credential{}, errors.New("stop after confirmed logout")
						}),
					})
				} else {
					_, err = client.Logout(ctx)
				}
				if !tc.match {
					if CodeOf(err) != CodeSessionConflict || statuses != 1 || logouts != 0 || reads != 0 {
						t.Fatalf("stale confirmation: code=%q checks=%d logouts=%d reads=%d", CodeOf(err), statuses, logouts, reads)
					}
					return
				}
				if statuses != 2 || logouts != 1 {
					t.Fatalf("expected preflight, logout and verification, got checks=%d logouts=%d", statuses, logouts)
				}
				if action == "switch" && (CodeOf(err) != CodeConfig || reads != 1) || action == "logout" && err != nil {
					t.Fatalf("confirmed action: code=%q reads=%d", CodeOf(err), reads)
				}
			})
		}
	}
}
