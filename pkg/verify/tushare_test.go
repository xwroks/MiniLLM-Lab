package verify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDisabledClient(t *testing.T) {
	c := New("")
	if c.Enabled() {
		t.Fatal("empty token should be disabled")
	}
	if _, err := c.Daily(context.Background(), "2026-12-09"); err == nil {
		t.Fatal("disabled client should error")
	}
	if _, err := New("").Daily(context.Background(), "2026/12/09"); err == nil {
		t.Fatal("invalid date should error")
	}
}

func TestDailyParsesItems(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			APIName string            `json:"api_name"`
			Token   string            `json:"token"`
			Params  map[string]string `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.APIName != "daily" || req.Token != "tk" || req.Params["trade_date"] != "20261209" {
			t.Errorf("bad request: %+v", req)
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"","data":{"fields":["ts_code","trade_date","close","pre_close","pct_chg"],
			"items":[
				["600519.SH","20261209",1258.62,1241.2,1.4],
				["000001.SZ","20261209",12.3,12.2,0.82],
				["830799.BJ","20261209","-","-","-"]
			]}}`))
	}))
	defer srv.Close()

	c := New("tk", WithBase(srv.URL), WithHTTPClient(srv.Client()))
	bars, err := c.Daily(context.Background(), "2026-12-09")
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 3 {
		t.Fatalf("bars=%d", len(bars))
	}
	if b := bars["sh600519"]; b.Close != 1258.62 || b.PrevClose != 1241.2 || b.PctChg != 1.4 {
		t.Fatalf("bad sh600519: %+v", b)
	}
	if b := bars["sz000001"]; b.Close != 12.3 {
		t.Fatalf("bad sz000001: %+v", b)
	}
	if _, ok := bars["bj830799"]; !ok {
		t.Fatal("bj code should be mapped")
	}
}

func TestDailyRejectsRemoteError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":40203,"msg":"无权限","data":null}`))
	}))
	defer srv.Close()

	c := New("tk", WithBase(srv.URL), WithHTTPClient(srv.Client()))
	if _, err := c.Daily(context.Background(), "2026-12-09"); err == nil {
		t.Fatal("remote error should surface")
	}
}

func TestCompareRecordsOnlyLargeDeviations(t *testing.T) {
	ours := []MarketRow{
		{Code: "sh600519", Close: 1258.62},
		{Code: "sz000001", Close: 12.30},
		{Code: "sh601398", Close: 9.00},
	}
	theirs := map[string]DailyBar{
		"sh600519": {Code: "sh600519", Close: 1250.00}, // 偏差 0.69%，超阈值
		"sz000001": {Code: "sz000001", Close: 12.31},   // 偏差 0.08%，容差内
		"sh601398": {Code: "sh601398", Close: 0},       // 对方无效，跳过
	}
	got := Compare(ours, theirs, 0.005)
	if len(got) != 1 {
		t.Fatalf("mismatches=%+v", got)
	}
	if got[0].Code != "sh600519" || got[0].Diff <= 0.005 {
		t.Fatalf("unexpected mismatch: %+v", got[0])
	}

	// 缺数据的标的不应被误报。
	missing := Compare([]MarketRow{{Code: "sh601988", Close: 5.1}}, map[string]DailyBar{}, 0.005)
	if len(missing) != 0 {
		t.Fatalf("missing symbols should be skipped: %+v", missing)
	}
}

func TestMarketCode(t *testing.T) {
	cases := map[string]string{
		"600519.SH": "sh600519",
		"000001.SZ": "sz000001",
		"830799.BJ": "bj830799",
		"600519":    "",
		"ABCDEF.SH": "shABCDEF",
	}
	for in, want := range cases {
		if got := marketCode(in); got != want {
			t.Fatalf("marketCode(%q)=%q want %q", in, got, want)
		}
	}
}
