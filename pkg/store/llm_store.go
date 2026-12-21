package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// LLMSpend 返回某 scope 在指定日期的累计模型消费（USD）。
func (d *DB) LLMSpend(scope, day string) (float64, error) {
	var raw string
	err := d.db.QueryRow(`SELECT data_json FROM app_state WHERE namespace='llm_budget' AND owner_id=0 AND bucket_date=? AND ref_key=? AND item_key=''`, day, scope).Scan(&raw)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var doc struct{ SpentUSD float64 `json:"spent_usd"` }
	_ = json.Unmarshal([]byte(raw), &doc)
	return doc.SpentUSD, nil
}

// SaveLLMSpend 覆盖写入某 scope 当天的累计模型消费（USD）。
func (d *DB) SaveLLMSpend(scope, day string, spent float64) error {
	return d.withLLMBudgetTx(context.Background(), func(conn *sql.Conn) error {
		row, _, err := loadLLMBudgetRow(context.Background(), conn, scope, day)
		if err != nil {
			return err
		}
		row.SpentUSD = spent
		return saveLLMBudgetRow(context.Background(), conn, row, time.Now())
	})
}
