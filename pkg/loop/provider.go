package loop

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"aiguling/pkg/config"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/model"
	"aiguling/pkg/news"
	"aiguling/pkg/sector"
	"aiguling/pkg/webinfo"
)

// marketGateway 是 Loop/provider 依赖的最小行情读取面。
// 生产实现为 *gateway.Gateway；单元测试可注入可控的 quotes/bars 数据源，
// 以复现核心池与候选池宽度背离等场景。
type marketGateway interface {
	GetQuotes(codes []string) (map[string]model.Stock, error)
	GetBars(code string, count int) ([]model.Bar, error)
}

// provider 为 LLM Agent 提供数据
type provider struct {
	cfg    config.Config
	gw     marketGateway
	news   *news.Service
	search webinfo.Searcher
	state  string
	index  float64

	mu        sync.RWMutex
	scope     *eligibility.Scope
	universe  func() []string
	riskMode  string
	riskInfo  func(string) model.RiskInfo
	flowInfo  func(string) (float64, bool)
	scoreInfo func(string) (float64, float64, bool)
}

func (p *provider) SetUniverseProvider(fn func() []string) {
	p.mu.Lock()
	p.universe = fn
	p.mu.Unlock()
}

func (p *provider) SetEligibilityScope(s *eligibility.Scope) {
	p.mu.Lock()
	p.scope = s
	p.mu.Unlock()
}

// SetRiskMode 设置当前用户的风险风格，供稳定模式候选过滤使用。
func (p *provider) SetRiskMode(mode string) {
	p.mu.Lock()
	p.riskMode = config.NormalizeRiskLevel(mode)
	p.mu.Unlock()
}

// SetRiskInfoProvider 注入全市场快照的个股风险画像（可选）；缺失时不做 PE/市值过滤。
func (p *provider) SetRiskInfoProvider(fn func(string) model.RiskInfo) {
	p.mu.Lock()
	p.riskInfo = fn
	p.mu.Unlock()
}

// SetFlowProvider 注入全市场快照的个股主力资金净占比（百分比，可选）；缺失时该因子不参与评分。
func (p *provider) SetFlowProvider(fn func(string) (float64, bool)) {
	p.mu.Lock()
	p.flowInfo = fn
	p.mu.Unlock()
}

// SetScoreProvider 注入全市场快照的中线趋势评分与投机热度（可选）；缺失时对应因子不参与评分。
func (p *provider) SetScoreProvider(fn func(string) (longScore, specScore float64, ok bool)) {
	p.mu.Lock()
	p.scoreInfo = fn
	p.mu.Unlock()
}

// MarketScores 返回个股中线趋势评分、投机热度评分；无快照/无数据时 ok=false。
func (p *provider) MarketScores(code string) (float64, float64, bool) {
	p.mu.RLock()
	fn := p.scoreInfo
	p.mu.RUnlock()
	if fn == nil {
		return 0, 0, false
	}
	return fn(code)
}

// MoneyFlowRatio 返回个股主力资金净占比（%）；无快照/无数据时 ok=false。
func (p *provider) MoneyFlowRatio(code string) (float64, bool) {
	p.mu.RLock()
	fn := p.flowInfo
	p.mu.RUnlock()
	if fn == nil {
		return 0, false
	}
	return fn(code)
}

// RiskMode 返回当前风险风格，空值按平衡模式处理。
func (p *provider) RiskMode() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.riskMode == "" {
		return config.RiskModeBalanced
	}
	return p.riskMode
}

// stableBuyBlockReason 返回当前风险风格下禁止买入的原因；空字符串表示允许。
// 只约束新增买入，卖出与持仓退出不受影响。
func (p *provider) stableBuyBlockReason(code, name string) string {
	p.mu.RLock()
	mode := p.riskMode
	infoFn := p.riskInfo
	p.mu.RUnlock()
	return stableModeBlockReason(mode, code, name, infoFn)
}

func (p *provider) eligibility() *eligibility.Scope {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.scope
}

func (p *provider) Universe() []string {
	p.mu.RLock()
	dynamic := p.universe
	riskMode := p.riskMode
	riskInfo := p.riskInfo
	p.mu.RUnlock()
	pool := p.cfg.EffectivePool()
	if dynamic != nil {
		// 动态机会池来自全市场扫描；扫描失败时回退到管理员核心池。
		if codes := dynamic(); len(codes) > 0 {
			pool = codes
		}
	}
	s := p.eligibility()
	stable := config.RiskProfileFor(riskMode).StableFilter
	if s == nil && !stable {
		return pool
	}
	out := make([]string, 0, len(pool))
	quotes := map[string]model.Stock{}
	// 生产环境 riskInfo 已带全市场快照名称，无需为整池再拉一次实时报价；
	// 仅在没有 riskInfo 的测试/降级环境用报价补名称。
	if s != nil && riskInfo == nil && p.gw != nil {
		if qs, err := p.gw.GetQuotes(pool); err == nil {
			quotes = qs
		}
	}
	for _, code := range pool {
		name := config.DefaultNames[code]
		if q := quotes[code]; q.Name != "" {
			name = q.Name
		}
		if riskInfo != nil {
			if info := riskInfo(code); info.OK && info.Name != "" {
				name = info.Name
			}
		}
		if s != nil && !s.AllowsStock(code, name) {
			continue
		}
		if stableModeBlockReason(riskMode, code, name, riskInfo) != "" {
			continue
		}
		out = append(out, code)
	}
	return out
}

// stableModeBlockReason 是稳重模式新增买入的过滤规则：
// 排除 ST/*ST 风险警示股、创业板/科创板/北交所，以及（快照可用时）亏损/高估值/小市值标的。
// 资格、T+1、涨跌停、资金与授信等硬规则仍由现有闸门独立校验，本函数只进一步收紧。
func stableModeBlockReason(mode, code, name string, infoFn func(string) model.RiskInfo) string {
	profile := config.RiskProfileFor(mode)
	if !profile.StableFilter {
		return ""
	}
	if isSTName(name) {
		return "稳重模式排除 ST/*ST 风险警示股"
	}
	if isHighRiskBoard(code) {
		return "稳重模式仅交易主板与低风险品种，排除创业板/科创板/北交所"
	}
	if infoFn != nil {
		info := infoFn(code)
		if info.OK {
			if isSTName(info.Name) {
				return "稳重模式排除 ST/*ST 风险警示股"
			}
			if info.PE < 0 || (info.PE > 0 && info.PE > profile.MaxPE) {
				return fmt.Sprintf("稳重模式排除高估值/亏损标的（PE=%.1f，上限 %.0f）", info.PE, profile.MaxPE)
			}
			if profile.MinTotalCap > 0 && info.TotalCap > 0 && info.TotalCap < profile.MinTotalCap {
				return fmt.Sprintf("稳重模式排除小市值标的（总市值 %.1f 亿，下限 %.0f 亿）", info.TotalCap/1e8, profile.MinTotalCap/1e8)
			}
		}
	}
	return ""
}

func isSTName(name string) bool {
	return strings.Contains(strings.ToUpper(strings.TrimSpace(name)), "ST")
}

func isHighRiskBoard(code string) bool {
	c := strings.ToLower(strings.TrimSpace(code))
	if strings.HasPrefix(c, "bj") {
		return true
	}
	b := c
	if len(b) == 8 && (strings.HasPrefix(b, "sh") || strings.HasPrefix(b, "sz")) {
		b = b[2:]
	}
	if len(b) != 6 {
		return false
	}
	if b[0] == '4' || b[0] == '8' || strings.HasPrefix(b, "920") {
		return true
	}
	return strings.HasPrefix(b, "300") || strings.HasPrefix(b, "301") ||
		strings.HasPrefix(b, "688") || strings.HasPrefix(b, "689")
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
	items = p.filterNews(items)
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

// filterNews 把关联股票全部超出当前账号交易资格的资讯从 AI 上下文中移除。
func (p *provider) filterNews(items []model.NewsItem) []model.NewsItem {
	scope := p.eligibility()
	if scope == nil {
		return items
	}
	out := make([]model.NewsItem, 0, len(items))
	for _, it := range items {
		if len(it.RelatedStocks) == 0 {
			out = append(out, it)
			continue
		}
		kept := make([]model.NewsStock, 0, len(it.RelatedStocks))
		for _, s := range it.RelatedStocks {
			if scope.AllowsStock(s.Code, s.Name) {
				kept = append(kept, s)
			}
		}
		if len(kept) == 0 {
			continue
		}
		it.RelatedStocks = kept
		out = append(out, it)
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

// sectorName 简化行业归类，委托 pkg/sector 统一实现。
func sectorName(code string) string {
	return sector.Name(code)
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
