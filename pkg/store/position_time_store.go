package store

import "time"

// PositionBuyTime 反推当前持仓周期的首笔买入成交时间：
// 从最新成交向前逆推，卖出入账增加“此前持股”，买入冲减，剩余持股归零的那笔买入即本周期开仓时间。
// 这样即使同一天清仓后重新买入，也能拿到当前持仓真正对应的首笔买入时间。
func (u *UserStore) PositionBuyTime(code string, currentShares int) string {
	if u == nil || u.db == nil || u.db.db == nil || code == "" || currentShares <= 0 {
		return ""
	}
	rows, err := u.db.db.Query(`
		SELECT time, side, shares FROM trades
		WHERE user_id=? AND code=?
		ORDER BY time DESC, id DESC LIMIT 2000`, u.uid, code)
	if err != nil {
		return ""
	}
	defer rows.Close()
	rem := currentShares
	for rows.Next() {
		var ts, side string
		var shares int
		if err := rows.Scan(&ts, &side, &shares); err != nil || shares <= 0 {
			continue
		}
		switch side {
		case "sell":
			rem += shares
		case "buy":
			rem -= shares
			if rem <= 0 {
				if t, ok := parseTimeText(ts); ok {
					return t
				}
				return ts
			}
		}
	}
	return ""
}

// parseTimeText 把成交时间规整为 YYYY-MM-DD HH:MM:SS，兼容 SQLite 中已有的多种时间写法。
func parseTimeText(ts string) (string, bool) {
	if ts == "" {
		return "", false
	}
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02T15:04:05", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, ts, time.Local); err == nil {
			return t.Local().Format("2006-01-02 15:04:05"), true
		}
	}
	if len(ts) >= 16 {
		return ts[:16], true
	}
	return ts, true
}
