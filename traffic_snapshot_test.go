package ipgw

import (
	"testing"
	"time"
)

func TestTrafficComparisons(t *testing.T) {
	t0 := time.Date(2026, 12, 31, 15, 59, 0, 0, time.UTC)
	a := newTrafficSnapshot("one", "package", t0, 100)
	b := newTrafficSnapshot("one", "package", t0.Add(time.Second), 130)
	if d, err := CompareTrafficSnapshots(a, b); err != nil || d.Increase != 30 || !d.Approximate {
		t.Fatal(d, err)
	}
	for _, bad := range []TrafficSnapshot{
		a, newTrafficSnapshot("two", "package", b.ObservedAt, 140), newTrafficSnapshot("one", "gateway", b.ObservedAt, 140),
		newTrafficSnapshot("one", "package", t0.Add(time.Minute), 140), newTrafficSnapshot("one", "package", b.ObservedAt, 90),
	} {
		if _, err := CompareTrafficSnapshots(a, bad); err == nil {
			t.Fatal("invalid pair accepted")
		}
	}
	if BillingMonth(t0.Add(time.Minute)) != "2027-01" {
		t.Fatal("wrong campus year")
	}
	if _, ok := (Status{}).TrafficSnapshot(); ok {
		t.Fatal("invented zero")
	}
	b.Bytes = a.Bytes
	if d, err := CompareTrafficSnapshots(a, b); err != nil || d.Increase != 0 {
		t.Fatal("unchanged")
	}
}

func TestDashboardRetryDelay(t *testing.T) {
	now := time.Now()
	for header, want := range map[string]time.Duration{"120": 2 * time.Minute, "": time.Minute, "0": time.Minute, "999999": 24 * time.Hour} {
		if got := dashboardRetryDelay(header, now); got != want {
			t.Fatalf("delay %s", got)
		}
	}
}
