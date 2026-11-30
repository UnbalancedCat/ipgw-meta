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
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/UnbalancedCat/ipgw-meta/internal/castest"
)

func TestPasswordKeyUseRelationBeforeCredentials(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	other, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	encode := func(k *rsa.PublicKey) string {
		der, e := x509.MarshalPKIXPublicKey(k)
		if e != nil {
			t.Fatal(e)
		}
		return base64.StdEncoding.EncodeToString(der)
	}
	active, decoy := encode(&key.PublicKey), encode(&other.PublicKey)
	valid := castest.LoginScript(active)
	wrong := castest.LoginScript(decoy)
	type scenario struct {
		name, inline string
		scripts      []string
		fail         int
		accept       bool
		code         ErrorCode
	}
	cases := []scenario{
		{name: "comment_first", scripts: []string{`//const publicKeyStr="` + decoy + `";`, valid}, accept: true},
		{name: "comment_last", scripts: []string{valid, `//const publicKeyStr="` + decoy + `";`}, accept: true},
		{name: "inline_and_external_same", inline: valid, scripts: []string{valid}, accept: true},
		{name: "same_key_other_encoding", scripts: []string{valid, castest.LoginScript(base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PublicKey(&key.PublicKey)))}, accept: true},
		{name: "different", scripts: []string{valid, wrong}},
		{name: "different_swapped", scripts: []string{wrong, valid}},
		{name: "inline_conflict", inline: valid, scripts: []string{wrong}},
		{name: "bare", scripts: []string{`const publicKeyStr="` + active + `";`}},
		{name: "read_failure_after_key", scripts: []string{valid, ""}, fail: 2, code: CodeNetwork},
		{name: "read_failure_before_key", scripts: []string{"", valid}, fail: 1, code: CodeNetwork},
		{name: "parse_failure_after_key", scripts: []string{valid, "function("}},
		{name: "invalid_rsa_before_provider", scripts: []string{castest.LoginScript("invalid")}},
		{name: "too_many", inline: valid, scripts: make([]string, 9)},
		{name: "module", inline: `</script><script type="module">` + valid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gets, credentials, posts := 0, 0, 0
			tr := roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.Method == http.MethodPost {
					posts++
					if err := req.ParseForm(); err != nil {
						t.Fatal(err)
					}
					cipher, e := base64.StdEncoding.DecodeString(req.PostForm.Get("rsa"))
					if e != nil {
						t.Fatal(e)
					}
					plain, e := rsa.DecryptPKCS1v15(rand.Reader, key, cipher)
					if e != nil || string(plain) != "synthetic-usersynthetic-password" {
						t.Fatal("wrong key or plaintext")
					}
					if len(req.PostForm) != 6 {
						t.Fatal("submission field set")
					}
					return testResponse(req, 500, "synthetic-stop", ""), nil
				}
				switch req.URL.Path {
				case "/cgi-bin/rad_user_info":
					return testResponse(req, 200, "not_online_error", ""), nil
				case "/":
					return testResponse(req, 200, "ac_id=1", ""), nil
				case "/tpass/login":
					body := `<form id="loginForm" action="/different/submit"><input name="lt" value="synthetic-state"><input name="execution" value="synthetic-execution"></form><script>` + tc.inline + `</script>`
					for i := range tc.scripts {
						body += fmt.Sprintf(`<script src="login-%d.js"></script>`, i)
					}
					return testResponse(req, 200, body, ""), nil
				default:
					if !strings.HasPrefix(req.URL.Path, "/tpass/login-") {
						t.Fatal("script resolved against form action instead of page")
					}
					gets++
					if gets == tc.fail {
						return nil, errors.New("synthetic transport failure")
					}
					if gets > len(tc.scripts) {
						t.Fatal("unexpected source")
					}
					return testResponse(req, 200, tc.scripts[gets-1], ""), nil
				}
			})
			client, e := NewClient(WithRoundTripper(tr))
			if e != nil {
				t.Fatal(e)
			}
			_, e = client.Login(context.Background(), LoginRequest{Method: AuthMethodPassword, ExpectedUsername: "synthetic-user", Credentials: CredentialProviderFunc(func(context.Context, CredentialRequest) (Credential, error) {
				credentials++
				if gets != len(tc.scripts) {
					t.Fatal("credential read before complete collection")
				}
				return Credential{Password: "synthetic-password"}, nil
			})})
			if tc.accept {
				if credentials != 1 || posts != 1 || !IsCode(e, CodeNetwork) {
					t.Fatalf("accepted scenario: credentials=%d posts=%d code=%s", credentials, posts, CodeOf(e))
				}
			} else {
				code := tc.code
				if code == "" {
					code = CodeProtocolChanged
				}
				if credentials != 0 || posts != 0 || !IsCode(e, code) {
					t.Fatalf("rejected scenario: credentials=%d posts=%d code=%s", credentials, posts, CodeOf(e))
				}
			}
		})
	}
}

// All traffic terminates in the fake RoundTripper below. Generated RSA and
// synthetic state are used only in memory; no profile or real server is read.
// A valid synthetic submission deliberately receives 500: a matching payload
// and an HTTP failure can coexist, so HTTP 500 alone cannot identify a key bug.
func TestCASSubmitContextSessionAndForm(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(der)
	for _, tc := range []struct {
		name, action, mutation string
		redirect               bool
	}{
		{"relative_action", "relative", "rotate", false},
		{"absolute_action", "absolute", "rotate", false},
		{"missing_action", "missing", "rotate", false},
		{"query_action", "query", "rotate", false},
		{"redirected_page_relative_action", "relative", "rotate", true},
		{"cookie_deletion", "relative", "delete", false},
		{"cookie_path_restriction", "relative", "path", false},
		{"cookie_domain_rejected", "relative", "domain", false},
		{"cookie_default_path", "relative", "default_path", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const user, password = "synthetic-user", "synthetic-密碼-🙂"
			const initialCookie, rotatedCookie = "synthetic_session=initial", "synthetic_session=rotated"
			pagePath := "/tpass/login"
			if tc.redirect {
				pagePath = "/tpass/view/login"
			}
			directory := pagePath[:strings.LastIndex(pagePath, "/")+1]
			round, providerCalls, posts, scripts, requests := 0, 0, 0, 0, 0
			var expectedAction, expectedQuery, expectedLT, expectedExecution string
			expectCookie := func(req *http.Request, want string) {
				t.Helper()
				if req.Header.Get("Cookie") != want {
					t.Fatal("synthetic session scope/continuity mismatch")
				}
			}
			postCookie := rotatedCookie
			if tc.mutation == "delete" {
				postCookie = ""
			} else if tc.mutation == "path" || tc.mutation == "domain" {
				postCookie = initialCookie
			}
			fake := roundTripFunc(func(req *http.Request) (*http.Response, error) {
				requests++
				if req.URL.Scheme == "http" {
					if req.URL.Host != "ipgw.neu.edu.cn" || req.URL.Path != "/" || req.Method != "GET" {
						t.Fatal("unexpected HTTP path; no fake ticket may be sent")
					}
					expectCookie(req, "")
					res := testResponse(req, 200, "ac_id=1", "")
					res.Header.Add("Set-Cookie", "synthetic_discovery=discard; Path=/")
					return res, nil
				}
				if req.URL.Host == "ipgw.neu.edu.cn" && req.URL.Path == "/cgi-bin/rad_user_info" && req.Method == "GET" {
					round++
					expectCookie(req, "")
					return testResponse(req, 200, "not_online_error", ""), nil
				}
				if req.URL.Host != "pass.neu.edu.cn" || req.URL.Scheme != "https" {
					t.Fatal("unexpected host/scheme or activation after 500")
				}
				if req.Method == "GET" && req.URL.Path == "/tpass/login" {
					// Each Login must create a fresh CAS session, including after 500.
					expectCookie(req, "")
					if tc.redirect {
						res := testResponse(req, 302, "", pagePath+"?"+req.URL.RawQuery)
						res.Header.Add("Set-Cookie", "synthetic_bootstrap=seen; Path=/tpass; Secure")
						return res, nil
					}
				}
				if req.Method == "GET" && req.URL.Path == pagePath {
					if tc.redirect {
						expectCookie(req, "synthetic_bootstrap=seen")
					}
					expectedQuery = req.URL.RawQuery
					expectedAction = directory + "submit"
					action := "submit?" + expectedQuery
					switch tc.action {
					case "absolute":
						action = "https://pass.neu.edu.cn" + expectedAction + "?" + expectedQuery
					case "query":
						action = "?" + expectedQuery
						expectedAction = pagePath
					case "missing":
						expectedAction = pagePath
					}
					attr := ` action="` + html.EscapeString(action) + `"`
					if tc.action == "missing" {
						attr = ""
					}
					expectedLT = fmt.Sprintf("synthetic-state-%d", round)
					expectedExecution = fmt.Sprintf("synthetic-execution-%d", round)
					body := `<form action="/decoy"><input name="lt" value="decoy"><input name="execution" value="decoy"></form>` +
						`<form id="loginForm"` + attr + `><input name="lt" value="` + expectedLT + `">` +
						`<input name="execution" value="` + expectedExecution + `"><input name="rsa" value="decoy">` +
						`<input name="unknown" value="decoy"></form>` +
						`<script src="login-state.js"></script><script src="login-key.js"></script>`
					res := testResponse(req, 200, body, "")
					res.Header.Add("Set-Cookie", initialCookie+"; Path=/tpass; Secure; HttpOnly")
					res.Header.Add("Set-Cookie", "synthetic_bootstrap=; Path=/tpass; Max-Age=0; Secure")
					return res, nil
				}
				if req.Method == "GET" && req.URL.Path == directory+"login-state.js" {
					scripts++
					expectCookie(req, initialCookie)
					res := testResponse(req, 200, "/* synthetic state rotation; no key */", "")
					value := rotatedCookie + "; Path=/tpass; Secure"
					switch tc.mutation {
					case "delete":
						value = "synthetic_session=; Path=/tpass; Max-Age=0; Secure"
					case "path":
						value = "synthetic_path=excluded; Path=/unrelated; Secure"
					case "domain":
						value = "synthetic_domain=excluded; Domain=outside.invalid; Path=/tpass; Secure"
					case "default_path":
						value = rotatedCookie + "; Secure"
					}
					res.Header.Add("Set-Cookie", value)
					return res, nil
				}
				if req.Method == "GET" && req.URL.Path == directory+"login-key.js" {
					scripts++
					expectCookie(req, postCookie)
					return testResponse(req, 200, castest.LoginScript(encoded), ""), nil
				}
				if req.Method == "POST" && req.URL.Path == expectedAction {
					posts++
					expectCookie(req, postCookie)
					if req.URL.RawQuery != expectedQuery || req.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
						t.Fatal("action/service or form encoding changed")
					}
					if err := req.ParseForm(); err != nil {
						t.Fatal("synthetic form parse failed")
					}
					want := url.Values{"lt": {expectedLT}, "execution": {expectedExecution}, "_eventId": {"submit"}, "ul": {"14"}, "pl": {"15"}}
					if len(req.PostForm) != 6 {
						t.Fatal("form is not the six-field closed set")
					}
					for name, values := range want {
						if got := req.PostForm[name]; len(got) != 1 || got[0] != values[0] {
							t.Fatal("synthetic form scope/state/length mismatch")
						}
					}
					if len(req.PostForm["rsa"]) != 1 {
						t.Fatal("RSA field cardinality mismatch")
					}
					cipher, err := base64.StdEncoding.DecodeString(req.PostForm.Get("rsa"))
					if err != nil {
						t.Fatal("synthetic ciphertext encoding failed")
					}
					clear, err := rsa.DecryptPKCS1v15(rand.Reader, key, cipher)
					if err != nil || string(clear) != user+password {
						t.Fatal("synthetic RSA input mismatch")
					}
					return testResponse(req, 500, "synthetic-server-error", ""), nil
				}
				t.Fatal("unexpected synthetic request or retry")
				return nil, fmt.Errorf("unreachable synthetic request")
			})
			client, err := NewClient(WithRoundTripper(fake))
			if err != nil {
				t.Fatal(err)
			}
			for attempt := 1; attempt <= 2; attempt++ {
				_, err := client.Login(context.Background(), LoginRequest{Method: AuthMethodPassword, ExpectedUsername: user,
					Credentials: CredentialProviderFunc(func(context.Context, CredentialRequest) (Credential, error) {
						providerCalls++
						if scripts != 2*providerCalls {
							t.Fatal("provider reached before script discovery")
						}
						return Credential{Password: password}, nil
					})})
				if !IsCode(err, CodeNetwork) || providerCalls != attempt || posts != attempt || round != attempt {
					t.Fatal("unexpected result, retry or credential count")
				}
				for _, canary := range []string{user, password, expectedLT, expectedExecution, encoded, "synthetic-server-error"} {
					assertErrorDoesNotContain(t, err, canary)
				}
			}
			wantRequests := 12
			if tc.redirect {
				wantRequests = 14
			}
			if requests != wantRequests {
				t.Fatal("unexpected request total; no activation or retry is allowed")
			}
		})
	}
}

func TestCASSubmitContextRejectsBeforeProvider(t *testing.T) {
	for _, tc := range []struct{ name, action, inputs string }{
		{"missing_execution", "/tpass/submit", `<input name="lt" value="synthetic-state">`},
		{"empty_lt", "/tpass/submit", `<input name="lt" value=""><input name="execution" value="synthetic-execution">`},
		{"duplicate_execution", "/tpass/submit", `<input name="lt" value="synthetic-state"><input name="execution" value="one"><input name="execution" value="two">`},
		{"http_action", "http://pass.neu.edu.cn/tpass/submit", `<input name="lt" value="synthetic-state"><input name="execution" value="synthetic-execution">`},
		{"cross_origin_action", "https://outside.invalid/tpass/submit", `<input name="lt" value="synthetic-state"><input name="execution" value="synthetic-execution">`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			providerCalls, calls := 0, 0
			fake := roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.Method != "GET" {
					t.Fatal("invalid form reached POST")
				}
				switch req.URL.Host + req.URL.Path {
				case "ipgw.neu.edu.cn/cgi-bin/rad_user_info":
					return testResponse(req, 200, "not_online_error", ""), nil
				case "ipgw.neu.edu.cn/":
					return testResponse(req, 200, "ac_id=1", ""), nil
				case "pass.neu.edu.cn/tpass/login":
					// Lexical candidate only: these guards precede key decoding.
					body := `<form id="loginForm" action="` + html.EscapeString(tc.action) + `">` + tc.inputs + `</form><script>var publicKeyStr="` + strings.Repeat("A", 160) + `";</script>`
					return testResponse(req, 200, body, ""), nil
				default:
					t.Fatal("unexpected synthetic request")
					return nil, fmt.Errorf("unreachable synthetic request")
				}
			})
			client, err := NewClient(WithRoundTripper(fake))
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.Login(context.Background(), LoginRequest{Method: AuthMethodPassword, ExpectedUsername: "synthetic-user", Credentials: CredentialProviderFunc(func(context.Context, CredentialRequest) (Credential, error) {
				providerCalls++
				return Credential{Password: "synthetic-password"}, nil
			})})
			if !IsCode(err, CodeProtocolChanged) || providerCalls != 0 || calls != 3 {
				t.Fatal("invalid dynamic form did not stop before credentials")
			}
		})
	}
}

func TestLogoutExplicitCallbackAndStateVerification(t *testing.T) {
	const username = "synthetic.user@realm"
	const successBody = `ipgw_logout({"ecode":0,"error":"ok","res":"ok"})`
	for _, tc := range []struct {
		name         string
		body         string
		httpStatus   int
		offlineAfter bool
		wantCode     ErrorCode
		wantStatus   int
	}{
		{"jsonp_offline", successBody, 200, true, "", 2},
		{"bare_json_compatibility", `{"ecode":0}`, 200, true, "", 2},
		{"business_rejected", `ipgw_logout({"ecode":1})`, 200, true, CodeAuthentication, 1},
		{"truncated", `ipgw_logout({"ecode":0}`, 200, true, CodeProtocolChanged, 1},
		{"trailing", successBody + "extra", 200, true, CodeProtocolChanged, 1},
		{"duplicate", `ipgw_logout({"ecode":0,"ecode":0})`, 200, true, CodeProtocolChanged, 1},
		{"conflict", `ipgw_logout({"ecode":0,"success":false})`, 200, true, CodeProtocolChanged, 1},
		{"http_failure", successBody, 500, true, CodeNetwork, 1},
		{"business_ok_still_online", successBody, 200, false, CodeAuthentication, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			online := true
			statusCalls, logoutCalls := 0, 0
			client, err := NewClient(WithRoundTripper(roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Scheme != "https" || (req.Body != nil && req.Body != http.NoBody) {
					t.Fatal("logout flow changed method, scheme or body")
				}
				if req.Header.Get("Cookie") != "" || req.Header.Get("Referer") != "" {
					t.Fatal("browser session material was added")
				}
				switch req.URL.Path {
				case "/cgi-bin/rad_user_info":
					statusCalls++
					if req.URL.Query().Has("callback") {
						t.Fatal("logout callback leaked into status request")
					}
					if online {
						return testResponse(req, 200, `{"error":"ok","user_name":"`+username+`","online_ip":"192.0.2.20"}`, ""), nil
					}
					return testResponse(req, 200, "not_online_error", ""), nil
				case "/cgi-bin/srun_portal":
					logoutCalls++
					query := req.URL.Query()
					if len(query) != 3 || query.Get("action") != "logout" || query.Get("username") != username || query.Get("callback") != "ipgw_logout" {
						t.Fatal("logout must preserve encoded username and add only the fixed callback")
					}
					for _, values := range query {
						if len(values) != 1 {
							t.Fatal("duplicate query values")
						}
					}
					online = !tc.offlineAfter
					return testResponse(req, tc.httpStatus, tc.body, ""), nil
				default:
					t.Fatal("unexpected discovery, CAS or additional request")
					return nil, nil
				}
			})))
			if err != nil {
				t.Fatal(err)
			}
			client.verifyDelay = 0
			before := client.endpoints.logout.String()
			result, err := client.Logout(context.Background())
			if CodeOf(err) != tc.wantCode || statusCalls != tc.wantStatus || logoutCalls != 1 {
				t.Fatalf("code=%q, status calls=%d, logout calls=%d", CodeOf(err), statusCalls, logoutCalls)
			}
			if client.endpoints.logout.String() != before {
				t.Fatal("shared endpoint was mutated")
			}
			if tc.wantCode == "" {
				if result.Outcome != LogoutLoggedOut || result.Status.Session != SessionOffline {
					t.Fatal("business and final offline must both be established")
				}
				second, err := client.Logout(context.Background())
				if err != nil || second.Outcome != LogoutAlreadyOffline || logoutCalls != 1 || statusCalls != tc.wantStatus+1 {
					t.Fatal("offline logout must not send another logout request")
				}
			} else if result.Outcome != "" {
				t.Fatal("unconfirmed logout returned a successful outcome")
			}
		})
	}
}

func TestLogoutInitiallyOfflineDoesNotRequestCallback(t *testing.T) {
	calls := 0
	client, err := NewClient(WithRoundTripper(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.Path != "/cgi-bin/rad_user_info" || req.URL.Query().Has("callback") {
			t.Fatal("initially offline session must only query status")
		}
		return testResponse(req, 200, "not_online_error", ""), nil
	})))
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Logout(context.Background())
	if err != nil || result.Outcome != LogoutAlreadyOffline || calls != 1 {
		t.Fatal("initial offline idempotence changed")
	}
}

// Exercise encoding below status validation; this does not extend the public
// status username grammar to accept '+' or '&'.
func TestLogoutCallbackPreservesQueryEncoding(t *testing.T) {
	const username = "synthetic+user&scope=one"
	calls := 0
	client, err := NewClient(WithRoundTripper(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		switch req.URL.Path {
		case "/cgi-bin/srun_portal":
			q := req.URL.Query()
			if len(q) != 3 || len(q["username"]) != 1 || q.Get("username") != username || q.Get("callback") != "ipgw_logout" || q.Get("action") != "logout" {
				t.Fatal("synthetic username changed the query shape")
			}
			return testResponse(req, 200, `ipgw_logout({"ecode":0})`, ""), nil
		case "/cgi-bin/rad_user_info":
			return testResponse(req, 200, "not_online_error", ""), nil
		default:
			t.Fatal("unexpected request")
			return nil, nil
		}
	})))
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.logoutOnline(context.Background(), client.newHTTPClient(nil), username)
	if err != nil || result.Outcome != LogoutLoggedOut || calls != 2 {
		t.Fatal("encoded callback flow did not verify offline")
	}
}

// These synthetic alternatives explain the same bounded observation; neither
// is asserted to be the real server response from the maintainer's live run.
func TestLogoutResponseFailureThenAlreadyOffline(t *testing.T) {
	for _, tc := range []struct{ name, body, message string }{
		{"unrecognized_business", `{"ecode":"0"}`, "gateway logout response is not recognized"},
		{"response_limit", strings.Repeat(" ", int(apiResponseLimit)+1), "gateway response exceeded the safe limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			online := true
			statusCalls, logoutCalls := 0, 0
			tr := roundTripFunc(func(req *http.Request) (*http.Response, error) {
				switch req.URL.Path {
				case "/cgi-bin/rad_user_info":
					statusCalls++
					if online {
						return testResponse(req, 200, `{"error":"ok","user_name":"synthetic-user","online_ip":"192.0.2.8"}`, ""), nil
					}
					return testResponse(req, 200, "not_online_error", ""), nil
				case "/cgi-bin/srun_portal":
					logoutCalls++
					online = false
					return testResponse(req, 200, tc.body, ""), nil
				default:
					t.Fatal("unexpected request")
					return nil, nil
				}
			})
			client, err := NewClient(WithRoundTripper(tr))
			if err != nil {
				t.Fatal(err)
			}
			first, err := client.Logout(context.Background())
			if !IsCode(err, CodeProtocolChanged) || first.Outcome != "" || statusCalls != 1 || logoutCalls != 1 {
				t.Fatal("unconfirmed business response promoted to success")
			}
			typed, ok := err.(*Error)
			if !ok || typed.Message != tc.message {
				t.Fatal("synthetic failure path not distinguished internally")
			}
			cleanup, err := client.Logout(context.Background())
			if err != nil || cleanup.Outcome != LogoutAlreadyOffline || cleanup.Status.Session != SessionOffline || statusCalls != 2 || logoutCalls != 1 {
				t.Fatal("cleanup must use offline idempotence without another logout request")
			}
		})
	}
}

func TestQRContinuationTargets(t *testing.T) {
	service, _ := url.Parse("http://ipgw.neu.edu.cn/srun_portal_sso?ac_id=15")
	casURL, _ := url.Parse("https://pass.neu.edu.cn/tpass/login")
	for _, tail := range []string{"?ac_id=15", "?ac_id=1", "?ac_id=15&ticket=", "?ac_id=15&ticket=&ticket=x", "?ac_id=15&extra=x", "?ac_id=15&ac_id=15", "?ac_id=15#x", "?ac_id=15;bad=x", "?ac_id=15&service=x"} {
		u, _ := url.Parse("http://ipgw.neu.edu.cn/srun_portal_sso" + tail)
		if noTicketQRService(u, service) != (tail == "?ac_id=15") {
			t.Fatalf("classification %q", tail)
		}
	}
	base := "http://ipgw.neu.edu.cn/srun_portal_sso"
	good := casURL.String() + "?service=" + url.QueryEscape(base)
	login, err := qrContinuationLogin(good, casURL, service)
	if err != nil || login.Query().Get("service") != service.String() {
		t.Fatal("valid continuation rejected")
	}
	for _, raw := range []string{
		strings.Replace(good, "https:", "http:", 1), good + "&x=1", good + "&service=x", good + "#x", good + "#",
		strings.Replace(good, "pass.neu.edu.cn", "evil.example", 1), strings.Replace(good, "/tpass/login", "/tpass/%6cogin", 1),
		casURL.String() + "?service=" + url.QueryEscape(base+"?ac_id=15"), casURL.String() + "?service=" + url.QueryEscape(base+"?"),
		casURL.String() + "?service=" + url.QueryEscape(base+"#"),
		casURL.String() + "?service=" + url.QueryEscape("http://ipgw.neu.edu.cn:81/srun_portal_sso"),
		casURL.String() + "?service=" + url.QueryEscape("http://user@ipgw.neu.edu.cn/srun_portal_sso"),
	} {
		if _, err := qrContinuationLogin(raw, casURL, service); err == nil {
			t.Fatal("unsafe redirect accepted")
		}
	}
}

func TestQRInvalidServiceNeverQueriesGateway(t *testing.T) {
	service, _ := url.Parse("http://ipgw.neu.edu.cn/srun_portal_sso?ac_id=15")
	for _, raw := range []string{
		service.String() + "#", service.String() + "#x", service.String() + "&ticket=",
		service.String() + "&ticket=&ticket=synthetic", service.String() + "&extra=x",
		service.String() + "&ac_id=15", "http://ipgw.neu.edu.cn/srun_portal_sso?ac_id=1",
		"http://user@ipgw.neu.edu.cn/srun_portal_sso?ac_id=15", "http://ipgw.neu.edu.cn:81/srun_portal_sso?ac_id=15",
		"http://ipgw.neu.edu.cn/srun_portal_%73so?ac_id=15", "http://other.invalid/srun_portal_sso?ac_id=15",
	} {
		calls := 0
		c, err := NewClient(WithRoundTripper(roundTripFunc(func(*http.Request) (*http.Response, error) {
			calls++
			return nil, errors.New("synthetic unexpected request")
		})))
		if err != nil {
			t.Fatal(err)
		}
		_, err = c.finishQRConfirmation(context.Background(), c.newHTTPClient(nil), LoginRequest{Method: AuthMethodTerminalQR, ExpectedUsername: "alice"}, service, "15", raw)
		if err == nil || calls != 0 {
			t.Fatal("invalid service emitted a request")
		}
	}
}

func TestQRNoTicketServiceFullFlow(t *testing.T) {
	for _, mode := range []string{"pass", "gateway_invalid", "gateway_redirect", "cas_challenge", "cas_no_ticket", "activation_failure", "wrong_identity", "status_invalid", "cancel_gateway", "cancel_cas", "cancel_activation", "cancel_status", "oversize", "short_parent"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var parentDeadline time.Time
			if mode == "short_parent" {
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 2*time.Second)
				defer stop()
				parentDeadline, _ = ctx.Deadline()
			}
			gatewayCalls, casCalls, activationCalls, statusCalls := 0, 0, 0, 0
			confirmationUpperBound := time.Now().Add(60 * time.Second)
			var events []Event
			rt := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if gatewayCalls > 0 {
					d, ok := r.Context().Deadline()
					if !ok || d.After(confirmationUpperBound) {
						t.Fatal("confirmation deadline missing or extended")
					}
					if mode == "short_parent" && !d.Equal(parentDeadline) {
						t.Fatal("short parent deadline extended")
					}
				}
				if r.Method != http.MethodGet {
					t.Fatal("non-GET")
				}
				if r.URL.Scheme == "http" && r.URL.Path != "/" {
					t.Fatal("HTTP service sent")
				}
				if r.URL.Path == "/" {
					return testResponse(r, 302, "", "http://ipgw.neu.edu.cn/?ac_id=15"), nil
				}
				if r.URL.Path == "/cgi-bin/rad_user_info" {
					statusCalls++
					if statusCalls == 1 {
						return testResponse(r, 200, "not_online_error", ""), nil
					}
					if deadline, ok := r.Context().Deadline(); !ok || deadline.After(confirmationUpperBound) {
						t.Fatal("status outside confirmation deadline")
					}
					if mode == "cancel_status" {
						cancel()
						return nil, r.Context().Err()
					}
					if mode == "status_invalid" {
						return testResponse(r, 200, "unknown", ""), nil
					}
					name := "alice"
					if mode == "wrong_identity" {
						name = "other"
					}
					return testResponse(r, 200, `{"error":"ok","user_name":"`+name+`","online_ip":"10.0.0.8"}`, ""), nil
				}
				if r.URL.Host == "pass.neu.edu.cn" {
					if _, err := r.Cookie("gateway_synthetic"); err == nil {
						t.Fatal("gateway cookie leaked to CAS")
					}
					if r.URL.Path == "/tpass/checkQRCodeScan" {
						return testResponse(r, 200, `{"redirect_url":"http://ipgw.neu.edu.cn/srun_portal_sso?ac_id=15"}`, ""), nil
					}
					casCalls++
					if casCalls == 1 {
						resp := testResponse(r, 200, `<script src="/tpass/comm/js/login-qrcode.js"></script>`, "")
						resp.Header.Add("Set-Cookie", "cas_synthetic=canary; Path=/; Secure")
						return resp, nil
					}
					if c, err := r.Cookie("cas_synthetic"); err != nil || c.Value != "canary" {
						t.Fatal("CAS session lost")
					}
					if mode == "cancel_cas" {
						cancel()
						return nil, r.Context().Err()
					}
					if mode == "cas_challenge" {
						return testResponse(r, 200, "<html>需要手机验证码</html>", ""), nil
					}
					if mode == "cas_no_ticket" {
						return testResponse(r, 200, "<html>login</html>", ""), nil
					}
					return testResponse(r, 302, "", "http://ipgw.neu.edu.cn/srun_portal_sso?ac_id=15&ticket=SYNTHETIC-QR-CANARY"), nil
				}
				if r.URL.Path != "/v1/srun_portal_sso" {
					t.Fatal("unexpected path")
				}
				if _, err := r.Cookie("cas_synthetic"); err == nil {
					t.Fatal("CAS cookie leaked to gateway")
				}
				if r.URL.Query().Get("ticket") == "" {
					gatewayCalls++
					if gatewayCalls != 1 || len(r.URL.Query()) != 1 {
						t.Fatal("gateway retry or extra query")
					}
					d, ok := r.Context().Deadline()
					if !ok || d.After(confirmationUpperBound) || mode == "short_parent" && !d.Equal(parentDeadline) {
						t.Fatal("confirmation budget missing")
					}
					if mode == "cancel_gateway" {
						cancel()
						return nil, r.Context().Err()
					}
					if mode == "gateway_redirect" {
						return testResponse(r, 302, "", "https://pass.neu.edu.cn/tpass/login"), nil
					}
					if mode == "gateway_invalid" {
						return testResponse(r, 200, `{"code":0,"message":"success"}`, ""), nil
					}
					if mode == "oversize" {
						return testResponse(r, 200, strings.Repeat("x", int(apiResponseLimit)+1), ""), nil
					}
					body, _ := json.Marshal(map[string]any{"code": 0, "message": "continue", "Redirect": "https://pass.neu.edu.cn/tpass/login?service=" + url.QueryEscape("http://ipgw.neu.edu.cn/srun_portal_sso"), "ID": ""})
					resp := testResponse(r, 200, string(body), "")
					resp.Header.Add("Set-Cookie", "gateway_synthetic=canary; Path=/; Secure")
					return resp, nil
				}
				activationCalls++
				if c, err := r.Cookie("gateway_synthetic"); err != nil || c.Value != "canary" {
					t.Fatal("gateway session lost")
				}
				if mode == "cancel_activation" {
					cancel()
					return nil, r.Context().Err()
				}
				if mode == "activation_failure" {
					return testResponse(r, 200, `{"code":1,"message":"denied"}`, ""), nil
				}
				return testResponse(r, 200, `{"code":0,"message":"success"}`, ""), nil
			})
			c, err := NewClient(WithRoundTripper(rt), WithObserver(ObserverFunc(func(_ context.Context, e Event) { events = append(events, e) })))
			if err != nil {
				t.Fatal(err)
			}
			c.pollInterval = 0
			c.verifyDelay = 0
			result, err := c.Login(ctx, LoginRequest{Method: AuthMethodTerminalQR, ExpectedUsername: "alice", Interactions: InteractionHandlerFunc(func(context.Context, QRCodePrompt) error { return nil })})
			if mode == "pass" || mode == "short_parent" {
				if err != nil || result.Outcome != LoginLoggedIn || activationCalls != 1 || casCalls != 2 {
					t.Fatalf("flow failed: %v", err)
				}
			} else if err == nil {
				t.Fatal("negative flow passed")
			}
			if gatewayCalls != 1 {
				t.Fatal("gateway count")
			}
			switch mode {
			case "gateway_invalid", "gateway_redirect", "oversize", "cancel_gateway":
				if casCalls != 1 || activationCalls != 0 || statusCalls != 1 {
					t.Fatal("continued after gateway failure")
				}
			case "cas_challenge", "cas_no_ticket", "cancel_cas":
				if casCalls != 2 || activationCalls != 0 || statusCalls != 1 {
					t.Fatal("continued after CAS failure")
				}
			case "activation_failure", "cancel_activation":
				if activationCalls != 1 || statusCalls != 1 {
					t.Fatal("continued after activation failure")
				}
			}
			if strings.HasPrefix(mode, "cancel_") && !errors.Is(err, context.Canceled) {
				t.Fatal("cancellation lost")
			}
			b, _ := json.Marshal(events)
			if strings.Contains(string(b), "SYNTHETIC-QR-CANARY") || strings.Contains(string(b), "cas_synthetic") {
				t.Fatal("sensitive event")
			}
		})
	}
}
