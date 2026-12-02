package ipgw

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/UnbalancedCat/ipgw-meta/internal/castest"
)

func syntheticDashboardHomeHTML(username, name, csrf string, devices []string) string {
	var rows strings.Builder
	for i, row := range devices {
		rows.WriteString(row)
		_ = i
	}
	return `<!doctype html><html><head><title>用户自助服务系统</title>` +
		`<meta name="csrf-token" content="` + csrf + `"></head><body>` +
		`<ul><li><label>用户名</label>` + username + `</li><li><label>姓名</label>` + name + `</li></ul>` +
		`<table><tr><td data-col-seq="3">12.34G</td><td data-col-seq="4">02:30:00</td>` +
		`<td data-col-seq="6">20.00</td><td data-col-seq="7">45.67</td></tr></table>` +
		`<table>` + rows.String() + `</table></body></html>`
}

func syntheticDeviceRow(index int, sid, ip, startedAt, location string) string {
	return fmt.Sprintf(
		`<tr data-key="%s"><td data-col-seq="0">%d</td><td data-col-seq="1">%s</td>`+
			`<td data-col-seq="3">%s</td><td data-col-seq="7">%s</td><td data-col-seq="9">下线</td></tr>`,
		sid, index, ip, startedAt, location,
	)
}

func generateTestRSAKey(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return key, base64.StdEncoding.EncodeToString(der)
}

func TestDashboardPasswordFlowSummaryListAndKick(t *testing.T) {
	key, publicKey := generateTestRSAKey(t)
	const (
		username = "20250001"
		password = "DASHBOARD-PASSWORD-CANARY"
		ticket   = "ST-DASHBOARD-TICKET-CANARY"
	)

	homeHits := 0
	kickCalls := 0
	var kickedIDs []string
	var seenCSRFs []string
	var events []Event

	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Scheme != "https" {
			t.Fatalf("non-HTTPS dashboard request: %s", req.URL.Redacted())
		}
		switch {
		case req.URL.Host == "ipgw.neu.edu.cn:8800" && req.URL.Path == "/sso/neusoft/index":
			if req.URL.Query().Get("ticket") == ticket {
				resp := testResponse(req, http.StatusFound, "", "https://ipgw.neu.edu.cn:8800/home")
				resp.Header.Add("Set-Cookie", "dash_session=DASH-COOKIE-CANARY; Path=/; Secure")
				return resp, nil
			}
			// Match live :8800 behavior where CAS-registered service uses http://.
			casURL := "https://pass.neu.edu.cn/tpass/login?service=" + url.QueryEscape("http://ipgw.neu.edu.cn:8800/sso/neusoft/index")
			return testResponse(req, http.StatusFound, "", casURL), nil

		case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/login" && req.Method == http.MethodGet:
			body := `<form id="loginForm" action="/tpass/login?` + req.URL.RawQuery + `">` +
				`<input name="lt" value="LT-DASH-CANARY"><input name="execution" value="EXEC-DASH-CANARY"></form>` +
				`<script>` + castest.LoginScript(publicKey) + `</script>`
			return testResponse(req, http.StatusOK, body, ""), nil

		case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/login" && req.Method == http.MethodPost:
			if err := req.ParseForm(); err != nil {
				t.Fatal(err)
			}
			cipher, err := base64.StdEncoding.DecodeString(req.PostForm.Get("rsa"))
			if err != nil {
				t.Fatal(err)
			}
			plain, err := rsa.DecryptPKCS1v15(rand.Reader, key, cipher)
			if err != nil || string(plain) != username+password {
				t.Fatal("dashboard CAS RSA payload mismatch")
			}
			if len(req.PostForm) != 6 {
				t.Fatalf("expected 6 closed CAS form fields, got %d", len(req.PostForm))
			}
			// CAS redirects back to http:// service with ticket; SDK must intercept
			// without sending HTTP and exchange ticket exclusively over HTTPS.
			return testResponse(req, http.StatusFound, "", "http://ipgw.neu.edu.cn:8800/sso/neusoft/index?ticket="+ticket), nil

		case req.URL.Host == "ipgw.neu.edu.cn:8800" && req.URL.Path == "/home" && req.Method == http.MethodGet:
			cookie, err := req.Cookie("dash_session")
			if err != nil || cookie.Value != "DASH-COOKIE-CANARY" {
				t.Fatal("dashboard session cookie missing on /home")
			}
			homeHits++
			csrf := fmt.Sprintf("CSRF-TOKEN-CANARY-%d==", homeHits)
			html := syntheticDashboardHomeHTML(username, "测试同学", csrf, []string{
				syntheticDeviceRow(1, "1001", "10.0.0.10", "2026-08-27 12:00:00", "浑南校区"),
				syntheticDeviceRow(2, "1002", "10.0.0.11", "2026-08-27 13:00:00", "南湖校区"),
			})
			return testResponse(req, http.StatusOK, html, ""), nil

		case req.URL.Host == "ipgw.neu.edu.cn:8800" && req.URL.Path == "/home/delete" && req.Method == http.MethodPost:
			if req.Header.Get("Referer") != "https://ipgw.neu.edu.cn:8800/home/index" {
				t.Fatalf("unexpected kick referer: %q", req.Header.Get("Referer"))
			}
			if err := req.ParseForm(); err != nil {
				t.Fatal(err)
			}
			kickCalls++
			kickedIDs = append(kickedIDs, req.URL.Query().Get("id"))
			seenCSRFs = append(seenCSRFs, req.PostForm.Get("_csrf-8800"))
			return testResponse(req, http.StatusOK, `<div>下线请求已发出</div>`, ""), nil

		default:
			return nil, fmt.Errorf("unexpected request: %s %s", req.Method, req.URL.Redacted())
		}
	})

	client, err := NewClient(
		WithRoundTripper(rt),
		WithObserver(ObserverFunc(func(_ context.Context, e Event) { events = append(events, e) })),
	)
	if err != nil {
		t.Fatal(err)
	}

	var observedPurpose CredentialPurpose
	session, err := client.OpenDashboard(context.Background(), DashboardAuthRequest{
		Method:           AuthMethodPassword,
		ExpectedUsername: username,
		Credentials: CredentialProviderFunc(func(_ context.Context, req CredentialRequest) (Credential, error) {
			observedPurpose = req.Purpose
			return Credential{Password: password}, nil
		}),
	})
	if err != nil {
		t.Fatalf("OpenDashboard() error = %v", err)
	}
	defer func() { _ = session.Close() }()

	if observedPurpose != CredentialPurposeDashboard {
		t.Fatalf("CredentialPurpose = %q, want %q", observedPurpose, CredentialPurposeDashboard)
	}

	// Both AccountSummary and ListSessions should reuse the initial home snapshot (1 GET after SSO).
	summary, err := session.AccountSummary(context.Background())
	if err != nil {
		t.Fatalf("AccountSummary() error = %v", err)
	}
	if summary.Identity.Username != username || summary.Identity.Name != "测试同学" {
		t.Fatalf("Identity = %#v", summary.Identity)
	}
	if summary.Package.UsedTrafficBytes != 12340000000 || summary.Package.UsedDurationSeconds != 9000 ||
		summary.Package.PackageCost.MinorUnits != 2000 || summary.Package.Balance.MinorUnits != 4567 ||
		summary.Package.Overdue || summary.OnlineSessionCount != 2 {
		t.Fatalf("AccountSummary = %#v", summary)
	}

	sessions, err := session.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions() error = %v", err)
	}
	if len(sessions) != 2 || sessions[0].ID != "1001" || sessions[0].IP != netip.MustParseAddr("10.0.0.10") {
		t.Fatalf("ListSessions = %#v", sessions)
	}
	// SSO followed redirect to /home once, then OpenDashboard fetched /home once = 2 total before kick.
	hitsBeforeKick := homeHits

	// Kick all sessions: first uses cached csrf1, second fetches fresh /home and uses csrf2.
	kickResult, err := session.KickAllSessions(context.Background())
	if err != nil {
		t.Fatalf("KickAllSessions() error = %v", err)
	}
	if kickResult.Succeeded != 2 || kickResult.Failed != 0 || len(kickResult.Items) != 2 {
		t.Fatalf("kickResult = %#v", kickResult)
	}
	if kickCalls != 2 || strings.Join(kickedIDs, ",") != "1001,1002" {
		t.Fatalf("kickedIDs = %v", kickedIDs)
	}
	if len(seenCSRFs) != 2 || seenCSRFs[0] == seenCSRFs[1] || seenCSRFs[0] == "" || seenCSRFs[1] == "" {
		t.Fatalf("expected fresh CSRF per kick: got %v", seenCSRFs)
	}
	if homeHits != hitsBeforeKick+1 {
		t.Fatalf("expected exactly one refresh between two kicks: before=%d after=%d", hitsBeforeKick, homeHits)
	}

	// Verify observer events never leak secrets.
	encodedEvents, _ := json.Marshal(events)
	for _, canary := range []string{password, seenCSRFs[0], seenCSRFs[1], ticket, "DASH-COOKIE-CANARY", "LT-DASH-CANARY", username} {
		if strings.Contains(string(encodedEvents), canary) {
			t.Fatalf("observer leaked canary %q: %s", canary, encodedEvents)
		}
	}

	// Closed session rejects further operations cleanly.
	_ = session.Close()
	if _, err := session.ListSessions(context.Background()); !IsCode(err, CodeInvalidArgument) {
		t.Fatalf("closed session error = %v, want invalid_argument", err)
	}
}

func TestDashboardTerminalQRFlow(t *testing.T) {
	const username = "alice"
	const qrTicket = "ST-QR-DASH-CANARY"
	var presentedPayload string

	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch {
		case req.URL.Host == "ipgw.neu.edu.cn:8800" && req.URL.Path == "/sso/neusoft/index":
			if req.URL.Query().Get("ticket") == qrTicket {
				resp := testResponse(req, http.StatusOK, "sso ok", "")
				resp.Header.Add("Set-Cookie", "dash_qr=QR-COOKIE-CANARY; Path=/; Secure")
				return resp, nil
			}
			casURL := "https://pass.neu.edu.cn/tpass/login?service=" + url.QueryEscape("https://ipgw.neu.edu.cn:8800/sso/neusoft/index")
			return testResponse(req, http.StatusFound, "", casURL), nil
		case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/login":
			return testResponse(req, http.StatusOK, `<script src="/tpass/comm/js/login-qrcode.js"></script>`, ""), nil
		case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/checkQRCodeScan":
			return testResponse(req, http.StatusOK, `{"redirect_url":"https://ipgw.neu.edu.cn:8800/sso/neusoft/index?ticket=`+qrTicket+`"}`, ""), nil
		case req.URL.Host == "ipgw.neu.edu.cn:8800" && req.URL.Path == "/home":
			if _, err := req.Cookie("dash_qr"); err != nil {
				t.Fatal("missing dash_qr cookie")
			}
			return testResponse(req, http.StatusOK, syntheticDashboardHomeHTML(username, "Alice", "CSRF-QR-1", nil), ""), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s", req.URL.Redacted())
		}
	})

	client, err := NewClient(WithRoundTripper(rt))
	if err != nil {
		t.Fatal(err)
	}
	client.pollInterval = 0

	summary, err := client.AccountSummary(context.Background(), DashboardAuthRequest{
		Method:           AuthMethodTerminalQR,
		ExpectedUsername: username,
		Interactions: InteractionHandlerFunc(func(_ context.Context, prompt QRCodePrompt) error {
			presentedPayload = prompt.Payload
			return nil
		}),
	})
	if err != nil {
		t.Fatalf("AccountSummary(QR) error = %v", err)
	}
	if !strings.Contains(presentedPayload, "https://pass.neu.edu.cn/tpass/qyQrLogin") ||
		!strings.Contains(presentedPayload, url.QueryEscape("https://ipgw.neu.edu.cn:8800/sso/neusoft/index")) {
		t.Fatalf("unexpected QR payload: %q", presentedPayload)
	}
	if summary.Identity.Username != username || summary.OnlineSessionCount != 0 {
		t.Fatalf("summary = %#v", summary)
	}
}

func TestDashboardIdentityMismatchFailsClosed(t *testing.T) {
	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/sso/neusoft/index":
			return testResponse(req, http.StatusOK, "ok", ""), nil
		case "/home":
			return testResponse(req, http.StatusOK, syntheticDashboardHomeHTML("other-user", "Other", "CSRF-1", nil), ""), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s", req.URL.Redacted())
		}
	})
	client, err := NewClient(WithRoundTripper(rt))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.OpenDashboard(context.Background(), DashboardAuthRequest{
		Method:           AuthMethodPassword,
		ExpectedUsername: "expected-user",
		Credentials: CredentialProviderFunc(func(context.Context, CredentialRequest) (Credential, error) {
			return Credential{Password: "unused"}, nil
		}),
	})
	if !IsCode(err, CodeAuthentication) {
		t.Fatalf("identity mismatch error = %v (code=%q), want authentication", err, CodeOf(err))
	}
	var sdkErr *Error
	if !errors.As(err, &sdkErr) || sdkErr.Details.ExpectedUser != "expected-user" || sdkErr.Details.ActualUser != "other-user" {
		t.Fatalf("unexpected mismatch details: %#v", sdkErr)
	}
}

func TestDashboardKickPartialFailureContinuesRemaining(t *testing.T) {
	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/sso/neusoft/index":
			return testResponse(req, http.StatusOK, "ok", ""), nil
		case "/home":
			return testResponse(req, http.StatusOK, syntheticDashboardHomeHTML("alice", "Alice", "CSRF-PARTIAL", []string{
				syntheticDeviceRow(1, "101", "10.0.0.1", "2026-08-27 10:00:00", "A"),
				syntheticDeviceRow(2, "102", "10.0.0.2", "2026-08-27 10:01:00", "B"),
				syntheticDeviceRow(3, "103", "10.0.0.3", "2026-08-27 10:02:00", "C"),
			}), ""), nil
		case "/home/delete":
			switch req.URL.Query().Get("id") {
			case "101", "103":
				return testResponse(req, http.StatusOK, "下线请求已发出", ""), nil
			case "102":
				return testResponse(req, http.StatusOK, "下线失败：记录不存在", ""), nil
			default:
				return testResponse(req, http.StatusOK, "unexpected", ""), nil
			}
		default:
			return nil, fmt.Errorf("unexpected request: %s", req.URL.Redacted())
		}
	})
	client, err := NewClient(WithRoundTripper(rt))
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.KickSessions(context.Background(), KickSessionsRequest{
		Auth: DashboardAuthRequest{
			Method:           AuthMethodPassword,
			ExpectedUsername: "alice",
			Credentials: CredentialProviderFunc(func(context.Context, CredentialRequest) (Credential, error) {
				return Credential{Password: "unused"}, nil
			}),
		},
		SessionIDs: []string{"101", "102", "103"},
	})
	if !IsCode(err, CodeAuthentication) {
		t.Fatalf("partial kick error = %v (code=%q), want authentication", err, CodeOf(err))
	}
	if result.Succeeded != 2 || result.Failed != 1 || len(result.Items) != 3 {
		t.Fatalf("result = %#v", result)
	}
	if result.Items[0].Outcome != KickOutcomeKicked ||
		result.Items[1].Outcome != KickOutcomeFailed || result.Items[1].Error == nil || result.Items[1].Error.Code != CodeAuthentication ||
		result.Items[2].Outcome != KickOutcomeKicked {
		t.Fatalf("items = %#v", result.Items)
	}
}

func TestDashboardRejectsHTTPRedirectAndInvalidSessionIDsBeforeNetwork(t *testing.T) {
	calls := 0
	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		return testResponse(req, http.StatusFound, "", "http://ipgw.neu.edu.cn:8800/home"), nil
	})
	client, err := NewClient(WithRoundTripper(rt))
	if err != nil {
		t.Fatal(err)
	}

	// Invalid kick inputs must fail before any network or credential call.
	for _, req := range []KickSessionsRequest{
		{Auth: DashboardAuthRequest{ExpectedUsername: "alice"}},
		{Auth: DashboardAuthRequest{ExpectedUsername: "alice"}, All: true, SessionIDs: []string{"101"}},
		{Auth: DashboardAuthRequest{ExpectedUsername: "alice"}, SessionIDs: []string{"bad-id"}},
		{Auth: DashboardAuthRequest{ExpectedUsername: "alice"}, SessionIDs: []string{"101", "101"}},
	} {
		if _, err := client.KickSessions(context.Background(), req); !IsCode(err, CodeInvalidArgument) {
			t.Fatalf("KickSessions(%#v) code = %q, want invalid_argument", req, CodeOf(err))
		}
	}
	if calls != 0 {
		t.Fatalf("invalid KickSessions triggered %d network calls", calls)
	}

	// Plain HTTP redirect from :8800 SSO must be rejected as protocol_changed.
	_, err = client.OpenDashboard(context.Background(), DashboardAuthRequest{ExpectedUsername: "alice"})
	if !IsCode(err, CodeProtocolChanged) {
		t.Fatalf("HTTP redirect error = %v (code=%q), want protocol_changed", err, CodeOf(err))
	}
	var sdkErr *Error
	if !errors.As(err, &sdkErr) || sdkErr.Details.ProtocolPart != "dashboard_sso" {
		t.Fatalf("expected protocol_part=dashboard_sso, got %#v", sdkErr)
	}
}

func TestDashboardConcurrentAccessRaceSafe(t *testing.T) {
	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/sso/neusoft/index":
			return testResponse(req, http.StatusOK, "ok", ""), nil
		case "/home":
			return testResponse(req, http.StatusOK, syntheticDashboardHomeHTML("alice", "Alice", "CSRF-RACE", []string{
				syntheticDeviceRow(1, "201", "10.0.0.21", "2026-08-27 10:00:00", "Lab"),
			}), ""), nil
		case "/home/delete":
			time.Sleep(time.Millisecond)
			return testResponse(req, http.StatusOK, "下线请求已发出", ""), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s", req.URL.Redacted())
		}
	})
	client, err := NewClient(WithRoundTripper(rt))
	if err != nil {
		t.Fatal(err)
	}
	session, err := client.OpenDashboard(context.Background(), DashboardAuthRequest{ExpectedUsername: "alice"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if idx%2 == 0 {
				_, _ = session.ListSessions(context.Background())
			} else {
				_, _ = session.AccountSummary(context.Background())
			}
		}(i)
	}
	wg.Wait()
}

func TestDashboardHistoryBillsAndRecharges(t *testing.T) {
	var seenQueries []string
	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/sso/neusoft/index":
			return testResponse(req, http.StatusOK, "ok", ""), nil
		case "/home":
			return testResponse(req, http.StatusOK, syntheticDashboardHomeHTML("alice", "Alice", "CSRF-LOG", nil), ""), nil
		case "/log/detail":
			seenQueries = append(seenQueries, req.URL.Path+"?"+req.URL.RawQuery)
			body := `<html><head><title>上网明细</title></head><body><table><tbody><tr>` +
				`<td data-col-seq="0">1</td><td data-col-seq="1">2026-08-27 10:00:00</td>` +
				`<td data-col-seq="2">2026-08-27 11:00:00</td><td data-col-seq="5">10.0.0.10</td>` +
				`<td data-col-seq="17">1.2G</td><td data-col-seq="19">3600</td></tr></tbody></table></body></html>`
			return testResponse(req, http.StatusOK, body, ""), nil
		case "/log/check-out":
			seenQueries = append(seenQueries, req.URL.Path+"?"+req.URL.RawQuery)
			body := `<html><head><title>结算清单</title></head><body><table><tbody><tr>` +
				`<td data-col-seq="0">501</td><td data-col-seq="1">alice</td><td data-col-seq="2">20.00</td>` +
				`<td data-col-seq="3">1.50</td><td data-col-seq="7">5.0G</td><td data-col-seq="10">1800</td>` +
				`<td data-col-seq="12">2026-08-01</td></tr></tbody></table></body></html>`
			return testResponse(req, http.StatusOK, body, ""), nil
		case "/log/pay":
			seenQueries = append(seenQueries, req.URL.Path+"?"+req.URL.RawQuery)
			body := `<html><head><title>缴费清单</title></head><body><table><tbody><tr>` +
				`<td data-col-seq="0">PAY-7</td><td data-col-seq="1">1</td><td data-col-seq="2">50.00</td>` +
				`<td data-col-seq="6">2026-08-02 08:00:00</td></tr></tbody></table></body></html>`
			return testResponse(req, http.StatusOK, body, ""), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s", req.URL.Redacted())
		}
	})
	client, err := NewClient(WithRoundTripper(rt))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListBills(context.Background(), DashboardAuthRequest{ExpectedUsername: "alice"}, PageRequest{Page: -1}); !IsCode(err, CodeInvalidArgument) {
		t.Fatalf("negative page error = %v, want invalid_argument", err)
	}
	session, err := client.OpenDashboard(context.Background(), DashboardAuthRequest{ExpectedUsername: "alice"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()

	usage, err := session.ListUsageHistory(context.Background(), PageRequest{Page: 2})
	if err != nil || len(usage) != 1 || usage[0].TrafficBytes != 1200000000 {
		t.Fatalf("ListUsageHistory = (%#v, %v)", usage, err)
	}
	bills, err := session.ListBills(context.Background(), PageRequest{})
	if err != nil || len(bills) != 1 || bills[0].Cost.MinorUnits != 2150 {
		t.Fatalf("ListBills = (%#v, %v)", bills, err)
	}
	recharges, err := session.ListRecharges(context.Background(), PageRequest{Page: 3})
	if err != nil || len(recharges) != 1 || recharges[0].Amount.MinorUnits != 5000 {
		t.Fatalf("ListRecharges = (%#v, %v)", recharges, err)
	}
	if len(seenQueries) != 3 || !strings.Contains(seenQueries[0], "page=2") || !strings.Contains(seenQueries[1], "page=1") || !strings.Contains(seenQueries[2], "page=3") {
		t.Fatalf("seenQueries = %v", seenQueries)
	}
}

func TestDashboardTerminalQRPendingThenCASContinuation(t *testing.T) {
	const username = "alice"
	const qrTicket = "ST-QR-DASH-CONT-CANARY"
	pollCount := 0
	confirmCalls := 0

	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch {
		case req.URL.Host == "ipgw.neu.edu.cn:8800" && req.URL.Path == "/sso/neusoft/index":
			if req.URL.Query().Get("ticket") == qrTicket {
				resp := testResponse(req, http.StatusOK, "sso ok", "")
				resp.Header.Add("Set-Cookie", "dash_qr=QR-CONT-COOKIE-CANARY; Path=/; Secure")
				return resp, nil
			}
			casURL := "https://pass.neu.edu.cn/tpass/login?service=" + url.QueryEscape("https://ipgw.neu.edu.cn:8800/sso/neusoft/index")
			return testResponse(req, http.StatusFound, "", casURL), nil
		case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/login":
			if req.URL.Query().Get("qr_confirm") == "1" {
				confirmCalls++
				return testResponse(req, http.StatusFound, "", "https://ipgw.neu.edu.cn:8800/sso/neusoft/index?ticket="+qrTicket), nil
			}
			return testResponse(req, http.StatusOK, `<script src="/tpass/comm/js/login-qrcode.js"></script>`, ""), nil
		case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/checkQRCodeScan":
			pollCount++
			if pollCount < 3 {
				return testResponse(req, http.StatusOK, `{"status":"pending"}`, ""), nil
			}
			return testResponse(req, http.StatusOK, `{"redirect_url":"https://pass.neu.edu.cn/tpass/login?qr_confirm=1"}`, ""), nil
		case req.URL.Host == "ipgw.neu.edu.cn:8800" && req.URL.Path == "/home":
			if _, err := req.Cookie("dash_qr"); err != nil {
				t.Fatal("missing dash_qr cookie")
			}
			return testResponse(req, http.StatusOK, syntheticDashboardHomeHTML(username, "Alice", "CSRF-QR-2", nil), ""), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s", req.URL.Redacted())
		}
	})

	client, err := NewClient(WithRoundTripper(rt))
	if err != nil {
		t.Fatal(err)
	}
	client.pollInterval = 0

	summary, err := client.AccountSummary(context.Background(), DashboardAuthRequest{
		Method:           AuthMethodTerminalQR,
		ExpectedUsername: username,
		Interactions: InteractionHandlerFunc(func(context.Context, QRCodePrompt) error {
			return nil
		}),
	})
	if err != nil {
		t.Fatalf("AccountSummary(QR pending->continue) error = %v", err)
	}
	if pollCount != 3 || confirmCalls != 1 {
		t.Fatalf("pollCount=%d confirmCalls=%d, want 3 and 1", pollCount, confirmCalls)
	}
	if summary.Identity.Username != username {
		t.Fatalf("summary.Identity.Username = %q, want %q", summary.Identity.Username, username)
	}
}

func TestDashboardTerminalQRCancelAndExpire(t *testing.T) {
	t.Run("context canceled during poll", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			switch {
			case req.URL.Host == "ipgw.neu.edu.cn:8800" && req.URL.Path == "/sso/neusoft/index":
				casURL := "https://pass.neu.edu.cn/tpass/login?service=" + url.QueryEscape("https://ipgw.neu.edu.cn:8800/sso/neusoft/index")
				return testResponse(req, http.StatusFound, "", casURL), nil
			case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/login":
				return testResponse(req, http.StatusOK, `<script src="/tpass/comm/js/login-qrcode.js"></script>`, ""), nil
			case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/checkQRCodeScan":
				cancel()
				return testResponse(req, http.StatusOK, `{"status":"pending"}`, ""), nil
			default:
				return nil, fmt.Errorf("unexpected request: %s", req.URL.Redacted())
			}
		})
		client, err := NewClient(WithRoundTripper(rt))
		if err != nil {
			t.Fatal(err)
		}
		client.pollInterval = time.Second

		_, err = client.OpenDashboard(ctx, DashboardAuthRequest{
			Method:           AuthMethodTerminalQR,
			ExpectedUsername: "alice",
			Interactions:     InteractionHandlerFunc(func(context.Context, QRCodePrompt) error { return nil }),
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled QR error = %v, want context.Canceled", err)
		}
	})

	t.Run("expired QR returns retryable interaction_required", func(t *testing.T) {
		rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			switch {
			case req.URL.Host == "ipgw.neu.edu.cn:8800" && req.URL.Path == "/sso/neusoft/index":
				casURL := "https://pass.neu.edu.cn/tpass/login?service=" + url.QueryEscape("https://ipgw.neu.edu.cn:8800/sso/neusoft/index")
				return testResponse(req, http.StatusFound, "", casURL), nil
			case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/login":
				return testResponse(req, http.StatusOK, `<script src="/tpass/comm/js/login-qrcode.js"></script>`, ""), nil
			case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/checkQRCodeScan":
				return testResponse(req, http.StatusOK, `{"status":"expired"}`, ""), nil
			default:
				return nil, fmt.Errorf("unexpected request: %s", req.URL.Redacted())
			}
		})
		client, err := NewClient(WithRoundTripper(rt))
		if err != nil {
			t.Fatal(err)
		}
		client.pollInterval = 0

		_, err = client.OpenDashboard(context.Background(), DashboardAuthRequest{
			Method:           AuthMethodTerminalQR,
			ExpectedUsername: "alice",
			Interactions:     InteractionHandlerFunc(func(context.Context, QRCodePrompt) error { return nil }),
		})
		var sdkErr *Error
		if !errors.As(err, &sdkErr) || sdkErr.Code != CodeInteractionRequired || !sdkErr.Retryable {
			t.Fatalf("expired QR error = %#v, want retryable interaction_required", err)
		}
	})
}

func TestDashboardTerminalQRUnexpectedRedirectsFailClosed(t *testing.T) {
	cases := []struct {
		name        string
		redirectURL string
	}{
		{
			name:        "cross-origin redirect",
			redirectURL: "https://evil.example/steal?ticket=ST-CANARY-LEAK",
		},
		{
			name:        "dashboard callback missing ticket",
			redirectURL: "https://ipgw.neu.edu.cn:8800/sso/neusoft/index",
		},
		{
			name:        "cas redirect with embedded ticket",
			redirectURL: "https://pass.neu.edu.cn/tpass/login?ticket=ST-CANARY-LEAK",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
				switch {
				case req.URL.Host == "ipgw.neu.edu.cn:8800" && req.URL.Path == "/sso/neusoft/index":
					casURL := "https://pass.neu.edu.cn/tpass/login?service=" + url.QueryEscape("https://ipgw.neu.edu.cn:8800/sso/neusoft/index")
					return testResponse(req, http.StatusFound, "", casURL), nil
				case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/login":
					return testResponse(req, http.StatusOK, `<script src="/tpass/comm/js/login-qrcode.js"></script>`, ""), nil
				case req.URL.Host == "pass.neu.edu.cn" && req.URL.Path == "/tpass/checkQRCodeScan":
					return testResponse(req, http.StatusOK, `{"redirect_url":"`+tc.redirectURL+`"}`, ""), nil
				default:
					return nil, fmt.Errorf("unexpected request: %s", req.URL.Redacted())
				}
			})
			client, err := NewClient(WithRoundTripper(rt))
			if err != nil {
				t.Fatal(err)
			}
			client.pollInterval = 0

			_, err = client.OpenDashboard(context.Background(), DashboardAuthRequest{
				Method:           AuthMethodTerminalQR,
				ExpectedUsername: "alice",
				Interactions:     InteractionHandlerFunc(func(context.Context, QRCodePrompt) error { return nil }),
			})
			if !IsCode(err, CodeProtocolChanged) {
				t.Fatalf("error = %v (code=%q), want protocol_changed", err, CodeOf(err))
			}
			if strings.Contains(err.Error(), "ST-CANARY-LEAK") || strings.Contains(err.Error(), "evil.example") {
				t.Fatalf("error leaked redirect details: %q", err.Error())
			}
		})
	}
}
