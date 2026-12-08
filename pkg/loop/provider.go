package loop

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"aiguling/pkg/config"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/gateway"
	"aiguling/pkg/market"
	"aiguling/pkg/model"
	"aiguling/pkg/news"
	"aiguling/pkg/webinfo"
)

// provider 为 LLM Agent 提供数据
type provider struct {
	cfg    config.Config
	gw     *gateway.Gateway
	news   *news.Service
	search webinfo.Searcher
	state  string
	index  float64

	mu    sync.RWMutex
	scope *eligibility.Scope
}

func (p *provider) SetEligibilityScope(s *eligibility.Scope) {
	p.mu.Lock()
	p.scope = s
	p.mu.Unlock()
}

func (p *provider) eligibility() *eligibility.Scope {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.scope
}

func (p *provider) Universe() []string {
	pool := p.cfg.EffectivePool()
	s := p.eligibility()
	if s == nil {
		return pool
	}
	out := make([]string, 0, len(pool))
	quotes := map[string]model.Stock{}
	if qs, err := p.gw.GetQuotes(pool); err == nil {
		quotes = qs
	}
	for _, code := range pool {
		name := config.DefaultNames[code]
		if q := quotes[code]; q.Name != "" {
			name = q.Name
		}
		if s.AllowsStock(code, name) {
			out = append(out, code)
		}
	}
	return out
}

func (p *provider) Quotes(codes []string) map[string]model.Stock {
	out := map[string]model.Stock{}
	qs, err := p.gw.GetQuotes(codes)
	if err != nil {
		return out
	}
	for k, v := range qs {
		name := v.Name
		if name == "" {
			name = config.DefaultNames[k]
		}
		v.Name = name
		out[k] = v
	}
	return out
}

func (p *provider) Bars(code string, limit int) []model.Bar {
	bars, err := p.gw.GetBars(code, limit)
	if err != nil {
		return nil
	}
	return bars
}

func (p *provider) News(keyword string, limit int) []model.NewsItem {
	items := p.news.Fetch()
	if keyword == "" {
		if len(items) > limit {
			return items[:limit]
		}
		return items
	}
	var out []model.NewsItem
	kw := strings.ToLower(keyword)
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.Title), kw) {
			out = append(out, it)
			if len(out) >= limit {
				break
			}
		}
	}
	if len(out) == 0 {
		if len(items) > limit {
			return items[:limit]
		}
		return items
	}
	return out
}

func (p *provider) Search(ctx context.Context, query string) ([]webinfo.Result, error) {
	if p.search == nil {
		return nil, fmt.Errorf("未配置联网检索")
	}
	return p.search.Search(ctx, query)
}

func (p *provider) SectorOf(code string) string {
	return sectorName(code)
}

func (p *provider) MarketSnapshot() map[string]any {
	out := map[string]any{}
	if p.cfg.Market.Enabled {
		state := p.state
		if state == "" {
			state = "sideways"
		}
		out["market_state"] = state
		if p.index > 0 {
			out["index"] = fmt.Sprintf("%.2f", p.index)
		}
	}
	return out
}

// sectorName 简化行业归类（按代码前缀与白名单）
func sectorName(code string) string {
	m := map[string]string{
		"sh600519": "白酒", "sz000858": "白酒", "sh601318": "保险", "sh600036": "银行",
		"sz000001": "银行", "sh601398": "银行", "sh600276": "医药", "sz000333": "家电",
		"sz000651": "家电", "sz002594": "新能源车", "sz300750": "锂电", "sh600900": "电力",
		"sh601899": "有色", "sz002415": "安防", "sh600887": "食品饮料",
	}
	if s, ok := m[code]; ok {
		return s
	}
	switch {
	case strings.HasPrefix(code, "sz30"):
		return "创业板"
	case strings.HasPrefix(code, "sh688"):
		return "科创板"
	default:
		return "综合"
	}
}

// detectMarket 更新市场状态与指数
func (p *provider) detectMarket() {
	if !p.cfg.Market.Enabled {
		return
	}
	ms, price, err := market.Detect(p.gw, p.cfg.Market.IndexCode)
	if err != nil {
		return
	}
	p.state = string(ms)
	p.index = price
}

// TopMovers 供 UI 使用：按涨跌幅排序
func (p *provider) TopMovers(n int) []model.Stock {
	qs := p.Quotes(p.Universe())
	out := make([]model.Stock, 0, len(qs))
	for _, q := range qs {
		out = append(out, q)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ChangePct > out[j].ChangePct })
	if len(out) > n {
		out = out[:n]
	}
	return out
}
