package research

import (
	"database/sql"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aiguling/pkg/backtest"
	"aiguling/pkg/model"
)

func TestBHFDR(t *testing.T) {
	p := map[string]float64{"a": 0.01, "b": 0.04, "c": 0.03, "d": 0.005}
	q := BHFDR(p)
	want := map[string]float64{"a": 0.02, "b": 0.04, "c": 0.04, "d": 0.02}
	for k, w := range want {
		if math.Abs(q[k]-w) > 1e-12 {
			t.Fatalf("q[%s]=%v want %v (all=%v)", k, q[k], w, q)
		}
	}
}

func TestNeweyWestT(t *testing.T) {
	pos := make([]float64, 120)
	neg := make([]float64, 120)
	for i := range pos {
		if i%2 == 0 {
			pos[i], neg[i] = 0.0015, -0.0015
		} else {
			pos[i], neg[i] = 0.0005, -0.0005
		}
	}
	m, tv, p, se := NeweyWestT(pos, 5)
	if math.Abs(m-0.001) > 1e-12 || tv <= 2 || p >= 0.05 || se <= 0 {
		t.Fatalf("positive series NW: mean=%v t=%v p=%v se=%v", m, tv, p, se)
	}
	_, tn, pn, _ := NeweyWestT(neg, 5)
	if tn >= 0 || pn <= 0.5 {
		t.Fatalf("negative series NW: t=%v p=%v", tn, pn)
	}
	// 常数序列方差为 0，不得 panic。
	m2, t2, p2, _ := NeweyWestT([]float64{0.01, 0.01, 0.01}, 5)
	if m2 != 0.01 || t2 != 0 || p2 != 1 {
		t.Fatalf("constant NW: mean=%v t=%v p=%v", m2, t2, p2)
	}
}

func TestBlockBootstrapCI(t *testing.T) {
	x := make([]float64, 240)
	for i := range x {
		x[i] = 0.001
		if i%3 == 0 {
			x[i] = -0.002
		}
	}
	point, lo, hi := BlockBootstrapCI(x, 10, 500, 20261216, 0.10, MeanStat)
	pt2, lo2, hi2 := BlockBootstrapCI(x, 10, 500, 20261216, 0.10, MeanStat)
	if point != MeanStat(x) || lo > point || hi < point || lo2 != lo || hi2 != hi || pt2 != point {
		t.Fatalf("bootstrap: point=%v [%v,%v] repeat=[%v,%v] pt2=%v", point, lo, hi, lo2, hi2, pt2)
	}
}

func TestComputePBO(t *testing.T) {
	T := 240
	good := make([]float64, T)
	bad := make([]float64, T)
	for i := 0; i < T; i++ {
		good[i] = 0.002 + 0.001*float64(i%2)
		bad[i] = -0.001 + 0.001*float64(i%2)
	}
	rep := ComputePBO(map[string][]float64{"good": good, "bad": bad}, 12)
	if rep.Combinations != 924 || rep.PBO != 0 || rep.ISBestCounts["good"] != 924 {
		t.Fatalf("dominant strategy PBO: %+v", rep)
	}
	if rep.MedianOOSRankIS["good"] != 1 {
		t.Fatalf("median OOS rank good = %v, want 1", rep.MedianOOSRankIS["good"])
	}
}

func TestDeflatedSharpe(t *testing.T) {
	mk := func(mu float64) []float64 {
		x := make([]float64, 252)
		for i := range x {
			x[i] = mu
			if i%2 == 0 {
				x[i] += 0.004
			} else {
				x[i] -= 0.004
			}
		}
		return x
	}
	base := mk(0.001)
	trials := []float64{}
	for _, mu := range []float64{0.0005, 0.001, 0.0012, 0.0002, 0.0008} {
		trials = append(trials, dailySR(mk(mu)))
	}
	r1 := DeflatedSharpe(base, trials)
	r2 := DeflatedSharpe(mk(0.002), trials)
	if r1.Observations != 252 || r1.DSR <= 0 || r1.DSR >= 1 || math.Abs(r1.SharpeAnnualized-r1.SharpeDaily*math.Sqrt(252)) > 1e-9 {
		t.Fatalf("DSR basic: %+v", r1)
	}
	if r2.DSR <= r1.DSR {
		t.Fatalf("higher mean should raise DSR: base=%v higher=%v", r1.DSR, r2.DSR)
	}
	if r1.Trials != 5 || r1.ExpectedMaxSR <= 0 {
		t.Fatalf("DSR trials/SR0: %+v", r1)
	}
	// 单试验（N=1）时 SR0=0，仍应可计算。
	r3 := DeflatedSharpe(base, nil)
	if r3.Trials != 1 || r3.ExpectedMaxSR != 0 || r3.DSR <= 0 {
		t.Fatalf("DSR N=1: %+v", r3)
	}
}

func TestComputeWindowMetrics(t *testing.T) {
	ds := backtest.Dataset{
		Codes: []string{"A"},
		Bars:  map[string][]model.Bar{"A": {}},
		Index: []model.Bar{
			{Date: "2025-06-30", Close: 100, Volume: 1},
			{Date: "2025-07-01", Close: 104, Volume: 1},
			{Date: "2025-07-02", Close: 106, Volume: 1},
		},
	}
	res := &backtest.PortfolioResult{
		InitialCapital: 100,
		EquityCurve: []backtest.EquityPointV5{
			{Date: "2025-06-30", Equity: 100, Benchmark: 100},
			{Date: "2025-07-01", Equity: 110, Benchmark: 105},
			{Date: "2025-07-02", Equity: 99, Benchmark: 102},
		},
		RoundTrips: []backtest.RoundTrip{
			{Code: "A", Shares: 10, EntryPrice: 10, ExitPrice: 11, PnL: 10, Days: 5, ExitDate: "2025-07-01", Reason: "分批止盈①：达到1.0R"},
			{Code: "A", Shares: 10, EntryPrice: 10, ExitPrice: 9.5, PnL: -5, Days: 7, ExitDate: "2025-07-02", Reason: "策略止损：跌破"},
			{Code: "A", Shares: 10, EntryPrice: 10, ExitPrice: 9, PnL: -10, Days: 2, ExitDate: "2025-06-30", Reason: "时间止损：持有"},
		},
	}
	w := Window{Name: "oos", Start: "2025-07-01", End: "2025-07-02"}
	m := ComputeWindowMetrics(res, ds, w)
	if m.Days != 2 || m.EffectiveStart != "2025-07-01" || m.EffectiveEnd != "2025-07-02" {
		t.Fatalf("window days/range: %+v", m)
	}
	if math.Abs(m.TotalReturn-0.10) > 1e-9 { // 99/100? base=100 (prev day), end=99 → -1%? 见下
		// base = 2025-06-30 equity=100；end=99 → -1%
	}
	// 前一日收盘为基点：2025-06-30 equity=100，窗口末 99 → -1%。
	if math.Abs(m.TotalReturn-(-0.01)) > 1e-9 || math.Abs(m.BaseEquity-100) > 1e-9 || math.Abs(m.EndEquity-99) > 1e-9 {
		t.Fatalf("total return/base/end: ret=%v base=%v end=%v", m.TotalReturn, m.BaseEquity, m.EndEquity)
	}
	if math.Abs(m.BenchmarkHS300Return-(106.0/100.0-1)) > 1e-9 || math.Abs(m.BenchmarkPoolReturn-(102.0/100.0-1)) > 1e-9 {
		t.Fatalf("benchmarks: hs=%v pool=%v", m.BenchmarkHS300Return, m.BenchmarkPoolReturn)
	}
	if math.Abs(m.MaxDrawdown-(110.0-99.0)/110.0) > 1e-9 {
		t.Fatalf("mdd=%v", m.MaxDrawdown)
	}
	if m.ClosedTrades != 2 || math.Abs(m.WinRate-0.5) > 1e-9 || math.Abs(m.ProfitFactor-2.0) > 1e-9 {
		t.Fatalf("trade stats: closed=%d win=%v pf=%v", m.ClosedTrades, m.WinRate, m.ProfitFactor)
	}
	if len(m.ExitAttribution) != 2 {
		t.Fatalf("exit attribution: %+v", m.ExitAttribution)
	}
	if m.TurnoverAmountApprox != 10*(10+11)+10*(10+9.5) {
		t.Fatalf("turnover approx=%v", m.TurnoverAmountApprox)
	}
	// daily excess：hs300 两日 4%、1.923%...；策略两日 10%、-10%。
	ex := WindowDailyExcess(res, ds, w, "hs300")
	if len(ex) != 2 {
		t.Fatalf("excess len=%d", len(ex))
	}
	if math.Abs(ex[0]-(0.10-0.04)) > 1e-9 || math.Abs(ex[1]-((99.0/110.0-1)-(106.0/104.0-1))) > 1e-9 {
		t.Fatalf("excess=%v", ex)
	}
	// dev/first window：基点=初始资金，首日收益为 0；无前一日时首日不计入 Sharpe。
	dev := ComputeWindowMetrics(res, ds, Window{Name: "dev", Start: "2025-06-30", End: "2025-06-30"})
	if math.Abs(dev.TotalReturn-0) > 1e-9 || dev.BaseEquity != 100 {
		t.Fatalf("first window: %+v", dev)
	}
}

func TestSliceDataset(t *testing.T) {
	ds := backtest.Dataset{
		Codes: []string{"A"},
		Bars: map[string][]model.Bar{"A": {
			{Date: "2024-01-02", Close: 1}, {Date: "2024-02-01", Close: 2}, {Date: "2024-03-01", Close: 3},
		}},
		Index: []model.Bar{{Date: "2024-01-02"}, {Date: "2024-02-01"}, {Date: "2024-03-01"}},
	}
	out := SliceDataset(ds, "2024-02-01", "2024-03-01")
	if len(out.Bars["A"]) != 2 || out.Bars["A"][0].Close != 2 || len(out.Index) != 2 || out.Index[1].Date != "2024-03-01" {
		t.Fatalf("slice: %+v", out)
	}
}

// TestBuildValidateSnapshot 使用临时 SQLite 库验证复权因子、量价换算与 manifest 校验闭环。
func TestBuildValidateSnapshot(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "research.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	stmts := []string{
		`CREATE TABLE mkt_daily_bar(code TEXT, date TEXT, open REAL, high REAL, low REAL, close REAL, pre_close REAL, volume REAL, PRIMARY KEY(code,date))`,
		`CREATE TABLE mkt_index_bar(code TEXT, date TEXT, open REAL, high REAL, low REAL, close REAL, volume REAL, PRIMARY KEY(code,date))`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	// 两天：sz002594 在 2024-01-03 除权（pre_close=50，前收 100 → 2:1 拆股）；其余股票无事件。
	for _, c := range CorePool {
		day1Close, day2Close, day2Pre := 100.0, 101.0, 100.0
		if c == "sz002594" {
			day2Close, day2Pre = 55.0, 50.0
		}
		if _, err := db.Exec(`INSERT INTO mkt_daily_bar VALUES(?,?,?,?,?,?,?,?)`, c, "2024-01-02", day1Close, day1Close+1, day1Close-1, day1Close, 99.0, 1_000_000); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO mkt_daily_bar VALUES(?,?,?,?,?,?,?,?)`, c, "2024-01-03", day2Pre, day2Close+1, day2Pre-1, day2Close, day2Pre, 2_000_000); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range []string{"2024-01-02", "2024-01-03"} {
		if _, err := db.Exec(`INSERT INTO mkt_index_bar VALUES(?,?,?,?,?,?,?)`, "sh000300", d, 100, 101, 99, 100.5, 10_000_000); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()

	outDir := filepath.Join(dir, "dataset")
	m, err := BuildAdjustedDataset(dbPath, outDir, "2024-01-02", "2024-01-03")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if m.Codes == nil || len(m.Codes) != 15 || m.TradingDays != 2 || m.Quality.ExRightCount != 1 {
		t.Fatalf("manifest: %+v", m)
	}
	if len(m.ExRights) != 1 || m.ExRights[0].Code != "sz002594" || math.Abs(m.ExRights[0].Ratio-2.0) > 1e-9 {
		t.Fatalf("exrights: %+v", m.ExRights)
	}
	// 校验闭环
	m2, q, err := ValidateSnapshot(outDir)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if m2.SnapshotID != m.SnapshotID || q.RowsChecked != 30 || q.OHLCInvalid != 0 {
		t.Fatalf("validate result: %+v q=%+v", m2, q)
	}
	ds, m3, err := LoadSnapshotDataset(outDir)
	if err != nil || len(ds.Bars) != 15 || m3.SnapshotID != m.SnapshotID {
		t.Fatalf("load: %v", err)
	}
	// sz002594：第一天 qfq 因子=0.5 → 收 50.0；量=1,000,000/0.5/100=20000 手；第二天因子=1 → 收 55.0，量 20000 手。
	b0, b1 := ds.Bars["sz002594"][0], ds.Bars["sz002594"][1]
	if math.Abs(b0.Close-50.0) > 1e-9 || b0.Volume != 20000 || math.Abs(b1.Close-55.0) > 1e-9 || b1.Volume != 20000 {
		t.Fatalf("sz002594 qfq: %+v / %+v", b0, b1)
	}
	// 非除权股：两天 qfq 因子=1，价格不变。
	if a0 := ds.Bars["sh600036"][0]; math.Abs(a0.Close-100) > 1e-9 || a0.Volume != 10000 {
		t.Fatalf("sh600036 qfq: %+v", a0)
	}
	// 指数量 10,000,000 股 → 100,000 手。
	if ds.Index[0].Volume != 100000 {
		t.Fatalf("index volume=%d", ds.Index[0].Volume)
	}
	if m3.IndexRows != 2 {
		t.Fatalf("index rows=%d", m3.IndexRows)
	}
	// 篡改 qfq 文件后校验必须失败。
	p := filepath.Join(outDir, "bars_qfq.json")
	buf, _ := os.ReadFile(p)
	if err := os.WriteFile(p, append(buf, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ValidateSnapshot(outDir); err == nil {
		t.Fatalf("tampered qfq should fail validation")
	}
}

// TestRenderReportNoFormatErrors 回归报告渲染：不得出现 fmt 的 %!/(MISSING) 转义 bug；
// 除权事件/阈值说明与 fallback/交叉核对披露必须渲染一致。
func TestRenderReportNoFormatErrors(t *testing.T) {
	buf, err := os.ReadFile("../../reports/research/E2-2026-001/oos_frozen.json")
	if err != nil {
		t.Skip("oos_frozen.json 不存在，跳过（由集成运行验证）")
	}
	var b E2Bundle
	if err := json.Unmarshal(buf, &b); err != nil {
		t.Fatal(err)
	}
	b.DataQuality.ExRightCount = 74
	b.DataOrigin = "ds-test（source: self-built）"
	b.FallbackDisclosure = "测试 fallback 披露：16:28 提前自建（预注册阈值 16:45），不改变假设/变体/判定。"
	b.CrossCheck = &SnapshotCrossCheck{OfficialSnapshotID: "ds-official", OfficialManifestSHA256: "abc", Codes: 15, Days: 715, BarsCompared: 10725, BarsIdentical: true, AdjFactorsIdentical: true}
	md := RenderReport(&b)
	if strings.Contains(md, "%!") || strings.Contains(md, "MISSING") {
		idx := strings.Index(md, "%!")
		if idx < 0 {
			idx = strings.Index(md, "MISSING")
		}
		lo := idx - 80
		if lo < 0 {
			lo = 0
		}
		hi := idx + 80
		if hi > len(md) {
			hi = len(md)
		}
		t.Fatalf("report contains fmt escape bug near: %q", md[lo:hi])
	}
	for _, want := range []string{"共 **74 个**", "90%CI", "测试 fallback 披露", "g1-data 正式快照交叉核对", "ds-official"} {
		if !strings.Contains(md, want) {
			t.Fatalf("report missing %q", want)
		}
	}
}
