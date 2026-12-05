package store

import (
	"aiguling/pkg/model"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"
)

// MigrateJSONToSQLite 一次性迁移：将历史 JSON 数据文件（account.json /
// ledger.json / trades.json）导入 SQLite。仅当 SQLite 对应表为空时执行，
// 导入成功后把 JSON 文件重命名为 *.migrated.bak 防止重复导入。
//
// 目录参数 dir 为数据目录（如 "data"），幂等可重复调用。
func MigrateJSONToSQLite(db *DB, dir string) {
	st := db.User(1)
	// 账户
	acctPath := filepath.Join(dir, "account.json")
	if data, err := os.ReadFile(acctPath); err == nil {
		var acct model.Account
		if err := json.Unmarshal(data, &acct); err == nil {
			if acct.Positions == nil {
				acct.Positions = []model.Position{}
			}
			// 仅当 SQLite 中账户为空（从未有数据）时导入
			cur, _ := st.LoadAccount()
			if cur.InvestedCapital == 0 && cur.Cash == 0 && len(cur.Positions) == 0 &&
				(acct.Cash > 0 || acct.InvestedCapital > 0 || len(acct.Positions) > 0) {
				if acct.CreatedAt.IsZero() {
					acct.CreatedAt = time.Now()
				}
				if err := st.SaveAccount(&acct); err != nil {
					log.Printf("[迁移] 账户导入失败: %v", err)
				} else {
					log.Printf("[迁移] 已从 %s 导入账户（现金 %.2f，持仓 %d 只）",
						acctPath, acct.Cash, len(acct.Positions))
					backup(acctPath)
				}
			}
		}
	}

	// 账本
	ledgerPath := filepath.Join(dir, "ledger.json")
	if data, err := os.ReadFile(ledgerPath); err == nil {
		var raw struct {
			Days []model.LedgerDay `json:"days"`
		}
		if err := json.Unmarshal(data, &raw); err == nil && len(raw.Days) > 0 {
			if len(st.RecentDays(1)) == 0 {
				imported := 0
				for _, d := range raw.Days {
					// 重建当日资产快照：需要 account 级联写入，
					// 简化处理：仅当能构造出 Account 时记录。
					acct := &model.Account{
						Cash:      d.Cash,
						Positions: []model.Position{},
						TotalCost: d.TotalAssets,
					}
					// 从 trades_json 反推持仓数不可靠，用账本记录的 positions 数
					// 占位空持仓，仅保留资产快照语义
					if err := st.RecordDayAt(acct, d.Date, d.DayProfit, d.DayProfitPct, d.Trades); err == nil {
						imported++
					}
				}
				if imported > 0 {
					log.Printf("[迁移] 已从 %s 导入 %d 天账本记录", ledgerPath, imported)
					backup(ledgerPath)
				}
			}
		}
	}

	// 交易历史
	tradesPath := filepath.Join(dir, "trades.json")
	if data, err := os.ReadFile(tradesPath); err == nil {
		var trades []model.Trade
		if err := json.Unmarshal(data, &trades); err == nil && len(trades) > 0 {
			existing, _ := st.LoadTrades()
			if len(existing) == 0 {
				if err := st.AppendTrades(trades); err != nil {
					log.Printf("[迁移] 交易历史导入失败: %v", err)
				} else {
					log.Printf("[迁移] 已从 %s 导入 %d 笔交易", tradesPath, len(trades))
					backup(tradesPath)
				}
			}
		}
	}
}

// backup 将已迁移的文件重命名为 .migrated.bak
func backup(path string) {
	bak := path + ".migrated.bak"
	if err := os.Rename(path, bak); err == nil {
		log.Printf("[迁移] 原文件已备份为 %s", bak)
	}
}
