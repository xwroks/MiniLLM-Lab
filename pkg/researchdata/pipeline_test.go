package researchdata

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---------- 测试夹具：假快照 / 假抓取器 / 搜狐原始响应构造 ----------

func testNow() time.Time { return time.Date(2026, 12, 16, 12, 0, 0, 0, time.Local) }

func makeTestSnapshot(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "snap.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open snap: %v", err)
	}
	defer db.Close()
	_, err = db.Exec(`
CREATE TABLE market_daily(trade_date TEXT NOT NULL, code TEXT NOT NULL, name TEXT NOT NULL DEFAULT '', close REAL NOT NULL DEFAULT 0, PRIMARY KEY(trade_date,code));
CREATE TABLE stock_meta(code TEXT PRIMARY KEY, name TEXT NOT NULL DEFAULT '');
INSERT INTO market_daily(trade_date,code,name,close) VALUES
 ('2026-12-15','sh600519','贵州茅台',1525.0),
 ('2026-12-15','sh600053','*ST九鼎',10.0),
 ('2026-12-15','sh688001','华兴源创',30.0),
 ('2026-12-15','sz000001','平安银行',11.9),
 ('2026-12-15','sz300750','宁德时代',203.5),
 ('2026-12-15','sz302132','中航成飞',51.2),
 ('2026-12-15','bj920002','万达轴承',44.8),
 ('2026-12-15','bj920023','*ST田野',2.5),
 ('2026-12-15','sh000300','沪深300',3990.0),
 ('2026-12-15','sz399001','深证成指',13000.0),
 ('2026-12-15','bj899050','北证50',1400.0),
 ('2026-12-14','sh600519','贵州茅台',1500.0);
INSERT INTO stock_meta(code,name) VALUES ('sh600519','贵州茅台'),('sz300750','宁德时代'),('bj920002','万达轴承');
`)
	if err != nil {
		t.Fatalf("snap schema: %v", err)
	}
	return path
}

type testBar struct {
	Date  string
	Close float64
}

// makeSohuRaw 生成搜狐 hisHq 形态的原始 JSON（按日期倒序，与源一致）。
// 约定：open=10.00；低=9.50；高=close+0.30；change=close-10；volume=1000 手；amount=10*close 万元；turnover=1.23%。
func makeSohuRaw(bars []testBar) []byte {
	var rows []string
	for i := len(bars) - 1; i >= 0; i-- {
		b := bars[i]
		change := b.Close - 10.0
		pct := (b.Close/10.0 - 1) * 100
		high := b.Close + 0.30
		amtWan := 10.0 * b.Close
		rows = append(rows, fmt.Sprintf(`["%s","10.00","%.2f","%.2f","%.2f%%","9.50","%.2f","1000","%.2f","1.23%%",""]`,
			b.Date, b.Close, change, pct, high, amtWan))
	}
	return []byte(`[{"status":1,"hq":[` + strings.Join(rows, ",") + `]}]`)
}

func fourDays(startClose float64) []testBar {
	return []testBar{
		{"2024-01-02", startClose},
		{"2024-01-03", startClose + 0.20},
		{"2024-01-04", startClose + 0.50},
		{"2024-01-05", startClose + 0.40},
	}
}

type fakeFetcher struct {
	mu           sync.Mutex
	raw          map[string][]byte
	tencentRaw   map[string][]byte
	fail         map[string]int
	calls        map[string]int
	tencentCalls int
	total        int
}

func newFakeFetcher() *fakeFetcher {
	return &fakeFetcher{raw: map[string][]byte{}, tencentRaw: map[string][]byte{}, fail: map[string]int{}, calls: map[string]int{}}
}

func (f *fakeFetcher) setTencent(code string, raw []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tencentRaw[code] = raw
}

// FetchTencentKline 使 fakeFetcher 实现 TencentFallbackFetcher（指数回退测试）。
func (f *fakeFetcher) FetchTencentKline(ctx context.Context, code, start, end string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tencentCalls++
	if b, ok := f.tencentRaw[code]; ok {
		return b, nil
	}
	return nil, fmt.Errorf("fake: no tencent data for %s", code)
}

func (f *fakeFetcher) set(remote string, raw []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.raw[remote] = raw
}

func (f *fakeFetcher) failN(remote string, n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fail[remote] = n
}

func (f *fakeFetcher) callsOf(remote string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[remote]
}

func (f *fakeFetcher) FetchHisHq(ctx context.Context, remote, start, end string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls[remote]++
	f.total++
	if n := f.fail[remote]; n > 0 {
		f.fail[remote] = n - 1
		return nil, fmt.Errorf("fake 503 for %s", remote)
	}
	if b, ok := f.raw[remote]; ok {
		return b, nil
	}
	return nil, fmt.Errorf("fake: no data for %s", remote)
}

func quietLog(string, ...any) {}

func openTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "research.db"))
	if err != nil {
		t.Fatalf("open research db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func countRows(t *testing.T, db *DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := db.SQL.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", q, err)
	}
	return n
}

// ---------- 用例 ----------

func TestReadSnapshotAndSeed(t *testing.T) {
	snapPath := makeTestSnapshot(t)
	snap, err := ReadSnapshot(snapPath)
	if err != nil {
		t.Fatalf("ReadSnapshot: %v", err)
	}
	if snap.Info.AsOfDate != "2026-12-15" {
		t.Errorf("as_of=%s want 2026-12-15", snap.Info.AsOfDate)
	}
	if snap.Info.TotalRows != 11 || snap.Info.Kept != 8 || snap.Info.Excluded != 3 {
		t.Errorf("info=%+v want total=11 kept=8 excluded=3 (最新日 11 行)", snap.Info)
	}
	if len(snap.Info.SHA256) != 64 {
		t.Errorf("sha=%q", snap.Info.SHA256)
	}
	if len(snap.CorePool) != 3 {
		t.Errorf("core pool=%v want 3", snap.CorePool)
	}
	if len(snap.Excluded) != 3 {
		t.Errorf("excluded=%v", snap.Excluded)
	}

	db := openTestDB(t)
	seed, err := SeedSecurities(context.Background(), db, snap, testNow())
	if err != nil {
		t.Fatalf("SeedSecurities: %v", err)
	}
	if seed.Kept != 8 || seed.ST != 2 || seed.ByBoard["main"] != 3 || seed.ByBoard["gem"] != 2 || seed.ByBoard["star"] != 1 || seed.ByBoard["bse"] != 2 {
		t.Errorf("seed=%+v", seed)
	}
	if seed.RunID != "seed-2026-12-15-snapshot" {
		t.Errorf("run id=%s", seed.RunID)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_security`); n != 8 {
		t.Fatalf("mkt_security count=%d want 8", n)
	}
	// 幂等：重复 seed 不产生重复行。
	if _, err := SeedSecurities(context.Background(), db, snap, testNow()); err != nil {
		t.Fatalf("re-seed: %v", err)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_security`); n != 8 {
		t.Fatalf("after re-seed count=%d", n)
	}
	checks := []struct {
		code  string
		board string
		isST  int
		limit float64
	}{
		{"sh600519", "main", 0, 0.10},
		{"sh600053", "main", 1, 0.10}, // 主板 ST 实测 10%（task-22 修正；原 5% 与数据冲突）
		{"sh688001", "star", 0, 0.20},
		{"sz302132", "gem", 0, 0.20}, // 创业板 302 段
		{"bj920023", "bse", 1, 0.30}, // 北交所 30%
	}
	for _, c := range checks {
		var board, src string
		var isST int
		var limit float64
		err := db.SQL.QueryRow(`SELECT board,is_st,limit_pct,source FROM mkt_security WHERE code=?`, c.code).Scan(&board, &isST, &limit, &src)
		if err != nil {
			t.Fatalf("%s: %v", c.code, err)
		}
		if board != c.board || isST != c.isST || limit != c.limit {
			t.Errorf("%s: board=%s st=%d limit=%v; want %s %d %v", c.code, board, isST, limit, c.board, c.isST, c.limit)
		}
		if src != "snapshot:market_snapshots@2026-12-15" {
			t.Errorf("%s source=%q", c.code, src)
		}
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM data_ingest_run WHERE run_id='seed-2026-12-15-snapshot' AND status='ok'`); n != 1 {
		t.Errorf("seed run row=%d", n)
	}
}

func TestBackfillDailyUnitsAndResume(t *testing.T) {
	snapPath := makeTestSnapshot(t)
	snap, _ := ReadSnapshot(snapPath)
	db := openTestDB(t)
	if _, err := SeedSecurities(context.Background(), db, snap, testNow()); err != nil {
		t.Fatal(err)
	}
	ff := newFakeFetcher()
	bars := fourDays(10.0)
	raw := makeSohuRaw(bars)
	for _, rc := range []string{"cn_600519", "cn_920002", "cn_302132"} {
		ff.set(rc, raw)
	}
	opt := BackfillOptions{
		RunID: "daily-test", Source: SourceSohu, Start: "2024-01-02", End: "2024-01-05",
		Codes: []string{"sh600519", "bj920002", "sz302132"}, Workers: 2, QPS: 2,
		MaxAttempts: 3, RetryBase: time.Millisecond, Fetcher: ff, Now: testNow, Logf: quietLog,
	}
	sum, err := BackfillDaily(context.Background(), db, opt)
	if err != nil {
		t.Fatalf("BackfillDaily: %v", err)
	}
	if sum.OK != 3 || sum.Failed != 0 || sum.Skipped != 0 || sum.RowsOK != 12 || sum.Status != "ok" {
		t.Fatalf("summary=%+v want ok=3 rows=12 status=ok", sum)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_daily_bar`); n != 12 {
		t.Fatalf("rows=%d want 12", n)
	}
	// 单位/口径核对（2024-01-04, close=10.50）：
	var open, high, low, closePx, pre, vol, amt, turnover, pct, adj float64
	var isFinal int
	var source, fetchedAt string
	if err := db.SQL.QueryRow(`SELECT open,high,low,close,pre_close,volume,amount,turnover,pct_chg,adj_factor,is_final,source,fetched_at
		FROM mkt_daily_bar WHERE code='sh600519' AND date='2024-01-04'`).Scan(&open, &high, &low, &closePx, &pre, &vol, &amt, &turnover, &pct, &adj, &isFinal, &source, &fetchedAt); err != nil {
		t.Fatalf("query bar: %v", err)
	}
	if open != 10.00 || high != 10.80 || low != 9.50 || closePx != 10.50 {
		t.Errorf("ohlc = %.2f/%.2f/%.2f/%.2f want 10.00/10.80/9.50/10.50", open, high, low, closePx)
	}
	if pre != 10.00 {
		t.Errorf("pre_close=%v want 10.00", pre)
	}
	if vol != 100000 {
		t.Errorf("volume=%v want 100000 (1000手×100)", vol)
	}
	if amt != 1050000 {
		t.Errorf("amount=%v want 1050000 (105万元×10000)", amt)
	}
	if turnover != 1.23 || pct != 5.0 {
		t.Errorf("turnover=%v pct=%v want 1.23 / 5.0", turnover, pct)
	}
	if adj != 1 || isFinal != 1 || source != SourceSohu {
		t.Errorf("adj=%v isFinal=%d source=%s", adj, isFinal, source)
	}
	if fetchedAt != "2026-12-16 12:00:00" {
		t.Errorf("fetched_at=%q", fetchedAt)
	}
	// 升序与去重：3 只 ×4 天。
	if n := countRows(t, db, `SELECT COUNT(DISTINCT code||'|'||date) FROM mkt_daily_bar`); n != 12 {
		t.Errorf("distinct=%d", n)
	}
	var firstDate, lastDate string
	db.SQL.QueryRow(`SELECT MIN(date), MAX(date) FROM mkt_daily_bar WHERE code='sh600519'`).Scan(&firstDate, &lastDate)
	if firstDate != "2024-01-02" || lastDate != "2024-01-05" {
		t.Errorf("range=%s..%s", firstDate, lastDate)
	}
	// 分片：ok、attempts=1、raw_sha256 与源响应一致。
	var partStatus, partSHA string
	var partRows, partAttempts int
	if err := db.SQL.QueryRow(`SELECT status,rows,attempts,raw_sha256 FROM data_ingest_part WHERE run_id='daily-test' AND code='sh600519'`).Scan(&partStatus, &partRows, &partAttempts, &partSHA); err != nil {
		t.Fatalf("part: %v", err)
	}
	if partStatus != "ok" || partRows != 4 || partAttempts != 1 || partSHA != SHA256Hex(raw) {
		t.Errorf("part=%s rows=%d attempts=%d sha=%s want sha=%s", partStatus, partRows, partAttempts, clip(partSHA, 8), clip(SHA256Hex(raw), 8))
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM data_ingest_run WHERE run_id='daily-test' AND status='ok' AND rows_ok=12`); n != 1 {
		t.Errorf("run row status/rows mismatch")
	}

	// 断点续跑：同 run 重跑 → 全部 skipped，不再发请求，数据不重复。
	callsBefore := ff.total
	sum2, err := BackfillDaily(context.Background(), db, opt)
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	if sum2.OK != 0 || sum2.Skipped != 3 || sum2.Failed != 0 || sum2.Status != "ok" || sum2.RowsOK != 12 {
		t.Errorf("resume summary=%+v want skipped=3 rows=12 status=ok", sum2)
	}
	if ff.total != callsBefore {
		t.Errorf("resume issued extra requests: %d -> %d", callsBefore, ff.total)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_daily_bar`); n != 12 {
		t.Errorf("after resume rows=%d", n)
	}

	// force：重抓并 upsert（不产生重复行）。
	opt.Force = true
	sum3, err := BackfillDaily(context.Background(), db, opt)
	if err != nil {
		t.Fatalf("force: %v", err)
	}
	if sum3.OK != 3 || sum3.Skipped != 0 || sum3.RowsOK != 12 || ff.total != callsBefore+3 {
		t.Errorf("force summary=%+v totalReq=%d", sum3, ff.total)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_daily_bar`); n != 12 {
		t.Errorf("after force rows=%d", n)
	}
}

func TestBackfillRetryFailureAndResume(t *testing.T) {
	snapPath := makeTestSnapshot(t)
	snap, _ := ReadSnapshot(snapPath)
	db := openTestDB(t)
	if _, err := SeedSecurities(context.Background(), db, snap, testNow()); err != nil {
		t.Fatal(err)
	}
	ff := newFakeFetcher()
	raw := makeSohuRaw(fourDays(10.0))
	for _, rc := range []string{"cn_600519", "cn_688001", "cn_920002"} {
		ff.set(rc, raw)
	}
	ff.failN("cn_688001", 2)  // 前 2 次失败，第 3 次成功
	ff.failN("cn_920002", 99) // 持续失败
	opt := BackfillOptions{
		RunID: "daily-retry", Source: SourceSohu, Start: "2024-01-02", End: "2024-01-05",
		Codes: []string{"sh600519", "sh688001", "bj920002"}, Workers: 2, QPS: 2,
		MaxAttempts: 3, RetryBase: time.Millisecond, Fetcher: ff, Now: testNow, Logf: quietLog,
	}
	sum, err := BackfillDaily(context.Background(), db, opt)
	if err != nil {
		t.Fatalf("retry backfill: %v", err)
	}
	if sum.OK != 2 || sum.Failed != 1 || sum.Status != "partial" || len(sum.FailedCodes) != 1 || sum.FailedCodes[0] != "bj920002" {
		t.Fatalf("summary=%+v", sum)
	}
	if sum.RowsOK != 8 {
		t.Errorf("rows_ok=%d want 8", sum.RowsOK)
	}
	if sum.Attempts != 7 {
		t.Errorf("attempts=%d want 7 (1+3+3)", sum.Attempts)
	}
	if ff.callsOf("cn_600519") != 1 || ff.callsOf("cn_688001") != 3 || ff.callsOf("cn_920002") != 3 {
		t.Errorf("calls=%v", map[string]int{"600519": ff.callsOf("cn_600519"), "688001": ff.callsOf("cn_688001"), "920002": ff.callsOf("cn_920002")})
	}
	// 分片记录：重试次数、最终状态。
	var st string
	var attempts int
	var errText, sha string
	db.SQL.QueryRow(`SELECT status,attempts,error,raw_sha256 FROM data_ingest_part WHERE run_id='daily-retry' AND code='sh688001'`).Scan(&st, &attempts, &errText, &sha)
	if st != "ok" || attempts != 3 || sha == "" {
		t.Errorf("sh688001 part: status=%s attempts=%d sha=%q", st, attempts, sha)
	}
	db.SQL.QueryRow(`SELECT status,attempts,error FROM data_ingest_part WHERE run_id='daily-retry' AND code='bj920002'`).Scan(&st, &attempts, &errText)
	if st != "failed" || attempts != 3 || !strings.Contains(errText, "fake 503") {
		t.Errorf("bj920002 part: status=%s attempts=%d err=%q", st, attempts, errText)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM data_ingest_run WHERE run_id='daily-retry' AND status='partial' AND rows_fail=1`); n != 1 {
		t.Errorf("run row should be partial with rows_fail=1")
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_daily_bar WHERE code='bj920002'`); n != 0 {
		t.Errorf("failed code should have no rows, got %d", n)
	}

	// 续跑：已成功的 2 只跳过；失败票再试（仍失败）。
	before := ff.total
	sum2, err := BackfillDaily(context.Background(), db, opt)
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	if sum2.Skipped != 2 || sum2.Failed != 1 || sum2.OK != 0 || sum2.Status != "partial" || sum2.RowsOK != 8 {
		t.Errorf("resume summary=%+v", sum2)
	}
	if ff.callsOf("cn_600519") != 1 || ff.callsOf("cn_688001") != 3 || ff.callsOf("cn_920002") != 6 {
		t.Errorf("resume calls unexpected: 600519=%d 688001=%d 920002=%d total=%d (before=%d)", ff.callsOf("cn_600519"), ff.callsOf("cn_688001"), ff.callsOf("cn_920002"), ff.total, before)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_daily_bar`); n != 8 {
		t.Errorf("rows after resume=%d", n)
	}
}

func TestIndicesCalendarAndQuality(t *testing.T) {
	snapPath := makeTestSnapshot(t)
	snap, _ := ReadSnapshot(snapPath)
	db := openTestDB(t)
	if _, err := SeedSecurities(context.Background(), db, snap, testNow()); err != nil {
		t.Fatal(err)
	}
	ff := newFakeFetcher()
	// 股票：2 只 ×4 天（覆盖 100%）。
	stockRaw := makeSohuRaw(fourDays(10.0))
	ff.set("cn_600519", stockRaw)
	ff.set("cn_920002", stockRaw)
	// 指数：4 条必需 ×4 天。
	for i, rc := range []string{"zs_000300", "zs_000905", "zs_000852", "zs_000985"} {
		ff.set(rc, makeSohuRaw(fourDays(3400.0+float64(i)*100)))
	}
	ctx := context.Background()
	if _, err := BackfillIndices(ctx, db, BackfillOptions{
		RunID: "index-test", Source: SourceSohu, Start: "2024-01-02", End: "2024-01-05",
		Codes: RequiredIndices, Workers: 2, QPS: 2, MaxAttempts: 3, Fetcher: ff, Now: testNow, Logf: quietLog,
	}); err != nil {
		t.Fatalf("indices: %v", err)
	}
	dailySum, err := BackfillDaily(ctx, db, BackfillOptions{
		RunID: "daily-test", Source: SourceSohu, Start: "2024-01-02", End: "2024-01-05",
		Codes: []string{"sh600519", "bj920002"}, Workers: 2, QPS: 2, MaxAttempts: 3, Fetcher: ff, Now: testNow, Logf: quietLog,
	})
	if err != nil || dailySum.OK != 2 {
		t.Fatalf("daily: %v %+v", err, dailySum)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_index_bar`); n != 16 {
		t.Fatalf("index rows=%d want 16", n)
	}
	// 指数单位：close=3400.00 => amount=10*3400 万元 = 3.4e8 元；volume=100000 股。
	var idxClose, idxAmt, idxVol float64
	db.SQL.QueryRow(`SELECT close,amount,volume FROM mkt_index_bar WHERE code='sh000300' AND date='2024-01-02'`).Scan(&idxClose, &idxAmt, &idxVol)
	if idxClose != 3400.0 || idxAmt != 340000000.0 || idxVol != 100000 {
		t.Errorf("index units: close=%v amount=%v volume=%v", idxClose, idxAmt, idxVol)
	}

	// 交易日历：2024-01-02..2024-01-07 → 4 开市 + 2 周末。
	cal, err := BuildCalendar(ctx, db, "2024-01-02", "2024-01-07", testNow())
	if err != nil {
		t.Fatalf("calendar: %v", err)
	}
	if cal.Anchor != "sh000300" || cal.OpenDays != 4 || cal.Closed != 2 || cal.Weekends != 2 || cal.Holidays != 0 || cal.FirstOpen != "2024-01-02" || cal.LastOpen != "2024-01-05" {
		t.Fatalf("calendar=%+v", cal)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_trading_calendar WHERE is_open=1`); n != 4 {
		t.Errorf("open rows=%d", n)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM mkt_trading_calendar WHERE is_open=0 AND note='weekend'`); n != 2 {
		t.Errorf("weekend rows=%d", n)
	}

	// 质量门：healthy → 无 fail（DG-09 复权待办 warn）；报告/落库齐备。
	outDir := t.TempDir()
	q, err := RunQuality(ctx, db, QualityOptions{
		DB: db, SnapshotID: "qgood", Label: "QGOOD", RunID: "daily-test", IndexRunID: "index-test",
		OutDir: outDir, From: "2024-01-02", To: "2024-01-07", GeneratedAt: "2026-12-16 12:00:00",
		Command: "go test", SnapshotPath: snapPath, SnapshotSHA: snap.Info.SHA256, Now: testNow,
	})
	if err != nil {
		t.Fatalf("quality good: %v", err)
	}
	if q.Overall == "fail" {
		t.Fatalf("healthy quality should not fail; checks=%+v", q.Checks)
	}
	if q.Expected != 2 || q.Covered != 2 || q.CoveragePct != 100 {
		t.Errorf("coverage expected=2 covered=2 got %d/%d %v", q.Covered, q.Expected, q.CoveragePct)
	}
	if q.LatestTradingDay != "2024-01-05" || q.OpenDays != 4 || q.CalendarOpen != 4 || q.CalendarClosed != 2 {
		t.Errorf("calendar fields latest=%s open=%d closed=%d", q.LatestTradingDay, q.CalendarOpen, q.CalendarClosed)
	}
	byID := map[string]QualityCheck{}
	for _, c := range q.Checks {
		byID[c.ID+"|"+c.Scope] = c
	}
	wantStatus := map[string]string{
		"DG-01|all": "pass", "DG-02|all": "pass", "DG-03|all": "pass", "DG-04|latest:2024-01-05": "pass",
		"DG-05|all": "pass", "DG-07|required": "pass", "DG-08|range": "pass",
		"DG-09|all": "warn", "DG-11|boundary": "pass", "DG-12|runs": "pass", "DG-13|all": "pass",
	}
	for k, want := range wantStatus {
		c, ok := byID[k]
		if !ok {
			t.Errorf("missing check %s", k)
			continue
		}
		if c.Status != want {
			t.Errorf("%s status=%s want %s (observed=%s detail=%s)", k, c.Status, want, c.Observed, c.Detail)
		}
	}
	if q.Counts["fail"] != 0 {
		t.Errorf("fail count=%d", q.Counts["fail"])
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM data_quality_report WHERE snapshot_id='qgood'`); n != len(q.Checks) {
		t.Errorf("quality rows=%d want %d", n, len(q.Checks))
	}
	md, err := os.ReadFile(q.ReportMD)
	if err != nil || !strings.Contains(string(md), "PASS with WARN") || !strings.Contains(string(md), "DG-07") {
		t.Errorf("md report missing content: %v", err)
	}
	jraw, err := os.ReadFile(q.ReportJSON)
	if err != nil {
		t.Fatalf("json report: %v", err)
	}
	var decoded QualityResult
	if err := json.Unmarshal(jraw, &decoded); err != nil || decoded.Overall != q.Overall || decoded.Expected != 2 {
		t.Errorf("json report decode: %v overall=%s", err, decoded.Overall)
	}
}

func TestQualityDetectsMissingLatestDay(t *testing.T) {
	snapPath := makeTestSnapshot(t)
	snap, _ := ReadSnapshot(snapPath)
	db := openTestDB(t)
	if _, err := SeedSecurities(context.Background(), db, snap, testNow()); err != nil {
		t.Fatal(err)
	}
	ff := newFakeFetcher()
	ff.set("cn_600519", makeSohuRaw(fourDays(10.0)))
	// bj920002 缺最新一天（2024-01-05）。
	ff.set("cn_920002", makeSohuRaw(fourDays(10.0)[:3]))
	for i, rc := range []string{"zs_000300", "zs_000905", "zs_000852", "zs_000985"} {
		ff.set(rc, makeSohuRaw(fourDays(3400.0+float64(i)*100)))
	}
	ctx := context.Background()
	if _, err := BackfillIndices(ctx, db, BackfillOptions{
		RunID: "index-bad", Source: SourceSohu, Start: "2024-01-02", End: "2024-01-05",
		Codes: RequiredIndices, Workers: 2, QPS: 2, Fetcher: ff, Now: testNow, Logf: quietLog,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := BackfillDaily(ctx, db, BackfillOptions{
		RunID: "daily-bad", Source: SourceSohu, Start: "2024-01-02", End: "2024-01-05",
		Codes: []string{"sh600519", "bj920002"}, Workers: 2, QPS: 2, Fetcher: ff, Now: testNow, Logf: quietLog,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildCalendar(ctx, db, "2024-01-02", "2024-01-07", testNow()); err != nil {
		t.Fatal(err)
	}
	q, err := RunQuality(ctx, db, QualityOptions{
		DB: db, SnapshotID: "qbad", Label: "QBAD", RunID: "daily-bad", IndexRunID: "index-bad",
		OutDir: t.TempDir(), From: "2024-01-02", To: "2024-01-07", GeneratedAt: "2026-12-16 12:00:00",
		Command: "go test", SnapshotPath: snapPath, SnapshotSHA: snap.Info.SHA256, Now: testNow,
	})
	if err != nil {
		t.Fatalf("quality bad: %v", err)
	}
	if q.Overall != "fail" {
		t.Errorf("overall=%s want fail (missing latest day)", q.Overall)
	}
	byID := map[string]QualityCheck{}
	for _, c := range q.Checks {
		byID[c.ID+"|"+c.Scope] = c
	}
	if c := byID["DG-04|latest:2024-01-05"]; c.Status != "fail" {
		t.Errorf("DG-04=%s want fail (observed=%s)", c.Status, c.Observed)
	}
	// 缺失最新日属于 stale（DG-04 fail）；DG-01D 的应覆盖=当日已上市且未退市（末根代理），故当日 expected=1、covered=1。
	if c := byID["DG-01D|per-day"]; c.Status != "pass" {
		t.Errorf("DG-01D=%s want pass (observed=%s detail=%s)", c.Status, c.Observed, c.Detail)
	}
	if len(q.StaleCodes) != 1 || q.StaleCodes[0] != "bj920002" {
		t.Errorf("stale codes=%v want [bj920002]", q.StaleCodes)
	}
	// 缺口定义为首末根之间的开市日缺口；缺失最新日属于 stale，不算 interior gap。
	if len(q.GapCodes) != 0 {
		t.Errorf("gap codes=%+v want none (missing latest day is stale, not interior gap)", q.GapCodes)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM data_quality_report WHERE snapshot_id='qbad' AND check_id='DG-04' AND status='fail'`); n != 1 {
		t.Errorf("persisted DG-04 fail rows=%d want 1", n)
	}
}
