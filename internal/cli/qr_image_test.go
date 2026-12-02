package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

func TestQRPresenterTempImageAndAutoCleanup(t *testing.T) {
	const payload = "https://pass.neu.edu.cn/tpass/qrLogin?action=scan&t=SECRET-CANARY-123"
	var errBuf bytes.Buffer
	presenter := newQRPresenter(&errBuf, true)

	prompt := ipgw.QRCodePrompt{
		Provider:  ipgw.QRProviderNEU,
		Payload:   payload,
		ExpiresAt: time.Now().Add(2 * time.Minute),
	}
	if err := presenter.PromptQRCode(context.Background(), prompt); err != nil {
		t.Fatalf("PromptQRCode() error = %v", err)
	}

	imgPath := presenter.LastImagePath()
	if imgPath == "" {
		t.Fatalf("expected temp QR PNG path to be recorded")
	}
	data, err := os.ReadFile(imgPath)
	if err != nil {
		t.Fatalf("failed to read generated PNG %s: %v", imgPath, err)
	}
	if !bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		t.Fatalf("generated file is not a valid PNG")
	}

	stderrText := errBuf.String()
	if !strings.Contains(stderrText, "智慧东大 App") {
		t.Fatalf("expected Wisdom NEU prompt in stderr, got: %s", stderrText)
	}
	if !strings.Contains(stderrText, imgPath) {
		t.Fatalf("expected temp PNG path in stderr")
	}
	if strings.Contains(stderrText, "SECRET-CANARY-123") {
		t.Fatalf("QR payload secret leaked into stderr")
	}

	dirPath := filepath.Dir(imgPath)
	presenter.Cleanup()

	if _, err := os.Stat(imgPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected temp PNG to be deleted after Cleanup, stat err = %v", err)
	}
	if _, err := os.Stat(dirPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected private temp dir to be deleted after Cleanup, stat err = %v", err)
	}
}

func TestQRPresenterDefaultNoTempImage(t *testing.T) {
	var errBuf bytes.Buffer
	presenter := newQRPresenter(&errBuf, false)
	defer presenter.Cleanup()

	if err := presenter.PromptQRCode(context.Background(), ipgw.QRCodePrompt{
		Provider: ipgw.QRProviderWeChat,
		Payload:  "https://pass.neu.edu.cn/tpass/qyQrLogin?uuid=test",
	}); err != nil {
		t.Fatalf("PromptQRCode() error = %v", err)
	}
	if presenter.LastImagePath() != "" {
		t.Fatalf("expected no temp PNG when saveImage=false, got %q", presenter.LastImagePath())
	}
	if !strings.Contains(errBuf.String(), "企业微信/微信") {
		t.Fatalf("expected WeChat prompt in stderr, got: %s", errBuf.String())
	}
}

type qrTestGateway struct {
	*recordingGateway
	loginFn func(context.Context, app.LoginOptions) (ipgw.LoginResult, error)
}

func (g *qrTestGateway) Login(ctx context.Context, opts app.LoginOptions) (ipgw.LoginResult, error) {
	if g.loginFn != nil {
		return g.loginFn(ctx, opts)
	}
	return g.recordingGateway.Login(ctx, opts)
}

func TestLoginQRFlagsAndTempImageCleanupOnError(t *testing.T) {
	var capturedOpts app.LoginOptions
	var createdPath string
	gw := &qrTestGateway{
		recordingGateway: &recordingGateway{},
		loginFn: func(ctx context.Context, opts app.LoginOptions) (ipgw.LoginResult, error) {
			capturedOpts = opts
			if opts.Interactions != nil {
				_ = opts.Interactions.PromptQRCode(ctx, ipgw.QRCodePrompt{
					Provider: opts.QRProvider,
					Payload:  "https://pass.neu.edu.cn/tpass/qrLogin?action=scan&t=tok",
				})
				if p, ok := opts.Interactions.(*qrPresenter); ok {
					createdPath = p.LastImagePath()
					if _, err := os.Stat(createdPath); err != nil {
						t.Errorf("expected temp PNG to exist during login: %v", err)
					}
				}
			}
			return ipgw.LoginResult{}, context.Canceled
		},
	}

	var out, errOut bytes.Buffer
	rt := commandRuntime{
		gateway: gw,
		render:  renderer{mode: outputHuman, out: &out, err: &errOut},
		isTTY:   true,
	}
	code := rt.runMeta(context.Background(), []string{"login", "-m", "qr", "--qr-provider", "neu", "--qr-image"})
	if code == 0 {
		t.Fatalf("expected non-zero exit code on canceled login")
	}
	if capturedOpts.QRProvider != ipgw.QRProviderNEU {
		t.Fatalf("captured QRProvider = %q, want %q", capturedOpts.QRProvider, ipgw.QRProviderNEU)
	}
	if createdPath == "" {
		t.Fatalf("expected temp PNG path to be created during login")
	}
	if _, err := os.Stat(createdPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected temp PNG to be auto-deleted after canceled login, stat err = %v", err)
	}
}

func TestLoginQRFlagsRequireQRMethod(t *testing.T) {
	var out, errOut bytes.Buffer
	rt := commandRuntime{
		gateway: &recordingGateway{},
		render:  renderer{mode: outputHuman, out: &out, err: &errOut},
		isTTY:   true,
	}
	if code := rt.runLogin(context.Background(), []string{"--qr-provider", "neu"}, false); code == 0 {
		t.Fatalf("expected failure when --qr-provider is used without -m qr")
	}
	if code := rt.runLogin(context.Background(), []string{"--qr-image"}, false); code == 0 {
		t.Fatalf("expected failure when --qr-image is used without -m qr")
	}
}

func TestProfileAddAndShowQRProvider(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "private", "config.yaml")
	store := &config.Store{Path: cfgPath}
	var out, errOut bytes.Buffer
	rt := commandRuntime{
		store:  store,
		render: renderer{mode: outputHuman, out: &out, err: &errOut},
		isTTY:  true,
	}

	code := rt.runProfile(context.Background(), []string{
		"add", "campus",
		"--username", "20260001",
		"--credential-provider", "prompt",
		"--qr-provider", "neu",
		"--default",
	})
	if code != 0 {
		t.Fatalf("profile add failed (code=%d): %s", code, errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := rt.runProfile(context.Background(), []string{"show", "campus"}); code != 0 {
		t.Fatalf("profile show failed (code=%d): %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "QR Provider") || !strings.Contains(out.String(), "neu") {
		t.Fatalf("expected QR Provider: neu in profile show output, got:\n%s", out.String())
	}
}
