package ipgw

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/UnbalancedCat/ipgw-meta/internal/cas"
	securetransport "github.com/UnbalancedCat/ipgw-meta/internal/transport"
)

func (c *Client) smsLogin(ctx context.Context, client *http.Client, request LoginRequest, serviceURL *url.URL, acID string) (LoginResult, error) {
	redirectURL, err := c.authenticateCASSMS(ctx, client, "login", request.Method, request.ExpectedUsername, serviceURL, request.SMSInteractions)
	if err != nil {
		return LoginResult{}, err
	}
	return c.finishQRConfirmation(ctx, client, request, serviceURL, acID, redirectURL)
}

func (c *Client) authenticateCASSMS(
	ctx context.Context,
	client *http.Client,
	operation string,
	method AuthMethod,
	expectedUsername string,
	serviceURL *url.URL,
	interactions SMSInteractionHandler,
) (string, error) {
	if isNilInterface(interactions) {
		return "", interactionError(method, InteractionDetails{
			Challenge:      ChallengeSMSOTP,
			Capability:     []CapabilityStatus{CapabilityObservedAnonymous, CapabilitySyntheticCovered, CapabilityLiveUnverified},
			SessionBinding: interactionSessionCASSession,
			ResumeMode:     interactionResumeRetryInTTY,
			TTYRequired:    true,
			HelpID:         "AUTH-SMS-001",
		}, "SMS login requires an interactive SMS handler")
	}

	// 1. Fetch CAPTCHA image using the same CAS Cookie Jar.
	nonce, err := randomUUID()
	if err != nil {
		return "", wrapError(CodeInternal, "could not create CAPTCHA request nonce", false, err)
	}
	captchaURL := c.endpoints.casLogin.ResolveReference(&url.URL{Path: "code"})
	captchaURL.RawQuery = nonce
	if err := validateSameHTTPSOrigin(captchaURL, c.endpoints.casLogin); err != nil {
		return "", err
	}
	captchaClient := c.newHTTPClient(nil)
	captchaClient.Jar = client.Jar
	captchaBytes, captchaResp, err := c.request(ctx, captchaClient, http.MethodGet, captchaURL, nil, apiResponseLimit)
	if err != nil {
		return "", err
	}
	if len(captchaBytes) == 0 {
		return "", newError(CodeProtocolChanged, "CAS returned an empty CAPTCHA image", false, nil)
	}
	contentType := ""
	if captchaResp != nil {
		contentType = strings.TrimSpace(captchaResp.Header.Get("Content-Type"))
	}

	// 2. Hand raw CAPTCHA bytes to human caller to collect phone + manual CAPTCHA answer.
	c.emit(ctx, EventInteractionNeeded, operation, "sms_captcha", "")
	captchaInput, err := interactions.PromptSMSCaptcha(ctx, SMSCaptchaPrompt{
		Image:       captchaBytes,
		ContentType: contentType,
	})
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return "", err
		}
		return "", interactionError(method, InteractionDetails{
			Challenge:      ChallengeSMSOTP,
			Capability:     []CapabilityStatus{CapabilityObservedAnonymous, CapabilitySyntheticCovered, CapabilityLiveUnverified},
			SessionBinding: interactionSessionCASSession,
			ResumeMode:     interactionResumeRetryInTTY,
			TTYRequired:    true,
			HelpID:         "AUTH-SMS-001",
		}, "the caller could not complete the SMS CAPTCHA prompt")
	}
	phone := strings.TrimSpace(captchaInput.Phone)
	captchaCode := strings.TrimSpace(captchaInput.CaptchaCode)
	if !isValidSMSPhone(phone) {
		return "", newError(CodeInvalidArgument, "phone number must contain 5 to 20 digits", false, nil)
	}
	if captchaCode == "" || len(captchaCode) > 32 {
		return "", newError(CodeInvalidArgument, "CAPTCHA answer must not be empty", false, nil)
	}

	// 3. Request SMS code via POST /tpass/loginByMorE (method=sendMobileCode).
	endpoint := c.endpoints.casLogin.ResolveReference(&url.URL{Path: "loginByMorE"})
	if err := validateSameHTTPSOrigin(endpoint, c.endpoints.casLogin); err != nil {
		return "", err
	}
	sendNonce, err := randomUUID()
	if err != nil {
		return "", wrapError(CodeInternal, "could not create SMS send nonce", false, err)
	}
	sendForm := url.Values{
		"method":      {"sendMobileCode"},
		"sendConfirm": {captchaCode},
		"mobile":      {phone},
		"random":      {sendNonce},
	}
	sendData, err := c.postCASSMSForm(ctx, captchaClient, endpoint, sendForm)
	if err != nil {
		return "", err
	}
	sendRes, err := cas.ParseSMSSend(sendData)
	if err != nil {
		return "", newError(CodeProtocolChanged, "CAS SMS send response is not recognized", false, err)
	}
	if !sendRes.Sent {
		return "", newError(CodeAuthentication, "CAS rejected the phone number or CAPTCHA answer", false, nil)
	}

	// 4. Ask human caller for the 6-digit SMS verification code.
	c.emit(ctx, EventInteractionNeeded, operation, "sms_code", "")
	codeInput, err := interactions.PromptSMSCode(ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return "", err
		}
		return "", interactionError(method, InteractionDetails{
			Challenge:      ChallengeSMSOTP,
			Capability:     []CapabilityStatus{CapabilityObservedAnonymous, CapabilitySyntheticCovered, CapabilityLiveUnverified},
			SessionBinding: interactionSessionCASSession,
			ResumeMode:     interactionResumeRestart,
			TTYRequired:    true,
			HelpID:         "AUTH-SMS-001",
		}, "the caller could not complete the SMS code prompt")
	}
	smsCode := strings.TrimSpace(codeInput.Code)
	if !isValidSMSCode(smsCode) {
		return "", newError(CodeInvalidArgument, "SMS verification code must be 6 digits", false, nil)
	}

	// 5. Submit SMS login via POST /tpass/loginByMorE (method=login).
	loginNonce, err := randomUUID()
	if err != nil {
		return "", wrapError(CodeInternal, "could not create SMS login nonce", false, err)
	}
	loginForm := url.Values{
		"method":     {"login"},
		"mobile":     {phone},
		"mobileCode": {smsCode},
		"random":     {loginNonce},
		"service":    {serviceURL.String()},
	}
	loginData, err := c.postCASSMSForm(ctx, captchaClient, endpoint, loginForm)
	if err != nil {
		return "", err
	}
	loginRes, err := cas.ParseSMSLogin(loginData)
	if err != nil {
		return "", newError(CodeProtocolChanged, "CAS SMS login response is not recognized", false, err)
	}
	if loginRes.State == cas.SMSLoginSelectAccount {
		matched := false
		for _, account := range loginRes.Accounts {
			if account == expectedUsername {
				matched = true
				break
			}
		}
		if !matched {
			return "", newError(CodeAuthentication, "SMS phone number is not bound to the expected account", false, nil)
		}
		selectNonce, err := randomUUID()
		if err != nil {
			return "", wrapError(CodeInternal, "could not create SMS account selection nonce", false, err)
		}
		loginForm.Set("account", expectedUsername)
		loginForm.Set("random", selectNonce)
		selectData, err := c.postCASSMSForm(ctx, captchaClient, endpoint, loginForm)
		if err != nil {
			return "", err
		}
		loginRes, err = cas.ParseSMSLogin(selectData)
		if err != nil {
			return "", newError(CodeProtocolChanged, "CAS SMS account selection response is not recognized", false, err)
		}
	}

	switch loginRes.State {
	case cas.SMSLoginConfirmed:
		return loginRes.RedirectURL, nil
	case cas.SMSLoginRejected:
		return "", newError(CodeAuthentication, "CAS rejected the SMS verification code", false, nil)
	default:
		return "", newError(CodeProtocolChanged, "CAS SMS login did not return a confirmation redirect", false, nil)
	}
}

func (c *Client) postCASSMSForm(ctx context.Context, client *http.Client, endpoint *url.URL, form url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return nil, wrapError(CodeInvalidArgument, "could not construct CAS SMS request", false, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		return nil, wrapError(CodeNetwork, "CAS SMS request failed", true, err)
	}
	defer resp.Body.Close()
	data, readErr := securetransport.ReadAll(resp.Body, apiResponseLimit)
	if readErr != nil {
		if errors.Is(readErr, securetransport.ErrResponseTooLarge) {
			return nil, newError(CodeProtocolChanged, "CAS SMS response exceeded the safe limit", false, nil)
		}
		return nil, wrapError(CodeNetwork, "could not read CAS SMS response", true, readErr)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, newError(CodeNetwork, "CAS SMS endpoint returned an unexpected HTTP status", resp.StatusCode >= 500, nil)
	}
	return data, nil
}

func isValidSMSPhone(phone string) bool {
	if len(phone) < 5 || len(phone) > 20 {
		return false
	}
	for i := 0; i < len(phone); i++ {
		if phone[i] < '0' || phone[i] > '9' {
			return false
		}
	}
	return true
}

func isValidSMSCode(code string) bool {
	if len(code) != 6 {
		return false
	}
	for i := 0; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
	}
	return true
}
