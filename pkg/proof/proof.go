// Package proof 把 AI 决策从“能跑”变成“能证明”：
// 每一条决策（含被风控拒绝的）都落库留痕，并按 T+1/T+3/T+5 交易日计算前向收益与相对全市场中位收益的超额（alpha），
// 形成可统计、可复核、可证伪的样本集。没有样本就没有结论——这是唯一诚实的评估方式。
package proof

import (
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// HorizonDays 前向评估口径（交易日）。
var HorizonDays = []int{1, 3, 5}

// 决策动作分类。
func isBuy(action string) bool {
	return action == "buy" || action == "add" || action == "watch"
}
func isSell(action string) bool { return action == "sell" || action == "reduce" || action == "close" }

// Record 是一条决策证据。
type Record struct {
	UserID     int64
	RunID      int64
	TraceID    string
	Mode       string // auto / advise
	Source     string // schedule / startup / intraday / preopen
	Strategy   string
	Regime     string
	TradeDate  string
	Code       string
	Name       string
	Action     string
	Shares     int
	Price      float64
	Score      float64
	Signals    []string
	Reason     string
	GateStatus string // executed / rejected / recorded
	GateReason string
}

// Outcome 是某条决策在某个前向口径上的结果。
type Outcome struct {
	RecordID  int64   `json:"record_id"`
	Horizon   int     `json:"horizon"`
	BaseDate  string  `json:"base_date"`
	EvalDate  string  `json:"eval_date"`
	BasePrice float64 `json:"base_price"`
	EvalPrice float64 `json:"eval_price"`
	RetPct    float64 `json:"ret_pct"`
	BenchPct  float64 `json:"bench_pct"`
	AlphaPct  float64 `json:"alpha_pct"`
	Hit       int     `json:"hit"`
}

// Row 是证据中心列表的一行（决策 + 各口径结果）。
type Row struct {
	ID         int64           `json:"id"`
	TradeDate  string          `json:"trade_date"`
	Ts         string          `json:"ts"`
	Mode       string          `json:"mode"`
	Source     string          `json:"source"`
	Strategy   string          `json:"strategy"`
	Regime     string          `json:"regime"`
	Code       string          `json:"code"`
	Name       string          `json:"name"`
	Action     string          `json:"action"`
	Shares     int             `json:"shares"`
	Price      float64         `json:"price"`
	Score      float64         `json:"score"`
	Reason     string          `json:"reason"`
	GateStatus string          `json:"gate_status"`
	GateReason string          `json:"gate_reason"`
	Outcomes   map[int]Outcome `json:"outcomes"`
}

// Stats 是某一维度的统计结果。
type Stats struct {
	Key     string  `json:"key"`
	Samples int     `json:"samples"`
	Hits    int     `json:"hits"`
	HitRate float64 `json:"hit_rate"`
	// HitLower/HitUpper 是命中率的 95% Wilson 置信区间：样本少时区间很宽，
	// 用来阻止“3 次里中 2 次 = 67% 命中率”这种结论。
	HitLower float64 `json:"hit_lower"`
	HitUpper float64 `json:"hit_upper"`
	AvgRet   float64 `json:"avg_ret"`
	AvgAlpha float64 `json:"avg_alpha"`
	// AlphaCI 是平均超额的 95% 置信半宽（1.96×标准误）；|AvgAlpha| 小于它时不能宣称有超额。
	AlphaCI   float64 `json:"alpha_ci"`
	AlphaStd  float64 `json:"alpha_std"`
	TStat     float64 `json:"t_stat"`
	AlphaWin  int     `json:"alpha_win"`
	AlphaWinR float64 `json:"alpha_win_rate"`
}

// DailyPoint 是按决策日聚合的 T+1 表现，用于看“能力是否稳定”而不是只看总数。
type DailyPoint struct {
	Date     string  `json:"date"`
	Samples  int     `json:"samples"`
	HitRate  float64 `json:"hit_rate"`
	AvgAlpha float64 `json:"avg_alpha"`
	CumAlpha float64 `json:"cum_alpha"`
}

// ShadowItem 是影子组合的可比记录。
type ShadowItem struct {
	Name        string  `json:"name"`
	Strategy    string  `json:"strategy"`
	InitialCash float64 `json:"initial_cash"`
	TotalAssets float64 `json:"total_assets"`
	ReturnPct   float64 `json:"return_pct"`
	Trades      int     `json:"trades"`
	EquityDays  int     `json:"equity_days"`
	MaxDrawdown float64 `json:"max_drawdown"`
	UpdatedAt   string  `json:"updated_at"`
}

// SignalProof 检验打分模型本身有没有信息量：分数高的候选是否真的涨得更多。
type SignalProof struct {
	Samples     int     `json:"samples"`
	IC          float64 `json:"ic"`
	TopAlpha    float64 `json:"top_alpha"`
	BottomAlpha float64 `json:"bottom_alpha"`
	Spread      float64 `json:"spread"`
	Note        string  `json:"note"`
}

// Summary 是证据中心的全量结论。
type Summary struct {
	UserID       int64        `json:"user_id"`
	GeneratedAt  string       `json:"generated_at"`
	WindowDays   int          `json:"window_days"`
	Records      int          `json:"records"`
	Evaluated    int          `json:"evaluated"`
	CoverageDays int          `json:"coverage_days"`
	TradingDays  int          `json:"trading_days"`
	CoverageRate float64      `json:"coverage_rate"`
	MainHorizon  int          `json:"main_horizon"`
	Main         Stats        `json:"main"`
	ByHorizon    []Stats      `json:"by_horizon"`
	ByAction     []Stats      `json:"by_action"`
	ByRegime     []Stats      `json:"by_regime"`
	ByGate       []Stats      `json:"by_gate"`
	BySource     []Stats      `json:"by_source"`
	ByStrategy   []Stats      `json:"by_strategy"`
	Daily        []DailyPoint `json:"daily"`
	Method       string       `json:"method"`
	Verdict      string       `json:"verdict"`
	VerdictNote  string       `json:"verdict_note"`
	Signal       SignalProof  `json:"signal"`
	Shadow       []ShadowItem `json:"shadow"`
	Rows         []Row        `json:"rows"`
}

// Service 读写决策证据。
type Service struct {
	db *store.DB
}

// New 创建证据服务。
func New(db *store.DB) *Service { return &Service{db: db} }

// Record 批量写入决策证据；dedupe_key 保证同一用户同一天同一来源同一标的同一动作只记一条。
// 多用户并发写入 SQLite 会争锁，遇到 busy 时退避重试（写入是幂等的，重试安全）。
func (s *Service) Record(recs []Record) (int, error) {
	if len(recs) == 0 {
		return 0, nil
	}
	var n int
	var err error
	for attempt := 0; attempt < 8; attempt++ {
		n, err = s.recordOnce(recs)
		if err == nil || !isBusy(err) {
			return n, err
		}
		// 多用户同时开盘决策时写锁竞争会持续数秒：指数退避 + 轻量抖动，避免同步重试再次撞锁。
		jitter := time.Duration(time.Now().UnixNano()%60) * time.Millisecond
		time.Sleep(time.Duration(120*(attempt+1))*time.Millisecond + jitter)
	}
	return n, err
}

func isBusy(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "database is locked") || strings.Contains(msg, "sqlite_busy")
}

func (s *Service) recordOnce(recs []Record) (int, error) {
	tx, err := s.db.DB().Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO decision_records
		(dedupe_key,user_id,run_id,trace_id,mode,source,strategy,regime,trade_date,ts,code,name,action,shares,price,score,signals,reason,gate_status,gate_reason,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	now := time.Now().Format(time.RFC3339)
	n := 0
	for _, r := range recs {
		if r.Code == "" || r.Action == "" {
			continue
		}
		if r.TradeDate == "" {
			r.TradeDate = time.Now().Format("2006-01-02")
		}
		if r.Mode == "" {
			r.Mode = "auto"
		}
		if r.Source == "" {
			r.Source = "schedule"
		}
		key := fmt.Sprintf("%d|%s|%s|%s|%s", r.UserID, r.TradeDate, r.Source, r.Code, r.Action)
		ts := r.TradeDate
		if r.TradeDate == time.Now().Format("2006-01-02") {
			ts = time.Now().Format("2006-01-02 15:04:05")
		}
		res, err := stmt.Exec(key, r.UserID, r.RunID, r.TraceID, r.Mode, r.Source, r.Strategy, r.Regime,
			r.TradeDate, ts, r.Code, r.Name, r.Action, r.Shares, r.Price, r.Score,
			strings.Join(r.Signals, ","), truncate(r.Reason, 500), r.GateStatus, truncate(r.GateReason, 300), now)
		if err != nil {
			return n, err
		}
		if id, _ := res.RowsAffected(); id > 0 {
			n++
		}
	}
	return n, tx.Commit()
}

// RecordDecisions 把一轮决策与闸门结果一起留痕。
// decisions 是模型原始决策，status 描述每条的最终归属（executed / rejected / recorded）。
func (s *Service) RecordDecisions(uid, runID int64, traceID, mode, source, strategy, regime string, decisions []model.Decision, status map[string][2]string) (int, error) {
	now := time.Now()
	recs := make([]Record, 0, len(decisions))
	for _, d := range decisions {
		gs, gr := "recorded", ""
		if v, ok := status[d.Code+"|"+d.Action]; ok {
			gs, gr = v[0], v[1]
		}
		recs = append(recs, Record{
			UserID: uid, RunID: runID, TraceID: traceID, Mode: mode, Source: source,
			Strategy: strategy, Regime: regime, TradeDate: now.Format("2006-01-02"),
			Code: d.Code, Name: d.Name, Action: d.Action, Shares: d.Shares, Price: d.Price,
			Score: d.Score, Signals: d.Signals, Reason: d.Reason,
			GateStatus: gs, GateReason: gr,
		})
	}
	return s.Record(recs)
}

// BackfillFromLogs 把历史 decision_logs 回填为证据样本，让证据中心上线当天就有可比数据。
// 幂等：同一天同一标的同一动作只会写入一次。
func (s *Service) BackfillFromLogs(limit int) (int, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := s.db.DB().Query(`SELECT user_id,date,code,name,action,shares,price,score,signals_json,reason,executed
		FROM decision_logs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return 0, err
	}
	var recs []Record
	for rows.Next() {
		var r Record
		var signals, reason string
		var executed int
		if err := rows.Scan(&r.UserID, &r.TradeDate, &r.Code, &r.Name, &r.Action, &r.Shares, &r.Price, &r.Score,
			&signals, &reason, &executed); err != nil {
			rows.Close()
			return 0, err
		}
		r.Mode = "history"
		r.Source = "backfill"
		r.GateStatus = "recorded"
		r.GateReason = "历史决策回填"
		if executed == 1 {
			r.GateStatus = "executed"
			r.GateReason = ""
		}
		r.Reason = reason
		if signals != "" {
			r.Signals = []string{strings.Trim(signals, "[]")}
		}
		recs = append(recs, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	return s.Record(recs)
}

// Evaluate 全量重算前向收益。
// 之所以重算而不是增量：基准来自当日全市场快照，收盘快照可能晚于首次计算，
// 增量会把“当时基准=0”的假超额永久留在库里。样本量在千级，全量重算成本可接受且口径稳定。
func (s *Service) Evaluate(limit int) (int, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := s.db.DB().Query(`SELECT r.id,r.code,r.action,r.trade_date,r.price
		FROM decision_records r ORDER BY r.id DESC LIMIT ?`, limit)
	if err != nil {
		return 0, err
	}
	type item struct {
		id    int64
		code  string
		act   string
		date  string
		price float64
	}
	var list []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.code, &it.act, &it.date, &it.price); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, it)
	}
	rows.Close()

	today := time.Now().Format("2006-01-02")
	days := s.tradingDaysSince("", 400)
	idx := map[string]int{}
	for i, d := range days {
		idx[d] = i
	}
	// 清掉本批记录的历史结果，按最新行情与基准整体重算。
	if _, err := s.db.DB().Exec(`DELETE FROM decision_outcomes WHERE record_id IN
		(SELECT id FROM decision_records ORDER BY id DESC LIMIT ?)`, limit); err != nil {
		return 0, err
	}
	marketCache := map[string]float64{}
	n := 0
	for _, it := range list {
		start, ok := idx[it.date]
		if !ok {
			continue
		}
		base := it.price
		if base <= 0 {
			base = s.closeOn(it.code, it.date)
		}
		if base <= 0 {
			continue
		}
		for _, h := range HorizonDays {
			if start+h >= len(days) {
				continue
			}
			evalDate := days[start+h]
			if evalDate > today {
				continue
			}
			p := s.closeOn(it.code, evalDate)
			if p <= 0 {
				continue
			}
			// 评估日必须已有全市场快照，否则基准无从谈起，宁可留作待评估。
			var benchCount int
			if err := s.db.DB().QueryRow(`SELECT COUNT(1) FROM market_snapshots WHERE date=?`, evalDate).Scan(&benchCount); err != nil || benchCount == 0 {
				continue
			}
			ret := (p/base - 1) * 100
			bench := s.benchReturn(days[start+1:start+h+1], marketCache)
			alpha := ret - bench
			hit := 0
			if isBuy(it.act) && alpha > 0 {
				hit = 1
			}
			if isSell(it.act) && alpha < 0 {
				hit = 1
			}
			_, err := s.db.DB().Exec(`INSERT OR REPLACE INTO decision_outcomes
				(record_id,horizon,base_date,eval_date,base_price,eval_price,ret_pct,bench_ret_pct,alpha_pct,hit,evaluated_at)
				VALUES(?,?,?,?,?,?,?,?,?,?,?)`, it.id, h, it.date, evalDate, base, p, ret, bench, alpha, hit,
				time.Now().Format(time.RFC3339))
			for retry := 0; err != nil && isBusy(err) && retry < 2; retry++ {
				time.Sleep(60 * time.Millisecond)
				_, err = s.db.DB().Exec(`INSERT OR REPLACE INTO decision_outcomes
					(record_id,horizon,base_date,eval_date,base_price,eval_price,ret_pct,bench_ret_pct,alpha_pct,hit,evaluated_at)
					VALUES(?,?,?,?,?,?,?,?,?,?,?)`, it.id, h, it.date, evalDate, base, p, ret, bench, alpha, hit,
					time.Now().Format(time.RFC3339))
			}
			if err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

// benchReturn 用全市场平均涨幅复利近似等权基准；缺失日期按 0 处理。
func (s *Service) benchReturn(dates []string, cache map[string]float64) float64 {
	prod := 1.0
	for _, d := range dates {
		v, ok := cache[d]
		if !ok {
			var avg sql.NullFloat64
			_ = s.db.DB().QueryRow(`SELECT AVG(pct) FROM market_snapshots WHERE date=?`, d).Scan(&avg)
			v = 0
			if avg.Valid {
				v = avg.Float64
			}
			cache[d] = v
		}
		prod *= 1 + v/100
	}
	return (prod - 1) * 100
}

// tradingDaysSince 返回按升序排列的交易日；优先真实日历，缺失时回退工作日。
func (s *Service) tradingDaysSince(from string, limit int) []string {
	q := `SELECT date FROM trading_calendar WHERE is_open=1`
	args := []any{}
	if from != "" {
		q += ` AND date>=?`
		args = append(args, from)
	}
	q += ` ORDER BY date`
	rows, err := s.db.DB().Query(q, args...)
	var out []string
	if err == nil {
		for rows.Next() {
			var d string
			if rows.Scan(&d) == nil {
				out = append(out, d)
			}
		}
		rows.Close()
	}
	if len(out) >= 10 {
		if limit > 0 && len(out) > limit {
			out = out[len(out)-limit:]
		}
		return out
	}
	// 回退：最近 limit 个工作日（不含周末）。
	day := time.Now()
	for len(out) < limit {
		if day.Weekday() != time.Saturday && day.Weekday() != time.Sunday {
			out = append([]string{day.Format("2006-01-02")}, out...)
		}
		day = day.AddDate(0, 0, -1)
	}
	return out
}

func (s *Service) closeOn(code, date string) float64 {
	var p float64
	_ = s.db.DB().QueryRow(`SELECT close FROM market_snapshots WHERE date=? AND code=?`, date, code).Scan(&p)
	if p > 0 {
		return p
	}
	_ = s.db.DB().QueryRow(`SELECT close FROM daily_bars WHERE code=? AND date=?`, code, date).Scan(&p)
	return p
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// Summary 汇总证据中心所需的一切。
func (s *Service) Summary(uid int64, windowDays int) (*Summary, error) {
	if windowDays <= 0 {
		windowDays = 30
	}
	since := time.Now().AddDate(0, 0, -windowDays).Format("2006-01-02")
	sum := &Summary{UserID: uid, WindowDays: windowDays, GeneratedAt: time.Now().Format("2006-01-02 15:04:05"), MainHorizon: 1}

	var records, evaluated, coverage int
	_ = s.db.DB().QueryRow(`SELECT COUNT(1), COUNT(DISTINCT trade_date) FROM decision_records WHERE user_id=? AND trade_date>=?`, uid, since).Scan(&records, &coverage)
	_ = s.db.DB().QueryRow(`SELECT COUNT(1) FROM decision_outcomes o JOIN decision_records r ON r.id=o.record_id
		WHERE r.user_id=? AND r.trade_date>=?`, uid, since).Scan(&evaluated)
	sum.Records, sum.Evaluated, sum.CoverageDays = records, evaluated, coverage

	days := s.tradingDaysSince(since, 0)
	sum.TradingDays = len(days)
	if sum.TradingDays > 0 {
		sum.CoverageRate = float64(coverage) / float64(sum.TradingDays) * 100
	}

	base := `SELECT r.id,r.trade_date,r.ts,r.mode,r.source,r.strategy,r.regime,r.code,r.name,r.action,r.shares,r.price,r.score,
		r.reason,r.gate_status,r.gate_reason,o.horizon,o.ret_pct,o.alpha_pct,o.hit,o.eval_date,o.base_price,o.eval_price,o.bench_ret_pct
		FROM decision_records r LEFT JOIN decision_outcomes o ON o.record_id=r.id
		WHERE r.user_id=? AND r.trade_date>=? ORDER BY r.id DESC`
	rows, err := s.db.DB().Query(base, uid, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byHorizon := map[int]*StatAcc{}
	byAction := map[string]*StatAcc{}
	byRegime := map[string]*StatAcc{}
	byGate := map[string]*StatAcc{}
	bySource := map[string]*StatAcc{}
	byStrategy := map[string]*StatAcc{}
	rowIdx := map[int64]*Row{}
	var order []int64
	var watchPairs []scoreAlpha
	for rows.Next() {
		var (
			id, shares          int64
			tradeDate, ts       string
			mode, source        string
			strategy            string
			regime, code, name  string
			action, reason      string
			gateStatus, gateRsn string
			price, score        float64
			horizon             sql.NullInt64
			ret, alpha          sql.NullFloat64
			hit                 sql.NullInt64
			evalDate            sql.NullString
			basePrice, evalPr   sql.NullFloat64
			benchPct            sql.NullFloat64
		)
		if err := rows.Scan(&id, &tradeDate, &ts, &mode, &source, &strategy, &regime, &code, &name, &action, &shares, &price, &score,
			&reason, &gateStatus, &gateRsn, &horizon, &ret, &alpha, &hit, &evalDate, &basePrice, &evalPr, &benchPct); err != nil {
			return nil, err
		}
		r, ok := rowIdx[id]
		if !ok {
			r = &Row{ID: id, TradeDate: tradeDate, Ts: ts, Mode: mode, Source: source, Strategy: strategy, Regime: regime,
				Code: code, Name: name, Action: action, Shares: int(shares), Price: price, Score: score,
				Reason: reason, GateStatus: gateStatus, GateReason: gateRsn, Outcomes: map[int]Outcome{}}
			rowIdx[id] = r
			order = append(order, id)
		}
		if horizon.Valid {
			h := int(horizon.Int64)
			if action == "watch" && h == 1 {
				watchPairs = append(watchPairs, scoreAlpha{score: score, alpha: alpha.Float64})
			}
			r.Outcomes[h] = Outcome{RecordID: id, Horizon: h, EvalDate: evalDate.String, BasePrice: basePrice.Float64,
				EvalPrice: evalPr.Float64, RetPct: ret.Float64, BenchPct: benchPct.Float64, AlphaPct: alpha.Float64, Hit: int(hit.Int64)}
			acc := byHorizon[h]
			if acc == nil {
				acc = &StatAcc{Key: "T+" + strconv.Itoa(h)}
				byHorizon[h] = acc
			}
			acc.Add(action, sample{ret: ret.Float64, alpha: alpha.Float64, hit: int(hit.Int64)})
			addStat(byAction, actionLabel(action), action, sample{ret: ret.Float64, alpha: alpha.Float64, hit: int(hit.Int64)})
			addStat(byRegime, regimeOrDefault(regime), action, sample{ret: ret.Float64, alpha: alpha.Float64, hit: int(hit.Int64)})
			addStat(byGate, gateLabel(gateStatus), action, sample{ret: ret.Float64, alpha: alpha.Float64, hit: int(hit.Int64)})
			addStat(bySource, sourceLabel(source), action, sample{ret: ret.Float64, alpha: alpha.Float64, hit: int(hit.Int64)})
			addStat(byStrategy, strategyOrDefault(strategy), action, sample{ret: ret.Float64, alpha: alpha.Float64, hit: int(hit.Int64)})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	hs := make([]int, 0, len(byHorizon))
	for h := range byHorizon {
		hs = append(hs, h)
	}
	sort.Ints(hs)
	for _, h := range hs {
		sum.ByHorizon = append(sum.ByHorizon, byHorizon[h].Stats())
		if h == sum.MainHorizon {
			sum.Main = byHorizon[h].Stats()
		}
	}
	if sum.Main.Samples == 0 && len(sum.ByHorizon) > 0 {
		sum.Main = sum.ByHorizon[0]
	}
	sum.ByAction = flatten(byAction)
	sum.ByRegime = flatten(byRegime)
	sum.ByGate = flatten(byGate)
	sum.BySource = flatten(bySource)
	sum.ByStrategy = flatten(byStrategy)
	sum.Daily = dailySeries(rowIdx, sum.MainHorizon)
	if sum.Daily == nil {
		sum.Daily = []DailyPoint{}
	}
	sum.Method = "基准 = 全市场当日涨幅均值逐日复利；alpha = 标的收益 − 基准。命中：买入/加仓/候选看 alpha>0，卖出/减仓/清仓看 alpha<0。" +
		"命中率区间为 95% Wilson；平均超额的 ±CI 为 1.96×标准误，区间跨 0 时不能宣称有超额。同一天的多条决策高度相关，有效样本应看覆盖交易日而不是记录条数。"

	limit := 200
	for i := 0; i < len(order) && i < limit; i++ {
		sum.Rows = append(sum.Rows, *rowIdx[order[i]])
	}

	if sum.Main.Key == "" {
		sum.Main.Key = "T+" + strconv.Itoa(sum.MainHorizon)
	}
	sum.Verdict, sum.VerdictNote = verdict(sum.Main)
	sum.Signal = computeSignal(watchPairs)
	sh, err := s.shadowItems(uid)
	if err == nil {
		sum.Shadow = sh
	}
	return sum, nil
}

func (s *Service) shadowItems(uid int64) ([]ShadowItem, error) {
	rows, err := s.db.DB().Query(`SELECT p.name,p.strategy_id,p.initial_cash,p.updated_at,
		COALESCE((SELECT total_assets FROM shadow_equity e WHERE e.portfolio_id=p.id ORDER BY date DESC LIMIT 1),p.initial_cash),
		COALESCE((SELECT COUNT(1) FROM shadow_trades t WHERE t.portfolio_id=p.id),0),
		COALESCE((SELECT COUNT(1) FROM shadow_equity e WHERE e.portfolio_id=p.id),0)
		FROM shadow_portfolios p WHERE p.user_id=? ORDER BY p.id DESC`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ShadowItem
	for rows.Next() {
		var it ShadowItem
		if err := rows.Scan(&it.Name, &it.Strategy, &it.InitialCash, &it.UpdatedAt, &it.TotalAssets, &it.Trades, &it.EquityDays); err != nil {
			return nil, err
		}
		if it.InitialCash > 0 {
			it.ReturnPct = (it.TotalAssets - it.InitialCash) / it.InitialCash * 100
		}
		it.MaxDrawdown = s.shadowDrawdown(it.Name, uid)
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Service) shadowDrawdown(name string, uid int64) float64 {
	rows, err := s.db.DB().Query(`SELECT e.total_assets FROM shadow_equity e
		JOIN shadow_portfolios p ON p.id=e.portfolio_id
		WHERE p.user_id=? AND p.name=? ORDER BY e.date`, uid, name)
	if err != nil {
		return 0
	}
	defer rows.Close()
	peak, worst := 0.0, 0.0
	for rows.Next() {
		var v float64
		if rows.Scan(&v) != nil {
			continue
		}
		if v > peak {
			peak = v
		}
		if peak > 0 {
			if dd := (peak - v) / peak * 100; dd > worst {
				worst = dd
			}
		}
	}
	return worst
}

type sample struct {
	alpha float64
	ret   float64
	hit   int
}

type scoreAlpha struct {
	score float64
	alpha float64
}

// computeSignal 用 T+1 超额检验打分模型：IC（分数与超额的相关系数）+ 顶/底分组超额差。
// 打分若没有信息量，IC 会围绕 0，顶底差也会接近 0；这时就不该靠它下注。
func computeSignal(pairs []scoreAlpha) SignalProof {
	sp := SignalProof{Samples: len(pairs)}
	if len(pairs) < 6 {
		sp.Note = "候选样本不足 6 个，暂不评估打分有效性。"
		return sp
	}
	n := float64(len(pairs))
	var sx, sy, sxx, syy, sxy float64
	for _, p := range pairs {
		sx += p.score
		sy += p.alpha
		sxx += p.score * p.score
		syy += p.alpha * p.alpha
		sxy += p.score * p.alpha
	}
	den := math.Sqrt((n*sxx - sx*sx) * (n*syy - sy*sy))
	if den != 0 {
		sp.IC = (n*sxy - sx*sy) / den
	}
	sorted := append([]scoreAlpha(nil), pairs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].score > sorted[j].score })
	k := len(sorted) / 3
	if k < 1 {
		k = 1
	}
	for i := 0; i < k; i++ {
		sp.TopAlpha += sorted[i].alpha
	}
	for i := len(sorted) - k; i < len(sorted); i++ {
		sp.BottomAlpha += sorted[i].alpha
	}
	sp.TopAlpha /= float64(k)
	sp.BottomAlpha /= float64(k)
	sp.Spread = sp.TopAlpha - sp.BottomAlpha
	switch {
	case sp.IC >= 0.1 && sp.Spread > 0:
		sp.Note = fmt.Sprintf("打分有正向信息（IC=%.2f，顶部比底部多 %.2f 个百分点），可以作为选股依据继续放大样本。", sp.IC, sp.Spread)
	case sp.IC <= -0.1:
		sp.Note = fmt.Sprintf("打分方向相反（IC=%.2f），当前评分逻辑在这段行情里是负资产，需要重做而不是加权。", sp.IC)
	default:
		sp.Note = fmt.Sprintf("打分接近随机（IC=%.2f，顶底差 %.2f 个百分点），不足以支撑用它选股。", sp.IC, sp.Spread)
	}
	return sp
}

// StatAcc 累加某维度下的样本。
type StatAcc struct {
	Key string
	N   int
	H   int
	R   float64
	A   []float64
}

func (a *StatAcc) Add(_ string, s sample) {
	a.N++
	a.H += s.hit
	a.R += s.ret
	a.A = append(a.A, s.alpha)
}

// Stats 输出统计量（含 t 值，用于判断超额是否只是运气）。
func (a *StatAcc) Stats() Stats {
	st := Stats{Key: a.Key, Samples: a.N, Hits: a.H}
	if a.N == 0 {
		return st
	}
	st.HitRate = float64(a.H) / float64(a.N) * 100
	st.AvgRet = a.R / float64(a.N)
	mean := 0.0
	for _, v := range a.A {
		mean += v
	}
	mean /= float64(a.N)
	st.AvgAlpha = mean
	if a.N > 1 {
		v := 0.0
		for _, x := range a.A {
			v += (x - mean) * (x - mean)
		}
		v /= float64(a.N - 1)
		st.AlphaStd = math.Sqrt(v)
		if st.AlphaStd > 0 {
			st.TStat = mean / st.AlphaStd * math.Sqrt(float64(a.N))
		}
	}
	w := 0
	for _, x := range a.A {
		if x > 0 {
			w++
		}
	}
	st.AlphaWin = w
	st.AlphaWinR = float64(w) / float64(a.N) * 100
	st.HitLower, st.HitUpper = wilson(a.H, a.N)
	if a.N > 1 {
		st.AlphaCI = 1.96 * st.AlphaStd / math.Sqrt(float64(a.N))
	}
	return st
}

// wilson 返回命中率的 95% Wilson 置信区间（百分比）。
func wilson(h, n int) (float64, float64) {
	if n <= 0 {
		return 0, 0
	}
	const z = 1.96
	p := float64(h) / float64(n)
	den := 1 + z*z/float64(n)
	center := (p + z*z/(2*float64(n))) / den
	margin := z * math.Sqrt(p*(1-p)/float64(n)+z*z/(4*float64(n)*float64(n))) / den
	lo := math.Max(0, center-margin) * 100
	hi := math.Min(1, center+margin) * 100
	return lo, hi
}

// dailySeries 按决策日聚合主口径表现，并给出累计平均超额，用于判断能力是否稳定。
func dailySeries(idx map[int64]*Row, horizon int) []DailyPoint {
	type cell struct {
		n, hit int
		sumA   float64
	}
	agg := map[string]*cell{}
	for _, r := range idx {
		o, ok := r.Outcomes[horizon]
		if !ok {
			continue
		}
		c := agg[r.TradeDate]
		if c == nil {
			c = &cell{}
			agg[r.TradeDate] = c
		}
		c.n++
		c.hit += o.Hit
		c.sumA += o.AlphaPct
	}
	dates := make([]string, 0, len(agg))
	for d := range agg {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	out := make([]DailyPoint, 0, len(dates))
	cum := 0.0
	for _, d := range dates {
		c := agg[d]
		if c.n == 0 {
			continue
		}
		avg := c.sumA / float64(c.n)
		cum += avg
		out = append(out, DailyPoint{Date: d, Samples: c.n, HitRate: float64(c.hit) / float64(c.n) * 100,
			AvgAlpha: avg, CumAlpha: cum})
	}
	return out
}

func sourceLabel(s string) string {
	switch {
	case strings.Contains(s, "-cand"):
		return "候选打分（" + strings.TrimSuffix(s, "-cand") + "）"
	case s == "auto":
		return "自主执行"
	case s == "advise":
		return "AI 建议"
	case s == "preopen":
		return "盘前计划"
	case s == "backfill":
		return "历史回填"
	case s == "":
		return "未知"
	}
	return s
}

func strategyOrDefault(s string) string {
	if strings.TrimSpace(s) == "" {
		return "默认策略"
	}
	return s
}

func addStat(m map[string]*StatAcc, key, _ string, s sample) {
	acc, ok := m[key]
	if !ok {
		acc = &StatAcc{Key: key}
		m[key] = acc
	}
	acc.Add("", s)
}

func flatten(m map[string]*StatAcc) []Stats {
	out := make([]Stats, 0, len(m))
	for _, v := range m {
		out = append(out, v.Stats())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Samples > out[j].Samples })
	return out
}

func actionLabel(a string) string {
	switch a {
	case "watch":
		return "候选观察"
	case "buy":
		return "买入"
	case "add":
		return "加仓"
	case "sell":
		return "卖出"
	case "reduce":
		return "减仓"
	case "close":
		return "清仓"
	case "hold":
		return "持有"
	}
	return a
}

func regimeOrDefault(r string) string {
	if r == "" {
		return "未知"
	}
	return r
}

func gateLabel(g string) string {
	switch g {
	case "executed":
		return "已执行"
	case "passed":
		return "通过闸门"
	case "rejected":
		return "被拒"
	case "recorded":
		return "仅记录"
	case "candidate":
		return "候选打分"
	case "planned":
		return "盘前计划"
	}
	return g
}

// verdict 给出“证据是否足够”的结论，避免用 5 个样本吹成有效策略。
func verdict(st Stats) (string, string) {
	switch {
	case st.Samples == 0:
		return "无样本", "还没有可评估的决策结果。先积累 T+1 样本，任何收益结论都不成立。"
	case st.Samples < 30:
		return "样本不足", fmt.Sprintf("仅 %d 个已评估样本，统计上无法区分能力与运气（建议 ≥30）。", st.Samples)
	case st.Samples < 60:
		return "初步证据", fmt.Sprintf("%d 个样本，胜率 %.1f%%、平均超额 %.2f%%，只能作为方向性参考，不足以支撑加仓。", st.Samples, st.HitRate, st.AvgAlpha)
	}
	if math.Abs(st.TStat) >= 2 && st.AvgAlpha > 0 {
		return "统计显著", fmt.Sprintf("%d 个样本，胜率 %.1f%%、平均超额 %.2f%%，t=%.2f，可认为存在真实选股能力。", st.Samples, st.HitRate, st.AvgAlpha, st.TStat)
	}
	if st.AvgAlpha <= 0 {
		return "证伪", fmt.Sprintf("%d 个样本，平均超额 %.2f%% ≤ 0，当前策略没有跑赢市场，应收紧而非放大。", st.Samples, st.AvgAlpha)
	}
	return "证据偏弱", fmt.Sprintf("%d 个样本，平均超额 %.2f%% 但 t=%.2f 不显著，需继续积累。", st.Samples, st.AvgAlpha, st.TStat)
}
