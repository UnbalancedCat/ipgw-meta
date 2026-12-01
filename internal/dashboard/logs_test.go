package dashboard

import (
	"errors"
	"net/netip"
	"testing"
	"time"
)

func TestParseUsageLog(t *testing.T) {
	html := `<!doctype html><html><head><title>上网明细</title></head><body>
<table><tbody>
  <tr>
    <td data-col-seq="0">1</td>
    <td data-col-seq="1">2026-08-27 10:00:00</td>
    <td data-col-seq="2">2026-08-27 12:30:00</td>
    <td data-col-seq="5">10.0.0.10</td>
    <td data-col-seq="17">2.5G</td>
    <td data-col-seq="19">9000</td>
  </tr>
</tbody></table></body></html>`
	records, err := ParseUsageLog([]byte(html))
	if err != nil {
		t.Fatalf("ParseUsageLog() error = %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("len = %d, want 1", len(records))
	}
	if records[0].IP != netip.MustParseAddr("10.0.0.10") ||
		records[0].TrafficBytes != 2500000000 ||
		records[0].DurationSeconds != 9000 ||
		!records[0].StartedAt.Equal(time.Date(2026, 8, 27, 2, 0, 0, 0, time.UTC)) ||
		!records[0].EndedAt.Equal(time.Date(2026, 8, 27, 4, 30, 0, 0, time.UTC)) {
		t.Fatalf("record = %#v", records[0])
	}

	emptyHTML := `<html><head><title>上网明细</title></head><body><table><tbody><tr class="empty"><td colspan="6">没有找到数据。</td></tr></tbody></table></body></html>`
	empty, err := ParseUsageLog([]byte(emptyHTML))
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty usage log = (%#v, %v)", empty, err)
	}

	if _, err := ParseUsageLog([]byte(`<html><head><title>错误页</title></head></html>`)); !errors.Is(err, ErrUnrecognized) {
		t.Fatalf("wrong title err = %v", err)
	}
	if _, err := ParseUsageLog([]byte(`<html><form id="loginForm"></form></html>`)); !errors.Is(err, ErrAuthRequired) {
		t.Fatalf("login page err = %v", err)
	}
}

func TestParseBillLog(t *testing.T) {
	html := `<!doctype html><html><head><title>结算清单</title></head><body>
<table><tbody>
  <tr>
    <td data-col-seq="0">10042</td>
    <td data-col-seq="1">20250001</td>
    <td data-col-seq="2">20.00</td>
    <td data-col-seq="3">5.25</td>
    <td data-col-seq="7">18.5G</td>
    <td data-col-seq="10">7200</td>
    <td data-col-seq="12">2026-08-01</td>
  </tr>
</tbody></table></body></html>`
	records, err := ParseBillLog([]byte(html))
	if err != nil {
		t.Fatalf("ParseBillLog() error = %v", err)
	}
	if len(records) != 1 || records[0].ID != "10042" || records[0].CostMinor != 2525 ||
		records[0].TrafficBytes != 18500000000 || records[0].DurationSeconds != 7200 || records[0].Date != "2026-08-01" {
		t.Fatalf("bills = %#v", records)
	}
	if _, err := ParseBillLog([]byte(`<html><head><title>结算清单</title></head><body><table><tbody><tr><td data-col-seq="0">1</td><td data-col-seq="2">bad</td><td data-col-seq="3">0</td><td data-col-seq="7">1G</td><td data-col-seq="10">10</td><td data-col-seq="12">2026-08</td></tr></tbody></table></body></html>`)); !errors.Is(err, ErrUnrecognized) {
		t.Fatalf("bad bill money err = %v", err)
	}
}

func TestParseRechargeLog(t *testing.T) {
	html := `<!doctype html><html><head><title>缴费清单</title></head><body>
<table><tbody>
  <tr>
    <td data-col-seq="0">PAY-9001</td>
    <td data-col-seq="1">1</td>
    <td data-col-seq="2">100.00</td>
    <td data-col-seq="3">一卡通</td>
    <td data-col-seq="6">2026-08-15 09:30:00</td>
  </tr>
</tbody></table></body></html>`
	records, err := ParseRechargeLog([]byte(html))
	if err != nil {
		t.Fatalf("ParseRechargeLog() error = %v", err)
	}
	if len(records) != 1 || records[0].ID != "PAY-9001" || records[0].AmountMinor != 10000 ||
		!records[0].PaidAt.Equal(time.Date(2026, 8, 15, 1, 30, 0, 0, time.UTC)) {
		t.Fatalf("recharges = %#v", records)
	}
}
