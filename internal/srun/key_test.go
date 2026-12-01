package srun

import (
	"errors"
	"testing"
)

func TestParseActivationResultBusinessReasons(t *testing.T) {
	ok, reason, err := ParseActivationResult([]byte(`{"code":0,"message":"success"}`))
	if err != nil || !ok || reason != ReasonUnknown {
		t.Fatalf("success = (%v, %q, %v)", ok, reason, err)
	}
	cases := []struct {
		body string
		want BusinessFailureReason
	}{
		{`{"code":1,"message":"E2616: Arrearage users."}`, ReasonArrearage},
		{`{"code":1,"message":"no_response_data_error"}`, ReasonReconnectRequired},
		{`{"code":1,"message":"E2620: online_num_error"}`, ReasonDeviceLimit},
		{`{"code":1,"message":"other error"}`, ReasonUnknown},
	}
	for _, tc := range cases {
		ok, reason, err := ParseActivationResult([]byte(tc.body))
		if err != nil || ok || reason != tc.want {
			t.Fatalf("body=%s -> (%v, %q, %v), want (false, %q, nil)", tc.body, ok, reason, err, tc.want)
		}
	}
}

func TestParseGatewayKeyResponse(t *testing.T) {
	successCases := []string{
		`{"res":true,"msg":"ip_already_online_error"}`,
		`{"res":true,"msg":"login_ok"}`,
		`{"code":0,"message":"success"}`,
		`{"ecode":0,"error":"ok"}`,
		`{"error":"ok"}`,
		`login_ok`,
		`认证成功`,
		`the ip is already online`,
		`ok`,
	}
	for _, body := range successCases {
		res, err := ParseGatewayKeyResponse([]byte(body))
		if err != nil || res.Outcome != GatewayKeySuccess {
			t.Fatalf("body=%q -> (%#v, %v), want GatewayKeySuccess", body, res, err)
		}
	}

	rejectCases := []struct {
		body   string
		reason BusinessFailureReason
	}{
		{`{"res":false,"msg":"E2616: Arrearage users."}`, ReasonArrearage},
		{`{"res":false,"msg":"invalid key"}`, ReasonUnknown},
		{`{"code":1,"message":"E2616: Arrearage users."}`, ReasonArrearage},
		{`{"code":1,"message":"invalid key"}`, ReasonUnknown},
		{`{"ecode":1,"error_msg":"no_response_data_error"}`, ReasonReconnectRequired},
		{`E2616 欠费`, ReasonArrearage},
		{`Key无效或已过期`, ReasonUnknown},
		{`设备数已达上限`, ReasonDeviceLimit},
	}
	for _, tc := range rejectCases {
		res, err := ParseGatewayKeyResponse([]byte(tc.body))
		if err != nil || res.Outcome != GatewayKeyRejected || res.Reason != tc.reason {
			t.Fatalf("body=%q -> (%#v, %v), want rejected/%q", tc.body, res, err, tc.reason)
		}
	}

	for _, bad := range []string{"", "<html><body>ok</body></html>", `{"code":0,"success":false}`, "unrecognized-payload"} {
		if _, err := ParseGatewayKeyResponse([]byte(bad)); !errors.Is(err, ErrUnrecognized) {
			t.Fatalf("body=%q -> err=%v, want ErrUnrecognized", bad, err)
		}
	}
}
