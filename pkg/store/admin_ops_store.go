package store

import (
	"encoding/json"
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
	todayEnd := nextDayKey(today)
	members := d.adminCount(`SELECT COUNT(1) FROM users WHERE role='member' AND status<>'deleted'`)
	active := d.adminCount(`SELECT COUNT(1) FROM users WHERE role='member' AND status<>'deleted' AND status='active'`)
	disabled := members - active
	cash := d.adminFloat(`SELECT COALESCE(SUM(a.cash),0) FROM accounts a JOIN users u ON u.id=a.user_id
		WHERE u.role='member' AND u.status<>'deleted'`)
	posValue := d.adminFloat(`SELECT COALESCE(SUM(p.market_value),0) FROM positions p JOIN users u ON u.id=p.user_id
		WHERE u.role='member' AND u.status<>'deleted'`)
	equity := cash + posValue
	todayTrades := d.adminCount(`SELECT COUNT(1) FROM trades t JOIN users u ON u.id=t.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND t.time>=? AND t.time<?`, today, todayEnd)
	todayDecisions := d.adminCount(`SELECT COUNT(1) FROM decisions x JOIN users u ON u.id=x.user_id
		WHERE x.kind='log' AND u.role='member' AND u.status<>'deleted' AND x.date=?`, today)
	pending := d.adminCount(`SELECT COUNT(1) FROM orders o JOIN users u ON u.id=o.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND o.status IN ('trigger_wait','submitted','partial')`)
	autoRunning := d.adminCount(`SELECT COUNT(1) FROM auto_state r JOIN users u ON u.id=r.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND r.status IN ('armed','running')`)
	autoPaused := d.adminCount(`SELECT COUNT(1) FROM auto_state r JOIN users u ON u.id=r.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND r.status='paused'`)
	errorLogs := d.adminCount(`SELECT COUNT(1) FROM events WHERE namespace='system' AND kind='system' AND level='error' AND created_at>=?`, now.Add(-24*time.Hour).Format("2006-01-02 15:04:05"))
	latestRank := d.adminString(`SELECT COALESCE(MAX(date),'') FROM ledger WHERE rank>0`)
	latestBar := d.adminString(`SELECT COALESCE(MAX(trade_date),'') FROM market_daily`)
	latestDay := d.adminString(`SELECT COALESCE(MAX(bucket_date),'') FROM app_state WHERE namespace='read.calendar' AND owner_id=0 AND flag=1 AND bucket_date<=?`, today)
	missingBars := d.adminCount(`SELECT COUNT(1) FROM stock_meta m WHERE NOT EXISTS(SELECT 1 FROM market_daily b WHERE b.code=m.code)`)
	negativeCash := d.adminCount(`SELECT COUNT(1) FROM accounts a JOIN users u ON u.id=a.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND a.cash < 0`)
	modeRows := d.adminRows(`SELECT COALESCE(l.mode,'advise') AS mode, COUNT(1) AS n
		FROM users u LEFT JOIN user_llm l ON l.user_id=u.id
		WHERE u.role='member' AND u.status<>'deleted' GROUP BY COALESCE(l.mode,'advise') ORDER BY n DESC`)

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
			alerts = append(alerts, adminAlert("warn", "今日榜单尚未结算", "已过 15:05，每日榜单尚无今日结算记录"))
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

// AdminOpsOverview 返回运营驾驶舱的聚合数据。所有查询只读，按调用方传入的
// 时间范围生成趋势；不在这里展开单用户明细，单用户由 user360 接口按需加载。
func (d *DB) AdminOpsOverview(rangeKey string, days int, today string, now time.Time) map[string]any {
	if rangeKey != "today" && rangeKey != "7d" && rangeKey != "30d" {
		rangeKey = "7d"
	}
	if days != 1 && days != 7 && days != 30 {
		days = 7
	}
	base, err := time.ParseInLocation("2006-01-02", today, now.Location())
	if err != nil {
		base = now
		today = now.Format("2006-01-02")
	}
	startTime := base.AddDate(0, 0, -(days - 1))
	start := startTime.Format("2006-01-02")
	activeStart := base.AddDate(0, 0, -6).Format("2006-01-02")
	active30Start := base.AddDate(0, 0, -29).Format("2006-01-02")
	todayEnd := nextDayKey(today)
	weekStart := base.AddDate(0, 0, -6).Format("2006-01-02")

	asInt := func(v any) int {
		switch x := v.(type) {
		case int:
			return x
		case int64:
			return int(x)
		case float64:
			return int(x)
		}
		return 0
	}
	asFloat := func(v any) float64 {
		switch x := v.(type) {
		case float64:
			return x
		case int64:
			return float64(x)
		case int:
			return float64(x)
		}
		return 0
	}

	// 会员与账户覆盖。账号状态不等于活跃，活跃单独按登录/成交/决策去重。
	members := d.adminCount(`SELECT COUNT(1) FROM users WHERE role='member' AND status<>'deleted'`)
	activeAccounts := d.adminCount(`SELECT COUNT(1) FROM users WHERE role='member' AND status<>'deleted' AND status='active'`)
	disabled := members - activeAccounts
	membersWithAccount := d.adminCount(`SELECT COUNT(DISTINCT a.user_id) FROM accounts a JOIN users u ON u.id=a.user_id WHERE u.role='member' AND u.status<>'deleted'`)
	zeroAssetMembers := d.adminCount(`SELECT COUNT(1) FROM users u LEFT JOIN accounts a ON a.user_id=u.id
		WHERE u.role='member' AND u.status<>'deleted' AND (a.user_id IS NULL OR (COALESCE(a.cash,0)<=0 AND NOT EXISTS(
			SELECT 1 FROM positions p WHERE p.user_id=u.id AND p.market_value>0)))`)
	cash := d.adminFloat(`SELECT COALESCE(SUM(a.cash),0) FROM accounts a JOIN users u ON u.id=a.user_id WHERE u.role='member' AND u.status<>'deleted'`)
	posValue := d.adminFloat(`SELECT COALESCE(SUM(p.market_value),0) FROM positions p JOIN users u ON u.id=p.user_id WHERE u.role='member' AND u.status<>'deleted'`)
	equity := cash + posValue
	negativeCash := d.adminCount(`SELECT COUNT(1) FROM accounts a JOIN users u ON u.id=a.user_id WHERE u.role='member' AND u.status<>'deleted' AND a.cash < 0`)

	// 今日核心指标。
	todayTrades := d.adminCount(`SELECT COUNT(1) FROM trades t JOIN users u ON u.id=t.user_id WHERE u.role='member' AND u.status<>'deleted' AND t.time>=? AND t.time<?`, today, todayEnd)
	todayAmount := d.adminFloat(`SELECT COALESCE(SUM(t.amount),0) FROM trades t JOIN users u ON u.id=t.user_id WHERE u.role='member' AND u.status<>'deleted' AND t.time>=? AND t.time<?`, today, todayEnd)
	todayDecisions := d.adminCount(`SELECT COUNT(1) FROM decisions x JOIN users u ON u.id=x.user_id WHERE x.kind='log' AND u.role='member' AND u.status<>'deleted' AND x.date=?`, today)
	todayExecuted := d.adminCount(`SELECT COUNT(1) FROM decisions x JOIN users u ON u.id=x.user_id WHERE x.kind='log' AND u.role='member' AND u.status<>'deleted' AND x.date=? AND x.executed=1`, today)
	loginToday := d.adminCount(`SELECT COUNT(DISTINCT e.user_id) FROM events e JOIN users u ON u.id=e.user_id WHERE e.namespace='system' AND e.kind='login' AND e.status='success' AND u.role='member' AND u.status<>'deleted' AND e.created_at>=? AND e.created_at<?`, today, todayEnd)
	pending := d.adminCount(`SELECT COUNT(1) FROM orders o JOIN users u ON u.id=o.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND o.status IN ('trigger_wait','submitted','partial')`)
	autoRunning := d.adminCount(`SELECT COUNT(1) FROM auto_state r JOIN users u ON u.id=r.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND r.status IN ('armed','running')`)
	autoPaused := d.adminCount(`SELECT COUNT(1) FROM auto_state r JOIN users u ON u.id=r.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND r.status='paused'`)
	openAlerts := d.adminCount(`SELECT COUNT(1) FROM events WHERE namespace='admin' AND kind='admin_alert' AND status='open'`)
	errorLogs := d.adminCount(`SELECT COUNT(1) FROM events WHERE namespace='system' AND kind='system' AND level='error' AND created_at>=?`, now.Add(-24*time.Hour).Format("2006-01-02 15:04:05"))
	jobFailed := d.adminCount(`SELECT COUNT(1) FROM events WHERE namespace='admin' AND kind='admin_job' AND status='failed' AND COALESCE(closed_at,updated_at,created_at)>=?`, now.Add(-24*time.Hour).Format("2006-01-02 15:04:05"))
	pendingOld := d.adminCount(`SELECT COUNT(1) FROM orders WHERE status IN ('trigger_wait','submitted','partial') AND created_at<?`, now.Add(-24*time.Hour).Format("2006-01-02 15:04:05"))

	// 范围活跃：登录、成交、决策任一发生即算活跃；同一用户去重。
	activeSQL := `SELECT COUNT(DISTINCT user_id) FROM (
		SELECT substr(time,1,10) AS d,user_id FROM trades WHERE time>=? AND time<?
		UNION ALL
		SELECT date AS d,user_id FROM decisions WHERE kind='log' AND date>=? AND date<=?
		UNION ALL
		SELECT substr(created_at,1,10) AS d,user_id FROM events WHERE namespace='system' AND kind='login' AND status='success' AND created_at>=? AND created_at<?
	) act WHERE user_id IN (SELECT id FROM users WHERE role='member' AND status<>'deleted')`
	activeToday := d.adminCount(activeSQL, today, todayEnd, today, today, today, todayEnd)
	rangeActive := d.adminCount(activeSQL, start, todayEnd, start, today, start, todayEnd)

	// 日趋势。资产类指标只对已有快照的日期返回值；无快照返回 null，由前端按已知点连线。
	// 成交/决策/登录等计数类指标缺失日期为真实 0，仍返回 0。
	equityRows := d.adminRows(`SELECT l.date AS date, COALESCE(SUM(l.total_assets),0) AS equity,
		COALESCE(SUM(l.cash),0) AS cash, COALESCE(SUM(l.total_assets-l.cash),0) AS positions_value,
		COUNT(DISTINCT l.user_id) AS snapshot_users
		FROM ledger l JOIN users u ON u.id=l.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND l.date>=? AND l.date<=? GROUP BY l.date`, start, today)
	tradeRows := d.adminRows(`SELECT substr(time,1,10) AS date, COUNT(1) AS trades, COALESCE(SUM(amount),0) AS amount
		FROM trades t JOIN users u ON u.id=t.user_id WHERE u.role='member' AND u.status<>'deleted'
		AND t.time>=? AND t.time<? GROUP BY substr(t.time,1,10)`, start, todayEnd)
	decisionRows := d.adminRows(`SELECT x.date AS date, COUNT(1) AS decisions,
		SUM(CASE WHEN x.executed=1 THEN 1 ELSE 0 END) AS executed
		FROM decisions x JOIN users u ON u.id=x.user_id WHERE x.kind='log' AND u.role='member' AND u.status<>'deleted'
		AND x.date>=? AND x.date<=? GROUP BY date`, start, today)
	loginRows := d.adminRows(`SELECT substr(e.created_at,1,10) AS date, COUNT(DISTINCT e.user_id) AS login_users
		FROM events e JOIN users u ON u.id=e.user_id WHERE e.namespace='system' AND e.kind='login' AND e.status='success' AND u.role='member' AND u.status<>'deleted'
		AND e.created_at>=? AND e.created_at<?
		GROUP BY substr(e.created_at,1,10)`, start, todayEnd)
	activeRows := d.adminRows(`SELECT d AS date, COUNT(DISTINCT user_id) AS daily_active FROM (
		SELECT substr(time,1,10) AS d,user_id FROM trades WHERE time>=? AND time<?
		UNION ALL
		SELECT date AS d,user_id FROM decisions WHERE kind='log' AND date>=? AND date<=?
		UNION ALL
		SELECT substr(created_at,1,10) AS d,user_id FROM events WHERE namespace='system' AND kind='login' AND status='success'
			AND created_at>=? AND created_at<?
	) act WHERE user_id IN (SELECT id FROM users WHERE role='member' AND status<>'deleted') GROUP BY d`, start, todayEnd, start, today, start, todayEnd)

	equityMap := make(map[string]map[string]any, len(equityRows))
	for _, r := range equityRows {
		equityMap[fmt.Sprint(r["date"])] = r
	}
	tradeMap := make(map[string]map[string]any, len(tradeRows))
	for _, r := range tradeRows {
		tradeMap[fmt.Sprint(r["date"])] = r
	}
	decisionMap := make(map[string]map[string]any, len(decisionRows))
	for _, r := range decisionRows {
		decisionMap[fmt.Sprint(r["date"])] = r
	}
	loginMap := make(map[string]map[string]any, len(loginRows))
	for _, r := range loginRows {
		loginMap[fmt.Sprint(r["date"])] = r
	}
	activeMap := make(map[string]map[string]any, len(activeRows))
	for _, r := range activeRows {
		activeMap[fmt.Sprint(r["date"])] = r
	}
	trends := make([]map[string]any, 0, days)
	for i := 0; i < days; i++ {
		date := startTime.AddDate(0, 0, i).Format("2006-01-02")
		e := equityMap[date]
		t := tradeMap[date]
		x := decisionMap[date]
		l := loginMap[date]
		a := activeMap[date]
		var equity, cash, positionsValue any
		if e != nil {
			equity = asFloat(e["equity"])
			cash = asFloat(e["cash"])
			positionsValue = asFloat(e["positions_value"])
		}
		trends = append(trends, map[string]any{
			"date":            date,
			"equity":          equity,
			"cash":            cash,
			"positions_value": positionsValue,
			"snapshot_users":  asInt(e["snapshot_users"]),
			"trades":          asInt(t["trades"]),
			"trade_amount":    asFloat(t["amount"]),
			"decisions":       asInt(x["decisions"]),
			"executed":        asInt(x["executed"]),
			"login_users":     asInt(l["login_users"]),
			"daily_active":    asInt(a["daily_active"]),
		})
	}

	// 数据新鲜度。
	latestRank := d.adminString(`SELECT COALESCE(MAX(date),'') FROM ledger WHERE rank>0`)
	latestBar := d.adminString(`SELECT COALESCE(MAX(trade_date),'') FROM market_daily`)
	latestDay := d.adminString(`SELECT COALESCE(MAX(bucket_date),'') FROM app_state WHERE namespace='read.calendar' AND owner_id=0 AND flag=1 AND bucket_date<=?`, today)
	missingBars := d.adminCount(`SELECT COUNT(1) FROM stock_meta m WHERE NOT EXISTS(SELECT 1 FROM market_daily b WHERE b.code=m.code)`)
	snapshotToday := d.adminCount(`SELECT COUNT(DISTINCT l.user_id) FROM ledger l JOIN users u ON u.id=l.user_id WHERE u.role='member' AND u.status<>'deleted' AND l.date=?`, today)
	snapshotPct := 0.0
	if members > 0 {
		snapshotPct = float64(snapshotToday) / float64(members) * 100
	}
	sourceTotal := d.adminCount(`SELECT COUNT(1) FROM data_sources WHERE category IN ('market','news','search') AND status='active'`)
	sourceHealthy := d.adminCount(`SELECT COUNT(1) FROM data_sources WHERE category IN ('market','news','search') AND status='active' AND health='ok'`)
	sourceFailed := d.adminCount(`SELECT COUNT(1) FROM data_sources WHERE category IN ('market','news','search') AND status='active' AND health IN ('fail','failed','error')`)

	// 分布与用户结构。
	modeRows := d.adminRows(`SELECT COALESCE(l.mode,'advise') AS key, COUNT(1) AS n
		FROM users u LEFT JOIN user_llm l ON l.user_id=u.id
		WHERE u.role='member' AND u.status<>'deleted' GROUP BY COALESCE(l.mode,'advise') ORDER BY n DESC`)
	riskRows := d.adminRows(`SELECT COALESCE(NULLIF(risk_level,''),'balanced') AS key, COUNT(1) AS n
		FROM users WHERE role='member' AND status<>'deleted' GROUP BY COALESCE(NULLIF(risk_level,''),'balanced') ORDER BY n DESC`)
	activityRows := d.adminRows(`SELECT CASE
		WHEN last_login_at IS NULL OR last_login_at='' THEN 'never'
		WHEN last_login_at>=? THEN 'active_7d'
		WHEN last_login_at>=? THEN 'active_30d'
		ELSE 'dormant_30d' END AS key, COUNT(1) AS n
		FROM users WHERE role='member' AND status<>'deleted' GROUP BY key ORDER BY n DESC`, activeStart, active30Start)

	// 7×24 活跃热力：登录、成交、决策三类事件合并，按周一为第一行。
	// 时间解析放在 Go 中完成，兼容 SQLite 与 MySQL。
	heatSince := active30Start
	heatTimes := []string{}
	if lr, err := d.db.Query(`SELECT e.created_at FROM events e JOIN users u ON u.id=e.user_id
		WHERE e.namespace='system' AND e.kind='login' AND e.status='success' AND u.role='member' AND u.status<>'deleted' AND e.created_at>=?`, heatSince); err == nil {
		for lr.Next() {
			var ts string
			if lr.Scan(&ts) == nil && len(ts) >= 19 {
				heatTimes = append(heatTimes, ts[:19])
			}
		}
		_ = lr.Close()
	}
	if tr, err := d.db.Query(`SELECT t.time FROM trades t JOIN users u ON u.id=t.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND t.time>=?`, heatSince); err == nil {
		for tr.Next() {
			var ts string
			if tr.Scan(&ts) == nil && len(ts) >= 19 {
				heatTimes = append(heatTimes, ts[:19])
			}
		}
		_ = tr.Close()
	}
	if xr, err := d.db.Query(`SELECT x.created_at FROM decisions x JOIN users u ON u.id=x.user_id
		WHERE x.kind='log' AND u.role='member' AND u.status<>'deleted' AND x.created_at>=?`, heatSince); err == nil {
		for xr.Next() {
			var ts string
			if xr.Scan(&ts) == nil && len(ts) >= 19 {
				heatTimes = append(heatTimes, ts[:19])
			}
		}
		_ = xr.Close()
	}
	heatRows := make([]map[string]any, 0, 168)
	heatCounts := map[string]int{}
	for _, ts := range heatTimes {
		tm, err := time.ParseInLocation("2006-01-02 15:04:05", ts, now.Location())
		if err != nil {
			tm, err = time.ParseInLocation("2006-01-02T15:04:05", ts, now.Location())
			if err != nil {
				continue
			}
		}
		key := fmt.Sprintf("%d-%d", int(tm.Weekday()), tm.Hour())
		heatCounts[key]++
		if heatCounts[key] == 1 {
			heatRows = append(heatRows, map[string]any{})
		}
	}
	heatMap := heatCounts
	_ = heatRows
	heatCells := make([]map[string]any, 0, 168)
	heatMax, heatTotal := 0, 0
	for day := 0; day < 7; day++ {
		for hour := 0; hour < 24; hour++ {
			w := (day + 1) % 7
			n := heatMap[fmt.Sprintf("%d-%d", w, hour)]
			if n > heatMax {
				heatMax = n
			}
			heatTotal += n
			heatCells = append(heatCells, map[string]any{"day": day, "hour": hour, "n": n})
		}
	}

	// 排行：资产 Top 5，以及有 7 日账本数据的用户按盈亏升序取 Bottom 5。
	topEquity := d.adminRows(`SELECT u.id,u.username,u.nickname,
		COALESCE(a.cash,0)+COALESCE(pv.market_value,0) AS equity,
		COALESCE(lp.week_profit,0) AS week_profit
		FROM users u LEFT JOIN accounts a ON a.user_id=u.id
		LEFT JOIN (SELECT user_id,SUM(market_value) AS market_value FROM positions GROUP BY user_id) pv ON pv.user_id=u.id
		LEFT JOIN (SELECT user_id,SUM(day_profit) AS week_profit FROM ledger
			WHERE date>=? GROUP BY user_id) lp ON lp.user_id=u.id
		WHERE u.role='member' AND u.status<>'deleted' ORDER BY equity DESC,u.id LIMIT 5`, weekStart)
	bottomProfit := d.adminRows(`SELECT u.id,u.username,u.nickname,
		COALESCE(a.cash,0)+COALESCE(pv.market_value,0) AS equity,
		lp.week_profit AS week_profit
		FROM users u LEFT JOIN accounts a ON a.user_id=u.id
		LEFT JOIN (SELECT user_id,SUM(market_value) AS market_value FROM positions GROUP BY user_id) pv ON pv.user_id=u.id
		LEFT JOIN (SELECT user_id,SUM(day_profit) AS week_profit FROM ledger
			WHERE date>=? GROUP BY user_id) lp ON lp.user_id=u.id
		WHERE u.role='member' AND u.status<>'deleted' AND lp.week_profit IS NOT NULL ORDER BY lp.week_profit ASC,u.id LIMIT 5`, weekStart)
	equityBands := d.adminRows(`SELECT CASE
		WHEN COALESCE(a.cash,0)+COALESCE(p.market_value,0)<=0 THEN 'zero'
		WHEN COALESCE(a.cash,0)+COALESCE(p.market_value,0)<100000 THEN 'under_10w'
		WHEN COALESCE(a.cash,0)+COALESCE(p.market_value,0)<300000 THEN '10w_30w'
		WHEN COALESCE(a.cash,0)+COALESCE(p.market_value,0)<600000 THEN '30w_60w'
		ELSE 'over_60w' END AS key, COUNT(1) AS n
		FROM users u LEFT JOIN accounts a ON a.user_id=u.id
		LEFT JOIN (SELECT user_id,SUM(market_value) AS market_value FROM positions GROUP BY user_id) p ON p.user_id=u.id
		WHERE u.role='member' AND u.status<>'deleted' GROUP BY key ORDER BY n DESC`)

	// 异常队列。相同类别只产生一条，前端按 category 去重。
	exceptions := make([]map[string]any, 0, 10)
	addException := func(level, category, title, detail, target string) {
		exceptions = append(exceptions, map[string]any{
			"level": level, "category": category, "title": title,
			"detail": detail, "target": target,
		})
	}
	if latestBar == "" {
		addException("danger", "market", "行情库为空", "daily_bars 尚无日线数据，请先执行行情同步", "market")
	} else if latestDay != "" && latestBar < latestDay {
		addException("danger", "market", "日线未覆盖最新交易日", fmt.Sprintf("最新交易日 %s，K线最新 %s", latestDay, latestBar), "market")
	}
	if missingBars > 0 {
		addException("warn", "market_coverage", "行情覆盖不完整", fmt.Sprintf("%d 只股票缺少日线", missingBars), "market")
	}
	if negativeCash > 0 {
		addException("danger", "fund", "存在负现金账户", fmt.Sprintf("%d 个会员账户 cash < 0，请核对结算", negativeCash), "trading")
	}
	if zeroAssetMembers > 0 {
		addException("warn", "account_coverage", "存在未初始化账户", fmt.Sprintf("%d 个会员无账户或资产为 0", zeroAssetMembers), "users")
	}
	if sourceFailed > 0 {
		addException("warn", "source", "数据来源异常", fmt.Sprintf("%d 个数据来源处于失败状态", sourceFailed), "sources")
	} else if sourceTotal > 0 && sourceHealthy < sourceTotal {
		addException("warn", "source_health", "数据来源健康覆盖不足", fmt.Sprintf("%d / %d 个启用来源健康", sourceHealthy, sourceTotal), "sources")
	}
	if pendingOld > 0 {
		addException("warn", "orders", "存在超时挂单", fmt.Sprintf("%d 笔挂单超过 24 小时未成交", pendingOld), "trading")
	}
	if autoPaused > 0 {
		addException("warn", "ai_runtime", "AI 自主任务暂停", fmt.Sprintf("%d 个账户处于 paused", autoPaused), "ai")
	}
	if errorLogs > 0 {
		addException("warn", "runtime", "近 24 小时运行错误", fmt.Sprintf("%d 条 error 级系统日志", errorLogs), "audit")
	}
	if jobFailed > 0 {
		addException("warn", "jobs", "近 24 小时任务失败", fmt.Sprintf("%d 个后台任务执行失败", jobFailed), "operations")
	}
	if now.Hour() > 15 || (now.Hour() == 15 && now.Minute() >= 5) {
		if latestRank != today {
			addException("warn", "rank_settlement", "今日榜单尚未结算", "已过 15:05，每日榜单尚无今日结算记录", "rankings")
		}
		if members > 0 && snapshotToday < members {
			addException("warn", "snapshot_coverage", "当日资产快照覆盖不足", fmt.Sprintf("%d / %d 个会员有当日快照", snapshotToday, members), "users")
		}
	}
	if openAlerts > 0 {
		addException("warn", "alerts", "存在未关闭告警", fmt.Sprintf("%d 条告警待处置", openAlerts), "alerts")
	}
	if len(exceptions) == 0 {
		addException("ok", "system", "运行正常", "未发现数据、资金、AI 或告警异常", "system")
	}

	recentAudit := d.adminRows(`SELECT id,user_id,user,action,detail,created_at
		FROM audit_logs ORDER BY id DESC LIMIT 8`)

	rate := any(nil)
	if todayDecisions > 0 {
		rate = float64(todayExecuted) / float64(todayDecisions) * 100
	}

	return map[string]any{
		"ok":   true,
		"date": today, "range": rangeKey, "range_days": days,
		"as_of": now.Format(time.RFC3339),
		"kpis": map[string]any{
			"members": members, "active_accounts": activeAccounts, "disabled": disabled,
			"daily_active": activeToday, "range_active": rangeActive, "login_users_today": loginToday,
			"equity": equity, "cash": cash, "positions_value": posValue,
			"today_trades": todayTrades, "today_trade_amount": todayAmount,
			"today_decisions": todayDecisions, "today_executed": todayExecuted, "execution_rate": rate,
			"pending_orders": pending, "auto_running": autoRunning, "auto_paused": autoPaused,
			"open_alerts": openAlerts, "error_logs_24h": errorLogs,
		},
		"trends": trends,
		"funnel": map[string]any{
			"decisions": todayDecisions, "executed": todayExecuted, "execution_rate": rate, "trades": todayTrades, "trade_amount": todayAmount,
		},
		"distributions": map[string]any{
			"mode": modeRows, "risk": riskRows, "activity": activityRows, "equity_bands": equityBands,
		},
		"heatmap": map[string]any{
			"days": []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"},
			"hours": func() []int {
				hs := make([]int, 0, 24)
				for h := 0; h < 24; h++ {
					hs = append(hs, h)
				}
				return hs
			}(),
			"cells": heatCells, "max": heatMax, "total": heatTotal, "range_days": 30,
		},
		"rankings": map[string]any{
			"top_equity": topEquity, "bottom_profit": bottomProfit,
		},
		"freshness": map[string]any{
			"latest_bar_date": latestBar, "latest_trade_day": latestDay, "latest_rank_date": latestRank,
			"missing_bars": missingBars, "source_total": sourceTotal, "source_healthy": sourceHealthy,
			"source_failed": sourceFailed, "snapshot_users_today": snapshotToday,
			"job_failed_24h":        jobFailed,
			"snapshot_coverage_pct": snapshotPct, "members_with_account": membersWithAccount,
			"zero_asset_members": zeroAssetMembers, "pending_orders": pending,
		},
		"exceptions":   exceptions,
		"recent_audit": recentAudit,
	}
}

// AdminOpsMarket 返回行情数据裁判页所需的数据新鲜度、候选池与公司行为。
func (d *DB) AdminOpsMarket() map[string]any {
	codes, bars := d.CountDailyBars()
	latestBar := d.adminString(`SELECT COALESCE(MAX(trade_date),'') FROM market_daily`)
	latestDay := d.adminString(`SELECT COALESCE(MAX(bucket_date),'') FROM app_state WHERE namespace='read.calendar' AND owner_id=0 AND flag=1 AND bucket_date<=?`, time.Now().Format("2006-01-02"))
	sources := d.adminRows(`SELECT source, COUNT(1) AS bars, COUNT(DISTINCT code) AS codes,
		MIN(trade_date) AS first_date, MAX(trade_date) AS last_date
		FROM market_daily GROUP BY source ORDER BY bars DESC`)
	stocks := d.adminRows(`SELECT m.code,m.name,m.board,m.limit_pct,m.is_st,m.status,
		COALESCE((SELECT COUNT(1) FROM market_daily b WHERE b.code=m.code),0) AS bars,
		COALESCE((SELECT MAX(b.trade_date) FROM market_daily b WHERE b.code=m.code),'') AS latest_date
		FROM stock_meta m ORDER BY m.code`)
	issues := d.adminRows(`SELECT m.code,m.name,COALESCE(COUNT(b.code),0) AS bars,COALESCE(MAX(b.trade_date),'') AS latest_date
		FROM stock_meta m LEFT JOIN market_daily b ON b.code=m.code
		GROUP BY m.code,m.name
		HAVING COUNT(b.code)=0 OR COALESCE(MAX(b.trade_date),'') <> ?
		ORDER BY bars ASC, m.code`, latestBar)
	calendar := d.adminRows(`SELECT bucket_date AS date,flag AS is_open,COALESCE(data_json,'{}') AS note FROM app_state WHERE namespace='read.calendar' AND owner_id=0 ORDER BY bucket_date DESC LIMIT 20`)
	for _, row := range calendar {
		if raw, ok := row["note"].(string); ok {
			var m struct {
				Note string `json:"note"`
			}
			if json.Unmarshal([]byte(raw), &m) == nil {
				row["note"] = m.Note
			}
		}
	}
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
	snapLatest := d.adminString(`SELECT COALESCE(MAX(trade_date),'') FROM market_daily WHERE (prev_close<>0 OR total_cap<>0 OR float_cap<>0 OR turnover<>0 OR pe<>0 OR industry<>'')`)
	snapDays := d.adminCount(`SELECT COUNT(DISTINCT trade_date) FROM market_daily WHERE (prev_close<>0 OR total_cap<>0 OR float_cap<>0 OR turnover<>0 OR pe<>0 OR industry<>'')`)
	auditCodes := 0
	auditRows := 0
	if snapLatest != "" {
		snapRows := d.adminCount(`SELECT COUNT(1) FROM market_daily WHERE trade_date=? AND (prev_close<>0 OR total_cap<>0 OR float_cap<>0 OR turnover<>0 OR pe<>0 OR industry<>'')`, snapLatest)
		auditRows, auditCodes, _ = d.SourceAuditSummary(snapLatest)
		if snapLatest < latestDay {
			alerts = append(alerts, adminAlert("warn", "收盘快照落后", "快照最新 "+snapLatest+"，交易日历 "+latestDay))
		} else if snapRows < 4000 {
			alerts = append(alerts, adminAlert("warn", "收盘快照不完整", fmt.Sprintf("%s 仅 %d 只", snapLatest, snapRows)))
		}
		if auditCodes > 0 {
			alerts = append(alerts, adminAlert("warn", "跨源对账存在偏差", fmt.Sprintf("%s 有 %d 只收盘价偏离 Tushare 超 0.5%%", snapLatest, auditCodes)))
		}
	} else {
		alerts = append(alerts, adminAlert("warn", "收盘快照为空", "尚未生成 market_snapshots，等待 15:30 定时任务或手动触发"))
	}
	if len(alerts) == 0 {
		alerts = append(alerts, adminAlert("ok", "行情数据完整", "候选池与最新交易日覆盖正常"))
	}
	return map[string]any{
		"codes": codes, "bars": bars, "latest_bar_date": latestBar, "latest_trade_day": latestDay,
		"calendar_days": d.CountCalendar(), "actions": d.CountCorporateActions(),
		"sources": sources, "stocks": stocks, "issues": issues, "calendar": calendar,
		"corporate_actions": actions, "alerts": alerts,
		"snapshot_days": snapDays, "snapshot_latest": snapLatest,
		"audit_codes": auditCodes, "audit_rows": auditRows,
	}
}

// AdminOpsTrading 返回交易裁判页所需的成交、挂单、资金流水与持仓。
func (d *DB) AdminOpsTrading(today string, now time.Time) map[string]any {
	todayEnd := nextDayKey(today)
	cash := d.adminFloat(`SELECT COALESCE(SUM(a.cash),0) FROM accounts a JOIN users u ON u.id=a.user_id
		WHERE u.role='member' AND u.status<>'deleted'`)
	posValue := d.adminFloat(`SELECT COALESCE(SUM(p.market_value),0) FROM positions p JOIN users u ON u.id=p.user_id
		WHERE u.role='member' AND u.status<>'deleted'`)
	trades := d.adminRows(`SELECT t.id,t.user_id,COALESCE(u.username,'') AS username,COALESCE(u.nickname,'') AS nickname,
		t.code,t.name,t.side,t.shares,t.price,t.amount,t.commission,t.stamp_tax,t.reason,t.time
		FROM trades t JOIN users u ON u.id=t.user_id WHERE u.role='member' AND u.status<>'deleted' ORDER BY t.id DESC LIMIT 60`)
	orders := d.adminRows(`SELECT o.id,o.user_id,COALESCE(u.username,'') AS username,COALESCE(u.nickname,'') AS nickname,
		o.code,o.name,o.side,o.order_type,o.trigger_type,o.trigger_price,o.action,o.shares,COALESCE(o.filled_shares,0) AS filled_shares,
		COALESCE(o.avg_fill_price,0) AS avg_fill_price,o.limit_price,o.reason,o.status,o.actor AS source,
		o.created_at,o.updated_at AS filled_at
		FROM orders o JOIN users u ON u.id=o.user_id WHERE u.role='member' AND u.status<>'deleted' ORDER BY o.id DESC LIMIT 40`)
	flows := d.adminRows(`SELECT f.id,f.user_id,COALESCE(u.username,'') AS username,f.type,f.amount,f.balance_after AS balance,f.reason,f.created_at
		FROM cash_ledger f JOIN users u ON u.id=f.user_id WHERE f.ref_type='fund' AND u.role='member' AND u.status<>'deleted' ORDER BY f.id DESC LIMIT 40`)
	positions := d.adminRows(`SELECT p.user_id,COALESCE(u.username,'') AS username,p.code,p.name,p.shares,p.avg_cost,
		p.current_price,p.market_value,p.profit,p.profit_pct
		FROM positions p JOIN users u ON u.id=p.user_id WHERE u.role='member' AND u.status<>'deleted'
		ORDER BY p.market_value DESC LIMIT 40`)
	negativeCash := d.adminCount(`SELECT COUNT(1) FROM accounts a JOIN users u ON u.id=a.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND a.cash < 0`)
	oldPending := d.adminCount(`SELECT COUNT(1) FROM orders o JOIN users u ON u.id=o.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND o.status IN ('trigger_wait','new','submitted','partial') AND o.created_at<?`, now.Add(-24*time.Hour).Format(time.RFC3339))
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
		"today_trades": d.adminCount(`SELECT COUNT(1) FROM trades t JOIN users u ON u.id=t.user_id
			WHERE u.role='member' AND u.status<>'deleted' AND t.time>=? AND t.time<?`, today, todayEnd),
		"pending_orders": d.adminCount(`SELECT COUNT(1) FROM orders o JOIN users u ON u.id=o.user_id
			WHERE u.role='member' AND u.status<>'deleted' AND o.status IN ('trigger_wait','new','submitted','partial')`),
		"trades": trades, "orders": orders, "flows": flows, "positions": positions, "alerts": alerts,
	}
}

// AdminOpsAI 返回 AI 决策裁判页所需的模式、运行锁、决策与调用轨迹。
func (d *DB) AdminOpsAI(today string) map[string]any {
	modeRows := d.adminRows(`SELECT COALESCE(l.mode,'advise') AS mode, COUNT(1) AS n
		FROM users u LEFT JOIN user_llm l ON l.user_id=u.id
		WHERE u.role='member' AND u.status<>'deleted' GROUP BY COALESCE(l.mode,'advise') ORDER BY n DESC`)
	runtime := d.adminRows(`SELECT u.id,u.username,u.nickname,COALESCE(l.mode,'advise') AS mode,
		COALESCE(l.enabled,0) AS enabled,CASE WHEN COALESCE(l.api_key_enc,'')<>'' THEN 1 ELSE 0 END AS has_key,
		COALESCE(l.provider,'') AS provider,COALESCE(l.model_deep,'') AS model_deep,
		COALESCE(r.status,'disarmed') AS status,COALESCE(r.paused_reason,'') AS paused_reason,
		r.last_run_at,r.next_run_at
		FROM users u LEFT JOIN user_llm l ON l.user_id=u.id LEFT JOIN auto_state r ON r.user_id=u.id
		WHERE u.role='member' AND u.status<>'deleted' ORDER BY u.id`)
	runs := d.adminRows(`SELECT r.id,r.user_id,COALESCE(u.username,'') AS username,r.trigger,r.status,r.market_state,
		r.summary,r.error,r.started_at,r.finished_at
		FROM auto_runs r JOIN users u ON u.id=r.user_id WHERE r.record_kind='run' AND u.role='member' AND u.status<>'deleted' ORDER BY r.id DESC LIMIT 40`)
	decisions := d.adminRows(`SELECT d.id,d.user_id,COALESCE(u.username,'') AS username,d.date,d.code,d.name,d.action,
		d.shares,d.price,d.score,d.mode,d.executed,d.player_override,d.status,d.reason,d.created_at
		FROM decisions d JOIN users u ON u.id=d.user_id WHERE d.kind='log' AND u.role='member' AND u.status<>'deleted' ORDER BY d.id DESC LIMIT 60`)
	traces := d.adminRows(`SELECT t.id,t.user_id,COALESCE(u.username,'') AS username,t.date,t.model,t.mode,t.rounds,
		t.prompt_chars,t.out_tokens,t.cost_usd,t.latency_ms,t.fallback,t.summary,t.created_at
		FROM ai_runs t JOIN users u ON u.id=t.user_id WHERE t.record_type='trace' AND u.role='member' AND u.status<>'deleted' ORDER BY t.id DESC LIMIT 40`)
	alerts := make([]map[string]any, 0, 4)
	if paused := d.adminCount(`SELECT COUNT(1) FROM auto_state r JOIN users u ON u.id=r.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND r.status='paused'`); paused > 0 {
		alerts = append(alerts, adminAlert("warn", "AI 自主任务暂停", fmt.Sprintf("%d 个账户处于 paused", paused)))
	}
	if fallback := d.adminCount(`SELECT COUNT(1) FROM ai_runs t JOIN users u ON u.id=t.user_id
		WHERE t.record_type='trace' AND u.role='member' AND u.status<>'deleted' AND t.date=? AND t.fallback<>''`, today); fallback > 0 {
		alerts = append(alerts, adminAlert("warn", "LLM 降级", fmt.Sprintf("今日 %d 次调用发生降级", fallback)))
	}
	if len(alerts) == 0 {
		alerts = append(alerts, adminAlert("ok", "AI 运行平稳", "未发现暂停或降级异常"))
	}
	return map[string]any{
		"date": today, "mode_distribution": modeRows,
		"ai_enabled":      d.adminCount(`SELECT COUNT(1) FROM user_llm l JOIN users u ON u.id=l.user_id WHERE u.role='member' AND u.status<>'deleted' AND l.enabled=1 AND l.api_key_enc<>''`),
		"auto_running":    d.adminCount(`SELECT COUNT(1) FROM auto_state r JOIN users u ON u.id=r.user_id WHERE u.role='member' AND u.status<>'deleted' AND r.status IN ('armed','running')`),
		"auto_paused":     d.adminCount(`SELECT COUNT(1) FROM auto_state r JOIN users u ON u.id=r.user_id WHERE u.role='member' AND u.status<>'deleted' AND r.status='paused'`),
		"today_decisions": d.adminCount(`SELECT COUNT(1) FROM decisions x JOIN users u ON u.id=x.user_id WHERE x.kind='log' AND u.role='member' AND u.status<>'deleted' AND x.date=?`, today),
		"today_fallbacks": d.adminCount(`SELECT COUNT(1) FROM ai_runs t JOIN users u ON u.id=t.user_id WHERE t.record_type='trace' AND u.role='member' AND u.status<>'deleted' AND t.date=? AND t.fallback<>''`, today),
		"runtime":         runtime, "runs": runs, "decisions": decisions, "traces": traces, "alerts": alerts,
	}
}

// AdminOpsRankings 返回榜单裁判页所需的排名、异常与历史结算日。
func (d *DB) AdminOpsRankings() map[string]any {
	latest := d.adminString(`SELECT COALESCE(MAX(date),'') FROM ledger WHERE rank>0`)
	rows := d.adminRows(`SELECT l.date,l.user_id,COALESCE(u.username,'') AS username,COALESCE(u.nickname,'') AS nickname,
		COALESCE(u.status,'') AS status,l.total_assets AS equity,l.prev_equity,l.net_flow,l.rank_day_pnl AS day_pnl,l.day_return,l.trades_count,l.rank,l.abnormal
		FROM ledger l LEFT JOIN users u ON u.id=l.user_id
		WHERE l.date=? AND l.rank>0 ORDER BY l.rank LIMIT 100`, latest)
	abnormal := d.adminRows(`SELECT l.date,l.user_id,COALESCE(u.username,'') AS username,u.nickname,COALESCE(u.status,'') AS status,l.rank,l.day_return,l.net_flow,l.abnormal
		FROM ledger l LEFT JOIN users u ON u.id=l.user_id
		WHERE l.date=? AND l.rank>0 AND l.abnormal=1 ORDER BY l.rank`, latest)
	dates := d.adminRows(`SELECT date,COUNT(1) AS participants,COALESCE(SUM(abnormal),0) AS abnormal
		FROM ledger WHERE rank>0 GROUP BY date ORDER BY date DESC LIMIT 12`)
	var participants, abnormalCount int
	var avg, best, worst float64
	_ = d.db.QueryRow(`SELECT COUNT(1),COALESCE(AVG(day_return),0),COALESCE(MAX(day_return),0),COALESCE(MIN(day_return),0),COALESCE(SUM(abnormal),0)
		FROM ledger WHERE date=? AND rank>0`, latest).Scan(&participants, &avg, &best, &worst, &abnormalCount)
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
