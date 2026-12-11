package store

import (
	"fmt"
	"strings"
)

// AdminPing 检查数据库连接是否仍可用。
func (d *DB) AdminPing() error {
	return d.db.Ping()
}

// AdminUserIDs 返回全部管理员 ID，用于统一失效管理端会话。
func (d *DB) AdminUserIDs() []int64 {
	rows, err := d.db.Query(`SELECT id FROM users WHERE role='admin' ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	ids := make([]int64, 0, 4)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// AdminSystemStats 汇总系统与配置页需要的业务规模、数据新鲜度和后台任务时间。
func (d *DB) AdminSystemStats() map[string]any {
	codes, bars := d.CountDailyBars()
	latestBar := d.adminString(`SELECT COALESCE(MAX(date),'') FROM daily_bars`)
	latestDay := d.adminString(`SELECT COALESCE(MAX(date),'') FROM trading_calendar WHERE is_open=1 AND date<=date('now','localtime')`)
	latestCalendar := d.adminString(`SELECT COALESCE(MAX(date),'') FROM trading_calendar`)
	lastSync := d.adminString(`SELECT COALESCE(MAX(finished_at),'') FROM admin_jobs WHERE type='market_sync' AND status='success'`)
	lastJob := d.adminString(`SELECT COALESCE(MAX(COALESCE(finished_at,started_at,created_at)),'') FROM admin_jobs`)
	configVersions := d.adminCount(`SELECT COUNT(1) FROM admin_config_versions`)
	configVersion := d.adminCount(`SELECT COALESCE(MAX(version),0) FROM admin_config_versions`)
	configVersionAt := d.adminString(`SELECT COALESCE(MAX(created_at),'') FROM admin_config_versions`)

	return map[string]any{
		"schema_version":       d.adminString(`SELECT value FROM meta WHERE key='schema_version'`),
		"members":              d.adminCount(`SELECT COUNT(1) FROM users WHERE role='member' AND status<>'deleted'`),
		"admins":               d.adminCount(`SELECT COUNT(1) FROM users WHERE role='admin'`),
		"disabled_users":       d.adminCount(`SELECT COUNT(1) FROM users WHERE status='disabled'`),
		"deleted_users":        d.CountDeletedMembers(),
		"stocks":               codes,
		"bars":                 bars,
		"latest_bar_date":      latestBar,
		"latest_trade_day":     latestDay,
		"latest_calendar_date": latestCalendar,
		"latest_rank_date":     d.adminString(`SELECT COALESCE(MAX(date),'') FROM daily_rankings`),
		"missing_bars":         d.adminCount(`SELECT COUNT(1) FROM stock_meta m WHERE NOT EXISTS(SELECT 1 FROM daily_bars b WHERE b.code=m.code)`),
		"pending_orders":       d.adminCount(`SELECT COUNT(1) FROM pending_orders WHERE status='pending'`),
		"negative_cash":        d.adminCount(`SELECT COUNT(1) FROM accounts WHERE cash < 0`),
		"today_trades":         d.adminCount(`SELECT COUNT(1) FROM trades WHERE substr(time,1,10)=date('now','localtime')`),
		"today_decisions":      d.adminCount(`SELECT COUNT(1) FROM decision_logs WHERE date=date('now','localtime')`),
		"open_alerts":          d.adminCount(`SELECT COUNT(1) FROM admin_alerts WHERE status='open'`),
		"last_sync_at":         lastSync,
		"last_job_at":          lastJob,
		"config_versions":      configVersions,
		"config_version":       configVersion,
		"config_version_at":    configVersionAt,
		"audit_logs":           d.adminCount(`SELECT COUNT(1) FROM audit_logs`),
		"system_logs":          d.adminCount(`SELECT COUNT(1) FROM system_logs`),
		"trades":               d.adminCount(`SELECT COUNT(1) FROM trades`),
		"decisions":            d.adminCount(`SELECT COUNT(1) FROM decision_logs`),
	}
}

// AdminDBDiagnostics 只做只读体检：完整性、外键、孤儿记录、页碎片和核心表行数。
// 不在请求路径执行 VACUUM，避免长时间写锁。
func (d *DB) AdminDBDiagnostics() map[string]any {
	out := map[string]any{}
	quick := ""
	if err := d.db.QueryRow(`PRAGMA quick_check`).Scan(&quick); err != nil {
		quick = "error: " + err.Error()
	}
	out["quick_check"] = quick
	out["integrity_ok"] = strings.EqualFold(strings.TrimSpace(quick), "ok")

	fkViolations := 0
	if rows, err := d.db.Query(`PRAGMA foreign_key_check`); err == nil {
		for rows.Next() {
			fkViolations++
		}
		_ = rows.Close()
	}
	out["foreign_key_violations"] = fkViolations

	orphans := map[string]int{
		"accounts_without_user":       d.adminCount(`SELECT COUNT(1) FROM accounts a LEFT JOIN users u ON u.id=a.user_id WHERE u.id IS NULL`),
		"positions_without_user":      d.adminCount(`SELECT COUNT(1) FROM positions p LEFT JOIN users u ON u.id=p.user_id WHERE u.id IS NULL`),
		"pending_orders_without_user": d.adminCount(`SELECT COUNT(1) FROM pending_orders o LEFT JOIN users u ON u.id=o.user_id WHERE u.id IS NULL`),
		"trades_without_user":         d.adminCount(`SELECT COUNT(1) FROM trades t LEFT JOIN users u ON u.id=t.user_id WHERE u.id IS NULL`),
		"decisions_without_user":      d.adminCount(`SELECT COUNT(1) FROM decision_logs x LEFT JOIN users u ON u.id=x.user_id WHERE u.id IS NULL`),
		"bars_without_stock_meta":     d.adminCount(`SELECT COUNT(1) FROM daily_bars b LEFT JOIN stock_meta m ON m.code=b.code WHERE m.code IS NULL`),
		"watchlist_without_user":      d.adminCount(`SELECT COUNT(1) FROM user_watchlist w LEFT JOIN users u ON u.id=w.user_id WHERE u.id IS NULL`),
		"fund_flows_without_account":  d.adminCount(`SELECT COUNT(1) FROM fund_flows f LEFT JOIN accounts a ON a.user_id=f.user_id WHERE a.user_id IS NULL`),
	}
	orphanTotal := 0
	for _, n := range orphans {
		orphanTotal += n
	}
	out["orphans"] = orphans
	out["orphan_total"] = orphanTotal
	out["orphan_accounts"] = d.adminRows(`SELECT a.user_id,a.cash
		FROM accounts a LEFT JOIN users u ON u.id=a.user_id
		WHERE u.id IS NULL ORDER BY a.user_id LIMIT 20`)

	pageCount := d.adminCount(`PRAGMA page_count`)
	pageSize := d.adminCount(`PRAGMA page_size`)
	freelist := d.adminCount(`PRAGMA freelist_count`)
	out["page_count"] = pageCount
	out["page_size"] = pageSize
	out["freelist_count"] = freelist
	fragmentation := 0.0
	if pageCount > 0 {
		fragmentation = float64(freelist) / float64(pageCount) * 100
	}
	out["fragmentation_pct"] = fragmentation

	tables := []string{
		"users", "accounts", "positions", "trades", "pending_orders", "decision_logs",
		"daily_bars", "stock_meta", "ai_advice", "audit_logs", "system_logs",
		"admin_alerts", "admin_jobs", "admin_config_versions", "notify_logs",
	}
	counts := make(map[string]int, len(tables))
	for _, t := range tables {
		counts[t] = d.adminCount(fmt.Sprintf(`SELECT COUNT(1) FROM "%s"`, t))
	}
	out["table_counts"] = counts
	out["schema_version"] = d.adminString(`SELECT value FROM meta WHERE key='schema_version'`)
	return out
}
