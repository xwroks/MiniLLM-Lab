package store

import (
	"fmt"
	"time"
)

// AttributionRow 是单个来源/策略（或单个标的）的成交归因。
type AttributionRow struct {
	Actor       string  `json:"actor"`
	StrategyID  string  `json:"strategy_id"`
	Code        string  `json:"code,omitempty"`
	Name        string  `json:"name,omitempty"`
	Trades      int     `json:"trades"`
	BuyAmount   float64 `json:"buy_amount"`
	SellAmount  float64 `json:"sell_amount"`
	Fees        float64 `json:"fees"`
	RealizedPnL float64 `json:"realized_pnl"`
	WinTrades   int     `json:"win_trades"`
	SellTrades  int     `json:"sell_trades"`
	WinRate     float64 `json:"win_rate"`
}

// AttributionReport 是归因报表。
type AttributionReport struct {
	Days    int              `json:"days"`
	Since   string           `json:"since"`
	Summary []AttributionRow `json:"summary"`
	ByCode  []AttributionRow `json:"by_code"`
	Totals  AttributionRow   `json:"totals"`
	Note    string           `json:"note,omitempty"`
}

const attributionSelect = `SELECT
	COALESCE(NULLIF(actor,''),'human') AS actor,
	COALESCE(NULLIF(strategy_id,''),'-') AS strategy_id,
	COUNT(1) AS trades,
	COALESCE(SUM(CASE WHEN side='buy' THEN amount ELSE 0 END),0) AS buy_amount,
	COALESCE(SUM(CASE WHEN side='sell' THEN amount ELSE 0 END),0) AS sell_amount,
	COALESCE(SUM(commission+stamp_tax+COALESCE(transfer_fee,0)),0) AS fees,
	COALESCE(SUM(CASE WHEN side='sell' THEN COALESCE(realized_pnl,0) ELSE 0 END),0) AS realized_pnl,
	COALESCE(SUM(CASE WHEN side='sell' AND COALESCE(realized_pnl,0)>0 THEN 1 ELSE 0 END),0) AS win_trades,
	COALESCE(SUM(CASE WHEN side='sell' THEN 1 ELSE 0 END),0) AS sell_trades
	FROM trades WHERE time>=?`

const attributionCodeSelect = `SELECT
	COALESCE(NULLIF(actor,''),'human') AS actor,
	COALESCE(NULLIF(strategy_id,''),'-') AS strategy_id,
	code,
	name,
	COUNT(1) AS trades,
	COALESCE(SUM(CASE WHEN side='buy' THEN amount ELSE 0 END),0) AS buy_amount,
	COALESCE(SUM(CASE WHEN side='sell' THEN amount ELSE 0 END),0) AS sell_amount,
	COALESCE(SUM(commission+stamp_tax+COALESCE(transfer_fee,0)),0) AS fees,
	COALESCE(SUM(CASE WHEN side='sell' THEN COALESCE(realized_pnl,0) ELSE 0 END),0) AS realized_pnl,
	COALESCE(SUM(CASE WHEN side='sell' AND COALESCE(realized_pnl,0)>0 THEN 1 ELSE 0 END),0) AS win_trades,
	COALESCE(SUM(CASE WHEN side='sell' THEN 1 ELSE 0 END),0) AS sell_trades
	FROM trades WHERE time>=?`

// Attribution 返回指定用户近 days 天的成交归因。
func (d *DB) Attribution(uid int64, days int) (*AttributionReport, error) {
	if days <= 0 || days > 365 {
		days = 30
	}
	since := time.Now().AddDate(0, 0, -days).Format(time.RFC3339)
	report := &AttributionReport{Days: days, Since: since}
	args := []any{since, uid}

	summary, err := d.attributionRows(attributionSelect+` AND user_id=? GROUP BY actor,strategy_id ORDER BY realized_pnl DESC`, false, args...)
	if err != nil {
		return nil, err
	}
	byCode, err := d.attributionRows(attributionCodeSelect+` AND user_id=? GROUP BY actor,strategy_id,code,name ORDER BY realized_pnl DESC LIMIT 200`, true, args...)
	if err != nil {
		return nil, err
	}
	report.Summary = summary
	report.ByCode = byCode
	report.Totals = attributionTotals(summary)
	report.Note = "已实现盈亏仅统计 v6.2 之后成交；历史成交无成本批次，按 0 计。"
	return report, nil
}

// AdminAttribution 返回全平台近 days 天的成交归因，按会员过滤。
func (d *DB) AdminAttribution(days int) (*AttributionReport, error) {
	if days <= 0 || days > 365 {
		days = 30
	}
	since := time.Now().AddDate(0, 0, -days).Format(time.RFC3339)
	report := &AttributionReport{Days: days, Since: since}
	base := attributionSelect + ` AND user_id IN (SELECT id FROM users WHERE role='member' AND status<>'deleted')`

	summary, err := d.attributionRows(base+` GROUP BY actor,strategy_id ORDER BY realized_pnl DESC`, false, since)
	if err != nil {
		return nil, err
	}
	byCode, err := d.attributionRows(attributionCodeSelect+` AND user_id IN (SELECT id FROM users WHERE role='member' AND status<>'deleted') GROUP BY actor,strategy_id,code,name ORDER BY realized_pnl DESC LIMIT 300`, true, since)
	if err != nil {
		return nil, err
	}
	report.Summary = summary
	report.ByCode = byCode
	report.Totals = attributionTotals(summary)
	report.Note = "仅统计会员成交；已实现盈亏自 v6.2 起计入，历史成交按 0 计。"
	return report, nil
}

func (d *DB) attributionRows(q string, withCode bool, args ...any) ([]AttributionRow, error) {
	rows, err := d.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AttributionRow, 0, 16)
	for rows.Next() {
		var r AttributionRow
		var err error
		if withCode {
			err = rows.Scan(&r.Actor, &r.StrategyID, &r.Code, &r.Name, &r.Trades, &r.BuyAmount, &r.SellAmount, &r.Fees,
				&r.RealizedPnL, &r.WinTrades, &r.SellTrades)
		} else {
			err = rows.Scan(&r.Actor, &r.StrategyID, &r.Trades, &r.BuyAmount, &r.SellAmount, &r.Fees,
				&r.RealizedPnL, &r.WinTrades, &r.SellTrades)
		}
		if err != nil {
			return nil, err
		}
		r.WinRate = 0
		if r.SellTrades > 0 {
			r.WinRate = float64(r.WinTrades) / float64(r.SellTrades) * 100
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func attributionTotals(rows []AttributionRow) AttributionRow {
	var t AttributionRow
	t.Actor = "合计"
	t.StrategyID = "-"
	for _, r := range rows {
		t.Trades += r.Trades
		t.BuyAmount += r.BuyAmount
		t.SellAmount += r.SellAmount
		t.Fees += r.Fees
		t.RealizedPnL += r.RealizedPnL
		t.WinTrades += r.WinTrades
		t.SellTrades += r.SellTrades
	}
	if t.SellTrades > 0 {
		t.WinRate = float64(t.WinTrades) / float64(t.SellTrades) * 100
	}
	return t
}

// AttributionCSV 返回归因明细 CSV 文本。
func (r *AttributionReport) AttributionCSV() string {
	out := "actor,strategy_id,code,name,trades,buy_amount,sell_amount,fees,realized_pnl,win_trades,sell_trades,win_rate\n"
	for _, x := range r.ByCode {
		out += fmt.Sprintf("%s,%s,%s,%s,%d,%.2f,%.2f,%.2f,%.2f,%d,%d,%.2f\n",
			csvEscape(x.Actor), csvEscape(x.StrategyID), csvEscape(x.Code), csvEscape(x.Name),
			x.Trades, x.BuyAmount, x.SellAmount, x.Fees, x.RealizedPnL, x.WinTrades, x.SellTrades, x.WinRate)
	}
	return out
}

func csvEscape(s string) string {
	if s == "" {
		return ""
	}
	need := false
	for _, c := range s {
		if c == ',' || c == '"' || c == '\n' || c == '\r' {
			need = true
			break
		}
	}
	if !need {
		return s
	}
	out := `"`
	for _, c := range s {
		if c == '"' {
			out += `""`
		} else {
			out += string(c)
		}
	}
	return out + `"`
}
