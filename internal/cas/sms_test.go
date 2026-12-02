package cas

import (
	"errors"
	"strings"
	"testing"
)

func TestParseSMSSend(t *testing.T) {
	sent, err := ParseSMSSend([]byte(`{"result":"true"}`))
	if err != nil || !sent.Sent {
		t.Fatalf("ParseSMSSend(true) = %#v, %v", sent, err)
	}
	sentBool, err := ParseSMSSend([]byte(`{"result":true}`))
	if err != nil || !sentBool.Sent {
		t.Fatalf("ParseSMSSend(bool true) = %#v, %v", sentBool, err)
	}
	sentEmptyObj, err := ParseSMSSend([]byte(`{}`))
	if err != nil || !sentEmptyObj.Sent {
		t.Fatalf("ParseSMSSend(empty object) = %#v, %v", sentEmptyObj, err)
	}
	sentEmptyBody, err := ParseSMSSend(nil)
	if err != nil || !sentEmptyBody.Sent {
		t.Fatalf("ParseSMSSend(empty body) = %#v, %v", sentEmptyBody, err)
	}
	rejected, err := ParseSMSSend([]byte(`{"result":"false","error":"SMS-CANARY-ERR"}`))
	if err != nil || rejected.Sent {
		t.Fatalf("ParseSMSSend(false) = %#v, %v", rejected, err)
	}

	const canary = "SMS-SEND-CANARY"
	_, err = ParseSMSSend([]byte(`not-json-` + canary))
	if !errors.Is(err, ErrUnrecognized) {
		t.Fatalf("ParseSMSSend(invalid) error = %v", err)
	}
	if strings.Contains(err.Error(), canary) {
		t.Fatalf("canary leaked in error: %v", err)
	}
}

func TestParseSMSLogin(t *testing.T) {
	confirmed, err := ParseSMSLogin([]byte(`{"redirectUrl":"http://ipgw.neu.edu.cn/srun_portal_sso?ac_id=15&ticket=ST-1"}`))
	if err != nil || confirmed.State != SMSLoginConfirmed || confirmed.RedirectURL == "" {
		t.Fatalf("ParseSMSLogin(confirmed) = %#v, %v", confirmed, err)
	}

	multi, err := ParseSMSLogin([]byte(`{"numberlist":[{"ID_NUMBER":"20260001","USER_NAME":"Alice"},{"ID_NUMBER":"20260002","USER_NAME":"Bob"}]}`))
	if err != nil || multi.State != SMSLoginSelectAccount || len(multi.Accounts) != 2 || multi.Accounts[0] != "20260001" {
		t.Fatalf("ParseSMSLogin(numberlist) = %#v, %v", multi, err)
	}

	rejected, err := ParseSMSLogin([]byte(`{"result":"false","error":"bad code"}`))
	if err != nil || rejected.State != SMSLoginRejected {
		t.Fatalf("ParseSMSLogin(rejected) = %#v, %v", rejected, err)
	}

	const canary = "SMS-LOGIN-CANARY"
	_, err = ParseSMSLogin([]byte(`{"unknown":"` + canary + `"}`))
	if !errors.Is(err, ErrUnrecognized) {
		t.Fatalf("ParseSMSLogin(unknown) error = %v", err)
	}
	if strings.Contains(err.Error(), canary) {
		t.Fatalf("canary leaked in error: %v", err)
	}
}
