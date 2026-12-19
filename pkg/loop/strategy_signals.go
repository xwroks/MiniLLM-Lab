package loop

import (
	"math"
	"strings"
	"time"

	"aiguling/pkg/strategy"
)

// marketSignals 聚合个股新闻情绪与主力资金净占比，供确定性策略内核叠加评分。
// 交易主循环绝不在此阻塞等待网络或慢查询：
//   - 新闻只读内存缓存，未命中仅触发后台异步刷新，本轮按无新闻因子处理；
//   - 资金流直接读取全市场快照注入的只读函数，快照缺失时该因子不参与。
func (l *Loop) marketSignals(codes []string) *strategy.Signals {
	l.mu.Lock()
	p := l.prov
	l.mu.Unlock()
	if p == nil || len(codes) == 0 {
		return nil
	}
	allowed := make(map[string]bool, len(codes))
	for _, c := range codes {
		if key := strings.ToLower(strings.TrimSpace(c)); key != "" {
			allowed[key] = true
		}
	}
	newsSent := map[string]float64{}
	if p.news != nil {
		items := p.news.Peek(10 * time.Minute)
		if items == nil {
			p.news.RefreshAsync()
			items = p.news.Peek(30 * time.Minute)
		}
		sum := map[string]float64{}
		weight := map[string]float64{}
		for _, it := range items {
			s := it.Sentiment
			if s == 0 || math.IsNaN(s) || math.IsInf(s, 0) {
				continue
			}
			if s > 1 {
				s = 1
			} else if s < -1 {
				s = -1
			}
			w := it.Reliability
			if w <= 0 || math.IsNaN(w) || math.IsInf(w, 0) {
				w = 1
			}
			if w > 1 {
				w = 1
			}
			for _, rs := range it.RelatedStocks {
				code := strings.ToLower(strings.TrimSpace(rs.Code))
				if !allowed[code] {
					continue
				}
				sum[code] += s * w
				weight[code] += w
			}
		}
		for code, w := range weight {
			if w <= 0 {
				continue
			}
			v := math.Round(sum[code]/w*100) / 100
			if v != 0 {
				newsSent[code] = v
			}
		}
	}
	flows := map[string]float64{}
	longs := map[string]float64{}
	specs := map[string]float64{}
	for _, c := range codes {
		key := strings.ToLower(strings.TrimSpace(c))
		if key == "" || !allowed[key] {
			continue
		}
		if r, ok := p.MoneyFlowRatio(c); ok && r != 0 && !math.IsNaN(r) && !math.IsInf(r, 0) {
			flows[key] = r
		}
		if ls, ss, ok := p.MarketScores(c); ok {
			if ls > 0 && !math.IsNaN(ls) && !math.IsInf(ls, 0) {
				longs[key] = ls
			}
			if ss > 0 && !math.IsNaN(ss) && !math.IsInf(ss, 0) {
				specs[key] = ss
			}
		}
	}
	if len(newsSent) == 0 && len(flows) == 0 && len(longs) == 0 && len(specs) == 0 {
		return nil
	}
	return &strategy.Signals{NewsSentiment: newsSent, MoneyFlowRatio: flows, LongScore: longs, SpecScore: specs}
}
