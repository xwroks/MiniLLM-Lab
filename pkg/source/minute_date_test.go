package source

import "testing"

func TestMinuteTradeDateFormats(t *testing.T) {
	cases := map[string]string{
		"20261218":            "2026-12-18",
		"2026-12-18 09:30:00": "2026-12-18",
		"2026/12/18 09:30":    "2026-12-18",
		" 2026-12-18 ":        "2026-12-18",
		"":                    "",
		"0930":                "",
	}
	for in, want := range cases {
		if got := minuteTradeDate(in); got != want {
			t.Errorf("minuteTradeDate(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseTencentMinuteCarriesTradeDate(t *testing.T) {
	body := []byte(`{"code":0,"data":{"sh600036":{"data":{"date":"20261218","data":["0930 42.08 4402 18523616.00","0931 42.13 15118 63610551.00"]}}}}`)
	bars, err := parseTencentMinute(body, "sh600036")
	if err != nil {
		t.Fatalf("parseTencentMinute error: %v", err)
	}
	if len(bars) != 2 {
		t.Fatalf("bars len = %d, want 2", len(bars))
	}
	for i, b := range bars {
		if b.TradeDate != "2026-12-18" {
			t.Errorf("bar[%d].TradeDate = %q, want 2026-12-18", i, b.TradeDate)
		}
		if len(b.Date) != 5 || b.Date[2] != ':' {
			t.Errorf("bar[%d].Date = %q, want HH:MM", i, b.Date)
		}
	}
}
