package store

import (
	"aiguling/pkg/model"
)

// LoadBarsForCodes 读取指定股票最近 count 根日线（按日期升序）。
func (d *DB) LoadBarsForCodes(codes []string, count int) map[string][]model.Bar {
	out := map[string][]model.Bar{}
	if count <= 0 {
		count = 400
	}
	for _, code := range codes {
		rows, err := d.db.Query(`SELECT trade_date,open,high,low,close,volume FROM market_daily WHERE code=? ORDER BY trade_date DESC LIMIT ?`, code, count)
		if err != nil {
			continue
		}
		var bars []model.Bar
		for rows.Next() {
			var b model.Bar
			var vol float64
			if rows.Scan(&b.Date, &b.Open, &b.High, &b.Low, &b.Close, &vol) == nil {
				b.Volume = int64(vol)
				bars = append(bars, b)
			}
		}
		rows.Close()
		// 反转为升序，回测按时间推进。
		for i, j := 0, len(bars)-1; i < j; i, j = i+1, j-1 {
			bars[i], bars[j] = bars[j], bars[i]
		}
		if len(bars) > 0 {
			out[code] = bars
		}
	}
	return out
}
