package autopilot

import (
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestCheckRuntime(t *testing.T) {
	m := DefaultMandate(1)
	m.MaxDailyTrades = 2
	r := &model.AutoRuntime{Status: "armed", DayTrades: 0}
	if err := CheckRuntime(m, r, time.Now(), true); err != nil {
		t.Fatalf("正常状态应允许: %v", err)
	}
	if err := CheckRuntime(m, r, time.Now(), false); err == nil {
		t.Fatal("非交易时段应拒绝")
	}
	r.Status = "paused"
	if err := CheckRuntime(m, r, time.Now(), true); err == nil {
		t.Fatal("暂停状态应拒绝")
	}
	r.Status = "armed"
	r.DayTrades = 2
	if err := CheckRuntime(m, r, time.Now(), true); err == nil {
		t.Fatal("达到每日笔数应拒绝")
	}
	r.DayTrades = 0
	r.DayStartEquity = 100000
	r.DayPnl = -3000
	if err := CheckRuntime(m, r, time.Now(), true); err == nil {
		t.Fatal("达到当日亏损上限应拒绝")
	}
}

func TestFilterDecisions(t *testing.T) {
	m := DefaultMandate(1)
	m.Universe = []string{"sh600036"}
	m.MaxOrderAmount = 5000
	acct := &model.Account{Cash: 100000, Positions: []model.Position{
		{Code: "sh600036", Name: "招商银行", Shares: 100, AvgCost: 40},
	}}
	quotes := map[string]model.Stock{
		"sh600036": {Code: "sh600036", Name: "招商银行", Price: 40},
		"sz000001": {Code: "sz000001", Name: "平安银行", Price: 10},
		"sh600001": {Code: "sh600001", Name: "ST测试", Price: 10},
	}
	in := []model.Decision{
		{Code: "sh600036", Action: "buy", Shares: 100, Price: 40},
		{Code: "sz000001", Action: "buy", Shares: 100, Price: 10},
		{Code: "sh600001", Action: "buy", Shares: 100, Price: 10},
		{Code: "sh600036", Action: "sell", Shares: 100, Price: 40},
	}
	passed, rejected := FilterDecisions(m, &model.AutoRuntime{}, acct, quotes, in)
	if len(passed) != 2 {
		t.Fatalf("应通过买入1条+卖出1条，实际=%d rejects=%v", len(passed), rejected)
	}
	if passed[0].Code != "sh600036" && passed[0].Action != "buy" {
		t.Fatalf("通过项不正确: %+v", passed)
	}
	if len(rejected) != 2 {
		t.Fatalf("应拒绝非股票池与ST，实际=%v", rejected)
	}
}

func TestFilterDecisionsAccumulatesCash(t *testing.T) {
	m := DefaultMandate(1)
	m.Universe = []string{"sh600036", "sz000001"}
	m.MaxOrderAmount = 5000
	m.MaxSingleWeight = 1
	m.MaxTotalWeight = 1
	acct := &model.Account{Cash: 6000}
	quotes := map[string]model.Stock{
		"sh600036": {Code: "sh600036", Name: "招商银行", Price: 40},
		"sz000001": {Code: "sz000001", Name: "平安银行", Price: 10},
	}
	in := []model.Decision{
		{Code: "sh600036", Action: "buy", Shares: 100, Price: 40},
		{Code: "sz000001", Action: "buy", Shares: 400, Price: 10},
	}
	passed, rejected := FilterDecisions(m, &model.AutoRuntime{}, acct, quotes, in)
	if len(passed) != 2 || len(rejected) != 0 {
		t.Fatalf("现金不足应缩量而非拒单: passed=%d rejected=%v", len(passed), rejected)
	}
	if passed[1].Shares != 200 {
		t.Fatalf("第二笔应缩量到200股，实际=%d", passed[1].Shares)
	}
}

func TestFilterDecisionsShrinksSingleWeight(t *testing.T) {
	m := DefaultMandate(1)
	m.MaxSingleWeight = 0.15
	m.MaxTotalWeight = 0.58
	m.MaxPositions = 5
	m.MinCash = 16000
	acct := &model.Account{Cash: 93514, Positions: []model.Position{{Code: "sh600103", Shares: 1800, AvgCost: 3.63}}}
	quotes := map[string]model.Stock{
		"sh601318": {Code: "sh601318", Name: "中国平安", Price: 53.86},
		"sh600103": {Code: "sh600103", Name: "青山纸业", Price: 3.55},
	}
	in := []model.Decision{{Code: "sh601318", Action: "buy", Shares: 300, Price: 53.86, Reason: "低吸"}}
	passed, rejected := FilterDecisions(m, &model.AutoRuntime{}, acct, quotes, in)
	if len(rejected) != 0 || len(passed) != 1 {
		t.Fatalf("单票超限应缩量通过: passed=%v rejected=%v", passed, rejected)
	}
	if passed[0].Shares != 200 {
		t.Fatalf("300股@53.86 超过15%%单票上限，应缩量到200股，实际=%d", passed[0].Shares)
	}
	if !strings.Contains(passed[0].Reason, "授权缩量") {
		t.Fatalf("缩量原因应写入决策理由: %q", passed[0].Reason)
	}
}

func TestFilterDecisionsReusesSellProceedsAndSlot(t *testing.T) {
	m := DefaultMandate(1)
	m.Universe = []string{"sh600010", "sh600020"}
	m.MaxPositions = 1
	m.MaxSingleWeight = 0.80
	m.MaxTotalWeight = 1.0
	m.MaxDailyTrades = 8
	acct := &model.Account{
		Cash:      1000,
		Positions: []model.Position{{Code: "sh600010", Name: "旧持仓", Shares: 100, AvgCost: 10}},
	}
	quotes := map[string]model.Stock{
		"sh600010": {Code: "sh600010", Name: "旧持仓", Price: 10},
		"sh600020": {Code: "sh600020", Name: "新候选", Price: 10},
	}
	in := []model.Decision{
		{Code: "sh600010", Action: "sell", Shares: 100, Price: 10},
		{Code: "sh600020", Action: "buy", Shares: 100, Price: 10},
	}
	passed, rejected := FilterDecisions(m, &model.AutoRuntime{}, acct, quotes, in)
	if len(rejected) != 0 || len(passed) != 2 {
		t.Fatalf("先卖后买应复用名额与卖出资金: passed=%+v rejected=%+v", passed, rejected)
	}
}

func TestNormalizeValidate(t *testing.T) {
	m := &model.Mandate{MaxTotalWeight: 2, MaxSingleWeight: 3, MaxPositions: 0,
		MaxDailyTrades: 0, DailyLossLimitPct: 5, LLMFallback: "bad"}
	Normalize(m)
	if err := Validate(m); err != nil {
		t.Fatalf("归一化后应通过校验: %v", err)
	}
	if m.MaxSingleWeight > m.MaxTotalWeight {
		t.Fatal("单票上限不能超过总仓位")
	}
}
