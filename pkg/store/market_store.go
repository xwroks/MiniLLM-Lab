package store

import (
	"encoding/json"
	"time"
)

// MarketDailyStat 是市场每日宽度与情绪统计，存放在 read_models(scope=market_daily)。
type MarketDailyStat struct {
	Date        string  `json:"date"`
	Up          int     `json:"up"`
	Down        int     `json:"down"`
	Flat        int     `json:"flat"`
	LimitUp     int     `json:"limit_up"`
	LimitDown   int     `json:"limit_down"`
	Broken      int     `json:"broken"`
	Amount      float64 `json:"amount"`
	Temperature int     `json:"temperature"`
}

func (d *DB) loadMarketDaily(date string) (MarketDailyStat, bool) {
	var raw string
	err := d.db.QueryRow(`SELECT data_json FROM app_state WHERE namespace='read.market_daily' AND owner_id=0 AND bucket_date=? AND ref_key=''`, date).Scan(&raw)
	if err != nil {
		return MarketDailyStat{}, false
	}
	var s MarketDailyStat
	if json.Unmarshal([]byte(raw), &s) != nil {
		return MarketDailyStat{}, false
	}
	if s.Date == "" {
		s.Date = date
	}
	return s, true
}

func (d *DB) saveMarketDailyJSON(s MarketDailyStat, now string) error {
	s.Date = stringsTrim(s.Date)
	raw, _ := json.Marshal(s)
	_, err := d.db.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at)
		VALUES('read.market_daily',0,?,'','',?,?,?)
		ON CONFLICT(namespace,owner_id,bucket_date,ref_key,item_key) DO UPDATE SET data_json=excluded.data_json,updated_at=excluded.updated_at`,
		s.Date, string(raw), now, now)
	return err
}

func stringsTrim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r') {
		s = s[1:]
	}
	return s
}

// SaveMarketDaily 幂等写入当日统计；同日多次刷新会覆盖为最新值。
func (d *DB) SaveMarketDaily(s MarketDailyStat) error {
	if s.Date == "" {
		s.Date = time.Now().Format("2006-01-02")
	}
	return d.saveMarketDailyJSON(s, time.Now().Format("2006-01-02 15:04:05"))
}

// PreviousMarketDaily 返回今天之前最近一个交易日的统计。
func (d *DB) PreviousMarketDaily() (MarketDailyStat, bool) {
	today := time.Now().Format("2006-01-02")
	var date string
	if err := d.db.QueryRow(`SELECT COALESCE(MAX(bucket_date),'') FROM app_state WHERE namespace='read.market_daily' AND owner_id=0 AND bucket_date<?`, today).Scan(&date); err != nil || date == "" {
		return MarketDailyStat{}, false
	}
	return d.loadMarketDaily(date)
}

// SaveMarketDailyFromSnapshot 根据收盘快照生成当日市场统计，供市场情绪读取。
func (d *DB) SaveMarketDailyFromSnapshot(date string, rows []MarketSnapshotRow) error {
	if date == "" || len(rows) == 0 {
		return nil
	}
	old, _ := d.loadMarketDaily(date)
	var up, down, flat, limitUp, limitDown int
	var amount float64
	for _, r := range rows {
		switch {
		case r.Pct > 0:
			up++
		case r.Pct < 0:
			down++
		default:
			flat++
		}
		if r.Pct >= 9.8 {
			limitUp++
		}
		if r.Pct <= -9.8 {
			limitDown++
		}
		amount += r.Amount
	}
	s := MarketDailyStat{Date: date, Up: up, Down: down, Flat: flat, LimitUp: limitUp, LimitDown: limitDown,
		Broken: old.Broken, Amount: amount, Temperature: old.Temperature}
	return d.saveMarketDailyJSON(s, time.Now().Format("2006-01-02 15:04:05"))
}