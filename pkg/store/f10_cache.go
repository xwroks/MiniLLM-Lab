package store

import "time"

// F10Entry 是一条 F10 资料缓存，payload 为原始 JSON。
type F10Entry struct {
	Payload   []byte
	FetchedAt time.Time
}

// PutF10 幂等写入一条 F10 缓存；同一 (code, kind) 多次写入会覆盖。
func (d *DB) PutF10(code, kind string, payload []byte, at time.Time) error {
	if at.IsZero() {
		at = time.Now()
	}
	_, err := d.db.Exec(`INSERT INTO f10_cache(code,kind,payload,fetched_at)
		VALUES(?,?,?,?)
		ON CONFLICT(code,kind) DO UPDATE SET
		payload=excluded.payload, fetched_at=excluded.fetched_at`,
		code, kind, string(payload), at.Format("2006-01-02 15:04:05"))
	return err
}

// GetF10 读取一条 F10 缓存，第二返回值表示是否存在。
func (d *DB) GetF10(code, kind string) (F10Entry, bool) {
	var payload, at string
	err := d.db.QueryRow(`SELECT payload,fetched_at FROM f10_cache WHERE code=? AND kind=?`,
		code, kind).Scan(&payload, &at)
	if err != nil {
		return F10Entry{}, false
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", at, time.Local)
	if err != nil {
		t = time.Now()
	}
	return F10Entry{Payload: []byte(payload), FetchedAt: t}, true
}

// PurgeF10 清理超过 cutoff 的 F10 缓存，返回删除行数。
func (d *DB) PurgeF10(cutoff time.Time) (int, error) {
	res, err := d.db.Exec(`DELETE FROM f10_cache WHERE fetched_at < ?`, cutoff.Format("2006-01-02 15:04:05"))
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
