package researchdata

// g1_test.go — P1-01b/G1 新测试（纯逻辑 + 临时 SQLite 夹具 + fake HTTP；不触网、不写 data/research.db）。

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func g1TestDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "g1_test.db"))
	if err != nil {
		t.Fatalf("open temp db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func TestG1LimitPricesRules(t *testing.T) {
	// 主板 10%：pre 10.00 → 11.00/9.00；低价股四舍五入 0.85→0.94（sh600881 2024-07-01 实测 +10.59%）
	up, dn := G1LimitPrices(10.00, 0.10, false)
	if up != 11.00 || dn != 9.00 {
		t.Fatalf("main 10%%: up=%v dn=%v", up, dn)
	}
	up, dn = G1LimitPrices(0.85, 0.10, false)
	if up != 0.94 || dn != 0.77 {
		t.Fatalf("low-price rounding: up=%v dn=%v want 0.94/0.77", up, dn)
	}
	// 主板 ST 实测 10%（task-22 与 EOD 路径统一）：SecurityLimitPct("main", true)=0.10，不再缩窄为 5%
	if lp := SecurityLimitPct("main", true); lp != 0.10 {
		t.Fatalf("SecurityLimitPct(main,ST)=%v want 0.10 (数据实测主板 ST 按 10%% 交易)", lp)
	}
	up, dn = G1LimitPrices(11.00, SecurityLimitPct("main", true), false)
	if up != 12.10 || dn != 9.90 {
		t.Fatalf("main ST 10%%: up=%v dn=%v want 12.10/9.90", up, dn)
	}
	// 创业板/科创板 20%、北交所 30%
	if up, _ := G1LimitPrices(10.00, SecurityLimitPct("gem", true), false); up != 12.00 {
		t.Fatalf("gem up=%v want 12.00", up)
	}
	if up, _ := G1LimitPrices(10.00, SecurityLimitPct("star", false), false); up != 12.00 {
		t.Fatalf("star up=%v want 12.00", up)
	}
	if up, dn := G1LimitPrices(10.00, SecurityLimitPct("bse", false), false); up != 13.00 || dn != 7.00 {
		t.Fatalf("bse up=%v dn=%v want 13/7", up, dn)
	}
	// 无涨跌幅 / pre<=0 → 0,0
	if up, dn := G1LimitPrices(10.00, 0.10, true); up != 0 || dn != 0 {
		t.Fatalf("noLimit should be 0,0: %v %v", up, dn)
	}
	if up, dn := G1LimitPrices(0, 0.10, false); up != 0 || dn != 0 {
		t.Fatalf("pre<=0 should be 0,0: %v %v", up, dn)
	}
	// 无涨跌幅天数：北交所 1 日；沪深 5 日
	if G1NoLimitDays("bse") != 1 || G1NoLimitDays("main") != 5 || G1NoLimitDays("gem") != 5 || G1NoLimitDays("star") != 5 {
		t.Fatalf("noLimitDays mismatch")
	}
}

func TestG1BandFits(t *testing.T) {
	// sh601091 2026-09-24：第 6 个交易日恢复 ±10%；pre 30.00 → 跌停 27.00（收 27.00）
	if !G1BandFits(0, 30.00, 27.00, 27.00, 30.00, 0.10) {
		t.Fatalf("601091 09-24 should fit 10%% band")
	}
	// 第 5 日 -21.01% 不在 10% 带内 → 属无涨跌幅期
	if G1BandFits(0, 37.98, 30.00, 30.00, 37.98, 0.10) {
		t.Fatalf("09-23 -21%% should not fit 10%% band")
	}
	// 通用带拟合数学（5% 带为任意参数测试；本数据集主板 ST 实际用 10% 带，5% 仅历史/假设口径）：
	// pre 10.00 close 10.50 high 10.50 → 5% 带符合；10% 带也符合（5% 波动落在 10% 内）
	if !G1BandFits(0, 10.50, 10.20, 10.50, 10.00, 0.05) {
		t.Fatalf("5%% move should fit 5%% band")
	}
	// 主板 +10% 在 5% 带内不成立、在 10% 带内成立
	if G1BandFits(0, 11.00, 10.50, 11.00, 10.00, 0.05) {
		t.Fatalf("+10%% should not fit 5%% band")
	}
	if !G1BandFits(0, 11.00, 10.50, 11.00, 10.00, 0.10) {
		t.Fatalf("+10%% should fit 10%% band")
	}
}

func TestG1EmotionTemperature(t *testing.T) {
	// 12-16 快照派生：up 1513/down 3943/limit_up 38/amount 1410162689006/prev 1359885068550/6 指数均值 0.324333 → 43
	avg := (-0.15 + 0.32 + 1.29 + 0.0 + 0.386 + 0.1) / 6
	got := G1EmotionTemperature(1513, 3943, 38, avg, 1410162689006, 1359885068550)
	if got != 43 {
		t.Fatalf("12-16 temperature=%d want 43 (avgIndex=%.6f)", got, avg)
	}
	// 边界：极端涨/跌停
	if t0 := G1EmotionTemperature(5000, 0, 120, 4.0, 2e12, 1e12); t0 != 100 {
		t.Fatalf("hot temperature=%d want 100", t0)
	}
	if t1 := G1EmotionTemperature(0, 5000, 0, -4.0, 0.5e12, 1e12); t1 < 0 || t1 > 100 {
		t.Fatalf("cold temperature=%d out of range", t1)
	}
	if med := g1DailyList([]float64{3, 1, 2}); med != 2 {
		t.Fatalf("median odd=%v", med)
	}
	if med := g1DailyList([]float64{1, 2, 3, 4}); med != 2.5 {
		t.Fatalf("median even=%v", med)
	}
}

func TestG1CalendarRules2027(t *testing.T) {
	// 2027：国务院节假日安排（国办发明电〔2026〕10号）工作日休市 18 天；周末调休上班日不开市。
	if len(G1Holidays2027) != 18 {
		t.Fatalf("holidays=%d want 18", len(G1Holidays2027))
	}
	open := 0
	wdHoliday := 0
	for d := time.Date(2027, 1, 1, 0, 0, 0, 0, g1CST()); d.Year() == 2027; d = d.AddDate(0, 0, 1) {
		ds := d.Format("2006-01-02")
		wd := d.Weekday()
		if _, isH := G1Holidays2027[ds]; isH {
			if wd == time.Saturday || wd == time.Sunday {
				t.Fatalf("%s holiday on weekend in map", ds)
			}
			wdHoliday++
			continue
		}
		if wd != time.Saturday && wd != time.Sunday {
			open++
		}
	}
	if open != 243 || wdHoliday != 18 {
		t.Fatalf("2027 open=%d wdHoliday=%d want 243/18", open, wdHoliday)
	}
	for _, ds := range []string{"2027-01-01", "2027-02-05", "2027-02-08", "2027-02-12", "2027-04-05", "2027-05-03", "2027-06-09", "2027-09-15", "2027-10-01", "2027-10-07"} {
		if _, ok := G1Holidays2027[ds]; !ok {
			t.Fatalf("missing holiday %s", ds)
		}
	}
	if _, ok := G1Holidays2027["2027-02-14"]; ok {
		t.Fatalf("2027-02-14 是周日调休上班日（周末仍休市），不应在节假日 map")
	}
	// 临时库跑 UpdateG1Calendar：12-16 有 EOD 快照→open；12-17 open；12-19 周末 closed；2027 共 243 开市；幂等。
	db := g1TestDB(t)
	ctx := context.Background()
	if _, err := db.SQL.Exec(`INSERT INTO mkt_market_snapshot(date,code,name,close,source,captured_at) VALUES('2026-12-16','sh600036','招商银行',40,'sina','2026-12-16 15:35:00')`); err != nil {
		t.Fatalf("seed snapshot: %v", err)
	}
	res, err := UpdateG1Calendar(ctx, db, time.Date(2026, 12, 16, 16, 0, 0, 0, g1CST()))
	if err != nil {
		t.Fatalf("UpdateG1Calendar: %v", err)
	}
	if res.OpenDays2027 != 243 || res.HolidayWorkdays != 18 || res.OpenDays2026Rest != 12 || res.Closed2026Rest != 4 {
		t.Fatalf("calendar summary: 2027 open=%d holiday=%d 2026 open=%d closed=%d", res.OpenDays2027, res.HolidayWorkdays, res.OpenDays2026Rest, res.Closed2026Rest)
	}
	var isOpen int
	if err := db.SQL.QueryRow(`SELECT is_open FROM mkt_trading_calendar WHERE date='2026-12-16'`).Scan(&isOpen); err != nil || isOpen != 1 {
		t.Fatalf("12-16 open=%d err=%v", isOpen, err)
	}
	if err := db.SQL.QueryRow(`SELECT is_open FROM mkt_trading_calendar WHERE date='2027-02-08'`).Scan(&isOpen); err != nil || isOpen != 0 {
		t.Fatalf("2027-02-08 should be closed: open=%d err=%v", isOpen, err)
	}
	if err := db.SQL.QueryRow(`SELECT is_open FROM mkt_trading_calendar WHERE date='2027-02-15'`).Scan(&isOpen); err != nil || isOpen != 1 {
		t.Fatalf("2027-02-15 should be open: open=%d err=%v", isOpen, err)
	}
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_trading_calendar WHERE date LIKE '2027%' AND is_open=1`).Scan(&isOpen); err != nil || isOpen != 243 {
		t.Fatalf("2027 open rows=%d want 243", isOpen)
	}
	// 幂等重跑：不新增/更新
	res2, err := UpdateG1Calendar(ctx, db, time.Date(2026, 12, 16, 16, 5, 0, 0, g1CST()))
	if err != nil {
		t.Fatalf("second UpdateG1Calendar: %v", err)
	}
	if res2.Added != 0 || res2.Updated != 0 {
		t.Fatalf("calendar not idempotent: added=%d updated=%d", res2.Added, res2.Updated)
	}
}

func TestG1AdjFactorFormula(t *testing.T) {
	db := g1TestDB(t)
	ctx := context.Background()
	// 东财事件：code A 2024-01-04 10派2元+10送2（pre_close 10.00 vs prev 12.00 → ratio 1.2）
	if _, err := db.SQL.Exec(`INSERT INTO mkt_corporate_action(code,ex_date,action_type,cash_per_share,share_ratio,record_date,announce_date,source,raw_json)
		VALUES('sh600001','2024-01-04','cash',0.2,0,'2024-01-03','2023-12-20','eastmoney:RPT_SHAREBONUS_DET','[]')`); err != nil {
		t.Fatalf("seed action: %v", err)
	}
	type b struct {
		code, date                   string
		o, h, l, c, pre, v, amt, pct float64
	}
	rows := []b{
		// A：01-02 首根 adj=1；01-03 非事件；01-04 除权 prev=12.00 pre=10.00 close=10.50 pct=5.00；01-05 非事件 close=10.80 pct=2.857（pre=10.50）
		{"sh600001", "2024-01-02", 10.0, 12.0, 10.0, 12.0, 11.8, 100000, 1000, 0},
		{"sh600001", "2024-01-03", 11.8, 12.0, 11.7, 12.0, 12.0, 100000, 1200, 0},
		{"sh600001", "2024-01-04", 10.2, 10.8, 10.1, 10.5, 10.0, 200000, 2100, 5.0},
		{"sh600001", "2024-01-05", 10.5, 10.9, 10.4, 10.8, 10.5, 100000, 1080, 2.857},
		// B：02-01 首根→02-02 除权（EM 未命中，来自重整转增）prev=8.00 pre=5.00 close=5.25 pct=5.00；02-05 非事件
		{"sz000002", "2024-02-01", 8.0, 8.2, 7.9, 8.0, 8.0, 50000, 400, 0},
		{"sz000002", "2024-02-02", 5.1, 5.3, 5.0, 5.25, 5.0, 80000, 420, 5.0},
		{"sz000002", "2024-02-05", 5.25, 5.4, 5.2, 5.35, 5.25, 60000, 320, 1.905},
		// C：ratio<1（pre_close>prev_close）：prev 10.00，pre 10.10，close 10.20，pct=0.990
		{"sh600003", "2024-03-01", 10.0, 10.0, 10.0, 10.0, 10.0, 10000, 100, 0},
		{"sh600003", "2024-03-04", 10.1, 10.25, 10.05, 10.2, 10.1, 10000, 101, 0.99},
		// D：pre_close 缺失(0) 的记录 → 不调整 + anomaly
		{"sh600004", "2024-04-01", 10.0, 10.0, 10.0, 10.0, 10.0, 10000, 100, 0},
		{"sh600004", "2024-04-02", 10.0, 10.5, 9.9, 10.4, 0, 12000, 124, 4.0},
	}
	for _, r := range rows {
		if _, err := db.SQL.Exec(`INSERT INTO mkt_daily_bar(code,date,open,high,low,close,pre_close,volume,amount,pct_chg,adj_factor,is_final,source,fetched_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,1,1,'sohu','2026-12-16 13:00:00')`, r.code, r.date, r.o, r.h, r.l, r.c, r.pre, r.v, r.amt, r.pct); err != nil {
			t.Fatalf("seed bar %s %s: %v", r.code, r.date, err)
		}
	}
	sum, err := BuildAdjFactors(ctx, AdjOptions{DB: db, Start: "2024-01-01", End: "2024-04-30", WriteQFQ: true,
		Now: func() time.Time { return time.Date(2026, 12, 16, 17, 0, 0, 0, g1CST()) }})
	if err != nil {
		t.Fatalf("BuildAdjFactors: %v", err)
	}
	if sum.Codes != 4 || sum.Bars != 11 || sum.Events != 3 {
		t.Fatalf("summary codes=%d bars=%d events=%d want 4/11/3", sum.Codes, sum.Bars, sum.Events)
	}
	if sum.EMMatched != 1 || sum.EMUnmatched != 2 || sum.RatioLt1 != 1 || sum.AnomalyTotal != 2 {
		t.Fatalf("summary matched=%d unmatched=%d ratioLt1=%d anomalies=%d want 1/2/1/2", sum.EMMatched, sum.EMUnmatched, sum.RatioLt1, sum.AnomalyTotal)
	}
	if sum.ReturnDiffOver != 0 || sum.MaxReturnDiff > 0.05 {
		t.Fatalf("return identity broken: maxDiff=%.4f over=%d", sum.MaxReturnDiff, sum.ReturnDiffOver)
	}
	// A：adj = 1,1,1.2,1.2；qfq_factor（as-of 01-05, lastAdj=1.2）= 1/1.2, 1/1.2, 1, 1
	checkAdj := func(code, date string, want float64, wantVer int) {
		t.Helper()
		var adj float64
		var ver int
		if err := db.SQL.QueryRow(`SELECT adj_factor,verified FROM mkt_adj_factor WHERE code=? AND date=?`, code, date).Scan(&adj, &ver); err != nil {
			t.Fatalf("adj %s %s: %v", code, date, err)
		}
		if !near(adj, want, 1e-6) || ver != wantVer {
			t.Fatalf("adj %s %s = %.8f ver=%d want %.6f ver=%d", code, date, adj, ver, want, wantVer)
		}
	}
	checkAdj("sh600001", "2024-01-02", 1.0, 1) // 无事件（首根）
	checkAdj("sh600001", "2024-01-03", 1.0, 1)
	checkAdj("sh600001", "2024-01-04", 1.2, 1) // 命中东财 → verified=1
	checkAdj("sh600001", "2024-01-05", 1.2, 1)
	checkAdj("sz000002", "2024-02-01", 1.0, 1)
	checkAdj("sz000002", "2024-02-02", 1.6, 0) // 8/5；EM 未命中 → verified=0 并累计
	checkAdj("sz000002", "2024-02-05", 1.6, 0)
	checkAdj("sh600003", "2024-03-04", 0.990099, 0) // ratio 10.00/10.10；未命中 EM
	checkAdj("sh600004", "2024-04-02", 1.0, 1)      // pre<=0：不调整；anomaly
	// 回填 mkt_daily_bar.adj_factor
	checkBarAdj := func(code, date string, want float64) {
		t.Helper()
		var adj float64
		if err := db.SQL.QueryRow(`SELECT adj_factor FROM mkt_daily_bar WHERE code=? AND date=?`, code, date).Scan(&adj); err != nil {
			t.Fatalf("bar adj: %v", err)
		}
		if !near(adj, want, 1e-6) {
			t.Fatalf("bar adj %s %s = %.8f want %.6f", code, date, adj, want)
		}
	}
	checkBarAdj("sh600001", "2024-01-04", 1.2)
	checkBarAdj("sz000002", "2024-02-02", 1.6)
	checkBarAdj("sh600003", "2024-03-04", 0.990099)
	checkBarAdj("sh600004", "2024-04-02", 1.0)
	// 前复权表：A 01-02 close = 12*(1/1.2)=10.00；01-04 close = 10.5；量=raw/qf：01-02 100000/(1/1.2)=120000
	var qc, qv float64
	if err := db.SQL.QueryRow(`SELECT close,volume FROM mkt_daily_bar_qfq WHERE code='sh600001' AND date='2024-01-02'`).Scan(&qc, &qv); err != nil {
		t.Fatalf("qfq row: %v", err)
	}
	if !near(qc, 10.0, 1e-9) || !near(qv, 120000, 1e-6) {
		t.Fatalf("qfq A 01-02 close=%.6f vol=%.2f want 10.0/120000", qc, qv)
	}
	// 除权日连续性：A 01-03→01-04 qfq 收益 = 10.5/10.0-1 = 5.00% = pct_chg；raw 收益 = 10.5/12-1 = -12.5%
	var q3, q4 float64
	_ = db.SQL.QueryRow(`SELECT close FROM mkt_daily_bar_qfq WHERE code='sh600001' AND date='2024-01-03'`).Scan(&q3)
	_ = db.SQL.QueryRow(`SELECT close FROM mkt_daily_bar_qfq WHERE code='sh600001' AND date='2024-01-04'`).Scan(&q4)
	if !near((q4/q3-1)*100, 5.0, 1e-6) {
		t.Fatalf("qfq continuity: %.6f%% want 5.0%%", (q4/q3-1)*100)
	}
	// B 除权日：02-01 qfq close = 8.0/1.6 = 5.0；02-02 qfq close = 5.25 → +5.00%
	var b1, b2 float64
	_ = db.SQL.QueryRow(`SELECT close FROM mkt_daily_bar_qfq WHERE code='sz000002' AND date='2024-02-01'`).Scan(&b1)
	_ = db.SQL.QueryRow(`SELECT close FROM mkt_daily_bar_qfq WHERE code='sz000002' AND date='2024-02-02'`).Scan(&b2)
	if !near(b1, 5.0, 1e-9) || !near((b2/b1-1)*100, 5.0, 1e-6) {
		t.Fatalf("B qfq continuity: b1=%.6f ret=%.6f%% want 5.0/5.0%%", b1, (b2/b1-1)*100)
	}
	// 幂等重跑：结果不变
	sum2, err := BuildAdjFactors(ctx, AdjOptions{DB: db, Start: "2024-01-01", End: "2024-04-30", WriteQFQ: true})
	if err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	if sum2.Events != sum.Events || sum2.AdjRows != sum.AdjRows || sum2.QFQRows != sum.QFQRows {
		t.Fatalf("not idempotent: %+v vs %+v", sum2, sum)
	}
	checkAdj("sh600001", "2024-01-04", 1.2, 1)
}

func TestG1ActionsIngestAndMapping(t *testing.T) {
	// 代码映射
	cases := []struct {
		row  map[string]any
		want string
		ok   bool
	}{
		{map[string]any{"SECURITY_CODE": "600519"}, "sh600519", true},
		{map[string]any{"SECURITY_CODE": "002594"}, "sz002594", true},
		{map[string]any{"SECURITY_CODE": "300750"}, "sz300750", true},
		{map[string]any{"SECURITY_CODE": "688498"}, "sh688498", true},
		{map[string]any{"SECURITY_CODE": "920002"}, "bj920002", true},
		{map[string]any{"SECURITY_CODE": float64(2594)}, "sz002594", true},
		{map[string]any{"SECUCODE": "000001.SZ"}, "sz000001", true},
		{map[string]any{"SECURITY_CODE": "900901"}, "", false}, // B 股不在 A 股规则内
		{map[string]any{"SECURITY_CODE": "123456"}, "", false},
	}
	for _, c := range cases {
		got, ok := emCodeFromRow(c.row)
		if got != c.want || ok != c.ok {
			t.Fatalf("emCodeFromRow(%v)=(%q,%v) want (%q,%v)", c.row, got, ok, c.want, c.ok)
		}
	}
	db := g1TestDB(t)
	ctx := context.Background()
	raw := &emActionsRaw{Count: 8, Pages: 1, Rows: []map[string]any{
		{"SECURITY_CODE": "600519", "EX_DIVIDEND_DATE": "2025-06-26 00:00:00", "PRETAX_BONUS_RMB": 276.73, "BONUS_IT_RATIO": nil, "EQUITY_RECORD_DATE": "2025-06-25 00:00:00", "NOTICE_DATE": "2025-06-19 00:00:00", "IMPL_PLAN_PROFILE": "10派276.73元"},
		{"SECURITY_CODE": "600519", "EX_DIVIDEND_DATE": "2025-06-26 00:00:00", "PRETAX_BONUS_RMB": 276.73, "BONUS_IT_RATIO": nil, "EQUITY_RECORD_DATE": "2025-06-25 00:00:00", "NOTICE_DATE": "2025-06-19 00:00:00", "IMPL_PLAN_PROFILE": "10派276.73元"}, // 完全重复
		{"SECURITY_CODE": "002594", "EX_DIVIDEND_DATE": "2025-07-29 00:00:00", "PRETAX_BONUS_RMB": 39.74, "BONUS_IT_RATIO": 20, "EQUITY_RECORD_DATE": "2025-07-28 00:00:00", "NOTICE_DATE": "2025-07-22 00:00:00"},
		{"SECURITY_CODE": "300750", "EX_DIVIDEND_DATE": "2025-08-20 00:00:00", "PRETAX_BONUS_RMB": nil, "BONUS_IT_RATIO": 4, "EQUITY_RECORD_DATE": "2025-08-19 00:00:00", "NOTICE_DATE": "2025-08-13 00:00:00"},
		{"SECURITY_CODE": "600036", "EX_DIVIDEND_DATE": "2023-12-31 00:00:00", "PRETAX_BONUS_RMB": 1.0}, // 区间外
		{"SECURITY_CODE": "900901", "EX_DIVIDEND_DATE": "2025-01-02 00:00:00", "PRETAX_BONUS_RMB": 1.0}, // 未映射
	}}
	sum, err := g1IngestActions(ctx, db, raw, "2024-01-02", "2026-12-15", "2026-12-16 17:00:00")
	if err != nil {
		t.Fatalf("g1IngestActions: %v", err)
	}
	if sum.DedupRows != 5 || sum.DuplicateDropped != 1 || sum.OutOfRangeRows != 1 || sum.UnmappedRows != 1 {
		t.Fatalf("counts dedup=%d dup=%d out=%d unmapped=%d want 5/1/1/1", sum.DedupRows, sum.DuplicateDropped, sum.OutOfRangeRows, sum.UnmappedRows)
	}
	if sum.Events != 3 || sum.CashEvents != 2 || sum.BonusEvents != 2 || sum.BothEvents != 1 || sum.ActionRows != 4 {
		t.Fatalf("events=%d cash=%d bonus=%d both=%d rows=%d want 3/2/2/1/4", sum.Events, sum.CashEvents, sum.BonusEvents, sum.BothEvents, sum.ActionRows)
	}
	// 600519 cash 276.73/10=27.673；002594 both：cash 3.974 + bonus 2.0；300750 bonus only 0.4
	var cash, ratio float64
	var rawJSON, rec, ann string
	if err := db.SQL.QueryRow(`SELECT cash_per_share,share_ratio,raw_json,record_date,announce_date FROM mkt_corporate_action WHERE code='sh600519' AND ex_date='2025-06-26' AND action_type='cash'`).Scan(&cash, &ratio, &rawJSON, &rec, &ann); err != nil {
		t.Fatalf("600519 row: %v", err)
	}
	if !near(cash, 27.673, 1e-9) || ratio != 0 || rec != "2025-06-25" || ann != "2025-06-19" {
		t.Fatalf("600519 cash=%v ratio=%v rec=%s ann=%s", cash, ratio, rec, ann)
	}
	var rawArr []map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &rawArr); err != nil || len(rawArr) != 1 {
		t.Fatalf("raw_json dedupe: len=%d err=%v", len(rawArr), err)
	}
	if err := db.SQL.QueryRow(`SELECT cash_per_share,share_ratio FROM mkt_corporate_action WHERE code='sz002594' AND ex_date='2025-07-29' AND action_type='cash'`).Scan(&cash, &ratio); err != nil || !near(cash, 3.974, 1e-9) || ratio != 0 {
		t.Fatalf("002594 cash: %v %v err=%v", cash, ratio, err)
	}
	if err := db.SQL.QueryRow(`SELECT cash_per_share,share_ratio FROM mkt_corporate_action WHERE code='sz002594' AND ex_date='2025-07-29' AND action_type='bonus'`).Scan(&cash, &ratio); err != nil || cash != 0 || !near(ratio, 2.0, 1e-9) {
		t.Fatalf("002594 bonus: %v %v err=%v", cash, ratio, err)
	}
	if err := db.SQL.QueryRow(`SELECT cash_per_share,share_ratio FROM mkt_corporate_action WHERE code='sz300750' AND ex_date='2025-08-20' AND action_type='bonus'`).Scan(&cash, &ratio); err != nil || !near(ratio, 0.4, 1e-9) {
		t.Fatalf("300750 bonus: %v %v err=%v", cash, ratio, err)
	}
	// 幂等重跑：行数不变
	if _, err := g1IngestActions(ctx, db, raw, "2024-01-02", "2026-12-15", "2026-12-16 17:05:00"); err != nil {
		t.Fatalf("re-ingest: %v", err)
	}
	if n := g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_corporate_action`); n != 4 {
		t.Fatalf("corporate_action rows=%d want 4", n)
	}
}

func TestG1CollectActionsFakeHTTP(t *testing.T) {
	pages := map[string][]map[string]any{
		"1": {
			{"SECURITY_CODE": "600036", "EX_DIVIDEND_DATE": "2025-07-11 00:00:00", "PRETAX_BONUS_RMB": 20.0, "BONUS_IT_RATIO": nil},
			{"SECURITY_CODE": "002594", "EX_DIVIDEND_DATE": "2025-07-29 00:00:00", "PRETAX_BONUS_RMB": 39.74, "BONUS_IT_RATIO": 20},
		},
		"2": {
			{"SECURITY_CODE": "300750", "EX_DIVIDEND_DATE": "2025-04-22 00:00:00", "PRETAX_BONUS_RMB": 45.53, "BONUS_IT_RATIO": nil},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("pageNumber")
		if r.URL.Query().Get("reportName") != G1ActionsReport {
			http.Error(w, "bad report", 400)
			return
		}
		rows, ok := pages[p]
		if !ok {
			http.Error(w, "no page", 400)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "result": map[string]any{"pages": 2, "count": 3, "data": rows}})
	}))
	defer srv.Close()
	db := g1TestDB(t)
	ctx := context.Background()
	outDir := t.TempDir()
	res, err := CollectActions(ctx, ActionsOptions{DB: db, From: "2024-01-02", To: "2026-12-15", OutDir: outDir, BaseURL: srv.URL, QPS: 1000,
		Sleep: func(time.Duration) {}, Now: func() time.Time { return time.Date(2026, 12, 16, 17, 0, 0, 0, g1CST()) }})
	if err != nil {
		t.Fatalf("CollectActions: %v", err)
	}
	if res.Pages != 2 || res.RawRows != 3 || res.Events != 3 || res.ActionRows != 4 || res.CashEvents != 3 || res.BonusEvents != 1 || res.BothEvents != 1 {
		t.Fatalf("summary: %+v", res)
	}
	if res.RawSHA256 == "" || res.RawFile == "" {
		t.Fatalf("missing raw evidence")
	}
	// data_ingest_run 记录
	var n int
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM data_ingest_run WHERE dataset='corporate_action' AND status='ok'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("ingest run rows=%d err=%v", n, err)
	}
	// 离线重放（--from-json 等价）：同结果、raw 文件含 imported_from/sha
	res2, err := CollectActions(ctx, ActionsOptions{DB: db, From: "2024-01-02", To: "2026-12-15", OutDir: t.TempDir(), FromJSON: res.RawFile})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if res2.Method != "import-json" || res2.Events != res.Events || res2.ActionRows != res.ActionRows || res2.ImportedSHA256 != res.RawSHA256 {
		t.Fatalf("import summary: %+v", res2)
	}
}

func TestG1DatasetAndG1ManifestDigest(t *testing.T) {
	// DatasetManifest canonical digest 与 pkg/research 规则一致：置空 snapshot_id/manifest_sha256 后 JSON SHA-256。
	dsm := DatasetManifest{
		Schema: G1DatasetSchema, BuiltAt: "2026-12-16 17:00:00 +0800", Source: "test", SourceDB: "data/research.db",
		SourceDBSIZE: 123, SourceDBSHA256: "abc", IndexCode: G1IndexCode, Codes: append([]string(nil), G1CorePool...),
		StartDate: "2024-01-02", EndDate: "2026-12-15", TradingDays: 715, BarsPerCode: 715, IndexRows: 715, TotalRows: 10725,
		Adjustment: G1DatasetAdjustment, AdjMethod: G1DatasetAdjMethod, PriceDecimals: 4, VolumeUnit: G1VolumeUnit,
		QFQBarsFile: "bars_qfq.json", RawBarsFile: "bars_raw.json", AdjFactorsFile: "adj_factors.json", ExRightsFile: "exrights_events.json",
		ExRights: []ExRightEvent{{Code: "sz002594", Date: "2025-07-29", PrevClose: 337, PreClose: 111.01, Ratio: 3.035763}},
		Quality:  QualityReport{RowsChecked: 10725, TotalRows: 10725, CodeCount: 15, TradingDays: 715, GapTolerance: 0.05, Warnings: []string{}},
		Notes:    []string{"n"},
	}
	d1, err := g1DatasetManifestDigest(dsm)
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	dsm.ManifestSHA256 = d1
	dsm.SnapshotID = "ds-20261216-" + d1[:8]
	b, _ := json.Marshal(dsm)
	var back DatasetManifest
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	d2, _ := g1DatasetManifestDigest(back)
	if d1 != d2 {
		t.Fatalf("dataset digest not stable: %s vs %s", d1, d2)
	}
	// 修改任一字段 → digest 变化
	back.TotalRows++
	if d3, _ := g1DatasetManifestDigest(back); d3 == d1 {
		t.Fatalf("digest should change when content changes")
	}
	// G1Manifest 同规则
	m := G1Manifest{Schema: G1SnapshotSchema, AsOfTradeDate: G1AsOfDate, CoverageStart: G1StartDate, CoverageEnd: G1AsOfDate,
		BuiltAt: "2026-12-16 17:05:00 +0800", Generator: "test", DatasetManifestSHA256: d1, DatasetSnapshotID: dsm.SnapshotID,
		CorePool: append([]string(nil), G1CorePool...), IndexCode: G1IndexCode, AdjMethod: G1AdjMethod, QFQAsOf: G1QFQAsOf,
		Coverage: G1Coverage{DailyBarRows: 3844746}, Tables: []G1Table{{Name: "mkt_daily_bar", Role: "frozen", Rows: 3844746, SHA256: "x"}},
		Checks: []G1QualityCheck{{ID: "x", Status: "pass"}}, Overall: "pass"}
	md1, err := g1ManifestDigest(m)
	if err != nil {
		t.Fatalf("g1 digest: %v", err)
	}
	m.ManifestSHA256 = md1
	m.SnapshotID = G1SnapshotPrefix + md1[:8]
	mb, _ := json.Marshal(m)
	var mbBack G1Manifest
	if err := json.Unmarshal(mb, &mbBack); err != nil {
		t.Fatalf("unmarshal g1: %v", err)
	}
	md2, _ := g1ManifestDigest(mbBack)
	if md1 != md2 {
		t.Fatalf("g1 digest not stable")
	}
	if mbBack.SnapshotID != "ds-20261216-"+md2[:8] {
		t.Fatalf("snapshot id prefix mismatch")
	}
	if role := g1TableRole("mkt_market_snapshot"); role != "forward" {
		t.Fatalf("forward role=%s", role)
	}
	if role := g1TableRole("mkt_daily_bar"); role != "frozen" {
		t.Fatalf("frozen role=%s", role)
	}
	if role := g1TableRole("data_ingest_run"); role != "governance" {
		t.Fatalf("governance role=%s", role)
	}
}

func TestG1HashTableDeterministic(t *testing.T) {
	db := g1TestDB(t)
	ctx := context.Background()
	if _, err := db.SQL.Exec(`INSERT INTO mkt_trading_calendar(date,is_open,note,source,updated_at) VALUES
		('2026-12-16',1,'','eod-snapshot+weekday','t'),('2026-12-17',1,'','inferred','t'),('2026-12-19',0,'weekend','inferred','t')`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	n1, h1, err := g1HashTable(ctx, db, "mkt_trading_calendar")
	if err != nil || n1 != 3 {
		t.Fatalf("hash1: n=%d err=%v", n1, err)
	}
	n2, h2, err := g1HashTable(ctx, db, "mkt_trading_calendar")
	if err != nil || n2 != 3 || h1 != h2 {
		t.Fatalf("hash not deterministic: %s vs %s", h1, h2)
	}
	if _, err := db.SQL.Exec(`UPDATE mkt_trading_calendar SET note='changed' WHERE date='2026-12-16'`); err != nil {
		t.Fatalf("update: %v", err)
	}
	_, h3, _ := g1HashTable(ctx, db, "mkt_trading_calendar")
	if h3 == h1 {
		t.Fatalf("hash should change after content change")
	}
	if enc := g1ValueEncode(float64(1.5)); enc != "F1.5" {
		t.Fatalf("value encode float: %q", enc)
	}
	if enc := g1ValueEncode(nil); enc != "N" {
		t.Fatalf("value encode nil: %q", enc)
	}
}

func TestG1StatusRulesSmallFixture(t *testing.T) {
	db := g1TestDB(t)
	ctx := context.Background()
	// 小日历（2024-01-02..2024-01-09 的 6 个开市日；其余为非开市或用不到）
	dates := []string{"2024-01-02", "2024-01-03", "2024-01-04", "2024-01-05", "2024-01-08", "2024-01-09"}
	for _, d := range dates {
		if _, err := db.SQL.Exec(`INSERT INTO mkt_trading_calendar(date,is_open,note,source,updated_at) VALUES(?,1,'','test','t')`, d); err != nil {
			t.Fatalf("cal: %v", err)
		}
	}
	// A：主板，当前 ST=1，2024-01-02 前上市（首根=01-02），按实测 10% 板块带（ST 不缩窄带，task-22 统一）
	//   01-03 +10%（10.00→11.00）→ limit=10%、limit_up=11.00；01-04 缺 bar → 停牌；
	//   01-05 +5%（11.00→11.55）→ 10% 带下 limit_up=12.10、limit_down=9.90（is_st 记为 1，confidence=approx:st_flag_only）
	// B：创业板，2024-01-03 上市新股：01-03/01-04/01-05/01-08/01-09 前 5 日无涨跌幅（+30% 也算 no_limit）
	// C：主板 2024-01-03 上市，01-03 第 1 日 +15% 无涨跌幅；01-09 第 5 日 +10% 仍无涨跌幅
	if _, err := db.SQL.Exec(`INSERT INTO mkt_security(code,code6,exchange,board,name,status,is_st,limit_pct,source,updated_at) VALUES
		('sh600001','600001','sh','main','A股','listed',1,0.05,'test','t'),
		('sz300001','300001','sz','gem','B股','listed',0,0.20,'test','t'),
		('sh600002','600002','sh','main','C股','listed',0,0.10,'test','t')`); err != nil {
		t.Fatalf("sec: %v", err)
	}
	seedBar := func(code, date string, o, h, l, c, pre, pct float64) {
		t.Helper()
		if _, err := db.SQL.Exec(`INSERT INTO mkt_daily_bar(code,date,open,high,low,close,pre_close,volume,amount,pct_chg,adj_factor,is_final,source,fetched_at)
			VALUES(?,?,?,?,?,?,?,1000000,?,?,1,1,'sohu','t')`, code, date, o, h, l, c, pre, c*500000.0, pct); err != nil {
			t.Fatalf("bar %s %s: %v", code, date, err)
		}
	}
	seedBar("sh600001", "2024-01-02", 10.0, 10.0, 10.0, 10.0, 10.0, 0)
	seedBar("sh600001", "2024-01-03", 10.0, 11.0, 9.9, 11.0, 10.0, 10.0)
	// 01-04 缺 bar
	seedBar("sh600001", "2024-01-05", 11.1, 11.55, 11.0, 11.55, 11.0, 5.0)
	seedBar("sh600001", "2024-01-08", 11.55, 11.7, 11.4, 11.6, 11.55, 0.43)
	seedBar("sh600001", "2024-01-09", 11.6, 11.7, 11.5, 11.6, 11.6, 0.0)
	// B：创业板新股 01-03 上市，前 5 日无涨跌幅
	seedBar("sz300001", "2024-01-03", 20.0, 26.0, 18.0, 25.0, 20.0, 25.0)
	seedBar("sz300001", "2024-01-04", 25.0, 30.0, 24.0, 30.0, 25.0, 20.0)
	seedBar("sz300001", "2024-01-05", 30.0, 36.0, 29.0, 36.0, 30.0, 20.0)
	seedBar("sz300001", "2024-01-08", 36.0, 40.0, 30.0, 31.0, 36.0, -13.89)
	seedBar("sz300001", "2024-01-09", 31.0, 32.0, 28.0, 29.0, 31.0, -6.45)
	// C：主板新股 01-03 上市
	seedBar("sh600002", "2024-01-03", 12.0, 14.0, 11.0, 13.8, 12.0, 15.0)
	seedBar("sh600002", "2024-01-04", 13.8, 14.5, 13.5, 14.0, 13.8, 1.45)
	seedBar("sh600002", "2024-01-05", 14.0, 14.5, 13.8, 14.2, 14.0, 1.43)
	seedBar("sh600002", "2024-01-08", 14.2, 14.6, 14.0, 14.3, 14.2, 0.70)
	seedBar("sh600002", "2024-01-09", 14.3, 15.73, 14.2, 15.73, 14.3, 10.0) // 第 5 日 +10% 仍无涨跌幅
	sum, err := BuildSecurityStatus(ctx, StatusOptions{DB: db})
	if err != nil {
		t.Fatalf("BuildSecurityStatus: %v", err)
	}
	// A：01-03 推断 10% 带（is_st=0, limit_pct=0.10, limit_up=11.00）
	var isST, noLimit, susp int
	var limPct, upP, dnP float64
	var listDays int
	var conf string
	get := func(code, date string) {
		t.Helper()
		if err := db.SQL.QueryRow(`SELECT is_st,no_limit,is_suspended,limit_pct,limit_up_price,limit_down_price,list_days,confidence FROM mkt_security_status WHERE code=? AND date=?`, code, date).
			Scan(&isST, &noLimit, &susp, &limPct, &upP, &dnP, &listDays, &conf); err != nil {
			t.Fatalf("status %s %s: %v", code, date, err)
		}
	}
	get("sh600001", "2024-01-03")
	if isST != 1 || limPct != 0.10 || !near(upP, 11.00, 1e-9) || !near(dnP, 9.00, 1e-9) || conf != "approx:st_flag_only" {
		t.Fatalf("A 01-03: isST=%v limPct=%v up=%v dn=%v conf=%s", isST, limPct, upP, dnP, conf)
	}
	get("sh600001", "2024-01-04")
	if susp != 1 || upP != 0 || conf != "inferred:suspended_no_bar" {
		t.Fatalf("A 01-04 suspended: susp=%v up=%v conf=%s", susp, upP, conf)
	}
	get("sh600001", "2024-01-05")
	if isST != 1 || limPct != 0.10 || !near(upP, 12.10, 1e-9) || !near(dnP, 9.90, 1e-9) || conf != "approx:st_flag_only" {
		t.Fatalf("A 01-05: isST=%v limPct=%v up=%v dn=%v conf=%s", isST, limPct, upP, dnP, conf)
	}
	// B：创业板新股 01-03..01-09（前 5 日）均 no_limit=1、limit 0、list_days 1..5；01-09 第 5 日仍无限制
	get("sz300001", "2024-01-03")
	if noLimit != 1 || limPct != 0 || upP != 0 || listDays != 1 || conf != "observed:new_listing_no_limit" {
		t.Fatalf("B 01-03: noLimit=%v limPct=%v up=%v days=%d conf=%s", noLimit, limPct, upP, listDays, conf)
	}
	get("sz300001", "2024-01-09")
	if noLimit != 1 || listDays != 5 {
		t.Fatalf("B 01-09: noLimit=%v days=%d want 1/5", noLimit, listDays)
	}
	// C：主板新股 01-09 第 5 日仍无限制
	get("sh600002", "2024-01-09")
	if noLimit != 1 || listDays != 5 || upP != 0 {
		t.Fatalf("C 01-09: noLimit=%v days=%d up=%v", noLimit, listDays, upP)
	}
	// 行数：A 6 行 + B 5 行 + C 5 行 = 16；bar 13 行；停牌 3 行（A 01-04，B/C 01-02 未上市不计）
	if sum.Rows != 16 || sum.Bars != 15 || sum.SuspendedRows != 1 {
		t.Fatalf("rows=%d bars=%d susp=%d want 16/15/1", sum.Rows, sum.Bars, sum.SuspendedRows)
	}
	// 幂等重跑
	sum2, err := BuildSecurityStatus(ctx, StatusOptions{DB: db})
	if err != nil || sum2.Rows != sum.Rows {
		t.Fatalf("status rebuild: rows=%d err=%v", sum2.Rows, err)
	}
}

func TestG1DG06ClassifySmallFixture(t *testing.T) {
	db := g1TestDB(t)
	ctx := context.Background()
	for i, d := range []string{"2024-01-02", "2024-01-03", "2024-01-04", "2024-01-05", "2024-01-08", "2024-01-09", "2024-01-10", "2024-01-11", "2024-01-12", "2024-01-15", "2024-01-16", "2024-01-17"} {
		_ = i
		if _, err := db.SQL.Exec(`INSERT INTO mkt_trading_calendar(date,is_open,note,source,updated_at) VALUES(?,1,'','test','t')`, d); err != nil {
			t.Fatalf("cal: %v", err)
		}
	}
	if _, err := db.SQL.Exec(`INSERT INTO mkt_security(code,code6,exchange,board,name,status,is_st,limit_pct,source,updated_at) VALUES
		('sh600001','600001','sh','main','X','listed',0,0.1,'t','t'),
		('sh600002','600002','sh','main','Y','listed',0,0.1,'t','t'),
		('sh600003','600003','sh','main','Z','listed',0,0.1,'t','t')`); err != nil {
		t.Fatalf("sec: %v", err)
	}
	if _, err := db.SQL.Exec(`INSERT INTO mkt_corporate_action(code,ex_date,action_type,cash_per_share,share_ratio,source,raw_json) VALUES('sh600002','2024-01-04','bonus',0,1.0,'eastmoney:RPT_SHAREBONUS_DET','[]')`); err != nil {
		t.Fatalf("action: %v", err)
	}
	seed := func(code, date string, close, pre, pct, adj float64) {
		t.Helper()
		if _, err := db.SQL.Exec(`INSERT INTO mkt_daily_bar(code,date,open,high,low,close,pre_close,volume,amount,pct_chg,adj_factor,is_final,source,fetched_at)
			VALUES(?,?,?,?,?,?,?,1000000,1000000,?,?,1,'sohu','t')`, code, date, close, close, close, close, pre, pct, adj); err != nil {
			t.Fatalf("bar %s %s: %v", code, date, err)
		}
	}
	// 新股 X：01-02 首日 +50%（无 prev，不算跳变）；01-03 第 2 日 +60% → new_listing_no_limit
	seed("sh600001", "2024-01-02", 10.0, 8.0, 25.0, 1)
	seed("sh600001", "2024-01-03", 16.0, 10.0, 60.0, 1)
	seed("sh600001", "2024-01-04", 16.2, 16.0, 1.25, 1)
	seed("sh600001", "2024-01-05", 16.3, 16.2, 0.62, 1)
	seed("sh600001", "2024-01-08", 16.4, 16.3, 0.61, 1)
	seed("sh600001", "2024-01-09", 16.5, 16.4, 0.61, 1)
	seed("sh600001", "2024-01-10", 16.6, 16.5, 0.61, 1)
	seed("sh600001", "2024-01-11", 16.7, 16.6, 0.6, 1)
	seed("sh600001", "2024-01-12", 16.8, 16.7, 0.6, 1)
	seed("sh600001", "2024-01-15", 16.9, 16.8, 0.6, 1)
	// 除权 Y：01-03 15.00 → 01-04 pre 8.00（15/8=1.875），close 8.50（raw -43.3%）→ EM 命中
	seed("sh600002", "2024-01-02", 15.0, 15.0, 0, 1)
	seed("sh600002", "2024-01-03", 15.0, 15.0, 0, 1)
	seed("sh600002", "2024-01-04", 8.5, 8.0, 6.25, 1.875)
	// 未解释 Z：01-02 10.00 → 01-03 +40%（无除权、非新股、第 2 日但主板非首 5 日？首根=01-02 且 01-03 是第 2 日 → 属新股 no_limit！）
	// 为构造 unresolved：让 Z 首根=01-02，前 5 日走平，01-11（第 8 日）跳 +40%。
	seed("sh600003", "2024-01-02", 10.0, 10.0, 0, 1)
	seed("sh600003", "2024-01-03", 10.0, 10.0, 0, 1)
	seed("sh600003", "2024-01-04", 10.0, 10.0, 0, 1)
	seed("sh600003", "2024-01-05", 10.0, 10.0, 0, 1)
	seed("sh600003", "2024-01-08", 10.0, 10.0, 0, 1)
	seed("sh600003", "2024-01-09", 10.0, 10.0, 0, 1)
	seed("sh600003", "2024-01-10", 10.0, 10.0, 0, 1)
	seed("sh600003", "2024-01-11", 14.0, 10.0, 40.0, 1)
	sum, err := ClassifyDG06Jumps(ctx, db)
	if err != nil {
		t.Fatalf("ClassifyDG06Jumps: %v", err)
	}
	if sum.Counts["new_listing_no_limit"] != 1 || sum.Counts["ex_rights_em_matched"] != 1 || sum.Counts["unresolved"] != 1 {
		t.Fatalf("counts=%v", sum.Counts)
	}
	if sum.Total != 3 || len(sum.Unresolved) != 1 || sum.Unresolved[0].Code != "sh600003" {
		t.Fatalf("total=%d unresolved=%+v", sum.Total, sum.Unresolved)
	}
	for _, j := range sum.Jumps {
		if j.Code == "sh600002" && (j.Ratio != 1.875 || j.AdjRet < 6.2 || j.AdjRet > 6.3) {
			t.Fatalf("ex-rights Y: ratio=%v adjRet=%v", j.Ratio, j.AdjRet)
		}
		if j.Code == "sh600001" && j.Class != "new_listing_no_limit" {
			t.Fatalf("new listing X class=%s", j.Class)
		}
	}
}

func TestG1EmotionRegressionHelper(t *testing.T) {
	// 用 12-16 快照数据（仅 6 行夹具）校验 g1Regress1216 聚合逻辑与 g1CheckLimitPool1216 的边界。
	db := g1TestDB(t)
	ctx := context.Background()
	// 12-16 snapshot：2 只涨停(1 只首板+1 只 2 板)、1 只炸板、1 只平、1 只停牌
	ins := func(code string, pct, close, amt float64, halt, lu, ld, br int) {
		t.Helper()
		if _, err := db.SQL.Exec(`INSERT INTO mkt_market_snapshot(date,code,name,close,prev_close,pct,amount,is_halt,limit_up,limit_down,broken,source,captured_at)
			VALUES('2026-12-16',?,?,?,?,?,?,?,?,?,?,'sina','t')`, code, code, close, close, pct, amt, halt, lu, ld, br); err != nil {
			t.Fatalf("snap: %v", err)
		}
	}
	ins("sh600001", 10.0, 11.0, 1000, 0, 1, 0, 0) // 12-15 已涨停（连板 1）→ 12-16 2 板
	ins("sh600002", -10.0, 9.0, 2000, 0, 0, 1, 0)
	ins("sh600003", 2.0, 10.2, 3000, 0, 0, 0, 1) // 炸板；12-15 涨停（连板 1）→ broken board=1
	ins("sh600004", 0.0, 10.0, 4000, 0, 0, 0, 0)
	ins("sh600005", 0.0, 5.0, 0, 1, 0, 0, 0) // 停牌
	for _, code := range []string{"sh600001", "sh600002", "sh600003"} {
		if _, err := db.SQL.Exec(`INSERT INTO mkt_limit_pool_daily(date,code,kind,board_count,source,computed_at) VALUES('2026-12-15',?,?,1,'test','t')`, code, map[string]string{"sh600001": "limit_up", "sh600002": "limit_down", "sh600003": "limit_up"}[code]); err != nil {
			t.Fatalf("prior pool: %v", err)
		}
	}
	if _, err := db.SQL.Exec(`INSERT INTO mkt_limit_pool_daily(date,code,kind,board_count,source,computed_at) VALUES
		('2026-12-16','sh600001','limit_up',2,'derived:snapshot+rules(approx)','t'),
		('2026-12-16','sh600002','limit_down',2,'derived:snapshot+rules(approx)','t'),
		('2026-12-16','sh600003','broken',1,'derived:snapshot+rules(approx)','t')`); err != nil {
		t.Fatalf("pool: %v", err)
	}
	ed, ok := g1Regress1216(ctx, db, "nonexistent.json", 50000)
	if !ok {
		t.Fatalf("g1Regress1216 failed")
	}
	if ed.Universe != 5 || ed.Halted != 1 || ed.Up != 2 || ed.Down != 1 || ed.Flat != 1 || ed.LimitUp != 1 || ed.LimitDown != 1 || ed.Broken != 1 {
		t.Fatalf("regress agg: %+v", ed)
	}
	if ed.Amount != 10000 || ed.MedianPct != 1 {
		t.Fatalf("amount=%.0f median=%v want 10000/1", ed.Amount, ed.MedianPct)
	}
	if ed.SealRate != 50 {
		t.Fatalf("seal=%.2f want 50", ed.SealRate)
	}
	chk, ok := g1CheckLimitPool1216(ctx, db, "2026-12-15")
	if !ok || chk["ok"] != true || chk["board_matched"] != 3 {
		t.Fatalf("pool check: ok=%v chk=%v", ok, chk)
	}
	// 篡改 12-16 连板 → 集合仍一致但 board 差异被检出（不重写 12-16 行，只披露）
	if _, err := db.SQL.Exec(`UPDATE mkt_limit_pool_daily SET board_count=9 WHERE date='2026-12-16' AND code='sh600001'`); err != nil {
		t.Fatalf("tamper: %v", err)
	}
	chk2, _ := g1CheckLimitPool1216(ctx, db, "2026-12-15")
	if chk2["board_matched"] != 2 {
		t.Fatalf("pool check should detect board mismatch: %v", chk2)
	}
	if diffs, _ := chk2["board_diffs"].([]string); len(diffs) != 1 {
		t.Fatalf("board_diffs=%v want 1", diffs)
	}
}

var _ = strconv.Itoa
