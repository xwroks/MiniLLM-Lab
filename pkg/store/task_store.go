package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// 每日任务进度与账号 XP/段位。user_states(domain=task_daily) 保存任务完成，
// users.xp/tier 保存累计进度。

type taskStateData struct {
	Day    string `json:"day"`
	Task   string `json:"task_key"`
	XP     int    `json:"xp"`
	DoneAt string `json:"done_at"`
}

// TaskDone 判断某天某任务是否已发放过奖励。
func (d *DB) TaskDone(uid int64, day, key string) bool {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(*) FROM app_state WHERE owner_id=? AND namespace='task_daily' AND bucket_date='1000-01-01' AND ref_key=? AND item_key=?`, uid, day, key).Scan(&n)
	return n > 0
}

// AwardTask 记录任务完成并累加 XP；已存在则不重复加分，返回是否本次新增。
func (d *DB) AwardTask(uid int64, day, key string, xp int) (bool, error) {
	tx, err := d.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM app_state WHERE owner_id=? AND namespace='task_daily' AND bucket_date='1000-01-01' AND ref_key=? AND item_key=?`, uid, day, key).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return false, nil
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	raw, _ := json.Marshal(taskStateData{Day: day, Task: key, XP: xp, DoneAt: now})
	if _, err := tx.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at) VALUES('task_daily',?,'1000-01-01',?,?,?,?,?)`,
		uid, day, key, string(raw), now, now); err != nil {
		return false, err
	}
	if _, err := tx.Exec(`UPDATE users SET xp=xp+? WHERE id=?`, xp, uid); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// UserXP 返回累计 XP。
func (d *DB) UserXP(uid int64) int {
	var xp int
	_ = d.db.QueryRow(`SELECT xp FROM users WHERE id=?`, uid).Scan(&xp)
	return xp
}

// CountTradesOn 统计某日成交笔数。
func (d *DB) CountTradesOn(uid int64, day string) int {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(*) FROM trades WHERE user_id=? AND time>=? AND time<?`, uid, day, nextDayKey(day)).Scan(&n)
	return n
}

// CountAcceptedAdviceOn 统计某日采纳的建议数。
func (d *DB) CountAcceptedAdviceOn(uid int64, day string) int {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(*) FROM decisions WHERE kind='advice' AND user_id=? AND date=? AND status='accepted'`, uid, day).Scan(&n)
	return n
}

// CountDeposits 统计累计入金笔数（含首次注资）。
func (d *DB) CountDeposits(uid int64) int {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(*) FROM cash_ledger WHERE user_id=? AND ref_type='fund' AND type='deposit'`, uid).Scan(&n)
	return n
}

// TaskAwardedXP 返回某天任务已发放的 XP 合计。
func (d *DB) TaskAwardedXP(uid int64, day string) int {
	rows, err := d.db.Query(`SELECT data_json FROM app_state WHERE owner_id=? AND namespace='task_daily' AND bucket_date='1000-01-01' AND ref_key=?`, uid, day)
	if err != nil {
		return 0
	}
	defer rows.Close()
	total := 0
	for rows.Next() {
		var raw string
		if rows.Scan(&raw) != nil {
			continue
		}
		var v taskStateData
		if json.Unmarshal([]byte(raw), &v) == nil {
			total += v.XP
		}
	}
	return total
}

// LoadProgress 读取 XP（不存在返回 0）。
func (d *DB) LoadProgress(uid int64) (int, error) {
	var xp int
	err := d.db.QueryRow(`SELECT xp FROM users WHERE id=?`, uid).Scan(&xp)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("load progress: %w", err)
	}
	return xp, nil
}