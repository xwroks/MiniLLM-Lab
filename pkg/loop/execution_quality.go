package loop

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"math"
	"strings"

	"aiguling/pkg/matching"
	"aiguling/pkg/model"
	"aiguling/pkg/risk"
)

// experimentVariant 返回执行择价 A/B 实验分组：limit=实验组（限价低吸）/ market=对照组（市价基准）。
// 分桶按 FNV-1a(uid|experiment_id)%100 稳定计算，同一用户在同一实验内不会逐轮漂移。
func experimentVariant(uid int64, expID string, pct int) (string, int) {
	expID = strings.TrimSpace(expID)
	if expID == "" || pct <= 0 {
		return "", -1
	}
	if pct > 100 {
		pct = 100
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(fmt.Sprintf("%d|%s", uid, expID)))
	bucket := int(h.Sum32() % 100)
	if bucket < pct {
		return "limit", bucket
	}
	return "market", bucket
}

// riskSnapshotJSON 序列化下单时的执行择价快照，写入 orders.risk_json，供成交质量复盘读取。
func riskSnapshotJSON(d model.Decision) string {
	snap := map[string]any{
		"signal_price": d.Price,
		"order_type":   d.OrderType,
	}
	if d.LimitPrice > 0 {
		snap["limit_price"] = d.LimitPrice
	}
	if d.Stop > 0 {
		snap["stop"] = d.Stop
	}
	if d.Target > 0 {
		snap["target"] = d.Target
	}
	if d.EntryLow > 0 {
		snap["entry_low"] = d.EntryLow
	}
	if d.EntryHigh > 0 {
		snap["entry_high"] = d.EntryHigh
	}
	if d.ATR > 0 {
		snap["atr"] = d.ATR
	}
	if d.ExperimentID != "" {
		snap["experiment_id"] = d.ExperimentID
		snap["variant"] = d.Variant
		snap["bucket"] = d.Bucket
	}
	b, err := json.Marshal(snap)
	if err != nil {
		return ""
	}
	return string(b)
}

// execSnapshot 是 riskJSON 的反序列化视图（挂单对账与复盘共用口径）。
type execSnapshot struct {
	SignalPrice  float64 `json:"signal_price"`
	OrderType    string  `json:"order_type"`
	LimitPrice   float64 `json:"limit_price"`
	Stop         float64 `json:"stop"`
	Target       float64 `json:"target"`
	EntryLow     float64 `json:"entry_low"`
	EntryHigh    float64 `json:"entry_high"`
	ATR          float64 `json:"atr"`
	ExperimentID string  `json:"experiment_id"`
	Variant      string  `json:"variant"`
	Bucket       int     `json:"bucket"`
}

func parseExecSnapshot(raw string) execSnapshot {
	var s execSnapshot
	if strings.TrimSpace(raw) == "" {
		return s
	}
	_ = json.Unmarshal([]byte(raw), &s)
	return s
}

// reconcilePendingBuyOrders 是盘中挂单动态管理：每轮完整决策后，对账当日 AI 限价买单。
//   - 最新决策不再包含该标的买入信号 → 信号失效撤单；
//   - 现价跌破下单时记录的信号止损位 → 止损失效撤单；
//   - 最新买区/限价漂移超过 0.3×ATR（无 ATR 时按 0.5% 兜底）→ 撤旧挂新（带防抖阈值）；
//   - 最新计划股数小于原挂单股数（仓位上限收紧）→ 撤旧，按新数量重挂。
//
// 仅处理延迟满足接口的订单网关（*order.Service.Cancel），测试桩不实现时为空操作。
// 快速退出（FastExit）不调用本方法，避免只带卖单的轮次误撤有效挂单。
func (l *Loop) reconcilePendingBuyOrders(passed []model.Decision, quotes map[string]model.Stock) {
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
	buyByCode := map[string]model.Decision{}
	for _, d := range passed {
		if d.Action == "buy" && d.Shares > 0 {
			buyByCode[d.Code] = d
		}
	}
	for _, o := range pending {
		if !strings.EqualFold(o.Side, "buy") || o.Status != "submitted" || !strings.EqualFold(o.OrderType, "limit") {
			continue
		}
		// 只管理 AI 自动下单的挂单；非 AI 来源不触碰。
		if o.Actor != "" && o.Actor != "ai_auto" {
			continue
		}
		reason := ""
		d, still := buyByCode[o.Code]
		if !still || d.Shares <= 0 {
			reason = "信号失效撤单：最新决策不再包含该标买入信号"
		} else {
			snap := parseExecSnapshot(o.RiskJSON)
			q, hasQuote := quotes[o.Code]
			if stop := snap.Stop; stop > 0 && hasQuote && q.Price > 0 && q.Price <= stop+0.001 {
				reason = fmt.Sprintf("跌破信号止损位%.2f撤单", stop)
			}
			if reason == "" {
				oldLimit := o.LimitPrice
				newLimit := d.LimitPrice
				if oldLimit > 0 && newLimit > 0 {
					atr := snap.ATR
					tol := 0.3 * atr
					if tol <= 0 {
						tol = oldLimit * 0.005
					}
					if math.Abs(newLimit-oldLimit) > tol+1e-9 {
						reason = fmt.Sprintf("买区漂移撤旧挂新：限价 %.2f→%.2f（阈值 %.3f）", oldLimit, newLimit, tol)
					}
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
	}
}