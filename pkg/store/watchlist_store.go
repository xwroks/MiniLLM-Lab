package store

import "time"

// WatchlistInitialized 该用户是否已建立过自选股（用于区分“从未设置”和“主动清空”）。
func (d *DB) WatchlistInitialized(uid int64) bool {
	var v int
	if err := d.db.QueryRow(`SELECT watchlist_initialized FROM users WHERE id=?`, uid).Scan(&v); err != nil {
		return false
	}
	return v == 1
}

// MarkWatchlistInitialized 标记用户自选股已初始化。
func (d *DB) MarkWatchlistInitialized(uid int64) error {
	_, err := d.db.Exec(`UPDATE users SET watchlist_initialized=1 WHERE id=?`, uid)
	return err
}

// LoadWatchlist 返回用户自选股；没有记录时返回 nil（由上层决定是否使用默认列表）。
func (d *DB) LoadWatchlist(uid int64) []string {
	rows, err := d.db.Query(`SELECT code FROM user_watchlist WHERE user_id=? ORDER BY created_at, code`, uid)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var code string
		if rows.Scan(&code) == nil {
			out = append(out, code)
		}
	}
	return out
}

// ReplaceWatchlist 单事务替换用户自选股。
func (d *DB) ReplaceWatchlist(uid int64, codes []string) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM user_watchlist WHERE user_id=?`, uid); err != nil {
		tx.Rollback()
		return err
	}
	now := time.Now().Format(time.RFC3339)
	for _, code := range codes {
		if code == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO user_watchlist(user_id,code,created_at) VALUES(?,?,?)`, uid, code, now); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}
