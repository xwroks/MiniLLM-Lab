package main

import (
	"testing"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// 编译期保证：主决策轮（store.Store）与快速退出（*store.UserStore）都满足同一留痕接口。
var (
	_ decisionLogSink = (store.Store)(nil)
	_ decisionLogSink = (*store.UserStore)(nil)
)

type fakeDecisionSink struct {
	logs     [][]model.DecisionLog
	linked   int
	audits   []*model.AuditLog
	lastLogs []model.DecisionLog
}

func (f *fakeDecisionSink) AppendDecisions(l []model.DecisionLog) error {
	cp := append([]model.DecisionLog(nil), l...)
	f.logs = append(f.logs, cp)
	f.lastLogs = cp
	return nil
}
func (f *fakeDecisionSink) LinkTradesToDecisions(l []model.DecisionLog, _ []model.Trade) error {
	f.linked++
	return nil
}
func (f *fakeDecisionSink) AppendAudit(a *model.AuditLog) error {
	f.audits = append(f.audits, a)
	return nil
}

// TestWriteDecisionLogsFastExitParity 验证快速退出与主轮共用留痕口径：
// 决策流水补齐 trace/状态映射/成交匹配，并关联成交与审计，来源标记为 fast_exit。
func TestWriteDecisionLogsFastExitParity(t *testing.T) {
	sink := &fakeDecisionSink{}
	decisions := []model.Decision{
		{Code: "sh600000", Name: "浦发银行", Action: "close", Shares: 100, Price: 10, Reason: "ATR止损", Signals: []string{"exit", "stop"}},
		{Code: "sz000001", Name: "平安银行", Action: "reduce", Shares: 100, Price: 12, Reason: "分批止盈①"},
		{Code: "sz000002", Name: "万科A", Action: "add", Shares: 100, Price: 8, Reason: "测试"},
	}
	trades := []model.Trade{
		{Code: "sh600000", Name: "浦发银行", Side: "sell", Shares: 100, Price: 10, Amount: 1000, Time: time.Now()},
		{Code: "sz000001", Name: "平安银行", Side: "sell", Shares: 100, Price: 12, Amount: 1200, Time: time.Now()},
	}
	src := ExecutionSource{Mode: "auto", Trigger: "fast_exit"}
	if err := writeDecisionLogs(sink, "u1", src, "T1-trace", decisions, trades); err != nil {
		t.Fatalf("writeDecisionLogs: %v", err)
	}
	if len(sink.lastLogs) != 3 {
		t.Fatalf("logs=%d want 3", len(sink.lastLogs))
	}
	for _, l := range sink.lastLogs {
		if l.TraceID != "T1-trace" {
			t.Fatalf("%s trace=%q want T1-trace", l.Code, l.TraceID)
		}
		if l.Mode != "auto" {
			t.Fatalf("%s mode=%q want auto", l.Code, l.Mode)
		}
	}
	if !sink.lastLogs[0].Executed || sink.lastLogs[0].Status != "executed" {
		t.Fatalf("close 应匹配卖出成交: %+v", sink.lastLogs[0])
	}
	if !sink.lastLogs[1].Executed || sink.lastLogs[1].Status != "executed" {
		t.Fatalf("reduce 应映射为 sell 并匹配成交: %+v", sink.lastLogs[1])
	}
	if sink.lastLogs[2].Executed || sink.lastLogs[2].Status != "blocked" {
		t.Fatalf("无成交的 add 应为 blocked: %+v", sink.lastLogs[2])
	}
	if sink.linked != 1 {
		t.Fatalf("LinkTradesToDecisions 调用 %d 次 want 1", sink.linked)
	}
	if len(sink.audits) != 1 || sink.audits[0].User != "u1" {
		t.Fatalf("审计写入异常: %+v", sink.audits)
	}
}
