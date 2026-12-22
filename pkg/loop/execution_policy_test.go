package loop

import (
	"math"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func sampleBuy(score, llmConf, odds, price, limit float64) model.Decision {
	return model.Decision{
		Code: "sh600000", Name: "测试", Action: "buy", OrderType: "limit", LimitPrice: limit,
		Price: price, Shares: 1000, Score: score, Confidence: llmConf, Odds: odds,
		DayPos: 50, VWAP: 9.9, Stop: 9.5, Target: price + 2.8*(price-9.5), ATR: 0.1,
		EntryHigh: limit,
	}
}

func TestPlanSellRotationUsesPatientLimit(t *testing.T) {
	q := model.Stock{Code: "sh600000", Price: 10, Bid1: 9.99, Ask1: 10.01, LimitUp: 11, LimitDown: 9}
	d := model.Decision{
		Code: "sh600000", Action: "sell", Shares: 1000, Price: 10, CostBasis: 9.5,
		ATR: 0.2, Stop: 9.4, Target: 10.8, Signals: []string{"策略", "rotate"},
	}
	planSellExecution(&d, q, time.Now())
	if d.ExecTier != "S1" || d.OrderType != "limit" || d.ReasonCode != "SELL_WATCH_LIMIT" {
		t.Fatalf("轮动换股应先耐心限价 S1，实际=%+v", d)
	}
	if d.LimitPrice <= 0 || d.LimitPrice >= q.Price {
		t.Fatalf("S1 应挂在现价附近争取高价，limit=%v", d.LimitPrice)
	}
}

func TestCalcExecutionConfidenceStrongStyleLessPenalty(t *testing.T) {
	base := sampleBuy(72, 0, 2.2, 10, 10)
	base.DayPos = 90
	base.VWAP = 9.5
	plain := CalcExecutionConfidence(base, 54)
	strong := base
	strong.EntryStyle = "strong"
	got := CalcExecutionConfidence(strong, 54)
	if got <= plain {
		t.Fatalf("强势确认风格不应比普通候选更受罚: plain=%.4f strong=%.4f", plain, got)
	}
}

func TestPlanBuyExecutionStrongB1UsesAsk(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, execChinaTZ)
	q := model.Stock{Code: "sh600000", Price: 10.05, Ask1: 10.06, LimitUp: 11, LimitDown: 9}
	d := sampleBuy(75, 0.2, 2.0, 10.05, 10.05)
	d.ATR = 0.1
	d.EntryStyle = "strong"
	planBuyExecution(&d, q, now, 54)
	if d.ExecTier != "B1" {
		t.Fatalf("期望 B1，实际 tier=%s conf=%.4f", d.ExecTier, d.ExecConfidence)
	}
	if d.LimitPrice < 10.06 {
		t.Fatalf("强势 B1 应允许按卖一价起步，limit=%v", d.LimitPrice)
	}
}

func TestCalcExecutionConfidenceFormula(t *testing.T) {
	d := sampleBuy(90, 0.8, 2.8, 10, 10)
	d.ATR = 0.1
	got := CalcExecutionConfidence(d, 54)
	// Q=1, L=0.8, T=1 => 0.60 + 0.20 + 0.15 = 0.95
	if !near(got, 0.95) {
		t.Fatalf("confidence=%v want 0.95", got)
	}
	// 无 LLM 信心时 L 回退 Q；DayPos>85 折 30%
	d2 := sampleBuy(72, 0, 1.5, 10, 10)
	d2.DayPos = 90
	q := (72.0 - 54.0) / 31.0
	got2 := CalcExecutionConfidence(d2, 54)
	want := 0.60*q + 0.25*q + 0.15*0.0 // q=0.5806 => 0.4935, 可进 B1
	if !near(got2, want) {
		t.Fatalf("confidence fallback=%v want %v", got2, want)
	}
	if got2 < execBuyB1Conf {
		t.Fatalf("72分无LLM候选应达到B1阈值: c=%.4f b1=%.4f", got2, execBuyB1Conf)
	}
}

func TestPlanBuyExecutionTiers(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, execChinaTZ)
	q := model.Stock{Code: "sh600000", Price: 10.0, LimitUp: 11, LimitDown: 9}

	// B0：低信心只做原始低吸，不上浮
	d0 := sampleBuy(56, 0.2, 1.5, 10, 9.8)
	d0.ATR = 0.4
	planBuyExecution(&d0, q, now, 54)
	if d0.ExecTier != "B0" || d0.MaxSteps != 0 || !near(d0.LimitPrice, 9.8) {
		t.Fatalf("B0 plan unexpected: %+v", d0)
	}

	// B1：中等信心，初始价 E+0.15A，且不超过 E×1.01 上限
	d1 := sampleBuy(75, 0.4, 1.8, 10, 9.8)
	d1.ATR = 0.4
	planBuyExecution(&d1, q, now, 54)
	if d1.ExecTier != "B1" || d1.MaxSteps != 1 {
		t.Fatalf("B1 tier unexpected: %+v", d1)
	}
	if !near(d1.LimitPrice, 9.86) || d1.LimitPrice > 9.89+1e-9 {
		t.Fatalf("B1 limit=%v want 9.86 (cap 9.89)", d1.LimitPrice)
	}

	// B2：高信心，初始价 E+0.35A 与上限内
	d2 := sampleBuy(85, 0.85, 2.2, 10, 9.8)
	d2.ATR = 0.4
	planBuyExecution(&d2, q, now, 54)
	if d2.ExecTier != "B2" || d2.MaxSteps != 2 {
		t.Fatalf("B2 tier unexpected: %+v", d2)
	}
	if !near(d2.LimitPrice, 9.94) {
		t.Fatalf("B2 initial limit=%v want 9.94", d2.LimitPrice)
	}

	// B3：强信心 + 价格脱离买区 E+0.60A 且站上分时均价、盈亏比满足
	d3 := sampleBuy(95, 0.95, 2.8, 10.1, 9.8)
	d3.ATR = 0.4
	d3.Stop = 9.4
	d3.Target = 10.1 + 2.8*(10.1-9.4)
	q3 := q
	q3.Price = 10.1
	planBuyExecution(&d3, q3, now, 54)
	if d3.ExecTier != "B3" || d3.Urgency != 2 || d3.ReasonCode != "BUY_BREAKOUT_PROTECT" {
		t.Fatalf("B3 tier unexpected: %+v", d3)
	}
	if d3.LimitPrice <= q3.Price || d3.LimitPrice > q3.LimitUp {
		t.Fatalf("B3 protective limit=%v q=%.2f", d3.LimitPrice, q3.Price)
	}

	// 14:45 后不允许新开 B3
	late := time.Date(2026, 12, 18, 14, 50, 0, 0, execChinaTZ)
	d4 := sampleBuy(95, 0.95, 2.8, 10.1, 9.8)
	d4.ATR = 0.4
	d4.Stop = 9.4
	d4.Target = 10.1 + 2.8*(10.1-9.4)
	planBuyExecution(&d4, q3, late, 54)
	if d4.ExecTier == "B3" {
		t.Fatalf("14:45 后不应开 B3: %+v", d4)
	}
}

func TestPlanBuyExecutionRealCaseDongfangTongxin(t *testing.T) {
	// 12-21 东方通信真实候选：score=76.74、无LLM信心、odds=1.59、现价12.47、低吸买区12.31。
	// 旧阈值下 C=0.491 落入 B0 死等 12.31 未成交；校准后应进 B2 并按卖一价 12.47 立即成交。
	now := time.Date(2026, 12, 22, 10, 8, 0, 0, execChinaTZ)
	q := model.Stock{Code: "sh600776", Price: 12.47, Ask1: 12.47, Bid1: 12.46, LimitUp: 13.72, LimitDown: 11.22}
	d := model.Decision{
		Code: "sh600776", Name: "东方通信", Action: "buy", OrderType: "limit", LimitPrice: 12.31,
		Price: 12.47, Shares: 500, Score: 76.74, Odds: 1.59, DayPos: 70, VWAP: 12.30,
		Stop: 11.55, Target: 13.75, ATR: 0.48,
	}
	planBuyExecution(&d, q, now, 54)
	if d.ExecTier != "B2" {
		t.Fatalf("东方通信校准后应进B2，got tier=%s C=%.4f", d.ExecTier, d.ExecConfidence)
	}
	if !near(d.LimitPrice, 12.47) {
		t.Fatalf("应按卖一价12.47挂单，got %.2f", d.LimitPrice)
	}
}

func TestHighConfidenceUsesBestAsk_UrgentSellUsesBestBid(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, execChinaTZ)
	q := model.Stock{Code: "sh600000", Price: 10.05, Bid1: 10.04, Ask1: 10.06, LimitUp: 11, LimitDown: 9}
	d := sampleBuy(90, 0.95, 2.5, 10.05, 10)
	d.Stop = 9.5
	d.Target = 10.05 + 2.8*(10.05-9.5)
	d.ATR = 0.1
	planBuyExecution(&d, q, now, 54)
	if d.ExecTier != "B2" {
		t.Fatalf("want B2 got %+v", d)
	}
	if !near(d.LimitPrice, 10.06) {
		t.Fatalf("高信心 B2 应按卖一价 10.06 挂单，got %v", d.LimitPrice)
	}
	// 卖一价超出累计/硬约束上限时不追价，限价封顶在 maxLimit。
	qWide := q
	qWide.Ask1 = 10.30
	dWide := sampleBuy(90, 0.95, 2.5, 10.05, 10)
	dWide.Stop = 9.5
	dWide.Target = 10.05 + 2.8*(10.05-9.5)
	dWide.ATR = 0.1
	planBuyExecution(&dWide, qWide, now, 54)
	if dWide.LimitPrice > 10.06+1e-9 {
		t.Fatalf("卖一价过高时应被硬约束上限封顶，got %v", dWide.LimitPrice)
	}
	// 高信心 B3 保护限价同样覆盖卖一价。
	qB3 := q
	qB3.Price = 10.1
	qB3.Ask1 = 10.11
	qB3.Bid1 = 10.09
	dB3 := sampleBuy(95, 0.95, 2.8, 10.1, 9.8)
	dB3.ATR = 0.4
	dB3.Stop = 9.4
	dB3.Target = 10.1 + 2.8*(10.1-9.4)
	planBuyExecution(&dB3, qB3, now, 54)
	if dB3.ExecTier != "B3" || dB3.LimitPrice+1e-9 < qB3.Ask1 {
		t.Fatalf("B3 保护限价应不低于卖一价: %+v", dB3)
	}

	// 紧急卖出 S2：有买一价时按买一价保护限价卖出，而不是市价。
	ds := sampleBuy(80, 0.9, 2.0, 10.05, 10)
	ds.Action, ds.Signals = "sell", []string{"stop", "stop"}
	ds.ATR = 0.1
	planSellExecution(&ds, q, now)
	if ds.ExecTier != "S2" || ds.OrderType != "limit" || !near(ds.LimitPrice, 10.04) || ds.ReasonCode != "SELL_URGENT_BID" {
		t.Fatalf("紧急卖出应按买一价 10.04 限价卖出，got %+v", ds)
	}
	// 买一价高于现价/低于跌停价的异常数据要夹取到合法范围。
	qq := q
	qq.Bid1 = 10.5
	ds2 := sampleBuy(80, 0.9, 2.0, 10.05, 10)
	ds2.Action, ds2.Signals = "sell", []string{"stop", "stop"}
	ds2.ATR = 0.1
	planSellExecution(&ds2, qq, now)
	if ds2.LimitPrice > qq.Price+1e-9 {
		t.Fatalf("买一价夹取后不得高于现价: %+v", ds2)
	}
	// 无盘口（Bid1=0）时紧急卖出仍走市价，保证止损优先成交。
	qNoBook := q
	qNoBook.Bid1 = 0
	ds3 := sampleBuy(80, 0.9, 2.0, 10.05, 10)
	ds3.Action, ds3.Signals = "sell", []string{"stop", "stop"}
	ds3.ATR = 0.1
	planSellExecution(&ds3, qNoBook, now)
	if ds3.OrderType != "market" || ds3.ReasonCode != "SELL_URGENT_MARKET" {
		t.Fatalf("无盘口时紧急卖出应回退市价: %+v", ds3)
	}
	// S1 超时升级：有买一价时转买一价限价卖出。
	dS1 := sampleBuy(80, 0.6, 2.0, 10.05, 10)
	dS1.Action, dS1.Signals = "sell", []string{"AI复核", "exit"}
	dS1.ExecPolicy = ExecPolicyVersion
	planSellExecution(&dS1, q, now)
	if dS1.ExecTier != "S1" {
		t.Fatalf("want S1 got %+v", dS1)
	}
	snap := parseExecSnapshot(riskSnapshotJSON(dS1))
	snap.StepNo = 1
	nd, ok := repricePolicySell(dS1, q, snap, dS1.LimitPrice, now.Add(15*time.Minute), now.Add(-15*time.Minute))
	if !ok || nd.ExecTier != "S2" || nd.OrderType != "limit" || !near(nd.LimitPrice, 10.04) || nd.ReasonCode != "SELL_WATCH_TIMEOUT_BID" {
		t.Fatalf("S1 超时应转买一价卖出: ok=%v %+v", ok, nd)
	}
}

func TestRepricePolicyBuyLadder(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 30, 0, 0, execChinaTZ)
	q := model.Stock{Code: "sh600000", Price: 10.05, Ask1: 10.03, Bid1: 10.02, LimitUp: 11, LimitDown: 9}
	d := sampleBuy(90, 0.95, 2.5, 10.05, 10)
	d.Stop = 9.5
	d.Target = 10.05 + 2.8*(10.05-9.5)
	d.ATR = 0.1
	planBuyExecution(&d, q, now, 54)
	if d.ExecTier != "B2" {
		t.Fatalf("want B2 got %+v", d)
	}
	oldLimit := d.LimitPrice
	if !near(oldLimit, 10.03) {
		t.Fatalf("initial B2 limit=%v want 10.03", oldLimit)
	}
	snap := parseExecSnapshot(riskSnapshotJSON(d))
	if snap.PolicyVersion != ExecPolicyVersion || snap.Tier != "B2" || snap.OriginalLimit != 10 {
		t.Fatalf("snapshot missing policy fields: %+v raw=%s", snap, riskSnapshotJSON(d))
	}
	// 冷却期内不追价
	if _, ok := repricePolicyBuy(d, q, snap, oldLimit, now, now.Add(-1*time.Minute)); ok {
		t.Fatal("冷却期内不应重报价")
	}
	// 冷却结束：单步 ≤0.20A，从 10.03 升至 10.05（上限 10.06 且受单步限制）
	nd, ok := repricePolicyBuy(d, q, snap, oldLimit, now, now.Add(-10*time.Minute))
	if !ok || nd.ExecTier != "B2" || nd.StepNo != 1 || nd.ReasonCode != "BUY_STEP_UP" {
		t.Fatalf("expected step up got ok=%v %+v", ok, nd)
	}
	if !near(nd.LimitPrice, 10.05) {
		t.Fatalf("step up limit=%v want 10.05", nd.LimitPrice)
	}
	// 次数用尽后不再追价
	snapFull := snap
	snapFull.StepNo = 2
	if _, ok := repricePolicyBuy(d, q, snapFull, oldLimit, now, now.Add(-10*time.Minute)); ok {
		t.Fatal("B2 追价次数用尽后不应再上浮")
	}
	// 信心回落到 B0：撤回原始低吸价，不保留高追额度
	dLow := d
	dLow.ExecTier, dLow.MaxSteps, dLow.Urgency = "B0", 0, 0
	ndLow, ok := repricePolicyBuy(dLow, q, snap, oldLimit, now, now.Add(-10*time.Minute))
	if !ok || ndLow.ReasonCode != "BUY_RETREAT_LOW_BID" || !near(ndLow.LimitPrice, 10) {
		t.Fatalf("expected retreat to 10 got ok=%v %+v", ok, ndLow)
	}
}

func TestRepriceBuyTimeoutFallback(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 30, 0, 0, execChinaTZ)
	q := model.Stock{Code: "sh600000", Price: 10.05, LimitUp: 12, LimitDown: 9}
	d := sampleBuy(90, 0.95, 2.5, 10.05, 10)
	d.Stop = 9.5
	d.Target = 10.05 + 2.8*(10.05-9.5)
	d.ATR = 0.1
	planBuyExecution(&d, q, now, 54)
	if d.ExecTier != "B2" {
		t.Fatalf("want B2 got %+v", d)
	}
	oldLimit := d.LimitPrice
	snap := parseExecSnapshot(riskSnapshotJSON(d))
	qUp := q
	qUp.Price = 10.12 // 已明显脱离买区（> oldLimit+tol）但仍在盈亏比/风险上限内
	// 未满 15 分钟不兜底
	if _, ok := repriceBuyTimeoutFallback(d, qUp, snap, oldLimit, now, now.Add(-10*time.Minute)); ok {
		t.Fatal("未满 15 分钟不应触发超时兜底")
	}
	// 现价仍贴着买区不兜底
	if _, ok := repriceBuyTimeoutFallback(d, q, snap, oldLimit, now, now.Add(-20*time.Minute)); ok {
		t.Fatal("现价未脱离买区不应兜底")
	}
	// 14:45 后不追价兜底
	late := time.Date(2026, 12, 18, 14, 50, 0, 0, execChinaTZ)
	if _, ok := repriceBuyTimeoutFallback(d, qUp, snap, oldLimit, late, late.Add(-20*time.Minute)); ok {
		t.Fatal("14:45 后不应触发超时兜底")
	}
	// 涨停封板不兜底
	qLimit := qUp
	qLimit.Price = qLimit.LimitUp
	if _, ok := repriceBuyTimeoutFallback(d, qLimit, snap, oldLimit, now, now.Add(-20*time.Minute)); ok {
		t.Fatal("涨停价不应触发超时兜底")
	}
	// 超过盈亏比/风险硬约束上限不兜底
	qTooHigh := q
	qTooHigh.Price = 11.2
	qTooHigh.LimitUp = 13
	if _, ok := repriceBuyTimeoutFallback(d, qTooHigh, snap, oldLimit, now, now.Add(-20*time.Minute)); ok {
		t.Fatal("超过硬约束上限不应兜底")
	}
	// 低信心 B0 不兜底
	b0 := d
	b0.ExecTier = "B0"
	if _, ok := repriceBuyTimeoutFallback(b0, qUp, snap, oldLimit, now, now.Add(-20*time.Minute)); ok {
		t.Fatal("B0 不应触发超时兜底")
	}
	// B1 允许更紧幅度的超时保护限价（E+0.75A 封顶）
	b1 := d
	b1.ExecTier = "B1"
	qB1 := q
	qB1.Price = 10.07
	if ndB1, ok := repriceBuyTimeoutFallback(b1, qB1, snap, 10.01, now, now.Add(-20*time.Minute)); !ok ||
		ndB1.ReasonCode != "BUY_TIMEOUT_PROTECT" || ndB1.LimitPrice > 10.075+1e-9 || ndB1.LimitPrice+1e-9 < qB1.Price {
		t.Fatalf("B1 应收敛到 E+0.75A 内的保护限价: ok=%v %+v", ok, ndB1)
	}
	// 正常兜底：转保护限价，限价不低于现价且不超过硬约束上限
	nd, ok := repriceBuyTimeoutFallback(d, qUp, snap, oldLimit, now, now.Add(-20*time.Minute))
	if !ok || nd.ReasonCode != "BUY_TIMEOUT_PROTECT" || nd.OrderType != "limit" {
		t.Fatalf("expected timeout protect got ok=%v %+v", ok, nd)
	}
	if nd.LimitPrice+1e-9 < qUp.Price || nd.LimitPrice > qUp.LimitUp {
		t.Fatalf("保护限价=%v 应 >= 现价 %.2f 且 <= 涨停 %.2f", nd.LimitPrice, qUp.Price, qUp.LimitUp)
	}
	capLimit := buyHardCaps(nd, qUp, qUp.Price, execBuyB3Odds, execBuyB3Risk)
	if nd.LimitPrice > capLimit+1e-9 {
		t.Fatalf("保护限价=%v 超过硬约束上限 %.4f", nd.LimitPrice, capLimit)
	}
	// 已兜底过的挂单不再重复兜底或阶梯重报价
	snapProt := parseExecSnapshot(riskSnapshotJSON(nd))
	if snapProt.ReasonCode != "BUY_TIMEOUT_PROTECT" {
		t.Fatalf("兜底快照缺少 reason_code: %+v", snapProt)
	}
	qHigher := qUp
	qHigher.Price = 10.2
	if _, ok := repriceBuyTimeoutFallback(nd, qHigher, snapProt, nd.LimitPrice, now.Add(20*time.Minute), now.Add(-40*time.Minute)); ok {
		t.Fatal("已兜底挂单不应重复兜底")
	}
	if _, ok := repricePolicyBuy(nd, qHigher, snapProt, nd.LimitPrice, now.Add(20*time.Minute), now.Add(-40*time.Minute)); ok {
		t.Fatal("已兜底挂单不应再被阶梯重报价")
	}
}

func TestReconcileBuyTimeoutProtectMutation(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 30, 0, 0, execChinaTZ)
	oldNow := loopNow
	loopNow = func() time.Time { return now }
	defer func() { loopNow = oldNow }()
	q := model.Stock{Code: "sh600000", Price: 10.05, LimitUp: 12, LimitDown: 9}
	d := sampleBuy(90, 0.95, 2.5, 10.05, 10)
	d.Stop = 9.5
	d.Target = 10.05 + 2.8*(10.05-9.5)
	d.ATR = 0.1
	planBuyExecution(&d, q, now, 54)
	snap := riskSnapshotJSON(d)
	order := model.Order{ID: 81, Code: "sh600000", Side: "buy", Status: "submitted", OrderType: "limit",
		Actor: "ai_auto", Shares: 1000, LimitPrice: d.LimitPrice, RiskJSON: snap, CreatedAt: now.Add(-20 * time.Minute)}
	gw := &cancelFakeGW{fakeOrderGateway: &fakeOrderGateway{}}
	l := newReconcileLoop([]model.Order{order}, gw)
	passed := []model.Decision{d}
	qUp := q
	qUp.Price = 10.12
	l.reconcilePendingBuyOrders(passed, map[string]model.Stock{"sh600000": qUp})
	if len(gw.canceled) != 1 || gw.canceled[0] != 81 || !strings.Contains(gw.reasons[0], "超时未成交转保护限价") {
		t.Fatalf("expected timeout protect cancel, got canceled=%v reasons=%v", gw.canceled, gw.reasons)
	}
	if passed[0].OrderType != "limit" || passed[0].ReasonCode != "BUY_TIMEOUT_PROTECT" || passed[0].LimitPrice+1e-9 < qUp.Price {
		t.Fatalf("decision not mutated for protective re-place: %+v", passed[0])
	}
}

func TestPlanSellExecutionTiers(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, execChinaTZ)
	q := model.Stock{Code: "sh600000", Price: 11.0, LimitUp: 12.1, LimitDown: 9.9}
	base := model.Decision{
		Code: "sh600000", Action: "sell", Shares: 300, Price: 11.0, Stop: 9.5, Target: 12.0,
		ATR: 0.2, CostBasis: 10.0, Signals: []string{"策略", "take"}, Reason: "分批止盈①：达到1.0R",
	}
	d := base
	planSellExecution(&d, q, now)
	if d.ExecTier != "S0" || d.OrderType != "limit" || d.MaxSteps != 3 {
		t.Fatalf("S0 unexpected: %+v", d)
	}
	if !near(d.LimitPrice, 11.02) {
		t.Fatalf("S0 limit=%v want 11.02", d.LimitPrice)
	}

	stop := base
	stop.Signals = []string{"策略", "stop"}
	stop.Reason = "策略止损"
	planSellExecution(&stop, q, now)
	if stop.ExecTier != "S2" || stop.OrderType != "market" || stop.LimitPrice != 0 {
		t.Fatalf("S2 stop unexpected: %+v", stop)
	}

	llm := model.Decision{Code: "sh600000", Action: "sell", Shares: 300, Price: 11, ATR: 0.2,
		Confidence: 0.62, Signals: []string{"AI复核", "exit"}, Reason: "AI复核退出"}
	planSellExecution(&llm, q, now)
	if llm.ExecTier != "S1" || llm.OrderType != "limit" || !near(llm.LimitPrice, 10.97) {
		t.Fatalf("S1 unexpected: %+v", llm)
	}
	llmHigh := llm
	llmHigh.Confidence, llmHigh.ExecPolicy, llmHigh.ExecTier = 0.85, "", ""
	planSellExecution(&llmHigh, q, now)
	if llmHigh.ExecTier != "S2" || llmHigh.OrderType != "market" {
		t.Fatalf("LLM 高置信应 S2 市价: %+v", llmHigh)
	}
}

func TestRepricePolicySellS0AndS1Upgrade(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 30, 0, 0, execChinaTZ)
	q := model.Stock{Code: "sh600000", Price: 11.0, LimitUp: 12.1, LimitDown: 9.9}
	d := model.Decision{Code: "sh600000", Action: "sell", Shares: 300, Price: 11.0, Stop: 9.5, Target: 12.0,
		ATR: 0.2, CostBasis: 10.0, Signals: []string{"策略", "take"}, Reason: "分批止盈①"}
	planSellExecution(&d, q, now)
	snap := parseExecSnapshot(riskSnapshotJSON(d))
	old := d.LimitPrice
	if _, ok := repricePolicySell(d, q, snap, old, now, now.Add(-5*time.Minute)); ok {
		t.Fatal("S0 耐心期内不应让价")
	}
	nd, ok := repricePolicySell(d, q, snap, old, now, now.Add(-10*time.Minute))
	if !ok || nd.ExecTier != "S0" || nd.ReasonCode != "SELL_STEP_DOWN" || nd.StepNo != 1 {
		t.Fatalf("S0 step down unexpected ok=%v %+v", ok, nd)
	}
	if !near(nd.LimitPrice, 10.99) {
		t.Fatalf("S0 step down limit=%v want 10.99", nd.LimitPrice)
	}
	// 累计让价不破成本×1.002 与止损底线
	if nd.LimitPrice < nd.CostBasis*1.002-1e-9 || nd.LimitPrice < nd.Stop-1e-9 {
		t.Fatalf("S0 让价突破底线: %+v", nd)
	}

	llm := model.Decision{Code: "sh600000", Action: "sell", Shares: 300, Price: 11, ATR: 0.2,
		Confidence: 0.62, Signals: []string{"AI复核", "exit"}, Reason: "AI复核退出"}
	planSellExecution(&llm, q, now)
	snapS1 := parseExecSnapshot(riskSnapshotJSON(llm))
	oldS1 := llm.LimitPrice
	// 第一个检查周期让价一档
	s1a, ok := repricePolicySell(llm, q, snapS1, oldS1, now, now.Add(-10*time.Minute))
	if !ok || s1a.ExecTier != "S1" || s1a.ReasonCode != "SELL_WATCH_STEP_DOWN" {
		t.Fatalf("S1 step down unexpected ok=%v %+v", ok, s1a)
	}
	// 第二个检查周期仍未成交 → 升级 S2 市价
	snapS1b := snapS1
	snapS1b.StepNo = 1
	s1b, ok := repricePolicySell(s1a, q, snapS1b, s1a.LimitPrice, now, now.Add(-10*time.Minute))
	if !ok || s1b.ExecTier != "S2" || s1b.OrderType != "market" || s1b.ReasonCode != "SELL_WATCH_TIMEOUT_MARKET" {
		t.Fatalf("S1 timeout upgrade unexpected ok=%v %+v", ok, s1b)
	}
}

func TestReconcilePolicyBuyRepricesPending(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 30, 0, 0, execChinaTZ)
	q := model.Stock{Code: "sh600000", Price: 10.05, Ask1: 10.03, Bid1: 10.02, LimitUp: 11, LimitDown: 9}
	d := sampleBuy(90, 0.95, 2.5, 10.05, 10)
	d.Stop = 9.5
	d.Target = 10.05 + 2.8*(10.05-9.5)
	d.ATR = 0.1
	planBuyExecution(&d, q, now, 54)
	snap := riskSnapshotJSON(d)
	order := model.Order{ID: 77, Code: "sh600000", Side: "buy", Status: "submitted", OrderType: "limit",
		Actor: "ai_auto", Shares: 1000, LimitPrice: d.LimitPrice, RiskJSON: snap, CreatedAt: now.Add(-10 * time.Minute)}
	gw := &cancelFakeGW{fakeOrderGateway: &fakeOrderGateway{}}
	l := newReconcileLoop([]model.Order{order}, gw)
	passed := []model.Decision{d}
	l.reconcilePendingBuyOrders(passed, map[string]model.Stock{"sh600000": q})
	if len(gw.canceled) != 1 || gw.canceled[0] != 77 {
		t.Fatalf("expected cancel pending buy 77, got %v (%v)", gw.canceled, gw.reasons)
	}
	if len(gw.reasons) != 1 || !strings.Contains(gw.reasons[0], "阶梯重报价") {
		t.Fatalf("cancel reason unexpected: %v", gw.reasons)
	}
	if passed[0].StepNo != 1 || !near(passed[0].LimitPrice, 10.05) {
		t.Fatalf("decision not mutated for re-place: %+v", passed[0])
	}
}

func TestReconcilePolicySellStepDownAndUrgentCancel(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 30, 0, 0, execChinaTZ)
	q := model.Stock{Code: "sh600000", Price: 11.0, LimitUp: 12.1, LimitDown: 9.9, Name: "测试"}
	d := model.Decision{Code: "sh600000", Action: "sell", Shares: 300, Price: 11.0, Stop: 9.5, Target: 12.0,
		ATR: 0.2, CostBasis: 10.0, Signals: []string{"策略", "take"}, Reason: "分批止盈①"}
	planSellExecution(&d, q, now)
	snap := riskSnapshotJSON(d)
	order := model.Order{ID: 88, Code: "sh600000", Side: "sell", Status: "submitted", OrderType: "limit",
		Actor: "ai_auto", Shares: 300, LimitPrice: d.LimitPrice, RiskJSON: snap, CreatedAt: now.Add(-10 * time.Minute)}
	gw := &cancelFakeGW{fakeOrderGateway: &fakeOrderGateway{}}
	l := newReconcileLoop([]model.Order{order}, gw)
	passed := []model.Decision{d}
	l.reconcilePendingBuyOrders(passed, map[string]model.Stock{"sh600000": q})
	if len(gw.canceled) != 1 || gw.canceled[0] != 88 || !strings.Contains(gw.reasons[0], "卖出阶梯让价") {
		t.Fatalf("expected S0 step-down cancel, got canceled=%v reasons=%v", gw.canceled, gw.reasons)
	}
	if passed[0].ExecTier != "S0" || passed[0].LimitPrice >= order.LimitPrice || passed[0].StepNo != 1 {
		t.Fatalf("S0 decision not mutated for re-place: %+v", passed[0])
	}

	// 最新决策转为紧急市价：撤旧限价卖单（后续执行市价）
	urgent := d
	urgent.ExecTier, urgent.OrderType, urgent.LimitPrice, urgent.Urgency = "S2", "market", 0, 2
	gw2 := &cancelFakeGW{fakeOrderGateway: &fakeOrderGateway{}}
	l2 := newReconcileLoop([]model.Order{order}, gw2)
	passed2 := []model.Decision{urgent}
	l2.reconcilePendingBuyOrders(passed2, map[string]model.Stock{"sh600000": q})
	if len(gw2.canceled) != 1 || !strings.Contains(gw2.reasons[0], "紧急市价卖出") {
		t.Fatalf("expected urgent sell cancel, got canceled=%v reasons=%v", gw2.canceled, gw2.reasons)
	}
	if passed2[0].OrderType != "market" || passed2[0].LimitPrice != 0 {
		t.Fatalf("urgent decision should stay market: %+v", passed2[0])
	}
}

func TestMergeReviewBuyConfidencePreserved(t *testing.T) {
	acct := &model.Account{}
	base := []model.Decision{{Code: "sh600000", Action: "buy", Shares: 100, OrderType: "limit", LimitPrice: 9.9}}
	review := []model.Decision{{Code: "sh600000", Action: "buy", Confidence: 0.88, Reason: "批准买入"}}
	out, _ := mergeStrategyReviewAudit(acct, base, review, reviewLimits{MinSellConfidence: 0.5, MaxExtraExits: 2}, "")
	if len(out) != 1 || !near(out[0].Confidence, 0.88) {
		t.Fatalf("buy review confidence not preserved: %+v", out)
	}
}
