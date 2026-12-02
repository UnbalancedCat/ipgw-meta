package cas

import (
	"encoding/json"
	"strings"

	"github.com/UnbalancedCat/ipgw-meta/internal/wirejson"
)

// SMSSendResult represents the outcome of POST /tpass/loginByMorE?method=sendMobileCode.
type SMSSendResult struct {
	Sent bool
}

// SMSLoginState classifies the response of POST /tpass/loginByMorE?method=login.
type SMSLoginState string

const (
	SMSLoginConfirmed     SMSLoginState = "confirmed"
	SMSLoginSelectAccount SMSLoginState = "select_account"
	SMSLoginRejected      SMSLoginState = "rejected"
)

// SMSLoginResult holds the parsed outcome of an SMS login submission.
// RedirectURL is transient and must never be logged or persisted.
type SMSLoginResult struct {
	State       SMSLoginState
	RedirectURL string
	Accounts    []string
}

// ParseSMSSend classifies the JSON response from /tpass/loginByMorE (method=sendMobileCode).
// The official CAS frontend checks only `data.result == "false"` for failure;
// on success the server may return `{}` or an empty 200 OK body without a
// `result` field.
func ParseSMSSend(data []byte) (SMSSendResult, error) {
	if len(strings.TrimSpace(string(data))) == 0 {
		return SMSSendResult{Sent: true}, nil
	}
	object, err := wirejson.DecodeObjectOrJSONP(data)
	if err != nil {
		return SMSSendResult{}, ErrUnrecognized
	}
	if okVal, present, err := parseFlexBool(object, "result"); err != nil {
		return SMSSendResult{}, ErrUnrecognized
	} else if present {
		return SMSSendResult{Sent: okVal}, nil
	}
	if rawErr, hasErr := object.Raw("error"); hasErr {
		var errText string
		if json.Unmarshal(rawErr, &errText) == nil && strings.TrimSpace(errText) != "" {
			return SMSSendResult{Sent: false}, nil
		}
	}
	return SMSSendResult{Sent: true}, nil
}

// ParseSMSLogin classifies the JSON response from /tpass/loginByMorE (method=login).
func ParseSMSLogin(data []byte) (SMSLoginResult, error) {
	object, err := wirejson.DecodeObjectOrJSONP(data)
	if err != nil {
		return SMSLoginResult{}, ErrUnrecognized
	}

	if rawList, ok := object.Raw("numberlist"); ok && len(rawList) > 0 && string(rawList) != "null" && string(rawList) != "false" {
		var entries []struct {
			IDNumber string `json:"ID_NUMBER"`
		}
		if err := json.Unmarshal(rawList, &entries); err != nil {
			return SMSLoginResult{}, ErrUnrecognized
		}
		if len(entries) > 0 {
			accounts := make([]string, 0, len(entries))
			for _, entry := range entries {
				id := strings.TrimSpace(entry.IDNumber)
				if id != "" {
					accounts = append(accounts, id)
				}
			}
			if len(accounts) == 0 {
				return SMSLoginResult{}, ErrUnrecognized
			}
			return SMSLoginResult{State: SMSLoginSelectAccount, Accounts: accounts}, nil
		}
	}

	if okVal, present, err := parseFlexBool(object, "result"); err != nil {
		return SMSLoginResult{}, ErrUnrecognized
	} else if present && !okVal {
		return SMSLoginResult{State: SMSLoginRejected}, nil
	}

	redirect, present, err := aliasedExactString(object, "redirectUrl", "redirect_url", "url")
	if err != nil {
		return SMSLoginResult{}, ErrUnrecognized
	}
	if present && strings.TrimSpace(redirect) != "" {
		return SMSLoginResult{State: SMSLoginConfirmed, RedirectURL: redirect}, nil
	}

	if _, hasErr := object.Raw("error"); hasErr {
		return SMSLoginResult{State: SMSLoginRejected}, nil
	}
	return SMSLoginResult{}, ErrUnrecognized
}

func parseFlexBool(object wirejson.Object, field string) (bool, bool, error) {
	raw, ok := object.Raw(field)
	if !ok {
		return false, false, nil
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		return b, true, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "true", "ok", "success", "1":
			return true, true, nil
		case "false", "fail", "error", "0":
			return false, true, nil
		}
	}
	return false, true, ErrUnrecognized
}
