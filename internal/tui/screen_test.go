package tui

import (
	"fmt"
	"net/netip"
	"strings"
	"testing"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/charmbracelet/x/ansi"
)

func exampleScreen() *screen {
	now := time.Unix(1800000000, 0).UTC()
	addr := netip.MustParseAddr("192.0.2.23")
	s := &screen{
		width: 80, height: 24, version: "dev", now: now,
		status:        &ipgw.Status{Session: ipgw.SessionOnline, Username: "user-A", ObservedAt: now, Summary: &ipgw.OnlineSummary{TrafficBytes: 13403049169, DurationSeconds: 30720, Balance: &ipgw.Money{Currency: "CNY", MinorUnits: 2350}}},
		cfg:           config.Default(),
		interfaces:    []ipgw.Interface{{Name: "以太网 2", IP: addr}},
		sessions:      []ipgw.OnlineSession{{IP: addr, Location: "宿舍区 A-12", StartedAt: now}},
		authenticated: true, checks: []check{{"network", "pass", "Local interfaces available"}},
		task: taskView{interval: 60, state: "Stopped"},
	}
	s.cfg.Profiles["campus"] = config.Profile{Username: "user-A", Credential: config.CredentialRef{Provider: config.ProviderEnv}}
	s.request.Profile = "campus"
	for i := range slots {
		s.samples.add(now.Add(time.Duration(i-29)*refreshPeriod), time.Duration(12+(i*17)%49)*time.Millisecond, i != 13)
	}
	return s
}

func TestConsoleScreens(t *testing.T) {
	s := exampleScreen()
	for _, size := range [][2]int{{120, 40}, {100, 32}, {80, 24}, {60, 20}, {40, 12}, {24, 9}, {80, 24}} {
		s.width, s.height = size[0], size[1]
		for p := home; p <= keep; p++ {
			s.current = p
			for _, key := range []string{"", "down", "h", "v", "g", "g", "g", "v", "h"} {
				s.navigate(key)
				for _, color := range []bool{false, true} {
					s.color = color
					text := s.layout()
					if strings.Count(text, "\n") >= s.height {
						t.Fatal("overflow")
					}
					for _, line := range strings.Split(text, "\n") {
						if ansi.StringWidth(line) > s.width {
							t.Fatalf("overflow %d/%d", s.width, p)
						}
					}
					if !color && strings.Contains(text, "\x1b") {
						t.Fatal("color leaked")
					}
					if s.privacy && strings.Contains(text, "user-A") {
						t.Fatal("privacy leak")
					}
					header := strings.ToUpper(pages[p])
					if p == home {
						header = "SESSION"
					}
					if s.width >= 80 && !strings.Contains(text, header) {
						t.Errorf("missing page %d", p)
					}
				}
			}
		}
	}
}
func TestPrototype(t *testing.T) {
	s := exampleScreen()
	t.Log("\n" + s.layout())
	s.current = devices
	s.sessions[0].Location = strings.Repeat("教学楼无线网络", 6)
	str := s.layout()
	if !strings.Contains(str, "\n     教学楼") {
		t.Error("long CJK field did not wrap")
	}
	s.current = network
	s.interfaces[0].Name = "以太网\x1b[2J\n网卡\u202e"
	if strings.ContainsAny(s.layout(), "\x1b\u202e") {
		t.Fatal("control sequence")
	}
	s.current = home
	s.navigate("g")
	if !strings.Contains(s.layout(), "█") {
		t.Error("block plot")
	}
	s.navigate("g")
	if strings.Contains(s.layout(), "ms   -15m") {
		t.Error("numeric plot")
	}
	if ansi.StringWidth("阶段1：下行0～10G，免费") != 23 {
		t.Fatal("CJK width")
	}
	if clean("e\u0301") != "e\u0301" {
		t.Fatal("composition")
	}
}
func TestSampleSlots(t *testing.T) {
	s := exampleScreen()
	if str := strings.Join(s.graph(), "\n"); !strings.Contains(str, "x") || !strings.Contains(str, "*") {
		t.Fatal("graph markers")
	}
	s.samples.add(s.now, time.Second, true)
	s.samples.add(s.now, 44*time.Millisecond, true)
	if title := s.graph()[0]; !strings.Contains(title, "44 ms") || strings.Contains(title, "1000 ms") {
		t.Fatal("same slot")
	}
	s.now = s.now.Add(slots * refreshPeriod)
	if !strings.Contains(s.graph()[0], "Waiting") {
		t.Fatal("expired samples")
	}
	for i := range slots {
		s.samples.add(s.now, time.Duration(i)*time.Millisecond, true)
	}
	if !strings.Contains(s.graph()[0], fmt.Sprintf("%d ms", slots-1)) {
		t.Fatal("latest")
	}
}
