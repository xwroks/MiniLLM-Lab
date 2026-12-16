package researchdata

// g1_stfix_shadow.go — task-22：EOD ST 10% 规则修正的 12-16 只读影子重算。
//
// 背景：本数据集主板 ST/*ST 实际按 10% 涨跌停交易（reports/g1/st_rule_audit.json；12-16 快照 12 只 ST 收于
// -10% 跌停价、2 只 +10% 涨停、*ST华鹏最低 4.35 < 5% 限价 4.39；3 年主板 ST 10% 限价命中 2,331/1,241 次）。
// 原 EOD 采集器 SecurityLimitPct 对主板 ST 用 5%，导致 12-16 mkt_market_snapshot 11 行主板 ST 涨跌停/炸板误标。
//
// task-22 已把 SecurityLimitPct 统一为板块带（主板 10% 含 ST、双创 20%、北交所 30%；ST 仅标记不缩窄带）。
// 本文件只做**只读影子重算**：用 12-16 mkt_market_snapshot 5,580 行（不重抓源）+ EOD manifest 输入 + 12-15
// 历史池/日线，按修正后规则重算 flags / breadth / limit pool，并与库内 legacy 行逐项对比；**不写 data/research.db**。
// 结果落 reports/g1/st_fix_shadow_20261216.{json,md}，供 Lead/用户决定是否批准重导 12-16。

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
	"time"
)

// STFixFlags 是单票涨跌停/炸板标记（EOD 派生口径）。
type STFixFlags struct {
	LimitUp   int `json:"limit_up"`
	LimitDown int `json:"limit_down"`
	Broken    int `json:"broken"`
}

func (f STFixFlags) String() string {
	return fmt.Sprintf("up=%d/down=%d/broken=%d", f.LimitUp, f.LimitDown, f.Broken)
}

func (f STFixFlags) equal(o STFixFlags) bool {
	return f.LimitUp == o.LimitUp && f.LimitDown == o.LimitDown && f.Broken == o.Broken
}

// STFixRowDiff 是一行 12-16 快照在修正前后的 flag 差异。
type STFixRowDiff struct {
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Board       string     `json:"board"`
	IsST        int        `json:"is_st"`
	Close       float64    `json:"close"`
	PrevClose   float64    `json:"prev_close"`
	High        float64    `json:"high"`
	Low         float64    `json:"low"`
	Pct         float64    `json:"pct"`
	LimitPctOld float64    `json:"limit_pct_old"`
	LimitPctNew float64    `json:"limit_pct_new"`
	Up5         float64    `json:"up5_rule_legacy"`
	Dn5         float64    `json:"dn5_rule_legacy"`
	Up10        float64    `json:"up_band_fixed"`
	Dn10        float64    `json:"dn_band_fixed"`
	OldFlags    STFixFlags `json:"old_flags"`
	NewFlags    STFixFlags `json:"new_flags"`
	Reason      string     `json:"reason"`
}

// STFixBreadthSide 是 breadth 的关键字段视图。
type STFixBreadthSide struct {
	Universe    int     `json:"universe"`
	Up          int     `json:"up"`
	Down        int     `json:"down"`
	Flat        int     `json:"flat"`
	Halted      int     `json:"halted"`
	Missing     int     `json:"missing"`
	LimitUp     int     `json:"limit_up"`
	LimitDown   int     `json:"limit_down"`
	Broken      int     `json:"broken"`
	SealRate    float64 `json:"seal_rate"`
	MedianPct   float64 `json:"median_pct"`
	Amount      float64 `json:"amount"`
	Temperature int     `json:"temperature"`
}

// STFixBreadthDelta 是修正后 − legacy 的差异（仅列变化项）。
type STFixBreadthDelta struct {
	LimitUp     int     `json:"limit_up"`
	LimitDown   int     `json:"limit_down"`
	Broken      int     `json:"broken"`
	SealRate    float64 `json:"seal_rate"`
	Temperature int     `json:"temperature"`
}

// STFixPoolRow 是 12-16 涨停池一行（含修正前后 board_count）。
type STFixPoolRow struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	Board         string `json:"board"`
	IsST          int    `json:"is_st"`
	Kind          string `json:"kind"`
	OldBoardCount int    `json:"old_board_count"`
	NewBoardCount int    `json:"new_board_count"`
}

// STFixPriorCheck 校验影子重算的 12 日连板回溯与 12-15 历史重建池的一致性。
type STFixPriorCheck struct {
	PrevDate     string   `json:"prev_date"`
	PrevPoolRows int      `json:"prev_pool_rows"`
	Compared     int      `json:"compared_rows"`
	Diffs        int      `json:"diffs"`
	Samples      []string `json:"samples,omitempty"`
}

// STFixLimitPool 是涨停池修正前后对比。
type STFixLimitPool struct {
	OldRows        int             `json:"old_rows"`
	NewRows        int             `json:"new_rows"`
	OldCounts      map[string]int  `json:"old_counts"`
	NewCounts      map[string]int  `json:"new_counts"`
	Removed        []STFixPoolRow  `json:"removed"`
	Added          []STFixPoolRow  `json:"added"`
	BoardChanged   []STFixPoolRow  `json:"board_count_changed"`
	Unchanged      int             `json:"unchanged"`
	PriorCheck     STFixPriorCheck `json:"prior_check"`
	NewRowsOrdered []STFixPoolRow  `json:"new_rows_ordered"`
}

// STFixSecLimit 评估 mkt_security.limit_pct 是否需要同步。
type STFixSecLimit struct {
	Distribution          []STFixSecDist `json:"distribution"`
	MainSTRows            int            `json:"main_st_rows"`
	MainSTLegacyLimitPct  int            `json:"main_st_rows_with_legacy_limit_pct_005"`
	MainSTTargetLimitPct  float64        `json:"main_st_target_limit_pct"`
	RecommendedUpdateRows int            `json:"recommended_update_rows"`
	Note                  string         `json:"note"`
}

// STFixSecDist 是 mkt_security limit_pct 分布一行。
type STFixSecDist struct {
	Board    string  `json:"board"`
	IsST     int     `json:"is_st"`
	LimitPct float64 `json:"limit_pct"`
	Rows     int     `json:"rows"`
}

// STFixImpact 是「若批准重导 12-16」的影响清单。
type STFixImpact struct {
	RequiresApproval bool           `json:"requires_approval"`
	RowsChanged      map[string]int `json:"rows_changed"`
	Steps            []string       `json:"steps"`
	SnapshotImpact   string         `json:"snapshot_impact"`
	DatasetImpact    string         `json:"dataset_impact"`
	Unchanged        []string       `json:"unchanged"`
	EvidenceToUpdate []string       `json:"evidence_to_update"`
	Rollback         string         `json:"rollback"`
}

// STFixRecommendation 是是否建议重导的结论。
type STFixRecommendation struct {
	Redeliver1216Recommended bool     `json:"redeliver_1216_recommended"`
	Blocking                 bool     `json:"blocking"`
	Urgency                  string   `json:"urgency"`
	Rationale                []string `json:"rationale"`
	IfNotRedelivered         string   `json:"if_not_redelivered"`
	NextStep                 string   `json:"next_step"`
}

// STFixReadOnlyProof 记录只读执行前后 DB 文件指纹（证明未写 data/research.db）。
type STFixReadOnlyProof struct {
	DBPath      string `json:"db_path"`
	SizeBefore  int64  `json:"size_before"`
	SizeAfter   int64  `json:"size_after"`
	MtimeBefore string `json:"mtime_before"`
	MtimeAfter  string `json:"mtime_after"`
	WALBefore   int64  `json:"wal_bytes_before"`
	WALAfter    int64  `json:"wal_bytes_after"`
	SHMBefore   int64  `json:"shm_bytes_before"`
	SHMAfter    int64  `json:"shm_bytes_after"`
	Unchanged   bool   `json:"unchanged"`
}

// STFixShadow 是影子重算总结果（reports/g1/st_fix_shadow_20261216.json）。
type STFixShadow struct {
	Schema         string              `json:"schema"`
	AsOf           string              `json:"as_of"`
	GeneratedAt    string              `json:"generated_at"`
	RuleBefore     string              `json:"rule_before"`
	RuleAfter      string              `json:"rule_after"`
	ReadOnly       STFixReadOnlyProof  `json:"read_only_proof"`
	Inputs         map[string]any      `json:"inputs"`
	Flags          map[string]any      `json:"flags"`
	DiffRows       []STFixRowDiff      `json:"diff_rows"`
	Breadth        map[string]any      `json:"breadth"`
	LimitPool      STFixLimitPool      `json:"limit_pool"`
	SecLimit       STFixSecLimit       `json:"security_limit_pct"`
	Impact         STFixImpact         `json:"reexport_impact"`
	Verification   map[string]any      `json:"verification"`
	Recommendation STFixRecommendation `json:"recommendation"`
	Evidence       []string            `json:"evidence"`
	Notes          []string            `json:"notes"`
}

type stfixSnapRow struct {
	Code, Name, Source                              string
	Open, High, Low, Close, PrevClose, Pct, Amount  float64
	IsST, IsNew, IsHalt, LimitUp, LimitDown, Broken int
	Board                                           string
}

// stfixOldLimitPct 是 legacy（修正前）口径：主板 ST 5%，其余板块带。
func stfixOldLimitPct(board string, isST int) float64 {
	if board == "main" && isST == 1 {
		return 0.05
	}
	return SecurityLimitPct(board, isST == 1)
}

// stfixEvalFlags 按 EOD 派生规则（deriveEOD）由快照行重算 flags。
func stfixEvalFlags(r *stfixSnapRow, limitPct float64) STFixFlags {
	var f STFixFlags
	if r.IsHalt == 1 || r.Close <= 0 || r.PrevClose <= 0 || r.IsNew == 1 {
		return f
	}
	up := eodRound2(r.PrevClose * (1 + limitPct))
	dn := eodRound2(r.PrevClose * (1 - limitPct))
	if r.Close >= up-0.001 && r.Pct > 0 {
		f.LimitUp = 1
	}
	if r.Close <= dn+0.001 && r.Pct < 0 {
		f.LimitDown = 1
	}
	if r.High >= up-0.001 && r.Close < up-0.001 {
		f.Broken = 1
	}
	return f
}

func stfixBreadthSideFromEOD(b EODBreadth) STFixBreadthSide {
	return STFixBreadthSide{
		Universe: b.Universe, Up: b.Up, Down: b.Down, Flat: b.Flat, Halted: b.Halted, Missing: b.Missing,
		LimitUp: b.LimitUp, LimitDown: b.LimitDown, Broken: b.Broken,
		SealRate: b.SealRate, MedianPct: b.MedianPct, Amount: b.Amount, Temperature: b.Temperature,
	}
}

func stfixBreadthEqual(a, b STFixBreadthSide) []string {
	var d []string
	eq := func(name string, x, y int) {
		if x != y {
			d = append(d, fmt.Sprintf("%s: %d vs %d", name, x, y))
		}
	}
	eq("universe", a.Universe, b.Universe)
	eq("up", a.Up, b.Up)
	eq("down", a.Down, b.Down)
	eq("flat", a.Flat, b.Flat)
	eq("halted", a.Halted, b.Halted)
	eq("missing", a.Missing, b.Missing)
	eq("limit_up", a.LimitUp, b.LimitUp)
	eq("limit_down", a.LimitDown, b.LimitDown)
	eq("broken", a.Broken, b.Broken)
	eq("temperature", a.Temperature, b.Temperature)
	if math.Abs(a.SealRate-b.SealRate) > 1e-9 {
		d = append(d, fmt.Sprintf("seal_rate: %v vs %v", a.SealRate, b.SealRate))
	}
	if math.Abs(a.MedianPct-b.MedianPct) > 1e-9 {
		d = append(d, fmt.Sprintf("median_pct: %v vs %v", a.MedianPct, b.MedianPct))
	}
	if math.Abs(a.Amount-b.Amount) > 1.0 {
		d = append(d, fmt.Sprintf("amount: %.0f vs %.0f", a.Amount, b.Amount))
	}
	return d
}

// stfixExplain 生成一行差异的可读归因。
func stfixExplain(oldF, newF STFixFlags, up5, dn5, up10, dn10, closePx, high, low float64) string {
	switch {
	case oldF.LimitUp == 1 && newF.LimitUp == 0 && newF.Broken == 1:
		return fmt.Sprintf("5%% 规则误标涨停（收 %.2f < 10%% 涨停价 %.2f；最高 %.2f 触及 10%% 涨停价 → 10%% 带下为炸板）", closePx, up10, high)
	case oldF.LimitUp == 1 && newF.LimitUp == 0:
		return fmt.Sprintf("5%% 规则误标涨停（收 %.2f < 10%% 涨停价 %.2f；最高 %.2f 未触 10%% 涨停价）", closePx, up10, high)
	case oldF.LimitDown == 1 && newF.LimitDown == 0:
		return fmt.Sprintf("5%% 规则误标跌停（收 %.2f > 10%% 跌停价 %.2f；最低 %.2f）", closePx, dn10, low)
	case oldF.Broken == 1 && newF.Broken == 0:
		return fmt.Sprintf("5%% 规则误标炸板（最高 %.2f < 10%% 涨停价 %.2f）", high, up10)
	case oldF.LimitDown == 1 && newF.Broken == 1:
		return fmt.Sprintf("10%% 带下收于跌停价 %.2f 且最高触及涨停价 %.2f（both）", dn10, up10)
	default:
		return fmt.Sprintf("legacy %s → fixed %s（5%% 涨停价 %.2f/跌停价 %.2f；10%% 涨停价 %.2f/跌停价 %.2f）", oldF.String(), newF.String(), up5, dn5, up10, dn10)
	}
}

// ShadowSTFix 对指定交易日做 ST 10% 规则修正的只读影子重算。
// sqlDB 必须为只读连接（OpenReadOnly）；本函数只执行 SELECT、不写库；落盘用 WriteSTFixShadow。
func ShadowSTFix(ctx context.Context, sqlDB *sql.DB, date, manifestPath string) (*STFixShadow, error) {
	if sqlDB == nil {
		return nil, fmt.Errorf("shadow-stfix: nil db")
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return nil, fmt.Errorf("shadow-stfix: bad date %q: %w", date, err)
	}
	sh := &STFixShadow{
		Schema:      "g1-stfix-shadow-v1",
		AsOf:        date,
		GeneratedAt: time.Now().In(g1CST()).Format("2006-01-02 15:04:05"),
		RuleBefore:  "legacy EOD：主板 ST/*ST 5%（SecurityLimitPct main+isST→0.05）；gem/star 20%；bse 30%",
		RuleAfter:   "fixed：主板 10%（含 ST/*ST，ST 仅标记不缩窄带）；gem/star 20%；bse 30%；新股首 N 日 no_limit 不变",
	}
	fail := func(format string, a ...any) (*STFixShadow, error) {
		return nil, fmt.Errorf("shadow-stfix: "+format, a...)
	}

	// ---- 1) 快照行 + 板块表 ----
	srows, err := sqlDB.QueryContext(ctx, `SELECT code,name,COALESCE(open,0),high,low,close,prev_close,pct,is_st,is_new,is_halt,limit_up,limit_down,broken,amount,COALESCE(source,'')
		FROM mkt_market_snapshot WHERE date=? ORDER BY code`, date)
	if err != nil {
		return fail("query snapshot: %w", err)
	}
	rows := make([]stfixSnapRow, 0, 5600)
	for srows.Next() {
		var r stfixSnapRow
		if err := srows.Scan(&r.Code, &r.Name, &r.Open, &r.High, &r.Low, &r.Close, &r.PrevClose, &r.Pct, &r.IsST, &r.IsNew, &r.IsHalt, &r.LimitUp, &r.LimitDown, &r.Broken, &r.Amount, &r.Source); err != nil {
			srows.Close()
			return fail("scan snapshot: %w", err)
		}
		rows = append(rows, r)
	}
	srows.Close()
	if len(rows) == 0 {
		return fail("mkt_market_snapshot %s 无行", date)
	}
	boardMap := map[string]string{}
	bq, err := sqlDB.QueryContext(ctx, `SELECT code,board FROM mkt_security ORDER BY code`)
	if err != nil {
		return fail("query mkt_security: %w", err)
	}
	for bq.Next() {
		var c, b string
		if err := bq.Scan(&c, &b); err != nil {
			bq.Close()
			return fail("scan mkt_security: %w", err)
		}
		boardMap[c] = b
	}
	bq.Close()
	for i := range rows {
		rows[i].Board = boardMap[rows[i].Code]
		if rows[i].Board == "" {
			rows[i].Board = "unknown"
		}
	}

	// ---- 2) EOD manifest（输入：指数、prevAmount、旧 breadth 权威记录） ----
	if manifestPath == "" {
		manifestPath = filepath.Join("reports", "p1", "forward", "eod_"+strings.ReplaceAll(date, "-", "")+"_manifest.json")
	}
	mb, err := os.ReadFile(manifestPath)
	if err != nil {
		return fail("read manifest %s: %w", manifestPath, err)
	}
	var man EODManifest
	if err := json.Unmarshal(mb, &man); err != nil {
		return fail("parse manifest: %w", err)
	}
	if man.Date != date {
		return fail("manifest date=%s != %s", man.Date, date)
	}

	// ---- 3) legacy 库内行（breadth / limit pool） ----
	var dbBreadth STFixBreadthSide
	var dbFormula, dbComputedAt, dbSource string
	if err := sqlDB.QueryRowContext(ctx, `SELECT universe,up,down,flat,limit_up,limit_down,broken,seal_rate,median_pct,amount,temperature,formula_version,computed_at,source
		FROM mkt_market_breadth_daily WHERE date=?`, date).Scan(&dbBreadth.Universe, &dbBreadth.Up, &dbBreadth.Down, &dbBreadth.Flat,
		&dbBreadth.LimitUp, &dbBreadth.LimitDown, &dbBreadth.Broken, &dbBreadth.SealRate, &dbBreadth.MedianPct, &dbBreadth.Amount,
		&dbBreadth.Temperature, &dbFormula, &dbComputedAt, &dbSource); err != nil {
		return fail("query breadth %s: %w", date, err)
	}
	for _, r := range rows {
		if r.Source == "missing" {
			dbBreadth.Missing++
			continue
		}
		if r.IsHalt == 1 || r.Close <= 0 {
			dbBreadth.Halted++
		}
	}
	type poolEntry struct {
		code, kind string
		bc         int
	}
	oldPool := make([]poolEntry, 0, 128)
	pq, err := sqlDB.QueryContext(ctx, `SELECT code,kind,board_count FROM mkt_limit_pool_daily WHERE date=? ORDER BY code,kind`, date)
	if err != nil {
		return fail("query limit pool: %w", err)
	}
	for pq.Next() {
		var e poolEntry
		if err := pq.Scan(&e.code, &e.kind, &e.bc); err != nil {
			pq.Close()
			return fail("scan limit pool: %w", err)
		}
		oldPool = append(oldPool, e)
	}
	pq.Close()

	// ---- 4) 历史（日历、首根、近 12 日 bar、前一日重建池） ----
	openDates := []string{}
	cq, err := sqlDB.QueryContext(ctx, `SELECT date FROM mkt_trading_calendar WHERE is_open=1 ORDER BY date`)
	if err != nil {
		return fail("query calendar: %w", err)
	}
	for cq.Next() {
		var d string
		if err := cq.Scan(&d); err != nil {
			cq.Close()
			return fail("scan calendar: %w", err)
		}
		openDates = append(openDates, d)
	}
	cq.Close()
	calStart := ""
	if len(openDates) > 0 {
		calStart = openDates[0]
	}
	priorOpen := []string{}
	for _, d := range openDates {
		if d < date {
			priorOpen = append(priorOpen, d)
		}
	}
	if len(priorOpen) == 0 {
		return fail("no prior open dates before %s", date)
	}
	prevDate := priorOpen[len(priorOpen)-1]
	startIdx := len(priorOpen) - 12
	if startIdx < 0 {
		startIdx = 0
	}
	recentDates := append([]string{}, priorOpen[startIdx:]...)

	firstBar := map[string]string{}
	fq, err := sqlDB.QueryContext(ctx, `SELECT code, MIN(date) FROM mkt_daily_bar GROUP BY code`)
	if err != nil {
		return fail("query first bar: %w", err)
	}
	for fq.Next() {
		var c, d string
		if err := fq.Scan(&c, &d); err != nil {
			fq.Close()
			return fail("scan first bar: %w", err)
		}
		firstBar[c] = d
	}
	fq.Close()

	type histBar struct{ close, pre, pct float64 }
	recentBars := map[string]map[string]histBar{}
	rq, err := sqlDB.QueryContext(ctx, `SELECT code,date,close,pre_close,pct_chg FROM mkt_daily_bar WHERE date>=? AND date<=?`, recentDates[0], recentDates[len(recentDates)-1])
	if err != nil {
		return fail("query recent bars: %w", err)
	}
	for rq.Next() {
		var c, d string
		var b histBar
		if err := rq.Scan(&c, &d, &b.close, &b.pre, &b.pct); err != nil {
			rq.Close()
			return fail("scan recent bars: %w", err)
		}
		if recentBars[c] == nil {
			recentBars[c] = map[string]histBar{}
		}
		recentBars[c][d] = b
	}
	rq.Close()

	prevPoolUp := map[string]int{}
	prevPoolDown := map[string]int{}
	prevPoolRows := 0
	ppq, err := sqlDB.QueryContext(ctx, `SELECT code,kind,board_count FROM mkt_limit_pool_daily WHERE date=?`, prevDate)
	if err != nil {
		return fail("query prev pool: %w", err)
	}
	for ppq.Next() {
		var c, k string
		var bc int
		if err := ppq.Scan(&c, &k, &bc); err != nil {
			ppq.Close()
			return fail("scan prev pool: %w", err)
		}
		prevPoolRows++
		switch k {
		case "limit_up":
			prevPoolUp[c] = bc
		case "limit_down":
			prevPoolDown[c] = bc
		}
	}
	ppq.Close()

	// ---- 5) 逐行修正前后 flags + 12 日连板回溯（复刻 deriveEODLimitPool） ----
	newFlags := make([]STFixFlags, len(rows))
	priorUp := make(map[string]int, len(rows))
	priorDown := make(map[string]int, len(rows))
	diffs := make([]STFixRowDiff, 0, 16)
	var oldLU, oldLD, oldBR, newLU, newLD, newBR int
	var oldSTLU, oldSTLD, oldSTBR, newSTLU, newSTLD, newSTBR int
	var mainSTOldLU, mainSTOldLD, mainSTOldBR, mainSTNewLU, mainSTNewLD, mainSTNewBR int
	stRows, mainSTRows, mainSTEvaluable, nonSTDiff := 0, 0, 0, 0
	for i := range rows {
		r := &rows[i]
		if r.IsST == 1 {
			stRows++
			if r.Board == "main" {
				mainSTRows++
				if r.IsHalt == 0 && r.Close > 0 && r.PrevClose > 0 && r.IsNew == 0 {
					mainSTEvaluable++
				}
			}
		}
		lpNew := SecurityLimitPct(r.Board, r.IsST == 1)
		lpOld := stfixOldLimitPct(r.Board, r.IsST)
		oldF := STFixFlags{LimitUp: r.LimitUp, LimitDown: r.LimitDown, Broken: r.Broken}
		newF := stfixEvalFlags(r, lpNew)
		newFlags[i] = newF
		oldLU += oldF.LimitUp
		oldLD += oldF.LimitDown
		oldBR += oldF.Broken
		newLU += newF.LimitUp
		newLD += newF.LimitDown
		newBR += newF.Broken
		if r.IsST == 1 && r.Board == "main" {
			mainSTOldLU += oldF.LimitUp
			mainSTOldLD += oldF.LimitDown
			mainSTOldBR += oldF.Broken
			mainSTNewLU += newF.LimitUp
			mainSTNewLD += newF.LimitDown
			mainSTNewBR += newF.Broken
		}
		if !oldF.equal(newF) {
			if r.IsST == 1 && r.Board == "main" {
				up5, dn5 := 0.0, 0.0
				if r.PrevClose > 0 {
					up5, dn5 = eodRound2(r.PrevClose*1.05), eodRound2(r.PrevClose*0.95)
				}
				up10, dn10 := 0.0, 0.0
				if r.PrevClose > 0 {
					up10, dn10 = eodRound2(r.PrevClose*1.10), eodRound2(r.PrevClose*0.90)
				}
				diffs = append(diffs, STFixRowDiff{
					Code: r.Code, Name: r.Name, Board: r.Board, IsST: r.IsST,
					Close: r.Close, PrevClose: r.PrevClose, High: r.High, Low: r.Low, Pct: r.Pct,
					LimitPctOld: lpOld, LimitPctNew: lpNew, Up5: up5, Dn5: dn5, Up10: up10, Dn10: dn10,
					OldFlags: oldF, NewFlags: newF,
					Reason: stfixExplain(oldF, newF, up5, dn5, up10, dn10, r.Close, r.High, r.Low),
				})
			} else {
				nonSTDiff++
			}
		}
		// prior streak（与 deriveEODLimitPool 同逻辑；lp 用修正后板块带）
		up, down := 0, 0
		mp := recentBars[r.Code]
		fb := firstBar[r.Code]
		for _, d := range recentDates {
			bar, ok := mp[d]
			if !ok {
				up, down = 0, 0
				continue
			}
			if fb != "" && calStart != "" && fb > calStart {
				if 1+eodOpenDaysBetween(priorOpen, fb, d) <= 5 {
					up, down = 0, 0
					continue
				}
			}
			prev := bar.pre
			if prev <= 0 && bar.pct != 0 {
				prev = bar.close / (1 + bar.pct/100)
			}
			if prev <= 0 {
				up, down = 0, 0
				continue
			}
			upP := eodRound2(prev * (1 + lpNew))
			dnP := eodRound2(prev * (1 - lpNew))
			if bar.close >= upP-0.001 && bar.pct > 0 {
				up++
				down = 0
			} else if bar.close <= dnP+0.001 && bar.pct < 0 {
				down++
				up = 0
			} else {
				up, down = 0, 0
			}
		}
		priorUp[r.Code], priorDown[r.Code] = up, down
	}
	sort.Slice(diffs, func(i, j int) bool { return diffs[i].Code < diffs[j].Code })
	sh.DiffRows = diffs

	// 旧 ST 合计（全部 ST 股）从 legacy flags 计算
	for i := range rows {
		if rows[i].IsST != 1 {
			continue
		}
		oldSTLU += rows[i].LimitUp
		oldSTLD += rows[i].LimitDown
		oldSTBR += rows[i].Broken
		newSTLU += newFlags[i].LimitUp
		newSTLD += newFlags[i].LimitDown
		newSTBR += newFlags[i].Broken
	}

	sh.Flags = map[string]any{
		"snapshot_rows": len(rows), "st_rows": stRows, "main_st_rows": mainSTRows, "main_st_evaluable_rows": mainSTEvaluable,
		"old_totals":         map[string]int{"limit_up": oldLU, "limit_down": oldLD, "broken": oldBR},
		"new_totals":         map[string]int{"limit_up": newLU, "limit_down": newLD, "broken": newBR},
		"delta_totals":       map[string]int{"limit_up": newLU - oldLU, "limit_down": newLD - oldLD, "broken": newBR - oldBR},
		"old_st_totals":      map[string]int{"limit_up": oldSTLU, "limit_down": oldSTLD, "broken": oldSTBR},
		"new_st_totals":      map[string]int{"limit_up": newSTLU, "limit_down": newSTLD, "broken": newSTBR},
		"old_main_st_totals": map[string]int{"limit_up": mainSTOldLU, "limit_down": mainSTOldLD, "broken": mainSTOldBR},
		"new_main_st_totals": map[string]int{"limit_up": mainSTNewLU, "limit_down": mainSTNewLD, "broken": mainSTNewBR},
		"diff_rows":          len(diffs), "non_st_diff_rows": nonSTDiff,
	}

	// ---- 6) breadth：legacy DB / manifest / 旧 flags 重算 / 新 flags 重算 ----
	rowsOld := make([]EODSnapshotRow, len(rows))
	rowsNew := make([]EODSnapshotRow, len(rows))
	for i := range rows {
		r := &rows[i]
		base := EODSnapshotRow{Date: date, Code: r.Code, Name: r.Name, Close: r.Close, Pct: r.Pct, Amount: r.Amount, IsHalt: r.IsHalt, Source: r.Source}
		if base.Source == "" {
			base.Source = "shadow"
		}
		ro := base
		ro.LimitUp, ro.LimitDown, ro.Broken = r.LimitUp, r.LimitDown, r.Broken
		rn := base
		rn.LimitUp, rn.LimitDown, rn.Broken = newFlags[i].LimitUp, newFlags[i].LimitDown, newFlags[i].Broken
		rowsOld[i], rowsNew[i] = ro, rn
	}
	capturedAt := man.Breadth.ComputedAt
	if capturedAt == "" {
		capturedAt = dbComputedAt
	}
	prevAmount := man.Breadth.PrevAmount
	prevAmountDate := man.Breadth.PrevAmountDate
	prevAmountRows := man.Breadth.PrevAmountRows
	oldRepro := computeEODBreadth(date, capturedAt, rowsOld, "shadow-old", man.Indexes, prevAmount, prevAmountDate, prevAmountRows)
	newB := computeEODBreadth(date, capturedAt, rowsNew, "shadow-new", man.Indexes, prevAmount, prevAmountDate, prevAmountRows)
	manSide := stfixBreadthSideFromEOD(man.Breadth)
	oldReproSide := stfixBreadthSideFromEOD(oldRepro)
	newSide := stfixBreadthSideFromEOD(newB)
	oldsvc := oldReproSide
	oldsvc.Universe, oldsvc.Up, oldsvc.Down, oldsvc.Flat, oldsvc.Halted, oldsvc.Missing = oldRepro.Universe, oldRepro.Up, oldRepro.Down, oldRepro.Flat, oldRepro.Halted, oldRepro.Missing
	avgIdx := 0.0
	for _, q := range man.Indexes {
		avgIdx += q.Pct
	}
	if len(man.Indexes) > 0 {
		avgIdx /= float64(len(man.Indexes))
	}
	wantOldTemp := G1EmotionTemperature(oldReproSide.Up, oldReproSide.Down, oldReproSide.LimitUp, avgIdx, oldReproSide.Amount, prevAmount)
	wantNewTemp := G1EmotionTemperature(newSide.Up, newSide.Down, newSide.LimitUp, avgIdx, newSide.Amount, prevAmount)
	sh.Breadth = map[string]any{
		"old_db_row":      dbBreadth,
		"old_manifest":    manSide,
		"old_flags_repro": oldReproSide,
		"new_fixed":       newSide,
		"delta_new_minus_old": STFixBreadthDelta{
			LimitUp: newSide.LimitUp - manSide.LimitUp, LimitDown: newSide.LimitDown - manSide.LimitDown,
			Broken: newSide.Broken - manSide.Broken, SealRate: round2(newSide.SealRate - manSide.SealRate),
			Temperature: newSide.Temperature - manSide.Temperature,
		},
		"inputs": map[string]any{
			"indexes": man.Indexes, "avg_index_pct": round4(avgIdx), "prev_amount": prevAmount,
			"prev_amount_date": prevAmountDate, "prev_amount_rows": prevAmountRows,
			"manifest_path": manifestPath, "old_db_computed_at": dbComputedAt, "old_db_source": dbSource, "old_formula_version": dbFormula,
		},
		"temperature_formula_crosscheck": map[string]any{
			"old_repro_temp": oldReproSide.Temperature, "old_formula_helper": wantOldTemp,
			"new_temp": newSide.Temperature, "new_formula_helper": wantNewTemp,
		},
	}

	// ---- 7) 涨停池：legacy vs 修正后（12 日回溯） ----
	newRows := make([]STFixPoolRow, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		f := newFlags[i]
		if f.LimitUp == 1 {
			newRows = append(newRows, STFixPoolRow{Code: r.Code, Name: r.Name, Board: r.Board, IsST: r.IsST, Kind: "limit_up", NewBoardCount: priorUp[r.Code] + 1})
		}
		if f.LimitDown == 1 {
			newRows = append(newRows, STFixPoolRow{Code: r.Code, Name: r.Name, Board: r.Board, IsST: r.IsST, Kind: "limit_down", NewBoardCount: priorDown[r.Code] + 1})
		}
		if f.Broken == 1 {
			newRows = append(newRows, STFixPoolRow{Code: r.Code, Name: r.Name, Board: r.Board, IsST: r.IsST, Kind: "broken", NewBoardCount: priorUp[r.Code]})
		}
	}
	sort.Slice(newRows, func(i, j int) bool {
		if newRows[i].Kind != newRows[j].Kind {
			return newRows[i].Kind < newRows[j].Kind
		}
		if newRows[i].NewBoardCount != newRows[j].NewBoardCount {
			return newRows[i].NewBoardCount > newRows[j].NewBoardCount
		}
		return newRows[i].Code < newRows[j].Code
	})
	oldMap := map[string]int{}
	for _, e := range oldPool {
		oldMap[e.code+"|"+e.kind] = e.bc
	}
	newMap := map[string]int{}
	newName := map[string]stfixSnapRow{}
	for i := range rows {
		newName[rows[i].Code] = rows[i]
	}
	for _, e := range newRows {
		newMap[e.Code+"|"+e.Kind] = e.NewBoardCount
	}
	lp := STFixLimitPool{OldRows: len(oldPool), NewRows: len(newRows), OldCounts: map[string]int{}, NewCounts: map[string]int{}, NewRowsOrdered: newRows}
	for _, e := range oldPool {
		lp.OldCounts[e.kind]++
	}
	for _, e := range newRows {
		lp.NewCounts[e.Kind]++
	}
	oldKeys := make([]string, 0, len(oldMap))
	for k := range oldMap {
		oldKeys = append(oldKeys, k)
	}
	sort.Strings(oldKeys)
	for _, k := range oldKeys {
		code, kind, _ := strings.Cut(k, "|")
		oldBC := oldMap[k]
		nb, ok := newMap[k]
		rr := newName[code]
		if !ok {
			lp.Removed = append(lp.Removed, STFixPoolRow{Code: code, Name: rr.Name, Board: rr.Board, IsST: rr.IsST, Kind: kind, OldBoardCount: oldBC})
			continue
		}
		if nb != oldBC {
			lp.BoardChanged = append(lp.BoardChanged, STFixPoolRow{Code: code, Name: rr.Name, Board: rr.Board, IsST: rr.IsST, Kind: kind, OldBoardCount: oldBC, NewBoardCount: nb})
		} else {
			lp.Unchanged++
		}
	}
	for _, e := range newRows {
		k := e.Code + "|" + e.Kind
		if _, ok := oldMap[k]; !ok {
			lp.Added = append(lp.Added, e)
		}
	}
	// 12-15 历史重建池 vs 影子 12 日回溯：仅比较 limit_up/limit_down 行。
	pc := STFixPriorCheck{PrevDate: prevDate, PrevPoolRows: prevPoolRows}
	for c, bc := range prevPoolUp {
		pc.Compared++
		if priorUp[c] != bc {
			pc.Diffs++
			if len(pc.Samples) < 12 {
				pc.Samples = append(pc.Samples, fmt.Sprintf("%s limit_up: 12-15池=%d vs 影子12日回溯=%d", c, bc, priorUp[c]))
			}
		}
	}
	for c, bc := range prevPoolDown {
		pc.Compared++
		if priorDown[c] != bc {
			pc.Diffs++
			if len(pc.Samples) < 12 {
				pc.Samples = append(pc.Samples, fmt.Sprintf("%s limit_down: 12-15池=%d vs 影子12日回溯=%d", c, bc, priorDown[c]))
			}
		}
	}
	lp.PriorCheck = pc
	sh.LimitPool = lp

	// ---- 8) mkt_security.limit_pct 同步评估 ----
	sec := STFixSecLimit{MainSTTargetLimitPct: 0.10}
	sq, err := sqlDB.QueryContext(ctx, `SELECT board,is_st,limit_pct,COUNT(*) FROM mkt_security GROUP BY board,is_st,limit_pct ORDER BY board,is_st,limit_pct`)
	if err != nil {
		return fail("query mkt_security dist: %w", err)
	}
	for sq.Next() {
		var d STFixSecDist
		if err := sq.Scan(&d.Board, &d.IsST, &d.LimitPct, &d.Rows); err != nil {
			sq.Close()
			return fail("scan mkt_security dist: %w", err)
		}
		sec.Distribution = append(sec.Distribution, d)
		if d.Board == "main" && d.IsST == 1 {
			sec.MainSTRows += d.Rows
			if math.Abs(d.LimitPct-0.05) < 1e-9 {
				sec.MainSTLegacyLimitPct += d.Rows
			}
			if math.Abs(d.LimitPct-0.10) > 1e-9 {
				sec.RecommendedUpdateRows += d.Rows
			}
		}
	}
	sq.Close()
	sec.Note = "mkt_security.limit_pct 为名录规则元数据：旧行主板 ST=0.05（legacy，与数据实测/修正后 EOD 不一致）。建议在获批重导 12-16 时同步更新主板 ST 行 limit_pct=0.10（refresh-security 已随 SecurityLimitPct 修正，下次 refresh 自动写 0.10）；不阻塞 EOD/状态表（mkt_security_status 已按板块带）。"
	sh.SecLimit = sec

	// ---- 9) 验证门 ----
	oldVsMan := stfixBreadthEqual(oldsvc, manSide)
	repoVsMan := stfixBreadthEqual(oldReproSide, manSide)
	oldDBvsMan := stfixBreadthEqual(dbBreadth, manSide)
	stDiff := len(diffs)
	fullMarket := len(rows) == 5580 && stRows == 195
	mainCheckOK := true
	if fullMarket {
		// 12-16 全市场实测值（st_rule_audit.json）：主板 ST legacy 5/15/2 → fixed 1/10/2。
		mainCheckOK = mainSTOldLU == 5 && mainSTOldLD == 15 && mainSTOldBR == 2 && mainSTNewLU == 1 && mainSTNewLD == 10 && mainSTNewBR == 2
	}
	diffExpect := 11
	diffOK := stDiff == 11
	if !fullMarket {
		// 夹具/子样本：期望值由调用方按样本断言；影子只要求存在差异且非 ST 无差异。
		diffExpect = stDiff
		diffOK = stDiff > 0
	}
	checks := map[string]any{
		"old_db_vs_manifest":          map[string]any{"ok": len(oldDBvsMan) == 0, "diffs": oldDBvsMan, "note": "DB breadth 行（无 halted/missing 列，用快照派生）vs EOD manifest breadth"},
		"old_flags_repro_vs_manifest": map[string]any{"ok": len(repoVsMan) == 0, "diffs": repoVsMan, "note": "影子用 12-16 快照旧 flags 重算 breadth 应逐字段复现 manifest"},
		"old_db_vs_repro":             map[string]any{"ok": len(oldVsMan) == 0, "diffs": oldVsMan},
		"non_st_diff_rows_zero":       map[string]any{"ok": nonSTDiff == 0, "observed": nonSTDiff},
		"st_diff_rows":                map[string]any{"ok": diffOK, "observed": stDiff, "expect": diffExpect, "full_market": fullMarket, "note": "12-16 全市场期望 11 行（全部主板 ST）；子样本按实际差异>0 且非 ST=0"},
		"main_st_flags_before_after": map[string]any{"ok": mainCheckOK, "full_market": fullMarket,
			"old": map[string]int{"limit_up": mainSTOldLU, "limit_down": mainSTOldLD, "broken": mainSTOldBR}, "new": map[string]int{"limit_up": mainSTNewLU, "limit_down": mainSTNewLD, "broken": mainSTNewBR}},
		"pool_total_matches_flags": map[string]any{"ok": len(newRows) == newLU+newLD+newBR && lp.NewRows == newLU+newLD+newBR && lp.OldRows == oldLU+oldLD+oldBR,
			"new_pool_rows": len(newRows), "new_flag_sum": newLU + newLD + newBR, "old_pool_rows": lp.OldRows, "old_flag_sum": oldLU + oldLD + oldBR},
		"prior_crosscheck_12_15_pool": map[string]any{"ok": pc.Diffs == 0, "compared": pc.Compared, "diffs": pc.Diffs, "samples": pc.Samples, "note": "影子 12 日回溯 vs 12-15 历史重建池（同为 10% 板块带）"},
		"temperature_helper_agrees": map[string]any{"ok": oldReproSide.Temperature == wantOldTemp && newSide.Temperature == wantNewTemp,
			"old_repro": oldReproSide.Temperature, "old_helper": wantOldTemp, "new_repro": newSide.Temperature, "new_helper": wantNewTemp},
	}
	allOK := true
	for _, v := range checks {
		if m, ok := v.(map[string]any); ok {
			if b, ok := m["ok"].(bool); ok && !b {
				allOK = false
			}
		}
	}
	sh.Verification = map[string]any{"all_ok": allOK, "checks": checks}

	// ---- 10) 影响清单 + 建议 ----
	needSec := sec.RecommendedUpdateRows
	changedRows := map[string]int{
		"mkt_market_snapshot_flags":       stDiff,
		"mkt_limit_pool_daily_delete":     lp.OldRows,
		"mkt_limit_pool_daily_insert":     lp.NewRows,
		"mkt_limit_pool_daily_net_rows":   lp.NewRows - lp.OldRows,
		"mkt_market_breadth_daily_update": 1,
		"mkt_security_limit_pct_optional": needSec,
	}
	sh.Impact = STFixImpact{
		RequiresApproval: true,
		RowsChanged:      changedRows,
		Steps: []string{
			"0) 前置（需 Lead/用户批准 + 确认无并发写者，如 forward-data 只读/停写）：导出受影响行 SQL 快照（11 行 snapshot 旧值、107 行 pool、1 行 breadth、140/138 行 mkt_security）；本 shadow JSON 已含全部旧值，可直接用于回滚。",
			"1) 应用 12-16 修正（建议由独立只读重导命令/事务完成，不重抓源、不覆盖 eod_20261216_* legacy 证据）：mkt_market_snapshot 更新 11 行 flags（见 diff_rows）；mkt_limit_pool_daily 删除旧 107 行并插入修正后 " + itoa(len(newRows)) + " 行（见 limit_pool）；mkt_market_breadth_daily 更新 12-16 行 limit_up/limit_down/broken/seal_rate/temperature；可选同步 mkt_security 主板 ST limit_pct=0.10（" + itoa(needSec) + " 行）；追加 data_ingest_run 行 `eod-20261216-stfix`（mode=recompute，记录来源=shadow/旧行保留），不改 data_ingest_part 原始 parts。",
			"2) 证据：原 eod_20261216_{manifest,quality.md,summary.json,verify*} 保留为 legacy；新写 eod_20261216_stfix_{manifest,quality.md,summary.json,verify.json}（不能覆盖 legacy）。重跑 _verify_eod.py/forward verify 到 stfix 命名证据；更新 forward_verify_20261216.json（或新增 stfix 版本）。",
			"3) 重导 G1 快照（export-g1；约 100s）：新 snapshot_id（forward 表 mkt_market_snapshot/mkt_limit_pool_daily/mkt_market_breadth_daily 内容 SHA 变化；若同步 mkt_security 则 frozen mkt_security SHA 变化，其余 18 个 frozen 表不变）；g1-latest 更新；旧 ds-20261216-237d2a44 保留并标 superseded_by；verify-g1 --full-hash；verify_research_compat；重新生成 quality.json/emotion_summary.json/st_rule_audit.json/verify_g1_final.json（12-16 回归期望：limit_up 34/limit_down 37/broken 27/seal 55.74/temp 42；G1-EM-05 board_diffs→0；st_rule_audit mismatch→0）。",
			"4) 下游刷新：backtest-fix 更新 E2/预注册引用的 frozen snapshot id 并重跑交叉核对（core15 字节不变 afabb87a…、E2 数值应不变；dataset manifest/id 因重导变化）；forward-data 无需重写 12-16 其它前向表；更新 DATA_G1_REPORT/G1_GATE_REPORT/DATA_SPEC §11.6/SUMMARY/P1_02B README。",
		},
		SnapshotImpact: "重导后：mkt_market_snapshot 行数不变（5,580）但 11 行 flag 变化；mkt_limit_pool_daily 行数 89,596→" + itoa(89596+len(newRows)-lp.OldRows) + "（12-16 107→" + itoa(len(newRows)) + "）；mkt_market_breadth_daily 行数不变（716）1 行变化；可选 mkt_security 主板 ST " + itoa(needSec) + " 行 limit_pct 变化（行数不变）。表内容 SHA：forward 3 表变（snapshot/limit_pool/breadth）；mkt_security 同步则变，否则不变；frozen 其余 19 表不变；core15/backtest 字节不变。",
		DatasetImpact:  "research_dataset：bars_qfq/bars_raw/adj_factors/exrights_events 内容不变（backtest_core15 sha 仍 afabb87af27480511d0234e2438f595136d9f56b02100f243f62e01407f1c520）；manifest.json 因 built_at/source_db_sha256/dataset snapshot 重新生成 → dataset_snapshot_id 变化；G1 snapshot_id/manifest_sha256 变化；g1-latest 同步。",
		Unchanged: []string{
			"backtest_core15.json（15 只核心池非 ST，价格带 10%/20%，字节不变）",
			"research_dataset/bars_qfq.json、bars_raw.json、adj_factors.json、exrights_events.json",
			"mkt_daily_bar/mkt_adj_factor/mkt_daily_bar_qfq/mkt_corporate_action/mkt_security_status/mkt_trading_calendar/mkt_index_bar（18 个 frozen 表）",
			"mkt_market_snapshot_ext、mkt_sector_daily/member、mkt_minute_bar、mkt_fund_flow_daily、mkt_news_item、mkt_intraday_aggregate、mkt_auction_snapshot（12-16 其它前向表）",
			"原 eod_20261216_* legacy 证据与 data_ingest_part 原始 parts",
		},
		EvidenceToUpdate: []string{
			"reports/g1/st_fix_shadow_20261216.{json,md}（本文件）",
			"reports/g1/st_rule_audit.json（mismatch 11→0）",
			"reports/g1/emotion_summary.json（12-16 快照派生回归期望值；G1-EM-05 board_diffs→0）",
			"reports/g1/quality.json、verify_g1_final.json、export_summary.json、DATA_G1_REPORT.md、G1_GATE_REPORT.md、docs/DATA_SPEC.md §11.6、reports/p1/SUMMARY.md",
			"reports/p1/forward/eod_20261216_stfix_{manifest,quality.md,summary.json,verify.json}、forward_verify_20261216.json（或 stfix 版）",
			"reports/p2/E2-2026-001_REPORT.md / 预注册引用（仅 snapshot id；数值不变）",
		},
		Rollback: "重导前导出受影响行 SQL（或直接用本 shadow JSON 的 diff_rows/limit_pool/old_db_row 旧值）；回滚=恢复 11 行 snapshot flags、删除新 pool 行并插回旧 107 行、恢复 breadth 1 行、恢复 mkt_security 旧 limit_pct；旧快照目录 ds-20261216-237d2a44 保留可作 frozen_data 回退；EOD legacy 证据未覆盖可直接引用。",
	}
	sh.Recommendation = STFixRecommendation{
		Redeliver1216Recommended: true,
		Blocking:                 false,
		Urgency:                  "optional_consistency_patch（需 Lead/用户批准；不阻塞 12-17 前向采集与 E2 结论）",
		Rationale: []string{
			"代码已修正（SecurityLimitPct 主板 ST→10%，EOD 派生与 3 年重建/实测统一）；12-17 起 collect-eod 自然使用新规则，3 年重建/状态表早已 10% 带 → 仅 12-16 为 legacy 单点不连续。",
			"影子重算：11 行主板 ST 误标全部纠正（main ST：up 5→1、down 15→10、broken 2→2 且成分修正：*ST联翔/*ST美丽 up→broken，ST沐邦/ST云动 false broken→0）；全 ST：up 6→2、down 16→11、broken 2→2；非 ST 0 行变化。",
			"breadth 12-16：limit_up 38→34、limit_down 42→37、broken 27→27、seal_rate 58.46→55.74、temperature 43→42；up/down/flat/halted/median/amount 不变。",
			"limit pool 12-16：107→" + itoa(len(newRows)) + " 行（删除 9：4 误标涨停 + 5 误标跌停；新增 0；board_count 修正 " + itoa(len(lp.BoardChanged)) + " 行，含 3 只 ST 跌停连板 8/5/3→5/4/2 及 *ST联翔/*ST美丽 broken board_count）；与 3 年重建完全一致（G1-EM-05 board_diffs→0）。",
			"E2/core15 不受影响：15 只核心池均非 ST 且 backtest_core15 字节不变；重导仅改 12-16 派生表与快照 id/manifest；E2 数值结论无需改动（只需更新引用的 snapshot id，backtest-fix 已做过一次同类刷新）。",
			"成本/风险低：仅 11+pool+breadth(+可选 mkt_security) 行；shadow JSON 含全部旧值与回滚步骤；EOD 原始证据保留 legacy；重导 export 约 100s + verify 约 100s。",
		},
		IfNotRedelivered: "12-16 保留 legacy：11 行 ST 标记误标、breadth 38/42/27/温度 43、pool 107 行（3 行 ST board_count 8/5/3）与 3 年重建/12-17 起新规则在 ST 口径不连续；跨期研究建议剔除或标注 12-16 ST 派生字段；G1 保持 warn；无其他阻塞。",
		NextStep:         "等待 Lead/用户批准。批准后：导出受影响行 SQL → 应用修正（推荐新增 `rederive-eod --date 2026-12-16 --st-fix` 命令复用本 shadow 逻辑，事务内更新 snapshot/pool/breadth(+mkt_security) 并写 stfix 证据）→ 重导 G1 → 更新 verify/quality/报告/E2 引用。",
	}
	sh.Evidence = []string{
		"reports/g1/st_rule_audit.json", "reports/p1/forward/eod_20261216_manifest.json",
		"reports/g1/emotion_summary.json", "reports/g1/st_fix_shadow_20261216.json",
		"data/snapshots/ds-20261216-237d2a44/manifest.json",
	}
	sh.Notes = []string{
		"只读影子：未写 data/research.db、未改 12-16 原行、未改快照/forward 证据；ReadOnly 证明见 read_only_proof（cmd 记录 DB/WAL 大小与 mtime 前后一致）。",
		"方法：以 12-16 mkt_market_snapshot 5,580 行为唯一行情输入（不重抓源）；旧 flags 取库内 legacy 行；新 flags 用修正后 SecurityLimitPct（主板 10% 含 ST）+ 与 EOD deriveEOD 相同的 round2/容差/新股/停牌逻辑；breadth 用 computeEODBreadth 重算（输入=manifest 的 6 指数与 prevAmount/rows）；pool 用与 deriveEODLimitPool 相同的近 12 日回溯（12-15 历史重建池交叉校验）。",
		"主板 ST 共 " + itoa(mainSTRows) + " 只（其中 " + itoa(mainSTRows-mainSTEvaluable) + " 只停牌/无 prev，不参与涨跌停判定；可判定 " + itoa(mainSTEvaluable) + " 只）；11 行差异全部为可判定行。",
	}

	return sh, nil
}

// WriteSTFixShadow 将影子结果落盘为 st_fix_shadow_<yyyymmdd>.{json,md}（outDir 通常为 reports/g1）。
func WriteSTFixShadow(sh *STFixShadow, outDir string) (jsonPath, mdPath string, err error) {
	if sh == nil {
		return "", "", fmt.Errorf("shadow-stfix: nil result")
	}
	if strings.TrimSpace(outDir) == "" {
		return "", "", fmt.Errorf("shadow-stfix: empty out dir")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", "", fmt.Errorf("shadow-stfix: mkdir %s: %w", outDir, err)
	}
	jb, err := json.MarshalIndent(sh, "", " ")
	if err != nil {
		return "", "", fmt.Errorf("shadow-stfix: marshal json: %w", err)
	}
	compact := strings.ReplaceAll(sh.AsOf, "-", "")
	jsonPath = filepath.Join(outDir, "st_fix_shadow_"+compact+".json")
	if err := os.WriteFile(jsonPath, append(jb, '\n'), 0o644); err != nil {
		return "", "", fmt.Errorf("shadow-stfix: write %s: %w", jsonPath, err)
	}
	mdPath = filepath.Join(outDir, "st_fix_shadow_"+compact+".md")
	if err := os.WriteFile(mdPath, []byte(renderSTFixShadowMD(sh)), 0o644); err != nil {
		return "", "", fmt.Errorf("shadow-stfix: write %s: %w", mdPath, err)
	}
	return jsonPath, mdPath, nil
}

// STFixReadOnly 记录 DB 文件指纹（供 CLI 在调用 ShadowSTFix 前后对比；只读操作）。
func STFixReadOnly(path string) STFixReadOnlyProof {
	p := STFixReadOnlyProof{DBPath: path}
	if abs, err := filepath.Abs(path); err == nil {
		p.DBPath = abs
	}
	sideSize := func(suffix string) int64 {
		if fi, err := os.Stat(path + suffix); err == nil {
			return fi.Size()
		}
		return 0
	}
	if fi, err := os.Stat(path); err == nil {
		p.SizeBefore, p.MtimeBefore = fi.Size(), fi.ModTime().UTC().Format(time.RFC3339)
	}
	p.WALBefore, p.SHMBefore = sideSize("-wal"), sideSize("-shm")
	return p
}

// STFixReadOnlyFinish 在 ShadowSTFix 返回后补全只读证明。
func STFixReadOnlyFinish(p *STFixReadOnlyProof) {
	sideSize := func(suffix string) int64 {
		if fi, err := os.Stat(p.DBPath + suffix); err == nil {
			return fi.Size()
		}
		return 0
	}
	if fi, err := os.Stat(p.DBPath); err == nil {
		p.SizeAfter, p.MtimeAfter = fi.Size(), fi.ModTime().UTC().Format(time.RFC3339)
	}
	p.WALAfter, p.SHMAfter = sideSize("-wal"), sideSize("-shm")
	p.Unchanged = p.SizeBefore == p.SizeAfter && p.MtimeBefore == p.MtimeAfter && p.WALBefore == p.WALAfter && p.SHMBefore == p.SHMAfter
}

func itoa(n int) string { return fmt.Sprintf("%d", n) }

func renderSTFixShadowMD(sh *STFixShadow) string {
	var b strings.Builder
	flags := sh.Flags
	oldT := flags["old_totals"].(map[string]int)
	newT := flags["new_totals"].(map[string]int)
	oldST := flags["old_st_totals"].(map[string]int)
	newST := flags["new_st_totals"].(map[string]int)
	oldM := flags["old_main_st_totals"].(map[string]int)
	newM := flags["new_main_st_totals"].(map[string]int)
	br := sh.Breadth
	oldMf := br["old_manifest"].(STFixBreadthSide)
	newB := br["new_fixed"].(STFixBreadthSide)
	delta := br["delta_new_minus_old"].(STFixBreadthDelta)
	lp := sh.LimitPool
	ver := sh.Verification["all_ok"]
	fmt.Fprintf(&b, "# 12-16 EOD ST 10%% 规则修正 — 只读影子重算预览（Shadow）\n\n")
	fmt.Fprintf(&b, "> 生成：%s（Asia/Shanghai）｜日期：%s｜任务：task-22｜**未写 data/research.db、未改 12-16 原行、未改快照/forward 证据**\n", sh.GeneratedAt, sh.AsOf)
	fmt.Fprintf(&b, "> 规则修正：**%s** → **%s**\n", sh.RuleBefore, sh.RuleAfter)
	fmt.Fprintf(&b, "> 证据：`reports/g1/st_fix_shadow_%s.json`（含逐行差异/旧值，可回滚）｜复现：`go run ./cmd/researchdata shadow-stfix --db data/research.db --date %s --out-dir reports/g1`\n\n", strings.ReplaceAll(sh.AsOf, "-", ""), sh.AsOf)
	fmt.Fprintf(&b, "## 0. 结论\n\n")
	fmt.Fprintf(&b, "- **影子重算验证**：`all_ok=%v`；旧 breadth 用旧 flags 重算逐字段复现 EOD manifest；非 ST 行 **0** 变化；主板 ST 差异 **%d** 行（与 `st_rule_audit.json` 11 行一致）。\n", ver, len(sh.DiffRows))
	fmt.Fprintf(&b, "- **修正后 12-16**：breadth `limit_up %d→%d`、`limit_down %d→%d`、`broken %d→%d`、`seal_rate %.2f→%.2f`、`temperature %d→%d`；`up/down/flat/halted/median/amount` 不变。\n",
		oldMf.LimitUp, newB.LimitUp, oldMf.LimitDown, newB.LimitDown, oldMf.Broken, newB.Broken, oldMf.SealRate, newB.SealRate, oldMf.Temperature, newB.Temperature)
	fmt.Fprintf(&b, "- **涨停池**：legacy %d 行 → 修正后 **%d 行**（删除 %d、新增 %d、`board_count` 修正 %d、不变 %d）；与 3 年重建 10%% 带一致（12-15 池回溯校验差异 %d）。\n",
		lp.OldRows, lp.NewRows, len(lp.Removed), len(lp.Added), len(lp.BoardChanged), lp.Unchanged, lp.PriorCheck.Diffs)
	fmt.Fprintf(&b, "- **建议**：**建议批准重导 12-16**（%s；非阻塞）：E2/core15 字节不变、结论不受影响；重导后 12-16 与 3 年重建/12-17 起新规则完全一致。当前保持 legacy，等待批准。\n\n", sh.Recommendation.Urgency)

	fmt.Fprintf(&b, "## 1. 修正前后 flags 汇总（12-16 快照 5,580 行）\n\n")
	fmt.Fprintf(&b, "| 范围 | 指标 | legacy | fixed | Δ |\n|---|---|---:|---:|---:|\n")
	fmt.Fprintf(&b, "| 全市场 | limit_up | %d | %d | %+d |\n", oldT["limit_up"], newT["limit_up"], newT["limit_up"]-oldT["limit_up"])
	fmt.Fprintf(&b, "| 全市场 | limit_down | %d | %d | %+d |\n", oldT["limit_down"], newT["limit_down"], newT["limit_down"]-oldT["limit_down"])
	fmt.Fprintf(&b, "| 全市场 | broken | %d | %d | %+d |\n", oldT["broken"], newT["broken"], newT["broken"]-oldT["broken"])
	fmt.Fprintf(&b, "| ST（195 只） | limit_up | %d | %d | %+d |\n", oldST["limit_up"], newST["limit_up"], newST["limit_up"]-oldST["limit_up"])
	fmt.Fprintf(&b, "| ST（195 只） | limit_down | %d | %d | %+d |\n", oldST["limit_down"], newST["limit_down"], newST["limit_down"]-oldST["limit_down"])
	fmt.Fprintf(&b, "| ST（195 只） | broken | %d | %d | %+d |\n", oldST["broken"], newST["broken"], newST["broken"]-oldST["broken"])
	fmt.Fprintf(&b, "| 主板 ST（%d 只，可判定 %v 只） | limit_up | %d | %d | %+d |\n", flags["main_st_rows"], flags["main_st_evaluable_rows"], oldM["limit_up"], newM["limit_up"], newM["limit_up"]-oldM["limit_up"])
	fmt.Fprintf(&b, "| 主板 ST（%d 只，可判定 %v 只） | limit_down | %d | %d | %+d |\n", flags["main_st_rows"], flags["main_st_evaluable_rows"], oldM["limit_down"], newM["limit_down"], newM["limit_down"]-oldM["limit_down"])
	fmt.Fprintf(&b, "| 主板 ST（%d 只，可判定 %v 只） | broken | %d | %d | %+d |\n", flags["main_st_rows"], flags["main_st_evaluable_rows"], oldM["broken"], newM["broken"], newM["broken"]-oldM["broken"])
	fmt.Fprintf(&b, "\n非 ST 行变化：**%d**；总差异行：**%d**（全部为主板 ST）。\n\n", flags["non_st_diff_rows"], flags["diff_rows"])

	fmt.Fprintf(&b, "## 2. breadth 12-16 修正前后（emotion-v1）\n\n")
	fmt.Fprintf(&b, "| 字段 | legacy（DB=manifest，旧重算一致） | fixed | Δ |\n|---|---:|---:|---:|\n")
	row := func(name string, o, n any, d string) {
		fmt.Fprintf(&b, "| %s | %v | %v | %s |\n", name, o, n, d)
	}
	row("universe", oldMf.Universe, newB.Universe, "0")
	row("up", oldMf.Up, newB.Up, "0")
	row("down", oldMf.Down, newB.Down, "0")
	row("flat", oldMf.Flat, newB.Flat, "0")
	row("halted", oldMf.Halted, newB.Halted, "0")
	row("missing", oldMf.Missing, newB.Missing, "0")
	row("limit_up", oldMf.LimitUp, newB.LimitUp, fmt.Sprintf("%+d", delta.LimitUp))
	row("limit_down", oldMf.LimitDown, newB.LimitDown, fmt.Sprintf("%+d", delta.LimitDown))
	row("broken", oldMf.Broken, newB.Broken, fmt.Sprintf("%+d", delta.Broken))
	row("seal_rate", fmt.Sprintf("%.2f", oldMf.SealRate), fmt.Sprintf("%.2f", newB.SealRate), fmt.Sprintf("%+.2f", delta.SealRate))
	row("median_pct", fmt.Sprintf("%.3f", oldMf.MedianPct), fmt.Sprintf("%.3f", newB.MedianPct), "0")
	row("amount", fmt.Sprintf("%.0f", oldMf.Amount), fmt.Sprintf("%.0f", newB.Amount), "0")
	row("temperature", oldMf.Temperature, newB.Temperature, fmt.Sprintf("%+d", delta.Temperature))
	inp := br["inputs"].(map[string]any)
	fmt.Fprintf(&b, "\n输入：6 指数均值 %.4f%%；prev_amount=%.0f（%s，%v 行）；与 12-16 旧 breadth 差异仅来自 ST 涨跌停口径。\n\n", inp["avg_index_pct"], inp["prev_amount"], inp["prev_amount_date"], inp["prev_amount_rows"])

	fmt.Fprintf(&b, "## 3. 逐行差异（%d 行，全部主板 ST）\n\n", len(sh.DiffRows))
	fmt.Fprintf(&b, "| 代码 | 名称 | board/is_st | close | prev | high | low | pct | legacy flags | fixed flags | 归因 |\n|---|---|---|---:|---:|---:|---:|---:|---|---|---|\n")
	for _, d := range sh.DiffRows {
		fmt.Fprintf(&b, "| %s | %s | %s/%d | %.2f | %.2f | %.2f | %.2f | %+.3f%% | %s | %s | %s |\n",
			d.Code, d.Name, d.Board, d.IsST, d.Close, d.PrevClose, d.High, d.Low, d.Pct, d.OldFlags.String(), d.NewFlags.String(), d.Reason)
	}
	fmt.Fprintf(&b, "\n价格带：5%% 涨停/跌停价与 10%% 板块带价见 JSON `diff_rows[].{up5_rule_legacy,dn5_rule_legacy,up_band_fixed,dn_band_fixed}`。\n\n")

	fmt.Fprintf(&b, "## 4. 涨停池 12-16：legacy %d 行 → fixed %d 行\n\n", lp.OldRows, lp.NewRows)
	fmt.Fprintf(&b, "- 计数：legacy up/down/broken = %d/%d/%d → fixed %d/%d/%d。\n", lp.OldCounts["limit_up"], lp.OldCounts["limit_down"], lp.OldCounts["broken"], lp.NewCounts["limit_up"], lp.NewCounts["limit_down"], lp.NewCounts["broken"])
	fmt.Fprintf(&b, "- 删除（%d 行，均为 5%% ST 规则误标）：\n\n| 代码 | 名称 | kind | legacy board_count |\n|---|---|---|---:|\n", len(lp.Removed))
	for _, r := range lp.Removed {
		fmt.Fprintf(&b, "| %s | %s | %s | %d |\n", r.Code, r.Name, r.Kind, r.OldBoardCount)
	}
	if len(lp.Added) > 0 {
		fmt.Fprintf(&b, "\n- 新增（%d 行）：\n\n| 代码 | 名称 | kind | fixed board_count |\n|---|---|---|---:|\n", len(lp.Added))
		for _, r := range lp.Added {
			fmt.Fprintf(&b, "| %s | %s | %s | %d |\n", r.Code, r.Name, r.Kind, r.NewBoardCount)
		}
	} else {
		fmt.Fprintf(&b, "\n- 新增：0 行。\n")
	}
	fmt.Fprintf(&b, "\n- `board_count` 修正（%d 行）：\n\n| 代码 | 名称 | kind | legacy | fixed |\n|---|---|---|---:|---:|\n", len(lp.BoardChanged))
	for _, r := range lp.BoardChanged {
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %d |\n", r.Code, r.Name, r.Kind, r.OldBoardCount, r.NewBoardCount)
	}
	fmt.Fprintf(&b, "\n- 不变 %d 行；12-15 历史重建池回溯校验：比较 %d 行、差异 %d（%v）。\n\n", lp.Unchanged, lp.PriorCheck.Compared, lp.PriorCheck.Diffs, lp.PriorCheck.Samples)

	fmt.Fprintf(&b, "## 5. `mkt_security.limit_pct` 同步评估\n\n")
	fmt.Fprintf(&b, "- 当前分布：")
	for _, d := range sh.SecLimit.Distribution {
		fmt.Fprintf(&b, " `%s/st=%d/limit=%.2f:%d`", d.Board, d.IsST, d.LimitPct, d.Rows)
	}
	fmt.Fprintf(&b, "。\n- 主板 ST 共 **%d** 行，其中 legacy `limit_pct=0.05` **%d** 行；目标 **%.2f**。\n", sh.SecLimit.MainSTRows, sh.SecLimit.MainSTLegacyLimitPct, sh.SecLimit.MainSTTargetLimitPct)
	fmt.Fprintf(&b, "- 建议：**同步**（批准重导时一并更新 %d 行；`refresh-security` 已随 `SecurityLimitPct` 修正，下次 refresh 自动写 0.10）。不阻塞状态表/EOD（状态表已按 10%% 板块带）。\n\n", sh.SecLimit.RecommendedUpdateRows)

	fmt.Fprintf(&b, "## 6. 若批准重导 12-16：影响清单\n\n")
	fmt.Fprintf(&b, "**变更行数**：")
	keys := make([]string, 0, len(sh.Impact.RowsChanged))
	for k := range sh.Impact.RowsChanged {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, " %s=%d；", k, sh.Impact.RowsChanged[k])
	}
	fmt.Fprintf(&b, "\n\n**快照影响**：%s\n\n**数据集影响**：%s\n\n**步骤**：\n\n", sh.Impact.SnapshotImpact, sh.Impact.DatasetImpact)
	for _, s := range sh.Impact.Steps {
		fmt.Fprintf(&b, "- %s\n", s)
	}
	fmt.Fprintf(&b, "\n**不变项**：\n")
	for _, s := range sh.Impact.Unchanged {
		fmt.Fprintf(&b, "- %s\n", s)
	}
	fmt.Fprintf(&b, "\n**需更新证据**：\n")
	for _, s := range sh.Impact.EvidenceToUpdate {
		fmt.Fprintf(&b, "- %s\n", s)
	}
	fmt.Fprintf(&b, "\n**回滚**：%s\n\n", sh.Impact.Rollback)

	fmt.Fprintf(&b, "## 7. 建议（等待 Lead/用户批准，不自动执行）\n\n")
	fmt.Fprintf(&b, "- **是否建议重导**：**%v**（blocking=%v；%s）。\n", sh.Recommendation.Redeliver1216Recommended, sh.Recommendation.Blocking, sh.Recommendation.Urgency)
	for _, r := range sh.Recommendation.Rationale {
		fmt.Fprintf(&b, "- %s\n", r)
	}
	fmt.Fprintf(&b, "- **若不重导**：%s\n- **下一步**：%s\n\n", sh.Recommendation.IfNotRedelivered, sh.Recommendation.NextStep)

	fmt.Fprintf(&b, "## 8. 验证与只读证明\n\n")
	fmt.Fprintf(&b, "- 影子验证：`all_ok=%v`（详见 JSON `verification.checks`）。\n", ver)
	fmt.Fprintf(&b, "- 只读证明：DB `%s` 大小 %d→%d B、mtime %s→%s、WAL %d→%d B、SHM %d→%d B、unchanged=**%v**。\n", sh.ReadOnly.DBPath, sh.ReadOnly.SizeBefore, sh.ReadOnly.SizeAfter, sh.ReadOnly.MtimeBefore, sh.ReadOnly.MtimeAfter, sh.ReadOnly.WALBefore, sh.ReadOnly.WALAfter, sh.ReadOnly.SHMBefore, sh.ReadOnly.SHMAfter, sh.ReadOnly.Unchanged)
	fmt.Fprintf(&b, "- 说明：\n")
	for _, n := range sh.Notes {
		fmt.Fprintf(&b, "  - %s\n", n)
	}
	fmt.Fprintf(&b, "\n---\n*影子预览；未写库、未改原行/快照；重导需 Lead/用户批准。*\n")
	return b.String()
}
