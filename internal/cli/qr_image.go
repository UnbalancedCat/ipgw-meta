package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/mdp/qrterminal/v3"
	"rsc.io/qr"
)

type qrPresenter struct {
	errWriter io.Writer
	saveImage bool

	mu        sync.Mutex
	tempDirs  []string
	lastImage string
}

func newQRPresenter(errWriter io.Writer, saveImage bool) *qrPresenter {
	return &qrPresenter{errWriter: errWriter, saveImage: saveImage}
}

func (p *qrPresenter) PromptQRCode(ctx context.Context, prompt ipgw.QRCodePrompt) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if prompt.Provider == ipgw.QRProviderNEU {
		_, _ = fmt.Fprintln(p.errWriter, "请使用智慧东大 App 扫描下方一次性二维码；等待期间可按 Ctrl-C 取消。")
	} else {
		_, _ = fmt.Fprintln(p.errWriter, "请使用企业微信/微信扫描下方一次性二维码；等待期间可按 Ctrl-C 取消。")
	}
	if !prompt.ExpiresAt.IsZero() {
		_, _ = fmt.Fprintf(p.errWriter, "二维码过期时间：%s\n", prompt.ExpiresAt.Local().Format("2006-01-02 15:04:05 MST"))
	}
	qrterminal.GenerateHalfBlock(prompt.Payload, qrterminal.L, p.errWriter)
	if p.saveImage {
		imgPath, err := p.writePrivateTempPNG(prompt.Payload)
		if err != nil {
			_, _ = fmt.Fprintf(p.errWriter, "警告：无法写入临时二维码图片（将继续使用终端二维码）：%v\n", err)
			return nil
		}
		_, _ = fmt.Fprintf(p.errWriter, "已临时保存二维码图片（登录结束或取消后自动删除）：%s\n", imgPath)
	}
	return nil
}

func (p *qrPresenter) writePrivateTempPNG(payload string) (string, error) {
	code, err := qr.Encode(payload, qr.M)
	if err != nil {
		return "", fmt.Errorf("encode QR image")
	}
	pngBytes := code.PNG()

	dir, err := os.MkdirTemp("", "ipgw-qr-*")
	if err != nil {
		return "", fmt.Errorf("create private temp directory")
	}
	if err := config.RestrictPrivateDirectory(dir); err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("restrict private temp directory")
	}
	imgPath := filepath.Join(dir, "qr.png")
	file, err := os.OpenFile(imgPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("create private temp QR image")
	}
	_, writeErr := file.Write(pngBytes)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("write private temp QR image")
	}
	if err := config.RestrictPrivateFile(imgPath, 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("restrict private temp QR image")
	}

	p.mu.Lock()
	p.tempDirs = append(p.tempDirs, dir)
	p.lastImage = imgPath
	p.mu.Unlock()
	return imgPath, nil
}

func (p *qrPresenter) Cleanup() {
	p.mu.Lock()
	dirs := p.tempDirs
	p.tempDirs = nil
	p.mu.Unlock()
	for _, dir := range dirs {
		_ = os.RemoveAll(dir)
	}
}

func (p *qrPresenter) LastImagePath() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.lastImage
}

func parseQRProviderValue(raw string) (ipgw.QRProvider, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "neu":
		return ipgw.QRProviderNEU, nil
	case "wechat":
		return ipgw.QRProviderWeChat, nil
	default:
		return "", fmt.Errorf("--qr-provider must be neu or wechat")
	}
}
