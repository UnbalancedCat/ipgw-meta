package webui

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
)

type SMSLoginState string

const (
	SMSStateIdle           SMSLoginState = "idle"
	SMSStateStarting       SMSLoginState = "starting"
	SMSStateWaitingCaptcha SMSLoginState = "waiting_captcha"
	SMSStateSendingSMS     SMSLoginState = "sending_sms"
	SMSStateWaitingCode    SMSLoginState = "waiting_code"
	SMSStateVerifying      SMSLoginState = "verifying"
	SMSStateSucceeded      SMSLoginState = "succeeded"
	SMSStateFailed         SMSLoginState = "failed"
	SMSStateCanceled       SMSLoginState = "canceled"
)

// SMSLoginStatus contains only redacted state metadata; it NEVER includes
// phone numbers, CAPTCHA images/answers, or SMS codes (SEC-SECRET-001).
type SMSLoginStatus struct {
	State     SMSLoginState `json:"state"`
	Outcome   string        `json:"outcome,omitempty"`
	ErrorCode string        `json:"error_code,omitempty"`
	Message   string        `json:"message,omitempty"`
}

// smsCaptchaWire is sent ONLY as a transient SSE event to the active human
// caller and is never logged, persisted, or stored in history.
type smsCaptchaWire struct {
	ImageDataURL string `json:"image_data_url"`
}

type SMSLoginCoordinator struct {
	gateway Gateway
	broker  *EventBroker

	mu        sync.Mutex
	status    SMSLoginStatus
	cancel    context.CancelFunc
	active    bool
	captchaCh chan ipgw.SMSCaptchaResponse
	codeCh    chan ipgw.SMSCodeResponse
}

func NewSMSLoginCoordinator(gateway Gateway, broker *EventBroker) *SMSLoginCoordinator {
	return &SMSLoginCoordinator{
		gateway: gateway,
		broker:  broker,
		status:  SMSLoginStatus{State: SMSStateIdle},
	}
}

func (s *SMSLoginCoordinator) Status() SMSLoginStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

func (s *SMSLoginCoordinator) Start(parentCtx context.Context, opts app.LoginOptions) (SMSLoginStatus, error) {
	s.mu.Lock()
	if s.active && s.cancel != nil {
		s.cancel()
	}
	runCtx, cancel := context.WithTimeout(parentCtx, 4*time.Minute)
	captchaCh := make(chan ipgw.SMSCaptchaResponse, 1)
	codeCh := make(chan ipgw.SMSCodeResponse, 1)
	s.cancel = cancel
	s.active = true
	s.captchaCh = captchaCh
	s.codeCh = codeCh
	s.status = SMSLoginStatus{
		State:   SMSStateStarting,
		Message: "正在获取官方图形验证码…",
	}
	snap := s.status
	s.mu.Unlock()

	s.broker.Publish(EventSMSStatus, snap)

	opts.Method = ipgw.AuthMethodSMS
	opts.SMSInteractions = &smsHandlerAdapter{
		coord:     s,
		captchaCh: captchaCh,
		codeCh:    codeCh,
	}

	go func() {
		defer cancel()
		res, err := s.gateway.Login(runCtx, opts)

		s.mu.Lock()
		// Ignore completion from a superseded session.
		if s.captchaCh != captchaCh {
			s.mu.Unlock()
			return
		}
		s.active = false
		s.cancel = nil
		s.captchaCh = nil
		s.codeCh = nil

		if err != nil {
			if errors.Is(err, context.Canceled) {
				s.status = SMSLoginStatus{
					State:   SMSStateCanceled,
					Message: "短信登录已取消",
				}
			} else {
				code, msg := classifyError(err)
				s.status = SMSLoginStatus{
					State:     SMSStateFailed,
					ErrorCode: code,
					Message:   msg,
				}
			}
			st := s.status
			s.mu.Unlock()
			s.broker.Publish(EventSMSStatus, st)
			s.broker.RecordActivity("login_sms", string(st.State), st.ErrorCode, st.Message)
			return
		}

		msg := "短信登录成功"
		actMsg := "SMS login succeeded"
		if res.Outcome == ipgw.LoginAlreadyOnline {
			msg = "目标账号已在线，无需重复登录"
			actMsg = "account already online (no SMS login needed)"
		}
		s.status = SMSLoginStatus{
			State:   SMSStateSucceeded,
			Outcome: string(res.Outcome),
			Message: msg,
		}
		st := s.status
		s.mu.Unlock()

		s.broker.Publish(EventStatus, res.Status)
		s.broker.Publish(EventSMSStatus, st)
		s.broker.RecordActivity("login_sms", string(res.Outcome), "", actMsg)
	}()

	return snap, nil
}

func (s *SMSLoginCoordinator) SubmitCaptcha(phone, captchaCode string) (SMSLoginStatus, error) {
	s.mu.Lock()
	if !s.active || s.status.State != SMSStateWaitingCaptcha || s.captchaCh == nil {
		s.mu.Unlock()
		return SMSLoginStatus{}, errors.New("no active SMS CAPTCHA prompt waiting for input")
	}
	ch := s.captchaCh
	s.status = SMSLoginStatus{
		State:   SMSStateSendingSMS,
		Message: "正在请求发送短信验证码…",
	}
	snap := s.status
	s.mu.Unlock()

	s.broker.Publish(EventSMSStatus, snap)
	select {
	case ch <- ipgw.SMSCaptchaResponse{Phone: phone, CaptchaCode: captchaCode}:
		return snap, nil
	default:
		return SMSLoginStatus{}, errors.New("CAPTCHA response already submitted")
	}
}

func (s *SMSLoginCoordinator) SubmitCode(code string) (SMSLoginStatus, error) {
	s.mu.Lock()
	if !s.active || s.status.State != SMSStateWaitingCode || s.codeCh == nil {
		s.mu.Unlock()
		return SMSLoginStatus{}, errors.New("no active SMS verification code prompt waiting for input")
	}
	ch := s.codeCh
	s.status = SMSLoginStatus{
		State:   SMSStateVerifying,
		Message: "正在校验短信验证码并登录…",
	}
	snap := s.status
	s.mu.Unlock()

	s.broker.Publish(EventSMSStatus, snap)
	select {
	case ch <- ipgw.SMSCodeResponse{Code: code}:
		return snap, nil
	default:
		return SMSLoginStatus{}, errors.New("SMS code already submitted")
	}
}

func (s *SMSLoginCoordinator) Cancel() SMSLoginStatus {
	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.active = false
	s.captchaCh = nil
	s.codeCh = nil
	s.status = SMSLoginStatus{
		State:   SMSStateCanceled,
		Message: "短信登录已取消",
	}
	snap := s.status
	s.mu.Unlock()

	s.broker.Publish(EventSMSStatus, snap)
	return snap
}

type smsHandlerAdapter struct {
	coord     *SMSLoginCoordinator
	captchaCh <-chan ipgw.SMSCaptchaResponse
	codeCh    <-chan ipgw.SMSCodeResponse
}

func (a *smsHandlerAdapter) PromptSMSCaptcha(ctx context.Context, prompt ipgw.SMSCaptchaPrompt) (ipgw.SMSCaptchaResponse, error) {
	ct := strings.TrimSpace(prompt.ContentType)
	if ct == "" {
		ct = "image/jpeg"
	}
	if semi := strings.IndexByte(ct, ';'); semi >= 0 {
		ct = strings.TrimSpace(ct[:semi])
	}
	dataURL := "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(prompt.Image)

	a.coord.mu.Lock()
	a.coord.status = SMSLoginStatus{
		State:   SMSStateWaitingCaptcha,
		Message: "请输入手机号与图中验证码",
	}
	st := a.coord.status
	a.coord.mu.Unlock()

	a.coord.broker.Publish(EventSMSStatus, st)
	// Ephemeral broadcast only: never recorded in history or logs.
	a.coord.broker.Publish(EventSMSCaptcha, smsCaptchaWire{ImageDataURL: dataURL})

	select {
	case <-ctx.Done():
		return ipgw.SMSCaptchaResponse{}, ctx.Err()
	case resp := <-a.captchaCh:
		return resp, nil
	}
}

func (a *smsHandlerAdapter) PromptSMSCode(ctx context.Context) (ipgw.SMSCodeResponse, error) {
	a.coord.mu.Lock()
	a.coord.status = SMSLoginStatus{
		State:   SMSStateWaitingCode,
		Message: "短信验证码已发送，请输入 6 位验证码",
	}
	st := a.coord.status
	a.coord.mu.Unlock()

	a.coord.broker.Publish(EventSMSStatus, st)

	select {
	case <-ctx.Done():
		return ipgw.SMSCodeResponse{}, ctx.Err()
	case resp := <-a.codeCh:
		return resp, nil
	}
}
