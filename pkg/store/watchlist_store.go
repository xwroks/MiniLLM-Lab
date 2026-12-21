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
	rows, err := d.db.Query(`SELECT item_key FROM app_state WHERE owner_id=? AND namespace='watchlist' AND bucket_date='1000-01-01' ORDER BY created_at, item_key`, uid)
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
	if _, err := tx.Exec(`DELETE FROM app_state WHERE owner_id=? AND namespace='watchlist' AND bucket_date='1000-01-01'`, uid); err != nil {
		tx.Rollback()
		return err
	}
	now := time.Now().Format(time.RFC3339)
	for _, code := range codes {
		if code == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at) VALUES('watchlist',?,'1000-01-01','',?,'{}',?,?)`, uid, code, now, now); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}
