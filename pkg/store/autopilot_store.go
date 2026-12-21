package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"aiguling/pkg/model"
)

// LoadMandate 读取授权；不存在返回 (nil, nil)。
func (d *DB) LoadMandate(uid int64) (*model.Mandate, error) {
	var m model.Mandate
	var universe string
	var updated string
	err := d.db.QueryRow(`SELECT user_id,max_total_weight,max_single_weight,max_positions,max_order_amount,
		max_daily_amount,max_daily_trades,min_cash,daily_loss_limit_pct,stop_loss_pct,take_profit_pct,
		cooldown_minutes,interval_minutes,universe_json,exclude_st,llm_fallback,resume_on_restart,version,updated_at
		FROM auto_state WHERE user_id=?`, uid).Scan(
		&m.UserID, &m.MaxTotalWeight, &m.MaxSingleWeight, &m.MaxPositions, &m.MaxOrderAmount,
		&m.MaxDailyAmount, &m.MaxDailyTrades, &m.MinCash, &m.DailyLossLimitPct, &m.StopLossPct, &m.TakeProfitPct,
		&m.CooldownMinutes, &m.IntervalMinutes, &universe, &m.ExcludeST, &m.LLMFallback, &m.ResumeOnRestart,
		&m.Version, &updated)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(universe), &m.Universe)
	m.UpdatedAt = mustParseTime(updated)
	return &m, nil
}

// SaveMandate 保存授权。
func (d *DB) SaveMandate(uid int64, m *model.Mandate) error {
	if m == nil {
		return fmt.Errorf("mandate is nil")
	}
	u := mustJSON(m.Universe)
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = time.Now()
	}
	_, err := d.db.Exec(`INSERT INTO auto_state(
		user_id,max_total_weight,max_single_weight,max_positions,max_order_amount,max_daily_amount,
		max_daily_trades,min_cash,daily_loss_limit_pct,stop_loss_pct,take_profit_pct,cooldown_minutes,
		interval_minutes,universe_json,exclude_st,llm_fallback,resume_on_restart,version,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET
		max_total_weight=excluded.max_total_weight,max_single_weight=excluded.max_single_weight,
		max_positions=excluded.max_positions,max_order_amount=excluded.max_order_amount,
		max_daily_amount=excluded.max_daily_amount,max_daily_trades=excluded.max_daily_trades,
		min_cash=excluded.min_cash,daily_loss_limit_pct=excluded.daily_loss_limit_pct,
		stop_loss_pct=excluded.stop_loss_pct,take_profit_pct=excluded.take_profit_pct,
		cooldown_minutes=excluded.cooldown_minutes,interval_minutes=excluded.interval_minutes,
		universe_json=excluded.universe_json,exclude_st=excluded.exclude_st,llm_fallback=excluded.llm_fallback,
		resume_on_restart=excluded.resume_on_restart,version=excluded.version,updated_at=excluded.updated_at`,
		uid, m.MaxTotalWeight, m.MaxSingleWeight, m.MaxPositions, m.MaxOrderAmount, m.MaxDailyAmount,
		m.MaxDailyTrades, m.MinCash, m.DailyLossLimitPct, m.StopLossPct, m.TakeProfitPct, m.CooldownMinutes,
		m.IntervalMinutes, u, m.ExcludeST, m.LLMFallback, m.ResumeOnRestart, m.Version,
		m.UpdatedAt.Format(time.RFC3339))
	return err
}

// LoadAutoRuntime 读取运行状态；不存在返回 disarmed 默认值。
func (d *DB) LoadAutoRuntime(uid int64) (*model.AutoRuntime, error) {
	var r model.AutoRuntime
	var paused, last, next, updated sql.NullString
	err := d.db.QueryRow(`SELECT user_id,status,paused_reason,paused_until,last_run_at,next_run_at,
		day,day_start_equity,day_trades,day_amount,day_pnl,consecutive_losses,updated_at
		FROM auto_state WHERE user_id=?`, uid).Scan(
		&r.UserID, &r.Status, &r.PausedReason, &paused, &last, &next,
		&r.Day, &r.DayStartEquity, &r.DayTrades, &r.DayAmount, &r.DayPnl, &r.ConsecutiveLosses, &updated)
	if err == sql.ErrNoRows {
		return &model.AutoRuntime{UserID: uid, Status: "disarmed"}, nil
	}
	if err != nil {
		return nil, err
	}
	r.PausedUntil = parseNullableTime(paused)
	r.LastRunAt = parseNullableTime(last)
	r.NextRunAt = parseNullableTime(next)
	r.UpdatedAt = mustParseTime(updated.String)
	return &r, nil
}

// SaveAutoRuntime 保存运行状态。
func (d *DB) SaveAutoRuntime(uid int64, r *model.AutoRuntime) error {
	if r == nil {
		return fmt.Errorf("runtime is nil")
	}
	if r.UpdatedAt.IsZero() {
		r.UpdatedAt = time.Now()
	}
	_, err := d.db.Exec(`INSERT INTO auto_state(user_id,status,paused_reason,paused_until,last_run_at,next_run_at,
		day,day_start_equity,day_trades,day_amount,day_pnl,consecutive_losses,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET status=excluded.status,paused_reason=excluded.paused_reason,
		paused_until=excluded.paused_until,last_run_at=excluded.last_run_at,next_run_at=excluded.next_run_at,
		day=excluded.day,day_start_equity=excluded.day_start_equity,day_trades=excluded.day_trades,
		day_amount=excluded.day_amount,day_pnl=excluded.day_pnl,consecutive_losses=excluded.consecutive_losses,
		updated_at=excluded.updated_at`,
		uid, r.Status, r.PausedReason, nullTime(r.PausedUntil), nullTime(r.LastRunAt), nullTime(r.NextRunAt),
		r.Day, r.DayStartEquity, r.DayTrades, r.DayAmount, r.DayPnl, r.ConsecutiveLosses,
		r.UpdatedAt.Format(time.RFC3339))
	return err
}

// AppendAutoRun 新建自动运行记录，返回 ID。
func (d *DB) AppendAutoRun(r *model.AutoRun) (int64, error) {
	if r.StartedAt.IsZero() {
		r.StartedAt = time.Now()
	}
	res, err := d.db.Exec(`INSERT INTO auto_runs(record_kind,user_id,plan_id,trigger,status,market_state,decisions_json,
		trades_json,rejects_json,error,summary,started_at,heartbeat_at) VALUES('run',?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.UserID, r.PlanID, r.Trigger, r.Status, r.MarketState, defJSON(r.DecisionsJSON),
		defJSON(r.TradesJSON), defJSON(r.RejectsJSON), r.Error, r.Summary,
		r.StartedAt.Format(time.RFC3339), r.StartedAt.Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// AcquireAutoRunLease 用数据库行做跨进程租约：
// 先回收心跳超时的 running 记录，再插入本轮记录；同一用户同时只允许一轮。
func (d *DB) AcquireAutoRunLease(r *model.AutoRun, owner string, staleAfter time.Duration) (int64, error) {
	if r.StartedAt.IsZero() {
		r.StartedAt = time.Now()
	}
	now := time.Now()
	cutoff := now.Add(-staleAfter).Format(time.RFC3339)
	tx, err := d.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE auto_runs SET status='stale', finished_at=?, error='心跳超时，租约自动释放'
		WHERE record_kind='run' AND user_id=? AND status='running' AND (heartbeat_at='' OR heartbeat_at < ?)`,
		now.Format(time.RFC3339), r.UserID, cutoff); err != nil {
		return 0, err
	}
	var active int
	if err := tx.QueryRow(`SELECT COUNT(1) FROM auto_runs WHERE record_kind='run' AND user_id=? AND status='running'`, r.UserID).Scan(&active); err != nil {
		return 0, err
	}
	if active > 0 {
		return 0, fmt.Errorf("AI 自动任务正在运行（跨进程租约占用）")
	}
	res, err := tx.Exec(`INSERT INTO auto_runs(record_kind,user_id,plan_id,trigger,status,market_state,decisions_json,
		trades_json,rejects_json,error,summary,started_at,heartbeat_at,lease_owner) VALUES('run',?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.UserID, r.PlanID, r.Trigger, r.Status, r.MarketState, defJSON(r.DecisionsJSON),
		defJSON(r.TradesJSON), defJSON(r.RejectsJSON), r.Error, r.Summary,
		r.StartedAt.Format(time.RFC3339), now.Format(time.RFC3339), owner)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

// TouchAutoRun 刷新运行心跳；租约被回收后不再续期。
func (d *DB) TouchAutoRun(id int64) error {
	_, err := d.db.Exec(`UPDATE auto_runs SET heartbeat_at=? WHERE id=? AND record_kind='run' AND status='running'`, time.Now().Format(time.RFC3339), id)
	return err
}

// FinishAutoRun 结算自动运行记录。
// marketState 是本轮决策实际使用的行情状态（legacy 三态 bull/bear/sideways）；
// 预览完成前失败时传空串，此时保留 BeginRun 写入的原值，不覆盖已有 market_state。
func (d *DB) FinishAutoRun(uid, id int64, status, summary, decisions, trades, rejects, errMsg, marketState string) error {
	now := time.Now().Format(time.RFC3339)
	_, err := d.db.Exec(`UPDATE auto_runs SET status=?,summary=?,decisions_json=?,trades_json=?,
		rejects_json=?,error=?,market_state=CASE WHEN ?<>'' THEN ? ELSE market_state END,
		finished_at=? WHERE id=? AND user_id=? AND record_kind='run'`,
		status, summary, defJSON(decisions), defJSON(trades), defJSON(rejects), errMsg,
		marketState, marketState, now, id, uid)
	return err
}

// LoadAutoRuns 读取自动运行审计。
func (d *DB) LoadAutoRuns(uid int64, limit int) []model.AutoRun {
	if limit <= 0 {
		limit = 30
	}
	rows, err := d.db.Query(`SELECT id,user_id,plan_id,trigger,status,market_state,decisions_json,trades_json,
		rejects_json,error,summary,started_at,finished_at FROM auto_runs WHERE record_kind='run' AND user_id=? ORDER BY id DESC LIMIT ?`, uid, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []model.AutoRun
	for rows.Next() {
		var r model.AutoRun
		var started string
		var finished sql.NullString
		if err := rows.Scan(&r.ID, &r.UserID, &r.PlanID, &r.Trigger, &r.Status, &r.MarketState,
			&r.DecisionsJSON, &r.TradesJSON, &r.RejectsJSON, &r.Error, &r.Summary, &started, &finished); err != nil {
			continue
		}
		r.StartedAt = mustParseTime(started)
		r.FinishedAt = parseNullableTime(finished)
		out = append(out, r)
	}
	return out
}

// AppendModeEvent 记录模式切换。
func (d *DB) AppendModeEvent(e *model.ModeEvent) error {
	if e.CreatedAt.IsZero() {
		e.CreatedAt = time.Now()
	}
	ts := e.CreatedAt.Format(time.RFC3339)
	data, _ := json.Marshal(map[string]string{"from_mode": e.FromMode, "to_mode": e.ToMode, "reason": e.Reason})
	_, err := d.db.Exec(`INSERT INTO events(namespace,kind,user_id,source_id,status,summary,payload_json,created_at,updated_at)
		VALUES('system','mode',?,?,?,?,?,?,?)`,
		e.UserID, e.FromMode, e.ToMode, e.Reason, string(data), ts, ts)
	return err
}

// LoadModeEvents 读取模式切换记录。
func (d *DB) LoadModeEvents(uid int64, limit int) []model.ModeEvent {
	if limit <= 0 {
		limit = 20
	}
	rows, err := d.db.Query(`SELECT id,user_id,source_id AS source,status,summary AS message,payload_json AS data_json,created_at FROM events
		WHERE namespace='system' AND kind='mode' AND user_id=? ORDER BY id DESC LIMIT ?`, uid, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []model.ModeEvent
	for rows.Next() {
		var e model.ModeEvent
		var created, raw string
		if err := rows.Scan(&e.ID, &e.UserID, &e.FromMode, &e.ToMode, &e.Reason, &raw, &created); err != nil {
			continue
		}
		var v map[string]string
		if json.Unmarshal([]byte(raw), &v) == nil {
			if v["from_mode"] != "" {
				e.FromMode = v["from_mode"]
			}
			if v["to_mode"] != "" {
				e.ToMode = v["to_mode"]
			}
			if v["reason"] != "" {
				e.Reason = v["reason"]
			}
		}
		e.CreatedAt = mustParseTime(created)
		out = append(out, e)
	}
	return out
}

func parseNullableTime(s sql.NullString) *time.Time {
	if !s.Valid || s.String == "" {
		return nil
	}
	t := mustParseTime(s.String)
	return &t
}

func nullTime(t *time.Time) any {
	if t == nil || t.IsZero() {
		return nil
	}
	return t.Format(time.RFC3339)
}

func defJSON(s string) string {
	if s == "" {
		return "[]"
	}
	return s
}
