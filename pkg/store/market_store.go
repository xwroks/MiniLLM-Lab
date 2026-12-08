package store

import "time"

// MarketDailyStat 是市场每日宽度与情绪统计。
type MarketDailyStat struct {
	Date        string
	Up          int
	Down        int
	Flat        int
	LimitUp     int
	LimitDown   int
	Broken      int
	Amount      float64
	Temperature int
}

// SaveMarketDaily 幂等写入当日统计；同日多次刷新会覆盖为最新值。
func (d *DB) SaveMarketDaily(s MarketDailyStat) error {
	if s.Date == "" {
		s.Date = time.Now().Format("2006-01-02")
	}
	_, err := d.db.Exec(`INSERT INTO market_daily_stats
		(date,up,down,flat,limit_up,limit_down,broken,amount,temperature,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(date) DO UPDATE SET
		up=excluded.up,down=excluded.down,flat=excluded.flat,
		limit_up=excluded.limit_up,limit_down=excluded.limit_down,broken=excluded.broken,
		amount=excluded.amount,temperature=excluded.temperature,created_at=excluded.created_at`,
		s.Date, s.Up, s.Down, s.Flat, s.LimitUp, s.LimitDown, s.Broken, s.Amount, s.Temperature,
		time.Now().Format("2006-01-02 15:04:05"))
	return err
}

// PreviousMarketDaily 返回今天之前最近一个交易日的统计。
func (d *DB) PreviousMarketDaily() (MarketDailyStat, bool) {
	today := time.Now().Format("2006-01-02")
	var s MarketDailyStat
	err := d.db.QueryRow(`SELECT date,up,down,flat,limit_up,limit_down,broken,amount,temperature
		FROM market_daily_stats WHERE date < ? ORDER BY date DESC LIMIT 1`, today).
		Scan(&s.Date, &s.Up, &s.Down, &s.Flat, &s.LimitUp, &s.LimitDown, &s.Broken, &s.Amount, &s.Temperature)
	if err != nil {
		return MarketDailyStat{}, false
	}
	return s, true
}
