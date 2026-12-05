package store

// TokenVersion 返回用户当前令牌版本；用户不存在时返回 -1。
func (d *DB) TokenVersion(uid int64) int64 {
	var v int64
	if err := d.db.QueryRow(`SELECT token_version FROM users WHERE id=?`, uid).Scan(&v); err != nil {
		return -1
	}
	return v
}

// BumpTokenVersion 递增用户令牌版本，使所有已签发令牌在重启后仍然失效。
func (d *DB) BumpTokenVersion(uid int64) error {
	_, err := d.db.Exec(`UPDATE users SET token_version=token_version+1 WHERE id=?`, uid)
	return err
}
