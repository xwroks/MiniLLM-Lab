package risk

import (
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
)

func pgate() *Gate {
	g := New(config.GameConfig{MinPositions: 1, MaxPositions: 20, MaxSingleWeight: 1})
	g.SetPortfolioLimits(DefaultPortfolioLimits())
	return g
}

func TestDrawdownStopBlocksNewBuy(t *testing.T) {
	g := pgate()
	g.SetEquityPeakProvider(func() float64 { return 130000 })
	acct := &model.Account{Cash: 100000}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	if _, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 100}, nil); msg == "" {
		t.Fatal("回撤 ≥20% 时应禁止新开仓")
	}
}

func TestDrawdownWarnHalvesShares(t *testing.T) {
	g := pgate()
	g.SetEquityPeakProvider(func() float64 { return 120000 }) // 回撤 16.7%
	acct := &model.Account{Cash: 100000}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 1000}, nil)
	if msg != "" || n != 500 {
		t.Fatalf("回撤预警应把新开仓规模减半: n=%d msg=%s", n, msg)
	}
}

func TestPortfolioLimitsFromConfig(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AI.RiskPerTradePct = 0.015
	cfg.AI.MaxSectorWeight = 0.28
	cfg.Execution.MaxParticipationPct = 0.005
	l := PortfolioLimitsFromConfig(cfg)
	if l.RiskPerTradePct != 0.015 || l.MaxSectorWeight != 0.28 || l.MaxLiquidityPct != 0.005 {
		t.Fatalf("阈值未对齐配置: %+v", l)
	}
	if l.DrawdownScaleStartPct != 5 || l.DrawdownWarnPct != 0 {
		t.Fatalf("回撤连续缩量未启用: %+v", l)
	}
}

func TestDrawdownContinuousScale(t *testing.T) {
	g := pgate()
	l := DefaultPortfolioLimits()
	l.DrawdownWarnPct = 0
	l.DrawdownScaleStartPct = 5
	g.SetPortfolioLimits(l)
	g.SetEquityPeakProvider(func() float64 { return 120000 }) // 回撤 16.7%
	acct := &model.Account{Cash: 100000}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 1000}, nil)
	if msg != "" || n != 500 {
		t.Fatalf("连续缩量结果异常: n=%d msg=%s", n, msg)
	}
}

func TestDrawdownNoPeakSkipsCheck(t *testing.T) {
	g := pgate()
	acct := &model.Account{Cash: 100000}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	if n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 100}, nil); msg != "" || n != 100 {
		t.Fatalf("未注入权益峰值时应跳过回撤检查: n=%d msg=%s", n, msg)
	}
}

func TestPortfolioHeatRejectsOver6R(t *testing.T) {
	g := pgate()
	acct := &model.Account{
		Cash: 30000,
		Positions: []model.Position{
			{Code: "sh600036", Shares: 7000, AvgCost: 10, CurrentPrice: 10, MarketValue: 70000},
		},
	}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	// 权益 100000，1R=1000；存量风险 5600（5.6R），新单 10000×8%=800（0.8R），合计 6.4R > 6R。
	if _, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 1000}, nil); msg == "" {
		t.Fatal("组合在险超过 6R 应被拒绝")
	}
	// 小单（200 股=2000，风险 160=0.16R，合计 5.76R）应放行。
	if n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 200}, nil); msg != "" || n != 200 {
		t.Fatalf("6R 以内应放行: n=%d msg=%s", n, msg)
	}
}

func TestPortfolioHeatRSingle(t *testing.T) {
	l := DefaultPortfolioLimits()
	acct := &model.Account{
		Cash: 50000,
		Positions: []model.Position{
			{Code: "sh600036", Shares: 5000, CurrentPrice: 10, MarketValue: 50000},
		},
	}
	if r := PortfolioHeatR(acct, l); r < 3.99 || r > 4.01 {
		t.Fatalf("期望 4R，实际 %.2fR", r)
	}
	if dd := DrawdownPct(100000, 90000); dd < 9.99 || dd > 10.01 {
		t.Fatalf("期望回撤 10%%，实际 %.2f%%", dd)
	}
	if dd := DrawdownPct(0, 90000); dd != 0 {
		t.Fatalf("无峰值时回撤应为 0，实际 %.2f", dd)
	}
}

func TestSectorConcentrationRejects(t *testing.T) {
	g := pgate()
	g.SetSectorProvider(func(code string) string {
		if code == "sh600036" || code == "sh601398" {
			return "银行"
		}
		return "综合"
	})
	acct := &model.Account{
		Cash: 65000,
		Positions: []model.Position{
			{Code: "sh600036", Shares: 3500, CurrentPrice: 10, MarketValue: 35000},
		},
	}
	q := map[string]model.Stock{"sh601398": {Code: "sh601398", Price: 10}}
	// 权益 100000；买入 10000 后银行合计 45000=45% > 40%。
	if _, msg := g.Check(acct, q, model.Decision{Code: "sh601398", Action: "buy", Shares: 1000}, nil); msg == "" {
		t.Fatal("同行业权重超过 40% 应被拒绝")
	}
	// 未知行业「综合」不计入集中度。
	q2 := map[string]model.Stock{"sz000001": {Code: "sz000001", Price: 10}}
	if n, msg := g.Check(acct, q2, model.Decision{Code: "sz000001", Action: "buy", Shares: 1000}, nil); msg != "" || n != 1000 {
		t.Fatalf("未知行业不应触发集中度拒绝: n=%d msg=%s", n, msg)
	}
}

func TestLiquidityShrinksShares(t *testing.T) {
	g := pgate()
	acct := &model.Account{Cash: 100000}
	// 当日成交额 100000，1% 上限=1000 元；股价 10 元 → 最多 100 股。
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10, Amount: 100000}}
	n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 500}, nil)
	if msg != "" || n != 100 {
		t.Fatalf("流动性约束应缩减到 100 股: n=%d msg=%s", n, msg)
	}
}

func TestLiquidityRejectsWhenBelowOneLot(t *testing.T) {
	g := pgate()
	acct := &model.Account{Cash: 100000}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10, Amount: 5000}}
	if _, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 100}, nil); msg == "" {
		t.Fatal("成交额过低不足以买入一手时应拒绝")
	}
}

func TestZeroPortfolioLimitsKeepLegacyBehavior(t *testing.T) {
	g := New(config.GameConfig{MinPositions: 1, MaxPositions: 10, MaxSingleWeight: 1})
	acct := &model.Account{Cash: 100000}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10, Amount: 1000}}
	if n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 1000}, nil); msg != "" || n != 1000 {
		t.Fatalf("未设置组合阈值时应保持旧行为: n=%d msg=%s", n, msg)
	}
}
