package store

import (
	"fmt"
	"log"
	"strings"
	"time"
)

// adminRows 执行只读查询并返回可直接 JSON 序列化的行。
// 管理端运营分析只读，不接受外部拼接 SQL；筛选条件一律通过参数传入。
func (d *DB) adminRows(query string, args ...any) []map[string]any {
	rows, err := d.db.Query(query, args...)
	if err != nil {
		log.Printf("adminRows query failed: %v | sql=%s", err, query)
		return []map[string]any{}
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return []map[string]any{}
	}
	out := make([]map[string]any, 0, 16)
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			continue
		}
		m := make(map[string]any, len(cols))
		for i, c := range cols {
			switch v := vals[i].(type) {
			case []byte:
				m[c] = string(v)
			default:
				m[c] = v
			}
		}
		out = append(out, m)
	}
	return out
}

func (d *DB) adminCount(query string, args ...any) int {
	var n int
	if err := d.db.QueryRow(query, args...).Scan(&n); err != nil {
		return 0
	}
	return n
}

func (d *DB) adminFloat(query string, args ...any) float64 {
	var n float64
	if err := d.db.QueryRow(query, args...).Scan(&n); err != nil {
		return 0
	}
	return n
}

func (d *DB) adminString(query string, args ...any) string {
	var s string
	if err := d.db.QueryRow(query, args...).Scan(&s); err != nil {
		return ""
	}
	return s
}

// AdminOpsDashboard 返回运营概览所需的游戏指标与健康告警。
func (d *DB) AdminOpsDashboard(today string, now time.Time) map[string]any {
	members := d.adminCount(`SELECT COUNT(1) FROM users WHERE role='member'`)
	active := d.adminCount(`SELECT COUNT(1) FROM users WHERE role='member' AND status='active'`)
	disabled := members - active
	cash := d.adminFloat(`SELECT COALESCE(SUM(cash),0) FROM accounts`)
	posValue := d.adminFloat(`SELECT COALESCE(SUM(market_value),0) FROM positions`)
	equity := cash + posValue
	todayTrades := d.adminCount(`SELECT COUNT(1) FROM trades WHERE substr(time,1,10)=?`, today)
	todayDecisions := d.adminCount(`SELECT COUNT(1) FROM decision_logs WHERE date=?`, today)
	pending := d.adminCount(`SELECT COUNT(1) FROM pending_orders WHERE status='pending'`)
	autoRunning := d.adminCount(`SELECT COUNT(1) FROM auto_runtime WHERE status IN ('armed','running')`)
	autoPaused := d.adminCount(`SELECT COUNT(1) FROM auto_runtime WHERE status='paused'`)
	errorLogs := d.adminCount(`SELECT COUNT(1) FROM system_logs WHERE level='error' AND created_at>=?`, now.Add(-24*time.Hour).Format("2006-01-02 15:04:05"))
	latestRank := d.adminString(`SELECT COALESCE(MAX(date),'') FROM daily_rankings`)
	latestBar := d.adminString(`SELECT COALESCE(MAX(date),'') FROM daily_bars`)
	latestDay := d.adminString(`SELECT COALESCE(MAX(date),'') FROM trading_calendar WHERE is_open=1 AND date<=?`, today)
	missingBars := d.adminCount(`SELECT COUNT(1) FROM stock_meta m WHERE NOT EXISTS(SELECT 1 FROM daily_bars b WHERE b.code=m.code)`)
	negativeCash := d.adminCount(`SELECT COUNT(1) FROM accounts WHERE cash < 0`)
	modeRows := d.adminRows(`SELECT COALESCE(l.mode,'manual') AS mode, COUNT(1) AS n
		FROM users u LEFT JOIN user_llm l ON l.user_id=u.id
		WHERE u.role='member' GROUP BY COALESCE(l.mode,'manual') ORDER BY n DESC`)

	alerts := make([]map[string]any, 0, 8)
	if latestBar == "" {
		alerts = append(alerts, adminAlert("danger", "行情库为空", "daily_bars 尚无日线数据，请先执行行情同步"))
	} else if latestDay != "" && latestBar < latestDay {
		alerts = append(alerts, adminAlert("danger", "日线未覆盖最新交易日", fmt.Sprintf("最新交易日 %s，K线最新 %s", latestDay, latestBar)))
	}
	if missingBars > 0 {
		alerts = append(alerts, adminAlert("warn", "候选池存在无K线标的", fmt.Sprintf("%d 只股票在 stock_meta 中没有日线", missingBars)))
	}
	if negativeCash > 0 {
		alerts = append(alerts, adminAlert("danger", "存在负现金账户", fmt.Sprintf("%d 个账户 cash < 0，请核对结算", negativeCash)))
	}
	if pending > 0 {
		alerts = append(alerts, adminAlert("info", "有挂单等待成交", fmt.Sprintf("%d 笔挂单处于 pending", pending)))
	}
	if autoPaused > 0 {
		alerts = append(alerts, adminAlert("warn", "AI 自主任务暂停", fmt.Sprintf("%d 个账户的自主任务处于 paused", autoPaused)))
	}
	if errorLogs > 0 {
		alerts = append(alerts, adminAlert("warn", "近24小时运行错误", fmt.Sprintf("%d 条 error 级系统日志", errorLogs)))
	}
	if now.Hour() > 15 || (now.Hour() == 15 && now.Minute() >= 5) {
		if latestRank != today {
			alerts = append(alerts, adminAlert("warn", "今日榜单尚未结算", "已过 15:05，daily_rankings 没有今日记录"))
		}
	}
	if len(alerts) == 0 {
		alerts = append(alerts, adminAlert("ok", "运行正常", "未发现数据新鲜度、资金或 AI 运行异常"))
	}

	return map[string]any{
		"date":              today,
		"members":           members,
		"active":            active,
		"disabled":          disabled,
		"cash":              cash,
		"equity":            equity,
		"positions_value":   posValue,
		"today_trades":      todayTrades,
		"today_decisions":   todayDecisions,
		"pending_orders":    pending,
		"auto_running":      autoRunning,
		"auto_paused":       autoPaused,
		"error_logs_24h":    errorLogs,
		"latest_rank_date":  latestRank,
		"latest_bar_date":   latestBar,
		"latest_trade_day":  latestDay,
		"missing_bars":      missingBars,
		"mode_distribution": modeRows,
		"alerts":            alerts,
	}
}

func adminAlert(level, title, detail string) map[string]any {
	return map[string]any{"level": level, "title": title, "detail": detail}
}

// AdminOpsMarket 返回行情数据裁判页所需的数据新鲜度、候选池与公司行为。
func (d *DB) AdminOpsMarket() map[string]any {
	codes, bars := d.CountDailyBars()
	latestBar := d.adminString(`SELECT COALESCE(MAX(date),'') FROM daily_bars`)
	latestDay := d.adminString(`SELECT COALESCE(MAX(date),'') FROM trading_calendar WHERE is_open=1 AND date<=date('now','localtime')`)
	sources := d.adminRows(`SELECT source, COUNT(1) AS bars, COUNT(DISTINCT code) AS codes,
		MIN(date) AS first_date, MAX(date) AS last_date
		FROM daily_bars GROUP BY source ORDER BY bars DESC`)
	stocks := d.adminRows(`SELECT m.code,m.name,m.board,m.limit_pct,m.is_st,m.status,
		COALESCE((SELECT COUNT(1) FROM daily_bars b WHERE b.code=m.code),0) AS bars,
		COALESCE((SELECT MAX(b.date) FROM daily_bars b WHERE b.code=m.code),'') AS latest_date
		FROM stock_meta m ORDER BY m.code`)
	issues := d.adminRows(`SELECT m.code,m.name,COALESCE(COUNT(b.code),0) AS bars,COALESCE(MAX(b.date),'') AS latest_date
		FROM stock_meta m LEFT JOIN daily_bars b ON b.code=m.code
		GROUP BY m.code,m.name
		HAVING COUNT(b.code)=0 OR COALESCE(MAX(b.date),'') <> ?
		ORDER BY bars ASC, m.code`, latestBar)
	calendar := d.adminRows(`SELECT date,is_open,note FROM trading_calendar ORDER BY date DESC LIMIT 20`)
	actions := d.adminRows(`SELECT code,ex_date,type,cash_per_share,share_ratio FROM corporate_actions ORDER BY ex_date DESC LIMIT 20`)

	alerts := make([]map[string]any, 0, 5)
	if latestBar == "" {
		alerts = append(alerts, adminAlert("danger", "行情库为空", "请先在结算与同步页执行行情同步"))
	} else if latestDay != "" && latestBar < latestDay {
		alerts = append(alerts, adminAlert("danger", "K线落后交易日历", "最新交易日 "+latestDay+"，K线最新 "+latestBar))
	}
	if len(issues) > 0 {
		alerts = append(alerts, adminAlert("warn", "候选池K线覆盖不完整", fmt.Sprintf("%d 只标的缺少最新日线", len(issues))))
	}
	if len(alerts) == 0 {
		alerts = append(alerts, adminAlert("ok", "行情数据完整", "候选池与最新交易日覆盖正常"))
	}
	return map[string]any{
		"codes": codes, "bars": bars, "latest_bar_date": latestBar, "latest_trade_day": latestDay,
		"calendar_days": d.CountCalendar(), "actions": d.CountCorporateActions(),
		"sources": sources, "stocks": stocks, "issues": issues, "calendar": calendar,
		"corporate_actions": actions, "alerts": alerts,
	}
}

// AdminOpsTrading 返回交易裁判页所需的成交、挂单、资金流水与持仓。
func (d *DB) AdminOpsTrading(today string, now time.Time) map[string]any {
	cash := d.adminFloat(`SELECT COALESCE(SUM(cash),0) FROM accounts`)
	posValue := d.adminFloat(`SELECT COALESCE(SUM(market_value),0) FROM positions`)
	trades := d.adminRows(`SELECT t.id,t.user_id,COALESCE(u.username,'') AS username,COALESCE(u.nickname,'') AS nickname,
		t.code,t.name,t.side,t.shares,t.price,t.amount,t.commission,t.stamp_tax,t.reason,t.time
		FROM trades t LEFT JOIN users u ON u.id=t.user_id ORDER BY t.id DESC LIMIT 60`)
	orders := d.adminRows(`SELECT o.id,o.user_id,COALESCE(u.username,'') AS username,COALESCE(u.nickname,'') AS nickname,
		o.code,o.name,o.side,o.shares,o.limit_price,o.reason,o.status,o.created_at,o.filled_at
		FROM pending_orders o LEFT JOIN users u ON u.id=o.user_id ORDER BY o.id DESC LIMIT 40`)
	flows := d.adminRows(`SELECT f.id,f.user_id,COALESCE(u.username,'') AS username,f.type,f.amount,f.balance,f.reason,f.created_at
		FROM fund_flows f LEFT JOIN users u ON u.id=f.user_id ORDER BY f.id DESC LIMIT 40`)
	positions := d.adminRows(`SELECT p.user_id,COALESCE(u.username,'') AS username,p.code,p.name,p.shares,p.avg_cost,
		p.current_price,p.market_value,p.profit,p.profit_pct
		FROM positions p LEFT JOIN users u ON u.id=p.user_id ORDER BY p.market_value DESC LIMIT 40`)
	negativeCash := d.adminCount(`SELECT COUNT(1) FROM accounts WHERE cash < 0`)
	oldPending := d.adminCount(`SELECT COUNT(1) FROM pending_orders WHERE status='pending' AND created_at<?`, now.Add(-24*time.Hour).Format("2006-01-02 15:04:05"))
	alerts := make([]map[string]any, 0, 4)
	if negativeCash > 0 {
		alerts = append(alerts, adminAlert("danger", "负现金账户", fmt.Sprintf("%d 个账户需要核对", negativeCash)))
	}
	if oldPending > 0 {
		alerts = append(alerts, adminAlert("warn", "超时挂单", fmt.Sprintf("%d 笔挂单超过24小时未成交", oldPending)))
	}
	if len(alerts) == 0 {
		alerts = append(alerts, adminAlert("ok", "交易资金无明显异常", "现金、挂单与持仓未发现硬性异常"))
	}
	return map[string]any{
		"date": today, "cash": cash, "positions_value": posValue, "equity": cash + posValue,
		"today_trades":   d.adminCount(`SELECT COUNT(1) FROM trades WHERE substr(time,1,10)=?`, today),
		"pending_orders": d.adminCount(`SELECT COUNT(1) FROM pending_orders WHERE status='pending'`),
		"trades":         trades, "orders": orders, "flows": flows, "positions": positions, "alerts": alerts,
	}
}

// AdminOpsAI 返回 AI 决策裁判页所需的模式、运行锁、决策与调用轨迹。
func (d *DB) AdminOpsAI(today string) map[string]any {
	modeRows := d.adminRows(`SELECT COALESCE(l.mode,'manual') AS mode, COUNT(1) AS n
		FROM users u LEFT JOIN user_llm l ON l.user_id=u.id
		WHERE u.role='member' GROUP BY COALESCE(l.mode,'manual') ORDER BY n DESC`)
	runtime := d.adminRows(`SELECT u.id,u.username,u.nickname,COALESCE(l.mode,'manual') AS mode,
		COALESCE(l.enabled,0) AS enabled,CASE WHEN COALESCE(l.api_key_enc,'')<>'' THEN 1 ELSE 0 END AS has_key,
		COALESCE(l.provider,'') AS provider,COALESCE(l.model_deep,'') AS model_deep,
		COALESCE(r.status,'disarmed') AS status,COALESCE(r.paused_reason,'') AS paused_reason,
		r.last_run_at,r.next_run_at
		FROM users u LEFT JOIN user_llm l ON l.user_id=u.id LEFT JOIN auto_runtime r ON r.user_id=u.id
		WHERE u.role='member' ORDER BY u.id`)
	runs := d.adminRows(`SELECT r.id,r.user_id,COALESCE(u.username,'') AS username,r.trigger,r.status,r.market_state,
		r.summary,r.error,r.started_at,r.finished_at
		FROM auto_runs r LEFT JOIN users u ON u.id=r.user_id ORDER BY r.id DESC LIMIT 40`)
	decisions := d.adminRows(`SELECT d.id,d.user_id,COALESCE(u.username,'') AS username,d.date,d.code,d.name,d.action,
		d.shares,d.price,d.score,d.mode,d.executed,d.player_override,d.status,d.reason,d.created_at
		FROM decision_logs d LEFT JOIN users u ON u.id=d.user_id ORDER BY d.id DESC LIMIT 60`)
	traces := d.adminRows(`SELECT t.id,t.user_id,COALESCE(u.username,'') AS username,t.date,t.model,t.mode,t.rounds,
		t.prompt_chars,t.out_tokens,t.cost_usd,t.latency_ms,t.fallback,t.summary,t.created_at
		FROM ai_traces t LEFT JOIN users u ON u.id=t.user_id ORDER BY t.id DESC LIMIT 40`)
	alerts := make([]map[string]any, 0, 4)
	if paused := d.adminCount(`SELECT COUNT(1) FROM auto_runtime WHERE status='paused'`); paused > 0 {
		alerts = append(alerts, adminAlert("warn", "AI 自主任务暂停", fmt.Sprintf("%d 个账户处于 paused", paused)))
	}
	if fallback := d.adminCount(`SELECT COUNT(1) FROM ai_traces WHERE date=? AND fallback<>''`, today); fallback > 0 {
		alerts = append(alerts, adminAlert("warn", "LLM 降级", fmt.Sprintf("今日 %d 次调用发生降级", fallback)))
	}
	if len(alerts) == 0 {
		alerts = append(alerts, adminAlert("ok", "AI 运行平稳", "未发现暂停或降级异常"))
	}
	return map[string]any{
		"date": today, "mode_distribution": modeRows,
		"ai_enabled":      d.adminCount(`SELECT COUNT(1) FROM user_llm WHERE enabled=1 AND api_key_enc<>''`),
		"auto_running":    d.adminCount(`SELECT COUNT(1) FROM auto_runtime WHERE status IN ('armed','running')`),
		"auto_paused":     d.adminCount(`SELECT COUNT(1) FROM auto_runtime WHERE status='paused'`),
		"today_decisions": d.adminCount(`SELECT COUNT(1) FROM decision_logs WHERE date=?`, today),
		"today_fallbacks": d.adminCount(`SELECT COUNT(1) FROM ai_traces WHERE date=? AND fallback<>''`, today),
		"runtime":         runtime, "runs": runs, "decisions": decisions, "traces": traces, "alerts": alerts,
	}
}

// AdminOpsRankings 返回榜单裁判页所需的排名、异常与历史结算日。
func (d *DB) AdminOpsRankings() map[string]any {
	latest := d.adminString(`SELECT COALESCE(MAX(date),'') FROM daily_rankings`)
	rows := d.adminRows(`SELECT r.date,r.user_id,COALESCE(u.username,'') AS username,COALESCE(u.nickname,'') AS nickname,
		r.equity,r.prev_equity,r.net_flow,r.day_pnl,r.day_return,r.trades_count,r.rank,r.abnormal
		FROM daily_rankings r LEFT JOIN users u ON u.id=r.user_id
		WHERE r.date=? ORDER BY r.rank LIMIT 100`, latest)
	abnormal := d.adminRows(`SELECT r.date,r.user_id,COALESCE(u.username,'') AS username,u.nickname,r.rank,r.day_return,r.net_flow,r.abnormal
		FROM daily_rankings r LEFT JOIN users u ON u.id=r.user_id
		WHERE r.date=? AND r.abnormal=1 ORDER BY r.rank`, latest)
	dates := d.adminRows(`SELECT date,COUNT(1) AS participants,COALESCE(SUM(abnormal),0) AS abnormal
		FROM daily_rankings GROUP BY date ORDER BY date DESC LIMIT 12`)
	var participants, abnormalCount int
	var avg, best, worst float64
	_ = d.db.QueryRow(`SELECT COUNT(1),COALESCE(AVG(day_return),0),COALESCE(MAX(day_return),0),COALESCE(MIN(day_return),0),COALESCE(SUM(abnormal),0)
		FROM daily_rankings WHERE date=?`, latest).Scan(&participants, &avg, &best, &worst, &abnormalCount)
	topUser := ""
	if len(rows) > 0 {
		topUser = fmt.Sprint(rows[0]["username"])
	}
	return map[string]any{
		"latest_date": latest, "participants": participants, "avg_return": avg,
		"best_return": best, "worst_return": worst, "abnormal_count": abnormalCount,
		"top_user": topUser, "rows": rows, "abnormal": abnormal, "dates": dates,
	}
}

// AdminOpsAudit 返回可搜索、可分页的审计日志。
func (d *DB) AdminOpsAudit(query, action string, page, pageSize int) map[string]any {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	where := []string{"1=1"}
	args := make([]any, 0, 4)
	if q := strings.TrimSpace(query); q != "" {
		where = append(where, `("user" LIKE ? OR action LIKE ? OR detail LIKE ?)`)
		like := "%" + q + "%"
		args = append(args, like, like, like)
	}
	if a := strings.TrimSpace(action); a != "" {
		where = append(where, `action=?`)
		args = append(args, a)
	}
	clause := strings.Join(where, " AND ")
	var total int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM audit_logs WHERE `+clause, args...).Scan(&total)
	listArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	rows := d.adminRows(`SELECT id,user_id,"user",action,detail,created_at FROM audit_logs WHERE `+clause+` ORDER BY id DESC LIMIT ? OFFSET ?`, listArgs...)
	actions := d.adminRows(`SELECT action,COUNT(1) AS n FROM audit_logs GROUP BY action ORDER BY n DESC LIMIT 30`)
	return map[string]any{
		"rows": rows, "total": total, "page": page, "page_size": pageSize,
		"pages": (total + pageSize - 1) / pageSize, "actions": actions,
	}
}
