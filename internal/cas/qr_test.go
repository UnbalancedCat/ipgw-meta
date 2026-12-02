package cas

import (
	"errors"
	"strings"
	"testing"
)

func TestParsePollRecognizesSingleStates(t *testing.T) {
	tests := []struct {
		name      string
		input     []byte
		state     PollState
		challenge Challenge
		redirect  string
	}{
		{name: "exact empty pending", input: nil, state: PollPending},
		{name: "pending", input: []byte(`{"status":"waiting"}`), state: PollPending},
		{name: "confirmed", input: []byte(`{"redirect_url":"https://pass.example.test/tpass/complete"}`), state: PollConfirmed, redirect: "https://pass.example.test/tpass/complete"},
		{name: "expired", input: []byte(`{"status":"expired"}`), state: PollExpired},
		{name: "SMS challenge", input: []byte(`{"message":"需要短信验证码"}`), state: PollChallenge, challenge: ChallengeSMSOTP},
		{name: "JSONP", input: []byte(`callback_1({"status":"pending"});`), state: PollPending},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			poll, err := ParsePoll(testCase.input)
			if err != nil {
				t.Fatalf("ParsePoll() error = %v", err)
			}
			if poll.State != testCase.state || poll.Challenge != testCase.challenge || poll.RedirectURL != testCase.redirect {
				t.Fatalf("ParsePoll() = %#v", poll)
			}
		})
	}
}

func TestParsePollRejectsWhitespaceUnknownAndConflictingEvidence(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "whitespace", input: " \t\r\n"},
		{name: "unknown non-empty", input: `{"message":"unrecognized-state"}`},
		{name: "redirect and waiting", input: `{"redirect_url":"https://pass.example.test/tpass/complete","status":"waiting"}`},
		{name: "redirect and challenge", input: `{"redirect_url":"https://pass.example.test/tpass/complete","message":"需要短信验证码"}`},
		{name: "waiting and expired", input: `{"status":"waiting","message":"expired"}`},
		{name: "different redirect aliases", input: `{"redirect_url":"https://pass.example.test/tpass/a","url":"https://pass.example.test/tpass/b"}`},
		{name: "duplicate status", input: `{"status":"waiting","status":"expired"}`},
		{name: "message fields disagree", input: `{"message":"pending","msg":"expired"}`},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := ParsePoll([]byte(testCase.input)); !errors.Is(err, ErrUnrecognized) {
				t.Fatalf("ParsePoll() error = %v", err)
			}
		})
	}
}

func TestParsePollAcceptsEquivalentAliasesAndEvidence(t *testing.T) {
	const redirect = "https://pass.example.test/tpass/complete"
	confirmed, err := ParsePoll([]byte(`{"redirect_url":"` + redirect + `","redirectUrl":"` + redirect + `","url":"` + redirect + `"}`))
	if err != nil || confirmed.State != PollConfirmed || confirmed.RedirectURL != redirect {
		t.Fatalf("equivalent redirect aliases = %#v, %v", confirmed, err)
	}

	pending, err := ParsePoll([]byte(`{"status":"waiting","message":"pending","msg":"等待扫码"}`))
	if err != nil || pending.State != PollPending {
		t.Fatalf("same-state evidence = %#v, %v", pending, err)
	}
}

func TestParsePollErrorDoesNotLeakBody(t *testing.T) {
	const canary = "QR-POLL-RESPONSE-CANARY"
	_, err := ParsePoll([]byte(`{"message":"` + canary + `"}`))
	if !errors.Is(err, ErrUnrecognized) {
		t.Fatalf("ParsePoll() error = %v", err)
	}
	if strings.Contains(err.Error(), canary) {
		t.Fatalf("QR response leaked through error: %v", err)
	}
}

func TestParseNEUQRCreate(t *testing.T) {
	created, err := ParseNEUQRCreate([]byte(`{"status":"ok","token":"tok-abc-123","qrUrl":"https://pass.example.test/tpass/qrLogin?action=scan&t=tok-abc-123"}`))
	if err != nil {
		t.Fatalf("ParseNEUQRCreate() error = %v", err)
	}
	if created.Token != "tok-abc-123" || created.QRURL != "https://pass.example.test/tpass/qrLogin?action=scan&t=tok-abc-123" {
		t.Fatalf("ParseNEUQRCreate() = %#v", created)
	}

	aliasCreated, err := ParseNEUQRCreate([]byte(`{"status":"OK","token":"tok-xyz","qr_url":"https://pass.example.test/tpass/scan"}`))
	if err != nil || aliasCreated.Token != "tok-xyz" || aliasCreated.QRURL != "https://pass.example.test/tpass/scan" {
		t.Fatalf("ParseNEUQRCreate(qr_url alias) = %#v, %v", aliasCreated, err)
	}

	const canary = "NEU-QR-CREATE-CANARY"
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "non-ok status", input: `{"status":"error","message":"` + canary + `"}`},
		{name: "missing token", input: `{"status":"ok","qrUrl":"https://pass.example.test/scan"}`},
		{name: "whitespace token", input: `{"status":"ok","token":"bad token","qrUrl":"https://pass.example.test/scan"}`},
		{name: "missing qrUrl", input: `{"status":"ok","token":"tok-1"}`},
		{name: "plain http qrUrl", input: `{"status":"ok","token":"tok-1","qrUrl":"http://pass.example.test/scan"}`},
		{name: "control char qrUrl", input: `{"status":"ok","token":"tok-1","qrUrl":"https://pass.example.test/\nscan"}`},
		{name: "invalid json", input: canary},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseNEUQRCreate([]byte(tc.input))
			if !errors.Is(err, ErrUnrecognized) {
				t.Fatalf("ParseNEUQRCreate() error = %v, want ErrUnrecognized", err)
			}
			if strings.Contains(err.Error(), canary) {
				t.Fatalf("canary leaked in error: %v", err)
			}
		})
	}
}

func TestParseNEUQRPoll(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		state    PollState
		redirect string
	}{
		{name: "waiting", input: `{"status":"waiting"}`, state: PollPending},
		{name: "pending", input: `{"status":"pending"}`, state: PollPending},
		{name: "scanned", input: `{"status":"scanned"}`, state: PollScanned},
		{name: "cancel", input: `{"status":"cancel"}`, state: PollCanceled},
		{name: "expired", input: `{"status":"expired"}`, state: PollExpired},
		{name: "invalid", input: `{"status":"invalid"}`, state: PollExpired},
		{name: "confirmed redirect_url", input: `{"status":"ok","redirect_url":"https://pass.example.test/tpass/complete"}`, state: PollConfirmed, redirect: "https://pass.example.test/tpass/complete"},
		{name: "confirmed redirectUrl", input: `{"status":"ok","redirectUrl":"https://pass.example.test/tpass/complete"}`, state: PollConfirmed, redirect: "https://pass.example.test/tpass/complete"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			poll, err := ParseNEUQRPoll([]byte(tc.input))
			if err != nil {
				t.Fatalf("ParseNEUQRPoll() error = %v", err)
			}
			if poll.State != tc.state || poll.RedirectURL != tc.redirect {
				t.Fatalf("ParseNEUQRPoll() = %#v, want state=%q redirect=%q", poll, tc.state, tc.redirect)
			}
		})
	}

	const canary = "NEU-QR-POLL-CANARY"
	for _, input := range []string{
		`{"status":"ok"}`,
		`{"status":"` + canary + `"}`,
		`not-json-` + canary,
	} {
		_, err := ParseNEUQRPoll([]byte(input))
		if !errors.Is(err, ErrUnrecognized) {
			t.Fatalf("ParseNEUQRPoll(%q) error = %v, want ErrUnrecognized", input, err)
		}
		if strings.Contains(err.Error(), canary) {
			t.Fatalf("canary leaked in error: %v", err)
		}
	}
}
