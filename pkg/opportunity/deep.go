package opportunity

import (
	"context"
	"math"
	"sort"
	"sync"
	"time"

	"aiguling/pkg/eligibility"
	"aiguling/pkg/marketboard"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

// BarProvider 是批量深析所需的最小行情能力。
type BarProvider interface {
	GetBars(code string, count int) ([]model.Bar, error)
}

// DeepOptions 控制批量深析的并发与范围。
type DeepOptions struct {
	Workers    int
	Limit      int // 0 表示保留全部合格标的
	MinBars    int
	MaxAnalyze int // 0 表示分析全部合格标的；>0 仅用于限流/演练
}

// DeepItem 是单只股票的深析结果。
type DeepItem struct {
	Code          string  `json:"code"`
	Name          string  `json:"name"`
	Industry      string  `json:"industry"`
	Price         float64 `json:"price"`
	Score         float64 `json:"score"`
	SnapshotScore float64 `json:"snapshot_score"`
	DeepScore     float64 `json:"deep_score"`
	ATRPct        float64 `json:"atr_pct"`
	Ret20         float64 `json:"ret20"`
	RSI           float64 `json:"rsi"`
	VolumeRatio   float64 `json:"volume_ratio"`
	Bars          int     `json:"bars"`
	Setup         string  `json:"setup"`
}

// DeepResult 是一次全市场深析的汇总。
type DeepResult struct {
	AsOf        string     `json:"as_of"`
	GeneratedAt string     `json:"generated_at"`
	Universe    int        `json:"universe"`
	Eligible    int        `json:"eligible"`
	Analyzed    int        `json:"analyzed"`
	Failed      int        `json:"failed"`
	Skipped     int        `json:"skipped"`
	CoveragePct float64    `json:"coverage_pct"`
	Items       []DeepItem `json:"items"`
}

// DeepScan 对快照中的全部合格标的做 120 日 K 线深析。
// 该函数只做研究/次日候选，不直接下单；调用方应在收盘后异步执行。
func DeepScan(ctx context.Context, snap *marketboard.Snapshot, scope *eligibility.Scope, provider BarProvider, opt DeepOptions) DeepResult {
	res := DeepResult{Items: []DeepItem{}}
	if snap == nil || provider == nil {
		return res
	}
	if opt.Workers <= 0 {
		opt.Workers = 6
	}
	if opt.Workers > 16 {
		opt.Workers = 16
	}
	if opt.MinBars <= 0 {
		opt.MinBars = 60
	}
	res.AsOf = snap.AsOf.Format(time.RFC3339)
	res.GeneratedAt = time.Now().Format(time.RFC3339)
	res.Universe = len(snap.Stocks)

	type job struct {
		idx int
	}
	jobs := make(chan job)
	var mu sync.Mutex
	var eligible, analyzed, failed, skipped int

	// 先按快照资格过滤，避免为 ST/停牌/涨停标的浪费 K 线请求。
	valid := make([]int, 0, len(snap.Stocks))
	for i := range snap.Stocks {
		if candidate(&snap.Stocks[i], scope) {
			valid = append(valid, i)
		}
	}
	eligible = len(valid)
	res.Eligible = eligible
	if opt.MaxAnalyze > 0 && len(valid) > opt.MaxAnalyze {
		valid = valid[:opt.MaxAnalyze]
	}
	if len(valid) == 0 {
		return res
	}

	var wg sync.WaitGroup
	for w := 0; w < opt.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if ctx.Err() != nil {
					return
				}
				s := &snap.Stocks[j.idx]
				bars, err := provider.GetBars(s.Code, 120)
				if err != nil || len(bars) < opt.MinBars {
					mu.Lock()
					failed++
					mu.Unlock()
					continue
				}
				m := strategy.Compute(bars)
				if m.Bars < opt.MinBars || m.Price <= 0 || m.ATRPct <= 0 || m.ATRPct > 0.12 {
					mu.Lock()
					skipped++
					mu.Unlock()
					continue
				}
				base := buildItem(s)
				deep := deepScore(m)
				item := DeepItem{
					Code: s.Code, Name: s.Name, Industry: s.Industry, Price: m.Price,
					Score: round1(base.Score*0.25 + deep*0.75), SnapshotScore: base.Score,
					DeepScore: round1(deep), ATRPct: m.ATRPct, Ret20: m.Ret20, RSI: m.RSI,
					VolumeRatio: m.VolRatio, Bars: m.Bars, Setup: deepSetup(m),
				}
				mu.Lock()
				res.Items = append(res.Items, item)
				analyzed++
				mu.Unlock()
			}
		}()
	}
dispatch:
	for _, idx := range valid {
		select {
		case jobs <- job{idx: idx}:
		case <-ctx.Done():
			break dispatch
		}
	}
	close(jobs)
	wg.Wait()

	res.Analyzed = analyzed
	res.Failed = failed
	res.Skipped = skipped
	if eligible > 0 {
		res.CoveragePct = round1(float64(analyzed) / float64(eligible) * 100)
	}
	sort.SliceStable(res.Items, func(i, j int) bool {
		if math.Abs(res.Items[i].Score-res.Items[j].Score) > 0.0001 {
			return res.Items[i].Score > res.Items[j].Score
		}
		return res.Items[i].Code < res.Items[j].Code
	})
	if opt.Limit > 0 && len(res.Items) > opt.Limit {
		res.Items = res.Items[:opt.Limit]
	}
	return res
}

// deepScore 把日线结构、动量、RSI、量能和波动率折算为 0-100 分。
func deepScore(m strategy.Metrics) float64 {
	trend := 50.0
	if m.MA20 > 0 && m.MA60 > 0 {
		if m.MA20 > m.MA60 {
			trend = 78
		}
		if m.Price > m.MA20 {
			trend += 10
		}
		if m.Slope20 > 0 {
			trend += 12
		}
	}
	trend = clamp(trend, 0, 100)
	mom := clamp(50+m.Ret20*220, 0, 100)
	rsiScore := clamp(100-math.Abs(m.RSI-58)*2.5, 0, 100)
	volScore := clamp(m.VolRatio*32, 0, 100)
	// 强势趋势股天然高波动，波动率惩罚放宽到 4% 目标/5% 带宽，避免高弹性领涨股被一票压低。
	atrScore := clamp(100-math.Abs(m.ATRPct-0.04)/0.05*55, 0, 100)
	return trend*0.35 + mom*0.20 + rsiScore*0.15 + volScore*0.15 + atrScore*0.15
}

func deepSetup(m strategy.Metrics) string {
	switch {
	case m.MA20 > 0 && m.MA60 > 0 && m.MA20 > m.MA60 && m.Price > m.MA20 && m.VolRatio >= 1.2:
		return "趋势放量"
	case m.MA20 > 0 && m.Price > m.MA20 && m.RSI >= 70:
		return "强势延续"
	case m.MA20 > 0 && math.Abs(m.Price-m.MA20) <= 0.9*m.ATR:
		return "均线回踩"
	case m.RSI < 38:
		return "超跌观察"
	default:
		return "结构待确认"
	}
}
