package store

import (
	"database/sql"
	"fmt"
)

// applyMySQLMergeRankingsAnd2FA 将 32 表收敛到 30 表：
//   - daily_rankings 合并进 ledger：两者同为用户+日粒度，ledger 已保存资产快照；
//     榜单指标写入同一行的 prev_equity/net_flow/day_return/rank_day_pnl/trades_count/rank/abnormal。
//   - admin_2fa 合并进 users：管理员 TOTP 配置为 1:1 附属字段，随用户行读写。
func applyMySQLMergeRankingsAnd2FA(db *sql.DB) error {
	if mysqlTableExists(db, "daily_rankings") {
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin merge daily_rankings: %w", err)
		}
		if _, err := tx.Exec("UPDATE ledger l JOIN daily_rankings r ON r.user_id=l.user_id AND r.date=l.date " +
			"SET l.prev_equity=r.prev_equity, l.net_flow=r.net_flow, l.day_return=r.day_return, " +
			"l.rank_day_pnl=r.day_pnl, l.trades_count=r.trades_count, l.`rank`=r.`rank`, l.abnormal=r.abnormal"); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("copy daily_rankings into ledger: %w", err)
		}
		if _, err := tx.Exec("INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json," +
			"prev_equity,net_flow,day_return,rank_day_pnl,trades_count,`rank`,abnormal) " +
			"SELECT r.user_id,r.date,r.equity,0,0,r.day_pnl,r.day_return/100,'[]'," +
			"r.prev_equity,r.net_flow,r.day_return,r.day_pnl,r.trades_count,r.`rank`,r.abnormal " +
			"FROM daily_rankings r LEFT JOIN ledger l ON l.user_id=r.user_id AND l.date=r.date WHERE l.id IS NULL"); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("insert missing rankings into ledger: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit merge daily_rankings: %w", err)
		}
		if _, err := db.Exec("DROP TABLE daily_rankings"); err != nil {
			return fmt.Errorf("drop daily_rankings: %w", err)
		}
	}

	if mysqlTableExists(db, "admin_2fa") {
		if _, err := db.Exec("UPDATE users u JOIN admin_2fa a ON a.user_id=u.id " +
			"SET u.totp_secret=a.secret, u.totp_enabled=a.enabled, " +
			"u.totp_updated_at=a.updated_at, u.totp_recovery_codes_json=a.recovery_codes_json"); err != nil {
			return fmt.Errorf("copy admin_2fa into users: %w", err)
		}
		if _, err := db.Exec("DROP TABLE admin_2fa"); err != nil {
			return fmt.Errorf("drop admin_2fa: %w", err)
		}
	}
	return nil
}
