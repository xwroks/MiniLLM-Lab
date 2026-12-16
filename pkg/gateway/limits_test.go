package gateway

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/matching"
	"aiguling/pkg/model"
	"aiguling/pkg/risk"
	"aiguling/pkg/source"
)

func approx(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func round2Test(v float64) float64 { return math.Round(v*100) / 100 }

// rawSourceQuotes 模拟当前各行情源的旧口径：涨跌停一律按昨收×1.1/0.9。
func rawSourceQuotes() map[string]model.Stock {
	mk := func(code, name string, price, prev float64) model.Stock {
		return model.Stock{
			Code: code, Name: name, Price: price, PrevClose: prev,
			LimitUp: round2Test(prev * 1.1), LimitDown: round2Test(prev * 0.9),
			High: math.Max(price, prev), Low: math.Min(price, prev),
			Volume: 10_000_000, Amount: 1e9, Time: time.Now(),
		}
	}
	return map[string]model.Stock{
		"sh600000": mk("sh600000", "浦发银行", 10.00, 10.00),   // 主板 10%
		"sz300750": mk("sz300750", "宁德时代", 112.00, 100.00), // 创业板 +12% 应仍可买
		"sz300751": mk("sz300751", "创业板测试", 90.00, 100.00), // 创业板 -10% 应仍可卖
		"sh688981": mk("sh688981", "中芯国际", 56.00, 50.00),   // 科创板 +12%
		"bj430047": mk("bj430047", "诺思兰德", 11.00, 10.00),   // 北交所 30%
		"sh110043": mk("sh110043", "某某转债", 105.00, 100.00), // 可转债 20%
		"sh113050": mk("sh113050", "N某某转", 140.00, 100.00), // 可转债首日 +40%（在 +57.3% 内）
		"sh600001": mk("sh600001", "ST示例", 9.50, 10.00),    // 主板 ST 10%（W1-08）
		"sh600002": mk("sh600002", "*ST示例", 10.30, 10.30),  // ST 10% 半分位取整
		"sh510300": mk("sh510300", "沪深300ETF", 4.20, 4.00), // ETF 10%
	}
}

func rawQuoteCodes() []string {
	return []string{
		"sh600000", "sz300750", "sz300751", "sh688981", "bj430047",
		"sh110043", "sh113050", "sh600001", "sh600002", "sh510300",
	}
}

func assertLimits(t *testing.T, q model.Stock, wantUp, wantDown float64) {
	t.Helper()
	if !approx(q.LimitUp, wantUp) || !approx(q.LimitDown, wantDown) {
		t.Errorf("%s(%s) 涨跌停=(%v,%v) want (%v,%v)", q.Code, q.Name, q.LimitUp, q.LimitDown, wantUp, wantDown)
	}
}

func TestGatewayGetQuotesNormalizesLimits(t *testing.T) {
	raw := rawSourceQuotes()
	src := &fakeSource{name: "raw", quotes: raw}
	g := newGateway([]source.Source{src}, []time.Duration{10 * time.Millisecond})

	quotes, err := g.GetQuotes(rawQuoteCodes())
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != len(raw) {
		t.Fatalf("got %d quotes want %d: %+v", len(quotes), len(raw), quotes)
	}
	want := map[string][2]float64{
		"sh600000": {11.00, 9.00},
		"sz300750": {120.00, 80.00},
		"sz300751": {120.00, 80.00},
		"sh688981": {60.00, 40.00},
		"bj430047": {13.00, 7.00},
		"sh110043": {120.00, 80.00},
		"sh113050": {157.30, 56.70},
		"sh600001": {11.00, 9.00},
		"sh600002": {11.33, 9.27},
		"sh510300": {4.40, 3.60},
	}
	for code, w := range want {
		assertLimits(t, quotes[code], w[0], w[1])
	}
	// 源层旧口径确实会算错：创业板 +12% 的源 LimitUp=110，按旧值闸门/撮合会误判涨停。
	if raw["sz300750"].LimitUp != 110 || raw["sh600001"].LimitDown != 9 {
		t.Fatalf("test fixture 未模拟旧源口径: %+v %+v", raw["sz300750"], raw["sh600001"])
	}

	// 缓存命中路径：TTL 内不再访问源，仍返回归一化后的涨跌停。
	src.err = fmt.Errorf("down")
	cached, err := g.GetQuotes(rawQuoteCodes())
	if err != nil {
		t.Fatalf("缓存命中不应失败: %v", err)
	}
	for code, w := range want {
		assertLimits(t, cached[code], w[0], w[1])
	}

	// 全源失败兜底路径：返回归一化后的最近成功快照。
	g.ttl = 0
	stale, err := g.GetQuotes(rawQuoteCodes())
	if err != nil {
		t.Fatalf("兜底快照不应失败: %v", err)
	}
	if isStale, _ := g.StaleMeta(); !isStale {
		t.Fatal("全源失败时应标记为陈旧快照")
	}
	for code, w := range want {
		assertLimits(t, stale[code], w[0], w[1])
	}
}

func TestNormalizeQuoteLimitsFallsBackWithoutPrevClose(t *testing.T) {
	q := model.Stock{Code: "", Name: "ST示例", Price: 9.5, PrevClose: 0, LimitUp: 11, LimitDown: 9}
	got := normalizeQuoteLimits("sh600000", q)
	if got.Code != "sh600000" {
		t.Fatalf("空 Code 应回填 key，got %q", got.Code)
	}
	if got.LimitUp != 11 || got.LimitDown != 9 {
		t.Fatalf("昨收缺失时应保留源缺省值，got %+v", got)
	}
}

// TestGatewayLimitsDriveGateAndMatching 验证归一化后的涨跌停价在风控闸门与撮合中的真实效果：
//   - 创业板 +12% 可买（旧源口径 LimitUp=110 会误判涨停）；
//   - 创业板 -10% 可卖（旧源口径 LimitDown=90 会误判跌停）；
//   - 主板 ST -5% 不可卖（旧源口径 LimitDown=9 会放行）。
func TestGatewayLimitsDriveGateAndMatching(t *testing.T) {
	raw := rawSourceQuotes()
	g := newGateway([]source.Source{&fakeSource{name: "raw", quotes: raw}}, []time.Duration{10 * time.Millisecond})
	quotes, err := g.GetQuotes([]string{"sz300750", "sz300751", "sh600001"})
	if err != nil {
		t.Fatal(err)
	}
	gate := risk.New(config.GameConfig{MinPositions: 0, MaxPositions: 10, MaxSingleWeight: 1})
	matcher := matching.NewWithConfig(matching.Config{SlippageBps: 0, MaxParticipationPct: 0})

	t.Run("GEM +12% 可买", func(t *testing.T) {
		acct := &model.Account{Cash: 100000}
		d := model.Decision{Code: "sz300750", Action: "buy", Shares: 100}
		n, msg := gate.Check(acct, quotes, d, nil)
		if msg != "" || n != 100 {
			t.Fatalf("归一化后创业板 +12%% 应可买，got n=%d msg=%q", n, msg)
		}
		if r := matcher.Buy(&model.Account{Cash: 100000}, quotes["sz300750"], 100, "建仓"); !r.Success || r.Trade.Shares != 100 {
			t.Fatalf("归一化后撮合应可买，got %+v", r)
		}
		// 旧源口径（LimitUp=110）下会被误判涨停。
		old := map[string]model.Stock{"sz300750": raw["sz300750"]}
		if n, msg := gate.Check(acct, old, d, nil); n != 0 || !strings.Contains(msg, "涨停") {
			t.Fatalf("旧源口径应误判涨停，got n=%d msg=%q", n, msg)
		}
		if r := matcher.Buy(&model.Account{Cash: 100000}, raw["sz300750"], 100, "建仓"); r.Success || !strings.Contains(r.Reason, "涨停") {
			t.Fatalf("旧源口径撮合应误判涨停，got %+v", r)
		}
	})

	t.Run("GEM -10% 可卖", func(t *testing.T) {
		pos := []model.Position{{Code: "sz300751", Shares: 100, AvgCost: 100, CurrentPrice: 90, BuyDate: "2020-01-01"}}
		acct := &model.Account{Cash: 0, Positions: pos}
		d := model.Decision{Code: "sz300751", Action: "sell", Shares: 100, Reason: "策略止损：跌破止损"}
		n, msg := gate.Check(acct, quotes, d, nil)
		if msg != "" || n != 100 {
			t.Fatalf("归一化后创业板 -10%% 应可卖，got n=%d msg=%q", n, msg)
		}
		acctM := &model.Account{Positions: append([]model.Position(nil), pos...)}
		if r := matcher.Sell(acctM, quotes["sz300751"], 100, "策略止损"); !r.Success || r.Trade.Shares != 100 {
			t.Fatalf("归一化后撮合应可卖，got %+v", r)
		}
		old := map[string]model.Stock{"sz300751": raw["sz300751"]}
		if n, msg := gate.Check(acct, old, d, nil); n != 0 || !strings.Contains(msg, "跌停") {
			t.Fatalf("旧源口径应误判跌停，got n=%d msg=%q", n, msg)
		}
		if r := matcher.Sell(&model.Account{Positions: append([]model.Position(nil), pos...)}, raw["sz300751"], 100, "策略止损"); r.Success || !strings.Contains(r.Reason, "跌停") {
			t.Fatalf("旧源口径撮合应误判跌停，got %+v", r)
		}
	})

	// W1-08：主板 ST 统一 10% 口径。
	//   - ST -5% 可卖（未跌停）；
	//   - ST -10% 不可卖（跌停）。
	t.Run("ST 10% 口径", func(t *testing.T) {
		pos := []model.Position{{Code: "sh600001", Name: "ST示例", Shares: 100, AvgCost: 10, CurrentPrice: 9.5, BuyDate: "2020-01-01"}}
		acct := &model.Account{Cash: 0, Positions: pos}
		d := model.Decision{Code: "sh600001", Action: "sell", Shares: 100, Reason: "策略止损：跌破止损"}
		if n, msg := gate.Check(acct, quotes, d, nil); msg != "" || n != 100 {
			t.Fatalf("归一化后主板 ST -5%% 应可卖，got n=%d msg=%q", n, msg)
		}
		limitDown := quotes
		q := quotes["sh600001"]
		q.Price = 9.00
		limitDown = map[string]model.Stock{"sh600001": q}
		if n, msg := gate.Check(acct, limitDown, d, nil); n != 0 || !strings.Contains(msg, "跌停") {
			t.Fatalf("归一化后主板 ST -10%% 应判跌停不可卖，got n=%d msg=%q", n, msg)
		}
		if r := matcher.Sell(&model.Account{Positions: append([]model.Position(nil), pos...)}, q, 100, "策略止损"); r.Success || !strings.Contains(r.Reason, "跌停") {
			t.Fatalf("归一化后主板 ST -10%% 撮合应拒卖，got %+v", r)
		}
	})
}

func TestSaneQuoteAllowsCBFirstDayMove(t *testing.T) {
	firstDay := model.Stock{Code: "sh113050", Name: "N某某转", PrevClose: 100, Price: 140}
	if !saneQuoteFor("sh113050", firstDay) {
		t.Fatal("可转债首日 +40% 应通过脏数据校验")
	}
	tooHigh := firstDay
	tooHigh.Price = 160
	if saneQuoteFor("sh113050", tooHigh) {
		t.Fatal("可转债首日 +60% 超出 +57.3% 容差应判脏数据")
	}
	normal := model.Stock{Code: "sh113050", Name: "某某转债", PrevClose: 100, Price: 135}
	if saneQuoteFor("sh113050", normal) {
		t.Fatal("非首日可转债 +35% 应判脏数据")
	}
}
