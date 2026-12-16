package store

import "time"

// 管理员分级：super（超级管理员）/ ops（运营管理员）/ viewer（只读管理员）。
// 兼容历史：users.role='admin' 且在 admin_roles 无记录时视为 super。
const (
	AdminLevelSuper  = "super"
	AdminLevelOps    = "ops"
	AdminLevelViewer = "viewer"
)

// NormalizeAdminLevel 归一化管理员等级；未知值回退 super（兼容旧库）。
func NormalizeAdminLevel(level string) string {
	switch level {
	case AdminLevelSuper, AdminLevelOps, AdminLevelViewer:
		return level
	default:
		return AdminLevelSuper
	}
}

// AdminLevel 返回管理员等级；member 返回空串。
func (d *DB) AdminLevel(uid int64) string {
	if uid <= 0 {
		return ""
	}
	var role string
	if err := d.db.QueryRow(`SELECT COALESCE(role,'') FROM users WHERE id=?`, uid).Scan(&role); err != nil || role != "admin" {
		return ""
	}
	var level string
	if err := d.db.QueryRow(`SELECT level FROM admin_roles WHERE user_id=?`, uid).Scan(&level); err != nil || level == "" {
		return AdminLevelSuper
	}
	return NormalizeAdminLevel(level)
}

// SetAdminLevel 设置管理员等级；仅对 role='admin' 的账号生效。
func (d *DB) SetAdminLevel(uid int64, level, by string) error {
	level = NormalizeAdminLevel(level)
	_, err := d.db.Exec(`INSERT INTO admin_roles(user_id,level,updated_at,updated_by) VALUES(?,?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET level=excluded.level,updated_at=excluded.updated_at,updated_by=excluded.updated_by`,
		uid, level, time.Now().Format(time.RFC3339), by)
	return err
}

// AdminAccount 管理端管理员列表项。
type AdminAccount struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Nickname    string `json:"nickname"`
	Status      string `json:"status"`
	Level       string `json:"level"`
	LastLoginAt string `json:"last_login_at"`
}

// ListAdminAccounts 列出全部管理员及其等级。
func (d *DB) ListAdminAccounts() []AdminAccount {
	rows, err := d.db.Query(`SELECT u.id,u.username,COALESCE(u.nickname,''),COALESCE(u.status,''),COALESCE(r.level,''),COALESCE(u.last_login_at,'')
		FROM users u LEFT JOIN admin_roles r ON r.user_id=u.id
		WHERE u.role='admin' AND u.status<>'deleted' ORDER BY u.id`)
	if err != nil {
		return []AdminAccount{}
	}
	defer rows.Close()
	out := []AdminAccount{}
	for rows.Next() {
		var a AdminAccount
		if err := rows.Scan(&a.ID, &a.Username, &a.Nickname, &a.Status, &a.Level, &a.LastLoginAt); err != nil {
			continue
		}
		a.Level = NormalizeAdminLevel(a.Level)
		out = append(out, a)
	}
	return out
}

// AutoActiveUserIDs 返回自动交易处于 armed/running/paused 状态的会员 ID。
func (d *DB) AutoActiveUserIDs() []int64 {
	rows, err := d.db.Query(`SELECT r.user_id FROM auto_runtime r JOIN users u ON u.id=r.user_id
		WHERE u.role='member' AND u.status<>'deleted' AND r.status IN ('armed','running','paused') ORDER BY r.user_id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// AdminSetting 读取管理端持久化设置（meta 表）。
func (d *DB) AdminSetting(key string) string {
	var v string
	_ = d.db.QueryRow(`SELECT COALESCE(value,'') FROM meta WHERE key=?`, "admin:"+key).Scan(&v)
	return v
}

// SetAdminSetting 写入管理端持久化设置。
func (d *DB) SetAdminSetting(key, value string) error {
	_, err := d.db.Exec(`INSERT INTO meta(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, "admin:"+key, value)
	return err
}

// PendingBuyOrderIDs 返回全部未成交买单（含条件单）的 (用户, 订单) 列表。
func (d *DB) PendingBuyOrderIDs() [][2]int64 {
	rows, err := d.db.Query(`SELECT user_id,id FROM orders WHERE side='buy' AND status IN ('submitted','partial','trigger_wait') ORDER BY user_id,id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out [][2]int64
	for rows.Next() {
		var uid, oid int64
		if err := rows.Scan(&uid, &oid); err == nil {
			out = append(out, [2]int64{uid, oid})
		}
	}
	return out
}
