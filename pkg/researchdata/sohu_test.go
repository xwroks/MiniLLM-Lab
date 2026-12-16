package researchdata

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestSohuRemoteCode(t *testing.T) {
	cases := []struct {
		code  string
		index bool
		want  string
	}{
		{"sh600519", false, "cn_600519"},
		{"sz000001", false, "cn_000001"},
		{"bj920002", false, "cn_920002"}, // 探针验证：北交所走 cn_ 可用
		{"sh000300", true, "zs_000300"},
		{"sz399001", true, "zs_399001"},
		{"bj899050", true, "zs_899050"},
	}
	for _, c := range cases {
		got, err := SohuRemoteCode(c.code, c.index)
		if err != nil || got != c.want {
			t.Errorf("SohuRemoteCode(%q,%v) = %q, %v; want %q", c.code, c.index, got, err, c.want)
		}
	}
	for _, bad := range []string{"", "600519", "sh60051", "hk00700", "sh60051x"} {
		if _, err := SohuRemoteCode(bad, false); err == nil {
			t.Errorf("SohuRemoteCode(%q) expected error", bad)
		}
	}
}

func TestNormalizeDate(t *testing.T) {
	got, err := NormalizeDate("20240102")
	if err != nil || got != "2024-01-02" {
		t.Fatalf("NormalizeDate(20240102) = %q, %v", got, err)
	}
	got, err = NormalizeDate("2026-12-15")
	if err != nil || got != "2026-12-15" {
		t.Fatalf("NormalizeDate(2026-12-15) = %q, %v", got, err)
	}
	for _, bad := range []string{"", "20241301", "2024/01/02", "abc"} {
		if _, err := NormalizeDate(bad); err == nil {
			t.Errorf("NormalizeDate(%q) expected error", bad)
		}
	}
}

// 行格式：[date, open, close, change, pct%, low, high, volume(手), amount(万元), turnover%, extra]
// 金额按 amount=volume(股)×close 构造（万元）：01-04: 123400×10.50=1,295,700 元=129.57 万元。
const sampleSohu = `[{"status":1,"code":"cn_600519","hq":[
["2024-01-04","10.00","10.50","0.50","5.00%","9.90","10.60","1234","129.57","1.23%",""],
["2024-01-03","9.80","10.00","0.20","2.04%","9.70","10.10","1000","100.00","1.00%",""],
["2024-01-02","9.50","9.80","0.30","3.16%","9.40","9.90","800","78.40","0.80%",""]
]}]`

func TestParseSohuHisHq(t *testing.T) {
	fetched := "2026-12-16 12:00:00"
	bars, st, err := ParseSohuHisHq("sh600519", []byte(sampleSohu), "2024-01-02", "2024-01-04", fetched)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if st.TotalRows != 3 || st.Rows != 3 || st.Skipped != 0 {
		t.Fatalf("stats = %+v", st)
	}
	if len(bars) != 3 {
		t.Fatalf("bars = %d", len(bars))
	}
	// 源为倒序，输出必须升序。
	if bars[0].Date != "2024-01-02" || bars[1].Date != "2024-01-03" || bars[2].Date != "2024-01-04" {
		t.Fatalf("not ascending: %s,%s,%s", bars[0].Date, bars[1].Date, bars[2].Date)
	}
	b := bars[2]
	// OHLC 与单位换算：量 手→股 ×100；额 万元→元 ×10000；pre_close = close - change。
	if b.Open != 10.00 || b.High != 10.60 || b.Low != 9.90 || b.Close != 10.50 {
		t.Errorf("ohlc = %+v", b)
	}
	if b.Volume != 123400 {
		t.Errorf("volume=%v want 123400 (手×100)", b.Volume)
	}
	if b.Amount != 1295700 {
		t.Errorf("amount=%v want 1295700 (129.57万元×10000)", b.Amount)
	}
	if b.PreClose != 10.00 {
		t.Errorf("pre_close=%v want 10.00 (close-change)", b.PreClose)
	}
	if b.PctChg != 5.00 || b.Turnover != 1.23 {
		t.Errorf("pct=%v turnover=%v", b.PctChg, b.Turnover)
	}
	if b.Source != SourceSohu || b.FetchedAt != fetched {
		t.Errorf("source/fetched = %q %q", b.Source, b.FetchedAt)
	}
	// 单位一致性：amount/(volume*close) 应≈1。
	if r := b.Amount / (b.Volume * b.Close); r < 0.99 || r > 1.01 {
		t.Errorf("unit ratio = %v, want ≈1", r)
	}
}

func TestParseSohuHisHqFilterAndSkips(t *testing.T) {
	raw := `[{"hq":[
		["2024-01-05","10.00","10.50","0.50","5.00%","9.90","10.60","100","100.00","1.00%",""],
		["2024-01-04","0","0","0","0%","0","0","0","0","0",""],
		["bad-date","10","10","0","0%","9","11","1","1","0",""],
		["2024-01-03","10.00","10.20","0.20","2.00%","9.90","10.30","200","200.00","2.00%",""],
		["2024-01-02","10.00","10.00","0","0%","10.00","10.00","300","300.00","3.00%",""]
	]}]`
	bars, st, err := ParseSohuHisHq("sh600519", []byte(raw), "2024-01-02", "2024-01-03", "2026-12-16 12:00:00")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(bars) != 2 {
		t.Fatalf("bars=%d want 2 (in range)", len(bars))
	}
	if st.TotalRows != 5 || st.Skipped != 3 {
		t.Errorf("stats=%+v want total=5 skipped=3", st)
	}
	// 2024-01-02 change=0 => pre_close=close=10；pct=0。
	if bars[0].PreClose != 10.0 || bars[0].Close != 10.0 {
		t.Errorf("zero-change pre_close=%v close=%v", bars[0].PreClose, bars[0].Close)
	}
}

func TestParseSohuHisHqErrors(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"garbage", "not-json"},
		{"empty hq", `[{"status":1,"hq":[]}]`},
		{"only out of range", `[{"hq":[["2020-01-02","1","1","0","0%","1","1","1","1","0",""]]}]`},
	}
	for _, c := range cases {
		if _, _, err := ParseSohuHisHq("sh600519", []byte(c.raw), "2024-01-02", "2024-01-03", "now"); err == nil {
			t.Errorf("%s: expected error", c.name)
		}
	}
}

func TestHTTPFetcherWithServer(t *testing.T) {
	// 不依赖外网：仅验证 URL 拼装与 basic 行为由 fake fetcher 覆盖；真实 HTTP 由 pilot 实测。
	// 这里用 context 取消验证错误路径。
	f := &HTTPFetcher{BaseURL: "http://127.0.0.1:1", Client: nil}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := f.FetchHisHq(ctx, "cn_600519", "2024-01-02", "2024-01-03")
	if err == nil {
		t.Fatal("expected error against closed port")
	}
	if !strings.Contains(err.Error(), "sohu") {
		t.Errorf("error should mention sohu: %v", err)
	}
}
