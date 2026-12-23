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
	if cfg.HorizonDays != 2 || cfg.MinEV2Pct <= 0 || cfg.MinRR2 < 1.8 {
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
	u1, r1, rr1, p1, ev1 := rotationEdge(near, q, 72, 0.65, 9.9, 0.23, cfg)
	u2, _, rr2, _, ev2 := rotationEdge(far, q, 72, 0.65, 9.9, 0.23, cfg)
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

func TestDailySatelliteUsesCappedBucket(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	cfg.MinEV2Pct = 0.99 // 强制核心仓不买，验证只走卫星仓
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
