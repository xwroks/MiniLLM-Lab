package store

import (
	"sort"
	"time"

	"aiguling/pkg/model"
)

// OpsHealth 汇总用户视角的运行健康度：库、行情源、调度、LLM、执行链、影子组合。
// 只读，不做修复；管理端与用户端可共用。
func (d *DB) OpsHealth(uid int64) map[string]any {
	out := map[string]any{}
	out["db_ok"] = d.db.Ping() == nil
	out["server_time"] = time.Now().Format(time.RFC3339)

	var orders, trades, shadows int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM orders WHERE user_id=?`, uid).Scan(&orders)
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM trades WHERE user_id=?`, uid).Scan(&trades)
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM shadow_portfolios WHERE user_id=?`, uid).Scan(&shadows)
	var lastOrder string
	_ = d.db.QueryRow(`SELECT COALESCE(MAX(created_at),'') FROM orders WHERE user_id=?`, uid).Scan(&lastOrder)
	out["orders"] = orders
	out["trades"] = trades
	out["shadow_portfolios"] = shadows
	out["last_order_at"] = lastOrder

	var running, stale int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM auto_runs WHERE user_id=? AND status='running'`, uid).Scan(&running)
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM auto_runs WHERE user_id=? AND status='stale'`, uid).Scan(&stale)
	out["runs_running"] = running
	out["runs_stale"] = stale

	var runID int64
	var hb, owner, started string
	if err := d.db.QueryRow(`SELECT id, COALESCE(heartbeat_at,''), COALESCE(lease_owner,''), COALESCE(started_at,'')
		FROM auto_runs WHERE user_id=? AND status='running' ORDER BY id DESC LIMIT 1`, uid).
		Scan(&runID, &hb, &owner, &started); err == nil {
		out["current_run"] = map[string]any{"id": runID, "heartbeat_at": hb, "lease_owner": owner, "started_at": started}
	}

	// LLM 近 50 次调用的失败率与延迟分位（粗口径，用于熔断观察）。
	traces := d.LoadAITraces(uid, 50)
	fails := 0
	var sum int64
	var max int64
	for _, t := range traces {
		if t.Fallback != "" {
			fails++
		}
		sum += t.LatencyMS
		if t.LatencyMS > max {
			max = t.LatencyMS
		}
	}
	avg := int64(0)
	if len(traces) > 0 {
		avg = sum / int64(len(traces))
	}
	out["llm"] = map[string]any{
		"samples": len(traces), "fallbacks": fails, "avg_latency_ms": avg, "max_latency_ms": max,
	}

	// 行情源健康（最近一次巡检）。
	checks := d.ListSourceHealthChecks(10)
	list := make([]map[string]any, 0, len(checks))
	for _, c := range checks {
		list = append(list, map[string]any{
			"source": c.SourceID, "health": c.Health, "ok": c.Health == "ok", "latency_ms": c.LatencyMS,
			"checked_at": c.CheckedAt, "error": c.Error,
		})
	}
	out["market_sources"] = list
	return out
}

// WeeklyReview 基于交易日志做周度反思：本周胜率、盈亏、持有周期、MFE 捕获率与主要退出原因。
func (u *UserStore) WeeklyReview() (map[string]any, error) {
	list, err := u.ListJournal(300)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	weekAgo := now.AddDate(0, 0, -7)
	prevAgo := now.AddDate(0, 0, -14)
	type cell struct {
		wins, losses int
		pnl, mfe     float64
		days         int
	}
	var cur, prev cell
	reasons := map[string]int{}
	for _, e := range list {
		if e.Side != "sell" {
			continue
		}
		var c *cell
		switch {
		case e.CreatedAt.After(weekAgo):
			c = &cur
		case e.CreatedAt.After(prevAgo):
			c = &prev
		default:
			continue
		}
		c.pnl += e.PnL
		c.days += e.HoldDays
		if e.MFE > 0 {
			c.mfe += e.MFE
		}
		switch {
		case e.PnL > 0:
			c.wins++
		case e.PnL < 0:
			c.losses++
		}
		if c == &cur && e.ExitReason != "" {
			reasons[e.ExitReason]++
		}
	}
	pack := func(c cell, n int) map[string]any {
		out := map[string]any{"trades": n, "pnl": round2(c.pnl), "avg_hold_days": 0}
		if n > 0 {
			out["avg_hold_days"] = round2(float64(c.days) / float64(n))
		}
		wl := c.wins + c.losses
		out["win_rate"] = 0.0
		if wl > 0 {
			out["win_rate"] = round2(float64(c.wins) / float64(wl) * 100)
		}
		out["profit_factor"] = 0.0
		if c.pnl < 0 && c.mfe > 0 {
			out["profit_factor"] = round2(c.mfe)
		}
		return out
	}
	top := make([]ReasonRow, 0, len(reasons))
	for r, n := range reasons {
		top = append(top, ReasonRow{r, n})
	}
	sort.Slice(top, func(i, j int) bool { return top[i].Count > top[j].Count })
	if len(top) > 5 {
		top = top[:5]
	}
	return map[string]any{
		"week": pack(cur, cur.wins+cur.losses), "prev_week": pack(prev, prev.wins+prev.losses),
		"top_exit_reasons": top,
		"advice":           weeklyAdvice(cur.wins+cur.losses, cur.pnl, top),
	}, nil
}

// ReasonRow 是周度反思里的退出原因计数。
type ReasonRow struct {
	Reason string `json:"reason"`
	Count  int    `json:"count"`
}

func weeklyAdvice(n int, pnl float64, top []ReasonRow) []string {
	if n == 0 {
		return []string{"本周没有已平仓样本，先保证执行链持续产生成交，再谈策略优劣。"}
	}
	var out []string
	if pnl < 0 {
		out = append(out, "本周整体亏损：先压缩单笔风险预算与同时持仓数，再恢复进攻。")
	} else {
		out = append(out, "本周整体盈利：维持风险预算，不要因为短期盈利放大单笔仓位。")
	}
	if len(top) > 0 {
		out = append(out, "主要退出原因：「"+top[0].Reason+"」，复核该规则是否触发过密。")
	}
	out = append(out, "每周只允许调整一个参数，用下一周样本验证后再改第二个。")
	return out
}

func (d *DB) JournalFor(uid int64, limit int) ([]model.JournalEntry, map[string]any, error) {
	u := d.User(uid)
	list, err := u.ListJournal(limit)
	if err != nil {
		return nil, nil, err
	}
	sum, err := u.JournalSummary()
	if err != nil {
		return nil, nil, err
	}
	return list, sum, nil
}
