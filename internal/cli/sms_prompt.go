package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

type smsPresenter struct {
	reader    *bufio.Reader
	errWriter io.Writer

	mu        sync.Mutex
	tempDirs  []string
	lastImage string
}

func newSMSPresenter(in io.Reader, errWriter io.Writer) *smsPresenter {
	var r *bufio.Reader
	if in != nil {
		r = bufio.NewReader(in)
	}
	return &smsPresenter{reader: r, errWriter: errWriter}
}

func (p *smsPresenter) PromptSMSCaptcha(ctx context.Context, prompt ipgw.SMSCaptchaPrompt) (ipgw.SMSCaptchaResponse, error) {
	if err := ctx.Err(); err != nil {
		return ipgw.SMSCaptchaResponse{}, err
	}
	if p.reader == nil {
		return ipgw.SMSCaptchaResponse{}, fmt.Errorf("interactive input is unavailable")
	}

	imgPath, dirPath, err := p.writePrivateCaptchaImage(prompt.Image, prompt.ContentType)
	if err != nil {
		return ipgw.SMSCaptchaResponse{}, err
	}
	defer func() {
		_ = os.RemoveAll(dirPath)
	}()

	_, _ = fmt.Fprintf(p.errWriter, "请打开以下图形验证码图片查看后手动输入（输入完成或取消后自动删除）：%s\n", imgPath)

	phone, err := p.readPromptLine(ctx, "请输入绑定手机号: ")
	if err != nil {
		return ipgw.SMSCaptchaResponse{}, err
	}
	captchaCode, err := p.readPromptLine(ctx, "请输入图形验证码: ")
	if err != nil {
		return ipgw.SMSCaptchaResponse{}, err
	}
	return ipgw.SMSCaptchaResponse{
		Phone:       strings.TrimSpace(phone),
		CaptchaCode: strings.TrimSpace(captchaCode),
	}, nil
}

func (p *smsPresenter) PromptSMSCode(ctx context.Context) (ipgw.SMSCodeResponse, error) {
	if err := ctx.Err(); err != nil {
		return ipgw.SMSCodeResponse{}, err
	}
	if p.reader == nil {
		return ipgw.SMSCodeResponse{}, fmt.Errorf("interactive input is unavailable")
	}
	code, err := p.readPromptLine(ctx, "短信验证码已发送，请输入 6 位短信验证码: ")
	if err != nil {
		return ipgw.SMSCodeResponse{}, err
	}
	return ipgw.SMSCodeResponse{Code: strings.TrimSpace(code)}, nil
}

func (p *smsPresenter) readPromptLine(ctx context.Context, label string) (string, error) {
	return readCancelableLine(ctx, p.reader, p.errWriter, label)
}

func readCancelableLine(ctx context.Context, reader *bufio.Reader, errWriter io.Writer, label string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if reader == nil {
		return "", fmt.Errorf("interactive input is unavailable")
	}
	if errWriter != nil && label != "" {
		_, _ = fmt.Fprint(errWriter, label)
	}
	type lineResult struct {
		line string
		err  error
	}
	ch := make(chan lineResult, 1)
	go func() {
		line, err := reader.ReadString('\n')
		ch <- lineResult{line: line, err: err}
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case res := <-ch:
		if res.err != nil && len(res.line) == 0 {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return "", ctxErr
			}
			return "", res.err
		}
		return strings.TrimRight(res.line, "\r\n"), nil
	}
}

func (p *smsPresenter) writePrivateCaptchaImage(imageBytes []byte, contentType string) (string, string, error) {
	if len(imageBytes) == 0 {
		return "", "", fmt.Errorf("empty CAPTCHA image")
	}
	ext := captchaImageExtension(contentType, imageBytes)
	dir, err := os.MkdirTemp("", "ipgw-captcha-*")
	if err != nil {
		return "", "", fmt.Errorf("create private temp directory")
	}
	if err := config.RestrictPrivateDirectory(dir); err != nil {
		_ = os.RemoveAll(dir)
		return "", "", fmt.Errorf("restrict private temp directory")
	}
	imgPath := filepath.Join(dir, "captcha"+ext)
	file, err := os.OpenFile(imgPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", "", fmt.Errorf("create private temp CAPTCHA image")
	}
	_, writeErr := file.Write(imageBytes)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.RemoveAll(dir)
		return "", "", fmt.Errorf("write private temp CAPTCHA image")
	}
	if err := config.RestrictPrivateFile(imgPath, 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return "", "", fmt.Errorf("restrict private temp CAPTCHA image")
	}

	p.mu.Lock()
	p.tempDirs = append(p.tempDirs, dir)
	p.lastImage = imgPath
	p.mu.Unlock()
	return imgPath, dir, nil
}

func (p *smsPresenter) Cleanup() {
	p.mu.Lock()
	dirs := p.tempDirs
	p.tempDirs = nil
	p.mu.Unlock()
	for _, dir := range dirs {
		_ = os.RemoveAll(dir)
	}
}

func (p *smsPresenter) LastImagePath() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.lastImage
}

func captchaImageExtension(contentType string, data []byte) string {
	lower := strings.ToLower(contentType)
	switch {
	case strings.Contains(lower, "png"):
		return ".png"
	case strings.Contains(lower, "gif"):
		return ".gif"
	case strings.Contains(lower, "jpeg"), strings.Contains(lower, "jpg"):
		return ".jpg"
	}
	if len(data) >= 8 && string(data[:4]) == "\x89PNG" {
		return ".png"
	}
	if len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff {
		return ".jpg"
	}
	if len(data) >= 6 && (string(data[:6]) == "GIF89a" || string(data[:6]) == "GIF87a") {
		return ".gif"
	}
	return ".jpg"
}

func smsInteractionRequired() error {
	return &ipgw.Error{
		Code:      ipgw.CodeInteractionRequired,
		Message:   "login requires human verification",
		Retryable: false,
		Details: ipgw.ErrorDetails{Interaction: &ipgw.InteractionDetails{
			Challenge:      ipgw.ChallengeSMSOTP,
			OriginMethod:   ipgw.AuthMethodSMS,
			Capability:     []ipgw.CapabilityStatus{ipgw.CapabilityObservedAnonymous, ipgw.CapabilitySyntheticCovered, ipgw.CapabilityLiveUnverified},
			SessionBinding: "cas_session",
			ResumeMode:     "retry_in_tty",
			TTYRequired:    true,
			HelpID:         "AUTH-SMS-001",
		}},
	}
}
