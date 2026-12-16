package store

import (
	"aiguling/pkg/model"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// userDeleteTables 是彻底清除时需要逐表清理的会员数据表。
// audit_logs 永久保留；daily_rankings 单独处理并在删除后重排名次。
var userDeleteTables = []string{
	"accounts",
	"positions",
	"trades",
	"ledger",
	"fund_flows",
	"pending_orders",
	"orders",
	"position_lots",
	"cash_ledger",
	"shadow_portfolios",
	"decision_logs",
	"decision_records",
	"trade_journal",
	"preopen_plans",
	"notify_logs",
	"evolve_logs",
	"user_llm",
	"user_llm_models",
	"ai_advice",
	"ai_traces",
	"auto_mandates",
	"auto_runtime",
	"auto_runs",
	"mode_events",
	"corporate_applied",
	"system_logs",
	"admin_user_notes",
	"user_login_events",
	"rank_anomaly_reviews",
	"user_watchlist",
	"news_reads",
	"user_source_prefs",
	"source_usage_daily",
	"user_entitlements",
	"eligibility_events",
	"user_progress",
	"user_task_daily",
}

// userPreservedTables 是带 user_id 但不属于个人业务数据的表。
// 新增带 user_id 的表时必须在这里或 userDeleteTables 中登记，测试会检查覆盖。
var userPreservedTables = []string{"audit_logs", "daily_rankings", "user_deletions", "admin_roles", "admin_2fa", "admin_2fa_recovery", "admin_approvals"}

// UserDeleteResult 描述一次注销/清除的结果。
type UserDeleteResult struct {
	UserID    int64            `json:"user_id"`
	Username  string           `json:"username"`
	Status    string           `json:"status"`
	Mode      string           `json:"mode"`
	DeletedAt string           `json:"deleted_at,omitempty"`
	Counts    map[string]int64 `json:"counts,omitempty"`
}

// ListMembersAll 返回包含已注销账号在内的全部会员，供回收站使用。
func (d *DB) ListMembersAll() []model.User {
	return d.listUsers(`SELECT id,username,password_hash,salt,nickname,avatar,role,status,risk_level,created_at,last_login_at
		FROM users WHERE COALESCE(role,'') <> 'admin' ORDER BY id`)
}

// ListDeletedMembers 返回回收站中的会员。
func (d *DB) ListDeletedMembers() []model.User {
	return d.listUsers(`SELECT id,username,password_hash,salt,nickname,avatar,role,status,risk_level,created_at,last_login_at
		FROM users WHERE COALESCE(role,'') <> 'admin' AND status='deleted' ORDER BY id`)
}

// CountDeletedMembers 统计已注销会员数量。
func (d *DB) CountDeletedMembers() int {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM users WHERE COALESCE(role,'') <> 'admin' AND status='deleted'`).Scan(&n)
	return n
}

// UserDeletionInfo 返回某个会员最近一次注销/清除的墓碑信息。
func (d *DB) UserDeletionInfo(uid int64) map[string]any {
	rows := d.adminRows(`SELECT user_id,username,mode,previous_status,reason,deleted_by,deleted_by_name,
		deleted_at,restored_at,purged_at,counts_json FROM user_deletions WHERE user_id=?`, uid)
	return firstMap(rows)
}

// SoftDeleteUser 注销会员：保留账号、历史账本、榜单与审计，禁止登录并停止调度。
// 只有 user 表状态变更、待成交挂单撤销、自动运行状态收敛和墓碑记录在同一个事务内完成。
func (d *DB) SoftDeleteUser(uid, actorID int64, actorName, reason string) (*UserDeleteResult, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, fmt.Errorf("必须填写注销原因")
	}
	tx, err := d.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var username, role, status string
	if err := tx.QueryRow(`SELECT username,COALESCE(role,''),COALESCE(status,'') FROM users WHERE id=?`, uid).
		Scan(&username, &role, &status); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, err
	}
	if role == "admin" {
		return nil, fmt.Errorf("管理员账号不能注销")
	}
	if status == "deleted" {
		return nil, fmt.Errorf("用户已注销")
	}

	now := time.Now()
	deletedAt := now.Format(time.RFC3339)
	counts := map[string]int64{}
	if n, err := cancelUserOrdersTx(tx, uid, now); err != nil {
		return nil, err
	} else {
		counts["pending_orders_cancelled"] = n
	}
	if ok, err := writeFinalSnapshotTx(tx, uid, now); err != nil {
		return nil, err
	} else if ok {
		counts["final_snapshot"] = 1
	}
	_, _ = tx.Exec(`UPDATE auto_runtime SET status='disarmed',paused_reason='账号已注销',updated_at=? WHERE user_id=?`,
		now.Format("2006-01-02 15:04:05"), uid)
	if _, err := tx.Exec(`UPDATE users SET status='deleted',deleted_at=?,deleted_by=?,delete_reason=?,delete_mode='soft',
		token_version=token_version+1 WHERE id=?`, deletedAt, actorID, reason, uid); err != nil {
		return nil, err
	}
	if err := upsertDeletionTx(tx, uid, username, "soft", status, reason, actorID, actorName, deletedAt, counts); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &UserDeleteResult{UserID: uid, Username: username, Status: "deleted", Mode: "soft", DeletedAt: deletedAt, Counts: counts}, nil
}

// RestoreUser 从回收站恢复会员；超过 30 天不允许恢复，必须彻底清除或重新建号。
func (d *DB) RestoreUser(uid, actorID int64, actorName string) (*UserDeleteResult, error) {
	tx, err := d.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var username, role, status, deletedAt string
	if err := tx.QueryRow(`SELECT username,COALESCE(role,''),COALESCE(status,''),COALESCE(deleted_at,'')
		FROM users WHERE id=?`, uid).Scan(&username, &role, &status, &deletedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, err
	}
	if role == "admin" {
		return nil, fmt.Errorf("管理员账号不能恢复为会员")
	}
	if status != "deleted" {
		return nil, fmt.Errorf("用户不在已注销状态")
	}
	if t, ok := parseDeleteTime(deletedAt); ok && time.Since(t) > 30*24*time.Hour {
		return nil, fmt.Errorf("已超过 30 天回收期，无法恢复")
	}

	previous := "disabled"
	var prev string
	_ = tx.QueryRow(`SELECT COALESCE(previous_status,'') FROM user_deletions WHERE user_id=?`, uid).Scan(&prev)
	if prev == "active" || prev == "disabled" {
		previous = prev
	}
	if _, err := tx.Exec(`UPDATE users SET status=?,deleted_at='',deleted_by=0,delete_reason='',delete_mode='',
		token_version=token_version+1 WHERE id=?`, previous, uid); err != nil {
		return nil, err
	}
	_, _ = tx.Exec(`UPDATE user_deletions SET restored_at=?,mode='soft' WHERE user_id=?`, time.Now().Format(time.RFC3339), uid)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &UserDeleteResult{UserID: uid, Username: username, Status: previous, Mode: "restore"}, nil
}

// PurgeUser 彻底清除会员：事务内删除 31 张个人数据表、users 行，并重排受影响日期的榜单名次。
// audit_logs 保留；user_deletions 保留最小墓碑，不保留用户名等可直接识别信息。
func (d *DB) PurgeUser(uid, actorID int64, actorName, reason string) (*UserDeleteResult, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, fmt.Errorf("必须填写清除原因")
	}
	tx, err := d.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var username, role, status, oldDeletedAt string
	if err := tx.QueryRow(`SELECT username,COALESCE(role,''),COALESCE(status,''),COALESCE(deleted_at,'')
		FROM users WHERE id=?`, uid).Scan(&username, &role, &status, &oldDeletedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, err
	}
	if role == "admin" {
		return nil, fmt.Errorf("管理员账号不能彻底清除")
	}

	rankDates, err := rankingDatesForUserTx(tx, uid)
	if err != nil {
		return nil, err
	}
	counts := map[string]int64{}
	// 订单事件与成交回报没有 user_id，先按订单归属清理，避免留下孤儿行。
	for _, q := range []string{
		`DELETE FROM order_events WHERE order_id IN (SELECT id FROM orders WHERE user_id=?)`,
		`DELETE FROM fills WHERE order_id IN (SELECT id FROM orders WHERE user_id=?)`,
		`DELETE FROM shadow_positions WHERE portfolio_id IN (SELECT id FROM shadow_portfolios WHERE user_id=?)`,
		`DELETE FROM shadow_trades WHERE portfolio_id IN (SELECT id FROM shadow_portfolios WHERE user_id=?)`,
		`DELETE FROM shadow_equity WHERE portfolio_id IN (SELECT id FROM shadow_portfolios WHERE user_id=?)`,
		`DELETE FROM shadow_runs WHERE portfolio_id IN (SELECT id FROM shadow_portfolios WHERE user_id=?)`,
	} {
		if _, err := tx.Exec(q, uid); err != nil {
			return nil, fmt.Errorf("清理订单关联表: %w", err)
		}
	}
	for _, table := range userDeleteTables {
		res, err := tx.Exec(`DELETE FROM `+table+` WHERE user_id=?`, uid)
		if err != nil {
			return nil, fmt.Errorf("清理 %s: %w", table, err)
		}
		if n, err := res.RowsAffected(); err == nil {
			counts[table] = n
		}
	}
	res, err := tx.Exec(`DELETE FROM daily_rankings WHERE user_id=?`, uid)
	if err != nil {
		return nil, fmt.Errorf("清理 daily_rankings: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil {
		counts["daily_rankings"] = n
	}
	if err := renumberRankingsTx(tx, rankDates); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`DELETE FROM users WHERE id=?`, uid); err != nil {
		return nil, err
	}
	counts["users"] = 1

	now := time.Now()
	deletedAt := oldDeletedAt
	if deletedAt == "" {
		deletedAt = now.Format(time.RFC3339)
	}
	// 墓碑不保留 username，避免彻底清除后仍能直接识别个人。
	if err := upsertDeletionTx(tx, uid, "", "purge", status, reason, actorID, actorName, deletedAt, counts); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`UPDATE user_deletions SET purged_at=?,username='' WHERE user_id=?`, now.Format(time.RFC3339), uid); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &UserDeleteResult{UserID: uid, Username: username, Status: "purged", Mode: "purge", DeletedAt: deletedAt, Counts: counts}, nil
}

func cancelUserOrdersTx(tx *sql.Tx, uid int64, now time.Time) (int64, error) {
	reason := "账号已注销，撤单"
	var total int64
	res, err := tx.Exec(`UPDATE pending_orders SET status='cancelled',frozen_cash=0,frozen_shares=0,
		filled_at=?,reason=CASE WHEN COALESCE(reason,'')='' THEN ? ELSE reason||' · '||? END
		WHERE user_id=? AND status='pending'`, now.Format(time.RFC3339), reason, reason, uid)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	total += n
	res, err = tx.Exec(`UPDATE orders SET status='canceled',frozen_cash=0,frozen_shares=0,updated_at=?
		WHERE user_id=? AND status IN ('new','submitted','partial')`, now.Format(time.RFC3339), uid)
	if err != nil {
		return total, err
	}
	n, _ = res.RowsAffected()
	return total + n, nil
}

// writeFinalSnapshotTx 在当天尚无快照时写入注销前的最后资产，保留审计轨迹。
func writeFinalSnapshotTx(tx *sql.Tx, uid int64, now time.Time) (bool, error) {
	today := now.Format("2006-01-02")
	var n int
	if err := tx.QueryRow(`SELECT COUNT(1) FROM ledger WHERE user_id=? AND date=?`, uid, today).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return false, nil
	}
	var cash float64
	if err := tx.QueryRow(`SELECT COALESCE(cash,0) FROM accounts WHERE user_id=?`, uid).Scan(&cash); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	var mv float64
	var positions int
	if err := tx.QueryRow(`SELECT COALESCE(SUM(market_value),0),COUNT(1) FROM positions WHERE user_id=?`, uid).
		Scan(&mv, &positions); err != nil {
		return false, err
	}
	assets := cash + mv
	var prev float64
	_ = tx.QueryRow(`SELECT COALESCE(total_assets,0) FROM ledger WHERE user_id=? ORDER BY date DESC LIMIT 1`, uid).Scan(&prev)
	profit, pct := 0.0, 0.0
	if prev > 0 {
		profit = assets - prev
		pct = profit / prev * 100
	}
	_, err := tx.Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json)
		VALUES(?,?,?,?,?,?,?,'[]')`, uid, today, assets, cash, positions, profit, pct)
	return true, err
}

func upsertDeletionTx(tx *sql.Tx, uid int64, username, mode, previousStatus, reason string,
	actorID int64, actorName, deletedAt string, counts map[string]int64) error {
	raw, _ := json.Marshal(counts)
	_, err := tx.Exec(`INSERT INTO user_deletions(user_id,username,mode,previous_status,reason,deleted_by,
		deleted_by_name,deleted_at,counts_json)
		VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET
			username=excluded.username,mode=excluded.mode,previous_status=excluded.previous_status,reason=excluded.reason,
			deleted_by=excluded.deleted_by,deleted_by_name=excluded.deleted_by_name,deleted_at=excluded.deleted_at,
			restored_at=NULL,purged_at=NULL,counts_json=excluded.counts_json`,
		uid, username, mode, previousStatus, reason, actorID, actorName, deletedAt, string(raw))
	return err
}

func rankingDatesForUserTx(tx *sql.Tx, uid int64) ([]string, error) {
	rows, err := tx.Query(`SELECT DISTINCT date FROM daily_rankings WHERE user_id=? ORDER BY date`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var date string
		if err := rows.Scan(&date); err != nil {
			return nil, err
		}
		out = append(out, date)
	}
	return out, rows.Err()
}

func renumberRankingsTx(tx *sql.Tx, dates []string) error {
	for _, date := range dates {
		rows, err := tx.Query(`SELECT user_id FROM daily_rankings WHERE date=? ORDER BY rank,user_id`, date)
		if err != nil {
			return err
		}
		var ids []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		for i, id := range ids {
			if _, err := tx.Exec(`UPDATE daily_rankings SET rank=? WHERE date=? AND user_id=?`, i+1, date, id); err != nil {
				return err
			}
		}
	}
	return nil
}

func parseDeleteTime(s string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
