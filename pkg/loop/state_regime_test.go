package loop

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/regime"
	"aiguling/pkg/strategy"
)

// fakeMarketGateway 是可控的行情/日线数据源，用于复现核心池与全报价集宽度背离。
// 仅实现 marketGateway 接口，不访问网络。
type fakeMarketGateway struct {
	quotes map[string]model.Stock
	bars   map[string][]model.Bar
}

func (f *fakeMarketGateway) GetQuotes(codes []string) (map[string]model.Stock, error) {
	out := make(map[string]model.Stock, len(codes))
	for _, c := range codes {
		if q, ok := f.quotes[c]; ok {
			out[c] = q
		}
	}
	return out, nil
}

func (f *fakeMarketGateway) GetBars(code string, count int) ([]model.Bar, error) {
	b := f.bars[code]
	if count > 0 && len(b) > count {
		b = b[len(b)-count:]
	}
	return b, nil
}

// stateTestUptrendBars 构造稳步上行日线（末根与 TestAnalyzeBuysTrendCandidateWithRiskSizing 同型）。
func stateTestUptrendBars(n int, start, step float64) []model.Bar {
	bars := make([]model.Bar, 0, n)
	for i := 0; i < n; i++ {
		c := start + float64(i)*step
		if i%6 == 5 {
			c *= 0.994 // 制造回踩，避免 RSI 恒为 100
		}
		bars = append(bars, model.Bar{
			Date: time.Now().AddDate(0, 0, i-n).Format("2006-01-02"),
			Open: c * 0.998, High: c * 1.012, Low: c * 0.988, Close: c, Volume: 1_000_000,
		})
	}
	last := &bars[len(bars)-1]
	close := start + float64(n-1)*step
	last.Close = close
	last.High = close * 1.012
	last.Low = close * 0.988
	last.Volume = 3_000_000
	return bars
}

func stateTestDowntrendBars(n int, start, step float64) []model.Bar {
	bars := make([]model.Bar, 0, n)
	for i := 0; i < n; i++ {
		c := start - float64(i)*step
		bars = append(bars, model.Bar{
			Date: time.Now().AddDate(0, 0, i-n).Format("2006-01-02"),
			Open: c * 1.002, High: c * 1.012, Low: c * 0.988, Close: c, Volume: 1_000_000,
		})
	}
	return bars
}

// stateTestIndexBars 生成不同指数形态，精确控制 regime.Detect 的三个指数因子：
//   - "mild_down"：price<MA20(-25)、MA20<MA60*0.99(-25)、20日动量在±3%内(0) → -50
//   - "bear"：三项全负 → -75
//   - "flat"：price<MA20(-25)、MA20≈MA60(0)、动量0 → -25
//   - "strong_up"：price>MA20(+25)、MA20>MA60*1.01(+25)、动量0 → +50
func stateTestIndexBars(kind string) []model.Bar {
	switch kind {
	case "mild_down":
		return stateTestDowntrendBars(120, 4000, 3)
	case "bear":
		return stateTestDowntrendBars(120, 5000, 8)
	case "flat":
		bars := make([]model.Bar, 0, 120)
		for i := 0; i < 120; i++ {
			c := 4000.0
			if i == 119 {
				c = 3980
			}
			bars = append(bars, model.Bar{
				Date: time.Now().AddDate(0, 0, i-120).Format("2006-01-02"),
				Open: c, High: c, Low: c, Close: c, Volume: 1_000_000,
			})
		}
		return bars
	case "strong_up":
		return stateTestUptrendBars(120, 3000, 3)
	default:
		return nil
	}
}

func stateTestQuote(code, name string, price float64, up bool, amount float64) model.Stock {
	prev := price * 0.99
	if !up {
		prev = price * 1.01
	}
	return model.Stock{
		Code: code, Name: name, Price: price, PrevClose: prev,
		High: price * 1.01, Low: price * 0.99, Amount: amount,
		LimitUp: price * 1.1, LimitDown: price * 0.9,
	}
}

func cloneStockQuotes(in map[string]model.Stock) map[string]model.Stock {
	out := make(map[string]model.Stock, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func newStateTestLoop(t *testing.T, cfg config.Config, acct *model.Account, gw marketGateway) *Loop {
	t.Helper()
	l := New(cfg, nil, acct, nil)
	l.gw = gw
	l.prov.gw = gw
	l.SetUID(9)
	return l
}

// TestPreviewStateFollowsPlanRegimeAcrossCoreAndUniverse 复现 2026-12-16 10:44 轮的口径分歧：
// 核心池 15 只全跌、候选 60 只多数上涨时，旧的 provider.detectMarket()（只看核心池）会判定 bear，
// 而策略 buildPlan/AnalyzeAt 用全报价集判定为 neutral（legacy=sideways，允许买入）。
// 修复后 Preview/PreviewPlan 返回的 state 必须与策略实际 plan.Regime 同源（legacyRegime），
// 并与 MarketState()/MarketSnapshot()/RegimeSnapshot() 一致；bear 时不得出现买入。
func TestPreviewStateFollowsPlanRegimeAcrossCoreAndUniverse(t *testing.T) {
	cfg := config.DefaultConfig()
	corePool := append([]string(nil), cfg.Pool...)
	if len(corePool) != 15 {
		t.Fatalf("默认核心池应为 15 只，实际 %d", len(corePool))
	}
	candidates := make([]string, 0, 60)
	for i := 0; i < 60; i++ {
		candidates = append(candidates, fmt.Sprintf("sz002%03d", i))
	}
	allCodes := append(append([]string(nil), corePool...), candidates...)

	cases := []struct {
		name             string
		indexKind        string
		coreUp           bool
		candidatesUp     bool
		wantState        string
		wantRegime       string
		wantBuy          bool
		wantOldCore      string // 旧 detectMarket（仅核心池）会得到的状态；与 wantState 不同即口径分歧
		expectDivergence bool
	}{
		{
			// 10:44 轮现场同型：核心池 15 只全跌、候选 60 只多数涨、指数温和走弱。
			// 旧核心池判定 bear；全报价集宽度 0.8 使 regime=neutral（legacy=sideways）。
			name: "core_down_candidates_up_full_neutral", indexKind: "mild_down",
			coreUp: false, candidatesUp: true,
			wantState: "sideways", wantRegime: "neutral", wantBuy: true,
			wantOldCore: "bear", expectDivergence: true,
		},
		{
			// 同一批候选，仅指数转熊：全报价集 regime=bear → 全部买入被策略内核拦截。
			name: "same_candidates_index_bear_blocks_buys", indexKind: "bear",
			coreUp: false, candidatesUp: true,
			wantState: "bear", wantRegime: "bear", wantBuy: false,
			wantOldCore: "bear", expectDivergence: false,
		},
		{
			// 反方向背离：核心池 15 只全涨、候选 60 只全跌、指数横盘（因子 -25）。
			// 旧核心池判定 neutral（+25-25=0 → sideways）；全报价集宽度 0.2 → -50 → bear，禁止买入。
			name: "core_up_candidates_down_full_bear", indexKind: "flat",
			coreUp: true, candidatesUp: false,
			wantState: "bear", wantRegime: "bear", wantBuy: false,
			wantOldCore: "sideways", expectDivergence: true,
		},
		{
			// 多头映射：核心池全跌、候选全涨、指数强上行（+50）。注意 breadth=0 时 regime.Detect
			// 跳过宽度因子（旧核心池 score=+50→bull），全量宽度 0.8 再 +25 → +75 → bull。
			name: "core_down_candidates_up_full_bull", indexKind: "strong_up",
			coreUp: false, candidatesUp: true,
			wantState: "bull", wantRegime: "bull", wantBuy: true,
			wantOldCore: "bull", expectDivergence: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			quotes := make(map[string]model.Stock, len(allCodes))
			bars := make(map[string][]model.Bar, len(allCodes)+1)
			for _, code := range corePool {
				up := tc.coreUp
				if up {
					b := stateTestUptrendBars(120, 10, 0.03)
					bars[code] = b
					quotes[code] = stateTestQuote(code, "核心"+code, b[len(b)-1].Close, true, 2e9)
				} else {
					b := stateTestDowntrendBars(120, 20, 0.05)
					bars[code] = b
					quotes[code] = stateTestQuote(code, "核心"+code, b[len(b)-1].Close, false, 1e7)
				}
			}
			for _, code := range candidates {
				if tc.candidatesUp {
					b := stateTestUptrendBars(120, 10, 0.03)
					bars[code] = b
					quotes[code] = stateTestQuote(code, "候选"+code, b[len(b)-1].Close, true, 2e9)
				} else {
					b := stateTestDowntrendBars(120, 20, 0.05)
					bars[code] = b
					quotes[code] = stateTestQuote(code, "候选"+code, b[len(b)-1].Close, false, 2e9)
				}
			}
			indexBars := stateTestIndexBars(tc.indexKind)
			if len(indexBars) != 120 {
				t.Fatalf("指数日线构造失败: %s", tc.indexKind)
			}
			bars[cfg.Market.IndexCode] = indexBars

			// 独立计算期望值：全报价集 vs 仅核心池（旧 detectMarket 口径）。
			allQuotes := cloneStockQuotes(quotes)
			fullSnap := regime.Detect(indexBars, strategy.Breadth(allQuotes))
			if string(fullSnap.State) != tc.wantRegime {
				t.Fatalf("测试场景构造错误: 全报价集 regime=%s, want %s", fullSnap.State, tc.wantRegime)
			}
			wantState := legacyRegime(strategy.Regime(fullSnap.State))
			if wantState != tc.wantState {
				t.Fatalf("legacyRegime(%s)=%s, want %s", fullSnap.State, wantState, tc.wantState)
			}
			coreQuotes := make(map[string]model.Stock, len(corePool))
			for _, code := range corePool {
				coreQuotes[code] = quotes[code]
			}
			coreSnap := regime.Detect(indexBars, strategy.Breadth(coreQuotes))
			if coreSnap.Legacy() != tc.wantOldCore {
				t.Fatalf("旧核心池口径=%s (state=%s score=%.1f coreBreadth=%.2f), want %s",
					coreSnap.Legacy(), coreSnap.State, coreSnap.Score, strategy.Breadth(coreQuotes), tc.wantOldCore)
			}
			if tc.expectDivergence && coreSnap.Legacy() == wantState {
				t.Fatalf("场景应产生口径分歧，但核心池=%s 与全量=%s 相同", coreSnap.Legacy(), wantState)
			}

			gw := &fakeMarketGateway{quotes: quotes, bars: bars}
			l := newStateTestLoop(t, cfg, &model.Account{Cash: 1_000_000}, gw)
			// 动态候选池 = 核心池 15 + 扩展候选 60（模拟全市场扫描/候选池扩展）。
			l.prov.SetUniverseProvider(func() []string { return append([]string(nil), allCodes...) })

			decisions, state, err := l.Preview(context.Background())
			if err != nil {
				t.Fatalf("Preview: %v", err)
			}
			if state != wantState {
				t.Fatalf("Preview state=%s, want legacyRegime(plan.Regime)=%s（旧核心池口径=%s）", state, wantState, coreSnap.Legacy())
			}

			// 直接再跑一次 buildPlan 取 plan.Regime，验证返回值与策略实际判定同源。
			plan := l.buildPlan(l.AccountCopy(), cloneStockQuotes(allQuotes), true, true)
			if plan == nil {
				t.Fatal("buildPlan 返回 nil")
			}
			if string(plan.Regime) != string(fullSnap.State) {
				t.Fatalf("plan.Regime=%s, want %s", plan.Regime, fullSnap.State)
			}
			if state != legacyRegime(plan.Regime) {
				t.Fatalf("Preview state=%s != legacyRegime(plan.Regime)=%s", state, legacyRegime(plan.Regime))
			}
			// 与 UI/审计同源：MarketState、provider.MarketSnapshot、RegimeSnapshot 必须与返回值一致。
			if got := l.MarketState(); got != state {
				t.Fatalf("MarketState=%s, want %s", got, state)
			}
			if got := l.prov.state; got != state {
				t.Fatalf("provider.state=%s, want %s", got, state)
			}
			if ms := l.prov.MarketSnapshot(); ms["market_state"] != state {
				t.Fatalf("MarketSnapshot.market_state=%v, want %s", ms["market_state"], state)
			}
			if rs := l.RegimeSnapshot(); string(rs.State) != string(plan.Regime) || rs.Legacy() != state {
				t.Fatalf("RegimeSnapshot state=%s legacy=%s, want %s/%s", rs.State, rs.Legacy(), plan.Regime, state)
			}

			// 买入语义：policy 仍按全报价集 plan.Regime 执行；bear 时策略与闸门都不得放行买入。
			planBuys, decisionBuys := 0, 0
			for _, a := range plan.Actions {
				if a.Side == "buy" {
					planBuys++
				}
			}
			for _, d := range decisions {
				if d.Action == "buy" {
					decisionBuys++
				}
			}
			if string(plan.Regime) == string(strategy.RegimeBear) {
				if planBuys != 0 || decisionBuys != 0 {
					t.Fatalf("bear 行情不得产生买入: planBuys=%d decisionBuys=%d actions=%+v", planBuys, decisionBuys, plan.Actions)
				}
				foundBearNote := false
				for _, n := range plan.Notes {
					if strings.HasPrefix(n, "空头") {
						foundBearNote = true
					}
				}
				if !foundBearNote {
					t.Fatalf("bear 策略内核未记录暂停新开仓说明: notes=%v", plan.Notes)
				}
			}
			if tc.wantBuy {
				if decisionBuys == 0 {
					t.Fatalf("非熊市应至少产生 1 笔通过闸门的买入（planBuys=%d, actions=%+v）", planBuys, plan.Actions)
				}
			} else if decisionBuys != 0 {
				t.Fatalf("wantBuy=false 时不应有买入，实际 %d 笔: %+v", decisionBuys, decisions)
			}

			// PreviewPlan 与 Preview 共用同一判定：盘前计划返回的 state 必须一致。
			_, planState, err := l.PreviewPlan(context.Background())
			if err != nil {
				t.Fatalf("PreviewPlan: %v", err)
			}
			if planState != wantState {
				t.Fatalf("PreviewPlan state=%s, want %s", planState, wantState)
			}
		})
	}
}
