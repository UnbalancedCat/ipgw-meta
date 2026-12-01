package srun

import (
	"bytes"
	"strings"

	"github.com/UnbalancedCat/ipgw-meta/internal/wirejson"
)

// GatewayKeyOutcome classifies the business response of /ipgw-key/ippass.
type GatewayKeyOutcome int

const (
	GatewayKeyUnknown GatewayKeyOutcome = iota
	GatewayKeySuccess
	GatewayKeyRejected
)

// GatewayKeyResult holds the parsed outcome and optional redacted business
// failure reason from the gateway key endpoint.
type GatewayKeyResult struct {
	Outcome GatewayKeyOutcome
	Reason  BusinessFailureReason
}

// ParseGatewayKeyResponse parses the response of GET /ipgw-key/ippass?key=...
// using a narrow, fail-closed contract:
//   - Strict JSON/JSONP objects with integer code/ecode or string error/res
//   - Plain non-HTML text with recognized success or rejection markers
//
// HTML documents and unrecognized bodies always fail closed with ErrUnrecognized.
// Callers must still verify final online status and ExpectedUsername per
// PROTO-LOGIN-001 regardless of GatewayKeySuccess.
func ParseGatewayKeyResponse(data []byte) (GatewayKeyResult, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return GatewayKeyResult{}, ErrUnrecognized
	}
	// Reject HTML pages (e.g. unexpected login/error pages) up front.
	if trimmed[0] == '<' {
		return GatewayKeyResult{}, ErrUnrecognized
	}

	if object, err := wirejson.DecodeObjectOrJSONP(trimmed); err == nil {
		return parseGatewayKeyObject(object)
	}

	text := string(trimmed)
	lower := strings.ToLower(text)
	if strings.ContainsAny(text, "<>") {
		return GatewayKeyResult{}, ErrUnrecognized
	}

	// Check explicit rejection markers first so strings like "login failed" or
	// "E2616" are never misclassified as success.
	if reason := ClassifyBusinessFailure(text); reason != ReasonUnknown {
		return GatewayKeyResult{Outcome: GatewayKeyRejected, Reason: reason}, nil
	}
	for _, reject := range []string{"invalid", "error", "fail", "denied", "expired", "无效", "错误", "失败", "过期", "拒绝"} {
		if strings.Contains(lower, reject) || strings.Contains(text, reject) {
			return GatewayKeyResult{Outcome: GatewayKeyRejected}, nil
		}
	}
	for _, okMarker := range []string{"login_ok", "success", "already online", "认证成功", "登录成功", "已在线"} {
		if strings.Contains(lower, okMarker) || strings.Contains(text, okMarker) {
			return GatewayKeyResult{Outcome: GatewayKeySuccess}, nil
		}
	}
	if lower == "ok" {
		return GatewayKeyResult{Outcome: GatewayKeySuccess}, nil
	}
	return GatewayKeyResult{}, ErrUnrecognized
}

func parseGatewayKeyObject(object wirejson.Object) (GatewayKeyResult, error) {
	if res, ok := requiredBool(object, "res"); ok {
		msg, _ := requiredString(object, "msg")
		if msg == "" {
			msg, _ = requiredString(object, "message")
		}
		if res {
			return GatewayKeyResult{Outcome: GatewayKeySuccess}, nil
		}
		return GatewayKeyResult{Outcome: GatewayKeyRejected, Reason: ClassifyBusinessFailure(msg)}, nil
	}
	if code, ok := requiredInteger(object, "code"); ok {
		msg, _ := requiredString(object, "message")
		if msg == "" {
			msg, _ = requiredString(object, "msg")
		}
		if code == 0 {
			if err := consistentOptionalSuccess(object, true); err != nil {
				return GatewayKeyResult{}, ErrUnrecognized
			}
			return GatewayKeyResult{Outcome: GatewayKeySuccess}, nil
		}
		if err := consistentOptionalSuccess(object, false); err != nil {
			return GatewayKeyResult{}, ErrUnrecognized
		}
		return GatewayKeyResult{Outcome: GatewayKeyRejected, Reason: ClassifyBusinessFailure(msg)}, nil
	}
	if ecode, ok := requiredInteger(object, "ecode"); ok {
		msg, _ := requiredString(object, "error_msg")
		if msg == "" {
			msg, _ = requiredString(object, "error")
		}
		if ecode == 0 {
			if err := consistentOptionalSuccess(object, true); err != nil {
				return GatewayKeyResult{}, ErrUnrecognized
			}
			return GatewayKeyResult{Outcome: GatewayKeySuccess}, nil
		}
		if err := consistentOptionalSuccess(object, false); err != nil {
			return GatewayKeyResult{}, ErrUnrecognized
		}
		return GatewayKeyResult{Outcome: GatewayKeyRejected, Reason: ClassifyBusinessFailure(msg)}, nil
	}
	if marker, ok := requiredString(object, "error"); ok {
		if marker == "ok" {
			return GatewayKeyResult{Outcome: GatewayKeySuccess}, nil
		}
		msg, _ := requiredString(object, "error_msg")
		if msg == "" {
			msg = marker
		}
		return GatewayKeyResult{Outcome: GatewayKeyRejected, Reason: ClassifyBusinessFailure(msg)}, nil
	}
	return GatewayKeyResult{}, ErrUnrecognized
}
