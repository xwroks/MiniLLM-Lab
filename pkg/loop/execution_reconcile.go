package loop

import (
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"aiguling/pkg/matching"
	"aiguling/pkg/model"
	"aiguling/pkg/risk"
)

// loopNow 供挂单对账取当前时间；测试可替换以固定盘中时刻。
var loopNow = time.Now

// reconcilePendingBuyOrders 是盘中挂单动态管理：每轮完整决策后，对账当日 AI 限价买卖挂单。
// 买单：
//   - 最新决策暂不含该标的买入信号 → 冷却期内保留挂单（跌破信号止损位仍立即撤），
//     冷却期（自动执行间隔两倍，20–90 分钟）过后才按信号失效撤单；
//   - 现价跌破下单时记录的信号止损位 → 止损失效撤单；
//   - 旧单（无执行策略快照）保留原有“买区漂移超过 0.3×ATR 撤旧挂新”逻辑；
//   - 新单（exec_norm_v1）按综合信心档位 B0–B3 做阶梯重报价：锚定原始限价/ATR/止损/目标，
//     满足冷却（≥5 分钟）、次数（B1=1/B2=2/B3=1）、单步与累计上浮额度、盈亏比/风险预算硬约束时撤旧挂新；
//   - B2/B3 高信心买单挂满 15 分钟仍未成交且现价已脱离买区：在 14:45 前、未近涨停且仍满足
//     1R 盈亏比/1.5×风险预算硬约束时，一次性转保护限价（上限=硬约束上限），保证不因低吸踏空；
//   - 最新计划股数小于原挂单股数（仓位上限收紧）→ 撤旧，按新数量重挂。
//
// 卖单（同理只管理 AI 限价单）：S2 紧急决策撤旧；S0 耐心等待后逐级让价；S1 超时升级市价。
func (l *Loop) reconcilePendingBuyOrders(passed []model.Decision, quotes map[string]model.Stock) {
	now := loopNow()
	l.reconcilePendingSellOrders(passed, quotes, now)

	getter, ok := l.store.(interface {
		PendingOrders() ([]model.Order, error)
	})
	if !ok {
		return
	}
	canceler, ok := l.orders.(interface {
		Cancel(uid int64, orderID int64, reason string) error
	})
	if !ok {
		return
	}
	pending, err := getter.PendingOrders()
	if err != nil || len(pending) == 0 {
		return
	}
	buyIdx := map[string]int{}
	for i := range passed {
		if passed[i].Action == "buy" && passed[i].Shares > 0 {
			buyIdx[strings.ToLower(strings.TrimSpace(passed[i].Code))] = i
		}
	}
	for _, o := range pending {
		if !strings.EqualFold(o.Side, "buy") || o.Status != "submitted" || !strings.EqualFold(o.OrderType, "limit") {
			continue
		}
		if o.Actor != "" && o.Actor != "ai_auto" {
			continue
		}
		codeKey := strings.ToLower(strings.TrimSpace(o.Code))
		idx, hasDecision := buyIdx[codeKey]
		snap := parseExecSnapshot(o.RiskJSON)
		q, hasQuote := quotes[o.Code]
		reason := ""
		var nd model.Decision
		mutate := false
		if !hasDecision || passed[idx].Shares <= 0 {
			if stop := snap.Stop; stop > 0 && hasQuote && q.Price > 0 && q.Price <= stop+0.001 {
				reason = fmt.Sprintf("跌破信号止损位%.2f撤单", stop)
			} else if grace := l.buySignalGrace(); !o.CreatedAt.IsZero() && now.Sub(o.CreatedAt) < grace {
				// 信号短暂消失：冷却期内保留挂单，给下一轮决策恢复信号的机会，不立即撤单。
				continue
			} else {
				reason = fmt.Sprintf("信号失效撤单：最新决策不再包含该标买入信号（冷却期 %d 分钟已过）", int(l.buySignalGrace()/time.Minute))
			}
		} else {
			d := passed[idx]
			if stop := snap.Stop; stop > 0 && hasQuote && q.Price > 0 && q.Price <= stop+0.001 {
				reason = fmt.Sprintf("跌破信号止损位%.2f撤单", stop)
			}
			if reason == "" && d.Shares > 0 && o.Shares > 0 {
				lot := matching.LotOf(o.Code)
				if lot <= 0 {
					lot = 100
				}
				newShares := d.Shares / lot * lot
				if newShares > 0 && newShares < o.Shares {
					reason = fmt.Sprintf("仓位上限收紧撤单：计划股数 %d→%d", o.Shares, newShares)
				}
			}
			if reason == "" {
				if snap.PolicyVersion == ExecPolicyVersion && d.ExecPolicy == ExecPolicyVersion {
					if hasQuote && q.Price > 0 {
						if cand, ok := repriceBuyTimeoutFallback(d, q, snap, o.LimitPrice, now, o.CreatedAt); ok {
							nd, mutate = cand, true
							reason = fmt.Sprintf("超时未成交转保护限价：%s 第%d次 限价 %.2f→%.2f（%s）",
								nd.ExecTier, nd.StepNo, o.LimitPrice, nd.LimitPrice, nd.ReasonCode)
						} else if cand, ok := repricePolicyBuy(d, q, snap, o.LimitPrice, now, o.CreatedAt); ok {
							nd, mutate = cand, true
							reason = fmt.Sprintf("阶梯重报价撤旧挂新：%s 第%d次 限价 %.2f→%.2f（%s）",
								nd.ExecTier, nd.StepNo, o.LimitPrice, nd.LimitPrice, nd.ReasonCode)
						}
					}
				} else if oldLimit, newLimit := o.LimitPrice, d.LimitPrice; oldLimit > 0 && newLimit > 0 {
					atr := snap.ATR
					tol := 0.3 * atr
					if tol <= 0 {
						tol = oldLimit * 0.005
					}
					if math.Abs(newLimit-oldLimit) > tol+1e-9 {
						reason = fmt.Sprintf("买区漂移撤旧挂新：限价 %.2f→%.2f（阈值 %.3f）", oldLimit, newLimit, tol)
					}
				}
			}
		}
		if reason == "" {
			continue
		}
		if err := canceler.Cancel(l.uid, o.ID, reason); err != nil {
			log.Printf("[挂单对账] 用户%d 撤单#%d %s 失败：%v", l.uid, o.ID, o.Code, err)
			continue
		}
		log.Printf("[挂单对账] 用户%d 撤单#%d %s：%s", l.uid, o.ID, o.Code, reason)
		l.lastRejects = append(l.lastRejects, risk.Rejection{Code: o.Code, Action: "buy", Reason: reason})
		if mutate {
			passed[idx] = nd
		}
	}
}

// reconcilePendingSellOrders 管理 AI 被动限价卖单（S0/S1）：
//   - 最新决策已是 S2 市价 → 撤旧限价卖单，让后续执行按市价卖出；
//   - S0 止盈等待 10 分钟后每轮让价 ≤0.15A，累计 ≤0.35A，且不低于成本×1.002/止损/累计底线；
//   - S1 关注级等待 10 分钟先让价一档（≤0.25A、≤0.60A 且 ≤2%），第二次检查仍未成交升级 S2 市价；
//   - 最新决策不再包含该标的卖出 → 撤单（可能止盈条件消失/策略已改变）。
func (l *Loop) reconcilePendingSellOrders(passed []model.Decision, quotes map[string]model.Stock, now time.Time) {
	getter, ok := l.store.(interface {
		PendingOrders() ([]model.Order, error)
	})
	if !ok {
		return
	}
	canceler, ok := l.orders.(interface {
		Cancel(uid int64, orderID int64, reason string) error
	})
	if !ok {
		return
	}
	pending, err := getter.PendingOrders()
	if err != nil || len(pending) == 0 {
		return
	}
	sellIdx := map[string]int{}
	for i := range passed {
		if passed[i].Action == "sell" && passed[i].Shares > 0 {
			sellIdx[strings.ToLower(strings.TrimSpace(passed[i].Code))] = i
		}
	}
	for _, o := range pending {
		if !strings.EqualFold(o.Side, "sell") || o.Status != "submitted" || !strings.EqualFold(o.OrderType, "limit") {
			continue
		}
		if o.Actor != "" && o.Actor != "ai_auto" {
			continue
		}
		snap := parseExecSnapshot(o.RiskJSON)
		if snap.PolicyVersion != ExecPolicyVersion {
			continue
		}
		codeKey := strings.ToLower(strings.TrimSpace(o.Code))
		idx, hasDecision := sellIdx[codeKey]
		reason := ""
		var nd model.Decision
		mutate := false
		if !hasDecision || passed[idx].Shares <= 0 {
			reason = "卖出信号失效撤单：最新决策不再包含该标卖出"
		} else {
			d := passed[idx]
			q, hasQuote := quotes[o.Code]
			if d.ExecTier == "S2" || strings.EqualFold(d.OrderType, "market") {
				reason = "最新决策转为紧急市价卖出，撤旧限价卖单"
			} else if hasQuote && q.Price > 0 {
				if cand, ok := repricePolicySell(d, q, snap, o.LimitPrice, now, o.CreatedAt); ok {
					nd, mutate = cand, true
					verb := "卖出阶梯让价撤旧挂新"
					if strings.Contains(cand.ReasonCode, "TIMEOUT_MARKET") {
						verb = "卖出超时升级市价撤旧挂新"
					} else if strings.Contains(cand.ReasonCode, "TIMEOUT_BID") {
						verb = "卖出超时转买一价撤旧挂新"
					} else if cand.ExecTier == "S2" {
						verb = "卖出升级 S2 撤旧挂新"
					}
					reason = fmt.Sprintf("%s：%s 第%d次 限价 %.2f→%.2f（%s）",
						verb, nd.ExecTier, nd.StepNo, o.LimitPrice, nd.LimitPrice, nd.ReasonCode)
				}
			}
		}
		if reason == "" {
			continue
		}
		if err := canceler.Cancel(l.uid, o.ID, reason); err != nil {
			log.Printf("[挂单对账] 用户%d 撤卖单#%d %s 失败：%v", l.uid, o.ID, o.Code, err)
			continue
		}
		log.Printf("[挂单对账] 用户%d 撤卖单#%d %s：%s", l.uid, o.ID, o.Code, reason)
		l.lastRejects = append(l.lastRejects, risk.Rejection{Code: o.Code, Action: "sell", Reason: reason})
		if mutate {
			passed[idx] = nd
		}
	}
}

// hasPendingSellOrder 判断该用户是否已有同标的、未终结的卖出挂单。
func (l *Loop) hasPendingSellOrder(code string) bool {
	type pendingStore interface {
		PendingOrders() ([]model.Order, error)
	}
	ps, ok := l.store.(pendingStore)
	if !ok {
		return false
	}
	list, err := ps.PendingOrders()
	if err != nil {
		return false
	}
	for _, o := range list {
		if !strings.EqualFold(o.Side, "sell") || !strings.EqualFold(o.Code, code) {
			continue
		}
		switch o.Status {
		case "filled", "canceled", "rejected", "expired":
			continue
		default:
			return true
		}
	}
	return false
}

// cancelPendingSellOrders 撤销该标的尚未终结的 AI 卖出挂单（紧急市价前释放冻结股份）。
func (l *Loop) cancelPendingSellOrders(code, reason string) {
	type pendingStore interface {
		PendingOrders() ([]model.Order, error)
	}
	ps, ok := l.store.(pendingStore)
	if !ok {
		return
	}
	canceler, ok := l.orders.(interface {
		Cancel(uid int64, orderID int64, reason string) error
	})
	if !ok {
		return
	}
	list, err := ps.PendingOrders()
	if err != nil {
		return
	}
	for _, o := range list {
		if !strings.EqualFold(o.Side, "sell") || !strings.EqualFold(o.Code, code) {
			continue
		}
		switch o.Status {
		case "filled", "canceled", "rejected", "expired":
			continue
		}
		if o.Actor != "" && o.Actor != "ai_auto" {
			continue
		}
		if err := canceler.Cancel(l.uid, o.ID, reason); err != nil {
			log.Printf("[挂单对账] 用户%d 紧急撤卖单#%d %s 失败：%v", l.uid, o.ID, o.Code, err)
			continue
		}
		log.Printf("[挂单对账] 用户%d 紧急撤卖单#%d %s：%s", l.uid, o.ID, o.Code, reason)
	}
}
