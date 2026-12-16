package research

// H1-2026-001 全市场 PIT 池数据集（只读 research.db）与分阶段 runner。
// 该文件不修改 DB/config/生产服务；仅把同一份冻结规则应用于 V0–V4。

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/backtest"
	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

// H1DataManifest 记录全市场 PIT 池的冻结口径与数据指纹。
type H1DataManifest struct {
	Schema            string `json:"schema"`
	SourceDB          string `json:"source_db"`
	Start             string `json:"start"`
	End               string `json:"end"`
	IndexBars         int    `json:"index_bars"`
	Codes             int    `json:"codes"`
	Bars              int    `json:"bars"`
	SkippedST         int    `json:"skipped_st"`
	SkippedSuspended  int    `json:"skipped_suspended"`
	SkippedNoLimit    int    `json:"skipped_no_limit"`
	SkippedNewListing int    `json:"skipped_new_listing"`
	SkippedBJ         int    `json:"skipped_bj_codes"`
	UniverseRule      string `json:"universe_rule"`
	FingerprintSHA256 string `json:"fingerprint_sha256"`
	BuiltAt           string `json:"built_at"`
}

// LoadH1MarketDataset 从 research.db 只读构建 H1 主判定池（沪深全市场 PIT，排除北交所/ST/停牌/上市<60 交易日/无涨跌幅）。
func LoadH1MarketDataset(dbPath string, logf func(string, ...any)) (backtest.Dataset, *H1DataManifest, error) {
	if abs, err := filepath.Abs(dbPath); err == nil {
		dbPath = abs
	}
	db, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro&_pragma=busy_timeout(10000)")
	if err != nil {
		return backtest.Dataset{}, nil, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	// 1) 指数交易日
	rows, err := db.Query(`SELECT date,open,high,low,close,volume FROM mkt_index_bar WHERE code=? AND date>=? AND date<=? ORDER BY date`, IndexCode, DefaultStart, DefaultEnd)
	if err != nil {
		return backtest.Dataset{}, nil, fmt.Errorf("查询指数: %w", err)
	}
	var index []model.Bar
	for rows.Next() {
		var d string
		var o, h, l, c, v float64
		if err := rows.Scan(&d, &o, &h, &l, &c, &v); err != nil {
			rows.Close()
			return backtest.Dataset{}, nil, err
		}
		index = append(index, model.Bar{Date: d, Open: o, High: h, Low: l, Close: c, Volume: int64(math.Round(v / 100))})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return backtest.Dataset{}, nil, err
	}
	if len(index) == 0 {
		return backtest.Dataset{}, nil, fmt.Errorf("指数在区间内无数据")
	}

	// 2) 证券名称（仅沪深，排除北交所）
	secRows, err := db.Query(`SELECT code,name,exchange FROM mkt_security`)
	if err != nil {
		return backtest.Dataset{}, nil, err
	}
	names := map[string]string{}
	eligible := map[string]bool{}
	skippedBJ := 0
	for secRows.Next() {
		var code, name, exch string
		if err := secRows.Scan(&code, &name, &exch); err != nil {
			secRows.Close()
			return backtest.Dataset{}, nil, err
		}
		if exch == "bj" {
			skippedBJ++
			continue
		}
		if exch != "sh" && exch != "sz" {
			continue
		}
		if name != "" {
			names[code] = name
		}
		eligible[code] = true
	}
	secRows.Close()
	if err := secRows.Err(); err != nil {
		return backtest.Dataset{}, nil, err
	}

	// 3) 全市场前复权日线 + 当日状态（PIT 过滤）
	q, err := db.Query(`SELECT q.code,q.date,q.open,q.high,q.low,q.close,q.volume,
		s.is_suspended,s.is_st,s.no_limit,s.list_days
		FROM mkt_daily_bar_qfq q
		JOIN mkt_security_status s ON s.code=q.code AND s.date=q.date
		WHERE q.date>=? AND q.date<=?
		ORDER BY q.code,q.date`, DefaultStart, DefaultEnd)
	if err != nil {
		return backtest.Dataset{}, nil, fmt.Errorf("查询全市场日线: %w", err)
	}
	defer q.Close()

	barHash := sha256.New()
	writeHash := func(format string, args ...any) {
		fmt.Fprintf(barHash, format, args...)
	}
	for _, b := range index {
		writeHash("I,%s,%.4f,%.4f,%.4f,%.4f,%d\n", b.Date, b.Open, b.High, b.Low, b.Close, b.Volume)
	}

	bars := map[string][]model.Bar{}
	codeOrder := []string{}
	curCode := ""
	seq := 0
	var skippedST, skippedSusp, skippedNoLimit, skippedNew, barCount int
	var lastCode string
	var lastBar []model.Bar
	flush := func() {
		if curCode != "" {
			if len(lastBar) > 0 {
				bars[curCode] = lastBar
				codeOrder = append(codeOrder, curCode)
			}
			lastBar = nil
		}
	}
	for q.Next() {
		var code, date string
		var o, h, l, c, vol float64
		var susp, st, noLim, listDays int
		if err := q.Scan(&code, &date, &o, &h, &l, &c, &vol, &susp, &st, &noLim, &listDays); err != nil {
			return backtest.Dataset{}, nil, err
		}
		if code != curCode {
			flush()
			curCode = code
			seq = 0
			lastCode = code
		}
		if !eligible[code] {
			continue
		}
		seq++
		// 新股过滤：status.list_days（>0 时）与首根 bar 代理交易日数均须 >=60。
		if st == 1 {
			skippedST++
			continue
		}
		if susp == 1 {
			skippedSusp++
			continue
		}
		if noLim == 1 || (listDays > 0 && listDays < 60) || seq < 60 {
			skippedNew++
			continue
		}
		b := model.Bar{
			Date: date, Open: roundN(o, 4), High: roundN(h, 4), Low: roundN(l, 4), Close: roundN(c, 4),
			Volume: int64(math.Round(vol / 100)),
		}
		if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.High < b.Low {
			continue
		}
		lastBar = append(lastBar, b)
		barCount++
		writeHash("B,%s,%s,%.4f,%.4f,%.4f,%.4f,%d\n", code, date, b.Open, b.High, b.Low, b.Close, b.Volume)
	}
	flush()
	if err := q.Err(); err != nil {
		return backtest.Dataset{}, nil, err
	}

	// 移除因过滤后无 bar 的代码（理论上不会有）
	_ = lastCode
	ds := backtest.Dataset{Codes: codeOrder, Names: names, Bars: bars, Index: index}
	mf := &H1DataManifest{
		Schema: "h1-full-market-pit-v1", SourceDB: dbPath, Start: DefaultStart, End: DefaultEnd,
		IndexBars: len(index), Codes: len(codeOrder), Bars: barCount,
		SkippedST: skippedST, SkippedSuspended: skippedSusp, SkippedNoLimit: skippedNoLimit,
		SkippedNewListing: skippedNew, SkippedBJ: skippedBJ,
		UniverseRule:      "沪深主板/创业板/科创板（排除北交所）；当日 status.is_st=1、is_suspended=1、no_limit=1 剔除；上市交易日 <60 剔除（status.list_days>0 取该值，否则用快照内首根 bar 起的交易日数代理）；价格/成交量取自 mkt_daily_bar_qfq（后复权转前复权口径已由该表固化，成交量为手）。",
		FingerprintSHA256: hex.EncodeToString(barHash.Sum(nil)),
		BuiltAt:           time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05 -0700"),
	}
	if logf != nil {
		logf("H1 数据集：codes=%d bars=%d index=%d（跳过 ST=%d 停牌=%d 新股=%d 北交所代码=%d）指纹=%s",
			mf.Codes, mf.Bars, mf.IndexBars, mf.SkippedST, mf.SkippedSuspended, mf.SkippedNewListing, mf.SkippedBJ, mf.FingerprintSHA256[:16])
	}
	return ds, mf, nil
}

// H1VariantResult 单个变体在若干窗口上的结果。
type H1VariantResult struct {
	ID         string                    `json:"id"`
	Name       string                    `json:"name"`
	Experiment strategy.ExperimentConfig `json:"experiment"`
	Windows    map[string]WindowMetrics  `json:"windows"`
	Daily      map[string][]float64      `json:"daily,omitempty"`
	ExcessHS   map[string][]float64      `json:"excess_hs300,omitempty"`
	ExcessPool map[string][]float64      `json:"excess_pool,omitempty"`
	RoundTrips []H1RoundTrip             `json:"round_trips,omitempty"`
}

// H1RoundTrip 精简交易记录用于稳健性与归因。
type H1RoundTrip struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	EntryDate string  `json:"entry_date"`
	ExitDate  string  `json:"exit_date"`
	ReturnPct float64 `json:"return_pct"`
	PnL       float64 `json:"pnl"`
	Days      int     `json:"days"`
	Reason    string  `json:"reason"`
}

// H1DiffStat 变体相对 V0 的日超额差统计。
type H1DiffStat struct {
	VariantID    string  `json:"variant_id"`
	Window       string  `json:"window"`
	MeanDaily    float64 `json:"mean_daily"`
	AnnMean      float64 `json:"ann_mean"`
	NWT          float64 `json:"newey_west_t"`
	NWPOneSide   float64 `json:"newey_west_p_one_sided"`
	BootstrapPos float64 `json:"bootstrap_positive_prob"`
	CI90LowAnn   float64 `json:"ci90_low_ann"`
	CI90HighAnn  float64 `json:"ci90_high_ann"`
}

// H1ExtraRun 成本敏感性/参数邻域运行。
type H1ExtraRun struct {
	Label       string                    `json:"label"`
	VariantID   string                    `json:"variant_id"`
	SlippageBps float64                   `json:"slippage_bps"`
	Experiment  strategy.ExperimentConfig `json:"experiment"`
	Window      WindowMetrics             `json:"window"`
}

// H1ResultBundle 分阶段结果包。
type H1ResultBundle struct {
	ExpID        string            `json:"exp_id"`
	Stage        string            `json:"stage"`
	GeneratedAt  string            `json:"generated_at"`
	SnapshotID   string            `json:"source_snapshot_id"`
	Data         *H1DataManifest   `json:"data"`
	Windows      []string          `json:"windows"`
	Variants     []H1VariantResult `json:"variants"`
	DiffStats    []H1DiffStat      `json:"diff_stats,omitempty"`
	CostRows     []H1ExtraRun      `json:"cost_sensitivity,omitempty"`
	Neighborhood []H1ExtraRun      `json:"neighborhood,omitempty"`
	Robustness   map[string]any    `json:"robustness,omitempty"`
	Verdict      map[string]any    `json:"verdict,omitempty"`
	CodeHead     string            `json:"code_head,omitempty"`
	Notes        []string          `json:"notes,omitempty"`
}

// RunH1Stage 运行 H1 指定阶段：dev | oos | lockbox；仅按预注册窗口计算指标，不修改生产。
func RunH1Stage(opts RunOptions, dbPath string, logf func(string, ...any)) (*H1ResultBundle, error) {
	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		return nil, err
	}
	ds, dm, err := LoadH1MarketDataset(dbPath, logf)
	if err != nil {
		return nil, err
	}
	windows := []Window{
		{Name: "dev", Start: "2024-01-02", End: "2025-06-30"},
		{Name: "oos", Start: "2025-07-01", End: "2026-06-30"},
		{Name: "lockbox", Start: "2026-07-01", End: "2026-12-15"},
		{Name: "full", Start: "2024-01-02", End: "2026-12-15"},
	}
	var use []Window
	keepDaily := false
	switch opts.Stage {
	case "dev":
		use = []Window{windows[0]}
		keepDaily = false
	case "oos":
		use = []Window{windows[0], windows[1]}
		keepDaily = true
	case "lockbox":
		use = windows
		keepDaily = false
	default:
		return nil, fmt.Errorf("未知 H1 阶段：%s", opts.Stage)
	}
	b := &H1ResultBundle{
		ExpID: "H1-2026-001", Stage: opts.Stage,
		GeneratedAt: time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05 -0700"),
		SnapshotID:  "research.db:" + dm.FingerprintSHA256[:16], Data: dm,
	}
	for _, w := range use {
		b.Windows = append(b.Windows, w.Name)
	}
	runOne := func(id string, name string, exp strategy.ExperimentConfig, slip float64) (*H1VariantResult, error) {
		v := Variant{ID: id, Name: name, Experiment: exp}
		out, err := RunVariant(ds, cfg, v, slip, strategy.Config{}, use)
		if err != nil {
			return nil, err
		}
		vr := &H1VariantResult{ID: id, Name: name, Experiment: exp, Windows: out.Windows}
		if keepDaily {
			vr.Daily = out.Daily
			vr.ExcessHS = out.ExcessHS300
			vr.ExcessPool = out.ExcessPool
		}
		if opts.Stage == "oos" || opts.Stage == "lockbox" {
			// 仅保留目标窗口内交易用于归因/去最大贡献股（按退出日期过滤）
			lo, hi := "2025-07-01", "2026-06-30"
			if opts.Stage == "lockbox" {
				lo, hi = "2026-07-01", "2026-12-15"
			}
			for _, rt := range out.Result.RoundTrips {
				if rt.ExitDate >= lo && rt.ExitDate <= hi {
					vr.RoundTrips = append(vr.RoundTrips, H1RoundTrip{
						Code: rt.Code, Name: rt.Name, EntryDate: rt.EntryDate, ExitDate: rt.ExitDate,
						ReturnPct: rt.ReturnPct, PnL: rt.PnL, Days: rt.Days, Reason: rt.Reason,
					})
				}
			}
		}
		return vr, nil
	}

	// 全部变体（主判定必须 V0–V4 全跑）
	for _, hv := range H1Variants {
		t0 := time.Now()
		vr, err := runOne(hv.ID, hv.Name, hv.Experiment, 5)
		if err != nil {
			return nil, err
		}
		b.Variants = append(b.Variants, *vr)
		if logf != nil {
			w := use[len(use)-1].Name
			m := vr.Windows[w]
			logf("H1 %s %s（%s）: ret=%.2f%% ann=%.2f%% excessHS300Ann=%.2fpp excessPoolAnn=%.2fpp mdd=%.2f%% sharpe=%.2f turnoverAnn=%.1fx closed=%d 用时 %s",
				opts.Stage, hv.ID, w, m.TotalReturn*100, m.Annualized*100, m.ExcessHS300Ann*100, m.ExcessPoolAnn*100, m.MaxDrawdown*100, m.Sharpe, m.TurnoverAnnualized, m.ClosedTrades, time.Since(t0).Round(time.Millisecond))
		}
	}

	if opts.Stage == "oos" {
		// 1) 相对 V0 的日超额差统计（主判定窗口 OOS）
		v0 := b.Variants[0]
		for _, vr := range b.Variants[1:] {
			ds := diffSeries(vr.ExcessHS["oos"], v0.ExcessHS["oos"])
			mean, t, p := NeweyWestStat(ds, 5)
			_, lo, hi := BlockBootstrapCI(ds, 10, 5000, 20261216, 0.10, MeanStat)
			b.DiffStats = append(b.DiffStats, H1DiffStat{
				VariantID: vr.ID, Window: "oos", MeanDaily: mean, AnnMean: mean * 252,
				NWT: t, NWPOneSide: p, BootstrapPos: bootstrapPositiveProb(ds, 10, 5000, 20261216),
				CI90LowAnn: lo * 252, CI90HighAnn: hi * 252,
			})
		}
		// 2) 成本敏感性 10/20bp（V0 与 V4 主对比）
		for _, slip := range []float64{10, 20} {
			type pair struct {
				id  string
				exp strategy.ExperimentConfig
			}
			for _, p := range []pair{{id: "V0", exp: strategy.ExperimentConfig{}}, {id: "V4", exp: H1Variants[4].Experiment}} {
				vr, err := runOne(p.id, p.id, p.exp, slip)
				if err != nil {
					return nil, err
				}
				m := vr.Windows["oos"]
				b.CostRows = append(b.CostRows, H1ExtraRun{
					Label: fmt.Sprintf("%s@%gbp", p.id, slip), VariantID: p.id, SlippageBps: slip,
					Experiment: p.exp, Window: m,
				})
				if logf != nil {
					logf("H1 成本敏感性 %s slip=%gbp: ret=%.2f%% excessHS300Ann=%.2fpp mdd=%.2f%%", p.id, slip, m.TotalReturn*100, m.ExcessHS300Ann*100, m.MaxDrawdown*100)
				}
			}
		}
		// 3) V4 参数邻域：F 阈值 ±10%（0.72 / 0.88）；量比阈值不适用于 V4 公式
		for _, thr := range []float64{0.72, 0.88} {
			exp := strategy.ExperimentConfig{SwingV2Variant: 4, SwingV2FThreshold: thr}
			vr, err := runOne("V4", "V4", exp, 5)
			if err != nil {
				return nil, err
			}
			m := vr.Windows["oos"]
			b.Neighborhood = append(b.Neighborhood, H1ExtraRun{
				Label: fmt.Sprintf("V4-F%.2f", thr), VariantID: "V4", SlippageBps: 5, Experiment: exp, Window: m,
			})
			if logf != nil {
				logf("H1 邻域 V4 F>=%.2f: ret=%.2f%% excessHS300Ann=%.2fpp mdd=%.2f%%", thr, m.TotalReturn*100, m.ExcessHS300Ann*100, m.MaxDrawdown*100)
			}
		}
		// 4) 稳健性：去最大贡献股 / 去最优月
		b.Robustness = h1Robustness(b)
		// 5) 判定
		b.Verdict = h1Evaluate(b)
	}
	if opts.Stage == "lockbox" {
		b.Verdict = h1LockboxVerdict(b)
	}
	if opts.BaseDir != "" {
		if err := os.MkdirAll(opts.BaseDir, 0o755); err != nil {
			return nil, err
		}
		fp := filepath.Join(opts.BaseDir, opts.Stage+"_bundle.json")
		jb, _ := json.MarshalIndent(b, "", " ")
		if err := os.WriteFile(fp, append(jb, '\n'), 0o644); err != nil {
			return nil, err
		}
		if logf != nil {
			logf("H1 阶段产物：%s", fp)
		}
		if opts.Stage == "oos" {
			// 冻结 bundle 指纹
			hb := sha256.Sum256(jb)
			_ = os.WriteFile(filepath.Join(opts.BaseDir, "oos_frozen.sha256"), []byte(hex.EncodeToString(hb[:])+"  oos_bundle.json\n"), 0o644)
		}
	}
	return b, nil
}

func diffSeries(a, b []float64) []float64 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	d := make([]float64, n)
	for i := 0; i < n; i++ {
		d[i] = a[i] - b[i]
	}
	return d
}

// bootstrapPositiveProb 块自助重采样下均值为正的比例。
func bootstrapPositiveProb(x []float64, block, reps int, seed int64) float64 {
	n := len(x)
	if n == 0 {
		return 0
	}
	if block < 1 {
		block = 1
	}
	state := uint64(seed)
	next := func() uint64 {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		return state
	}
	pos := 0
	buf := make([]float64, 0, n+block)
	for r := 0; r < reps; r++ {
		buf = buf[:0]
		for len(buf) < n {
			s := int(next() % uint64(n))
			for j := 0; j < block && len(buf) < n; j++ {
				buf = append(buf, x[(s+j)%n])
			}
		}
		sum := 0.0
		for _, v := range buf {
			sum += v
		}
		if sum > 0 {
			pos++
		}
	}
	return float64(pos) / float64(reps)
}

func h1Robustness(b *H1ResultBundle) map[string]any {
	out := map[string]any{}
	find := func(id string) *H1VariantResult {
		for i := range b.Variants {
			if b.Variants[i].ID == id {
				return &b.Variants[i]
			}
		}
		return nil
	}
	v0, v4 := find("V0"), find("V4")
	if v0 == nil || v4 == nil {
		return out
	}
	// 去最大贡献股：按 OOS 平仓交易 PnL 汇总到个股，扣除最大贡献股 PnL 后的区间收益与超额。
	contrib := map[string]float64{}
	for _, rt := range v4.RoundTrips {
		contrib[rt.Code] += rt.PnL
	}
	topCode, topPnL := "", 0.0
	for c, p := range contrib {
		if p > topPnL {
			topCode, topPnL = c, p
		}
	}
	base := v4.Windows["oos"].BaseEquity
	if base <= 0 {
		base = 1000000
	}
	adjRet := v4.Windows["oos"].TotalReturn - topPnL/base
	benchRet := v4.Windows["oos"].BenchmarkHS300Return
	benchPool := v4.Windows["oos"].BenchmarkPoolReturn
	out["top_contributor_code"] = topCode
	out["top_contributor_pnl"] = topPnL
	out["top_contributor_share_of_return"] = topPnL / (base * math.Max(v4.Windows["oos"].TotalReturn, 1e-9))
	out["v4_adj_return_without_top_contributor"] = adjRet
	out["v4_adj_excess_hs300_without_top_contributor"] = adjRet - benchRet
	out["v4_adj_excess_pool_without_top_contributor"] = adjRet - benchPool
	out["n_contributors"] = len(contrib)
	// 去最优月：按月度策略/HS300 收益序列（由日序列复合），剔除策略收益最高月份后重新复合。
	daily := v4.Daily["oos"]
	benchDaily := v4.ExcessHS["oos"]
	if len(daily) > 0 && len(benchDaily) == len(daily) {
		// 从超额日收益反推基准日收益：excess = (1+r)/(1+b)-1 → b = (1+r)/(1+ex)-1
		monthly := map[string][2]float64{}
		// 需日期映射：日序列与 OOS 交易日对应，从 v4 的 round trips 无法获得日期，改用索引按 21 日近似月
		n := len(daily)
		for i := 0; i < n; i++ {
			key := fmt.Sprintf("M%02d", i/21)
			ex := benchDaily[i]
			bret := (1+daily[i])/(1+ex) - 1
			cur := monthly[key]
			cur[0] = (1+cur[0])*(1+daily[i]) - 1
			cur[1] = (1+cur[1])*(1+bret) - 1
			monthly[key] = cur
		}
		bestKey, bestRet := "", -1e9
		for k, v := range monthly {
			if v[0] > bestRet {
				bestKey, bestRet = k, v[0]
			}
		}
		s, bmk := 1.0, 1.0
		for k, v := range monthly {
			if k == bestKey {
				continue
			}
			s *= 1 + v[0]
			bmk *= 1 + v[1]
		}
		out["best_month"] = bestKey
		out["best_month_return"] = bestRet
		out["v4_return_without_best_month"] = s - 1
		out["v4_benchmark_return_without_best_month"] = bmk - 1
		out["v4_excess_without_best_month"] = (s - 1) - (bmk - 1)
	}
	return out
}

func h1Evaluate(b *H1ResultBundle) map[string]any {
	out := map[string]any{}
	find := func(id string) *H1VariantResult {
		for i := range b.Variants {
			if b.Variants[i].ID == id {
				return &b.Variants[i]
			}
		}
		return nil
	}
	v0, v4 := find("V0"), find("V4")
	if v0 == nil || v4 == nil {
		return out
	}
	m0, m4 := v0.Windows["oos"], v4.Windows["oos"]
	dExcessAnn := (m4.ExcessHS300Ann - m0.ExcessHS300Ann) * 100
	dExcessPoolAnn := (m4.ExcessPoolAnn - m0.ExcessPoolAnn) * 100
	dRet := (m4.TotalReturn - m0.TotalReturn) * 100
	dMDD := (m4.MaxDrawdown - m0.MaxDrawdown) * 100
	checks := map[string]any{}
	checks["delta_excess_hs300_ann_pp"] = dExcessAnn
	checks["delta_excess_pool_ann_pp"] = dExcessPoolAnn
	checks["delta_total_return_pp"] = dRet
	checks["delta_mdd_pp"] = dMDD
	checks["v4_turnover_ann"] = m4.TurnoverAnnualized

	falsified := []string{}
	if dExcessAnn < 2.0 {
		falsified = append(falsified, fmt.Sprintf("OOS Δ年化超额HS300 %.2fpp < +2.0pp", dExcessAnn))
	}
	if dRet < 0 {
		falsified = append(falsified, fmt.Sprintf("OOS 成本后区间收益低于 V0（Δ %.2fpp）", dRet))
	}
	if dMDD > 3.0 {
		falsified = append(falsified, fmt.Sprintf("OOS MDD 恶化 %.2fpp > 3.0pp", dMDD))
	}
	if m4.TurnoverAnnualized > 30 {
		falsified = append(falsified, fmt.Sprintf("OOS 年换手 %.1fx > 30x", m4.TurnoverAnnualized))
	}
	// 统计：V4-V0 日超额差 NW t>=1.5 或 bootstrap 正概率>=90%
	var v4diff *H1DiffStat
	for i := range b.DiffStats {
		if b.DiffStats[i].VariantID == "V4" {
			v4diff = &b.DiffStats[i]
		}
	}
	if v4diff != nil {
		checks["v4_newey_west_t"] = v4diff.NWT
		checks["v4_bootstrap_positive_prob"] = v4diff.BootstrapPos
		if !(v4diff.NWT >= 1.5 || v4diff.BootstrapPos >= 0.90) {
			falsified = append(falsified, fmt.Sprintf("统计不显著（NW t=%.2f<1.5 且 bootstrap 正概率 %.1f%%<90%%）", v4diff.NWT, v4diff.BootstrapPos*100))
		}
	} else {
		falsified = append(falsified, "缺少 V4-V0 日超额差统计")
	}
	// 邻域方向：两个阈值下 V4 相对 V0 的 Δ超额HS300年化均需 >0（与主方向一致）
	robustNeigh := true
	neighRows := []map[string]any{}
	for _, n := range b.Neighborhood {
		d := (n.Window.ExcessHS300Ann - m0.ExcessHS300Ann) * 100
		neighRows = append(neighRows, map[string]any{"label": n.Label, "delta_excess_hs300_ann_pp": d, "total_return": n.Window.TotalReturn, "mdd": n.Window.MaxDrawdown})
		if d <= 0 {
			robustNeigh = false
		}
	}
	checks["neighborhood"] = neighRows
	if !robustNeigh {
		falsified = append(falsified, "参数邻域（F 阈值 ±10%）方向反转或未优过 V0")
	}
	// 成本敏感性：10/20bp 下 V4 相对 V0 的 Δ收益需 >0（主方向不变）
	costOK := true
	costRows := []map[string]any{}
	costBy := map[string]map[float64]WindowMetrics{}
	for _, c := range b.CostRows {
		if costBy[c.VariantID] == nil {
			costBy[c.VariantID] = map[float64]WindowMetrics{}
		}
		costBy[c.VariantID][c.SlippageBps] = c.Window
	}
	for _, slip := range []float64{10, 20} {
		if m0c, ok := costBy["V0"][slip]; ok {
			if m4c, ok2 := costBy["V4"][slip]; ok2 {
				d := (m4c.TotalReturn - m0c.TotalReturn) * 100
				costRows = append(costRows, map[string]any{"slippage_bps": slip, "delta_total_return_pp": d})
				if d <= 0 {
					costOK = false
				}
			}
		}
	}
	checks["cost_sensitivity"] = costRows
	if !costOK {
		falsified = append(falsified, "成本敏感性 10/20bp 下 V4 相对 V0 收益增量为非正")
	}
	// 稳健性：去最大贡献股/去最优月后超额 >0
	if b.Robustness != nil {
		if ex, ok := b.Robustness["v4_adj_excess_hs300_without_top_contributor"].(float64); ok && ex <= 0 {
			falsified = append(falsified, "去最大贡献股后超额HS300 ≤0")
		}
		if ex, ok := b.Robustness["v4_excess_without_best_month"].(float64); ok && ex <= 0 {
			falsified = append(falsified, "去最优月后超额 ≤0")
		}
		checks["robustness"] = b.Robustness
	}
	checks["falsified"] = falsified
	checks["v4_passed"] = len(falsified) == 0
	out["checks"] = checks
	if len(falsified) == 0 {
		out["decision"] = "V4 通过 OOS 主判定与稳健性检验：待 lockbox 非盲确认后才可进入 H9/G2 评审；未上线前不得启用。"
	} else {
		out["decision"] = "V4 未通过 OOS 主判定：" + strings.Join(falsified, "；") + "。按预注册归档为负结果，保留 swing_v1 线上基线。"
	}
	return out
}

func h1LockboxVerdict(b *H1ResultBundle) map[string]any {
	out := map[string]any{}
	find := func(id string) *H1VariantResult {
		for i := range b.Variants {
			if b.Variants[i].ID == id {
				return &b.Variants[i]
			}
		}
		return nil
	}
	v0, v4 := find("V0"), find("V4")
	if v0 == nil || v4 == nil {
		return out
	}
	m0, m4 := v0.Windows["lockbox"], v4.Windows["lockbox"]
	dRet := (m4.TotalReturn - m0.TotalReturn) * 100
	dExcess := (m4.ExcessHS300Ann - m0.ExcessHS300Ann) * 100
	out["delta_total_return_pp"] = dRet
	out["delta_excess_hs300_ann_pp"] = dExcess
	out["direction_reversed"] = dRet < 0 || dExcess < 0
	out["note"] = "lockbox 为非盲确认（G0/Wave2 已披露 2026 结果）；仅作方向确认，不用于选择变体或调参。方向反转则降级不进入影子/G3。"
	return out
}

// 确保 sort 在后续扩展使用（保留导入一致性）。
var _ = sort.Strings
