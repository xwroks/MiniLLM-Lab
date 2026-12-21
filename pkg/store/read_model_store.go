package store

import (
	"database/sql"
	"encoding/json"
	"sort"
	"strings"
	"time"
)

// MarketSectorRow 是行业/概念板块日度读模型的一行，存放在 read_models(scope=sector)。
type MarketSectorRow struct {
	Date         string  `json:"date"`
	Kind         string  `json:"kind"`
	Name         string  `json:"name"`
	Pct          float64 `json:"pct"`
	Amount       float64 `json:"amount"`
	MainInflow   float64 `json:"main_inflow"`
	Up           int     `json:"up"`
	Down         int     `json:"down"`
	Count        int     `json:"count"`
	Leader       string  `json:"leader"`
	LeaderCode   string  `json:"leader_code"`
	LeaderPct    float64 `json:"leader_pct"`
	SecondLeader string  `json:"second_leader"`
	SecondCode   string  `json:"second_code"`
}

// SaveMarketSectorDaily 按日期+板块类型覆盖写入板块日度读模型。
func (d *DB) SaveMarketSectorDaily(date, kind string, rows []MarketSectorRow) error {
	if kind != "concept" {
		kind = "industry"
	}
	if date == "" || len(rows) == 0 {
		return nil
	}
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM app_state WHERE namespace='read.sector' AND owner_id=0 AND bucket_date=? AND ref_key LIKE ?`, date, kind+"|%"); err != nil {
		_ = tx.Rollback()
		return err
	}
	now := time.Now().Format(time.RFC3339)
	for _, r := range rows {
		if r.Name == "" {
			continue
		}
		r.Date, r.Kind = date, kind
		raw, _ := json.Marshal(r)
		if _, err := tx.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at)
				VALUES('read.sector',0,?,?,'',?,?,?)
				ON CONFLICT(namespace,owner_id,bucket_date,ref_key,item_key) DO UPDATE SET data_json=excluded.data_json,updated_at=excluded.updated_at`,
			date, kind+"|"+r.Name, string(raw), now, now); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// MarketSectorDailyLatest 读取某类板块最新一个交易日的读模型。
func (d *DB) MarketSectorDailyLatest(kind string) (string, []MarketSectorRow, bool) {
	if kind != "concept" {
		kind = "industry"
	}
	var date sql.NullString
	if err := d.db.QueryRow(`SELECT MAX(bucket_date) FROM app_state WHERE namespace='read.sector' AND owner_id=0 AND ref_key LIKE ?`, kind+"|%").Scan(&date); err != nil || !date.Valid || date.String == "" {
		return "", nil, false
	}
	rows, err := d.db.Query(`SELECT data_json FROM app_state WHERE namespace='read.sector' AND owner_id=0 AND bucket_date=? AND ref_key LIKE ?`, date.String, kind+"|%")
	if err != nil {
		return "", nil, false
	}
	defer rows.Close()
	out := make([]MarketSectorRow, 0, 64)
	for rows.Next() {
		var raw string
		if rows.Scan(&raw) != nil {
			continue
		}
		var r MarketSectorRow
		if json.Unmarshal([]byte(raw), &r) == nil && r.Name != "" {
			if r.Date == "" {
				r.Date = date.String
			}
			if r.Kind == "" {
				r.Kind = kind
			}
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return "", nil, false
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Pct == out[j].Pct {
			return strings.Compare(out[i].Name, out[j].Name) < 0
		}
		return out[i].Pct > out[j].Pct
	})
	return date.String, out, true
}