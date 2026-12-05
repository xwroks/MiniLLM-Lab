package store

import (
	"aiguling/pkg/model"
)

// Store 统一数据访问接口。
// 当前实现为 SQLite（SQLiteStore）；接口语义面向后续可替换为
// MySQL / PostgreSQL 等服务器型数据库，方法名不绑定文件系统。
type Store interface {
	// ---- 账户 ----
	LoadAccount() (*model.Account, error)
	SaveAccount(acct *model.Account) error
	// CommitTrade 在同一事务内保存账户、持仓、成交与当日账本。
	CommitTrade(acct *model.Account, trades []model.Trade) error

	// ---- 账本（每日资产快照） ----
	RecordDay(acct *model.Account, trades []model.Trade) error
	RecentDays(n int) []model.LedgerDay

	// ---- 交易历史 ----
	AppendTrades(trades []model.Trade) error
	LoadTrades() ([]model.Trade, error)
	ClearTrades() error

	// ---- 资金流水 ----
	AppendFlow(ftype string, amount, balance float64, reason string) error
	LoadFlows(n int) []model.FundFlow

	// ---- 挂单 ----
	SaveOrder(o *model.PendingOrder) error
	UpdateOrder(o *model.PendingOrder) error
	LoadOrders() []model.PendingOrder

	// ---- AI 决策记录 ----
	AppendDecisions(list []model.DecisionLog) error
	LoadDecisions(n int) []model.DecisionLog

	// ---- 推送记录 ----
	AppendNotifyLog(l *model.NotifyLog) error
	LoadNotifyLogs(n int) []model.NotifyLog

	// ---- 审计日志 ----
	AppendAudit(l *model.AuditLog) error
	LoadAudit(n int) []model.AuditLog

	// ---- 进化日志 ----
	AppendEvolveLog(l *model.EvolveLog) error
	LoadEvolveLogs(n int) []model.EvolveLog

	// ---- 生命周期 ----
	Reset() error
	Close() error
}
