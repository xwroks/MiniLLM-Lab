package store

import (
	"aiguling/pkg/model"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// userDeleteTables 是彻底清除时需要逐表清理的会员业务数据表。
// audit_logs、system_events 等由 PurgeUser 单独处理。
var userDeleteTables = []string{
	"accounts",
	"positions",
	"trades",
	"ledger",
	"cash_ledger",
	"orders",
	"position_lots",
	"shadow_portfolios",
	"decisions",
	"user_llm",
	"ai_runs",
	"auto_state",
	"auto_runs",
}

// userSpecialDeleteTables 是带 user_id 且需要在 PurgeUser 中按专门规则清理的表。
var userSpecialDeleteTables = []string{"audit_logs", "events"}

// userPreservedTables 是带 user_id 但不属于个人业务数据的管理员专属表。
// 新增带 user_id 的表时必须在这里、userSpecialDeleteTables 或 userDeleteTables 中登记，测试会检查覆盖。
var userPreservedTables = []string{}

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
	var raw, message, created string
	if err := d.db.QueryRow(`SELECT COALESCE(payload_json,'{}'),COALESCE(summary,''),COALESCE(created_at,'') FROM events
		WHERE namespace='system' AND kind='user_deletion' AND user_id=? ORDER BY id DESC LIMIT 1`, uid).Scan(&raw, &message, &created); err != nil {
		return map[string]any{}
	}
	out := map[string]any{}
	_ = json.Unmarshal([]byte(raw), &out)
	if _, ok := out["reason"]; !ok && message != "" {
		out["reason"] = message
	}
	if _, ok := out["deleted_at"]; !ok {
		out["deleted_at"] = created
	}
	out["user_id"] = uid
	return out
}

// SoftDeleteUser 注销会员：按产品口径，注销即在同一事务内彻底清除账号及全部关联数据。
// 保留函数名兼容既有调用，内部直接执行 PurgeUser，不再保留账号、回收站或可恢复状态。
func (d *DB) SoftDeleteUser(uid, actorID int64, actorName, reason string) (*UserDeleteResult, error) {
	return d.PurgeUser(uid, actorID, actorName, reason)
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
	var tombRaw string
	if err := tx.QueryRow(`SELECT COALESCE(payload_json,'{}') FROM events WHERE namespace='system' AND kind='user_deletion' AND user_id=? ORDER BY id DESC LIMIT 1`, uid).Scan(&tombRaw); err == nil {
		var info map[string]any
		_ = json.Unmarshal([]byte(tombRaw), &info)
		if prev, _ := info["previous_status"].(string); prev == "active" || prev == "disabled" {
			previous = prev
		}
	}
	if _, err := tx.Exec(`UPDATE users SET status=?,deleted_at='',deleted_by=0,delete_reason='',delete_mode='',
		token_version=token_version+1 WHERE id=?`, previous, uid); err != nil {
		return nil, err
	}
	var tombID int64
	var tombRaw2 string
	if err := tx.QueryRow(`SELECT id,COALESCE(payload_json,'{}') FROM events WHERE namespace='system' AND kind='user_deletion' AND user_id=? ORDER BY id DESC LIMIT 1`, uid).Scan(&tombID, &tombRaw2); err == nil {
		info := map[string]any{}
		_ = json.Unmarshal([]byte(tombRaw2), &info)
		info["restored_at"] = time.Now().Format(time.RFC3339)
		info["mode"] = "soft"
		if b, e := json.Marshal(info); e == nil {
			_, _ = tx.Exec(`UPDATE events SET payload_json=?,updated_at=? WHERE namespace='system' AND kind='user_deletion' AND id=?`, string(b), time.Now().Format(time.RFC3339), tombID)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &UserDeleteResult{UserID: uid, Username: username, Status: previous, Mode: "restore"}, nil
}

// PurgeUser 彻底清除会员：单事务删除该账号及全部关联数据，包括业务表、影子盘、
// AI 决策结果、LLM 用量记录、排行榜（并重排名次）、审计日志及其他日志、注销墓碑，最后删除 users 行。
func (d *DB) PurgeUser(uid, actorID int64, actorName, reason string) (*UserDeleteResult, error) {
	d.auditMu.Lock()
	defer d.auditMu.Unlock()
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
		return nil, fmt.Errorf("管理员账号不能注销或彻底清除")
	}

	rankDates, err := rankingDatesForUserTx(tx, uid)
	if err != nil {
		return nil, err
	}
	counts := map[string]int64{}
	// 没有 user_id 的关联表，先按主表归属清理，避免留下孤儿行。
	for label, q := range map[string]string{
		"order_events":    `DELETE FROM events WHERE namespace='system' AND kind='order_event' AND ref_type='order' AND ref_id IN (SELECT id FROM orders WHERE user_id=?)`,
		"shadow_days":     `DELETE FROM shadow_days WHERE portfolio_id IN (SELECT id FROM shadow_portfolios WHERE user_id=?)`,
		"admin_user_note": `DELETE FROM events WHERE namespace='admin' AND kind='admin_user_note' AND target_user_id=?`,
	} {
		res, err := tx.Exec(q, uid)
		if err != nil {
			return nil, fmt.Errorf("清理 %s: %w", label, err)
		}
		if n, err := res.RowsAffected(); err == nil {
			counts[label] = n
		}
	}
	// 通用状态按 owner_id 清理；事件同时按用户与目标用户清理。
	if res, err := tx.Exec(`DELETE FROM app_state WHERE owner_id=?`, uid); err != nil {
		return nil, fmt.Errorf("清理 app_state: %w", err)
	} else if n, err := res.RowsAffected(); err == nil {
		counts["app_state"] = n
	}
	if res, err := tx.Exec(`DELETE FROM events WHERE namespace='system' AND user_id=?`, uid); err != nil {
		return nil, fmt.Errorf("清理 events: %w", err)
	} else if n, err := res.RowsAffected(); err == nil {
		counts["events"] = n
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
	for _, scope := range []string{"read.trade_journal", "read.source_usage"} {
		res, err := tx.Exec(`DELETE FROM app_state WHERE namespace=? AND owner_id=0 AND ref_key LIKE ?`, scope, fmt.Sprintf("%d|%%", uid))
		if err != nil {
			return nil, fmt.Errorf("清理 read_models/%s: %w", scope, err)
		}
		if n, err := res.RowsAffected(); err == nil {
			counts["read_models/"+scope] = n
		}
	}
	if err := removeUserFromCorporateAppliedTx(tx, uid); err != nil {
		return nil, fmt.Errorf("清理 corporate_actions 应用记录: %w", err)
	}
	if err := renumberRankingsTx(tx, rankDates); err != nil {
		return nil, err
	}
	scope := fmt.Sprintf("user:%d", uid)
	res, err := tx.Exec(`DELETE FROM app_state WHERE namespace='llm_budget' AND owner_id=0 AND ref_key=?`, scope)
	if err != nil {
		return nil, fmt.Errorf("清理 llm_budgets: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil {
		counts["llm_budgets"] = n
	}
	// 审计日志：删除该账号产生的日志、以该账号为目标的日志及正文中提及该用户名的记录。
	res, err = tx.Exec(`DELETE FROM audit_logs WHERE user_id=? OR target_user_id=? OR COALESCE("user",'')=?
		OR instr(COALESCE(detail,''),?)>0 OR instr(COALESCE(before_json,''),?)>0 OR instr(COALESCE(after_json,''),?)>0`,
		uid, uid, username, username, username, username)
	if err != nil {
		return nil, fmt.Errorf("清理 audit_logs: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil {
		counts["audit_logs"] = n
	}
	if n, err := rechainAuditLogsTx(tx); err != nil {
		return nil, fmt.Errorf("重建审计哈希链: %w", err)
	} else {
		counts["audit_chain_rehashed"] = int64(n)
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
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &UserDeleteResult{UserID: uid, Username: username, Status: "purged", Mode: "purge", DeletedAt: deletedAt, Counts: counts}, nil
}

// CleanupDeletionResidue 清理历史遗留：删除所有指向已不存在账号的孤儿 user_id 数据、
// user_deletions 墓碑和审计日志，并重建审计哈希链。
func (d *DB) CleanupDeletionResidue() (map[string]int64, error) {
	d.auditMu.Lock()
	defer d.auditMu.Unlock()
	tx, err := d.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	counts := map[string]int64{}
	rows, err := tx.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, err
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for _, table := range tables {
		if table == "audit_logs" {
			continue
		}
		_, hasUser, err := d.tableStateTx(tx, table)
		if err != nil {
			return nil, err
		}
		if !hasUser {
			continue
		}
		res, err := tx.Exec(`DELETE FROM "` + table + `" WHERE user_id>0 AND user_id NOT IN (SELECT id FROM users)`)
		if err != nil {
			return nil, fmt.Errorf("清理孤儿 %s: %w", table, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			counts[table] = n
		}
	}
	_, _ = tx.Exec(`DELETE FROM app_state WHERE owner_id>0 AND owner_id NOT IN (SELECT id FROM users)`)
	_, _ = tx.Exec(`DELETE FROM events WHERE user_id>0 AND user_id NOT IN (SELECT id FROM users)`)
	res, err := tx.Exec(`DELETE FROM events WHERE namespace='system' AND kind='user_deletion' AND user_id NOT IN (SELECT id FROM users)`)
	if err != nil {
		return nil, err
	}
	counts["user_deletions"], _ = res.RowsAffected()
	res, err = tx.Exec(`DELETE FROM audit_logs WHERE (user_id>0 AND user_id NOT IN (SELECT id FROM users))
		OR (target_user_id>0 AND target_user_id NOT IN (SELECT id FROM users))`)
	if err != nil {
		return nil, err
	}
	counts["audit_logs"], _ = res.RowsAffected()
	n, err := rechainAuditLogsTx(tx)
	if err != nil {
		return nil, err
	}
	counts["audit_chain_rehashed"] = int64(n)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return counts, nil
}

// rechainAuditLogsTx 按 id 升序重算剩余审计日志的 SHA-256 哈希链。
func rechainAuditLogsTx(tx *sql.Tx) (int, error) {
	rows, err := tx.Query(`SELECT id,COALESCE("user",''),COALESCE(actor_id,0),COALESCE(target_user_id,0),COALESCE(action,''),
		COALESCE(resource,''),COALESCE(severity,''),COALESCE(result,''),COALESCE(detail,''),COALESCE(before_json,''),
		COALESCE(after_json,''),COALESCE(request_id,''),COALESCE(ip,''),COALESCE(user_agent,''),COALESCE(created_at,'')
		FROM audit_logs ORDER BY id ASC`)
	if err != nil {
		return 0, err
	}
	type auditRow struct {
		id                    int64
		user                  string
		actorID, targetID     int64
		action, resource, sev string
		result, detail        string
		before, after, reqID  string
		ip, ua, created       string
	}
	var list []auditRow
	for rows.Next() {
		var r auditRow
		if err := rows.Scan(&r.id, &r.user, &r.actorID, &r.targetID, &r.action, &r.resource, &r.sev, &r.result,
			&r.detail, &r.before, &r.after, &r.reqID, &r.ip, &r.ua, &r.created); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	prev := ""
	for _, r := range list {
		h := AuditRowHash(prev, r.user, r.actorID, r.targetID, r.action, r.resource, r.sev, r.result, r.detail,
			r.before, r.after, r.reqID, r.ip, r.ua, r.created)
		if _, err := tx.Exec(`UPDATE audit_logs SET prev_hash=?,row_hash=? WHERE id=?`, prev, h, r.id); err != nil {
			return 0, err
		}
		prev = h
	}
	return len(list), nil
}

func rankingDatesForUserTx(tx *sql.Tx, uid int64) ([]string, error) {
	rows, err := tx.Query(`SELECT DISTINCT date FROM ledger WHERE user_id=? AND rank>0 ORDER BY date`, uid)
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
		rows, err := tx.Query(`SELECT user_id FROM ledger WHERE date=? AND rank>0 ORDER BY rank,user_id`, date)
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
			if _, err := tx.Exec(`UPDATE ledger SET rank=? WHERE date=? AND user_id=?`, i+1, date, id); err != nil {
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
