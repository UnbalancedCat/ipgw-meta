package dashboard

import (
	"encoding/json"
	"regexp"
	"time"

	"github.com/UnbalancedCat/ipgw-meta/internal/wirejson"
)

// DailySample is deliberately unitless. Do not expose it as traffic_bytes
// until the campus statistic has been reconciled with a known byte count.
type DailySample struct {
	Date string
	Raw  json.Number
}

var dailyAssignment = regexp.MustCompile(`(?m)^[\t ]*var[\t ]+data[\t ]*=[\t ]*([^\r\n;]+);[\t ]*\r?$`)

// ParseDailySeries reads a literal JSON data declaration. No page scripts run.
func ParseDailySeries(data []byte) ([]DailySample, error) {
	doc, err := parseLogDocument(data, "按天流量统计")
	if err != nil {
		return nil, err
	}
	var raw string
	for _, elem := range doc.Find("script:not([src])").EachIter() {
		for _, m := range dailyAssignment.FindAllStringSubmatch(elem.Text(), 2) {
			if raw != "" || m[1][0] != '{' {
				return nil, ErrUnrecognized
			}
			raw = m[1]
		}
	}
	obj, err := wirejson.DecodeObjectOrJSONP([]byte(raw))
	if err != nil || len(obj.Names()) != 2 {
		return nil, ErrUnrecognized
	}
	dates, _ := obj.Raw("category")
	series, _ := obj.Raw("series")
	var days []string
	var values []json.RawMessage
	if json.Unmarshal(dates, &days) != nil || json.Unmarshal(series, &values) != nil ||
		days == nil || values == nil || len(days) != len(values) {
		return nil, ErrUnrecognized
	}
	seen := make(map[string]bool)
	result := make([]DailySample, 0, len(days))
	for i, day := range days {
		n := json.Number(values[i])
		_, dateErr := time.Parse("2006-01-02", day)
		_, valueErr := n.Float64()
		if dateErr != nil || seen[day] || day[:4] == "0000" || valueErr != nil || values[i][0] < '0' || values[i][0] > '9' {
			return nil, ErrUnrecognized
		}
		seen[day] = true
		result = append(result, DailySample{Date: day, Raw: n})
	}
	return result, nil
}
