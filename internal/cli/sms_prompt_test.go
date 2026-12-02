package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
)

func TestSMSPresenterTempCaptchaAutoCleanup(t *testing.T) {
	input := strings.NewReader("13800138000\n8142\n654321\n")
	var errBuf bytes.Buffer
	presenter := newSMSPresenter(input, &errBuf)
	defer presenter.Cleanup()

	resp, err := presenter.PromptSMSCaptcha(context.Background(), ipgw.SMSCaptchaPrompt{
		Image:       []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00},
		ContentType: "image/png",
	})
	if err != nil {
		t.Fatalf("PromptSMSCaptcha() error = %v", err)
	}
	if resp.Phone != "13800138000" || resp.CaptchaCode != "8142" {
		t.Fatalf("unexpected captcha response: %+v", resp)
	}

	imgPath := presenter.LastImagePath()
	if imgPath == "" || !strings.HasSuffix(imgPath, ".png") {
		t.Fatalf("expected .png captcha path, got %q", imgPath)
	}
	if _, err := os.Stat(imgPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected CAPTCHA image to be deleted immediately after prompt, stat err = %v", err)
	}
	if _, err := os.Stat(filepath.Dir(imgPath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected CAPTCHA temp dir to be deleted immediately after prompt, stat err = %v", err)
	}

	codeResp, err := presenter.PromptSMSCode(context.Background())
	if err != nil {
		t.Fatalf("PromptSMSCode() error = %v", err)
	}
	if codeResp.Code != "654321" {
		t.Fatalf("unexpected sms code: %q", codeResp.Code)
	}
}

func TestLoginSMSHeadlessRejectedAndTTYDispatched(t *testing.T) {
	var out, errOut bytes.Buffer
	rtNonTTY := commandRuntime{
		gateway: &recordingGateway{},
		render:  renderer{mode: outputHuman, out: &out, err: &errOut},
		isTTY:   false,
	}
	if code := rtNonTTY.runMeta(context.Background(), []string{"login", "-m", "sms"}); code != 7 {
		t.Fatalf("non-TTY login -m sms exit code = %d, want 7", code)
	}

	var captured app.LoginOptions
	gw := &qrTestGateway{
		recordingGateway: &recordingGateway{},
		loginFn: func(_ context.Context, opts app.LoginOptions) (ipgw.LoginResult, error) {
			captured = opts
			return ipgw.LoginResult{Outcome: ipgw.LoginLoggedIn, Status: testOfflineStatus()}, nil
		},
	}
	out.Reset()
	errOut.Reset()
	rtTTY := commandRuntime{
		gateway: gw,
		render:  renderer{mode: outputHuman, out: &out, err: &errOut},
		isTTY:   true,
	}
	if code := rtTTY.runMeta(context.Background(), []string{"login", "-m", "sms"}); code != 0 {
		t.Fatalf("TTY login -m sms exit code = %d, want 0 (stderr=%s)", code, errOut.String())
	}
	if captured.Method != ipgw.AuthMethodSMS || captured.SMSInteractions == nil {
		t.Fatalf("expected Method=sms and non-nil SMSInteractions, got method=%q", captured.Method)
	}
}
