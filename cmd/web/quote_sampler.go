package main

import (
	"context"
	"log"
	"math"
	"sort"
	"sync"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/source"
)

const (
	quoteSampleInterval = 5 * time.Minute  // 抽样周期
	quoteSampleSize     = 50               // 每次抽成交额前 N 只
	quoteSampleTol      = 0.01             // 单只偏差阈值 1%
	quoteSampleMinDev   = 5                // 触发判定的最少偏差只数
	quotePenalty        = 10 * time.Minute // 连续异常后的冷却时长
	quoteSampleStreak   = 3                // 连续异常次数
	quoteSampleAttempt  = 20 * time.Second // 单次抽样超时
)

// quoteSampler 记录各源连续偏差次数；连续 3 次则冷却该源 10 分钟。
type quoteSampler struct {
	mu     sync.Mutex
	streak map[string]int
}

func newQuoteSampler() *quoteSampler { return &quoteSampler{streak: map[string]int{}} }

// inTradingSession 判断时间是否落在连续竞价时段（09:30-11:30 / 13:00-15:00）。
func inTradingSession(t time.Time) bool {
	if wd := t.Weekday(); wd == time.Saturday || wd == time.Sunday {
		return false
	}
	hm := t.Hour()*60 + t.Minute()
	return (hm >= 9*60+30 && hm <= 11*60+30) || (hm >= 13*60 && hm <= 15*60)
}

// topByAmount 取成交额最大的 n 只代码，成交额相同按代码稳定排序。
func topByAmount(stocks []model.Stock, n int) []string {
	if n <= 0 || len(stocks) == 0 {
		return nil
	}
	cp := make([]model.Stock, 0, len(stocks))
	for _, s := range stocks {
		if s.Code != "" && s.Price > 0 {
			cp = append(cp, s)
		}
	}
	sort.SliceStable(cp, func(i, j int) bool {
		if cp[i].Amount != cp[j].Amount {
			return cp[i].Amount > cp[j].Amount
		}
		return cp[i].Code < cp[j].Code
	})
	if len(cp) > n {
		cp = cp[:n]
	}
	out := make([]string, 0, len(cp))
	for _, s := range cp {
		out = append(out, s.Code)
	}
	return out
}

// sampleOutcome 是一次抽样的结果摘要，便于日志与测试。
type sampleOutcome struct {
	Source   string
	Sampled  int
	Deviated int
	Streak   int
	Paused   bool
}

// evaluate 比较主源与参考源的价格，累计连续偏差并给出是否需要冷却。
func (q *quoteSampler) evaluate(src string, mixed bool, codes []string, ours, ref map[string]model.Stock) sampleOutcome {
	out := sampleOutcome{Source: src}
	for _, c := range codes {
		o, ok1 := ours[c]
		r, ok2 := ref[c]
		if !ok1 || !ok2 || o.Price <= 0 || r.Price <= 0 {
			continue
		}
		out.Sampled++
		if math.Abs(o.Price/r.Price-1) > quoteSampleTol {
			out.Deviated++
		}
	}
	// 混源结果无法归责到单一源，只记录不罚。
	if mixed || src == "" || out.Sampled < quoteSampleMinDev {
		return out
	}
	need := out.Sampled / 10
	if need < quoteSampleMinDev {
		need = quoteSampleMinDev
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if out.Deviated < need {
		q.streak[src] = 0
		out.Streak = 0
		return out
	}
	q.streak[src]++
	out.Streak = q.streak[src]
	if out.Streak >= quoteSampleStreak {
		q.streak[src] = 0
		out.Paused = true
	}
	return out
}

// quoteReference 选择与主源不同的第二源用于复核。
func (a *app) quoteReference(src string) source.Source {
	if src == "tencent" {
		return source.NewSina()
	}
	return source.NewTencent()
}

// quoteSampleLoop 盘中每 5 分钟抽样一次，校验行情主链输出是否可信。
func (a *app) quoteSampleLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	last := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now()
			if now.Sub(last) < quoteSampleInterval || !inTradingSession(now) {
				continue
			}
			if !a.db.IsTradingDay(now.Format("2006-01-02")) {
				continue
			}
			last = now
			sctx, cancel := context.WithTimeout(context.Background(), quoteSampleAttempt)
			a.sampleQuotes(sctx)
			cancel()
		}
	}
}

// sampleQuotes 取成交额 Top50，用第二源复核主链行情，连续异常则冷却该源。
func (a *app) sampleQuotes(ctx context.Context) {
	snap, err := a.market.Snapshot(ctx)
	if err != nil {
		log.Printf("[抽样] 快照不可用: %v", err)
		return
	}
	ms := make([]model.Stock, 0, len(snap.Stocks))
	for _, s := range snap.Stocks {
		ms = append(ms, model.Stock{Code: s.Code, Price: s.Price, Amount: s.Amount})
	}
	codes := topByAmount(ms, quoteSampleSize)
	if len(codes) < quoteSampleMinDev {
		return
	}
	ours, err := a.mgr.Gateway().GetQuotes(codes)
	if err != nil {
		log.Printf("[抽样] 主链取价失败: %v", err)
		return
	}
	src, _, mixed := a.mgr.Gateway().LastQuoteMeta()
	ref, err := a.quoteReference(src).FetchQuotes(codes)
	if err != nil {
		log.Printf("[抽样] 参考源失败: %v", err)
		return
	}
	out := a.sampler.evaluate(src, mixed, codes, ours, ref)
	log.Printf("[抽样] 源 %s 抽样 %d 只，偏差 %d 只（连续 %d 次）", src, out.Sampled, out.Deviated, out.Streak)
	if out.Paused && a.mgr.Gateway().Penalize(src, quotePenalty) {
		log.Printf("[抽样] 源 %s 连续 %d 次偏差，冷却 %s", src, quoteSampleStreak, quotePenalty)
	}
}
