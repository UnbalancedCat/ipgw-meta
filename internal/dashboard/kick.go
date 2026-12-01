package dashboard

import (
	"bytes"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ValidSessionID checks that a dashboard session identifier consists solely of
// 1 to 32 ASCII decimal digits, preventing path or query injection.
func ValidSessionID(id string) bool {
	return sessionIDPattern.MatchString(id)
}

// EncodeKickForm builds the application/x-www-form-urlencoded payload required
// by POST /home/delete?id=<sid>.
func EncodeKickForm(csrfToken string) (string, error) {
	token := strings.TrimSpace(csrfToken)
	if token == "" || len(token) > 512 || strings.ContainsAny(token, "\r\n\t ") {
		return "", ErrUnrecognized
	}
	form := url.Values{}
	form.Set("_csrf-8800", token)
	return form.Encode(), nil
}

// ParseKickResponse validates the body returned by POST /home/delete?id=<sid>
// (or its immediate same-origin /home redirect).
func ParseKickResponse(body []byte) error {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return ErrUnrecognized
	}
	text := string(trimmed)
	if strings.Contains(text, "下线请求已发出") {
		return nil
	}
	if document, err := goquery.NewDocumentFromReader(bytes.NewReader(trimmed)); err == nil {
		if looksLikeLoginPage(document, trimmed) {
			return ErrAuthRequired
		}
	}
	for _, marker := range []string{"下线失败", "已下线", "不在线", "不存在"} {
		if strings.Contains(text, marker) {
			return ErrKickRejected
		}
	}
	return ErrUnrecognized
}
