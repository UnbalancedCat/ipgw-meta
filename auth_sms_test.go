package ipgw

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

type fakeSMSHandler struct {
	captchaFn func(context.Context, SMSCaptchaPrompt) (SMSCaptchaResponse, error)
	codeFn    func(context.Context) (SMSCodeResponse, error)
}

func (f fakeSMSHandler) PromptSMSCaptcha(ctx context.Context, p SMSCaptchaPrompt) (SMSCaptchaResponse, error) {
	return f.captchaFn(ctx, p)
}

func (f fakeSMSHandler) PromptSMSCode(ctx context.Context) (SMSCodeResponse, error) {
	return f.codeFn(ctx)
}

func TestLoginSMSSuccessAndMultiAccountSelection(t *testing.T) {
	for _, multiAccount := range []bool{false, true} {
		name := "single_account"
		if multiAccount {
			name = "multi_account"
		}
		t.Run(name, func(t *testing.T) {
			const (
				phoneCanary   = "13800138000"
				captchaCanary = "8142"
				smsCodeCanary = "654321"
			)
			var (
				online         atomic.Bool
				captchaFetched atomic.Bool
				smsSent        atomic.Bool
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
					resp := testResponse(r, http.StatusOK, `<html><body><form id="loginForm" action="/tpass/login"></form></body></html>`, "")
					resp.Header.Add("Set-Cookie", "cas_sms=session1; Path=/; Secure")
					return resp, nil
				case "/tpass/code":
					captchaFetched.Store(true)
					resp := testResponse(r, http.StatusOK, "\x89PNG\r\n\x1a\nFAKEPNG", "")
					resp.Header.Set("Content-Type", "image/png")
					return resp, nil
				case "/tpass/loginByMorE":
					bodyBytes, _ := io.ReadAll(r.Body)
					form, _ := url.ParseQuery(string(bodyBytes))
					switch form.Get("method") {
					case "sendMobileCode":
						if form.Get("mobile") != phoneCanary || form.Get("sendConfirm") != captchaCanary {
							return testResponse(r, http.StatusOK, `{"result":"false","error":"bad captcha"}`, ""), nil
						}
						smsSent.Store(true)
						return testResponse(r, http.StatusOK, `{"result":"true"}`, ""), nil
					case "login":
						if form.Get("mobile") != phoneCanary || form.Get("mobileCode") != smsCodeCanary {
							return testResponse(r, http.StatusOK, `{"result":"false","error":"bad code"}`, ""), nil
						}
						if multiAccount && form.Get("account") == "" {
							return testResponse(r, http.StatusOK, `{"numberlist":[{"ID_NUMBER":"20260001","USER_NAME":"Alice"},{"ID_NUMBER":"20260002","USER_NAME":"Bob"}]}`, ""), nil
						}
						if multiAccount && form.Get("account") != "20260001" {
							return testResponse(r, http.StatusOK, `{"result":"false","error":"wrong account"}`, ""), nil
						}
						return testResponse(r, http.StatusOK, `{"redirectUrl":"http://ipgw.neu.edu.cn/srun_portal_sso?ac_id=15&ticket=ST-SMS-1"}`, ""), nil
					default:
						return testResponse(r, http.StatusBadRequest, "", ""), nil
					}
				case "/v1/srun_portal_sso":
					if r.URL.Query().Get("ticket") != "ST-SMS-1" {
						return testResponse(r, http.StatusBadRequest, "", ""), nil
					}
					online.Store(true)
					return testResponse(r, http.StatusOK, `{"code":0,"message":"success"}`, ""), nil
				default:
					return testResponse(r, http.StatusNotFound, "", ""), nil
				}
			})

			client, err := NewClient(WithRoundTripper(rt))
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}
			result, err := client.Login(context.Background(), LoginRequest{
				Method:           AuthMethodSMS,
				ExpectedUsername: "20260001",
				SMSInteractions: fakeSMSHandler{
					captchaFn: func(_ context.Context, prompt SMSCaptchaPrompt) (SMSCaptchaResponse, error) {
						if len(prompt.Image) == 0 || prompt.ContentType != "image/png" {
							t.Errorf("unexpected CAPTCHA prompt: len=%d type=%q", len(prompt.Image), prompt.ContentType)
						}
						return SMSCaptchaResponse{Phone: phoneCanary, CaptchaCode: captchaCanary}, nil
					},
					codeFn: func(_ context.Context) (SMSCodeResponse, error) {
						return SMSCodeResponse{Code: smsCodeCanary}, nil
					},
				},
			})
			if err != nil {
				t.Fatalf("Login(SMS) error = %v", err)
			}
			if !captchaFetched.Load() || !smsSent.Load() {
				t.Fatalf("expected CAPTCHA fetch and SMS send to execute")
			}
			if result.Outcome != LoginLoggedIn || result.Status.Username != "20260001" {
				t.Fatalf("unexpected result: %#v", result)
			}
		})
	}
}

func TestLoginSMSRejectsUnboundAccountAndSecretsCannotSerialize(t *testing.T) {
	if _, err := json.Marshal(SMSCaptchaPrompt{Image: []byte("secret")}); err == nil {
		t.Fatalf("expected SMSCaptchaPrompt.MarshalJSON to fail")
	}
	if _, err := json.Marshal(SMSCaptchaResponse{Phone: "13800138000", CaptchaCode: "8142"}); err == nil {
		t.Fatalf("expected SMSCaptchaResponse.MarshalJSON to fail")
	}
	if _, err := json.Marshal(SMSCodeResponse{Code: "654321"}); err == nil {
		t.Fatalf("expected SMSCodeResponse.MarshalJSON to fail")
	}

	const phoneCanary = "13800138000"
	rt := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/":
			return testResponse(r, http.StatusFound, "", "http://ipgw.neu.edu.cn/?ac_id=15"), nil
		case "/cgi-bin/rad_user_info":
			return testResponse(r, http.StatusOK, `not_online_error`, ""), nil
		case "/tpass/login":
			return testResponse(r, http.StatusOK, `<html><body><form id="loginForm" action="/tpass/login"></form></body></html>`, ""), nil
		case "/tpass/code":
			return testResponse(r, http.StatusOK, "\x89PNG\r\n\x1a\nFAKEPNG", ""), nil
		case "/tpass/loginByMorE":
			bodyBytes, _ := io.ReadAll(r.Body)
			form, _ := url.ParseQuery(string(bodyBytes))
			if form.Get("method") == "sendMobileCode" {
				return testResponse(r, http.StatusOK, `{"result":"true"}`, ""), nil
			}
			return testResponse(r, http.StatusOK, `{"numberlist":[{"ID_NUMBER":"20269999","USER_NAME":"Other"}]}`, ""), nil
		default:
			return testResponse(r, http.StatusNotFound, "", ""), nil
		}
	})
	client, err := NewClient(WithRoundTripper(rt))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	_, err = client.Login(context.Background(), LoginRequest{
		Method:           AuthMethodSMS,
		ExpectedUsername: "20260001",
		SMSInteractions: fakeSMSHandler{
			captchaFn: func(_ context.Context, _ SMSCaptchaPrompt) (SMSCaptchaResponse, error) {
				return SMSCaptchaResponse{Phone: phoneCanary, CaptchaCode: "8142"}, nil
			},
			codeFn: func(_ context.Context) (SMSCodeResponse, error) {
				return SMSCodeResponse{Code: "654321"}, nil
			},
		},
	})
	if CodeOf(err) != CodeAuthentication {
		t.Fatalf("CodeOf(err) = %q, want %q (err=%v)", CodeOf(err), CodeAuthentication, err)
	}
	if strings.Contains(err.Error(), phoneCanary) {
		t.Fatalf("phone number leaked in error: %v", err)
	}
}
