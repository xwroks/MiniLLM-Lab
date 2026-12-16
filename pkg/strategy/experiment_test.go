package strategy

import (
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
)

// swingCfg 返回 swing_v1 默认生效参数（含插件 Apply）。
func swingCfg() Config {
	return swingPlugin{}.Apply(DefaultConfig())
}

// kineticScenario 构造一个“持有≥3日、浮亏、跌破 MA10 且 MA5<MA10、但未触发止损”的持仓。
func kineticScenario() (*model.Position, model.Stock, Metrics, time.Time) {
	pos := &model.Position{Code: "sh600000", Name: "测试", Shares: 1000, AvgCost: 10, BuyDate: "2024-01-02", HighSinceBuy: 10.2}
	q := model.Stock{Code: "sh600000", Price: 9.70, High: 9.80}
	m := Metrics{ATR: 0.30, MA5: 9.90, MA10: 10.00, MA60: 0}
	now := time.Date(2024, 1, 10, 15, 0, 0, 0, time.Local) // 持有 8 日
	return pos, q, m, now
}

func TestExperimentDefaultEquivalence(t *testing.T) {
	cfg := swingCfg() // Experiment 零值
	pos, q, m, now := kineticScenario()
	h1, a1 := holdingPlan(pos, q, m, cfg, now)
	h2, a2 := holdingPlanWith(pos, q, m, cfg, now, holdContext{})
	if h1 != h2 || (a1 == nil) != (a2 == nil) {
		t.Fatalf("default holdingPlan must equal zero-context holdingPlanWith: %+v/%+v vs %+v/%+v", h1, a1, h2, a2)
	}
	if a1 == nil || !strings.Contains(a1.Reason, "动能衰竭") {
		t.Fatalf("default must trigger 动能衰竭, got %+v", a1)
	}
}

func TestExperimentV1DisableKineticExit(t *testing.T) {
	cfg := swingCfg()
	pos, q, m, now := kineticScenario()
	cfg.Experiment.DisableKineticExit = true
	h, a := holdingPlan(pos, q, m, cfg, now)
	if a != nil {
		t.Fatalf("V1 must remove kinetic exit, got action %+v", a)
	}
	if h.State != "持有" {
		t.Fatalf("V1 state = %q, want 持有", h.State)
	}
}

func TestExperimentV2KineticRequiresDeepLoss(t *testing.T) {
	cfg := swingCfg()
	cfg.Experiment.KineticRequireLossR = 1.0
	pos, q, m, now := kineticScenario()
	// profitR≈-0.625（未到 -1R）：V2 不再动能衰竭。
	if _, a := holdingPlan(pos, q, m, cfg, now); a != nil {
		t.Fatalf("V2 must not trigger kinetic at profitR=-0.625, got %+v", a)
	}
	// profitR≈-1.0 及以下由初始止损先触发（数学上价格≤stop ⇔ profitR≤-1）：
	// V2 的动能衰竭分支不可达，结果与 V1 等价。
	qDeep := q
	qDeep.Price = 9.50
	cfgV1 := swingCfg()
	cfgV1.Experiment.DisableKineticExit = true
	_, aV2 := holdingPlan(pos, qDeep, m, cfg, now)
	_, aV1 := holdingPlan(pos, qDeep, m, cfgV1, now)
	if aV2 == nil || !strings.HasPrefix(aV2.Reason, "策略止损") {
		t.Fatalf("V2 deep loss should be handled by 策略止损 first, got %+v", aV2)
	}
	if aV1 == nil || aV2.Reason != aV1.Reason || aV2.Shares != aV1.Shares || aV2.Kind != aV1.Kind {
		t.Fatalf("V2 deep-loss action must equal V1: V2=%+v V1=%+v", aV2, aV1)
	}
}

func TestExperimentV3TimeStopTradingDays(t *testing.T) {
	pos := &model.Position{Code: "sh600000", Shares: 1000, AvgCost: 10, BuyDate: "2024-01-02", HighSinceBuy: 10.2}
	q := model.Stock{Code: "sh600000", Price: 10.10, High: 10.15}
	m := Metrics{ATR: 0.30, MA5: 10.05, MA10: 10.00, MA20: 10.00, MA60: 9.90}
	now := time.Date(2024, 1, 12, 15, 0, 0, 0, time.Local) // 自然日=10，交易日（1/2→1/12）=8

	cfg := swingCfg()
	cfg.Experiment.TimeStopTradingDays = true
	if _, a := holdingPlanWith(pos, q, m, cfg, now, holdContext{tradingDays: 8, tradingDaysValid: true}); a != nil {
		t.Fatalf("V3 with 8 trading days must not time-stop, got %+v", a)
	}
	h, a := holdingPlanWith(pos, q, m, cfg, now, holdContext{tradingDays: 10, tradingDaysValid: true})
	if a == nil || a.Kind != "time" || !strings.Contains(a.Reason, "持有10交易日") {
		t.Fatalf("V3 with 10 trading days must time-stop with 交易日 reason, got %+v (state=%s)", a, h.State)
	}
	// 默认口径下自然日=10 仍触发（保持旧行为）。
	if _, a := holdingPlan(pos, q, m, swingCfg(), now); a == nil || a.Kind != "time" || !strings.Contains(a.Reason, "持有10日") {
		t.Fatalf("default calendar-day time stop changed: %+v", a)
	}
	// indexBars 不可用（tradingDaysValid=false）时回退自然日，避免实盘误用。
	cfgOff := swingCfg()
	cfgOff.Experiment.TimeStopTradingDays = true
	if _, a := holdingPlanWith(pos, q, m, cfgOff, now, holdContext{tradingDays: 8, tradingDaysValid: false}); a == nil || a.Kind != "time" {
		t.Fatalf("V3 without indexBars should fall back to calendar days, got %+v", a)
	}
}

func TestExperimentV4FreezeEntryR(t *testing.T) {
	pos := &model.Position{Code: "sh600000", Shares: 1000, AvgCost: 10, BuyDate: "2024-01-02", HighSinceBuy: 10.2}
	q := model.Stock{Code: "sh600000", Price: 10.20, High: 10.25}
	m := Metrics{ATR: 0.30, MA5: 10.10, MA10: 10.05, MA20: 10.00, MA60: 9.90}
	now := time.Date(2024, 1, 5, 15, 0, 0, 0, time.Local)

	cfg := swingCfg() // ATRStopMult=1.6 → 动态 risk=0.48
	hDyn, aDyn := holdingPlanWith(pos, q, m, cfg, now, holdContext{})
	if aDyn != nil {
		t.Fatalf("dynamic baseline should hold, got %+v", aDyn)
	}
	cfg.Experiment.FreezeEntryR = true
	hFrozen, aFrozen := holdingPlanWith(pos, q, m, cfg, now, holdContext{entryRisk: 0.60})
	if aFrozen != nil {
		t.Fatalf("frozen R should hold, got %+v", aFrozen)
	}
	// 动态 profitR=(10.2-10)/0.48=0.4167→0.42；冻结 profitR=0.2/0.60=0.3333→0.33。
	if hDyn.ProfitR != 0.42 || hFrozen.ProfitR != 0.33 {
		t.Fatalf("profitR dynamic=%v frozen=%v, want 0.42 / 0.33", hDyn.ProfitR, hFrozen.ProfitR)
	}
	// 止损位仍按当前 ATR 计算（不因冻结 R 改变）；目标价用冻结 R：10+2.8*0.6=11.68。
	if hDyn.Stop != hFrozen.Stop {
		t.Fatalf("freeze R must not move stop: dyn=%v frozen=%v", hDyn.Stop, hFrozen.Stop)
	}
	if hFrozen.Target != 11.68 {
		t.Fatalf("frozen target = %v, want 11.68", hFrozen.Target)
	}
}

func TestExperimentV5Sub200Partial(t *testing.T) {
	cases := []struct {
		total         int
		pct           float64
		disableSub200 bool
		wantOld       int
		wantExp       int
	}{
		{100, 0.30, false, 0, 0},
		{100, 0.30, true, 0, 0},   // 100 股无法拆出 ≥100 剩余 → 新规则仍为 0（不适用）
		{150, 0.30, true, 0, 50}, // 开关在 100<total<200 时生效（卖 50 零股）；本回测持仓为 100 整数倍，不可达
		{200, 0.30, false, 100, 100},
		{300, 0.30, false, 100, 100},
	}
	for _, c := range cases {
		old := partialShares(c.total, c.pct)
		if old != c.wantOld {
			t.Fatalf("partialShares(%d,%.2f)=%d want %d", c.total, c.pct, old, c.wantOld)
		}
		if got := partialSharesExp(c.total, c.pct, c.disableSub200); got != c.wantExp {
			t.Fatalf("partialSharesExp(%d,%.2f,%v)=%d want %d", c.total, c.pct, c.disableSub200, got, c.wantExp)
		}
	}
}

func TestEntryRiskAtUsesEntryBarOnly(t *testing.T) {
	// 80 根稳定上涨/波动 bar；BuyDate 为第 60 根。
	bars := make([]model.Bar, 80)
	for i := range bars {
		px := 10 + float64(i)*0.05
		bars[i] = model.Bar{
			Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.Local).AddDate(0, 0, i).Format("2006-01-02"),
			Open: px, High: px + 0.2, Low: px - 0.2, Close: px + 0.1, Volume: 100000,
		}
	}
	pos := &model.Position{Code: "sh600000", AvgCost: 13.0, BuyDate: bars[60].Date}
	cfg := swingCfg()
	r := entryRiskAt(bars, pos, cfg)
	if r <= 0 {
		t.Fatalf("entryRiskAt = %v, want >0", r)
	}
	// 传入更多未来 bar 不应改变结果（只看 BuyDate 及之前）。
	barsFuture := append(append([]model.Bar(nil), bars...), model.Bar{Date: "2025-01-01", Open: 99, High: 99, Low: 1, Close: 99})
	pos2 := &model.Position{Code: "sh600000", AvgCost: 13.0, BuyDate: bars[60].Date}
	r2 := entryRiskAt(barsFuture, pos2, cfg)
	if r2 != r {
		t.Fatalf("entryRiskAt changed with future bars: %v vs %v", r2, r)
	}
	// 缺少买入日及之前 bar 时回退 0（动态 R）。
	posNo := &model.Position{Code: "sh600000", AvgCost: 13.0, BuyDate: "2023-01-01"}
	if got := entryRiskAt(bars, posNo, cfg); got != 0 {
		t.Fatalf("entryRiskAt with no entry bar = %v, want 0", got)
	}
}
