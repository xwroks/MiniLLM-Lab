package store

import (
	"database/sql"
	"time"
)

// LLMSpend 返回某 scope 在指定日期的累计模型消费（USD）。
func (d *DB) LLMSpend(scope, day string) (float64, error) {
	var spent float64
	err := d.db.QueryRow(`SELECT spent_usd FROM llm_budgets WHERE scope=? AND day=?`, scope, day).Scan(&spent)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return spent, err
}

// SaveLLMSpend 覆盖写入某 scope 当天的累计模型消费（USD）。
func (d *DB) SaveLLMSpend(scope, day string, spent float64) error {
	_, err := d.db.Exec(`INSERT INTO llm_budgets(scope, day, spent_usd, reservations_json, updated_at)
		VALUES(?,?,?,'[]',?)
		ON CONFLICT(scope, day) DO UPDATE SET
			spent_usd=excluded.spent_usd, updated_at=excluded.updated_at`,
		scope, day, spent, time.Now().Format(time.RFC3339))
	return err
}
