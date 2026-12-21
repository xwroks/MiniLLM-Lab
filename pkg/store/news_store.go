package store

import (
	"encoding/json"
	"strings"
	"time"
)

// NewsArticle 是资讯正文抓取与摘要缓存，存放在 read_models(scope=news)。
type NewsArticle struct {
	Key       string `json:"key"`
	URL       string `json:"url"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Summary   string `json:"summary"`
	Lang      string `json:"lang"`
	Source    string `json:"source"`
	FetchedAt string `json:"fetched_at"`
}

type newsReadData struct {
	ReadAt string `json:"read_at"`
}

// MarkNewsRead 写入/撤销单条已读状态，供多端同步。
func (d *DB) MarkNewsRead(uid int64, key string, read bool) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil
	}
	if read {
		now := nowText()
		raw, _ := json.Marshal(newsReadData{ReadAt: now})
		_, err := d.db.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at) VALUES('news_read',?,'1000-01-01','',?,?,?,?)
			ON CONFLICT(namespace,owner_id,bucket_date,ref_key,item_key) DO UPDATE SET data_json=excluded.data_json,updated_at=excluded.updated_at`,
			uid, key, string(raw), now, now)
		return err
	}
	_, err := d.db.Exec(`DELETE FROM app_state WHERE owner_id=? AND namespace='news_read' AND bucket_date='1000-01-01' AND item_key=?`, uid, key)
	return err
}

// NewsReads 返回用户全部已读条目。
func (d *DB) NewsReads(uid int64) map[string]bool {
	out := map[string]bool{}
	rows, err := d.db.Query(`SELECT item_key FROM app_state WHERE owner_id=? AND namespace='news_read' AND bucket_date='1000-01-01' ORDER BY updated_at DESC`, uid)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err == nil && key != "" {
			out[key] = true
		}
	}
	return out
}

// NewsReadCount 返回用户已读/未读规模；限制最大统计量避免全表扫描。
func (d *DB) NewsReadCount(uid int64) (read int, unreadKeys map[string]bool) {
	unreadKeys = map[string]bool{}
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM app_state WHERE owner_id=? AND namespace='news_read' AND bucket_date='1000-01-01'`, uid).Scan(&read)
	return read, unreadKeys
}

// GetNewsArticle 读取正文缓存。
func (d *DB) GetNewsArticle(key string) (NewsArticle, bool) {
	var raw, fetched string
	err := d.db.QueryRow(`SELECT data_json,updated_at FROM app_state WHERE namespace='read.news' AND owner_id=0 AND bucket_date='1000-01-01' AND ref_key=?`, strings.TrimSpace(key)).Scan(&raw, &fetched)
	if err != nil {
		return NewsArticle{}, false
	}
	var a NewsArticle
	if json.Unmarshal([]byte(raw), &a) != nil {
		return NewsArticle{}, false
	}
	if a.Key == "" {
		a.Key = strings.TrimSpace(key)
	}
	if a.FetchedAt == "" {
		a.FetchedAt = fetched
	}
	return a, true
}

// SaveNewsArticle 写入正文缓存；主键覆盖旧版本。
func (d *DB) SaveNewsArticle(a NewsArticle) error {
	if strings.TrimSpace(a.Key) == "" {
		return nil
	}
	if a.FetchedAt == "" {
		a.FetchedAt = time.Now().Format("2006-01-02 15:04:05")
	}
	raw, _ := json.Marshal(a)
	_, err := d.db.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at) VALUES('read.news',0,'1000-01-01',?,'',?,?,?)
		ON CONFLICT(namespace,owner_id,bucket_date,ref_key,item_key) DO UPDATE SET data_json=excluded.data_json,updated_at=excluded.updated_at`,
		a.Key, string(raw), a.FetchedAt, a.FetchedAt)
	return err
}

// ClearNewsReads 清空某用户已读记录，用于隐私重置。
func (d *DB) ClearNewsReads(uid int64) error {
	_, err := d.db.Exec(`DELETE FROM app_state WHERE owner_id=? AND namespace='news_read' AND bucket_date='1000-01-01'`, uid)
	return err
}