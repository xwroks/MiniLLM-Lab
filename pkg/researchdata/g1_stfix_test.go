package researchdata

// g1_stfix_test.go — task-22 测试：EOD/状态统一的主板 ST 10% 规则、低价股 round2、ST 涨停/跌停/炸板判定、
// EOD 派生与涨停池/宽度一致、以及 12-16 只读影子重算夹具（不触网、不写 data/research.db）。

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestEODST10PercentRules 覆盖 12-16 实际案例：主板 ST 10% 带（涨停/跌停/炸板/不触板）、非 ST 主板、双创/北交所 ST、
// 与旧 5% 规则的判别性（旧规则会误标的行在新规则下不再误标），以及 EOD 涨停池连板与 breadth 派生一致。
func TestEODST10PercentRules(t *testing.T) {
	type tc struct {
		code, name, board           string
		prev, close, high, low, pct float64
		legacy                      STFixFlags
		want                        STFixFlags
	}
	cases := []tc{
		// 12-16 真实案例
		{"sh600101", "*ST甲A", "main", 1.28, 1.15, 1.15, 1.15, -10.156, STFixFlags{LimitDown: 1}, STFixFlags{LimitDown: 1}},  // 收 −10% 跌停价：新旧规则均判跌停（1.15 <= 5% 跌停 1.22 且 = 10% 跌停 1.15）
		{"sh600102", "*ST甲B", "main", 8.24, 9.06, 9.06, 8.18, 9.951, STFixFlags{LimitUp: 1}, STFixFlags{LimitUp: 1}},        // 收 +10% 涨停价：新旧均判涨停（9.06 >= 5% 涨停 8.65 且 = 10% 涨停 9.06）
		{"sh600103", "*ST甲C", "main", 2.39, 2.19, 2.32, 2.17, -8.368, STFixFlags{LimitDown: 1}, STFixFlags{}},               // 旧 5% 误标跌停；10% 跌停价 2.15，收 2.19 > 2.15
		{"sh600104", "*ST甲D", "main", 11.06, 12.15, 12.17, 11.03, 9.855, STFixFlags{LimitUp: 1}, STFixFlags{Broken: 1}},     // 旧 5% 误标涨停；10% 涨停价 12.17，最高触及、收 12.15 → 炸板
		{"sh600105", "*ST甲E", "main", 1.11, 1.17, 1.22, 1.12, 5.405, STFixFlags{LimitUp: 1}, STFixFlags{Broken: 1}},         // 旧 5% 误标涨停；最高 1.22=10% 涨停价、收 1.17 → 炸板
		{"sh600106", "ST甲F", "main", 4.62, 4.39, 4.61, 4.35, -4.978, STFixFlags{LimitDown: 1}, STFixFlags{}},                // 旧 5% 误标跌停；10% 跌停价 4.16，最低 4.35
		{"sh600107", "ST甲G", "main", 4.52, 4.42, 4.81, 4.42, -2.212, STFixFlags{Broken: 1}, STFixFlags{}},                   // 旧 5% 误标炸板（最高 4.81>=4.75）；10% 涨停价 4.97
		{"sh600108", "*ST甲H", "main", 1.04, 1.09, 1.09, 1.03, 4.808, STFixFlags{LimitUp: 1}, STFixFlags{}},                  // 旧 5% 误标涨停；10% 涨停价 1.14
		{"sh600109", "主板甲", "main", 10.00, 11.00, 11.00, 10.20, 10.0, STFixFlags{LimitUp: 1}, STFixFlags{LimitUp: 1}},       // 非 ST 主板 10%
		{"sh688101", "*ST科创", "star", 11.43, 9.14, 9.14, 9.14, -20.035, STFixFlags{LimitDown: 1}, STFixFlags{LimitDown: 1}}, // 科创板 20%（ST 不缩窄）
		{"bj920101", "*ST北证", "bse", 0.43, 0.55, 0.55, 0.43, 27.907, STFixFlags{}, STFixFlags{}},                            // 北交所 30%：up=0.56，收 0.55 未触板
	}
	universe := make([]eodSecurity, 0, len(cases))
	quotes := make([]eodQuote, 0, len(cases))
	firstBar := map[string]string{}
	recentBars := map[string]map[string]eodHistBar{}
	recentDates := []string{"2026-12-10", "2026-12-11", "2026-12-14", "2026-12-15"}
	for _, c := range cases {
		isST := IsSTName(c.name)
		universe = append(universe, eodSecurity{Code: c.code, Name: c.name, Board: c.board, IsST: isST})
		quotes = append(quotes, eodQuote{Code: c.code, Name: c.name, Source: EODSourceEastmoney, Open: c.prev, High: c.high, Low: c.low, Close: c.close, PrevClose: c.prev, Pct: c.pct, Volume: 100000, Amount: c.close * 100000, HasPct: true})
		firstBar[c.code] = "2024-01-02"
	}
	// 12-14/12-15 历史：sh600102 两连板（+10%、+9.95%）；sh600101 12-10..12-15 四连跌停；其余横盘。
	setBar := func(code, date string, prev, close, pct float64) {
		if recentBars[code] == nil {
			recentBars[code] = map[string]eodHistBar{}
		}
		recentBars[code][date] = eodHistBar{Date: date, Close: close, PrevClose: prev, Pct: pct}
	}
	setBar("sh600102", "2026-12-14", 7.49, 8.24, 10.013)
	setBar("sh600102", "2026-12-15", 8.24, 9.06, 9.951)
	downStreak := [][3]float64{{1.75, 1.58, -9.714}, {1.58, 1.42, -10.127}, {1.42, 1.28, -9.859}, {1.28, 1.15, -10.156}}
	for i, d := range []string{"2026-12-10", "2026-12-11", "2026-12-14", "2026-12-15"} {
		setBar("sh600101", d, downStreak[i][0], downStreak[i][1], downStreak[i][2])
	}
	// 其余票 12-14/12-15 横盘（close=prev=12-16 的 prev），不计板。
	for _, c := range cases {
		if c.code == "sh600102" || c.code == "sh600101" {
			continue
		}
		setBar(c.code, "2026-12-14", c.prev, c.prev, 0)
		setBar(c.code, "2026-12-15", c.prev, c.prev, 0)
	}
	hist := &eodHistory{
		PriorOpen:     []string{"2026-12-10", "2026-12-11", "2026-12-14", "2026-12-15"},
		CalendarStart: "2024-01-02", FirstBar: firstBar,
		RecentDates: recentDates, RecentBars: recentBars,
	}
	der := deriveEOD("2026-12-16", "2026-12-16 15:35:00", universe, quotes, EODSourceEastmoney, hist)
	if len(der.Rows) != len(cases) {
		t.Fatalf("rows=%d want %d", len(der.Rows), len(cases))
	}
	byCode := map[string]int{}
	for i := range der.Rows {
		byCode[der.Rows[i].Code] = i
	}
	// 旧 5% 规则判别性：stfixEvalFlags 用 0.05 应复现 legacy 误标（证明本测试对规则变更敏感）。
	for _, c := range cases {
		row := &stfixSnapRow{Code: c.code, Name: c.name, Board: c.board, IsST: boolInt(IsSTName(c.name)), Close: c.close, PrevClose: c.prev, High: c.high, Low: c.low, Pct: c.pct}
		oldF := stfixEvalFlags(row, stfixOldLimitPct(c.board, boolInt(IsSTName(c.name))))
		if !oldF.equal(c.legacy) {
			t.Errorf("%s legacy(5%% main ST) flags=%s want %s", c.code, oldF.String(), c.legacy.String())
		}
	}
	// 新规则：deriveEOD 输出应与 10% 板块带一致。
	for _, c := range cases {
		r := der.Rows[byCode[c.code]]
		got := STFixFlags{LimitUp: r.LimitUp, LimitDown: r.LimitDown, Broken: r.Broken}
		if !got.equal(c.want) {
			t.Errorf("%s(%s,%s) flags=%s want %s (close=%.2f prev=%.2f high=%.2f pct=%+.3f)", c.code, c.name, c.board, got.String(), c.want.String(), c.close, c.prev, c.high, c.pct)
		}
	}
	if got := SecurityLimitPct("main", true); got != 0.10 {
		t.Fatalf("SecurityLimitPct(main,ST)=%v want 0.10", got)
	}
	if got := stfixOldLimitPct("main", 1); got != 0.05 {
		t.Fatalf("legacyLimit main ST=%v want 0.05", got)
	}
	// 低价股 round2：0.85×1.1=0.935→0.94（sh600881 实测 +10.59%）；1.11×1.1=1.221→1.22。
	if up, dn := eodRound2(0.85*1.10), eodRound2(0.85*0.90); up != 0.94 || dn != 0.77 {
		t.Fatalf("eodRound2 low price: up=%v dn=%v want 0.94/0.77", up, dn)
	}
	if up := eodRound2(1.11 * 1.10); up != 1.22 {
		t.Fatalf("eodRound2(1.221)=%v want 1.22", up)
	}

	// 涨停池：sh600101 四连跌停+当日=5；sh600102 两连板+当日=3；non-ST sh600109=1；sh688101=1；炸板 sh600104/105=priorUp=0。
	secMap := map[string]eodSecurity{}
	for _, s := range universe {
		secMap[s.Code] = s
	}
	pool := deriveEODLimitPool("2026-12-16", "2026-12-16 15:35:00", der, hist, secMap)
	gotPool := map[string]int{}
	gotKinds := map[string]int{}
	for _, p := range pool {
		gotPool[p.Code+"|"+p.Kind] = p.BoardCount
		gotKinds[p.Kind]++
	}
	wantPool := map[string]int{
		"sh600101|limit_down": 5, "sh600102|limit_up": 3, "sh600109|limit_up": 1, "sh688101|limit_down": 1,
		"sh600104|broken": 0, "sh600105|broken": 0,
	}
	if len(gotPool) != len(wantPool) || gotKinds["limit_up"] != 2 || gotKinds["limit_down"] != 2 || gotKinds["broken"] != 2 {
		t.Fatalf("pool=%v kinds=%v want %v (up2/down2/broken2)", gotPool, gotKinds, wantPool)
	}
	for k, v := range wantPool {
		if gotPool[k] != v {
			t.Errorf("pool %s board_count=%d want %d", k, gotPool[k], v)
		}
	}
	// 旧 5% 规则下 pool 会多出 ST 假板（sh600103/106 跌停、104/105 涨停、107 炸板）——新规则下均不在池中。
	for _, k := range []string{"sh600103|limit_down", "sh600106|limit_down", "sh600104|limit_up", "sh600105|limit_up", "sh600107|broken"} {
		if _, ok := gotPool[k]; ok {
			t.Errorf("legacy false pool row %s should be gone under 10%% ST band", k)
		}
	}

	// breadth：up 6 / down 5 / flat 0；limit_up 2 / limit_down 2 / broken 2。
	b := computeEODBreadth("2026-12-16", "2026-12-16 15:35:00", der.Rows, EODSourceEastmoney, []EODIndexQuote{{Pct: 0.5}, {Pct: 0.3}}, 5_000_000, "2026-12-15", 10)
	if b.Universe != 11 || b.Up != 6 || b.Down != 5 || b.Flat != 0 || b.Halted != 0 || b.LimitUp != 2 || b.LimitDown != 2 || b.Broken != 2 {
		t.Errorf("breadth=%+v want universe11 up6 down5 flat0 limit_up2 limit_down2 broken2", b)
	}
	if b.Temperature != G1EmotionTemperature(6, 5, 2, 0.4, b.Amount, 5_000_000) {
		t.Errorf("temperature=%d helper=%d", b.Temperature, G1EmotionTemperature(6, 5, 2, 0.4, b.Amount, 5_000_000))
	}
}

// TestShadowSTFixFixture 用小夹具验证只读影子重算：旧 flags→新 flags、breadth、涨停池差异、prior 回溯、
// mkt_security 同步评估、只读证明（DB 大小/mtime 不变、无 sidecar 生成）与落盘。
func TestShadowSTFixFixture(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "shadow_fixture.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.SQL.Exec(q, args...); err != nil {
			t.Fatalf("exec %q: %v", q, err)
		}
	}
	// 日历：2024-01-02 为 calendar start；12-10/11/14/15 为前序开市日（12-16 为快照日）。
	for _, d := range []string{"2024-01-02", "2026-12-10", "2026-12-11", "2026-12-14", "2026-12-15", "2026-12-16"} {
		mustExec(`INSERT INTO mkt_trading_calendar(date,is_open,note,source,updated_at) VALUES(?,1,'','test','t')`, d)
	}
	type sec struct {
		code, name, board string
		isST              int
		limit             float64
	}
	secs := []sec{
		{"sh600101", "*ST甲A", "main", 1, 0.05},
		{"sh600102", "主板甲", "main", 0, 0.10},
		{"sh600103", "*ST甲C", "main", 1, 0.05},
		{"sh600104", "*ST甲D", "main", 1, 0.05},
		{"sh600105", "*ST甲E", "main", 1, 0.05},
		{"sh600106", "ST甲F", "main", 1, 0.05}, // 12-16 停牌
		{"sz300101", "*ST创", "gem", 1, 0.20},
	}
	for _, s := range secs {
		ex := s.code[:2]
		mustExec(`INSERT INTO mkt_security(code,code6,exchange,board,name,status,is_st,limit_pct,source,updated_at) VALUES(?,?,?,?,?,'listed',?,?,'test','t')`,
			s.code, s.code[2:], ex, s.board, s.name, s.isST, s.limit)
		// 首根 bar=2024-01-02（非新股：firstBar==calendar start）。
		mustExec(`INSERT INTO mkt_daily_bar(code,date,open,high,low,close,pre_close,volume,amount,pct_chg,adj_factor,is_final,source,fetched_at) VALUES(?,?,?,?,?,?,?,100000,1000000,0,1,1,'test','t')`,
			s.code, "2024-01-02", 10, 10, 10, 10, 10)
	}
	// 12-14/12-15 历史 bar：101 两连板；其余横盘。
	seedBar := func(code, date string, prev, close, pct float64) {
		mustExec(`INSERT INTO mkt_daily_bar(code,date,open,high,low,close,pre_close,volume,amount,pct_chg,adj_factor,is_final,source,fetched_at) VALUES(?,?,?,?,?,?,?,100000,1000000,?,1,1,'test','t')`,
			code, date, close, close, close, close, prev, pct)
	}
	seedBar("sh600101", "2026-12-14", 7.49, 8.24, 10.013)
	seedBar("sh600101", "2026-12-15", 8.24, 9.06, 9.951)
	for _, s := range secs {
		if s.code == "sh600101" {
			continue
		}
		seedBar(s.code, "2026-12-14", 10, 10, 0)
		seedBar(s.code, "2026-12-15", 10, 10, 0)
	}
	// 12-16 快照（legacy 5% ST 规则 flags）。
	type snap struct {
		code, name            string
		isST, halt            int
		prev, cl, hi, lo, pct float64
		lu, ld, br            int
	}
	snaps := []snap{
		{"sh600101", "*ST甲A", 1, 0, 8.24, 9.06, 9.06, 8.18, 9.951, 1, 0, 0},
		{"sh600102", "主板甲", 0, 0, 10.00, 11.00, 11.00, 10.20, 10.0, 1, 0, 0},
		{"sh600103", "*ST甲C", 1, 0, 2.39, 2.19, 2.32, 2.17, -8.368, 0, 1, 0},
		{"sh600104", "*ST甲D", 1, 0, 11.06, 12.15, 12.17, 11.03, 9.855, 1, 0, 0},
		{"sh600105", "*ST甲E", 1, 0, 1.11, 1.17, 1.22, 1.12, 5.405, 1, 0, 0},
		{"sh600106", "ST甲F", 1, 1, 0, 0, 0, 0, 0, 0, 0, 0},
		{"sz300101", "*ST创", 1, 0, 11.43, 9.14, 9.14, 9.14, -20.035, 0, 1, 0},
	}
	scopeRows := make([]EODSnapshotRow, 0, len(snaps))
	for _, s := range snaps {
		amt := s.cl * 100000
		mustExec(`INSERT INTO mkt_market_snapshot(date,code,name,open,high,low,close,prev_close,pct,volume,amount,is_st,is_new,is_halt,limit_up,limit_down,broken,source,captured_at)
			VALUES('2026-12-16',?,?,?,?,?,?,?,?,100000,?,?,0,?,?,?,?,'test','2026-12-16 15:35:00')`,
			s.code, s.name, s.prev, s.hi, s.lo, s.cl, s.prev, s.pct, amt, s.isST, s.halt, s.lu, s.ld, s.br)
		scopeRows = append(scopeRows, EODSnapshotRow{Date: "2026-12-16", Code: s.code, Name: s.name, Close: s.cl, Pct: s.pct, Amount: amt, IsHalt: s.halt, LimitUp: s.lu, LimitDown: s.ld, Broken: s.br, Source: "test"})
	}
	// legacy breadth = computeEODBreadth（与 EOD 采集器同源）→ 写 DB + manifest。
	idx := []EODIndexQuote{{Code: "sh000001", Pct: 0.5}, {Code: "sh000300", Pct: 0.3}}
	oldB := computeEODBreadth("2026-12-16", "2026-12-16 15:35:00", scopeRows, "test", idx, 5_000_000, "2026-12-15", 10)
	mustExec(`INSERT INTO mkt_market_breadth_daily(date,universe,up,down,flat,limit_up,limit_down,broken,seal_rate,median_pct,amount,temperature,formula_version,is_eod,computed_at,source)
		VALUES('2026-12-16',?,?,?,?,?,?,?,?,?,?,?,'emotion-v1',1,'2026-12-16 15:35:00','derived:eod-snapshot(test)+rules')`,
		oldB.Universe, oldB.Up, oldB.Down, oldB.Flat, oldB.LimitUp, oldB.LimitDown, oldB.Broken, oldB.SealRate, oldB.MedianPct, oldB.Amount, oldB.Temperature)
	// legacy 涨停池（旧 5% 规则：101 up bc=3, 102 up 1, 104 up 1, 103 down 1, 105 down 1, 300101 down 1）；12-15 历史池 101 up bc=2。
	for _, p := range []struct {
		code, kind string
		bc         int
	}{{"sh600101", "limit_up", 3}, {"sh600102", "limit_up", 1}, {"sh600104", "limit_up", 1}, {"sh600103", "limit_down", 1}, {"sh600105", "limit_down", 1}, {"sz300101", "limit_down", 1}} {
		mustExec(`INSERT INTO mkt_limit_pool_daily(date,code,kind,board_count,source,computed_at) VALUES('2026-12-16',?,?,?,'derived:snapshot+rules(approx)','t')`, p.code, p.kind, p.bc)
	}
	mustExec(`INSERT INTO mkt_limit_pool_daily(date,code,kind,board_count,source,computed_at) VALUES('2026-12-15','sh600101','limit_up',2,'derived:test','t')`)
	manPath := filepath.Join(dir, "eod_20261216_manifest.json")
	man := EODManifest{Date: "2026-12-16", Indexes: idx, Breadth: oldB}
	mb, _ := json.Marshal(man)
	if err := os.WriteFile(manPath, mb, 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	// 只读影子：记录 DB 文件指纹 → OpenReadOnly → ShadowSTFix → 证明未写。
	proof := STFixReadOnly(dbPath)
	ro, err := OpenReadOnly(dbPath)
	if err != nil {
		t.Fatalf("OpenReadOnly: %v", err)
	}
	res, err := ShadowSTFix(ctx, ro, "2026-12-16", manPath)
	if err != nil {
		ro.Close()
		t.Fatalf("ShadowSTFix: %v", err)
	}
	ro.Close()
	STFixReadOnlyFinish(&proof)
	if !proof.Unchanged {
		t.Errorf("read-only proof changed: %+v", proof)
	}
	if res.Verification["all_ok"] != true {
		t.Errorf("verification all_ok=%v checks=%v", res.Verification["all_ok"], res.Verification["checks"])
	}
	if len(res.DiffRows) != 3 {
		t.Fatalf("diff rows=%d want 3: %+v", len(res.DiffRows), res.DiffRows)
	}
	gotDiff := map[string]STFixFlags{}
	for _, d := range res.DiffRows {
		gotDiff[d.Code] = d.NewFlags
	}
	if gotDiff["sh600103"] != (STFixFlags{}) || gotDiff["sh600104"] != (STFixFlags{Broken: 1}) || gotDiff["sh600105"] != (STFixFlags{Broken: 1}) {
		t.Errorf("diff new flags=%v", gotDiff)
	}
	flags := res.Flags
	oldT := flags["old_totals"].(map[string]int)
	newT := flags["new_totals"].(map[string]int)
	if oldT["limit_up"] != 4 || oldT["limit_down"] != 2 || oldT["broken"] != 0 {
		t.Errorf("old totals=%v want up4/down2/broken0", oldT)
	}
	if newT["limit_up"] != 2 || newT["limit_down"] != 1 || newT["broken"] != 2 {
		t.Errorf("new totals=%v want up2/down1/broken2", newT)
	}
	if flags["non_st_diff_rows"] != 0 {
		t.Errorf("non_st_diff_rows=%v", flags["non_st_diff_rows"])
	}
	oldSide := res.Breadth["old_manifest"].(STFixBreadthSide)
	newSide := res.Breadth["new_fixed"].(STFixBreadthSide)
	if oldSide.Universe != 7 || oldSide.Up != 4 || oldSide.Down != 2 || oldSide.Halted != 1 || oldSide.LimitUp != 4 || oldSide.LimitDown != 2 || oldSide.Broken != 0 || oldSide.SealRate != 100 {
		t.Errorf("old breadth=%+v", oldSide)
	}
	wantTemp := G1EmotionTemperature(4, 2, 2, 0.4, oldSide.Amount, 5_000_000)
	if newSide.Up != 4 || newSide.Down != 2 || newSide.Halted != 1 || newSide.LimitUp != 2 || newSide.LimitDown != 1 || newSide.Broken != 2 || newSide.SealRate != 50 || newSide.Temperature != wantTemp {
		t.Errorf("new breadth=%+v want limit_up2/down1/broken2 seal50 temp %d", newSide, wantTemp)
	}
	lp := res.LimitPool
	if lp.OldRows != 6 || lp.NewRows != 5 || len(lp.Removed) != 3 || len(lp.Added) != 2 || len(lp.BoardChanged) != 0 || lp.Unchanged != 3 {
		t.Errorf("pool old=%d new=%d removed=%d added=%d changed=%d unchanged=%d", lp.OldRows, lp.NewRows, len(lp.Removed), len(lp.Added), len(lp.BoardChanged), lp.Unchanged)
	}
	newPool := map[string]int{}
	for _, r := range lp.NewRowsOrdered {
		newPool[r.Code+"|"+r.Kind] = r.NewBoardCount
	}
	wantPool := map[string]int{"sh600101|limit_up": 3, "sh600102|limit_up": 1, "sh600104|broken": 0, "sh600105|broken": 0, "sz300101|limit_down": 1}
	if len(newPool) != len(wantPool) {
		t.Errorf("new pool=%v want %v", newPool, wantPool)
	}
	for k, v := range wantPool {
		if newPool[k] != v {
			t.Errorf("new pool %s=%d want %d", k, newPool[k], v)
		}
	}
	if lp.PriorCheck.Compared != 1 || lp.PriorCheck.Diffs != 0 {
		t.Errorf("prior check=%+v want compared1 diffs0", lp.PriorCheck)
	}
	if res.SecLimit.MainSTRows != 5 || res.SecLimit.MainSTLegacyLimitPct != 5 || res.SecLimit.RecommendedUpdateRows != 5 {
		t.Errorf("sec limit: main_st=%d legacy=%d recommend=%d want 5/5/5", res.SecLimit.MainSTRows, res.SecLimit.MainSTLegacyLimitPct, res.SecLimit.RecommendedUpdateRows)
	}
	res.ReadOnly = proof

	// 落盘 + 可回读性
	outDir := filepath.Join(dir, "out")
	jp, mp, err := WriteSTFixShadow(res, outDir)
	if err != nil {
		t.Fatalf("WriteSTFixShadow: %v", err)
	}
	var back STFixShadow
	jb, _ := os.ReadFile(jp)
	if err := json.Unmarshal(jb, &back); err != nil {
		t.Fatalf("read back json: %v", err)
	}
	if back.Schema != "g1-stfix-shadow-v1" || back.AsOf != "2026-12-16" || len(back.DiffRows) != 3 || back.LimitPool.NewRows != 5 {
		t.Errorf("json roundtrip mismatch: %+v", back)
	}
	md, _ := os.ReadFile(mp)
	for _, want := range []string{"12-16 EOD ST 10%", "sh600103", "ST甲C", "sh600104", "sh600105", "legacy 6 行 → fixed 5 行", "只读证明"} {
		if !strings.Contains(string(md), want) {
			t.Errorf("md missing %q", want)
		}
	}
	// 夹具 DB 未被修改：重开只读核对 legacy 行仍在（12-16 未重写）。
	ro2, err := OpenReadOnly(dbPath)
	if err != nil {
		t.Fatalf("reopen ro: %v", err)
	}
	var lu, ld, br int
	if err := ro2.QueryRow(`SELECT limit_up,limit_down,broken FROM mkt_market_snapshot WHERE date='2026-12-16' AND code='sh600103'`).Scan(&lu, &ld, &br); err != nil || ld != 1 {
		t.Errorf("legacy snapshot row should remain unchanged (down=1): lu=%d ld=%d br=%d err=%v", lu, ld, br, err)
	}
	var nPool int
	_ = ro2.QueryRow(`SELECT COUNT(*) FROM mkt_limit_pool_daily WHERE date='2026-12-16'`).Scan(&nPool)
	if nPool != 6 {
		t.Errorf("legacy pool rows=%d want 6 (未重写)", nPool)
	}
	ro2.Close()
}

var _ = sort.Strings

// TestOpenReadOnlyNoSidecar 验证只读打开不创建/改写 -wal/-shm 边车文件且不改 DB 文件（immutable 路径）；
// 若并发写者已产生非空 -wal，则退化为 mode=ro（不在此测试覆盖，由 busy_timeout 保证共存）。
func TestOpenReadOnlyNoSidecar(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "ro.db")
	db, err := Open(p)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := db.SQL.Exec(`INSERT INTO mkt_trading_calendar(date,is_open,note,source,updated_at) VALUES('2026-12-16',1,'','test','t')`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	// 干净关闭后不应残留非空 WAL/SHM。
	side := func(suffix string) int64 {
		if fi, e := os.Stat(p + suffix); e == nil {
			return fi.Size()
		}
		return 0
	}
	if side("-wal") > 0 {
		t.Skipf("temp db closed with non-empty WAL (%d B); skip immutable sidecar test", side("-wal"))
	}
	before := STFixReadOnly(p)
	ro, err := OpenReadOnly(p)
	if err != nil {
		t.Fatalf("OpenReadOnly: %v", err)
	}
	var n int
	if err := ro.QueryRow(`SELECT COUNT(*) FROM mkt_trading_calendar`).Scan(&n); err != nil || n != 1 {
		ro.Close()
		t.Fatalf("read count=%d err=%v", n, err)
	}
	ro.Close()
	proof := before
	STFixReadOnlyFinish(&proof)
	if !proof.Unchanged {
		t.Errorf("read-only open changed files: %+v", proof)
	}
	if side("-wal") > 0 || side("-shm") > 0 {
		t.Errorf("read-only open left sidecars: wal=%d shm=%d", side("-wal"), side("-shm"))
	}
	// 写入 sidecar 条件：0 字节 -wal 占位存在时仍走 immutable（不创建 shm）。
	if err := os.WriteFile(p+"-wal", nil, 0o644); err != nil {
		t.Fatalf("touch wal: %v", err)
	}
	before2 := STFixReadOnly(p)
	ro2, err := OpenReadOnly(p)
	if err != nil {
		t.Fatalf("OpenReadOnly(0-byte wal): %v", err)
	}
	if err := ro2.QueryRow(`SELECT COUNT(*) FROM mkt_trading_calendar`).Scan(&n); err != nil {
		ro2.Close()
		t.Fatalf("read2: %v", err)
	}
	ro2.Close()
	proof2 := before2
	STFixReadOnlyFinish(&proof2)
	if !proof2.Unchanged {
		t.Errorf("read-only open with 0-byte wal changed files: %+v", proof2)
	}
}
