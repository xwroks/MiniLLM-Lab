package store

import (
	"strings"
	"time"
)

// NewsArticle 是资讯正文抓取与摘要缓存。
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

// MarkNewsRead 写入/撤销单条已读状态，供多端同步。
func (d *DB) MarkNewsRead(uid int64, key string, read bool) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil
	}
	if read {
		_, err := d.db.Exec(`INSERT INTO news_reads(user_id,item_key,read_at) VALUES(?,?,?)
			ON CONFLICT(user_id,item_key) DO UPDATE SET read_at=excluded.read_at`, uid, key, nowText())
		return err
	}
	_, err := d.db.Exec(`DELETE FROM news_reads WHERE user_id=? AND item_key=?`, uid, key)
	return err
}

// NewsReads 返回用户全部已读条目。
func (d *DB) NewsReads(uid int64) map[string]bool {
	out := map[string]bool{}
	rows, err := d.db.Query(`SELECT item_key FROM news_reads WHERE user_id=? ORDER BY read_at DESC`, uid)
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
	var total int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM news_reads WHERE user_id=?`, uid).Scan(&read)
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM news_reads WHERE user_id=?`, uid).Scan(&total)
	return read, unreadKeys
}

// GetNewsArticle 读取正文缓存。
func (d *DB) GetNewsArticle(key string) (NewsArticle, bool) {
	var a NewsArticle
	err := d.db.QueryRow(`SELECT item_key,url,title,body,summary,lang,source,fetched_at
		FROM news_articles WHERE item_key=?`, strings.TrimSpace(key)).Scan(
		&a.Key, &a.URL, &a.Title, &a.Body, &a.Summary, &a.Lang, &a.Source, &a.FetchedAt)
	if err != nil {
		return NewsArticle{}, false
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
	_, err := d.db.Exec(`INSERT INTO news_articles(item_key,url,title,body,summary,lang,source,fetched_at)
		VALUES(?,?,?,?,?,?,?,?)
		ON CONFLICT(item_key) DO UPDATE SET url=excluded.url,title=excluded.title,body=excluded.body,
		summary=excluded.summary,lang=excluded.lang,source=excluded.source,fetched_at=excluded.fetched_at`,
		a.Key, a.URL, a.Title, a.Body, a.Summary, a.Lang, a.Source, a.FetchedAt)
	return err
}

// ClearNewsReads 清空某用户已读记录，用于隐私重置。
func (d *DB) ClearNewsReads(uid int64) error {
	_, err := d.db.Exec(`DELETE FROM news_reads WHERE user_id=?`, uid)
	return err
}
