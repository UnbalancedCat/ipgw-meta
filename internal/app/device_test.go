package app

import (
	"context"
	"net/netip"
	"slices"
	"testing"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
)

type deviceSession struct {
	DashboardSession
	events     []string
	devices    []ipgw.OnlineSession
	refreshErr error
	listErr    error
	kickErr    error
	result     ipgw.SessionKickResult
	kicked     []string
}

func (s *deviceSession) Refresh(context.Context) error {
	s.events = append(s.events, "refresh")
	return s.refreshErr
}

func (s *deviceSession) ListSessions(context.Context) ([]ipgw.OnlineSession, error) {
	s.events = append(s.events, "list")
	return s.devices, s.listErr
}

func (s *deviceSession) KickSessions(_ context.Context, ids []string) (ipgw.SessionKickResult, error) {
	s.events = append(s.events, "kick")
	s.kicked = ids
	return s.result, s.kickErr
}

func TestDisconnectDeviceRechecksIdentity(t *testing.T) {
	target := ipgw.OnlineSession{
		ID: "23", IP: netip.MustParseAddr("192.0.2.3"), StartedAt: time.Unix(123, 0).UTC(),
	}
	otherID, otherIP, newer, same := target, target, target, target
	otherID.ID = "45"
	otherIP.IP = netip.MustParseAddr("192.0.2.4")
	newer.StartedAt = target.StartedAt.Add(time.Minute)
	same.StartedAt = target.StartedAt.In(time.FixedZone("test", 3600))
	for _, tc := range []struct {
		name    string
		devices []ipgw.OnlineSession
	}{
		{"gone", nil},
		{"another-id", []ipgw.OnlineSession{otherID}},
		{"another-ip", []ipgw.OnlineSession{otherIP}},
		{"reconnected", []ipgw.OnlineSession{newer}},
		{"duplicate", []ipgw.OnlineSession{target, target}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &deviceSession{devices: tc.devices}
			err := DisconnectDevice(t.Context(), s, target)
			if ipgw.CodeOf(err) != ipgw.CodeSessionConflict || !slices.Equal(s.events, []string{"refresh", "list"}) {
				t.Fatalf("stale target: code=%q events=%v", ipgw.CodeOf(err), s.events)
			}
		})
	}

	s := &deviceSession{devices: []ipgw.OnlineSession{otherID, same}, result: ipgw.SessionKickResult{
		Succeeded: 1, Items: []ipgw.SessionKickItem{{SessionID: target.ID, Outcome: ipgw.KickOutcomeKicked}},
	}}
	if err := DisconnectDevice(t.Context(), s, target); err != nil ||
		!slices.Equal(s.events, []string{"refresh", "list", "kick"}) || !slices.Equal(s.kicked, []string{target.ID}) {
		t.Fatalf("confirmed target: code=%q events=%v count=%d", ipgw.CodeOf(err), s.events, len(s.kicked))
	}
}

func TestDisconnectDeviceErrors(t *testing.T) {
	target := ipgw.OnlineSession{ID: "12", IP: netip.MustParseAddr("192.0.2.1"), StartedAt: time.Unix(123, 0)}
	denied := &ipgw.Error{Code: ipgw.CodeAuthentication}
	for _, tc := range []struct {
		name    string
		session deviceSession
		code    ipgw.ErrorCode
		calls   int
	}{
		{"refresh-authentication", deviceSession{refreshErr: denied}, ipgw.CodeAuthentication, 1},
		{"list-canceled", deviceSession{listErr: context.Canceled}, ipgw.CodeNetwork, 2},
		{"kick-rejected", deviceSession{kickErr: denied}, ipgw.CodeAuthentication, 3},
		{"missing-result", deviceSession{}, ipgw.CodeProtocolChanged, 3},
		{"wrong-result", deviceSession{result: ipgw.SessionKickResult{
			Succeeded: 1, Items: []ipgw.SessionKickItem{{SessionID: "13", Outcome: ipgw.KickOutcomeKicked}},
		}}, ipgw.CodeProtocolChanged, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &tc.session
			s.devices = []ipgw.OnlineSession{target}
			err := DisconnectDevice(t.Context(), s, target)
			if ipgw.CodeOf(err) != tc.code || len(s.events) != tc.calls {
				t.Fatalf("code=%q events=%v", ipgw.CodeOf(err), s.events)
			}
		})
	}
}
