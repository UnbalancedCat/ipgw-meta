package dashboard

import "testing"

func TestDailySeriesKeepsOriginalUnits(t *testing.T) {
	const title = "<title>按天流量统计</title>"
	const valid = `{"category":["2024-02-29","2024-03-01"],"series":[0,12.3450]}`
	page := func(data string) string { return title + "<script>\n var data = " + data + ";\n</script>" }
	rows, err := ParseDailySeries([]byte(page(valid)))
	if err != nil || len(rows) != 2 || rows[0].Raw != "0" || rows[1].Date != "2024-03-01" || rows[1].Raw != "12.3450" {
		t.Fatal("daily values changed")
	}
	empty, err := ParseDailySeries([]byte(page(`{"category":[],"series":[]}`)))
	if err != nil || len(empty) != 0 {
		t.Fatal("empty series")
	}
	for i, bad := range []string{
		page(`{"category":["2023-02-29"],"series":[1]}`),
		page(`{"category":["2024-02-29","2024-02-29"],"series":[0,2]}`),
		page(`{"category":[],"series":[1]}`),
		page(`{"category":null,"series":null}`),
		page(`{"category":["2024-01-01"],"series":[-1]}`),
		page(`{"category":["2024-01-01"],"series":["1"]}`),
		page(`{"category":["2024-01-01"],"series":[1e999]}`),
		page(`{"category":[],"series":[],"series":[]}`),
		page(valid) + page(valid), page("compute()"), page(valid + ";other()"),
		"<title>其他统计</title><script>var data = " + valid + ";</script>",
		title + "<script src='chart.js'>var data = " + valid + ";</script>",
	} {
		if _, err := ParseDailySeries([]byte(bad)); err != ErrUnrecognized {
			t.Errorf("case %d accepted", i)
		}
	}
}
