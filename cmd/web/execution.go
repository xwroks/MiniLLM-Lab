package main

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"time"

	"aiguling/pkg/loop"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// ExecutionSource 描述一次执行的来源，用于统一审计。
type ExecutionSource struct {
	Mode     string
	Trigger  string
	AdviceID int64
	RunID    int64
}

// ExecutionScope 显式绑定一次执行所属的用户、Loop 与数据存储。
// 后台任务绝不能依赖根 app 上的每请求字段（a.l/a.uid/a.store），否则会跨用户执行。
type ExecutionScope struct {
	UID      int64
	Username string
	L        *loop.Loop
	Store    store.Store
	Acct     *model.Account
}

// executeDecisions 是所有模式唯一的执行入口。
// 调用方负责交易时段校验；这里再次校验，并写入带来源的决策流水。
func (a *app) executeDecisions(ctx context.Context, sc ExecutionScope, src ExecutionSource, decisions []model.Decision) ([]model.Trade, error) {
	if sc.L == nil || sc.Store == nil {
		return nil, fmt.Errorf("执行上下文不完整")
	}
	if !a.tradingOpen() {
		return nil, fmt.Errorf("非交易时段，不能执行交易")
	}
	trades, err := sc.L.Execute(ctx, decisions)
	if err != nil {
		return nil, err
	}
	logs := make([]model.DecisionLog, 0, len(decisions))
	for _, d := range decisions {
		executed := false
		for _, t := range trades {
			if t.Code == d.Code && t.Side == d.Action {
				executed = true
				break
			}
		}
		status := "blocked"
		if executed {
			status = "executed"
		}
		logs = append(logs, model.DecisionLog{
			Date: time.Now().Format("2006-01-02"), Code: d.Code, Name: d.Name, Action: d.Action,
			Shares: d.Shares, Price: d.Price, Score: d.Score, Signals: d.Signals,
			Reason: d.Reason, LLMComment: d.LLMReason, Executed: executed,
			Mode: src.Mode, AdviceID: src.AdviceID, RunID: src.RunID, Status: status,
			CreatedAt: time.Now(),
		})
	}
	if err := sc.Store.AppendDecisions(logs); err != nil {
		return trades, fmt.Errorf("成交已发生，但决策流水写入失败: %w", err)
	}
	if linker, ok := sc.Store.(interface {
		LinkTradesToDecisions([]model.DecisionLog, []model.Trade) error
	}); ok {
		_ = linker.LinkTradesToDecisions(logs, trades)
	}
	_ = sc.Store.AppendAudit(&model.AuditLog{
		User: sc.Username, Action: "执行决策",
		Detail:    fmt.Sprintf("来源=%s 数量=%d 成交=%d", src.Trigger, len(decisions), len(trades)),
		CreatedAt: time.Now(),
	})
	return trades, nil
}

// usernameForUID 供后台任务写审计，避免依赖根 app 的每请求 username。
func usernameForUID(db *store.DB, uid int64) string {
	if u, err := db.GetUserByID(uid); err == nil && u != nil {
		return u.Username
	}
	return fmt.Sprintf("user#%d", uid)
}

// userActive 后台调度前检查账号状态，禁用账号不得继续产生自动交易/分析。
func (a *app) userActive(uid int64) bool {
	u, err := a.db.GetUserByID(uid)
	return err == nil && u != nil && u.Status == "active"
}

// stopUserAutomation 在禁用/重置用户时立即停止后台自动交易，并移除旧 Loop，
// 避免旧 goroutine 继续用缓存账户产生成交。
func (a *app) stopUserAutomation(uid int64, reason string) {
	if a.autopilot != nil {
		_ = a.autopilot.Stop(uid, reason)
	}
	a.metaMu.Lock()
	delete(a.lastAuto, uid)
	delete(a.lastPreopen, uid)
	delete(a.lastAdvice, uid)
	a.metaMu.Unlock()
	a.mgr.Drop(uid)
}

// handleTradePreview 手动下单预览：金额、费用、现金、权重与硬风控结论。
func (a *app) handleTradePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Code   string  `json:"code"`
		Side   string  `json:"side"`
		Shares int     `json:"shares"`
		Price  float64 `json:"price"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	req.Code = normalizeCode(req.Code)
	if req.Code == "" || (req.Side != "buy" && req.Side != "sell") || req.Shares <= 0 {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	quotes, _ := a.cache.GetQuotes([]string{req.Code})
	q, ok := quotes[req.Code]
	if !ok || q.Price <= 0 {
		writeJSON(w, map[string]any{"error": "当前无有效行情"})
		return
	}
	price := req.Price
	if price <= 0 {
		price = q.Price
	}
	amount := price * float64(req.Shares)
	commission := math.Max(5, amount*0.00025)
	transfer := amount * 0.00001
	stamp := 0.0
	if req.Side == "sell" {
		stamp = amount * 0.0005
	}
	fee := commission + transfer + stamp
	frozenCash, _ := a.frozenOrderTotals()
	cashAfter := a.acct.Cash - frozenCash
	if req.Side == "buy" {
		cashAfter -= amount + fee
	} else {
		cashAfter += amount - fee
	}
	weightBefore, weightAfter := 0.0, 0.0
	equity := a.acct.Cash
	for _, p := range a.acct.Positions {
		v := float64(p.Shares) * p.AvgCost
		if pq, exists := quotes[p.Code]; exists && pq.Price > 0 {
			v = float64(p.Shares) * pq.Price
		}
		equity += v
		if p.Code == req.Code {
			weightBefore = v
		}
	}
	if equity > 0 {
		weightBefore /= equity
		weightAfter = weightBefore
		if req.Side == "buy" {
			weightAfter = (weightBefore*equity + amount) / equity
		} else {
			weightAfter = math.Max(0, weightBefore*equity-amount) / equity
		}
	}
	allowedShares, reason, err := a.l.CheckDecision(model.Decision{
		Code: req.Code, Name: q.Name, Action: req.Side, Shares: req.Shares, Price: price,
	})
	allowed := err == nil && reason == "" && allowedShares > 0
	if err != nil && reason == "" {
		reason = err.Error()
	}
	if allowed && req.Side == "buy" && amount+fee > a.acct.Cash-frozenCash {
		allowed = false
		reason = fmt.Sprintf("可用资金不足（含挂单冻结 %.2f 元）", frozenCash)
	}
	if allowed && req.Side == "sell" {
		_, frozenShares := a.frozenOrderTotals()
		held := 0
		for _, p := range a.acct.Positions {
			if p.Code == req.Code {
				held = p.Shares
				break
			}
		}
		if held-frozenShares[req.Code] < req.Shares {
			allowed = false
			reason = fmt.Sprintf("可用股份不足（含挂单冻结 %d 股）", frozenShares[req.Code])
		}
	}
	writeJSON(w, map[string]any{
		"ok": true, "allowed": allowed, "reason": reason, "adjusted_shares": allowedShares,
		"code": req.Code, "name": q.Name, "side": req.Side, "shares": req.Shares,
		"price": price, "amount": amount, "fee": fee, "cash_after": cashAfter,
		"weight_before": weightBefore, "weight_after": weightAfter, "equity": equity,
		"trading_open": a.tradingOpen(),
	})
}
