package store

import (
	"fmt"
	"strings"
	"time"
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
	today := time.Now().Format("2006-01-02")
	todayEnd := nextDayKey(today)
	codes, bars := d.CountDailyBars()
	latestBar := d.adminString(`SELECT COALESCE(MAX(trade_date),'') FROM market_daily`)
	latestDay := d.adminString(`SELECT COALESCE(MAX(bucket_date),'') FROM app_state WHERE namespace='read.calendar' AND owner_id=0 AND flag=1 AND bucket_date<=?`, today)
	latestCalendar := d.adminString(`SELECT COALESCE(MAX(bucket_date),'') FROM app_state WHERE namespace='read.calendar' AND owner_id=0`)
	lastSync := d.adminString(`SELECT COALESCE(MAX(COALESCE(closed_at,updated_at,created_at)),'') FROM events WHERE namespace='admin' AND kind='admin_job' AND category='market_sync' AND status='success'`)
	lastJob := d.adminString(`SELECT COALESCE(MAX(COALESCE(closed_at,updated_at,created_at)),'') FROM events WHERE namespace='admin' AND kind='admin_job'`)
	configVersions := d.adminCount(`SELECT COUNT(1) FROM events WHERE namespace='system' AND kind='config_version'`)
	configVersion := d.adminCount(`SELECT COALESCE(MAX(ref_id),0) FROM events WHERE namespace='system' AND kind='config_version'`)
	configVersionAt := d.adminString(`SELECT COALESCE(MAX(created_at),'') FROM events WHERE namespace='system' AND kind='config_version'`)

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
		"latest_rank_date":     d.adminString(`SELECT COALESCE(MAX(date),'') FROM ledger WHERE rank>0`),
		"missing_bars":         d.adminCount(`SELECT COUNT(1) FROM stock_meta m WHERE NOT EXISTS(SELECT 1 FROM market_daily b WHERE b.code=m.code)`),
		"pending_orders":       d.adminCount(`SELECT COUNT(1) FROM orders WHERE status IN ('submitted','partial','trigger_wait')`),
		"negative_cash":        d.adminCount(`SELECT COUNT(1) FROM accounts WHERE cash < 0`),
		"today_trades":         d.adminCount(`SELECT COUNT(1) FROM trades WHERE time>=? AND time<?`, today, todayEnd),
		"today_decisions":      d.adminCount(`SELECT COUNT(1) FROM decisions WHERE kind='log' AND date=?`, today),
		"open_alerts":          d.adminCount(`SELECT COUNT(1) FROM events WHERE namespace='admin' AND kind='admin_alert' AND status='open'`),
		"last_sync_at":         lastSync,
		"last_job_at":          lastJob,
		"config_versions":      configVersions,
		"config_version":       configVersion,
		"config_version_at":    configVersionAt,
		"audit_logs":           d.adminCount(`SELECT COUNT(1) FROM audit_logs`),
		"system_logs":          d.adminCount(`SELECT COUNT(1) FROM events WHERE namespace='system' AND kind='system'`),
		"trades":               d.adminCount(`SELECT COUNT(1) FROM trades`),
		"decisions":            d.adminCount(`SELECT COUNT(1) FROM decisions WHERE kind='log'`),
	}
}

// AdminDBDiagnostics 只做只读体检：完整性、外键、孤儿记录、页碎片和核心表行数。
// 不在请求路径执行 VACUUM，避免长时间写锁。
func (d *DB) AdminDBDiagnostics() map[string]any {
	out := map[string]any{}
	capacity := d.DBCapacitySnapshot()
	out["capacity"] = capacity
	out["storage_driver"] = capacity.Driver
	quick := ""
	if d.IsMySQL() {
		var one int
		if err := d.db.QueryRow(`SELECT 1`).Scan(&one); err != nil {
			quick = "error: " + err.Error()
		} else {
			quick = "ok"
		}
		out["quick_check"] = quick + " (MySQL 在线连接检查)"
		out["integrity_ok"] = quick == "ok"
		out["foreign_key_violations"] = 0
		out["page_count"] = capacity.TableCount
		out["page_size"] = 0
		out["freelist_count"] = capacity.FreeBytes
		out["fragmentation_pct"] = capacity.FreePct
	} else {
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
	}

	orphans := map[string]int{
		"accounts_without_user":       d.adminCount(`SELECT COUNT(1) FROM accounts a LEFT JOIN users u ON u.id=a.user_id WHERE u.id IS NULL`),
		"positions_without_user":      d.adminCount(`SELECT COUNT(1) FROM positions p LEFT JOIN users u ON u.id=p.user_id WHERE u.id IS NULL`),
		"pending_orders_without_user": d.adminCount(`SELECT COUNT(1) FROM orders o LEFT JOIN users u ON u.id=o.user_id WHERE u.id IS NULL`),
		"trades_without_user":         d.adminCount(`SELECT COUNT(1) FROM trades t LEFT JOIN users u ON u.id=t.user_id WHERE u.id IS NULL`),
		"decisions_without_user":      d.adminCount(`SELECT COUNT(1) FROM decisions x LEFT JOIN users u ON u.id=x.user_id WHERE x.kind='log' AND u.id IS NULL`),
		"bars_without_stock_meta":     d.adminCount(`SELECT COUNT(1) FROM market_daily b LEFT JOIN stock_meta m ON m.code=b.code WHERE m.code IS NULL`),
		"watchlist_without_user":      d.adminCount(`SELECT COUNT(1) FROM app_state w LEFT JOIN users u ON u.id=w.owner_id WHERE w.namespace='watchlist' AND w.bucket_date='1000-01-01' AND u.id IS NULL`),
		"fund_flows_without_account":  d.adminCount(`SELECT COUNT(1) FROM cash_ledger f LEFT JOIN accounts a ON a.user_id=f.user_id WHERE f.ref_type='fund' AND a.user_id IS NULL`),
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

	tables := []string{
		"users", "accounts", "positions", "trades", "orders", "decisions",
		"market_daily", "stock_meta", "ledger", "audit_logs", "events",
		"app_state",
	}
	counts := make(map[string]int, len(tables))
	for _, t := range tables {
		counts[t] = d.adminCount(fmt.Sprintf(`SELECT COUNT(1) FROM "%s"`, t))
	}
	out["table_counts"] = counts
	out["schema_version"] = d.adminString(`SELECT value FROM meta WHERE key='schema_version'`)
	return out
}
