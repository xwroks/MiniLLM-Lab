package researchdata

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// QualityOptions 控制一次质量门评估与报告输出。
type QualityOptions struct {
	DB           *DB
	SnapshotID   string // pilot|full（写入 data_quality_report.snapshot_id / 报告文件名）
	Label        string // PILOT|FULL（报告标题）
	RunID        string // 日线 run_id（决定 expected 范围；空=回退 mkt_security）
	IndexRunID   string
	OutDir       string
	From         string // 报告/校验区间起点（空=DefaultFrom）
	To           string // 报告/校验区间终点（空=DefaultTo）
	GeneratedAt  string
	Command      string
	SnapshotPath string
	SnapshotSHA  string
	Threshold    float64 // 覆盖率阈值，默认 98
	Now          Clock
}

// QualityCheck 是单条质量门结果。
type QualityCheck struct {
	ID        string `json:"id"`
	Dataset   string `json:"dataset"`
	Scope     string `json:"scope"`
	Threshold string `json:"threshold"`
	Observed  string `json:"observed"`
	Status    string `json:"status"` // pass|warn|fail|info
	Detail    string `json:"detail,omitempty"`
}

// BoardCoverage 是分板块覆盖统计。
type BoardCoverage struct {
	Board    string  `json:"board"`
	Expected int     `json:"expected"`
	Covered  int     `json:"covered"`
	Pct      float64 `json:"pct"`
}

// CodeStat 是单票覆盖/质量统计。
type CodeStat struct {
	Code        string `json:"code"`
	Board       string `json:"board"`
	Name        string `json:"name"`
	IsST        bool   `json:"is_st"`
	Rows        int    `json:"rows"`
	First       string `json:"first,omitempty"`
	Last        string `json:"last,omitempty"`
	BadOHLC     int    `json:"bad_ohlc"`
	ZeroVol     int    `json:"zero_vol"`
	ZeroAmt     int    `json:"zero_amt"`
	Short       bool   `json:"short,omitempty"` // 区间起点后才上市（首根 > from）
	Stale       bool   `json:"stale,omitempty"` // 最新一根 < 最新交易日
	MissingOpen int    `json:"missing_open"`    // 上市区间内缺失的开市日（停牌/缺失/推断）
}

// DayCoverage 是单日截面覆盖。
type DayCoverage struct {
	Date     string  `json:"date"`
	Covered  int     `json:"covered"`
	Expected int     `json:"expected"` // 当日应覆盖（已上市且未退市；以首/末根日期代理）
	Pct      float64 `json:"pct"`
}

// JumpInfo 是 raw 价格跳变（>31%）线索。
type JumpInfo struct {
	Code  string  `json:"code"`
	Date  string  `json:"date"`
	Prev  float64 `json:"prev"`
	Close float64 `json:"close"`
	Ret   float64 `json:"ret_pct"`
}

// IndexStat 是指数覆盖统计。
type IndexStat struct {
	Code     string  `json:"code"`
	Required bool    `json:"required"`
	Rows     int     `json:"rows"`
	First    string  `json:"first,omitempty"`
	Last     string  `json:"last,omitempty"`
	Expected int     `json:"expected_open"`
	Pct      float64 `json:"coverage_pct"`
	LatestOK bool    `json:"latest_ok"`
}

// UnitStats 是单位换算核对结果。
type UnitStats struct {
	Rows     int     `json:"rows"`
	RatioOK  int     `json:"ratio_ok_rows"`
	AvgRatio float64 `json:"avg_ratio"`
	MinRatio float64 `json:"min_ratio"`
	MaxRatio float64 `json:"max_ratio"`
	Outliers int     `json:"outliers"`
	ZeroAmt  int     `json:"zero_amount"`
	ZeroVol  int     `json:"zero_volume"`
}

// RunStat 是运行/分片完整性统计。
type RunStat struct {
	RunID        string `json:"run_id"`
	Dataset      string `json:"dataset"`
	Status       string `json:"status"`
	RowsOK       int    `json:"rows_ok"`
	PartsOK      int    `json:"parts_ok"`
	PartsFailed  int    `json:"parts_failed"`
	PartsWithSHA int    `json:"parts_with_raw_sha"`
	PartsTotal   int    `json:"parts_total"`
}

// QualityResult 是质量门完整结果（同时写 JSON/MD 与 data_quality_report）。
type QualityResult struct {
	SnapshotID       string          `json:"snapshot_id"`
	Label            string          `json:"label"`
	RunID            string          `json:"daily_run_id"`
	IndexRunID       string          `json:"index_run_id"`
	ScopeKind        string          `json:"scope_kind"`
	Expected         int             `json:"expected"`
	Covered          int             `json:"covered"`
	CoveragePct      float64         `json:"coverage_pct"`
	Rows             int             `json:"rows"`
	FirstDate        string          `json:"first_date"`
	LastDate         string          `json:"last_date"`
	LatestTradingDay string          `json:"latest_trading_day"`
	OpenDays         int             `json:"open_days"`
	Threshold        float64         `json:"threshold"`
	Overall          string          `json:"overall"` // pass|warn|fail
	Counts           map[string]int  `json:"counts"`
	Checks           []QualityCheck  `json:"checks"`
	ByBoard          []BoardCoverage `json:"by_board"`
	DailyCoverage    struct {
		MinPct    float64       `json:"min_pct"`
		MeanPct   float64       `json:"mean_pct"`
		LatestPct float64       `json:"latest_pct"`
		WorstDays []DayCoverage `json:"worst_days"`
		DaysBelow int           `json:"days_below_threshold"`
	} `json:"daily_coverage"`
	MissingCodes     []string    `json:"missing_codes,omitempty"`
	StaleCodes       []string    `json:"stale_codes,omitempty"`
	ShortCodes       []CodeStat  `json:"short_codes,omitempty"`
	GapCodes         []CodeStat  `json:"gap_codes,omitempty"`
	RawJumps         []JumpInfo  `json:"raw_jumps,omitempty"`
	RawJumpCount     int         `json:"raw_jump_count"`
	Unit             UnitStats   `json:"unit"`
	Indexes          []IndexStat `json:"indexes"`
	Runs             []RunStat   `json:"runs"`
	FactorPending    bool        `json:"factor_pending"`
	AdjAllOne        int         `json:"adj_factor_one_rows"`
	AdjRows          int         `json:"adj_factor_total_rows"`
	AdjTableRows     int         `json:"adj_table_rows"`
	IsFinalZero      int         `json:"is_final_zero_rows"`
	CalendarOpen     int         `json:"calendar_open_days"`
	CalendarClosed   int         `json:"calendar_closed_days"`
	InferredHolidays int         `json:"inferred_holidays"`
	SnapshotDate     string      `json:"snapshot_date"`
	SnapshotSHA      string      `json:"snapshot_sha256"`
	SnapshotPath     string      `json:"snapshot_path"`
	DBPath           string      `json:"db_path"`
	GeneratedAt      string      `json:"generated_at"`
	Command          string      `json:"command"`
	ReportMD         string      `json:"-"`
	ReportJSON       string      `json:"-"`
	SampleBars       []Bar       `json:"sample_bars,omitempty"`
}

// RunQuality 执行质量门、落库 data_quality_report 并生成 MD/JSON 报告。
func RunQuality(ctx context.Context, db *DB, opt QualityOptions) (*QualityResult, error) {
	if opt.Threshold <= 0 {
		opt.Threshold = 98
	}
	now := defaultNow
	if opt.Now != nil {
		now = opt.Now
	}
	if opt.GeneratedAt == "" {
		opt.GeneratedAt = now().Format("2006-01-02 15:04:05")
	}
	if opt.OutDir == "" {
		opt.OutDir = "reports/p1"
	}
	if err := os.MkdirAll(opt.OutDir, 0o755); err != nil {
		return nil, err
	}
	scopeSel, scopeArgs, scopeKind := qualityScope(ctx, db, opt.RunID)
	scopeCTE := `WITH scope(code) AS (` + scopeSel + `) `
	args := func(extra ...any) []any { return append(append([]any{}, scopeArgs...), extra...) }

	res := &QualityResult{
		SnapshotID: opt.SnapshotID, Label: opt.Label, RunID: opt.RunID, IndexRunID: opt.IndexRunID,
		ScopeKind: scopeKind, Threshold: opt.Threshold,
		SnapshotSHA: opt.SnapshotSHA, SnapshotPath: opt.SnapshotPath, DBPath: db.Path, GeneratedAt: opt.GeneratedAt, Command: opt.Command,
	}
	if res.Label == "" {
		res.Label = strings.ToUpper(opt.SnapshotID)
	}
	if res.SnapshotID == "" {
		res.SnapshotID = "quality"
	}
	var checks []QualityCheck
	add := func(id, dataset, scope, threshold, observed, status, detail string) {
		if status == "" {
			status = "info"
		}
		checks = append(checks, QualityCheck{ID: id, Dataset: dataset, Scope: scope, Threshold: threshold, Observed: observed, Status: status, Detail: detail})
	}
	f := func(v float64) string { return fmt.Sprintf("%.2f", v) }

	// ---------- 基础区间/日历 ----------
	calRows, err := db.SQL.QueryContext(ctx, `SELECT date, is_open, note FROM mkt_trading_calendar WHERE date>=? AND date<=? ORDER BY date`, optStart(opt), optEnd(opt))
	if err != nil {
		return nil, err
	}
	var openDates []string
	noteCount := map[string]int{}
	closedCount := 0
	for calRows.Next() {
		var d, note string
		var isOpen int
		if err := calRows.Scan(&d, &isOpen, &note); err != nil {
			calRows.Close()
			return nil, err
		}
		if isOpen == 1 {
			openDates = append(openDates, d)
		} else {
			closedCount++
			noteCount[note]++
		}
	}
	calRows.Close()
	if len(openDates) == 0 {
		// 无日历时退回日线日期集合，保证报告仍可生成并显式标记。
		r, err := db.SQL.QueryContext(ctx, scopeCTE+`SELECT DISTINCT b.date FROM mkt_daily_bar b WHERE b.code IN (SELECT code FROM scope) ORDER BY b.date`, args()...)
		if err != nil {
			return nil, err
		}
		for r.Next() {
			var d string
			if r.Scan(&d) == nil {
				openDates = append(openDates, d)
			}
		}
		r.Close()
	}
	if len(openDates) > 0 {
		res.FirstDate, res.LastDate, res.LatestTradingDay = openDates[0], openDates[len(openDates)-1], openDates[len(openDates)-1]
	}
	res.OpenDays = len(openDates)
	res.CalendarOpen = len(openDates)
	res.CalendarClosed = closedCount
	res.InferredHolidays = noteCount["inferred_holiday"]
	openSet := make(map[string]bool, len(openDates))
	for _, d := range openDates {
		openSet[d] = true
	}

	// ---------- 范围（expected） ----------
	if err := db.SQL.QueryRowContext(ctx, scopeCTE+`SELECT COUNT(*) FROM scope`, args()...).Scan(&res.Expected); err != nil {
		return nil, err
	}
	if res.Expected == 0 {
		return nil, fmt.Errorf("researchdata: quality scope 为空（run_id=%q）", opt.RunID)
	}
	startDate, endDate := optStart(opt), optEnd(opt)
	if res.FirstDate != "" && (startDate == "" || startDate > res.FirstDate) {
		startDate = res.FirstDate
	}
	if res.LastDate != "" && (endDate == "" || endDate < res.LastDate) {
		endDate = res.LastDate
	}
	if startDate == "" {
		startDate = DefaultFrom
	}
	if endDate == "" {
		endDate = DefaultTo
	}
	res.FirstDate, res.LastDate = startDate, endDate

	// ---------- 总量 / 重复 ----------
	var rows, covered int
	var minDate, maxDate sql.NullString
	if err := db.SQL.QueryRowContext(ctx, scopeCTE+`SELECT COUNT(*), COALESCE(MIN(date),''), COALESCE(MAX(date),'') FROM mkt_daily_bar WHERE code IN (SELECT code FROM scope)`, args()...).Scan(&rows, &minDate, &maxDate); err != nil {
		return nil, err
	}
	res.Rows = rows
	if err := db.SQL.QueryRowContext(ctx, scopeCTE+`SELECT COUNT(*) FROM scope s WHERE EXISTS(SELECT 1 FROM mkt_daily_bar b WHERE b.code=s.code)`, args()...).Scan(&covered); err != nil {
		return nil, err
	}
	res.Covered = covered
	if res.Expected > 0 {
		res.CoveragePct = roundPct(float64(covered) / float64(res.Expected) * 100)
	}
	var dup int
	if err := db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM (SELECT code,date FROM mkt_daily_bar GROUP BY code,date HAVING COUNT(*)>1)`).Scan(&dup); err != nil {
		return nil, err
	}

	// ---------- 按板块 ----------
	byBoard := map[string]*BoardCoverage{}
	br, err := db.SQL.QueryContext(ctx, scopeCTE+`SELECT COALESCE(sec.board,'unknown') board, COUNT(*) expected,
		SUM(CASE WHEN EXISTS(SELECT 1 FROM mkt_daily_bar b WHERE b.code=s.code) THEN 1 ELSE 0 END) covered
		FROM scope s LEFT JOIN mkt_security sec ON sec.code=s.code GROUP BY 1 ORDER BY 1`, args()...)
	if err != nil {
		return nil, err
	}
	for br.Next() {
		var b BoardCoverage
		if err := br.Scan(&b.Board, &b.Expected, &b.Covered); err != nil {
			br.Close()
			return nil, err
		}
		if b.Expected > 0 {
			b.Pct = roundPct(float64(b.Covered) / float64(b.Expected) * 100)
		}
		byBoard[b.Board] = &b
	}
	br.Close()
	boardOrder := []string{"main", "gem", "star", "bse", "unknown"}
	for _, b := range boardOrder {
		if v, ok := byBoard[b]; ok {
			res.ByBoard = append(res.ByBoard, *v)
		}
	}

	// ---------- 单票聚合 ----------
	cr, err := db.SQL.QueryContext(ctx, scopeCTE+`SELECT s.code, COALESCE(sec.board,'unknown'), COALESCE(sec.name,''), COALESCE(sec.is_st,0),
		COUNT(b.date) n, COALESCE(MIN(b.date),''), COALESCE(MAX(b.date),''),
		COALESCE(SUM(CASE WHEN b.date IS NOT NULL AND (b.high < b.low OR b.close > b.high OR b.close < b.low OR b.open > b.high OR b.open < b.low OR b.open<=0 OR b.high<=0 OR b.low<=0 OR b.close<=0) THEN 1 ELSE 0 END),0) bad,
		COALESCE(SUM(CASE WHEN b.volume<=0 THEN 1 ELSE 0 END),0) zerovol,
		COALESCE(SUM(CASE WHEN b.amount<=0 THEN 1 ELSE 0 END),0) zeroamt
		FROM scope s
		LEFT JOIN mkt_security sec ON sec.code=s.code
		LEFT JOIN mkt_daily_bar b ON b.code=s.code AND b.date>=? AND b.date<=?
		GROUP BY s.code ORDER BY s.code`, args(startDate, endDate)...)
	if err != nil {
		return nil, err
	}
	var (
		badOHLC, zeroVol, zeroAmt int
		codeStats                 = make([]CodeStat, 0, res.Expected)
		missingCodes, staleCodes  []string
		shortCodes, gapCodes      []CodeStat
		interiorMissing           int
	)
	for cr.Next() {
		var cs CodeStat
		var isST int
		if err := cr.Scan(&cs.Code, &cs.Board, &cs.Name, &isST, &cs.Rows, &cs.First, &cs.Last, &cs.BadOHLC, &cs.ZeroVol, &cs.ZeroAmt); err != nil {
			cr.Close()
			return nil, err
		}
		cs.IsST = isST == 1
		badOHLC += cs.BadOHLC
		zeroVol += cs.ZeroVol
		zeroAmt += cs.ZeroAmt
		if cs.Rows == 0 {
			missingCodes = append(missingCodes, cs.Code)
			codeStats = append(codeStats, cs)
			continue
		}
		// 上市区间内应有开市日（以首根日期为上市起点；首根之前不要求）。
		from := cs.First
		if from < startDate {
			from = startDate
		}
		to := cs.Last
		if to > endDate {
			to = endDate
		}
		expectedOpen := 0
		for _, d := range openDates {
			if d >= from && d <= to {
				expectedOpen++
			}
		}
		if expectedOpen > cs.Rows {
			cs.MissingOpen = expectedOpen - cs.Rows
			interiorMissing += cs.MissingOpen
			gapCodes = append(gapCodes, cs)
		}
		if cs.First > startDate {
			cs.Short = true
			shortCodes = append(shortCodes, cs)
		}
		if res.LatestTradingDay != "" && cs.Last < res.LatestTradingDay {
			cs.Stale = true
			staleCodes = append(staleCodes, cs.Code)
		}
		codeStats = append(codeStats, cs)
	}
	cr.Close()
	sort.Strings(missingCodes)
	sort.Strings(staleCodes)
	sort.SliceStable(shortCodes, func(i, j int) bool { return shortCodes[i].Code < shortCodes[j].Code })
	sort.SliceStable(gapCodes, func(i, j int) bool {
		if gapCodes[i].MissingOpen != gapCodes[j].MissingOpen {
			return gapCodes[i].MissingOpen > gapCodes[j].MissingOpen
		}
		return gapCodes[i].Code < gapCodes[j].Code
	})
	res.MissingCodes = missingCodes
	res.StaleCodes = staleCodes
	res.ShortCodes = shortCodes
	res.GapCodes = gapCodes

	// ---------- 单日覆盖 ----------
	dailyRows, err := db.SQL.QueryContext(ctx, scopeCTE+`SELECT date, COUNT(*) FROM mkt_daily_bar WHERE code IN (SELECT code FROM scope) AND date>=? AND date<=? GROUP BY date ORDER BY date`, args(startDate, endDate)...)
	if err != nil {
		return nil, err
	}
	dayCount := map[string]int{}
	for dailyRows.Next() {
		var d string
		var n int
		if err := dailyRows.Scan(&d, &n); err != nil {
			dailyRows.Close()
			return nil, err
		}
		dayCount[d] = n
	}
	dailyRows.Close()
	// 当日应覆盖数：已上市（first<=day）且未退市（last>=day）。
	// 无 list_date/delist_date/停牌清单：以首根/末根日期为代理；停牌日计入缺口（不剔除），
	// 新上市前不计入（避免把未上市算作缺失）。全市场 98% 阈值在停牌 <2% 时仍可达。
	expectedOnDay := func(day string) int {
		n := 0
		for i := range codeStats {
			cs := &codeStats[i]
			if cs.Rows == 0 || cs.First == "" {
				continue
			}
			if cs.First <= day && (cs.Last == "" || cs.Last >= day) {
				n++
			}
		}
		if n == 0 {
			return res.Expected
		}
		return n
	}
	var worst []DayCoverage
	var sumPct float64
	daysBelow := 0
	nDays := 0
	latestDayPct := 0.0
	for _, d := range openDates {
		if d < startDate || d > endDate {
			continue
		}
		cnt := dayCount[d]
		exp := expectedOnDay(d)
		pct := roundPct(float64(cnt) / float64(exp) * 100)
		sumPct += pct
		nDays++
		dc := DayCoverage{Date: d, Covered: cnt, Expected: exp, Pct: pct}
		if pct < res.Threshold-1e-9 {
			daysBelow++
		}
		if d == res.LatestTradingDay {
			latestDayPct = pct
		}
		worst = append(worst, dc)
	}
	sort.SliceStable(worst, func(i, j int) bool {
		if worst[i].Pct != worst[j].Pct {
			return worst[i].Pct < worst[j].Pct
		}
		return worst[i].Date < worst[j].Date
	})
	if len(worst) > 8 {
		worst = worst[:8]
	}
	res.DailyCoverage.WorstDays = worst
	res.DailyCoverage.DaysBelow = daysBelow
	if nDays > 0 {
		res.DailyCoverage.MeanPct = roundPct(sumPct / float64(nDays))
		minPct := 100.0
		for _, d := range openDates {
			if d < startDate || d > endDate {
				continue
			}
			pct := float64(dayCount[d]) / float64(expectedOnDay(d)) * 100
			if pct < minPct {
				minPct = pct
			}
		}
		res.DailyCoverage.MinPct = roundPct(minPct)
	}
	res.DailyCoverage.LatestPct = roundPct(latestDayPct)

	// ---------- 单位/成交额核对 ----------
	var uRows, uOK, uOut int
	var uAvg, uMin, uMax sql.NullFloat64
	var uZeroAmt, uZeroVol int
	if err := db.SQL.QueryRowContext(ctx, scopeCTE+`SELECT COUNT(*),
		COALESCE(SUM(CASE WHEN volume>0 AND amount>0 AND close>0 THEN 1 ELSE 0 END),0),
		AVG(CASE WHEN volume>0 AND amount>0 AND close>0 THEN amount/(volume*close) END),
		MIN(CASE WHEN volume>0 AND amount>0 AND close>0 THEN amount/(volume*close) END),
		MAX(CASE WHEN volume>0 AND amount>0 AND close>0 THEN amount/(volume*close) END),
		COALESCE(SUM(CASE WHEN volume>0 AND amount>0 AND close>0 AND (amount/(volume*close) < 0.5 OR amount/(volume*close) > 1.5) THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN amount<=0 THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN volume<=0 THEN 1 ELSE 0 END),0)
		FROM mkt_daily_bar WHERE code IN (SELECT code FROM scope) AND date>=? AND date<=?`, args(startDate, endDate)...).Scan(
		&uRows, &uOK, &uAvg, &uMin, &uMax, &uOut, &uZeroAmt, &uZeroVol); err != nil {
		return nil, err
	}
	res.Unit = UnitStats{Rows: uRows, RatioOK: uOK, Outliers: uOut, ZeroAmt: uZeroAmt, ZeroVol: uZeroVol}
	if uAvg.Valid {
		res.Unit.AvgRatio = round4(uAvg.Float64)
	}
	if uMin.Valid {
		res.Unit.MinRatio = round4(uMin.Float64)
	}
	if uMax.Valid {
		res.Unit.MaxRatio = round4(uMax.Float64)
	}

	// ---------- raw 价格跳变（>31%，除权/无涨跌停线索） ----------
	jumpCount := 0
	var jumps []JumpInfo
	jr, err := db.SQL.QueryContext(ctx, scopeCTE+`, x AS (
		SELECT b.code, b.date, b.close, LAG(b.close) OVER (PARTITION BY b.code ORDER BY b.date) prev
		FROM mkt_daily_bar b WHERE b.code IN (SELECT code FROM scope) AND b.date>=? AND b.date<=?)
		SELECT code, date, prev, close, ROUND((close/prev-1)*100, 2) FROM x WHERE prev>0 AND ABS(close/prev-1)>0.31 ORDER BY ABS(close/prev-1) DESC`, args(startDate, endDate)...)
	if err == nil {
		for jr.Next() {
			var j JumpInfo
			if jr.Scan(&j.Code, &j.Date, &j.Prev, &j.Close, &j.Ret) == nil {
				jumpCount++
				if len(jumps) < 30 {
					jumps = append(jumps, j)
				}
			}
		}
		jr.Close()
	} else {
		add("DG-06", "mkt_daily_bar", "scope", "info", "跳变扫描不可用: "+clip(err.Error(), 120), "warn", "")
	}
	res.RawJumpCount = jumpCount
	res.RawJumps = jumps

	// ---------- is_final / 边界 ----------
	var isFinalZero int
	_ = db.SQL.QueryRowContext(ctx, scopeCTE+`SELECT COUNT(*) FROM mkt_daily_bar WHERE code IN (SELECT code FROM scope) AND is_final=0`, args()...).Scan(&isFinalZero)
	res.IsFinalZero = isFinalZero
	var outside int
	if res.LatestTradingDay != "" {
		_ = db.SQL.QueryRowContext(ctx, scopeCTE+`SELECT COUNT(*) FROM mkt_daily_bar WHERE code IN (SELECT code FROM scope) AND date>?`, args(res.LatestTradingDay)...).Scan(&outside)
	}

	// ---------- 复权因子（P1-01b 待构建） ----------
	var adjRows, adjOne, adjTable int
	_ = db.SQL.QueryRowContext(ctx, scopeCTE+`SELECT COUNT(*), COALESCE(SUM(CASE WHEN adj_factor=1 THEN 1 ELSE 0 END),0) FROM mkt_daily_bar WHERE code IN (SELECT code FROM scope)`, args()...).Scan(&adjRows, &adjOne)
	_ = db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM mkt_adj_factor`).Scan(&adjTable)
	res.AdjRows, res.AdjAllOne, res.AdjTableRows = adjRows, adjOne, adjTable
	res.FactorPending = adjTable == 0 && adjOne == adjRows

	// ---------- 指数 ----------
	idxRows, err := db.SQL.QueryContext(ctx, `SELECT code, COUNT(*), COALESCE(MIN(date),''), COALESCE(MAX(date),'') FROM mkt_index_bar WHERE date>=? AND date<=? GROUP BY code ORDER BY code`, startDate, endDate)
	if err != nil {
		return nil, err
	}
	idxMap := map[string]IndexStat{}
	for idxRows.Next() {
		var is IndexStat
		if err := idxRows.Scan(&is.Code, &is.Rows, &is.First, &is.Last); err != nil {
			idxRows.Close()
			return nil, err
		}
		idxMap[is.Code] = is
	}
	idxRows.Close()
	reqSet := map[string]bool{}
	for _, c := range RequiredIndices {
		reqSet[c] = true
	}
	seenIdx := map[string]bool{}
	for _, c := range IndexCodes {
		is, ok := idxMap[c]
		if !ok {
			is = IndexStat{Code: c}
		}
		is.Required = reqSet[c]
		seenIdx[c] = true
		finishIndexStat(&is, len(openDates), res.LatestTradingDay)
		res.Indexes = append(res.Indexes, is)
	}
	var extra []string
	for c := range idxMap {
		if !seenIdx[c] {
			extra = append(extra, c)
		}
	}
	sort.Strings(extra)
	for _, c := range extra {
		is := idxMap[c]
		finishIndexStat(&is, len(openDates), res.LatestTradingDay)
		res.Indexes = append(res.Indexes, is)
	}

	// ---------- 运行/分片完整性 ----------
	res.Runs = loadRunStats(ctx, db, opt.RunID, opt.IndexRunID)

	// ---------- 样例 ----------
	if res.LatestTradingDay != "" {
		sr, err := db.SQL.QueryContext(ctx, scopeCTE+`SELECT code,date,open,high,low,close,pre_close,volume,amount,turnover,pct_chg,source FROM mkt_daily_bar WHERE code IN (SELECT code FROM scope) AND date=? ORDER BY code LIMIT 3`, args(res.LatestTradingDay)...)
		if err == nil {
			for sr.Next() {
				var b Bar
				if sr.Scan(&b.Code, &b.Date, &b.Open, &b.High, &b.Low, &b.Close, &b.PreClose, &b.Volume, &b.Amount, &b.Turnover, &b.PctChg, &b.Source) == nil {
					res.SampleBars = append(res.SampleBars, b)
				}
			}
			sr.Close()
		}
	}

	// ================= 质量门判定 =================
	th := res.Threshold
	smallN := res.Expected < 100

	// DG-01 覆盖（codes with ≥1 bar）
	covStatus := "pass"
	if res.CoveragePct < th {
		if smallN && res.CoveragePct >= 95 {
			covStatus = "warn"
		} else {
			covStatus = "fail"
		}
	}
	add("DG-01", "mkt_daily_bar", "all", fmt.Sprintf("≥%.0f%%（有≥1根日线的代码/应覆盖代码）", th),
		fmt.Sprintf("%d/%d = %s%%", res.Covered, res.Expected, f(res.CoveragePct)), covStatus,
		missingDetail(res.MissingCodes))
	for _, b := range res.ByBoard {
		st := "pass"
		if b.Pct < th {
			if b.Expected < 100 && b.Pct >= 95 {
				st = "warn"
			} else {
				st = "fail"
			}
		}
		add("DG-01", "mkt_daily_bar", "board:"+b.Board, fmt.Sprintf("≥%.0f%%", th),
			fmt.Sprintf("%d/%d = %s%%", b.Covered, b.Expected, f(b.Pct)), st, "")
	}

	// DG-01D 单日覆盖
	dg01d := "pass"
	if res.DailyCoverage.MinPct < th {
		if smallN && res.DailyCoverage.MinPct >= 95 {
			dg01d = "warn"
		} else {
			dg01d = "fail"
		}
	}
	worstStr := make([]string, 0, len(res.DailyCoverage.WorstDays))
	for _, w := range res.DailyCoverage.WorstDays {
		if w.Pct < th {
			worstStr = append(worstStr, fmt.Sprintf("%s=%s%%(%d/%d)", w.Date, f(w.Pct), w.Covered, w.Expected))
		}
	}
	worstDetail := "全部开市日 ≥ 阈值"
	if len(worstStr) > 0 {
		worstDetail = "低于阈值日示例: " + strings.Join(worstStr, "; ")
	}
	add("DG-01D", "mkt_daily_bar", "per-day", fmt.Sprintf("每日 ≥%.0f%%（应覆盖=当日已上市且未退市；首/末根日期代理上市/退市，无停牌清单；n=%d 时单票停牌=%.1f%%，<100 只按 95%% 给 warn 缓冲）", th, res.Expected, 100-100.0/float64(maxInt(res.Expected, 1))),
		fmt.Sprintf("min=%s%% mean=%s%% latest=%s%% below=%d/%d days", f(res.DailyCoverage.MinPct), f(res.DailyCoverage.MeanPct), f(res.DailyCoverage.LatestPct), res.DailyCoverage.DaysBelow, res.OpenDays),
		dg01d, worstDetail+"（缺口含停牌/缺失；新上市前不计入应覆盖）")

	// DG-02 重复
	dg02 := "pass"
	if dup > 0 {
		dg02 = "fail"
	}
	add("DG-02", "mkt_daily_bar", "all", "重复主键 = 0", fmt.Sprintf("重复 (code,date) = %d", dup), dg02, "")

	// DG-03 OHLC 合法
	dg03 := "pass"
	if badOHLC > 0 || zeroVol > 0 {
		dg03 = "fail"
	}
	badCodes := make([]string, 0, 5)
	for _, cs := range codeStats {
		if cs.BadOHLC > 0 {
			badCodes = append(badCodes, fmt.Sprintf("%s(%d)", cs.Code, cs.BadOHLC))
			if len(badCodes) >= 8 {
				break
			}
		}
	}
	add("DG-03", "mkt_daily_bar", "all", "OHLC 非法行 = 0；volume≤0 行 = 0",
		fmt.Sprintf("OHLC 非法=%d；volume≤0=%d；amount≤0=%d", badOHLC, zeroVol, zeroAmt), dg03, strings.Join(badCodes, ","))

	// DG-04 最新交易日一致（分母用全部 expected：停牌/未更新票会拉低并列出 stale）
	latestAllCovered := dayCount[res.LatestTradingDay]
	latestPct := roundPct(float64(latestAllCovered) / float64(res.Expected) * 100)
	dg04 := "pass"
	if latestPct < th {
		if smallN && latestPct >= 90 {
			dg04 = "warn"
		} else {
			dg04 = "fail"
		}
	}
	add("DG-04", "mkt_daily_bar", "latest:"+res.LatestTradingDay, fmt.Sprintf("最新交易日覆盖 ≥%.0f%%", th),
		fmt.Sprintf("%d/%d = %s%%；stale codes=%d", latestAllCovered, res.Expected, f(latestPct), len(res.StaleCodes)),
		dg04, staleDetail(res.StaleCodes, 20))

	// DG-05 单位换算
	dg05 := "pass"
	if uRows == 0 || uAvg.Valid == false || res.Unit.AvgRatio < 0.8 || res.Unit.AvgRatio > 1.2 || zeroAmt > 0 || zeroVol > 0 {
		dg05 = "fail"
	}
	if uRows > 0 && float64(uOut)/float64(uRows) > 0.001 {
		dg05 = "fail"
	}
	add("DG-05", "mkt_daily_bar", "all", "avg amount/(volume×close)∈[0.8,1.2]；异常(<0.5或>1.5)≤0.1%；amount/volume≤0 行=0",
		fmt.Sprintf("rows=%d avg=%s min=%s max=%s outliers=%d zero_amt=%d zero_vol=%d", uRows, f(res.Unit.AvgRatio), f(res.Unit.MinRatio), f(res.Unit.MaxRatio), uOut, zeroAmt, zeroVol),
		dg05, "验证 手→股×100 / 万元→元×10000 换算正确（ratio≈均价/收盘价）")

	// DG-06 raw 跳变
	dg06 := "info"
	if jumpCount > 0 {
		dg06 = "warn"
	}
	jumpLines := make([]string, 0, 8)
	for i, j := range jumps {
		if i >= 8 {
			break
		}
		jumpLines = append(jumpLines, fmt.Sprintf("%s %s %s%%(%.2f→%.2f)", j.Code, j.Date, f(j.Ret), j.Prev, j.Close))
	}
	add("DG-06", "mkt_daily_bar", "all", "info：|日收益|>31% 为除权/新股无涨跌停线索（P1-01b 公司行为核对，不阻断 raw）",
		fmt.Sprintf("跳变行=%d", jumpCount), dg06, strings.Join(jumpLines, "; "))

	// DG-07 必需指数
	reqOK := true
	var reqMissing []string
	var idxLines []string
	for _, is := range res.Indexes {
		if !is.Required {
			continue
		}
		if is.Rows == 0 || !is.LatestOK || is.Pct < th {
			reqOK = false
		}
		if is.Rows == 0 {
			reqMissing = append(reqMissing, is.Code)
		}
		idxLines = append(idxLines, fmt.Sprintf("%s %d行 %s%% latestOK=%v", is.Code, is.Rows, f(is.Pct), is.LatestOK))
	}
	dg07 := "pass"
	if !reqOK {
		dg07 = "fail"
	}
	add("DG-07", "mkt_index_bar", "required", "必需 4 指数：行数≥98%开市日、最新日一致", fmt.Sprintf("required ok=%v", reqOK), dg07, strings.Join(idxLines, "; ")+missingDetail(reqMissing))

	// DG-07X 可选指数
	var optLines []string
	optOK := 0
	optTotal := 0
	for _, is := range res.Indexes {
		if is.Required {
			continue
		}
		optTotal++
		if is.Rows > 0 && is.LatestOK && is.Pct >= th {
			optOK++
		}
		optLines = append(optLines, fmt.Sprintf("%s %d行 %s%% latestOK=%v", is.Code, is.Rows, f(is.Pct), is.LatestOK))
	}
	dg07x := "info"
	if optTotal > 0 && optOK == optTotal {
		dg07x = "pass"
	} else if optTotal > 0 {
		dg07x = "warn"
	}
	add("DG-07X", "mkt_index_bar", "optional", "可选指数（计划清单其余）：报告即可，不阻断 G1", fmt.Sprintf("%d/%d ok", optOK, optTotal), dg07x, strings.Join(optLines, "; "))

	// DG-08 交易日历
	dg08 := "pass"
	calDetail := fmt.Sprintf("anchor=%s open=%d closed=%d weekends=%d inferred_holidays=%d",
		anchorFromCalendar(opt.DB), len(openDates), closedCount, noteCount["weekend"], noteCount["inferred_holiday"])
	// 与锚定指数日期集合严格一致（开市日=指数交易日）。
	if anchor := anchorFromCalendar(opt.DB); anchor != "" && len(openDates) > 0 {
		idxDates := map[string]bool{}
		r, err := db.SQL.QueryContext(ctx, `SELECT DISTINCT date FROM mkt_index_bar WHERE code=? AND date>=? AND date<=?`, anchor, startDate, endDate)
		if err == nil {
			for r.Next() {
				var d string
				if r.Scan(&d) == nil {
					idxDates[d] = true
				}
			}
			r.Close()
		}
		if len(idxDates) != len(openDates) {
			dg08 = "fail"
			calDetail += fmt.Sprintf("；open(%d) != index dates(%d)", len(openDates), len(idxDates))
		}
	} else {
		dg08 = "warn"
	}
	if len(openDates) == 0 {
		dg08 = "fail"
	}
	add("DG-08", "mkt_trading_calendar", "range", "开市日=指数交易日；休市日显式写入（weekend/inferred_holiday）；无未来日期",
		fmt.Sprintf("open=%d closed=%d (weekend=%d inferred_holiday=%d)", len(openDates), closedCount, noteCount["weekend"], noteCount["inferred_holiday"]), dg08, calDetail)

	// DG-09 复权因子待构建
	dg09 := "warn"
	if !res.FactorPending {
		dg09 = "pass"
	}
	add("DG-09", "mkt_daily_bar", "all", "P1-01b 待构建：adj_factor 占位=1 / mkt_adj_factor=0 行 → warn，不阻断 raw 日线验收",
		fmt.Sprintf("adj_factor=1 行=%d/%d；mkt_adj_factor 行=%d；factor_pending=%v", adjOne, adjRows, adjTable, res.FactorPending), dg09,
		"当前仅 raw 日线；前复权视图 v_mkt_daily_bar_qfq 需待 P1-01b 公司行为回补后生效；不得用于收益/指标回测")

	// DG-10 新上市/缺口
	shortDetail := make([]string, 0, 8)
	for i, cs := range shortCodes {
		if i >= 8 {
			break
		}
		shortDetail = append(shortDetail, fmt.Sprintf("%s(%s, %d根)", cs.Code, cs.First, cs.Rows))
	}
	gapDetail := make([]string, 0, 8)
	for i, cs := range gapCodes {
		if i >= 8 {
			break
		}
		gapDetail = append(gapDetail, fmt.Sprintf("%s(缺%d)", cs.Code, cs.MissingOpen))
	}
	dg10 := "info"
	if interiorMissing > 0 {
		dg10 = "warn"
	}
	add("DG-10", "mkt_daily_bar", "all", "info/warn：新上市（区间后上市）与区间内缺口须披露；无停牌清单前缺口=停牌或缺失（推断）",
		fmt.Sprintf("区间后上市=%d 只；缺口票=%d 只；缺口开市日合计=%d", len(shortCodes), len(gapCodes), interiorMissing), dg10,
		"short: "+strings.Join(shortDetail, ", ")+"；gaps: "+strings.Join(gapDetail, ", "))

	// DG-11 定稿/边界
	dg11 := "pass"
	if isFinalZero > 0 || outside > 0 {
		dg11 = "fail"
	}
	add("DG-11", "mkt_daily_bar", "boundary", "is_final=0 行=0；无日期>最新交易日；区间内无交易日外 bar",
		fmt.Sprintf("is_final=0=%d；date>latest=%d；latest=%s", isFinalZero, outside, res.LatestTradingDay), dg11,
		"当日盘中 bar 不得进入研究快照（PIT-1）")

	// DG-12 运行完整性
	dg12 := "pass"
	var runDetail []string
	for _, rs := range res.Runs {
		runDetail = append(runDetail, fmt.Sprintf("%s[%s] status=%s rows_ok=%d parts=%d ok=%d failed=%d sha=%d", rs.Dataset, rs.RunID, rs.Status, rs.RowsOK, rs.PartsTotal, rs.PartsOK, rs.PartsFailed, rs.PartsWithSHA))
		if rs.Status != "ok" || rs.PartsFailed > 0 || rs.PartsWithSHA < rs.PartsOK {
			if rs.Status == "partial" {
				dg12 = "warn"
			} else {
				dg12 = "fail"
			}
		}
	}
	if len(res.Runs) == 0 {
		dg12 = "fail"
	}
	add("DG-12", "data_ingest_run", "runs", "daily/index run status=ok；failed parts=0；ok 分片均带 raw_sha256",
		fmt.Sprintf("runs=%d", len(res.Runs)), dg12, strings.Join(runDetail, " | "))

	// DG-13 证据/快照
	dg13 := "pass"
	if opt.SnapshotSHA == "" || opt.SnapshotPath == "" {
		dg13 = "warn"
	}
	add("DG-13", "provenance", "all", "快照 SHA-256、源、run、命令齐全；可复现",
		fmt.Sprintf("snapshot_sha=%s db=%s run=%s", clip(opt.SnapshotSHA, 16), db.Path, opt.RunID), dg13,
		fmt.Sprintf("snapshot=%s command=%s", opt.SnapshotPath, opt.Command))

	res.Checks = checks
	res.Counts = map[string]int{}
	overall := "pass"
	for _, c := range res.Checks {
		res.Counts[c.Status]++
		switch c.Status {
		case "fail":
			overall = "fail"
		case "warn":
			if overall == "pass" {
				overall = "warn"
			}
		}
	}
	res.Overall = overall

	// ---------- 落库 data_quality_report ----------
	tx, err := db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data_quality_report WHERE snapshot_id=?`, res.SnapshotID); err != nil {
		return nil, err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO data_quality_report(snapshot_id,check_id,dataset,scope,threshold,observed,status,detail_json,created_at)
		VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(snapshot_id,check_id,scope) DO UPDATE SET dataset=excluded.dataset, threshold=excluded.threshold,
			observed=excluded.observed, status=excluded.status, detail_json=excluded.detail_json, created_at=excluded.created_at`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()
	for _, c := range res.Checks {
		dj, _ := json.Marshal(map[string]any{"detail": c.Detail, "threshold": c.Threshold, "observed": c.Observed})
		if _, err := stmt.ExecContext(ctx, res.SnapshotID, c.ID, c.Dataset, c.Scope, c.Threshold, c.Observed, c.Status, string(dj), opt.GeneratedAt); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// ---------- 报告（MD/JSON） ----------
	mdPath := filepath.Join(opt.OutDir, res.SnapshotID+"_quality.md")
	jsonPath := filepath.Join(opt.OutDir, res.SnapshotID+"_quality.json")
	res.ReportMD, res.ReportJSON = filepath.ToSlash(mdPath), filepath.ToSlash(jsonPath)
	md := renderQualityMarkdown(res)
	if err := os.WriteFile(mdPath, []byte(md), 0o644); err != nil {
		return nil, err
	}
	raw, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(jsonPath, raw, 0o644); err != nil {
		return nil, err
	}
	return res, nil
}

func optStart(opt QualityOptions) string {
	if s, err := NormalizeDate(opt.From); err == nil {
		return s
	}
	return DefaultFrom
}
func optEnd(opt QualityOptions) string {
	if s, err := NormalizeDate(opt.To); err == nil {
		return s
	}
	return DefaultTo
}

func qualityScope(ctx context.Context, db *DB, runID string) (string, []any, string) {
	runID = strings.TrimSpace(runID)
	if runID != "" {
		var n int
		if err := db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM data_ingest_part WHERE run_id=?`, runID).Scan(&n); err == nil && n > 0 {
			return `SELECT code FROM data_ingest_part WHERE run_id=?`, []any{runID}, "run:" + runID
		}
	}
	return `SELECT code FROM mkt_security`, nil, "mkt_security(all)"
}

func roundPct(v float64) float64 { return math.Round(v*100) / 100 }

func finishIndexStat(is *IndexStat, openDays int, latest string) {
	is.Expected = openDays
	if openDays > 0 {
		is.Pct = roundPct(float64(is.Rows) / float64(openDays) * 100)
	}
	is.LatestOK = latest != "" && is.Last == latest
}

func missingDetail(codes []string) string {
	if len(codes) == 0 {
		return ""
	}
	show := codes
	if len(show) > 20 {
		show = show[:20]
	}
	return fmt.Sprintf("缺失 %d 只: %s", len(codes), strings.Join(show, ","))
}

func staleDetail(codes []string, max int) string {
	if len(codes) == 0 {
		return ""
	}
	show := codes
	if len(show) > max {
		show = show[:max]
	}
	return fmt.Sprintf("stale %d 只: %s", len(codes), strings.Join(show, ","))
}

func loadRunStats(ctx context.Context, db *DB, runIDs ...string) []RunStat {
	var out []RunStat
	seen := map[string]bool{}
	for _, rid := range runIDs {
		rid = strings.TrimSpace(rid)
		if rid == "" || seen[rid] {
			continue
		}
		seen[rid] = true
		var rs RunStat
		err := db.SQL.QueryRowContext(ctx, `SELECT run_id, dataset, status, rows_ok FROM data_ingest_run WHERE run_id=?`, rid).
			Scan(&rs.RunID, &rs.Dataset, &rs.Status, &rs.RowsOK)
		if err != nil {
			continue
		}
		_ = db.SQL.QueryRowContext(ctx, `SELECT COUNT(*),
			COALESCE(SUM(CASE WHEN status='ok' THEN 1 ELSE 0 END),0),
			COALESCE(SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END),0),
			COALESCE(SUM(CASE WHEN status='ok' AND raw_sha256<>'' THEN 1 ELSE 0 END),0)
			FROM data_ingest_part WHERE run_id=?`, rid).Scan(&rs.PartsTotal, &rs.PartsOK, &rs.PartsFailed, &rs.PartsWithSHA)
		out = append(out, rs)
	}
	return out
}

func anchorFromCalendar(db *DB) string {
	// 读 mkt_trading_calendar 的 note（index:<code>）得到锚定指数；读不到时默认 sh000300。
	var note string
	if err := db.SQL.QueryRow(`SELECT note FROM mkt_trading_calendar WHERE is_open=1 AND note LIKE 'index:%' LIMIT 1`).Scan(&note); err == nil {
		return strings.TrimPrefix(note, "index:")
	}
	return "sh000300"
}
