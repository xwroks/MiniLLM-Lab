package store

import (
	"database/sql"
	"fmt"
	"time"
)

// 每日任务进度与账号 XP/段位。
// 设计：任务判定由业务层计算，Store 只负责“当天是否已完成”和“XP 只加一次”。

// TaskDone 判断某天某任务是否已发放过奖励。
func (d *DB) TaskDone(uid int64, day, key string) bool {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(*) FROM user_task_daily WHERE user_id=? AND day=? AND task_key=?`, uid, day, key).Scan(&n)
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
	if err := tx.QueryRow(`SELECT COUNT(*) FROM user_task_daily WHERE user_id=? AND day=? AND task_key=?`, uid, day, key).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return false, nil
	}
	if _, err := tx.Exec(`INSERT INTO user_task_daily(user_id,day,task_key,xp,done_at) VALUES(?,?,?,?,?)`,
		uid, day, key, xp, time.Now().Format("2006-01-02 15:04:05")); err != nil {
		return false, err
	}
	if _, err := tx.Exec(`INSERT INTO user_progress(user_id,xp,updated_at) VALUES(?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET xp=user_progress.xp+excluded.xp, updated_at=excluded.updated_at`,
		uid, xp, time.Now().Format("2006-01-02 15:04:05")); err != nil {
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
	_ = d.db.QueryRow(`SELECT xp FROM user_progress WHERE user_id=?`, uid).Scan(&xp)
	return xp
}

// CountTradesOn 统计某日成交笔数。
func (d *DB) CountTradesOn(uid int64, day string) int {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(*) FROM trades WHERE user_id=? AND substr(time,1,10)=?`, uid, day).Scan(&n)
	return n
}

// CountAcceptedAdviceOn 统计某日采纳的建议数。
func (d *DB) CountAcceptedAdviceOn(uid int64, day string) int {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(*) FROM ai_advice WHERE user_id=? AND date=? AND status='accepted'`, uid, day).Scan(&n)
	return n
}

// CountDeposits 统计累计入金笔数（含首次注资）。
func (d *DB) CountDeposits(uid int64) int {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(*) FROM fund_flows WHERE user_id=? AND type='deposit'`, uid).Scan(&n)
	return n
}

// TaskAwardedXP 返回某天任务已发放的 XP 合计。
func (d *DB) TaskAwardedXP(uid int64, day string) int {
	var xp int
	_ = d.db.QueryRow(`SELECT COALESCE(SUM(xp),0) FROM user_task_daily WHERE user_id=? AND day=?`, uid, day).Scan(&xp)
	return xp
}

// LoadProgress 读取 XP（不存在返回 0）。
func (d *DB) LoadProgress(uid int64) (int, error) {
	var xp int
	err := d.db.QueryRow(`SELECT xp FROM user_progress WHERE user_id=?`, uid).Scan(&xp)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("load progress: %w", err)
	}
	return xp, nil
}
