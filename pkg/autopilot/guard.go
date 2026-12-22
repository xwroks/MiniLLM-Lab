package autopilot

import (
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/risk"
)

// CheckRuntime 检查当前是否允许开始一轮自动决策。
func CheckRuntime(m *model.Mandate, r *model.AutoRuntime, now time.Time, tradingOpen bool) error {
	if m == nil {
		return fmt.Errorf("尚未设置 AI 自主授权")
	}
	if r == nil {
		return fmt.Errorf("自动运行状态不存在")
	}
	if !tradingOpen {
		return fmt.Errorf("非交易时段，自动执行已跳过")
	}
	if r.Status != "armed" {
		if r.PausedReason != "" {
			return fmt.Errorf("自动交易未启用：%s", r.PausedReason)
		}
		return fmt.Errorf("自动交易未启用")
	}
	if r.PausedUntil != nil && now.Before(*r.PausedUntil) {
		return fmt.Errorf("自动交易冷却中，至 %s", r.PausedUntil.Format("15:04"))
	}
	if r.DayTrades >= m.MaxDailyTrades {
		return fmt.Errorf("今日自动成交笔数已达上限 %d", m.MaxDailyTrades)
	}
	if m.MaxDailyAmount > 0 && r.DayAmount >= m.MaxDailyAmount {
		return fmt.Errorf("今日自动成交额已达上限")
	}
	if r.DayStartEquity > 0 && r.DayPnl < 0 && -r.DayPnl/float64(r.DayStartEquity) >= m.DailyLossLimitPct {
		return fmt.Errorf("当日亏损达到授权上限 %.1f%%", m.DailyLossLimitPct*100)
	}
	return nil
}

// FilterDecisions 在既有硬风控之前，按授权收紧买入；卖出默认放行以支持止损。
// 买入金额/仓位/现金类上限采用“整手缩量”而非整单拒绝；仅股票池/ST/持仓只数/日笔数等不可缩量项才拒绝。
func FilterDecisions(m *model.Mandate, r *model.AutoRuntime, acct *model.Account, quotes map[string]model.Stock, in []model.Decision) ([]model.Decision, []risk.Rejection) {
	if m == nil || acct == nil {
		return nil, []risk.Rejection{{Reason: "授权或账户不可用"}}
	}
	if r == nil {
		r = &model.AutoRuntime{}
	}
	equity := Equity(acct, quotes)
	if equity <= 0 {
		equity = acct.Cash
	}
	// 用模拟账户逐条累计本轮已通过的买入，避免全部按原始现金/持仓/额度放行。
	sim := *acct
	sim.Positions = append([]model.Position(nil), acct.Positions...)
	dayAmount := r.DayAmount
	dayTrades := r.DayTrades
	universe := map[string]bool{}
	for _, c := range m.Universe {
		if c != "" {
			universe[normalizeCode(c)] = true
		}
	}
	passed := make([]model.Decision, 0, len(in))
	var rejected []risk.Rejection
	for _, d := range in {
		code := normalizeCode(d.Code)
		d.Code = code
		if d.Action == "sell" {
			passed = append(passed, d)
			// 模拟卖出：A 股卖出资金当日可用于买入，释放持仓与现金供后续买入决策使用。
			px := d.Price
			if q, ok := quotes[code]; ok && q.Price > 0 {
				px = q.Price
			}
			if px > 0 && d.Shares > 0 {
				sim.Cash += float64(d.Shares) * px * 0.9985
			}
			remain := d.Shares
			for i := range sim.Positions {
				p := &sim.Positions[i]
				if normalizeCode(p.Code) != code || remain <= 0 {
					continue
				}
				take := remain
				if take > p.Shares {
					take = p.Shares
				}
				p.Shares -= take
				remain -= take
			}
			kept := sim.Positions[:0]
			for _, p := range sim.Positions {
				if p.Shares > 0 {
					kept = append(kept, p)
				}
			}
			sim.Positions = kept
			continue
		}
		if d.Action != "buy" {
			rejected = append(rejected, risk.Rejection{Code: code, Action: d.Action, Reason: "不支持的交易方向"})
			continue
		}
		amount := Amount(d, quotes)
		if amount <= 0 {
			rejected = append(rejected, risk.Rejection{Code: code, Action: "buy", Reason: "无有效行情"})
			continue
		}
		if len(universe) > 0 && !universe[code] {
			rejected = append(rejected, risk.Rejection{Code: code, Action: "buy", Reason: "不在授权股票池"})
			continue
		}
		if m.ExcludeST {
			if q, ok := quotes[code]; ok && (strings.Contains(strings.ToUpper(q.Name), "ST") || strings.Contains(q.Name, "退")) {
				rejected = append(rejected, risk.Rejection{Code: code, Action: "buy", Reason: "授权排除 ST/退市风险标的"})
				continue
			}
		}
		if m.MaxDailyTrades > 0 && dayTrades+1 > m.MaxDailyTrades {
			rejected = append(rejected, risk.Rejection{Code: code, Action: "buy", Reason: fmt.Sprintf("今日成交笔数将超过授权上限 %d", m.MaxDailyTrades)})
			continue
		}
		held := findPosition(&sim, code)
		if held == nil && len(sim.Positions) >= m.MaxPositions {
			rejected = append(rejected, risk.Rejection{Code: code, Action: "buy", Reason: fmt.Sprintf("持仓数量已达授权上限 %d 只", m.MaxPositions)})
			continue
		}
		// 先按单笔/当日额度、单票权重、总仓位、最低现金依次计算可买股数；任何一项超限只缩量，不整单丢弃。
		price := d.Price
		if q, ok := quotes[code]; ok && q.Price > 0 {
			price = q.Price
		}
		if price <= 0 {
			rejected = append(rejected, risk.Rejection{Code: code, Action: "buy", Reason: "无有效行情"})
			continue
		}
		origShares := d.Shares
		maxShares := origShares
		var shrinkNotes []string
		applyCap := func(budget float64, label string) {
			if budget <= 0 {
				maxShares = 0
				shrinkNotes = append(shrinkNotes, label+"额度已用尽")
				return
			}
			allowed := int(math.Floor((budget + 1e-6) / price))
			allowed = risk.Normalize(code, allowed, "buy")
			if allowed < maxShares {
				maxShares = allowed
				shrinkNotes = append(shrinkNotes, fmt.Sprintf("%s→%d股", label, allowed))
			}
		}
		if m.MaxOrderAmount > 0 && amount > m.MaxOrderAmount {
			applyCap(m.MaxOrderAmount, "单笔上限")
		}
		if m.MaxDailyAmount > 0 && dayAmount+amount > m.MaxDailyAmount {
			applyCap(m.MaxDailyAmount-dayAmount, "当日额度")
		}
		if m.MaxSingleWeight > 0 && equity > 0 {
			heldValue := 0.0
			if held != nil {
				heldValue = float64(held.Shares) * quotePrice(held, quotes)
			}
			if heldValue+amount > equity*m.MaxSingleWeight {
				applyCap(equity*m.MaxSingleWeight-heldValue, fmt.Sprintf("单票上限%.0f%%", m.MaxSingleWeight*100))
			}
		}
		if m.MaxTotalWeight > 0 && equity > 0 {
			totalValue := 0.0
			for _, p := range sim.Positions {
				totalValue += float64(p.Shares) * quotePrice(&p, quotes)
			}
			if totalValue+amount > equity*m.MaxTotalWeight {
				applyCap(equity*m.MaxTotalWeight-totalValue, fmt.Sprintf("总仓位%.0f%%", m.MaxTotalWeight*100))
			}
		}
		if m.MinCash > 0 && sim.Cash-amount < m.MinCash {
			applyCap(sim.Cash-m.MinCash, "最低现金")
		}
		if maxShares <= 0 {
			rejected = append(rejected, risk.Rejection{Code: code, Action: "buy", Reason: "授权缩量后不足一手：" + strings.Join(shrinkNotes, "，")})
			continue
		}
		if maxShares < origShares {
			d.Shares = maxShares
			amount = float64(maxShares) * price
			note := fmt.Sprintf("授权缩量 %d→%d股（%s）", origShares, maxShares, strings.Join(shrinkNotes, "，"))
			if d.Reason != "" {
				d.Reason += "；" + note
			} else {
				d.Reason = note
			}
			log.Printf("[授权] %s 买入 %d→%d 股：%s", code, origShares, maxShares, strings.Join(shrinkNotes, "，"))
		}
		// 逐条应用本轮已通过的买入，后续决策看到累计后的现金/持仓/额度。
		sim.Cash -= amount
		if held != nil {
			total := held.Shares + d.Shares
			if total > 0 {
				held.AvgCost = (float64(held.Shares)*held.AvgCost + amount) / float64(total)
			}
			held.Shares = total
		} else {
			name := d.Name
			price := amount / float64(d.Shares)
			if q, ok := quotes[code]; ok {
				if q.Name != "" {
					name = q.Name
				}
				if q.Price > 0 {
					price = q.Price
				}
			}
			sim.Positions = append(sim.Positions, model.Position{Code: code, Name: name, Shares: d.Shares, AvgCost: price})
		}
		dayAmount += amount
		dayTrades++
		passed = append(passed, d)
	}
	return passed, rejected
}

func findPosition(acct *model.Account, code string) *model.Position {
	for i := range acct.Positions {
		if normalizeCode(acct.Positions[i].Code) == code {
			return &acct.Positions[i]
		}
	}
	return nil
}

func quotePrice(p *model.Position, quotes map[string]model.Stock) float64 {
	if q, ok := quotes[p.Code]; ok && q.Price > 0 {
		return q.Price
	}
	return p.AvgCost
}

func normalizeCode(c string) string {
	c = strings.ToLower(strings.TrimSpace(c))
	if strings.HasPrefix(c, "sh") || strings.HasPrefix(c, "sz") || strings.HasPrefix(c, "bj") {
		return c
	}
	if len(c) == 6 {
		switch c[0] {
		case '6':
			return "sh" + c
		case '0', '3':
			return "sz" + c
		case '4', '8':
			return "bj" + c
		}
	}
	return c
}
