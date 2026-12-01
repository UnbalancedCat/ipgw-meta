package srun

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/UnbalancedCat/ipgw-meta/internal/wirejson"
)

var strictJSONInteger = regexp.MustCompile(`^-?(?:0|[1-9][0-9]*)$`)

// BusinessFailureReason classifies well-known Srun business rejections into
// closed, redacted categories so callers can emit fixed troubleshooting help
// IDs without ever echoing raw upstream response text.
type BusinessFailureReason string

const (
	ReasonUnknown           BusinessFailureReason = ""
	ReasonArrearage         BusinessFailureReason = "arrearage"
	ReasonReconnectRequired BusinessFailureReason = "reconnect_required"
	ReasonDeviceLimit       BusinessFailureReason = "device_limit"
)

// ParseActivationSuccess requires the observed Srun activation contract:
// numeric code zero and the exact message "success" must agree.
func ParseActivationSuccess(data []byte) (bool, error) {
	success, _, err := ParseActivationResult(data)
	return success, err
}

// ParseActivationResult preserves ParseActivationSuccess's strict contract and
// additionally classifies recognized business rejection reasons.
func ParseActivationResult(data []byte) (bool, BusinessFailureReason, error) {
	object, err := wirejson.DecodeObjectOrJSONP(data)
	if err != nil {
		return false, ReasonUnknown, ErrUnrecognized
	}
	code, ok := requiredInteger(object, "code")
	if !ok {
		return false, ReasonUnknown, ErrUnrecognized
	}
	message, ok := requiredString(object, "message")
	if !ok {
		return false, ReasonUnknown, ErrUnrecognized
	}
	codeSuccess := code == 0
	messageSuccess := message == "success"
	if codeSuccess != messageSuccess {
		return false, ReasonUnknown, ErrUnrecognized
	}
	success := codeSuccess && messageSuccess
	if err := consistentOptionalSuccess(object, success); err != nil {
		return false, ReasonUnknown, err
	}
	if success {
		return true, ReasonUnknown, nil
	}
	return false, ClassifyBusinessFailure(message), nil
}

// ClassifyBusinessFailure maps known Srun error tokens to a closed reason enum.
func ClassifyBusinessFailure(message string) BusinessFailureReason {
	lower := strings.ToLower(strings.TrimSpace(message))
	if lower == "" {
		return ReasonUnknown
	}
	switch {
	case strings.Contains(lower, "e2616") || strings.Contains(lower, "arrearage") ||
		strings.Contains(message, "欠费") || strings.Contains(message, "余额不足"):
		return ReasonArrearage
	case strings.Contains(lower, "no_response_data_error"):
		return ReasonReconnectRequired
	case strings.Contains(lower, "e2620") || strings.Contains(lower, "online_num_error") ||
		strings.Contains(message, "在线数") || strings.Contains(message, "设备数") || strings.Contains(message, "已达上限"):
		return ReasonDeviceLimit
	default:
		return ReasonUnknown
	}
}

// ParseLogoutSuccess requires the observed numeric ecode contract. An object
// without ecode is not a logout result.
func ParseLogoutSuccess(data []byte) (bool, error) {
	object, err := wirejson.DecodeObjectOrJSONP(data)
	if err != nil {
		return false, ErrUnrecognized
	}
	ecode, ok := requiredInteger(object, "ecode")
	if !ok {
		return false, ErrUnrecognized
	}
	success := ecode == 0
	if err := consistentOptionalSuccess(object, success); err != nil {
		return false, err
	}
	return success, nil
}

func requiredInteger(object wirejson.Object, name string) (int64, bool) {
	raw, ok := object.Raw(name)
	if !ok || !strictJSONInteger.Match(raw) {
		return 0, false
	}
	value, err := strconv.ParseInt(string(raw), 10, 64)
	return value, err == nil
}

func requiredString(object wirejson.Object, name string) (string, bool) {
	raw, ok := object.Raw(name)
	if !ok {
		return "", false
	}
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return "", false
	}
	return value, true
}

func requiredBool(object wirejson.Object, name string) (bool, bool) {
	raw, ok := object.Raw(name)
	if !ok {
		return false, false
	}
	var value bool
	if json.Unmarshal(raw, &value) != nil {
		return false, false
	}
	return value, true
}

func consistentOptionalSuccess(object wirejson.Object, expected bool) error {
	raw, ok := object.Raw("success")
	if !ok {
		return nil
	}
	var stated bool
	if json.Unmarshal(raw, &stated) != nil || stated != expected {
		return ErrUnrecognized
	}
	return nil
}
