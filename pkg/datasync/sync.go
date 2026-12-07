// Package datasync 负责把真实 A 股日线/交易日历/公司行为落库，保证回测与结算口径一致。
package datasync

import (
	"log"
	"strings"
	"time"

	"aiguling/pkg/gateway"
	"aiguling/pkg/model"
	"aiguling/pkg/source"
	"aiguling/pkg/store"
)

// SyncBars 同步候选池日线（前复权）与证券主数据。
// 落库 source 使用本次实际命中的图表源，而不是固定写死 tencent-qfq。
func SyncBars(db *store.DB, gw *gateway.Gateway, codes []string, days int) (int, int) {
	if days <= 0 {
		days = 250
	}
	total, failed := 0, 0
	for _, code := range codes {
		bars, sourceName, _, err := gw.GetChart(code, source.PeriodDay, days)
		if err != nil || len(bars) == 0 {
			failed++
			continue
		}
		sourceName = strings.TrimSpace(sourceName)
		if sourceName == "" {
			sourceName = "unknown"
		}
		if !strings.HasSuffix(sourceName, "-qfq") {
			sourceName += "-qfq"
		}
		out := make([]model.DailyBar, 0, len(bars))
		for _, b := range bars {
			out = append(out, model.DailyBar{
				Code: code, Date: b.Date, Open: b.Open, High: b.High, Low: b.Low,
				Close: b.Close, Volume: float64(b.Volume), AdjFactor: 1, Source: sourceName,
			})
		}
		if err := db.UpsertDailyBars(out); err != nil {
			failed++
			continue
		}
		last := bars[len(bars)-1]
		limit := 0.10
		switch {
		case len(code) > 3 && (code[:4] == "sz30" || code[:4] == "sh68"):
			limit = 0.20
		case len(code) > 3 && code[:4] == "bj":
			limit = 0.30
		}
		_ = db.UpsertStockMeta(model.StockMeta{
			Code: code, Name: "", Board: boardOf(code), LimitPct: limit,
			Status: "normal",
		})
		_ = last
		total += len(out)
		time.Sleep(80 * time.Millisecond) // 温和限速，避免被源站限流
	}
	return total, failed
}

// SyncCalendar 用上证指数日线生成真实交易日历
func SyncCalendar(db *store.DB, gw *gateway.Gateway) int {
	bars, err := gw.GetBars("sh000001", 400)
	if err != nil || len(bars) == 0 {
		log.Printf("[datasync] 交易日历同步失败: %v", err)
		return 0
	}
	n := 0
	for _, b := range bars {
		if err := db.SetCalendar(b.Date, true, "sse"); err == nil {
			n++
		}
	}
	return n
}

// ApplyActions 应用当日除权除息（现金分红 / 送转股），返回现金变动。
// 同一用户同一股票的同一除权日只应用一次（corporate_applied 幂等）。
func ApplyActions(db *store.DB, uid int64, us store.Store, acct *model.Account, date string) float64 {
	acts := db.DueCorporateActions(date)
	if len(acts) == 0 {
		return 0
	}
	type merged struct {
		cash  float64
		ratio float64
	}
	byCode := map[string]merged{}
	for _, a := range acts {
		m := byCode[a.Code]
		m.cash += a.CashPerShare
		m.ratio += a.ShareRatio
		byCode[a.Code] = m
	}
	cashDelta := 0.0
	changed := false
	for i := range acct.Positions {
		p := &acct.Positions[i]
		m, ok := byCode[p.Code]
		if !ok {
			continue
		}
		if !db.MarkCorporateApplied(uid, p.Code, date) {
			continue // 已应用过，避免重复分红/送转
		}
		if m.cash > 0 {
			amt := float64(p.Shares) * m.cash
			acct.Cash += amt
			cashDelta += amt
			changed = true
		}
		if m.ratio > 0 {
			add := int(float64(p.Shares) * m.ratio)
			if add > 0 {
				oldCost := p.AvgCost * float64(p.Shares)
				p.Shares += add
				p.AvgCost = oldCost / float64(p.Shares) // 送转后成本摊薄
				changed = true
			}
		}
	}
	if changed {
		_ = us.SaveAccount(acct)
	}
	return cashDelta
}

func boardOf(code string) string {
	if len(code) < 4 {
		return "main"
	}
	switch code[:4] {
	case "sz30":
		return "gem"
	case "sh68":
		return "star"
	}
	if code[:2] == "bj" {
		return "bse"
	}
	return "main"
}
