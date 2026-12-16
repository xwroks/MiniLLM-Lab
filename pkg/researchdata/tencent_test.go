package researchdata

import (
	"context"
	"testing"
	"time"
)

// 腾讯 K 线行：[date, open, close, high, low, volume(手), {}, field7, amount(万元), ...]
const sampleTencent = `{"code":0,"msg":"","data":{"sh000985":{"day":[
["2023-12-29","5020.00","5000.00","5030.00","4990.00","800000000.00",{},"1.00","100000000.00","0.00","0.00"],
["2024-01-02","4970.19","4993.07","5014.54","4951.19","916782104.00",{},"1.28","131749890.83","0.00","0.00"],
["2024-01-03","bad","0","0","0","0",{},"0","0","0","0"],
["2024-01-04","5000.00","5010.00","5020.00","4990.00","900000000.00",{},"1.10","130000000.00","0.00","0.00"]
]}}}`

func TestParseTencentKline(t *testing.T) {
	bars, st, err := ParseTencentKline("sh000985", []byte(sampleTencent), "2024-01-02", "2024-01-04", "2026-12-16 12:00:00")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if st.TotalRows != 4 || st.Skipped != 1 || len(bars) != 2 {
		t.Fatalf("stats=%+v bars=%d want total=4 skipped=1 bars=2", st, len(bars))
	}
	if bars[0].Date != "2024-01-02" || bars[1].Date != "2024-01-04" {
		t.Fatalf("dates=%s,%s", bars[0].Date, bars[1].Date)
	}
	b := bars[0]
	// 字段顺序与 Sohu 不同：open=4970.19, close=4993.07, high=5014.54, low=4951.19。
	if b.Open != 4970.19 || b.Close != 4993.07 || b.High != 5014.54 || b.Low != 4951.19 {
		t.Errorf("ohlc=%+v", b)
	}
	if b.Volume != 91678210400 {
		t.Errorf("volume=%v want 91678210400 (手×100)", b.Volume)
	}
	if b.Amount != 1317498908300 {
		t.Errorf("amount=%v want 1317498908300 (万元×10000)", b.Amount)
	}
	if b.PreClose != 5000.00 {
		t.Errorf("pre_close=%v want 5000.00 (2023-12-29 close)", b.PreClose)
	}
	if b.PctChg < -0.14 || b.PctChg > -0.13 { // (4993.07/5000-1)*100 = -0.1386
		t.Errorf("pct=%v want ~-0.1386", b.PctChg)
	}
	if b.Source != "tencent" || b.FetchedAt != "2026-12-16 12:00:00" {
		t.Errorf("source/fetched=%q/%q", b.Source, b.FetchedAt)
	}
	// 升序：01-04 的 pre_close 应取 01-02 的 close（坏行被跳过）。
	if bars[1].PreClose != 4993.07 {
		t.Errorf("second pre_close=%v want 4993.07", bars[1].PreClose)
	}
	// 错误路径。
	for _, raw := range []string{"", "not-json", `{"data":{}}`, `{"data":{"sh000985":{"day":[["2020-01-02","1","1","1","1","1",{},"0","1"]]}}}`} {
		if _, _, err := ParseTencentKline("sh000985", []byte(raw), "2024-01-02", "2024-01-04", "now"); err == nil {
			t.Errorf("expected error for %q", raw)
		}
	}
}

func TestIndexFallbackToTencent(t *testing.T) {
	db := openTestDB(t)
	ff := newFakeFetcher()
	// 必需 4 指数：sh000985 的 Sohu 返回 empty hq（不设置 raw），其余 3 个正常。
	for i, rc := range []string{"zs_000300", "zs_000905", "zs_000852"} {
		ff.set(rc, makeSohuRaw(fourDays(3400.0+float64(i)*100)))
	}
	ff.set("zs_000985", []byte(`[{"status":1,"hq":[]}]`))
	ff.setTencent("sh000985", []byte(sampleTencent))
	// 用 4 天窗口：2024-01-02..2024-01-04 覆盖 sampleTencent 的两条；Tencent 对 01-04 有数据。
	sum, err := BackfillIndices(context.Background(), db, BackfillOptions{
		RunID: "index-fb", Source: SourceSohu, Start: "2024-01-02", End: "2024-01-04",
		Codes: RequiredIndices, Workers: 2, QPS: 2, MaxAttempts: 2, RetryBase: time.Millisecond,
		Fetcher: ff, Now: testNow, Logf: quietLog,
	})
	if err != nil {
		t.Fatalf("BackfillIndices: %v", err)
	}
	if sum.Status != "ok" || sum.OK != 4 || sum.Failed != 0 || sum.Fallbacks != 1 || len(sum.FallbackCodes) != 1 || sum.FallbackCodes[0] != "sh000985" {
		t.Fatalf("summary=%+v want ok=4 fallbacks=1 [sh000985]", sum)
	}
	if ff.callsOf("zs_000985") != 1 {
		t.Errorf("sohu calls for sh000985=%d want 1 (fallback within first attempt)", ff.callsOf("zs_000985"))
	}
	if ff.tencentCalls != 1 {
		t.Errorf("tencent calls=%d want 1", ff.tencentCalls)
	}
	// 回退分片 source=tencent、raw_sha256=腾讯原始响应哈希。
	var src, sha string
	var attempts int
	db.SQL.QueryRow(`SELECT source,attempts,raw_sha256 FROM data_ingest_part WHERE run_id='index-fb' AND code='sh000985'`).Scan(&src, &attempts, &sha)
	if src != "tencent" || attempts != 1 || sha != SHA256Hex([]byte(sampleTencent)) {
		t.Errorf("fallback part: source=%s attempts=%d sha=%s", src, attempts, clip(sha, 8))
	}
	// 同 run 续跑：4 个分片均跳过（含回退分片），不再发请求。
	before := ff.total + ff.tencentCalls
	sum2, err := BackfillIndices(context.Background(), db, BackfillOptions{
		RunID: "index-fb", Source: SourceSohu, Start: "2024-01-02", End: "2024-01-04",
		Codes: RequiredIndices, Workers: 2, QPS: 2, Fetcher: ff, Now: testNow, Logf: quietLog,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sum2.Skipped != 4 || sum2.OK != 0 || sum2.Status != "ok" || sum2.RowsOK != sum.RowsOK {
		t.Errorf("resume summary=%+v (rows_ok=%d)", sum2, sum.RowsOK)
	}
	if after := ff.total + ff.tencentCalls; after != before {
		t.Errorf("resume made requests: before=%d after=%d", before, after)
	}
	// 指数行：sh000985 为腾讯口径（2 天：01-02、01-04），其余 3 条各 3 天。
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_index_bar WHERE code='sh000985'`); n != 2 {
		t.Errorf("sh000985 rows=%d want 2", n)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_index_bar WHERE code='sh000300'`); n != 3 {
		t.Errorf("sh000300 rows=%d want 3", n)
	}
}
