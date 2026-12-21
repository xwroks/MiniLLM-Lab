package store

import (
	"aiguling/pkg/model"
	"database/sql"
	"encoding/json"
	"log"
	"sort"
	"time"
)

// daily_review_store.go 提供每日收盘复盘记录的读写与当日原始数据采集。
// 记录按 (user_id, date) 唯一，重复生成时覆盖为最新版本；所有查询严格绑定当前用户。

func decodeDailyReviewData(raw string) (map[string]string, error) {
	raw = decodeLargeText(raw)
	var doc map[string]string
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func (u *UserStore) scanDailyReview(row interface{ Scan(...any) error }) (*model.DailyReview, error) {
	var r model.DailyReview
	var raw string
	if err := row.Scan(&r.UserID, &r.Date, &raw); err != nil {
		return nil, err
	}
	doc, err := decodeDailyReviewData(raw)
	if err != nil {
		return nil, err
	}
	r.NextTradingDate = doc["next_trading_date"]
	r.Status = doc["status"]
	r.Summary = doc["summary"]
	r.Trigger = doc["trigger"]
	r.GeneratedAt = doc["generated_at"]
	r.PriorContext = decodeLargeText(doc["prior_context"])
	_ = json.Unmarshal([]byte(decodeLargeText(doc["trading_json"])), &r.Trading)
	_ = json.Unmarshal([]byte(decodeLargeText(doc["decisions_json"])), &r.Decisions)
	_ = json.Unmarshal([]byte(decodeLargeText(doc["data_json"])), &r.Data)
	_ = json.Unmarshal([]byte(decodeLargeText(doc["logs_json"])), &r.Logs)
	_ = json.Unmarshal([]byte(decodeLargeText(doc["assessment_json"])), &r.Assessment)
	return &r, nil
}

// SaveDailyReview 幂等保存（或覆盖）某日复盘。
func (u *UserStore) SaveDailyReview(r *model.DailyReview) error {
	if r == nil || r.Date == "" {
		return nil
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	if r.GeneratedAt == "" {
		r.GeneratedAt = now
	}
	doc := map[string]string{
		"next_trading_date": r.NextTradingDate,
		"status":            r.Status,
		"summary":           r.Summary,
		"trading_json":      encodeLargeText(mustJSON(r.Trading)),
		"decisions_json":    encodeLargeText(mustJSON(r.Decisions)),
		"data_json":         encodeLargeText(mustJSON(r.Data)),
		"logs_json":         encodeLargeText(mustJSON(r.Logs)),
		"assessment_json":   encodeLargeText(mustJSON(r.Assessment)),
		"prior_context":     encodeLargeText(r.PriorContext),
		"trigger":           r.Trigger,
		"generated_at":      r.GeneratedAt,
	}
	raw, _ := json.Marshal(doc)
	payload := encodeLargeText(string(raw))
	_, err := u.db.db.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at)
		VALUES('daily_review',?,?,'','',?,?,?)
		ON CONFLICT(namespace,owner_id,bucket_date,ref_key,item_key) DO UPDATE SET data_json=excluded.data_json,updated_at=excluded.updated_at`,
		u.uid, r.Date, payload, now, now)
	return err
}

// LoadDailyReview 读取指定交易日复盘；无记录返回 nil, sql.ErrNoRows。
func (u *UserStore) LoadDailyReview(date string) (*model.DailyReview, error) {
	row := u.db.db.QueryRow(`SELECT owner_id,bucket_date,data_json FROM app_state
		WHERE namespace='daily_review' AND owner_id=? AND bucket_date=? AND ref_key='' AND item_key=''`, u.uid, date)
	return u.scanDailyReview(row)
}

// LatestDailyReviewBefore 返回 date 之前最近一个交易日的复盘，用于下一交易日决策先导。
func (u *UserStore) LatestDailyReviewBefore(date string) (*model.DailyReview, error) {
	row := u.db.db.QueryRow(`SELECT owner_id,bucket_date,data_json FROM app_state
		WHERE namespace='daily_review' AND owner_id=? AND bucket_date<? AND ref_key='' AND item_key='' ORDER BY bucket_date DESC LIMIT 1`, u.uid, date)
	return u.scanDailyReview(row)
}

// ListDailyReviews 返回最近 limit 条复盘（日期倒序）。
func (u *UserStore) ListDailyReviews(limit int) []model.DailyReview {
	if limit <= 0 || limit > 120 {
		limit = 30
	}
	rows, err := u.db.db.Query(`SELECT owner_id,bucket_date,data_json FROM app_state
		WHERE namespace='daily_review' AND owner_id=? AND ref_key='' AND item_key='' ORDER BY bucket_date DESC LIMIT ?`, u.uid, limit)
	if err != nil {
		log.Printf("daily reviews query: %v", err)
		return []model.DailyReview{}
	}
	defer rows.Close()
	out := []model.DailyReview{}
	for rows.Next() {
		if r, err := u.scanDailyReview(rows); err == nil && r != nil {
			out = append(out, *r)
		}
	}
	return out
}

// HasDailyReview 判断某日复盘是否已生成。
func (u *UserStore) HasDailyReview(date string) bool {
	var n int
	_ = u.db.db.QueryRow(`SELECT COUNT(1) FROM app_state WHERE namespace='daily_review' AND owner_id=? AND bucket_date=? AND ref_key='' AND item_key=''`, u.uid, date).Scan(&n)
	return n > 0
}

// LedgerByDate 读取指定交易日账本。
func (u *UserStore) LedgerByDate(date string) (model.LedgerDay, bool) {
	var d model.LedgerDay
	err := u.db.db.QueryRow(`SELECT date,total_assets,cash,positions,day_profit,day_profit_pct
		FROM ledger WHERE user_id=? AND date=?`, u.uid, date).
		Scan(&d.Date, &d.TotalAssets, &d.Cash, &d.Positions, &d.DayProfit, &d.DayProfitPct)
	if err != nil {
		return d, false
	}
	return d, true
}

// DecisionsOn 返回指定交易日的全部决策流水（正序）。
func (u *UserStore) DecisionsOn(date string) []model.DecisionLog {
	rows, err := u.db.db.Query(`SELECT id,date,code,name,action,shares,price,score,signals_json,reason,llm_comment,
		player_override,executed,mode,advice_id,run_id,status,risk_json,trace_id,created_at
		FROM decisions WHERE kind='log' AND user_id=? AND date=? ORDER BY id ASC`, u.uid, date)
	if err != nil {
		log.Printf("daily review decisions query: %v", err)
		return []model.DecisionLog{}
	}
	defer rows.Close()
	list := []model.DecisionLog{}
	for rows.Next() {
		var d model.DecisionLog
		var sig, ts string
		var ov, ex int
		if err := rows.Scan(&d.ID, &d.Date, &d.Code, &d.Name, &d.Action, &d.Shares, &d.Price, &d.Score,
			&sig, &d.Reason, &d.LLMComment, &ov, &ex, &d.Mode, &d.AdviceID, &d.RunID, &d.Status, &d.RiskJSON, &d.TraceID, &ts); err != nil {
			continue
		}
		_ = json.Unmarshal([]byte(sig), &d.Signals)
		d.PlayerOverride = ov == 1
		d.Executed = ex == 1
		d.CreatedAt = mustParseTime(ts)
		list = append(list, d)
	}
	return list
}

// TracesOn 返回指定交易日的全部 AI 决策流水（正序）。
func (u *UserStore) TracesOn(date string) []model.AITrace {
	rows, err := u.db.db.Query(`SELECT id,user_id,date,model,mode,rounds,tool_calls_json,prompt_chars,out_tokens,cost_usd,
		latency_ms,fallback,summary,raw_json,COALESCE(prompt_version,''),COALESCE(prompt_hash,''),COALESCE(review_rejects_json,''),created_at
		FROM ai_runs WHERE record_type='trace' AND user_id=? AND date=? ORDER BY id ASC`, u.uid, date)
	if err != nil {
		log.Printf("daily review traces query: %v", err)
		return []model.AITrace{}
	}
	defer rows.Close()
	out := []model.AITrace{}
	for rows.Next() {
		var t model.AITrace
		var tools, created, rejects string
		if err := rows.Scan(&t.ID, &t.UserID, &t.Date, &t.Model, &t.Mode, &t.Rounds, &tools, &t.PromptChars,
			&t.OutTokens, &t.CostUSD, &t.LatencyMS, &t.Fallback, &t.Summary, &t.RawJSON, &t.PromptVersion, &t.PromptHash, &rejects, &created); err != nil {
			continue
		}
		t.RawJSON = decodeLargeText(t.RawJSON)
		_ = json.Unmarshal([]byte(tools), &t.ToolCalls)
		if rejects != "" {
			_ = json.Unmarshal([]byte(rejects), &t.ReviewRejects)
		}
		t.CreatedAt = mustParseTime(created)
		out = append(out, t)
	}
	return out
}

// SystemLogsOn 返回指定自然日的用户运行日志（最新在前，最多 limit 条）。
func (u *UserStore) SystemLogsOn(date string, limit int) []model.SystemLog {
	if limit <= 0 || limit > 1000 {
		limit = 500
	}
	rows, err := u.db.db.Query(`SELECT id,user_id,category,level,source_id,summary,detail,created_at
		FROM events WHERE namespace='system' AND kind='system' AND user_id=? AND created_at>=? AND created_at<? ORDER BY id DESC LIMIT ?`, u.uid, date, nextDayKey(date), limit)
	if err != nil {
		return []model.SystemLog{}
	}
	defer rows.Close()
	out := []model.SystemLog{}
	for rows.Next() {
		var x model.SystemLog
		if err := rows.Scan(&x.ID, &x.UserID, &x.Category, &x.Level, &x.Source, &x.Message, &x.Detail, &x.CreatedAt); err != nil {
			continue
		}
		out = append(out, x)
	}
	return out
}

// AutoRunsOn 返回指定交易日启动的自主执行运行记录（最新在前）。
func (u *UserStore) AutoRunsOn(date string, limit int) []model.AutoRun {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := u.db.db.Query(`SELECT id,user_id,plan_id,trigger,status,market_state,decisions_json,trades_json,
		rejects_json,error,summary,started_at,finished_at FROM auto_runs
		WHERE record_kind='run' AND user_id=? AND started_at>=? AND started_at<? ORDER BY id DESC LIMIT ?`, u.uid, date, nextDayKey(date), limit)
	if err != nil {
		return []model.AutoRun{}
	}
	defer rows.Close()
	out := []model.AutoRun{}
	for rows.Next() {
		var r model.AutoRun
		var started string
		var finished sql.NullString
		if err := rows.Scan(&r.ID, &r.UserID, &r.PlanID, &r.Trigger, &r.Status, &r.MarketState,
			&r.DecisionsJSON, &r.TradesJSON, &r.RejectsJSON, &r.Error, &r.Summary, &started, &finished); err != nil {
			continue
		}
		r.StartedAt = mustParseTime(started)
		if finished.Valid && finished.String != "" {
			t := mustParseTime(finished.String)
			r.FinishedAt = &t
		}
		out = append(out, r)
	}
	return out
}

// PreopenCountOn 返回指定日期的盘前分析计划轮数。
func (u *UserStore) PreopenCountOn(date string) int {
	var n int
	_ = u.db.db.QueryRow(`SELECT COUNT(1) FROM auto_runs WHERE record_kind='preopen' AND user_id=? AND plan_date=?`, u.uid, date).Scan(&n)
	return n
}

// DecisionRecordStatsOn 汇总决策证据链（decision_records）的拦截、状态与拒绝原因。
func (u *UserStore) DecisionRecordStatsOn(date string) (total int, gate map[string]int, source map[string]int, action map[string]int, rejects []model.ReviewReject) {
	gate = map[string]int{}
	source = map[string]int{}
	action = map[string]int{}
	rows, err := u.db.db.Query(`SELECT code,name,action,source,gate_status,gate_reason
		FROM decisions WHERE kind='record' AND user_id=? AND date=? ORDER BY id ASC`, u.uid, date)
	if err != nil {
		return 0, gate, source, action, nil
	}
	defer rows.Close()
	type rejectKey struct{ code, action, reason string }
	reasonCount := map[rejectKey]int{}
	names := map[string]string{}
	for rows.Next() {
		var code, name, act, src, gs, gr string
		if err := rows.Scan(&code, &name, &act, &src, &gs, &gr); err != nil {
			continue
		}
		total++
		gate[gs]++
		if src != "" {
			source[src]++
		}
		action[act]++
		if name != "" {
			names[code] = name
		}
		if (gs == "rejected" || gs == "blocked") && gr != "" {
			reasonCount[rejectKey{code, act, gr}]++
		}
	}
	for k, n := range reasonCount {
		rejects = append(rejects, model.ReviewReject{Code: k.code, Name: names[k.code], Action: k.action, Reason: k.reason, Count: n})
	}
	sort.Slice(rejects, func(i, j int) bool {
		if rejects[i].Count != rejects[j].Count {
			return rejects[i].Count > rejects[j].Count
		}
		return rejects[i].Code < rejects[j].Code
	})
	if len(rejects) > 8 {
		rejects = rejects[:8]
	}
	return total, gate, source, action, rejects
}

// MarketDailyByDate 读取指定交易日的市场宽度统计。
func (d *DB) MarketDailyByDate(date string) (MarketDailyStat, bool) {
	return d.loadMarketDaily(date)
}

// MarketDailyBefore 读取指定日期之前最近一个交易日的市场宽度统计。
func (d *DB) MarketDailyBefore(date string) (MarketDailyStat, bool) {
	var latest string
	if err := d.db.QueryRow(`SELECT COALESCE(MAX(bucket_date),'') FROM app_state WHERE namespace='read.market_daily' AND owner_id=0 AND bucket_date<?`, date).Scan(&latest); err != nil || latest == "" {
		return MarketDailyStat{}, false
	}
	return d.loadMarketDaily(latest)
}

// MarketSnapshotEqualWeight 返回指定交易日全市场等权平均涨跌幅（%）；指数日线缺失时作为市场收益代理。
func (d *DB) MarketSnapshotEqualWeight(date string) (avg float64, count int, ok bool) {
	var avgNull sql.NullFloat64
	var n int
	err := d.db.QueryRow(`SELECT AVG(pct), COUNT(1) FROM market_daily WHERE trade_date=? AND close>0`, date).Scan(&avgNull, &n)
	if err != nil || !avgNull.Valid || n == 0 {
		return 0, 0, false
	}
	return avgNull.Float64, n, true
}

// NextTradingDay 返回严格晚于 date 的下一个交易日（按交易日历/周末兜底）。
func (d *DB) NextTradingDay(date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return ""
	}
	for i := 0; i < 30; i++ {
		t = t.AddDate(0, 0, 1)
		ds := t.Format("2006-01-02")
		if d.IsTradingDay(ds) {
			return ds
		}
	}
	return ""
}

// AdminDailyReviews 管理端跨用户查询每日复盘列表。
func (d *DB) AdminDailyReviews(uid int64, date string, limit int) []map[string]any {
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	where := []string{"r.namespace='daily_review'", "r.ref_key=''", "r.item_key=''"}
	args := []any{}
	if uid > 0 {
		where = append(where, "r.owner_id=?")
		args = append(args, uid)
	}
	if date != "" {
		where = append(where, "r.bucket_date=?")
		args = append(args, date)
	}
	args = append(args, limit)
	q := `SELECT r.owner_id,COALESCE(u.username,'') AS username,r.bucket_date AS date,r.data_json,r.updated_at
		FROM app_state r LEFT JOIN users u ON u.id=r.owner_id
		WHERE ` + joinAnd(where) + ` ORDER BY r.bucket_date DESC, r.updated_at DESC LIMIT ?`
	rows, err := d.db.Query(q, args...)
	if err != nil {
		return []map[string]any{}
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var userID int64
		var username, day, raw, updated string
		if rows.Scan(&userID, &username, &day, &raw, &updated) != nil {
			continue
		}
		doc, err := decodeDailyReviewData(raw)
		if err != nil {
			continue
		}
		out = append(out, map[string]any{
			"user_id": userID, "username": username, "date": day,
			"next_trading_date": doc["next_trading_date"], "status": doc["status"],
			"summary": doc["summary"], "assessment_json": decodeLargeText(doc["assessment_json"]),
			"generated_at": doc["generated_at"],
		})
	}
	return out
}

func joinAnd(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += " AND "
		}
		out += p
	}
	return out
}
