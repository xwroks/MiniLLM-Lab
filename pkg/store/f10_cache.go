package store

import (
	"encoding/json"
	"time"
)

// F10Entry 是一条 F10 资料缓存，payload 为原始 JSON。
type F10Entry struct {
	Payload   []byte
	FetchedAt time.Time
}

type f10CacheItem struct {
	Payload   string `json:"payload"`
	FetchedAt string `json:"fetched_at"`
}

func loadF10Map(raw string) map[string]f10CacheItem {
	out := map[string]f10CacheItem{}
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &out)
	}
	return out
}

// PutF10 幂等写入一条 F10 缓存；同一 (code, kind) 多次写入会覆盖。
func (d *DB) PutF10(code, kind string, payload []byte, at time.Time) error {
	if at.IsZero() {
		at = time.Now()
	}
	var raw string
	_ = d.db.QueryRow(`SELECT f10_json FROM stock_meta WHERE code=?`, code).Scan(&raw)
	m := loadF10Map(raw)
	m[kind] = f10CacheItem{Payload: string(payload), FetchedAt: at.Format("2006-01-02 15:04:05")}
	b, _ := json.Marshal(m)
	_, err := d.db.Exec(`INSERT INTO stock_meta(code,f10_json) VALUES(?,?)
		ON CONFLICT(code) DO UPDATE SET f10_json=excluded.f10_json`, code, string(b))
	return err
}

// GetF10 读取一条 F10 缓存，第二返回值表示是否存在。
func (d *DB) GetF10(code, kind string) (F10Entry, bool) {
	var raw string
	if err := d.db.QueryRow(`SELECT f10_json FROM stock_meta WHERE code=?`, code).Scan(&raw); err != nil {
		return F10Entry{}, false
	}
	it, ok := loadF10Map(raw)[kind]
	if !ok || it.FetchedAt == "" {
		return F10Entry{}, false
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", it.FetchedAt, time.Local)
	if err != nil {
		t = time.Now()
	}
	return F10Entry{Payload: []byte(it.Payload), FetchedAt: t}, true
}

// PurgeF10 清理超过 cutoff 的 F10 缓存，返回删除条目数。
func (d *DB) PurgeF10(cutoff time.Time) (int, error) {
	rows, err := d.db.Query(`SELECT code,f10_json FROM stock_meta WHERE f10_json<>'' AND f10_json<>'{}'`)
	if err != nil {
		return 0, err
	}
	type upd struct {
		code string
		raw  string
		n    int
	}
	var updates []upd
	cut := cutoff.Format("2006-01-02 15:04:05")
	for rows.Next() {
		var code, raw string
		if rows.Scan(&code, &raw) != nil {
			continue
		}
		m := loadF10Map(raw)
		removed := 0
		for k, it := range m {
			if it.FetchedAt != "" && it.FetchedAt < cut {
				delete(m, k)
				removed++
			}
		}
		if removed > 0 {
			b, _ := json.Marshal(m)
			updates = append(updates, upd{code: code, raw: string(b), n: removed})
		}
	}
	_ = rows.Close()
	total := 0
	for _, u := range updates {
		if _, err := d.db.Exec(`UPDATE stock_meta SET f10_json=? WHERE code=?`, u.raw, u.code); err != nil {
			return total, err
		}
		total += u.n
	}
	return total, nil
}