package strategy

import (
	"math"
	"reflect"
	"testing"
	"time"

	"aiguling/pkg/model"
)

var basisNow = time.Date(2026, 12, 16, 10, 30, 0, 0, tradingTZ)

func fixedFlatBars(n int, endDate string, close, high, low float64) []model.Bar {
	end, err := time.ParseInLocation("2006-01-02", endDate, tradingTZ)
	if err != nil {
		panic(err)
	}
	bars := make([]model.Bar, 0, n)
	for i := 0; i < n; i++ {
		bars = append(bars, model.Bar{
			Date:   end.AddDate(0, 0, i-(n-1)).Format("2006-01-02"),
			Open:   close,
			High:   high,
			Low:    low,
			Close:  close,
			Volume: 1_000_000,
		})
	}
	return bars
}

func fixedUptrendBars(n int, endDate string, start, step float64) []model.Bar {
	end, err := time.ParseInLocation("2006-01-02", endDate, tradingTZ)
	if err != nil {
		panic(err)
	}
	bars := make([]model.Bar, 0, n)
	for i := 0; i < n; i++ {
		c := start + float64(i)*step
		if i%6 == 5 {
			c *= 0.994 // 制造回踩，避免 RSI 恒为 100
		}
		bars = append(bars, model.Bar{
			Date:   end.AddDate(0, 0, i-(n-1)).Format("2006-01-02"),
			Open:   c * 0.998,
			High:   c * 1.012,
			Low:    c * 0.988,
			Close:  c,
			Volume: 1_000_000,
		})
	}
	return bars
}

// TestEffectiveBarsDateGuard 覆盖同源（末根=今日）与备源（末根=昨日）两套行为：
// 只有末根日期与报价交易日一致时才覆盖 Close/High/Low；备源/盘前不得污染昨日 bar。
func TestEffectiveBarsDateGuard(t *testing.T) {
	now := basisNow
	q := model.Stock{Code: "sh600000", Name: "测试股", Price: 11.2, High: 11.5, Low: 9.5, Time: now}

	// 1) 同源：末根=今日，实时价覆盖 Close/High/Low，Open/Volume 不变，且不修改入参。
	today := fixedFlatBars(10, "2026-12-16", 10, 10.1, 9.9)
	origToday := append([]model.Bar(nil), today...)
	got := effectiveBars(today, q, now)
	if len(got) != len(today) {
		t.Fatalf("len=%d want %d", len(got), len(today))
	}
	last := got[len(got)-1]
	if last.Close != 11.2 || last.High != 11.5 || last.Low != 9.5 {
		t.Fatalf("same-day last bar not overwritten: %+v", last)
	}
	if last.Open != origToday[len(origToday)-1].Open || last.Volume != origToday[len(origToday)-1].Volume {
		t.Fatalf("Open/Volume must stay unchanged: %+v", last)
	}
	if !reflect.DeepEqual(today, origToday) {
		t.Fatalf("input bars mutated: %+v", today[len(today)-1])
	}
	if !reflect.DeepEqual(got[:len(got)-1], today[:len(today)-1]) {
		t.Fatal("earlier bars must stay unchanged")
	}

	// High 只抬高、Low 只压低，与旧 withQuote 语义一致。
	qMild := model.Stock{Code: "sh600000", Price: 10.5, High: 10.05, Low: 10.0, Time: now}
	mildLast := effectiveBars(today, qMild, now)[len(today)-1]
	if mildLast.Close != 10.5 || mildLast.High != 10.1 || mildLast.Low != 9.9 {
		t.Fatalf("mild quote should only move Close: %+v", mildLast)
	}

	// 2) 备源（Sina/Sohu）或盘前：末根=昨日，不得覆盖昨日 bar（实时价只能通过 q.Price 用于触发）。
	yesterday := fixedFlatBars(10, "2026-12-15", 10, 10.1, 9.9)
	origYesterday := append([]model.Bar(nil), yesterday...)
	gotY := effectiveBars(yesterday, q, now)
	if !reflect.DeepEqual(gotY, origYesterday) {
		t.Fatalf("yesterday bar was overwritten: %+v", gotY[len(gotY)-1])
	}
	yl := gotY[len(gotY)-1]
	if yl.Close != 10 || yl.High != 10.1 || yl.Low != 9.9 {
		t.Fatalf("yesterday bar polluted: %+v", yl)
	}

	// 3) q.Time 为零时回退传入的 now。
	qNoTime := q
	qNoTime.Time = time.Time{}
	if got := effectiveBars(today, qNoTime, now); got[len(got)-1].Close != 11.2 {
		t.Fatalf("zero q.Time with same-day now should overwrite: %+v", got[len(got)-1])
	}
	if got := effectiveBars(yesterday, qNoTime, now); !reflect.DeepEqual(got, origYesterday) {
		t.Fatalf("zero q.Time with yesterday bar must not overwrite: %+v", got[len(got)-1])
	}

	// 4) q.Time 优先于 now（回测 q.Time=回测日 15:00 时，即使系统 now 已是次日也应按回测日判断）。
	qBacktest := model.Stock{Code: "sh600000", Price: 10.8, High: 10.9, Low: 9.8,
		Time: time.Date(2026, 12, 16, 15, 0, 0, 0, tradingTZ)}
	if got := effectiveBars(today, qBacktest, time.Date(2026, 12, 17, 10, 0, 0, 0, tradingTZ)); got[len(got)-1].Close != 10.8 {
		t.Fatalf("q.Time must take precedence over now: %+v", got[len(got)-1])
	}
	if got := effectiveBars(fixedFlatBars(10, "2026-12-17", 10, 10.1, 9.9), qBacktest,
		time.Date(2026, 12, 17, 10, 0, 0, 0, tradingTZ)); got[len(got)-1].Close != 10 {
		t.Fatalf("quote from previous day must not overwrite today's bar: %+v", got[len(got)-1])
	}

	// 5) q.Time 与 now 都为零时回退当前日期（按北京时间）。
	todayDate := time.Now().In(tradingTZ).Format("2006-01-02")
	qZero := model.Stock{Code: "sh600000", Price: 11.2, High: 11.5, Low: 9.5}
	if got := effectiveBars(fixedFlatBars(5, todayDate, 10, 10.1, 9.9), qZero, time.Time{}); got[len(got)-1].Close != 11.2 {
		t.Fatalf("zero q.Time and now should fall back to current date: %+v", got[len(got)-1])
	}

	// 6) 空 bars / Price<=0 边界：原样返回，不覆盖。
	if got := effectiveBars(nil, q, now); len(got) != 0 {
		t.Fatalf("nil bars = %+v", got)
	}
	if got := effectiveBars(today, model.Stock{Code: "sh600000", Price: 0, High: 99, Low: 1, Time: now}, now); got[len(got)-1].Close != 10 {
		t.Fatalf("Price<=0 must not overwrite: %+v", got[len(got)-1])
	}
	if got := effectiveBars(today, model.Stock{Code: "sh600000", Price: -1, Time: now}, now); got[len(got)-1].Close != 10 {
		t.Fatalf("Price<0 must not overwrite: %+v", got[len(got)-1])
	}

	// 7) 带时间后缀的 bar 日期按交易日部分比较。
	suffixed := fixedFlatBars(5, "2026-12-16", 10, 10.1, 9.9)
	suffixed[len(suffixed)-1].Date = "2026-12-16 10:30:00"
	if got := effectiveBars(suffixed, q, now); got[len(got)-1].Close != 11.2 {
		t.Fatalf("date with time suffix should match same trading day: %+v", got[len(got)-1])
	}
}

// TestEffectiveBarsBacktestEquivalence 验证回测口径下（q.Price/High/Low 与末根 bar 相同，
// q.Time=回测日 15:00，末根日期=回测日）新旧口径逐值等价：指标与 holdingPlan 输出不变。
func TestEffectiveBarsBacktestEquivalence(t *testing.T) {
	for _, loc := range []*time.Location{tradingTZ, time.UTC, time.Local} {
		bars := fixedUptrendBars(80, "2026-12-10", 10, 0.03)
		last := &bars[len(bars)-1]
		last.Open, last.High, last.Low, last.Close, last.Volume = 10.4, 10.55, 10.35, 10.5, 2_000_000
		quoteTime := time.Date(2026, 12, 10, 15, 0, 0, 0, loc)
		q := model.Stock{
			Code: "sh600000", Name: "测试股", Price: last.Close, PrevClose: bars[len(bars)-2].Close,
			Open: last.Open, High: last.High, Low: last.Low, Volume: last.Volume * 100,
			Amount: 2e9, LimitUp: 12, Time: quoteTime,
		}
		raw := Compute(bars)
		eff := Compute(effectiveBars(bars, q, quoteTime))
		if raw != eff {
			t.Fatalf("loc=%s metrics changed: raw=%+v eff=%+v", loc, raw, eff)
		}

		pos := &model.Position{
			Code: "sh600000", Name: "测试股", Shares: 1000, AvgCost: 10.2,
			BuyDate: "2026-12-08", HighSinceBuy: last.High,
		}
		cfg := DefaultConfig()
		hRaw, aRaw := holdingPlan(pos, q, raw, cfg, quoteTime)
		hEff, aEff := holdingPlan(pos, q, eff, cfg, quoteTime)
		if !reflect.DeepEqual(hRaw, hEff) || !reflect.DeepEqual(aRaw, aEff) {
			t.Fatalf("loc=%s holdingPlan changed: raw=(%+v,%+v) eff=(%+v,%+v)", loc, hRaw, aRaw, hEff, aEff)
		}
	}
}

// TestEntryHoldingHeatShareSameBasis 验证主源盘中（末根=今日未完成 bar）时，
// rankCandidates、holdingPlan 与 portfolioHeat 使用同一 effectiveBars basis：
// 三者的 ATR 均来自被实时报价更新后的当日 bar，而不是缓存中的旧值。
func TestEntryHoldingHeatShareSameBasis(t *testing.T) {
	now := basisNow
	cfg := DefaultConfig()

	// 同一形态的 120 根日线（末根=今日），A 作为持仓、B 作为候选，实时快照相同。
	barsA := fixedUptrendBars(120, "2026-12-16", 10, 0.03)
	barsB := fixedUptrendBars(120, "2026-12-16", 10, 0.03)
	last := barsA[len(barsA)-1]
	price, prev := last.Close, barsA[len(barsA)-2].Close
	qA := model.Stock{Code: "sh600000", Name: "持仓股", Price: price, PrevClose: prev,
		High: price * 1.04, Low: price * 0.97, Amount: 2e9, LimitUp: price * 1.1, Time: now}
	qB := model.Stock{Code: "sh600001", Name: "候选股", Price: price, PrevClose: prev,
		High: price * 1.04, Low: price * 0.97, Amount: 2e9, LimitUp: price * 1.1, Time: now}
	quotes := map[string]model.Stock{"sh600000": qA, "sh600001": qB}
	bars := map[string][]model.Bar{"sh600000": barsA, "sh600001": barsB}
	idx := fixedUptrendBars(120, "2026-12-16", 3000, 3)

	effATR := Compute(effectiveBars(barsA, qA, now)).ATR
	rawATR := Compute(barsA).ATR
	if math.Abs(effATR-rawATR) < 0.01 {
		t.Fatalf("test setup ineffective: effATR=%.4f rawATR=%.4f", effATR, rawATR)
	}

	acct := &model.Account{Cash: 1_000_000, Positions: []model.Position{{
		Code: "sh600000", Name: "持仓股", Shares: 1000, AvgCost: price, CurrentPrice: price,
		BuyDate: "2026-12-14", HighSinceBuy: price,
	}}}
	plan := AnalyzeAt(acct, quotes, bars, idx, map[string]string{"sh600000": "银行", "sh600001": "银行"}, cfg, now)

	if len(plan.Holdings) != 1 {
		t.Fatalf("holdings=%+v", plan.Holdings)
	}
	h := plan.Holdings[0]
	if h.ATR != round2(effATR) {
		t.Fatalf("holding ATR=%.2f want effective %.2f (raw %.2f)", h.ATR, round2(effATR), round2(rawATR))
	}
	if h.ATR == round2(rawATR) {
		t.Fatalf("holding ATR still uses cached raw bar: %.2f", h.ATR)
	}
	if h.Price != price {
		t.Fatalf("holding price=%.2f want live %.2f", h.Price, price)
	}

	var cand *Candidate
	for i := range plan.Candidates {
		if plan.Candidates[i].Code == "sh600001" {
			cand = &plan.Candidates[i]
		}
	}
	if cand == nil {
		t.Fatalf("candidate not ranked; candidates=%+v", plan.Candidates)
	}
	if cand.ATR != round2(effATR) {
		t.Fatalf("candidate ATR=%.2f want effective %.2f (raw %.2f)", cand.ATR, round2(effATR), round2(rawATR))
	}
	if cand.ATR != h.ATR {
		t.Fatalf("entry ATR %.2f != exit ATR %.2f (basis mismatch)", cand.ATR, h.ATR)
	}
	if cand.Price != price {
		t.Fatalf("candidate price=%.2f want live %.2f", cand.Price, price)
	}

	heat := portfolioHeat([]model.Position{{Code: "sh600000", Shares: 1000}}, quotes, bars, cfg, now)
	stopDist := cfg.ATRStopMult * effATR
	if stopDist < qA.Price*0.025 {
		stopDist = qA.Price * 0.025
	}
	if want := 1000 * stopDist; math.Abs(heat-want) > 1e-6 {
		t.Fatalf("portfolioHeat=%.4f want %.4f (effective basis)", heat, want)
	}
	rawStop := cfg.ATRStopMult * rawATR
	if rawStop < qA.Price*0.025 {
		rawStop = qA.Price * 0.025
	}
	if math.Abs(heat-1000*rawStop) < 0.01 {
		t.Fatalf("portfolioHeat still uses cached raw ATR: %.4f", heat)
	}
}

// TestHoldingPlanUsesLivePriceWithoutPollutingYesterdayBars 验证备源（末根=昨日）时：
// holdingPlan 仍用实时 q.Price 计算 R 并触发止盈/止损，但 MA/ATR/止损与 portfolioHeat 不被
// 昨日 bar 上的 q.High/q.Low/q.Price 污染。
func TestHoldingPlanUsesLivePriceWithoutPollutingYesterdayBars(t *testing.T) {
	now := time.Date(2026, 12, 16, 11, 0, 0, 0, tradingTZ)
	cfg := DefaultConfig()
	bars := fixedFlatBars(80, "2026-12-15", 10, 10.08, 9.92) // 末根=昨日；raw ATR=0.16，MA=10
	idx := fixedFlatBars(120, "2026-12-16", 3000, 3030, 2970)
	pos := model.Position{
		Code: "sh600000", Name: "测试股", Shares: 1000, AvgCost: 10, CurrentPrice: 10.2,
		BuyDate: "2026-12-13", HighSinceBuy: 10,
	}
	acct := &model.Account{Cash: 100_000, Positions: []model.Position{pos}}
	barsMap := map[string][]model.Bar{"sh600000": bars}

	// 1) 盘中实时价 10.20，且 q.High/q.Low 极端偏离：指标仍应为昨日原始值（ATR=0.16，止损=9.71）。
	q := model.Stock{Code: "sh600000", Name: "测试股", Price: 10.20, PrevClose: 10,
		High: 50, Low: 1, Amount: 1e9, Time: now}
	plan := AnalyzeExitsAt(acct, map[string]model.Stock{"sh600000": q}, barsMap, idx, nil, cfg, now)
	if len(plan.Holdings) != 1 {
		t.Fatalf("holdings=%+v", plan.Holdings)
	}
	h := plan.Holdings[0]
	if h.ATR != round2(0.16) {
		t.Fatalf("holding ATR=%.2f want raw 0.16 (yesterday bar polluted by quote)", h.ATR)
	}
	if h.Stop != round2(10-1.8*0.16) {
		t.Fatalf("holding stop=%.2f want %.2f (ATR polluted)", h.Stop, round2(10-1.8*0.16))
	}
	if h.Price != 10.20 {
		t.Fatalf("holding price=%.2f want live 10.20", h.Price)
	}
	if wantR := round2((10.20 - 10) / (1.8 * 0.16)); h.ProfitR != wantR {
		t.Fatalf("holding ProfitR=%.2f want %.2f (live price / raw ATR)", h.ProfitR, wantR)
	}
	if h.State != "持有" || len(plan.Actions) != 0 {
		t.Fatalf("unexpected state/action: state=%s actions=%+v", h.State, plan.Actions)
	}
	heat := portfolioHeat([]model.Position{pos}, map[string]model.Stock{"sh600000": q}, barsMap, cfg, now)
	if wantHeat := 1000 * 1.8 * 0.16; math.Abs(heat-wantHeat) > 1e-6 {
		t.Fatalf("portfolioHeat=%.4f want %.4f (yesterday raw ATR)", heat, wantHeat)
	}

	// 2) 实时价 10.30（1.04R）：用 q.Price 触发首段止盈 30%，指标仍来自昨日 bars。
	qTake := model.Stock{Code: "sh600000", Name: "测试股", Price: 10.30, PrevClose: 10,
		High: 10.31, Low: 10.29, Amount: 1e9, Time: now}
	takePlan := AnalyzeExitsAt(acct, map[string]model.Stock{"sh600000": qTake}, barsMap, idx, nil, cfg, now)
	if len(takePlan.Actions) != 1 {
		t.Fatalf("expected one take action, got %+v", takePlan.Actions)
	}
	if a := takePlan.Actions[0]; a.Side != "sell" || a.Kind != "take" || a.Shares != 300 || a.Price != 10.30 {
		t.Fatalf("unexpected take action: %+v", a)
	}
	if takePlan.Holdings[0].ATR != round2(0.16) {
		t.Fatalf("take path ATR polluted: %.2f", takePlan.Holdings[0].ATR)
	}

	// 3) 实时价 9.60 跌破按昨日 ATR 算出的止损：用 q.Price 触发全部止损。
	qStop := model.Stock{Code: "sh600000", Name: "测试股", Price: 9.60, PrevClose: 10,
		High: 9.65, Low: 9.55, Amount: 1e9, Time: now}
	stopPlan := AnalyzeExitsAt(acct, map[string]model.Stock{"sh600000": qStop}, barsMap, idx, nil, cfg, now)
	if len(stopPlan.Actions) != 1 {
		t.Fatalf("expected one stop action, got %+v", stopPlan.Actions)
	}
	if a := stopPlan.Actions[0]; a.Side != "sell" || a.Kind != "stop" || a.Shares != 1000 || a.Price != 9.60 {
		t.Fatalf("unexpected stop action: %+v", a)
	}
	if stopPlan.Holdings[0].ATR != round2(0.16) {
		t.Fatalf("stop path ATR polluted: %.2f", stopPlan.Holdings[0].ATR)
	}
}

// TestRankCandidatesIgnoresStaleYesterdayBarQuote 验证备源时入场评分不被今日实时价/高低点污染：
// 候选价格用实时 q.Price，但 ATR/Ret20 等指标只来自昨日及之前的原始 bars。
func TestRankCandidatesIgnoresStaleYesterdayBarQuote(t *testing.T) {
	now := basisNow
	cfg := DefaultConfig()
	bars := fixedUptrendBars(120, "2026-12-15", 10, 0.03) // 末根=昨日
	last := bars[len(bars)-1]
	raw := Compute(bars)
	q := model.Stock{
		Code: "sh600001", Name: "候选股", Price: last.Close * 1.02, PrevClose: last.Close,
		High: last.Close * 1.08, Low: last.Close * 0.92, Amount: 2e9, LimitUp: last.Close * 1.1, Time: now,
	}
	idx := fixedUptrendBars(120, "2026-12-16", 3000, 3)
	plan := AnalyzeAt(&model.Account{Cash: 1_000_000}, map[string]model.Stock{"sh600001": q},
		map[string][]model.Bar{"sh600001": bars}, idx, nil, cfg, now)
	var cand *Candidate
	for i := range plan.Candidates {
		if plan.Candidates[i].Code == "sh600001" {
			cand = &plan.Candidates[i]
		}
	}
	if cand == nil {
		t.Fatalf("candidate not ranked; candidates=%+v", plan.Candidates)
	}
	if cand.Price != q.Price {
		t.Fatalf("candidate price=%.2f want live %.2f", cand.Price, q.Price)
	}
	if cand.ATR != round2(raw.ATR) {
		t.Fatalf("candidate ATR=%.2f want raw %.2f (yesterday bars polluted)", cand.ATR, round2(raw.ATR))
	}
	if cand.Ret20 != round2(raw.Ret20*100) {
		t.Fatalf("candidate Ret20=%.2f want raw %.2f", cand.Ret20, round2(raw.Ret20*100))
	}

	// 对照：若按旧 withQuote 语义把今日实时价/高低点写进昨日 bar，ATR 与 Ret20 都会偏移。
	polluted := append([]model.Bar(nil), bars...)
	pl := &polluted[len(polluted)-1]
	pl.Close = q.Price
	if q.High > pl.High {
		pl.High = q.High
	}
	if q.Low > 0 && q.Low < pl.Low {
		pl.Low = q.Low
	}
	pm := Compute(polluted)
	if round2(pm.ATR) == cand.ATR && round2(pm.Ret20*100) == cand.Ret20 {
		t.Fatalf("test setup ineffective: polluted metrics equal raw (ATR=%.2f Ret20=%.2f)", pm.ATR, pm.Ret20*100)
	}
}
