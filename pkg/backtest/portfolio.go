// Package backtest 历史回测。portfolio.go 是 v5 组合策略的逐日回测器，
// 与旧的单标 backtest.go 并存，供策略验收使用。
package backtest

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/matching"
	"aiguling/pkg/model"
	"aiguling/pkg/risk"
	"aiguling/pkg/sector"
	"aiguling/pkg/strategy"
)

// Dataset 组合回测数据。Bars 按时间升序，Index 为基准指数日线。
type Dataset struct {
	Codes   []string
	Names   map[string]string
	Bars    map[string][]model.Bar
	Index   []model.Bar
	Sectors map[string]string
}

// PortfolioConfig 组合回测参数
type PortfolioConfig struct {
	StartCash           float64
	Warmup              int
	SlippageBps         float64
	MaxParticipationPct float64
	Strategy            strategy.Config
	// StrategyOverrides 是显式覆盖项，在插件 Apply 之后逐项生效（仅非零字段覆盖）。
	// 参数优先级：strategy.DefaultConfig < Strategy 基线 < Plugin.Apply 基线 < StrategyOverrides。
	StrategyOverrides *strategy.Config
	StrategyID        string // P4 策略插件 ID；空值按 swing_v1
	Game              config.GameConfig
	// BenchmarkMode 基准口径：""/"pool" 为股票池等权买入持有（默认）；"index" 为 Dataset.Index 指数买入持有。
	BenchmarkMode string
}

// EquityPointV5 每日净值点
type EquityPointV5 struct {
	Date       string  `json:"date"`
	Equity     float64 `json:"equity"`
	Benchmark  float64 `json:"benchmark"`
	Cash       float64 `json:"cash"`
	Invested   float64 `json:"invested"`
	Positions  int     `json:"positions"`
	Regime     string  `json:"regime"`
	Candidates int     `json:"candidates"`
	DailyRet   float64 `json:"daily_return"`
	Drawdown   float64 `json:"drawdown"`
}

// RoundTrip 一笔卖出对应的已实现交易
type RoundTrip struct {
	Code       string  `json:"code"`
	Name       string  `json:"name"`
	EntryDate  string  `json:"entry_date"`
	ExitDate   string  `json:"exit_date"`
	Shares     int     `json:"shares"`
	EntryPrice float64 `json:"entry_price"`
	ExitPrice  float64 `json:"exit_price"`
	PnL        float64 `json:"pnl"`
	ReturnPct  float64 `json:"return_pct"`
	Days       int     `json:"days"`
	Reason     string  `json:"reason"`
}

// PortfolioResult 组合回测结果
type PortfolioResult struct {
	StrategyID      string          `json:"strategy_id"`
	BenchmarkMode   string          `json:"benchmark_mode,omitempty"`
	StartDate       string          `json:"start_date"`
	EndDate         string          `json:"end_date"`
	TradingDays     int             `json:"trading_days"`
	InitialCapital  float64         `json:"initial_capital"`
	FinalEquity     float64         `json:"final_equity"`
	TotalReturn     float64         `json:"total_return"`
	Annualized      float64         `json:"annualized"`
	MaxDrawdown     float64         `json:"max_drawdown"`
	Sharpe          float64         `json:"sharpe"`
	WinRate         float64         `json:"win_rate"`
	ProfitFactor    float64         `json:"profit_factor"`
	AvgHoldDays     float64         `json:"avg_hold_days"`
	Turnover        float64         `json:"turnover"`
	TurnoverAmount  float64         `json:"turnover_amount"` // 累计成交金额（买卖双边，含滑点后成交价）
	TradeCount      int             `json:"trade_count"`
	ClosedTrades    int             `json:"closed_trades"`
	BenchmarkReturn float64         `json:"benchmark_return"`
	BenchmarkMaxDD  float64         `json:"benchmark_max_dd"`
	ExcessReturn    float64         `json:"excess_return"`
	EquityCurve     []EquityPointV5 `json:"equity_curve"`
	RoundTrips      []RoundTrip     `json:"round_trips"`
	RejectCount     int             `json:"reject_count"`
	UnfilledCount   int             `json:"unfilled_count"`
	Yearly          []YearStat      `json:"yearly"`
	ExitAttribution []ExitStat      `json:"exit_attribution"`
	CostEstimate    *CostEstimate   `json:"cost_estimate,omitempty"`
}

func (c PortfolioConfig) normalized() PortfolioConfig {
	if c.StartCash <= 0 {
		c.StartCash = 1_000_000
	}
	if c.Warmup < 60 {
		c.Warmup = 120
	}
	if c.SlippageBps < 0 {
		c.SlippageBps = 5
	}
	if c.MaxParticipationPct <= 0 {
		c.MaxParticipationPct = 0.01
	}
	if c.Strategy.MaxPositions <= 0 {
		c.Strategy = strategy.DefaultConfig()
	}
	c.StrategyID = strategy.ResolvePlugin(c.StrategyID).ID()
	return c
}

// EffectiveStrategy 返回 RunPortfolio 实际执行的策略参数：先解析策略插件并对基线
// Strategy 应用 Plugin.Apply，再应用 StrategyOverrides（仅非零字段覆盖）。
// 默认无覆盖时与旧版 RunPlugin(..., cfg.Strategy) 的插件语义完全一致。
func EffectiveStrategy(cfg PortfolioConfig) strategy.Config {
	base := cfg.Strategy
	if base.MaxPositions <= 0 {
		base = strategy.DefaultConfig()
	}
	eff := strategy.ResolvePlugin(cfg.StrategyID).Apply(base)
	if cfg.StrategyOverrides != nil {
		eff = applyStrategyOverrides(eff, *cfg.StrategyOverrides)
	}
	return eff
}

// applyStrategyOverrides 将显式覆盖项的非零字段写入生效配置。
// 零值表示“未覆盖”，因此无法用零值显式关闭某个参数（与 CLI 仅 >0 才形成覆盖的约定一致）。
func applyStrategyOverrides(dst, ov strategy.Config) strategy.Config {
	if ov.Kind != "" {
		dst.Kind = ov.Kind
	}
	if ov.MaxPositions > 0 {
		dst.MaxPositions = ov.MaxPositions
	}
	if ov.MaxSingleWeight > 0 {
		dst.MaxSingleWeight = ov.MaxSingleWeight
	}
	if ov.MaxSectorWeight > 0 {
		dst.MaxSectorWeight = ov.MaxSectorWeight
	}
	if ov.MaxSectorCount > 0 {
		dst.MaxSectorCount = ov.MaxSectorCount
	}
	if ov.MinCashPct > 0 {
		dst.MinCashPct = ov.MinCashPct
	}
	if ov.RiskPerTradePct > 0 {
		dst.RiskPerTradePct = ov.RiskPerTradePct
	}
	if ov.MaxPortfolioHeat > 0 {
		dst.MaxPortfolioHeat = ov.MaxPortfolioHeat
	}
	if ov.ATRStopMult > 0 {
		dst.ATRStopMult = ov.ATRStopMult
	}
	if ov.ATRTrailMult > 0 {
		dst.ATRTrailMult = ov.ATRTrailMult
	}
	if ov.TakeProfitR > 0 {
		dst.TakeProfitR = ov.TakeProfitR
	}
	if ov.PartialTakePct > 0 {
		dst.PartialTakePct = ov.PartialTakePct
	}
	if ov.FirstTakeR > 0 {
		dst.FirstTakeR = ov.FirstTakeR
	}
	if ov.SecondTakeR > 0 {
		dst.SecondTakeR = ov.SecondTakeR
	}
	if ov.FirstTakePct > 0 {
		dst.FirstTakePct = ov.FirstTakePct
	}
	if ov.SecondTakePct > 0 {
		dst.SecondTakePct = ov.SecondTakePct
	}
	if ov.BreakevenR > 0 {
		dst.BreakevenR = ov.BreakevenR
	}
	if ov.TrailActivateR > 0 {
		dst.TrailActivateR = ov.TrailActivateR
	}
	if ov.RunWinnerR > 0 {
		dst.RunWinnerR = ov.RunWinnerR
	}
	if ov.TimeStopDays > 0 {
		dst.TimeStopDays = ov.TimeStopDays
	}
	if ov.FastExitSeconds > 0 {
		dst.FastExitSeconds = ov.FastExitSeconds
	}
	if ov.MinScore > 0 {
		dst.MinScore = ov.MinScore
	}
	if ov.MinAmount > 0 {
		dst.MinAmount = ov.MinAmount
	}
	if ov.MinPrice > 0 {
		dst.MinPrice = ov.MinPrice
	}
	if ov.MaxATRPct > 0 {
		dst.MaxATRPct = ov.MaxATRPct
	}
	if ov.MaxRet20 > 0 {
		dst.MaxRet20 = ov.MaxRet20
	}
	if ov.TargetATRPct > 0 {
		dst.TargetATRPct = ov.TargetATRPct
	}
	if ov.MaxLiquidityPct > 0 {
		dst.MaxLiquidityPct = ov.MaxLiquidityPct
	}
	if ov.MinEV2Pct > 0 {
		dst.MinEV2Pct = ov.MinEV2Pct
	}
	if ov.MinRR2 > 0 {
		dst.MinRR2 = ov.MinRR2
	}
	if ov.MinStopPct > 0 {
		dst.MinStopPct = ov.MinStopPct
	}
	if ov.T2FailPct > 0 {
		dst.T2FailPct = ov.T2FailPct
	}
	if ov.HoldMinScore > 0 {
		dst.HoldMinScore = ov.HoldMinScore
	}
	if ov.HoldMinUpsidePct > 0 {
		dst.HoldMinUpsidePct = ov.HoldMinUpsidePct
	}
	if ov.MaxHoldDays > 0 {
		dst.MaxHoldDays = ov.MaxHoldDays
	}
	if ov.SwingTargetPct > 0 {
		dst.SwingTargetPct = ov.SwingTargetPct
	}
	if ov.ReserveSlots > 0 {
		dst.ReserveSlots = ov.ReserveSlots
	}
	// 研究实验开关（零值=默认行为）；整组覆盖，便于预注册变体显式启用。
	dst.Experiment = ov.Experiment
	return dst
}

// RunPortfolio 执行组合回测。信号在收盘后生成，订单在下一交易日开盘撮合。
func RunPortfolio(ds Dataset, cfg PortfolioConfig) (*PortfolioResult, error) {
	cfg = cfg.normalized()
	if len(ds.Index) <= cfg.Warmup {
		return nil, fmt.Errorf("指数日线不足：需要至少 %d 根，实际 %d", cfg.Warmup+1, len(ds.Index))
	}
	codes := uniqueCodes(ds.Codes)
	if len(codes) == 0 {
		return nil, fmt.Errorf("回测股票池为空")
	}
	barAt := map[string]map[string]int{}
	for _, code := range codes {
		m := map[string]int{}
		for i, b := range ds.Bars[code] {
			m[b.Date] = i
		}
		barAt[code] = m
	}

	acct := &model.Account{Cash: cfg.StartCash, InitialCapital: cfg.StartCash, InvestedCapital: cfg.StartCash}
	matcher := matching.NewWithConfig(matching.Config{SlippageBps: cfg.SlippageBps, MaxParticipationPct: cfg.MaxParticipationPct})
	gate := risk.New(cfg.Game)
	gate.SetPortfolioLimits(risk.DefaultPortfolioLimits())
	gate.SetSectorProvider(sector.Name)
	benchmarkMode := strings.ToLower(strings.TrimSpace(cfg.BenchmarkMode))
	if benchmarkMode == "" {
		benchmarkMode = "pool"
	}
	if benchmarkMode != "pool" && benchmarkMode != "index" {
		return nil, fmt.Errorf("不支持的基准口径：%s（可选 pool / index）", cfg.BenchmarkMode)
	}
	indexClose := make(map[string]float64, len(ds.Index))
	for _, b := range ds.Index {
		if b.Close > 0 {
			indexClose[b.Date] = b.Close
		}
	}
	if benchmarkMode == "index" && len(indexClose) == 0 {
		return nil, fmt.Errorf("指数基准口径缺少有效指数日线")
	}
	var pending []model.Decision
	var trades []model.Trade
	var roundTrips []RoundTrip
	var equityCurve []EquityPointV5
	rejectCount := 0
	unfilledCount := 0
	var peak, benchPeak float64
	totalTurnover := 0.0
	benchEntry := map[string]float64{}
	indexBenchStart := 0.0
	indexBenchLast := cfg.StartCash

	startIdx := cfg.Warmup
	// 回测始终使用注入的回测日 clock，不能让 Analyze 内部回退到 time.Now()：
	// 否则历史持仓的 daysHeld 会按真实系统时间计算，时间止损几乎立即误触发。
	effStrategy := EffectiveStrategy(cfg)
	for day := startIdx; day < len(ds.Index); day++ {
		date := ds.Index[day].Date
		clock := dateTime(date)
		matcher.SetClock(func() time.Time { return clock })

		// 1) 昨日收盘信号，今日开盘撮合。
		if len(pending) > 0 {
			openQuotes := quotesAt(ds, codes, barAt, date, true)
			want := pending
			pending = nil
			passed, rejected := gate.Filter(acct, openQuotes, want, map[string]bool{})
			rejectCount += len(rejected)
			for _, d := range passed {
				if d.Action != "sell" {
					continue
				}
				before, ok := positionOf(acct, d.Code)
				if !ok {
					continue
				}
				q, filled := limitFillQuote(openQuotes[d.Code], d)
				if !filled {
					unfilledCount++
					continue
				}
				r := matcher.Sell(acct, q, d.Shares, d.Reason)
				if !r.Success {
					rejectCount++
					continue
				}
				trades = append(trades, r.Trade)
				totalTurnover += r.Trade.Amount
				// 与 Loop.Execute 保持一致：只有计划股数全部成交才打标，部分成交留待后续补卖。
				if r.Trade.Shares >= d.Shares {
					if strings.Contains(d.Reason, "止损") {
						for i := range acct.Positions {
							if acct.Positions[i].Code == d.Code {
								acct.Positions[i].StopLossTriggered = true
							}
						}
					}
					if strings.Contains(d.Reason, "分批止盈") || strings.Contains(d.Reason, "轮动锁利") {
						stage := 0
						switch {
						case strings.Contains(d.Reason, "①"), strings.Contains(d.Reason, "轮动锁利"):
							stage = 1
						case strings.Contains(d.Reason, "②"), strings.Contains(d.Reason, "③"):
							stage = 2
						}
						if stage > 0 {
							for i := range acct.Positions {
								if acct.Positions[i].Code == d.Code {
									if stage > acct.Positions[i].TakeStage {
										acct.Positions[i].TakeStage = stage
									}
									acct.Positions[i].PartialTPDone = true
								}
							}
						}
					}
				}
				rt := RoundTrip{
					Code: d.Code, Name: d.Name, EntryDate: before.BuyDate, ExitDate: date,
					Shares: r.Trade.Shares, EntryPrice: before.AvgCost, ExitPrice: r.Trade.Price,
					PnL:  (r.Trade.Price-before.AvgCost)*float64(r.Trade.Shares) - r.Trade.Commission - r.Trade.StampTax,
					Days: daysBetween(before.BuyDate, date), Reason: d.Reason,
				}
				if before.AvgCost > 0 {
					rt.ReturnPct = (r.Trade.Price - before.AvgCost) / before.AvgCost
				}
				roundTrips = append(roundTrips, rt)
			}
			for _, d := range passed {
				if d.Action != "buy" {
					continue
				}
				q, filled := limitFillQuote(openQuotes[d.Code], d)
				if !filled {
					unfilledCount++
					continue
				}
				r := matcher.Buy(acct, q, d.Shares, d.Reason)
				if !r.Success {
					rejectCount++
					continue
				}
				trades = append(trades, r.Trade)
				totalTurnover += r.Trade.Amount
			}
		}

		// 2) 收盘估值。
		closeQuotes := quotesAt(ds, codes, barAt, date, false)
		matcher.UpdatePrices(acct, closeQuotes)
		equity := acct.TotalAssets()
		if day == startIdx {
			peak = equity
		}
		if equity > peak {
			peak = equity
		}
		benchmark := 0.0
		if benchmarkMode == "index" {
			indexBenchStart, indexBenchLast, benchmark = indexBenchmarkEquity(indexClose, date, cfg.StartCash, indexBenchStart, indexBenchLast)
		} else {
			benchmark = benchmarkEquity(ds, codes, barAt, date, cfg.StartCash, benchEntry)
		}
		if benchmark > benchPeak {
			benchPeak = benchmark
		}
		dd := 0.0
		if peak > 0 {
			dd = (peak - equity) / peak
		}
		point := EquityPointV5{
			Date: date, Equity: equity, Benchmark: benchmark,
			Cash: acct.Cash, Invested: equity - acct.Cash, Positions: len(acct.Positions), Drawdown: dd,
		}
		if len(equityCurve) > 0 {
			prev := equityCurve[len(equityCurve)-1].Equity
			if prev > 0 {
				point.DailyRet = equity/prev - 1
			}
		}

		// 3) 收盘后生成下一交易日计划。
		if day < len(ds.Index)-1 {
			barsUpTo := map[string][]model.Bar{}
			for _, code := range codes {
				if i, ok := barAt[code][date]; ok {
					barsUpTo[code] = tailBars(ds.Bars[code][:i+1], 260)
				}
			}
			sectors := ds.Sectors
			if sectors == nil {
				sectors = map[string]string{}
			}
			// plugin.Apply 语义保留在 EffectiveStrategy 中，这里显式传入回测日 clock。
			plan := strategy.AnalyzeAt(acct, closeQuotes, barsUpTo, tailBars(ds.Index[:day+1], 260), sectors, effStrategy, clock)
			point.Regime = string(plan.Regime)
			point.Candidates = len(plan.Candidates)
			boughtToday := map[string]bool{}
			for _, p := range acct.Positions {
				if p.TodayBuyDate == date {
					boughtToday[p.Code] = true
				}
			}
			passed, rejected := gate.Filter(acct, closeQuotes, plan.Decisions(), boughtToday)
			rejectCount += len(rejected)
			pending = passed
		}
		equityCurve = append(equityCurve, point)
	}

	res := summarizePortfolio(equityCurve, roundTrips, trades, cfg.StartCash, totalTurnover)
	res.StrategyID = cfg.StrategyID
	res.BenchmarkMode = benchmarkMode
	res.RejectCount = rejectCount
	res.UnfilledCount = unfilledCount
	res.StartDate = equityCurve[0].Date
	res.EndDate = equityCurve[len(equityCurve)-1].Date
	res.TradingDays = len(equityCurve)
	res.BenchmarkMaxDD = benchmarkMaxDD(equityCurve)
	res.TurnoverAmount = totalTurnover
	res.Yearly = YearlyBreakdown(equityCurve, cfg.StartCash)
	res.ExitAttribution = ExitAttribution(roundTrips)
	res.CostEstimate = EstimateCosts(totalTurnover, cfg.StartCash, res.FinalEquity, cfg.SlippageBps)
	return res, nil
}

func summarizePortfolio(curve []EquityPointV5, rts []RoundTrip, trades []model.Trade, initial, turnover float64) *PortfolioResult {
	res := &PortfolioResult{InitialCapital: initial, EquityCurve: curve, RoundTrips: rts, TradeCount: len(trades)}
	if len(curve) == 0 {
		return res
	}
	res.FinalEquity = curve[len(curve)-1].Equity
	res.TotalReturn = res.FinalEquity/initial - 1
	days := len(curve)
	if days > 0 && res.FinalEquity > 0 {
		res.Annualized = math.Pow(res.FinalEquity/initial, 252/float64(days)) - 1
	}
	peak := initial
	var rets []float64
	for i, p := range curve {
		if p.Equity > peak {
			peak = p.Equity
		}
		if peak > 0 {
			dd := (peak - p.Equity) / peak
			if dd > res.MaxDrawdown {
				res.MaxDrawdown = dd
			}
		}
		if i > 0 {
			prev := curve[i-1].Equity
			if prev > 0 {
				rets = append(rets, p.Equity/prev-1)
			}
		}
	}
	if len(rets) > 1 {
		mean, std := meanStd(rets)
		if std > 0 {
			res.Sharpe = mean / std * math.Sqrt(252)
		}
	}
	wins, losses := 0, 0
	var winAmt, lossAmt float64
	for _, r := range rts {
		if r.PnL > 0 {
			wins++
			winAmt += r.PnL
		} else if r.PnL < 0 {
			losses++
			lossAmt += -r.PnL
		}
	}
	res.ClosedTrades = len(rts)
	if len(rts) > 0 {
		res.WinRate = float64(wins) / float64(len(rts))
	}
	if lossAmt > 0 {
		res.ProfitFactor = winAmt / lossAmt
	} else if winAmt > 0 {
		res.ProfitFactor = math.Inf(1)
	}
	var holdDays float64
	for _, r := range rts {
		holdDays += float64(r.Days)
	}
	if len(rts) > 0 {
		res.AvgHoldDays = holdDays / float64(len(rts))
	}
	avgEquity := 0.0
	for _, p := range curve {
		avgEquity += p.Equity
	}
	if len(curve) > 0 {
		avgEquity /= float64(len(curve))
	}
	if avgEquity > 0 {
		res.Turnover = turnover / avgEquity
	}
	firstBench := curve[0].Benchmark
	if firstBench > 0 {
		res.BenchmarkReturn = curve[len(curve)-1].Benchmark/firstBench - 1
	}
	res.ExcessReturn = res.TotalReturn - res.BenchmarkReturn
	return res
}

func quotesAt(ds Dataset, codes []string, barAt map[string]map[string]int, date string, open bool) map[string]model.Stock {
	out := map[string]model.Stock{}
	for _, code := range codes {
		i, ok := barAt[code][date]
		if !ok {
			continue
		}
		bars := ds.Bars[code]
		b := bars[i]
		prev := 0.0
		if i > 0 {
			prev = bars[i-1].Close
		}
		price := b.Close
		if open && b.Open > 0 {
			price = b.Open
		}
		if price <= 0 {
			continue
		}
		up, down := 0.0, 0.0
		if prev > 0 {
			pct := limitPct(code)
			up = round2(prev * (1 + pct))
			down = round2(prev * (1 - pct))
		}
		chg := 0.0
		if prev > 0 {
			chg = (price/prev - 1) * 100
		}
		name := ds.Names[code]
		if name == "" {
			name = config.DefaultNames[code]
		}
		// 日线源的 Volume 单位为手，统一换算为股；成交额用当日典型价估算分时均价，避免回测中 VWAP 恒等于收盘价。
		volShares := b.Volume * 100
		avgPrice := b.Close
		if b.High > 0 && b.Low > 0 {
			avgPrice = (b.High + b.Low + b.Close) / 3
		}
		out[code] = model.Stock{
			Code: code, Name: name, Price: price, PrevClose: prev,
			Open: b.Open, High: b.High, Low: b.Low, Volume: volShares,
			Amount: float64(volShares) * avgPrice, ChangePct: chg,
			LimitUp: up, LimitDown: down, Time: dateTime(date),
		}
	}
	return out
}

// limitFillQuote 按日线高低价判断限价单是否触价成交，返回成交价对应的行情。
// 非限价单按次日开盘价直接成交；限价日单当日未触价则视为未成交（与实盘日内挂单到期作废口径一致）。
func limitFillQuote(q model.Stock, d model.Decision) (model.Stock, bool) {
	if !strings.EqualFold(strings.TrimSpace(d.OrderType), "limit") || d.LimitPrice <= 0 {
		return q, true
	}
	openPx := q.Open
	if openPx <= 0 {
		openPx = q.Price
	}
	if openPx <= 0 {
		return q, false
	}
	if strings.EqualFold(d.Action, "buy") {
		if q.Low > 0 && q.Low > d.LimitPrice+0.001 {
			return q, false
		}
		if openPx > d.LimitPrice {
			openPx = d.LimitPrice
		}
		q.Price = openPx
		return q, true
	}
	if strings.EqualFold(d.Action, "sell") {
		if q.High > 0 && q.High < d.LimitPrice-0.001 {
			return q, false
		}
		if openPx < d.LimitPrice {
			openPx = d.LimitPrice
		}
		q.Price = openPx
		return q, true
	}
	return q, true
}

// indexBenchmarkEquity 返回指数基准净值：以回测首日指数收盘归一化为初始资金，缺当日指数时沿用上一有效值。
func indexBenchmarkEquity(indexClose map[string]float64, date string, cash, start, last float64) (newStart, newLast, equity float64) {
	newStart, newLast = start, last
	if closePx := indexClose[date]; closePx > 0 {
		if newStart <= 0 {
			newStart = closePx
			newLast = cash
		} else {
			newLast = cash * closePx / newStart
		}
	}
	if newLast <= 0 {
		newLast = cash
	}
	return newStart, newLast, newLast
}

func benchmarkEquity(ds Dataset, codes []string, barAt map[string]map[string]int, date string, cash float64, entry map[string]float64) float64 {
	if len(entry) == 0 {
		for _, code := range codes {
			if i, ok := barAt[code][date]; ok {
				entry[code] = ds.Bars[code][i].Close
			}
		}
	}
	if len(entry) == 0 {
		return cash
	}
	per := cash / float64(len(entry))
	// 按代码排序汇总，避免 map 遍历顺序造成浮点求和顺序漂移，保证同一输入多次回测逐位可复现。
	entryCodes := make([]string, 0, len(entry))
	for code := range entry {
		entryCodes = append(entryCodes, code)
	}
	sort.Strings(entryCodes)
	total := 0.0
	for _, code := range entryCodes {
		px := entry[code]
		if px <= 0 {
			continue
		}
		i, ok := barAt[code][date]
		if !ok {
			total += per
			continue
		}
		total += per * ds.Bars[code][i].Close / px
	}
	return total
}

func benchmarkMaxDD(curve []EquityPointV5) float64 {
	if len(curve) == 0 {
		return 0
	}
	peak := curve[0].Benchmark
	maxDD := 0.0
	for _, p := range curve {
		if p.Benchmark > peak {
			peak = p.Benchmark
		}
		if peak > 0 {
			dd := (peak - p.Benchmark) / peak
			if dd > maxDD {
				maxDD = dd
			}
		}
	}
	return maxDD
}

func positionOf(a *model.Account, code string) (model.Position, bool) {
	for _, p := range a.Positions {
		if p.Code == code {
			return p, true
		}
	}
	return model.Position{}, false
}

func dateTime(date string) time.Time {
	t, err := time.ParseInLocation("2006-01-02", date, time.Local)
	if err != nil {
		return time.Now()
	}
	return t.Add(15 * time.Hour)
}

func daysBetween(a, b string) int {
	if a == "" {
		return 0
	}
	ta, err1 := time.ParseInLocation("2006-01-02", a, time.Local)
	tb, err2 := time.ParseInLocation("2006-01-02", b, time.Local)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(tb.Sub(ta).Hours() / 24)
}

func tailBars(b []model.Bar, n int) []model.Bar {
	if n <= 0 || len(b) <= n {
		return b
	}
	return b[len(b)-n:]
}

func limitPct(code string) float64 {
	c := strings.ToLower(code)
	if strings.HasPrefix(c, "sz30") || strings.HasPrefix(c, "sh688") {
		return 0.20
	}
	return 0.10
}

func uniqueCodes(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		s = strings.ToLower(strings.TrimSpace(s))
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func meanStd(v []float64) (float64, float64) {
	if len(v) == 0 {
		return 0, 0
	}
	mean := 0.0
	for _, x := range v {
		mean += x
	}
	mean /= float64(len(v))
	var ss float64
	for _, x := range v {
		ss += (x - mean) * (x - mean)
	}
	if len(v) < 2 {
		return mean, 0
	}
	return mean, math.Sqrt(ss / float64(len(v)-1))
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
