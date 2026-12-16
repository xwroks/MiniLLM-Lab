package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"aiguling/pkg/autopilot"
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

// decisionLogSink 是决策流水的最小写入接口（*store.UserStore 与 store.Store 均满足）。
type decisionLogSink interface {
	AppendDecisions(list []model.DecisionLog) error
	AppendAudit(*model.AuditLog) error
}

// writeDecisionLogs 把一轮决策与成交映射为 decision_logs，并关联成交与审计。
// 主决策轮与盘中快速退出共用同一留痕口径（source/trigger 区分）。
func writeDecisionLogs(sink decisionLogSink, username string, src ExecutionSource, trace string, decisions []model.Decision, trades []model.Trade) error {
	logs := make([]model.DecisionLog, 0, len(decisions))
	for _, d := range decisions {
		if d.TraceID == "" {
			d.TraceID = trace
		}
		executed := false
		wantSide := d.Action
		if d.Action == "add" {
			wantSide = "buy"
		} else if d.Action == "reduce" || d.Action == "close" {
			wantSide = "sell"
		}
		for _, t := range trades {
			if t.Code == d.Code && t.Side == wantSide {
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
			TraceID: d.TraceID, CreatedAt: time.Now(),
		})
	}
	if err := sink.AppendDecisions(logs); err != nil {
		return fmt.Errorf("成交已发生，但决策流水写入失败: %w", err)
	}
	if linker, ok := sink.(interface {
		LinkTradesToDecisions([]model.DecisionLog, []model.Trade) error
	}); ok {
		_ = linker.LinkTradesToDecisions(logs, trades)
	}
	_ = sink.AppendAudit(&model.AuditLog{
		User: username, Action: "执行决策",
		Detail:    fmt.Sprintf("来源=%s 链路=%s 数量=%d 成交=%d", src.Trigger, trace, len(decisions), len(trades)),
		CreatedAt: time.Now(),
	})
	return nil
}

// onOrderWorkerFill 是挂单 Worker 续撮成交回调（W1-04）：仅统计 ai_auto 来源成交，
// 计入 auto_runtime 当日自动成交笔数（+1 笔）与成交额（+成交额）；跨日数据不污染新一天
// （新一天由 autoExecuteUserWithSlot 首次运行时重置）。人工/风控订单不计入“自动”额度。
func (a *app) onOrderWorkerFill(o model.Order, t model.Trade) {
	if a.autopilot == nil || o.Actor != "ai_auto" {
		return
	}
	t.Actor = o.Actor
	a.accumulateAutoTrades(o.UserID, []model.Trade{t})
}

// accumulateAutoTrades 把一批成交中的 ai_auto 来源成交累计到 auto_runtime 当日统计（W1-04）：
// DayTrades 按笔累加、DayAmount 按成交额累加；跨日数据不污染新一天（新一天由主轮重置）。
// 主自动轮、盘中快速退出、挂单 Worker 续撮共用本口径；人工/风控/建议单不计入“自动”额度。
func (a *app) accumulateAutoTrades(uid int64, trades []model.Trade) {
	if a.autopilot == nil || len(trades) == 0 {
		return
	}
	count, amount := 0, 0.0
	for _, t := range trades {
		if t.Actor == "ai_auto" {
			count++
			amount += t.Amount
		}
	}
	if count == 0 {
		return
	}
	today := time.Now().In(chinaTZ).Format("2006-01-02")
	if _, err := a.autopilot.UpdateRuntime(uid, func(r *model.AutoRuntime) {
		if r.Day != today {
			return
		}
		r.DayTrades += count
		r.DayAmount += amount
	}); err != nil {
		log.Printf("[自动执行] 用户%d 自动成交统计失败: %v", uid, err)
	}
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
	if err := writeDecisionLogs(sc.Store, sc.Username, src, sc.L.TraceID(), decisions, trades); err != nil {
		return trades, err
	}
	return trades, nil
}

// usernameForUID 供后台任务写审计，避免依赖根 app 的每请求 username。
func usernameForUID(db *store.DB, uid int64) string {
	if u, err := db.GetUserByID(uid); err == nil && u != nil {
		return u.Username
	}
	return fmt.Sprintf("user#%d", uid)
}

// quoteUniverse 返回计算账户权益所需的行情代码：核心池 + 当前持仓（含池外持仓）。
// 仅用核心池会漏掉池外持仓的实时价，使权益/日盈亏/连续亏损统计回退到成本价。
func quoteUniverse(pool []string, acct *model.Account) []string {
	seen := make(map[string]bool, len(pool)+4)
	out := make([]string, 0, len(pool)+4)
	add := func(code string) {
		code = strings.ToLower(strings.TrimSpace(code))
		if code == "" || seen[code] {
			return
		}
		seen[code] = true
		out = append(out, code)
	}
	for _, code := range pool {
		add(code)
	}
	if acct != nil {
		for _, p := range acct.Positions {
			add(p.Code)
		}
	}
	return out
}

// equityOfAccount 用“核心池 + 持仓”的最新行情估算账户权益（供自动执行前后对账）。
func (a *app) equityOfAccount(acct *model.Account) float64 {
	if acct == nil {
		return 0
	}
	quotes, _ := a.mgr.Gateway().GetQuotes(quoteUniverse(a.effectivePool(), acct))
	return autopilot.Equity(acct, quotes)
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
	delete(a.fastExit, uid)
	a.metaMu.Unlock()
	if a.scopeCache != nil {
		a.scopeCache.Delete(uid)
	}
	if a.oppCache != nil {
		a.oppCache.dropUser(uid)
	}
	if a.elig != nil {
		a.elig.InvalidateUser(uid)
	}
	a.mgr.Drop(uid)
}
