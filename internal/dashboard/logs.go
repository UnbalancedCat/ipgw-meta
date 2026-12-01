package dashboard

import (
	"bytes"
	"net/netip"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ParseUsageLog parses GET :8800/log/detail?page=N&per-page=10 HTML.
func ParseUsageLog(data []byte) ([]UsageRecord, error) {
	document, err := parseLogDocument(data, "上网明细")
	if err != nil {
		return nil, err
	}
	records := make([]UsageRecord, 0)
	var parseErr error
	document.Find("table tbody tr, table tr").EachWithBreak(func(_ int, row *goquery.Selection) bool {
		if row.HasClass("empty") || row.Find("th").Length() > 0 {
			return true
		}
		startCell := row.Find(`td[data-col-seq="1"]`)
		endCell := row.Find(`td[data-col-seq="2"]`)
		ipCell := row.Find(`td[data-col-seq="5"]`)
		trafficCell := row.Find(`td[data-col-seq="17"]`)
		durationCell := row.Find(`td[data-col-seq="19"]`)
		if startCell.Length() == 0 && endCell.Length() == 0 && ipCell.Length() == 0 {
			return true
		}
		if startCell.Length() != 1 || endCell.Length() != 1 || ipCell.Length() != 1 ||
			trafficCell.Length() != 1 || durationCell.Length() != 1 {
			parseErr = ErrUnrecognized
			return false
		}
		startedAt, err := parseDashboardTime(startCell.Text())
		if err != nil {
			parseErr = ErrUnrecognized
			return false
		}
		endedAt, err := parseDashboardTime(endCell.Text())
		if err != nil {
			parseErr = ErrUnrecognized
			return false
		}
		ip, err := netip.ParseAddr(strings.TrimSpace(ipCell.Text()))
		if err != nil || !ip.IsValid() || ip.IsUnspecified() {
			parseErr = ErrUnrecognized
			return false
		}
		trafficBytes, err := parseTrafficBytes(trafficCell.Text())
		if err != nil {
			parseErr = ErrUnrecognized
			return false
		}
		durationSeconds, err := parseDurationSeconds(durationCell.Text())
		if err != nil {
			parseErr = ErrUnrecognized
			return false
		}
		records = append(records, UsageRecord{
			StartedAt:       startedAt,
			EndedAt:         endedAt,
			IP:              ip,
			TrafficBytes:    trafficBytes,
			DurationSeconds: durationSeconds,
		})
		return true
	})
	if parseErr != nil {
		return nil, parseErr
	}
	return records, nil
}

// ParseBillLog parses GET :8800/log/check-out?page=N&per-page=10 HTML.
func ParseBillLog(data []byte) ([]BillRecord, error) {
	document, err := parseLogDocument(data, "结算清单")
	if err != nil {
		return nil, err
	}
	records := make([]BillRecord, 0)
	var parseErr error
	document.Find("table tbody tr, table tr").EachWithBreak(func(_ int, row *goquery.Selection) bool {
		if row.HasClass("empty") || row.Find("th").Length() > 0 {
			return true
		}
		idCell := row.Find(`td[data-col-seq="0"]`)
		fixedCell := row.Find(`td[data-col-seq="2"]`)
		realtimeCell := row.Find(`td[data-col-seq="3"]`)
		trafficCell := row.Find(`td[data-col-seq="7"]`)
		durationCell := row.Find(`td[data-col-seq="10"]`)
		dateCell := row.Find(`td[data-col-seq="12"]`)
		if idCell.Length() == 0 && fixedCell.Length() == 0 && realtimeCell.Length() == 0 {
			return true
		}
		if idCell.Length() != 1 || fixedCell.Length() != 1 || realtimeCell.Length() != 1 ||
			trafficCell.Length() != 1 || durationCell.Length() != 1 || dateCell.Length() != 1 {
			parseErr = ErrUnrecognized
			return false
		}
		id := strings.TrimSpace(idCell.Text())
		date := strings.TrimSpace(dateCell.Text())
		if id == "" || date == "" {
			parseErr = ErrUnrecognized
			return false
		}
		fixedMinor, err := parseMoneyMinor(fixedCell.Text())
		if err != nil {
			parseErr = ErrUnrecognized
			return false
		}
		realtimeMinor, err := parseMoneyMinor(realtimeCell.Text())
		if err != nil {
			parseErr = ErrUnrecognized
			return false
		}
		trafficBytes, err := parseTrafficBytes(trafficCell.Text())
		if err != nil {
			parseErr = ErrUnrecognized
			return false
		}
		durationSeconds, err := parseDurationSeconds(durationCell.Text())
		if err != nil {
			parseErr = ErrUnrecognized
			return false
		}
		records = append(records, BillRecord{
			ID:              id,
			CostMinor:       fixedMinor + realtimeMinor,
			TrafficBytes:    trafficBytes,
			DurationSeconds: durationSeconds,
			Date:            date,
		})
		return true
	})
	if parseErr != nil {
		return nil, parseErr
	}
	return records, nil
}

// ParseRechargeLog parses GET :8800/log/pay?page=N&per-page=10 HTML.
func ParseRechargeLog(data []byte) ([]RechargeRecord, error) {
	document, err := parseLogDocument(data, "缴费清单")
	if err != nil {
		return nil, err
	}
	records := make([]RechargeRecord, 0)
	var parseErr error
	document.Find("table tbody tr, table tr").EachWithBreak(func(_ int, row *goquery.Selection) bool {
		if row.HasClass("empty") || row.Find("th").Length() > 0 {
			return true
		}
		idCell := row.Find(`td[data-col-seq="0"]`)
		amountCell := row.Find(`td[data-col-seq="2"]`)
		timeCell := row.Find(`td[data-col-seq="6"]`)
		if idCell.Length() == 0 && amountCell.Length() == 0 && timeCell.Length() == 0 {
			return true
		}
		if idCell.Length() != 1 || amountCell.Length() != 1 || timeCell.Length() != 1 {
			parseErr = ErrUnrecognized
			return false
		}
		id := strings.TrimSpace(idCell.Text())
		if id == "" {
			parseErr = ErrUnrecognized
			return false
		}
		amountMinor, err := parseMoneyMinor(amountCell.Text())
		if err != nil {
			parseErr = ErrUnrecognized
			return false
		}
		paidAt, err := parseDashboardTime(timeCell.Text())
		if err != nil {
			parseErr = ErrUnrecognized
			return false
		}
		records = append(records, RechargeRecord{
			ID:          id,
			AmountMinor: amountMinor,
			PaidAt:      paidAt,
		})
		return true
	})
	if parseErr != nil {
		return nil, parseErr
	}
	return records, nil
}

func parseLogDocument(data []byte, expectedTitle string) (*goquery.Document, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, ErrUnrecognized
	}
	document, err := goquery.NewDocumentFromReader(bytes.NewReader(trimmed))
	if err != nil {
		return nil, ErrUnrecognized
	}
	if looksLikeLoginPage(document, trimmed) {
		return nil, ErrAuthRequired
	}
	title := strings.TrimSpace(document.Find("title").First().Text())
	if title != expectedTitle {
		return nil, ErrUnrecognized
	}
	return document, nil
}
