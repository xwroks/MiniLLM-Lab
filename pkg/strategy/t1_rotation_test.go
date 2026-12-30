package strategy

import (
	"math"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestT1RotationPluginRegistered(t *testing.T) {
	if !PluginExists("t1_rotation_v2") {
		t.Fatal("t1_rotation_v2 应已注册")
	}
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	if !cfg.EnableT1Rotation {
		t.Fatal("t1_rotation_v2 应启用 EnableT1Rotation")
	}
	if cfg.HorizonDays != 2 || cfg.MinEV2Pct <= 0 || cfg.MinEV2Pct > 0.01 || cfg.MinRR2 < 1.2 {
		t.Fatalf("轮动参数异常: %+v", cfg)
	}
	if cfg.ReserveSlots < 1 || cfg.MinStopPct <= 0 || cfg.MaxHoldDays <= 0 {
		t.Fatalf("轮动槽位/止损/持有期参数异常: %+v", cfg)
	}
	if !cfg.EnableDailySatellite || cfg.SatelliteMaxWeight <= 0 || cfg.SatelliteMaxWeight > 0.05 || cfg.SatelliteMaxPositions < 1 {
		t.Fatalf("日频卫星仓参数异常（资金上限必须<=5%%）: %+v", cfg)
	}
}

// 卫星仓硬顶不可被外部配置放宽：资金上限固定 5%、最多 2 只。
func TestSatelliteHardCapsNormalized(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	cfg.SatelliteMaxWeight = 0.20
	cfg.SatelliteMaxPositions = 5
	got := cfg.normalized()
	if got.SatelliteMaxWeight != 0.05 {
		t.Fatalf("卫星仓资金上限应强制 5%%，实际 %.2f", got.SatelliteMaxWeight)
	}
	if got.SatelliteMaxPositions != 2 {
		t.Fatalf("卫星仓最多只数应强制 2，实际 %d", got.SatelliteMaxPositions)
	}
}

func TestRotationEdgeRewardsRoom(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	q := model.Stock{Code: "sh600000", Price: 10}
	near := Metrics{ATR: 0.2, High20: 10.4, MA5: 10.1, MA10: 10.0, MA20: 9.8, MA60: 9.5, RSI: 60, Ret5: 0.03, VolRatio: 1.3}
	far := near
	far.High20 = 11.4
	u1, r1, rr1, p1, ev1 := rotationEdge(near, q, 72, 0.65, 9.9, 0.23, cfg, RegimeNeutral, "强势回踩")
	u2, _, rr2, _, ev2 := rotationEdge(far, q, 72, 0.65, 9.9, 0.23, cfg, RegimeNeutral, "强势回踩")
	if u1 <= 0 || r1 <= 0 || rr1 <= 0 || p1 <= 0 || ev1 == 0 {
		t.Fatalf("期望收益字段不应为空: u=%.4f r=%.4f rr=%.2f p=%.2f ev=%.4f", u1, r1, rr1, p1, ev1)
	}
	if u2 <= u1 || rr2 <= rr1 {
		t.Fatalf("上方空间更大时应获得更高空间/盈亏比: near=%.2f/%.2f far=%.2f/%.2f", u1, rr1, u2, rr2)
	}
	if math.IsNaN(ev2) || math.IsInf(ev2, 0) {
		t.Fatalf("EV2 非法: %v", ev2)
	}
}

func TestRotationHoldingT1LockedAndT2Fail(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, tradingTZ)
	m := Metrics{ATR: 0.2, MA5: 10.2, MA10: 10.0, MA20: 9.8, MA60: 9.5, RSI: 58, Ret5: 0.02, VolRatio: 1.4, High20: 10.6}
	q := model.Stock{Code: "sh600001", Name: "测试一", Price: 10.0}
	pos := &model.Position{Code: q.Code, Name: q.Name, Shares: 1000, AvgCost: 10.0, BuyDate: "2026-12-22", HighSinceBuy: 10.2}
	h, act := holdingPlanWith(pos, q, m, cfg, now, holdContext{tradingDays: 0, tradingDaysValid: true})
	if act != nil {
		t.Fatalf("当日买入 T+1 锁定不应卖出: %+v", act)
	}
	if h.State == "" || h.State[:3] != "T+1" {
		t.Fatalf("应标记 T+1 锁定状态，实际=%q", h.State)
	}

	// T+2 仍只有 +0.5% 浮盈：触发轮动时间退出。
	q2 := model.Stock{Code: "sh600002", Name: "测试二", Price: 10.05}
	pos2 := &model.Position{Code: q2.Code, Name: q2.Name, Shares: 1000, AvgCost: 10.0, BuyDate: "2026-12-18", HighSinceBuy: 10.2}
	_, act2 := holdingPlanWith(pos2, q2, m, cfg, now, holdContext{tradingDays: 2, tradingDaysValid: true})
	if act2 == nil || act2.Side != "sell" || act2.Kind != "rotate_time" {
		t.Fatalf("T+2 未达预期应轮动退出，实际=%+v", act2)
	}
}

func TestRotationHoldingStrongWinnerRetained(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, tradingTZ)
	m := Metrics{ATR: 0.18, MA5: 10.2, MA10: 10.0, MA20: 9.7, MA60: 9.2, RSI: 62, Ret5: 0.06, VolRatio: 1.5, High20: 11.5}
	q := model.Stock{Code: "sh600003", Name: "测试三", Price: 10.3}
	pos := &model.Position{Code: q.Code, Name: q.Name, Shares: 1000, AvgCost: 10.0, BuyDate: "2026-12-18", HighSinceBuy: 10.35, TakeStage: 1}
	h, act := holdingPlanWith(pos, q, m, cfg, now, holdContext{tradingDays: 2, tradingDaysValid: true})
	if act != nil {
		t.Fatalf("强势浮盈且 HoldScore/空间达标不应卖出: %+v", act)
	}
	if h.HoldScore < cfg.HoldMinScore || h.RemainingUpsidePct < cfg.HoldMinUpsidePct || h.State != "强势保留" {
		t.Fatalf("应标记强势保留: %+v", h)
	}
}

func TestRotationEvictionReplacesWeakHolding(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	cfg.MaxPositions = 2
	cfg.ReserveSlots = 1
	now := time.Date(2026, 12, 22, 10, 30, 0, 0, tradingTZ)
	p := &Plan{
		Holdings: []Holding{{
			Code: "sh600010", Name: "弱持仓", HoldScore: 35, HoldEV2: 0.001, ATR: 0.2, Stop: 9.5, Target: 11,
			State: "观察",
		}},
	}
	acct := &model.Account{Positions: []model.Position{{
		Code: "sh600010", Name: "弱持仓", Shares: 1000, AvgCost: 10.2, BuyDate: "2026-12-18", HighSinceBuy: 10.3,
	}}}
	quotes := map[string]model.Stock{
		"sh600010": {Code: "sh600010", Name: "弱持仓", Price: 10.0},
		"sh600020": {Code: "sh600020", Name: "强候选", Price: 10.0},
	}
	ranked := []Candidate{{Code: "sh600020", Name: "强候选", Price: 10.0, Score: 78, EV2: 0.05, RR2: 2.3, DayPos: 60}}
	ev := rotationEviction(p, acct, quotes, ranked, cfg, now)
	if ev == nil || ev.Side != "sell" || ev.Kind != "rotate" || ev.Code != "sh600010" {
		t.Fatalf("应触发机会成本换股卖出弱持仓，实际=%+v", ev)
	}
}

// 卫星仓按独立额度归类：小额既有持仓计入卫星仓，不阻断同日继续补足到 2 只/5% 上限；
// 大额核心仓持仓才阻断卫星仓。
func TestSatelliteHoldingStatsDistinguishesCoreAndSatellite(t *testing.T) {
	equity := 100_000.0
	singleWeight := 0.05 / 2 // 2.5% 单只卫星额度
	quotes := map[string]model.Stock{
		"sh600926": {Code: "sh600926", Price: 18.0},
		"sh600877": {Code: "sh600877", Price: 11.8},
	}
	remaining := []model.Position{
		{Code: "sh600926", Shares: 100, AvgCost: 18.31}, // 1,800 元，卫星仓
		{Code: "sh600877", Shares: 600, AvgCost: 11.76}, // 7,080 元，核心仓
	}
	satCount, satValue, coreHeld := satelliteHoldingStats(remaining[:1], quotes, equity, singleWeight)
	if satCount != 1 || satValue != 1800 || coreHeld {
		t.Fatalf("既有卫星仓应计入卫星额度且不阻断：count=%d value=%.2f coreHeld=%v", satCount, satValue, coreHeld)
	}
	satCount, _, coreHeld = satelliteHoldingStats(remaining, quotes, equity, singleWeight)
	if satCount != 1 || !coreHeld {
		t.Fatalf("大额核心仓持仓必须阻断卫星仓：count=%d coreHeld=%v", satCount, coreHeld)
	}
}

// 熊市下核心仓按 4% 门槛不买时，卫星仓必须接棒维持每日参与；核心仓门槛保持不变。
func TestDailySatelliteEnabledInBearRegime(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	if cfg.MinEV2Pct != 0.005 {
		t.Fatalf("核心仓 EV 门槛应为可实现的 0.5%%，实际 %.4f", cfg.MinEV2Pct)
	}
	cfg.MinEV2Pct = 0.99 // 强制核心仓不买，验证只走卫星仓
	cfg.EnableTactical = false
	cfg.SatelliteMinEV2Pct = 0.0001
	cfg.SatelliteMinScore = 1
	cfg.SatelliteMinTicket = 100
	bars := uptrend(120, 10, 0.02)
	for i := range bars {
		bars[i].Volume = 100_000_000
	}
	bars[len(bars)-10].High = 19.2 // 制造可观察的上方空间，使卫星仓 EV/RR 落在可执行区间
	last := bars[len(bars)-1]
	quotes := map[string]model.Stock{
		"sh600000": {
			Code: "sh600000", Name: "测试股", Price: last.Close, PrevClose: bars[len(bars)-2].Close,
			High: last.Close * 1.005, Low: last.Close * 0.995, Volume: 100_000_000, Amount: last.Close * 100_000_000,
			LimitUp: last.Close * 1.1,
		},
	}
	idx := downtrend(120, 4000, 5)
	plan := Analyze(&model.Account{Cash: 1_000_000}, quotes, map[string][]model.Bar{"sh600000": bars}, idx, map[string]string{"sh600000": "银行"}, cfg)
	if plan.Regime != RegimeBear {
		t.Fatalf("regime = %s, want bear", plan.Regime)
	}
	found := false
	for _, a := range plan.Actions {
		if a.Side != "buy" {
			continue
		}
		found = true
		if a.Line != "satellite" || !strings.Contains(a.Reason, "日频卫星仓") {
			t.Fatalf("熊市应由卫星仓接棒，实际=%+v", a)
		}
		if float64(a.Shares)*a.Price > plan.Equity*cfg.SatelliteMaxWeight+0.01 {
			t.Fatalf("熊市卫星仓金额 %.2f 超过 %.1f%% 上限", float64(a.Shares)*a.Price, cfg.SatelliteMaxWeight*100)
		}
	}
	if !found {
		t.Fatalf("熊市核心仓不出手时应生成卫星仓买入，candidates=%+v notes=%v", plan.Candidates, plan.Notes)
	}
}

func TestSatelliteEligibilityAcceptsLiveBearCandidates(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	if cfg.SatelliteMinScore != 45 || cfg.SatelliteMinEV2Pct != 0.001 || cfg.SatelliteMinRR2 != 1.5 {
		t.Fatalf("卫星仓门槛应为评分45/净EV0.1%%/盈亏比1.5，实际 score=%.0f ev=%.4f rr=%.2f", cfg.SatelliteMinScore, cfg.SatelliteMinEV2Pct, cfg.SatelliteMinRR2)
	}
	if cfg.MinEV2Pct != 0.005 || cfg.MinScore != 55 || cfg.MinRR2 != 1.3 {
		t.Fatalf("核心仓门槛异常：MinEV2=%.4f MinScore=%.0f MinRR2=%.2f", cfg.MinEV2Pct, cfg.MinScore, cfg.MinRR2)
	}
	if cfg.TacticalMinScore != 48 || cfg.TacticalMinEV2Pct != 0.0005 || cfg.TacticalMinRR2 != 1.2 {
		t.Fatalf("机动仓门槛异常：%+v", cfg)
	}
	// 2026-12-28 熊市真实候选画像：评分47–50、RR2达标、校准净EV为正才允许卫星仓。
	live := Candidate{Score: 47.62, RR2: 3.24, EV2: 0.0015, DayPos: 41, Odds: 3.24}
	if !satelliteCandidateEligible(live, cfg) {
		t.Fatalf("熊市正EV候选应进入卫星仓：%+v", live)
	}
	if satelliteCandidateEligible(Candidate{Score: 47.38, RR2: 1.4, EV2: 0.0015, DayPos: 69, Odds: 1.4}, cfg) {
		t.Fatal("盈亏比不足的候选不得进入卫星仓")
	}
	if satelliteCandidateEligible(Candidate{Score: 47, RR2: 2.5, EV2: -0.004, DayPos: 50, Odds: 2.5}, cfg) {
		t.Fatal("负EV候选不得进入卫星仓")
	}
	if satelliteCandidateEligible(Candidate{Score: 44, RR2: 2.5, EV2: 0.0015, DayPos: 50, Odds: 2.5}, cfg) {
		t.Fatal("评分低于45的候选不得进入卫星仓")
	}
	// normalized 必须把显式配置的负门槛收敛回正门槛，禁止负 EV 卫星仓。
	cfg2 := DefaultConfig()
	cfg2.EnableT1Rotation = true
	cfg2.EnableDailySatellite = true
	cfg2.SatelliteMinEV2Pct = -0.005
	if got := cfg2.normalized().SatelliteMinEV2Pct; got != 0.001 {
		t.Fatalf("normalized 未收敛负卫星EV门槛：%.4f", got)
	}
	cfg2.EnableTactical = true
	cfg2.TacticalMinEV2Pct = -0.002
	if got := cfg2.normalized().TacticalMinEV2Pct; got != 0.0005 {
		t.Fatalf("normalized 未收敛负机动EV门槛：%.4f", got)
	}
}

func TestCoreTargetWeightBandAndMinTicket(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	if cfg.MinTicket != 5000 {
		t.Fatalf("主仓最小单笔应为 5000 元，实际 %.0f", cfg.MinTicket)
	}
	if cfg.CoreMinWeight != 0.12 || cfg.CoreMaxWeight != 0.15 {
		t.Fatalf("核心目标仓位应为 12%%–15%%，实际 %.2f–%.2f", cfg.CoreMinWeight, cfg.CoreMaxWeight)
	}
	if cfg.MaxSingleWeight != 0.18 {
		t.Fatalf("单票硬上限应保持 18%%，实际 %.2f", cfg.MaxSingleWeight)
	}
	cfg.MinEV2Pct = 0.0001 // 强制核心仓通道触发，验证目标仓位带
	cfg.EnableTactical = false
	cfg.EnableDailySatellite = false
	cfg.MinScore = 1
	bars := uptrend(120, 10, 0.03)
	bars[len(bars)-1].Volume = 3_000_000
	idx := uptrend(120, 3000, 3)
	last := bars[len(bars)-1]
	quotes := map[string]model.Stock{
		"sh600000": {
			Code: "sh600000", Name: "测试股", Price: last.Close, PrevClose: bars[len(bars)-2].Close,
			High: last.High, Low: last.Low, Amount: 2e9, LimitUp: last.Close * 1.1,
		},
	}
	plan := Analyze(&model.Account{Cash: 1_000_000}, quotes, map[string][]model.Bar{"sh600000": bars}, idx, map[string]string{"sh600000": "银行"}, cfg)
	found := false
	for _, a := range plan.Actions {
		if a.Side != "buy" || a.Line != "core" {
			continue
		}
		found = true
		value := float64(a.Shares) * a.Price
		ratio := value / plan.Equity
		if value < cfg.MinTicket {
			t.Fatalf("核心单笔 %.0f 低于最小单笔 %.0f", value, cfg.MinTicket)
		}
		if ratio < 0.12-1e-6 || ratio > 0.15+1e-6 {
			t.Fatalf("核心单票仓位 %.2f%% 超出 12%%–15%% 目标带", ratio*100)
		}
	}
	if !found {
		t.Fatalf("应生成核心仓买入，candidates=%d notes=%v", len(plan.Candidates), plan.Notes)
	}
}

func TestDailySatelliteUsesCappedBucket(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	cfg.MinEV2Pct = 0.99 // 强制核心仓不买，验证只走卫星仓
	cfg.EnableTactical = false
	cfg.SatelliteMinEV2Pct = 0.0001
	cfg.SatelliteMinScore = 0
	cfg.SatelliteMinTicket = 100
	bars := uptrend(120, 10, 0.03)
	bars[len(bars)-1].Volume = 3_000_000
	idx := uptrend(120, 3000, 3)
	last := bars[len(bars)-1]
	quotes := map[string]model.Stock{
		"sh600000": {
			Code: "sh600000", Name: "测试股", Price: last.Close, PrevClose: bars[len(bars)-2].Close,
			High: last.High, Low: last.Low, Amount: 2e9, LimitUp: last.Close * 1.1,
		},
	}
	acct := &model.Account{Cash: 1_000_000}
	plan := Analyze(acct, quotes, map[string][]model.Bar{"sh600000": bars}, idx, map[string]string{"sh600000": "银行"}, cfg)
	found := false
	for _, a := range plan.Actions {
		if a.Side != "buy" {
			continue
		}
		found = true
		if a.Line != "satellite" || !strings.Contains(a.Reason, "日频卫星仓") {
			t.Fatalf("应标记为日频卫星仓，实际=%+v", a)
		}
		if float64(a.Shares)*a.Price > plan.Equity*cfg.SatelliteMaxWeight+0.01 {
			t.Fatalf("卫星仓金额 %.2f 超过 %.1f%% 上限", float64(a.Shares)*a.Price, cfg.SatelliteMaxWeight*100)
		}
	}
	if !found {
		t.Fatalf("应生成日频卫星仓买入，candidates=%d notes=%v", len(plan.Candidates), plan.Notes)
	}
}
