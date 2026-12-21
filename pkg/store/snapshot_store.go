package store

import (
	"encoding/json"
	"fmt"
	"time"
)

// MarketSnapshotRow 是每日收盘全市场快照的一行。
type MarketSnapshotRow struct {
	Code      string
	Name      string
	Close     float64
	PrevClose float64
	Pct       float64
	Amount    float64
	TotalCap  float64
	FloatCap  float64
	Turnover  float64
	PE        float64
	Industry  string
}

// SaveMarketSnapshot 幂等写入某日全市场快照；同 (date, code) 重复写入覆盖。
func (d *DB) SaveMarketSnapshot(date string, rows []MarketSnapshotRow) (int, error) {
	if date == "" {
		return 0, fmt.Errorf("date 不能为空")
	}
	if len(rows) == 0 {
		return 0, nil
	}
	tx, err := d.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT INTO market_daily
		(trade_date,code,name,close,prev_close,pct,amount,total_cap,float_cap,turnover,pe,industry)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(trade_date,code) DO UPDATE SET
		name=excluded.name, close=excluded.close, prev_close=excluded.prev_close,
		pct=excluded.pct, amount=excluded.amount, total_cap=excluded.total_cap,
		float_cap=excluded.float_cap, turnover=excluded.turnover, pe=excluded.pe,
		industry=excluded.industry`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	written := 0
	for _, r := range rows {
		if r.Code == "" {
			continue
		}
		if _, err := stmt.Exec(date, r.Code, r.Name, r.Close, r.PrevClose, r.Pct, r.Amount,
			r.TotalCap, r.FloatCap, r.Turnover, r.PE, r.Industry); err != nil {
			return written, err
		}
		written++
	}
	if err := tx.Commit(); err != nil {
		return written, err
	}
	return written, nil
}

// MarketSnapshot 读取某日全市场快照。
func (d *DB) MarketSnapshot(date string) ([]MarketSnapshotRow, error) {
	rows, err := d.db.Query(`SELECT code,name,close,prev_close,pct,amount,total_cap,float_cap,turnover,pe,industry
		FROM market_daily WHERE trade_date=? ORDER BY code`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []MarketSnapshotRow
	for rows.Next() {
		var r MarketSnapshotRow
		if err := rows.Scan(&r.Code, &r.Name, &r.Close, &r.PrevClose, &r.Pct, &r.Amount,
			&r.TotalCap, &r.FloatCap, &r.Turnover, &r.PE, &r.Industry); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// MarketSnapshotCount 返回某日快照条数，用于健康检查。
func (d *DB) MarketSnapshotCount(date string) (int, error) {
	var n int
	err := d.db.QueryRow(`SELECT COUNT(1) FROM market_daily WHERE trade_date=?`, date).Scan(&n)
	return n, err
}

// PruneMarketSnapshots 删除 before 之前（不含）的快照，返回删除行数。
func (d *DB) PruneMarketSnapshots(before string) (int, error) {
	res, err := d.db.Exec(`DELETE FROM market_daily WHERE trade_date < ?`, before)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// SourceAuditRow 是一条跨源对账差异。
type SourceAuditRow struct {
	Date   string
	Code   string
	Field  string
	Ours   float64
	Theirs float64
	Diff   float64
}

// SaveSourceAudit 幂等写入对账差异。
func (d *DB) SaveSourceAudit(rows []SourceAuditRow) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	tx, err := d.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	now := time.Now().Format("2006-01-02 15:04:05")
	n := 0
	for _, r := range rows {
		key := r.Code + "|" + r.Field
		if _, err := tx.Exec(`DELETE FROM events WHERE namespace='source' AND kind='audit' AND biz_date=? AND dedupe_key=?`, r.Date, key); err != nil {
			return n, err
		}
		data, _ := json.Marshal(map[string]any{"code": r.Code, "field": r.Field, "ours": r.Ours, "theirs": r.Theirs, "diff": r.Diff})
		if _, err := tx.Exec(`INSERT INTO events(namespace,kind,biz_date,dedupe_key,payload_json,created_at,updated_at) VALUES('source','audit',?,?,?,?,?)`,
			r.Date, key, string(data), now, now); err != nil {
			return n, err
		}
		n++
	}
	if err := tx.Commit(); err != nil {
		return n, err
	}
	return n, nil
}

// SourceAuditSummary 返回某日对账概况：差异条数与涉及标的数。
func (d *DB) SourceAuditSummary(date string) (rows int, codes int, err error) {
	qrows, err := d.db.Query(`SELECT COALESCE(payload_json,'{}') FROM events WHERE namespace='source' AND kind='audit' AND biz_date=?`, date)
	if err != nil {
		return 0, 0, err
	}
	defer qrows.Close()
	seen := map[string]bool{}
	for qrows.Next() {
		var raw string
		if qrows.Scan(&raw) != nil {
			continue
		}
		rows++
		var v struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal([]byte(raw), &v)
		if v.Code != "" {
			seen[v.Code] = true
		}
	}
	if err := qrows.Err(); err != nil {
		return rows, len(seen), err
	}
	return rows, len(seen), nil
}
