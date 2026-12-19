package marketboard

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/eligibility"
	"aiguling/pkg/store"
)

const (
	snapshotTTL        = 180 * time.Second
	snapshotMaxStale   = 10 * time.Minute
	rankTTL            = 15 * time.Second
	hotTTL             = 30 * time.Second
	sectorTTL          = 30 * time.Second
	indexTTL           = 14 * time.Second
	snapshotFetchLimit = 45 * time.Second
	expectedUniverse   = 5935
	hotRankMax         = 400
)

type rankCache struct {
	at    time.Time
	rows  []Stock
	total int
	stale bool
	err   string
}

type sectorCache struct {
	at    time.Time
	rows  []Sector
	stale bool
	err   string
}

type indexCache struct {
	at    time.Time
	rows  []IndexQuote
	stale bool
	err   string
}

type sectorMemberCache struct {
	at    time.Time
	codes []string
	err   string
}

// Service 维护全市场快照、榜单、板块和指数缓存。
type Service struct {
	src Source
	db  *store.DB

	mu   sync.RWMutex
	snap *Snapshot

	snapMu  sync.Mutex
	indexMu sync.Mutex
	index   indexCache

	rankMu sync.Mutex
	ranks  map[string]rankCache

	sectorMu sync.Mutex
	sectors  map[string]sectorCache

	memberMu sync.Mutex
	members  map[string]sectorMemberCache

	flowMu     sync.Mutex
	stockFlows map[string]fundFlowCache
	marketFlow fundFlowCache

	// 新浪逐票四档汇总的兜底缓存；东财指数口径也不可用时使用。
	sinaMarketMu sync.Mutex
	sinaMarket   fundFlowCache
	sinaFlowMap  map[string]*FundFlow
}

// fundFlowCache 是资金流的短时缓存；f 为 nil 且 err 为真表示最近一次抓取失败。
type fundFlowCache struct {
	at     time.Time
	f      *FundFlow
	err    bool
	source string
}

const (
	stockFlowTTL     = 60 * time.Second
	stockFlowMissTTL = 30 * time.Second
	marketFlowTTL    = 60 * time.Second
)

// 个股资金流来源标识，与 /api/moneyflow 的 source 字段保持一致。
const (
	FlowSourceSnapshot  = "snapshot"
	FlowSourceStockFlow = "stock-flow"
	FlowSourceSinaFlow  = "sina-flow"
)

func NewService(db *store.DB) *Service {
	return NewServiceWithSource(db, NewClient())
}

func NewServiceWithSource(db *store.DB, src Source) *Service {
	return &Service{
		src: src, db: db,
		ranks:      map[string]rankCache{},
		sectors:    map[string]sectorCache{},
		members:    map[string]sectorMemberCache{},
		stockFlows: map[string]fundFlowCache{},
	}
}

// SourceName 返回数据源标识；实现 SourceName 的客户端会报告主/备切换结果。
func (s *Service) SourceName() string {
	if n, ok := s.src.(interface{ SourceName() string }); ok {
		if v := n.SourceName(); v != "" {
			return v
		}
	}
	return SourceID
}

func (s *Service) sourceName() string { return s.SourceName() }

// sectorMemberCodes 拉取并缓存板块成分代码；新浪行业/概念节点分页可达数百只。
func (s *Service) sectorMemberCodes(ctx context.Context, code string) ([]string, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, fmt.Errorf("板块代码为空")
	}
	s.memberMu.Lock()
	if c, ok := s.members[code]; ok && time.Since(c.at) < 10*time.Minute {
		s.memberMu.Unlock()
		if c.err != "" {
			return nil, fmt.Errorf("%s", c.err)
		}
		return c.codes, nil
	}
	s.memberMu.Unlock()

	ms, ok := s.src.(interface {
		SectorMembers(context.Context, string) ([]string, error)
	})
	if !ok {
		return nil, fmt.Errorf("当前数据源不支持板块成分")
	}
	codes, err := ms.SectorMembers(ctx, code)
	c := sectorMemberCache{at: time.Now(), codes: codes}
	if err != nil {
		c.err = err.Error()
	}
	s.memberMu.Lock()
	s.members[code] = c
	s.memberMu.Unlock()
	if err != nil {
		return nil, err
	}
	return codes, nil
}

// Start 后台预热并每 3 分钟刷新全市场快照。
func (s *Service) Start(ctx context.Context) {
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(8 * time.Second):
		}
		warm := func() {
			snap, err := s.Snapshot(ctx)
			if err != nil || snap == nil || snap.FlowCoverage > 0 || snap.Source == SourceID {
				return
			}
			// 东财不可用已回退新浪时，预热逐票四档汇总，避免首页首屏等待。
			_, _ = s.SinaMarketFlow(ctx, snap.Stocks)
		}
		warm()
		ticker := time.NewTicker(snapshotTTL)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				warm()
			}
		}
	}()
}

// Snapshot 返回最新快照；过期时 single-flight 刷新。
func (s *Service) Snapshot(ctx context.Context) (*Snapshot, error) {
	s.mu.RLock()
	cur := s.snap
	s.mu.RUnlock()
	if cur != nil && time.Since(cur.AsOf) < snapshotTTL {
		return cur, nil
	}

	s.snapMu.Lock()
	defer s.snapMu.Unlock()
	s.mu.RLock()
	cur = s.snap
	s.mu.RUnlock()
	if cur != nil && time.Since(cur.AsOf) < snapshotTTL {
		return cur, nil
	}

	next, err := s.fetchSnapshot(ctx)
	if err != nil {
		if cur != nil && time.Since(cur.AsOf) < snapshotMaxStale {
			cp := *cur
			cp.Stale = true
			cp.Error = err.Error()
			return &cp, nil
		}
		return nil, err
	}
	next.Stale = false
	s.mu.Lock()
	s.snap = next
	s.mu.Unlock()
	return next, nil
}

// CachedSnapshot 返回内存中的现有快照，不触发抓取；供运营总览等旁路展示复用。
func (s *Service) CachedSnapshot() *Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snap
}

// StockFlow 返回个股分档资金流：快照自带优先，缺失时按代码单独抓取并短时缓存。
// amount 用于把净额换算成占成交额比；失败返回 nil，调用方按“无数据”展示。
func (s *Service) StockFlow(ctx context.Context, code string, amount float64, cached *FundFlow) *FundFlow {
	f, _ := s.StockFlowWithSource(ctx, code, amount, cached)
	return f
}

// StockFlowWithSource 与 StockFlow 行为一致，并返回本次数据来源：
// snapshot（调用方传入的快照逐票资金流）、stock-flow（主源单票接口）或
// sina-flow（主源失败后由 BulkStockFlow 新浪逐票四档兜底）。
// 成功与失败均沿用 stockFlows 的短时缓存；缓存命中时返回首次成功抓取的来源。
func (s *Service) StockFlowWithSource(ctx context.Context, code string, amount float64, cached *FundFlow) (*FundFlow, string) {
	if cached != nil {
		return cached, FlowSourceSnapshot
	}
	codeKey := strings.ToLower(strings.TrimSpace(code))
	now := time.Now()
	s.flowMu.Lock()
	if c, hit := s.stockFlows[codeKey]; hit {
		if c.f != nil && now.Sub(c.at) < stockFlowTTL {
			source := c.source
			if source == "" {
				source = FlowSourceStockFlow
			}
			s.flowMu.Unlock()
			return withFlowAmount(c.f, amount, ""), source
		}
		if c.f == nil && c.err && now.Sub(c.at) < stockFlowMissTTL {
			s.flowMu.Unlock()
			return nil, ""
		}
	}
	s.flowMu.Unlock()

	var f *FundFlow
	var err error
	source := ""
	if src, ok := s.src.(interface {
		StockFlow(context.Context, string) (*FundFlow, error)
	}); ok {
		reqCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
		f, err = src.StockFlow(reqCtx, code)
		cancel()
		if err == nil && f != nil {
			source = FlowSourceStockFlow
		}
	}
	if err != nil || f == nil {
		// 东财单票资金流不可用时，回退新浪逐票四档（与全市场兜底同一数据源）。
		if bulk, ok := s.src.(interface {
			BulkStockFlow(context.Context, []string) (map[string]*FundFlow, error)
		}); ok {
			bulkCtx, bulkCancel := context.WithTimeout(ctx, 7*time.Second)
			flows, bulkErr := bulk.BulkStockFlow(bulkCtx, []string{codeKey})
			bulkCancel()
			if bulkErr == nil {
				if sf := flows[codeKey]; sf != nil {
					f, err = sf, nil
					source = FlowSourceSinaFlow
				}
			}
		}
	}
	entry := fundFlowCache{at: now, source: source}
	if err == nil && f != nil {
		entry.f = f
	} else {
		entry.err = true
		entry.source = ""
	}
	s.flowMu.Lock()
	if len(s.stockFlows) > 4000 {
		s.stockFlows = map[string]fundFlowCache{}
	}
	s.stockFlows[codeKey] = entry
	s.flowMu.Unlock()
	if entry.f == nil {
		return nil, ""
	}
	return withFlowAmount(entry.f, amount, ""), entry.source
}

// MarketFlow 返回沪深大盘分档资金流（指数口径），用于列表接口不可用时的全市场概览兜底。
func (s *Service) MarketFlow(ctx context.Context, amount float64) *FundFlow {
	src, ok := s.src.(interface {
		MarketFlow(context.Context) (*FundFlow, error)
	})
	if !ok {
		return nil
	}
	now := time.Now()
	s.flowMu.Lock()
	if now.Sub(s.marketFlow.at) < marketFlowTTL {
		cached := s.marketFlow
		s.flowMu.Unlock()
		if cached.f == nil {
			return nil
		}
		return withFlowAmount(cached.f, amount, cached.f.Scope)
	}
	s.flowMu.Unlock()

	reqCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	f, err := src.MarketFlow(reqCtx)
	entry := fundFlowCache{at: now}
	if err == nil && f != nil {
		entry.f = f
	} else {
		entry.err = true
	}
	s.flowMu.Lock()
	s.marketFlow = entry
	s.flowMu.Unlock()
	if entry.f == nil {
		return nil
	}
	return withFlowAmount(entry.f, amount, entry.f.Scope)
}

// SinaMarketFlow 用新浪个股四档资金流批量汇总全市场，作为快照逐票汇总与东财指数口径
// 都不可用时的最后兜底；同时返回逐票映射（评估榜单用，调用方只读）。按 180 秒缓存，
// 避免多用户或页面轮询重复触发批量抓取。
func (s *Service) SinaMarketFlow(ctx context.Context, stocks []Stock) (*FundFlow, map[string]*FundFlow) {
	provider, ok := s.src.(interface {
		BulkStockFlow(context.Context, []string) (map[string]*FundFlow, error)
	})
	if !ok {
		return nil, nil
	}
	s.sinaMarketMu.Lock()
	defer s.sinaMarketMu.Unlock()
	if !s.sinaMarket.at.IsZero() {
		age := time.Since(s.sinaMarket.at)
		if s.sinaMarket.f != nil && age < snapshotTTL {
			cp := *s.sinaMarket.f
			return &cp, copyFlowMap(s.sinaFlowMap)
		}
		if s.sinaMarket.f == nil && age < stockFlowMissTTL {
			return nil, nil
		}
	}
	codes := make([]string, 0, len(stocks))
	for i := range stocks {
		if stocks[i].Code != "" {
			codes = append(codes, stocks[i].Code)
		}
	}
	if len(codes) == 0 {
		return nil, nil
	}
	fetchCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	flows, err := provider.BulkStockFlow(fetchCtx, codes)
	entry := fundFlowCache{at: time.Now()}
	if err == nil && len(flows) > 0 {
		agg := &FundFlow{}
		covered := 0
		amount := 0.0
		for i := range stocks {
			f := flows[strings.ToLower(stocks[i].Code)]
			if f == nil {
				continue
			}
			agg.Main += f.Main
			agg.Super += f.Super
			agg.Big += f.Big
			agg.Mid += f.Mid
			agg.Small += f.Small
			amount += stocks[i].Amount
			covered++
		}
		if covered > 0 {
			agg.Amount = amount
			agg.Coverage = covered
			agg.Scope = fmt.Sprintf("新浪逐票四档 · 覆盖 %d / %d 只", covered, len(stocks))
			agg.SetRatios()
			entry.f = agg
		}
	}
	if entry.f == nil {
		entry.err = true
	}
	s.sinaMarket = entry
	s.sinaFlowMap = flows
	if entry.f == nil {
		return nil, nil
	}
	cp := *entry.f
	return &cp, copyFlowMap(flows)
}

func copyFlowMap(in map[string]*FundFlow) map[string]*FundFlow {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]*FundFlow, len(in))
	for k, v := range in {
		if v == nil {
			continue
		}
		cp := *v
		out[k] = &cp
	}
	return out
}

// withFlowAmount 复制一份资金流并写入展示用成交额与口径，避免污染缓存。
func withFlowAmount(f *FundFlow, amount float64, scope string) *FundFlow {
	if f == nil {
		return nil
	}
	cp := *f
	cp.Scope = scope
	cp.Amount = amount
	cp.SetRatios()
	return &cp
}

// Refresh 强制刷新全市场快照，忽略 TTL，供管理端“立即重试”使用。
func (s *Service) Refresh(ctx context.Context) (*Snapshot, error) {
	s.snapMu.Lock()
	defer s.snapMu.Unlock()
	next, err := s.fetchSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	next.Stale = false
	s.mu.Lock()
	s.snap = next
	s.mu.Unlock()
	return next, nil
}

func (s *Service) fetchSnapshot(ctx context.Context) (snap *Snapshot, err error) {
	started := time.Now()
	source := SourceID
	primary := SourceID
	universe, expected := 0, 0
	usedFallback := false
	defer func() {
		if s.db == nil {
			return
		}
		latency := int(time.Since(started).Milliseconds())
		completeness := 0.0
		if expected > 0 && universe > 0 {
			completeness = float64(universe) / float64(expected) * 100
			if completeness > 100 {
				completeness = 100
			}
		}
		actual := source
		fallback := usedFallback
		if snap != nil {
			actual = snap.Source
			// 客户端内部分页回退到新浪时，Source 会直接报告 sina-market。
			fallback = fallback || actual != SourceID
			source = actual
		}
		health := "ok"
		errMsg := ""
		if err != nil {
			health = "error"
			errMsg = err.Error()
			source = SourceID
			fallback = false
		} else if fallback || completeness < 98 {
			health = "degraded"
		}
		sid := ""
		if snap != nil {
			sid = snapshotID(snap)
		}
		s.db.RecordMarketSourceEvent(store.MarketSourceEvent{
			ObservedAt: started.Format("2006-01-02 15:04:05"), SnapshotID: sid,
			Session: s.sessionAt(time.Now()), Source: source, PrimarySource: primary,
			Fallback: fallback, OK: err == nil, Universe: universe, Expected: expected,
			Completeness: completeness, LatencyMS: latency, Error: errMsg, Health: health,
		})
		if err != nil {
			s.db.AddAlert("danger", "market", "全市场快照抓取失败",
				fmt.Sprintf("source=%s latency=%dms error=%s", source, latency, errMsg))
		} else if fallback {
			s.db.AddAlert("warn", "market", "全市场快照切备源",
				fmt.Sprintf("source=%s universe=%d/%d completeness=%.1f%% latency=%dms",
					source, universe, expected, completeness, latency))
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, snapshotFetchLimit)
	defer cancel()
	first, err := s.src.List(ctx, universeFS, "f12", 0, 1, 100)
	if err != nil {
		return nil, fmt.Errorf("全市场首页失败: %w", err)
	}
	if first.Total <= 0 {
		return nil, fmt.Errorf("全市场总量为空")
	}
	expected = first.Total
	universe = len(first.Rows)
	pages := (first.Total + 99) / 100
	if pages < 1 {
		pages = 1
	}
	results := make([][]Stock, pages)
	results[0] = first.Rows
	workers := 2
	if pages < workers {
		workers = pages
	}
	jobs := make(chan int)
	var errMu sync.Mutex
	var errs []error
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for page := range jobs {
				var pageRows []Stock
				var err error
				for try := 0; try < 2; try++ {
					var got Page
					got, err = s.src.List(ctx, universeFS, "f12", 0, page+1, 100)
					if err == nil {
						pageRows = got.Rows
						break
					}
				}
				if err != nil {
					errMu.Lock()
					errs = append(errs, fmt.Errorf("第%d页: %w", page+1, err))
					errMu.Unlock()
					continue
				}
				results[page] = pageRows
			}
		}()
	}
	for i := 1; i < pages; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	if len(errs) > 0 {
		return nil, errs[0]
	}

	seen := map[string]bool{}
	stocks := make([]Stock, 0, first.Total)
	for _, pageRows := range results {
		for _, st := range pageRows {
			if st.Code == "" || seen[st.Code] {
				continue
			}
			seen[st.Code] = true
			stocks = append(stocks, st)
		}
	}
	// ETF/LOF 与可转债补充池：best-effort 合并，失败不影响股票主池。
	if extra, ok := s.src.(interface {
		ExtraUniverse(context.Context) ([]Stock, error)
	}); ok {
		if rows, eerr := extra.ExtraUniverse(ctx); eerr == nil {
			for _, st := range rows {
				if st.Code == "" || seen[st.Code] {
					continue
				}
				seen[st.Code] = true
				stocks = append(stocks, st)
			}
		}
	}
	usedFallback = false
	bseOK := false
	if len(stocks) < first.Total*98/100 {
		if full, ok := s.src.(interface {
			FullSinaUniverse(context.Context) ([]Stock, error)
		}); ok {
			if alt, aerr := full.FullSinaUniverse(ctx); aerr == nil && len(alt) > len(stocks) {
				stocks = alt
				usedFallback = true
				bseOK = len(alt) >= 5900
				seen = map[string]bool{}
				for _, st := range stocks {
					seen[st.Code] = true
				}
			}
		}
	}
	if !bseOK && len(stocks) < 5900 {
		if bseSrc, ok := s.src.(interface {
			BSE(context.Context) ([]Stock, error)
		}); ok {
			if extra, berr := bseSrc.BSE(ctx); berr == nil {
				for _, st := range extra {
					if st.Code == "" || seen[st.Code] {
						continue
					}
					seen[st.Code] = true
					stocks = append(stocks, st)
				}
				bseOK = true
			}
		}
	}
	minRatio := 98
	// 东财分页混源时用干净的新浪全量重建；北交所仍缺失时按 degraded 快照交付。
	if usedFallback {
		minRatio = 92
	}
	if len(stocks) < first.Total*minRatio/100 {
		return nil, fmt.Errorf("全市场快照不完整：%d/%d", len(stocks), first.Total)
	}
	stocks = PrepareStocks(stocks)

	breadth := computeBreadth(stocks)
	amount := 0.0
	for _, st := range stocks {
		amount += st.Amount
	}
	flow, flowCoverage := sumFlow(stocks)
	byCode := make(map[string]*Stock, len(stocks))
	for i := range stocks {
		byCode[stocks[i].Code] = &stocks[i]
	}
	universe = len(stocks)
	return &Snapshot{
		Stocks: stocks, ByCode: byCode, AsOf: time.Now(), Source: snapshotSource(s.sourceName(), usedFallback),
		Universe:  len(stocks),
		Expected:  first.Total,
		LatencyMS: int(time.Since(started).Milliseconds()),
		Breadth:   breadth,
		Liquidity: Liquidity{Amount: amount},
		Flow:      flow, FlowCoverage: flowCoverage,
	}, nil
}

// sumFlow 汇总分档资金流：只统计真正带分档数据的个股，占比按这些个股的成交额重算。
// 返回覆盖率（参与汇总的个股数），0 表示本次快照整体不支持资金流。
func sumFlow(stocks []Stock) (FundFlow, int) {
	f := FundFlow{}
	for i := range stocks {
		st := &stocks[i]
		if st.Flow == nil {
			continue
		}
		f.Main += st.Flow.Main
		f.Super += st.Flow.Super
		f.Big += st.Flow.Big
		f.Mid += st.Flow.Mid
		f.Small += st.Flow.Small
		f.Amount += st.Amount
		f.Coverage++
	}
	if f.Coverage == 0 {
		return FundFlow{}, 0
	}
	f.SetRatios()
	return f, f.Coverage
}

// snapshotSource 区分主源与整包备源，避免页面把新浪兜底标成东方财富。
func snapshotSource(primary string, usedFallback bool) string {
	if usedFallback {
		return "sina-market"
	}
	if primary == "" {
		return SourceID
	}
	return primary
}

func computeBreadth(stocks []Stock) Breadth {
	b := Breadth{}
	pcts := make([]float64, 0, len(stocks))
	for _, st := range stocks {
		if st.IsHalt || st.Price <= 0 {
			continue
		}
		switch {
		case st.Pct > 0.0001:
			b.Up++
		case st.Pct < -0.0001:
			b.Down++
		default:
			b.Flat++
		}
		if st.LimitUp {
			b.LimitUp++
		}
		if st.LimitDown {
			b.LimitDown++
		}
		if st.Broken {
			b.Broken++
		}
		pcts = append(pcts, st.Pct)
	}
	if b.Down > 0 {
		b.Ratio = float64(b.Up) / float64(b.Down)
	} else {
		b.Ratio = float64(b.Up)
	}
	if b.LimitUp+b.Broken > 0 {
		b.SealRate = float64(b.LimitUp) / float64(b.LimitUp+b.Broken) * 100
	}
	if len(pcts) > 0 {
		sort.Float64s(pcts)
		if len(pcts)%2 == 1 {
			b.MedianPct = pcts[len(pcts)/2]
		} else {
			b.MedianPct = (pcts[len(pcts)/2-1] + pcts[len(pcts)/2]) / 2
		}
	}
	return b
}

func sumAmount(stocks []Stock) float64 {
	total := 0.0
	for _, st := range stocks {
		total += st.Amount
	}
	return total
}

func filterIndexes(in []IndexQuote, scope *eligibility.Scope) []IndexQuote {
	out := make([]IndexQuote, 0, len(in))
	for _, idx := range in {
		board := eligibility.IndexBoard(idx.Name, idx.Code)
		if board == eligibility.BoardUnknown || scope.AllowsBoard(board) {
			out = append(out, idx)
		}
	}
	return out
}
func (s *Service) Indexes(ctx context.Context, scopes ...*eligibility.Scope) ([]IndexQuote, bool, error) {
	s.indexMu.Lock()
	defer s.indexMu.Unlock()
	if len(s.index.rows) > 0 && time.Since(s.index.at) < indexTTL {
		rows := s.index.rows
		if len(scopes) > 0 && scopes[0] != nil {
			rows = filterIndexes(rows, scopes[0])
		}
		return rows, s.index.stale, nil
	}
	rows, err := s.src.Indexes(ctx)
	if err != nil {
		if len(s.index.rows) > 0 && time.Since(s.index.at) < snapshotMaxStale {
			s.index.stale = true
			s.index.err = err.Error()
			rows = s.index.rows
			if len(scopes) > 0 && scopes[0] != nil {
				rows = filterIndexes(rows, scopes[0])
			}
			return rows, true, nil
		}
		return nil, true, err
	}
	s.index = indexCache{at: time.Now(), rows: rows, stale: false}
	if len(scopes) > 0 && scopes[0] != nil {
		rows = filterIndexes(rows, scopes[0])
	}
	return rows, false, nil
}

// Status 返回当前缓存快照的源、覆盖与健康状态，管理端总览使用。
func (s *Service) Status() MarketStatus {
	s.mu.RLock()
	snap := s.snap
	s.mu.RUnlock()
	if snap == nil {
		return MarketStatus{Expected: expectedUniverse, Health: "unknown", Session: s.sessionAt(time.Now()), RulesVersion: RulesVersion}
	}
	health := "ok"
	if snap.Stale || snap.Source != SourceID {
		health = "degraded"
	}
	expected := snap.Expected
	if expected <= 0 {
		expected = expectedUniverse
	}
	completeness := 0.0
	if expected > 0 {
		completeness = float64(snap.Universe) / float64(expected) * 100
	}
	if completeness > 100 {
		completeness = 100
	}
	if completeness < 98 {
		health = "degraded"
	}
	now := time.Now()
	return MarketStatus{
		Source: snap.Source, SnapshotID: snapshotID(snap), Universe: snap.Universe, Expected: expected,
		Completeness: math.Round(completeness*10) / 10,
		AsOf:         snap.AsOf.Format("2006-01-02 15:04:05"),
		Session:      s.sessionAt(now), FreshnessSec: freshnessSeconds(snap.AsOf, now),
		LatencyMS: snap.LatencyMS, RulesVersion: RulesVersion,
		Stale: snap.Stale, Health: health,
	}
}

// Overview 汇总总纲数据，并落一条当日市场统计。
// scope 为可选用户资格；传入时只统计该用户可见/可交易范围，全局 market_daily 仍用全量口径。
func (s *Service) Overview(ctx context.Context, scopes ...*eligibility.Scope) (Overview, error) {
	snap, err := s.Snapshot(ctx)
	if err != nil {
		return Overview{}, err
	}
	var scope *eligibility.Scope
	if len(scopes) > 0 {
		scope = scopes[0]
	}
	indexes, indexStale, indexErr := s.Indexes(ctx)
	if indexErr != nil {
		indexStale = true
	}
	if scope != nil {
		indexes = filterIndexes(indexes, scope)
	}
	prev := 0.0
	if scope == nil && s.db != nil {
		if d, ok := s.db.PreviousMarketDaily(); ok {
			prev = d.Amount
		}
	}
	liq := snap.Liquidity
	breadth := snap.Breadth
	universe := snap.Universe
	flow := snap.Flow
	flowCoverage := snap.FlowCoverage
	if scope != nil {
		filtered := scopeStocks(snap.Stocks, scope)
		breadth = computeBreadth(filtered)
		liq = Liquidity{Amount: sumAmount(filtered)}
		universe = len(filtered)
		// 资金流始终按全市场口径展示，不跟随板块资格收窄，避免“全市场”标题与数据不符。
	}
	liq.PrevAmount = prev
	if prev > 0 {
		liq.Ratio = (liq.Amount/prev - 1) * 100
	}
	temp := computeTemperature(breadth, indexes, liq)
	expected := snap.Expected
	if scope != nil {
		expected = universe
		if expected <= 0 {
			expected = 1
		}
	}
	if expected <= 0 {
		expected = expectedUniverse
	}
	completeness := 0.0
	if expected > 0 {
		completeness = float64(universe) / float64(expected) * 100
	}
	if completeness > 100 {
		completeness = 100
	}
	now := time.Now()
	o := Overview{
		AsOf: snap.AsOf.Format("2006-01-02 15:04:05"), SnapshotID: snapshotID(snap), Source: snap.Source,
		SourceHealth: "ok", LatencyMS: snap.LatencyMS,
		Session: s.sessionAt(now), FreshnessSec: freshnessSeconds(snap.AsOf, now), RulesVersion: RulesVersion,
		Universe: universe, Expected: expected,
		Completeness: math.Round(completeness*10) / 10,
		Cached:       time.Since(snap.AsOf) < snapshotTTL,
		Stale:        snap.Stale || indexStale,
		Indexes:      indexes, Breadth: breadth, Liquidity: liq, Temperature: temp,
	}
	if flowCoverage > 0 {
		cp := flow
		cp.Coverage = flowCoverage
		o.Flow = &cp
	} else if snap.Source != SourceID {
		// 东财全市场已回退新浪时，东财资金流接口通常同样不可达；直接用新浪逐票四档汇总。
		o.Flow, _ = s.SinaMarketFlow(ctx, snap.Stocks)
	} else if mf := s.MarketFlow(ctx, snap.Liquidity.Amount); mf != nil {
		// 逐票口径不可用时退回沪深大盘指数口径，仍标注来源避免被误解为全市场逐票汇总。
		o.Flow = mf
	} else {
		o.Flow, _ = s.SinaMarketFlow(ctx, snap.Stocks)
	}
	if o.Stale || snap.Source != SourceID || o.Completeness < 98 {
		o.SourceHealth = "degraded"
	}
	if scope == nil && s.db != nil && snap.Universe > 0 && snap.Liquidity.Amount > 0 && marketDay(time.Now()) {
		_ = s.db.SaveMarketDaily(store.MarketDailyStat{
			Date: time.Now().Format("2006-01-02"), Up: snap.Breadth.Up, Down: snap.Breadth.Down,
			Flat: snap.Breadth.Flat, LimitUp: snap.Breadth.LimitUp, LimitDown: snap.Breadth.LimitDown,
			Broken: snap.Breadth.Broken, Amount: snap.Liquidity.Amount, Temperature: temp.Score,
		})
	}
	return o, nil
}

func freshnessSeconds(asOf, now time.Time) int {
	if asOf.IsZero() {
		return -1
	}
	d := int(now.Sub(asOf).Seconds())
	if d < 0 {
		return 0
	}
	return d
}

func snapshotID(snap *Snapshot) string {
	if snap == nil {
		return ""
	}
	src := strings.ReplaceAll(snap.Source, "-market", "")
	return fmt.Sprintf("%s-%s-%d", src, snap.AsOf.Format("20060102-150405"), snap.Universe)
}

// sessionAt 返回 A 股交易时段状态；有交易日历时优先用它判断节假日。
func (s *Service) sessionAt(t time.Time) string {
	loc := time.FixedZone("CST", 8*3600)
	t = t.In(loc)
	if s.db != nil && !s.db.IsTradingDay(t.Format("2006-01-02")) {
		return "non_trading_day"
	}
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		return "non_trading_day"
	}
	minutes := t.Hour()*60 + t.Minute()
	switch {
	case minutes < 9*60+15:
		return "preopen"
	case minutes < 9*60+25:
		return "call_auction"
	case minutes < 9*60+30:
		return "preopen"
	case minutes < 11*60+30:
		return "morning"
	case minutes < 13*60:
		return "lunch"
	case minutes < 15*60:
		return "afternoon"
	default:
		return "closed"
	}
}

// Leaders 从同一快照派生领涨、领跌与成交额榜，避免驾驶舱多次抓取外部榜单。
func (s *Service) Leaders(ctx context.Context, n int, scopes ...*eligibility.Scope) (map[string][]Stock, error) {
	snap, err := s.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	var scope *eligibility.Scope
	if len(scopes) > 0 {
		scope = scopes[0]
	}
	if n <= 0 {
		n = 5
	}
	base := make([]Stock, 0, len(snap.Stocks))
	for _, st := range snap.Stocks {
		if st.IsHalt || st.Price <= 0 || st.IsNew {
			continue
		}
		if scope != nil && !scope.AllowsStock(st.Code, st.Name) {
			continue
		}
		base = append(base, st)
	}
	gainers := make([]Stock, len(base))
	copy(gainers, base)
	sort.Slice(gainers, func(i, j int) bool { return gainers[i].Pct > gainers[j].Pct })
	losers := make([]Stock, len(base))
	copy(losers, base)
	sort.Slice(losers, func(i, j int) bool { return losers[i].Pct < losers[j].Pct })
	amount := make([]Stock, len(base))
	copy(amount, base)
	sort.Slice(amount, func(i, j int) bool { return amount[i].Amount > amount[j].Amount })
	if len(gainers) > n {
		gainers = gainers[:n]
	}
	if len(losers) > n {
		losers = losers[:n]
	}
	if len(amount) > n {
		amount = amount[:n]
	}
	return map[string][]Stock{"gainers": gainers, "losers": losers, "amount": amount}, nil
}

func marketDay(t time.Time) bool {
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		return false
	}
	if t.Hour() < 8 || t.Hour() > 16 {
		return false
	}
	return true
}

func computeTemperature(b Breadth, indexes []IndexQuote, liq Liquidity) Temperature {
	ratio := 0.5
	if b.Up+b.Down > 0 {
		ratio = float64(b.Up) / float64(b.Up+b.Down)
	}
	score := ratio * 35
	limit := float64(b.LimitUp) / 80
	if limit > 1 {
		limit = 1
	}
	score += limit * 25
	avgIndex := 0.0
	if len(indexes) > 0 {
		for _, q := range indexes {
			avgIndex += q.Pct
		}
		avgIndex /= float64(len(indexes))
	}
	idx := (avgIndex + 4) / 8
	if idx < 0 {
		idx = 0
	}
	if idx > 1 {
		idx = 1
	}
	score += idx * 20
	if liq.PrevAmount > 0 {
		r := liq.Amount / liq.PrevAmount
		if r < 0.5 {
			r = 0.5
		}
		if r > 1.5 {
			r = 1.5
		}
		score += (r - 0.5) * 20
	} else {
		score += 10
	}
	scoreInt := int(score + 0.5)
	if scoreInt < 0 {
		scoreInt = 0
	}
	if scoreInt > 100 {
		scoreInt = 100
	}
	label := "分化"
	switch {
	case scoreInt >= 80:
		label = "强势普涨"
	case scoreInt >= 60:
		label = "偏强"
	case scoreInt >= 40:
		label = "分化"
	case scoreInt >= 20:
		label = "偏弱"
	default:
		label = "普跌/风险释放"
	}
	return Temperature{Score: scoreInt, Label: label}
}

func (s *Service) rankRows(ctx context.Context, tab string, scope *eligibility.Scope, need int) ([]Stock, time.Time, bool, error) {
	tab = normalizeTab(tab)
	ttl := rankTTL
	if tab == "hot" {
		ttl = hotTTL
	}
	if need <= 0 {
		need = 100
	}
	cacheKey := tab
	if scope != nil {
		cacheKey = tab + "|" + scope.Version + "|" + strconv.Itoa(need)
	}
	s.rankMu.Lock()
	defer s.rankMu.Unlock()
	if c, ok := s.ranks[cacheKey]; ok && time.Since(c.at) < ttl {
		return c.rows, c.at, c.stale, nil
	}
	var rows []Stock
	var err error
	if tab == "hot" {
		if scope != nil {
			// 热点榜先取全市场快照再按资格过滤，避免“先取 TOP100 再删行”导致不足。
			var snap *Snapshot
			snap, err = s.Snapshot(ctx)
			if err == nil {
				rows = scopeStocks(snap.Stocks, scope)
				sort.Slice(rows, func(i, j int) bool { return rows[i].HeatScore > rows[j].HeatScore })
				if len(rows) > need {
					rows = rows[:need]
				}
			}
		} else {
			rows, err = s.fetchHot(ctx)
		}
	} else {
		fid, po := rankQuery(tab)
		maxPages := 1
		if scope != nil {
			maxPages = 6
		}
		for page := 1; page <= maxPages; page++ {
			var p Page
			p, err = s.src.List(ctx, universeFS, fid, po, page, 100)
			if err != nil {
				break
			}
			pageRows := PrepareStocks(p.Rows)
			if scope != nil {
				pageRows = scopeStocks(pageRows, scope)
			}
			rows = append(rows, pageRows...)
			if scope == nil || len(rows) >= need || len(p.Rows) < 100 {
				break
			}
		}
		// 榜单覆盖 ETF/LOF 与可转债；与快照共用 2 分钟缓存。
		if len(rows) < need {
			if extra, ok := s.src.(interface {
				ExtraUniverse(context.Context) ([]Stock, error)
			}); ok {
				if ex, eerr := extra.ExtraUniverse(ctx); eerr == nil {
					if scope != nil {
						ex = scopeStocks(ex, scope)
					}
					rows = append(rows, ex...)
				}
			}
		}
	}
	if err != nil {
		// 榜单失败时回退到全市场快照的同类排序，页面显示“延迟”而不是空白。
		snap, serr := s.Snapshot(ctx)
		if serr == nil {
			rows = fallbackRank(snap.Stocks, tab)
			if scope != nil {
				rows = scopeStocks(rows, scope)
			}
			s.ranks[cacheKey] = rankCache{at: time.Now(), rows: rows, stale: true, err: err.Error()}
			return rows, time.Now(), true, nil
		}
		return nil, time.Time{}, true, err
	}
	if len(rows) > need {
		rows = rows[:need]
	}
	s.ranks[cacheKey] = rankCache{at: time.Now(), rows: rows, total: len(rows)}
	return rows, time.Now(), false, nil
}

// scopeStocks 是行情侧的资格过滤：不可交易板块和未签署风险确认的 ST 不进入榜单与搜索。
func scopeStocks(in []Stock, scope *eligibility.Scope) []Stock {
	if scope == nil {
		return in
	}
	out := make([]Stock, 0, len(in))
	for _, st := range in {
		if scope.AllowsStock(st.Code, st.Name) {
			out = append(out, st)
		}
	}
	return out
}

func normalizeTab(tab string) string {
	switch strings.ToLower(strings.TrimSpace(tab)) {
	case "daily", "hot", "":
		return "hot"
	case "gain", "gainers", "up":
		return "gainers"
	case "loss", "losers", "down":
		return "losers"
	case "amount":
		return "amount"
	case "turnover":
		return "turnover"
	case "volratio", "volume_ratio":
		return "volratio"
	default:
		return "all"
	}
}

func rankQuery(tab string) (string, int) {
	switch tab {
	case "gainers":
		return "f3", 1
	case "losers":
		return "f3", 0
	case "amount":
		return "f6", 1
	case "turnover":
		return "f8", 1
	case "volratio":
		return "f10", 1
	default:
		return "f3", 1
	}
}

func (s *Service) fetchHot(ctx context.Context) ([]Stock, error) {
	queries := []struct {
		fid string
		po  int
	}{
		{"f6", 1}, {"f8", 1}, {"f22", 1}, {"f62", 1},
	}
	merged := map[string]Stock{}
	for _, q := range queries {
		p, err := s.src.List(ctx, universeFS, q.fid, q.po, 1, 100)
		if err != nil {
			return nil, fmt.Errorf("热点候选 %s: %w", q.fid, err)
		}
		for _, st := range p.Rows {
			merged[st.Code] = st
		}
	}
	rows := make([]Stock, 0, len(merged))
	for _, st := range merged {
		rows = append(rows, st)
	}
	rows = PrepareStocks(rows)
	sort.Slice(rows, func(i, j int) bool { return rows[i].HeatScore > rows[j].HeatScore })
	if len(rows) > hotRankMax {
		rows = rows[:hotRankMax]
	}
	return rows, nil
}

func fallbackRank(stocks []Stock, tab string) []Stock {
	out := make([]Stock, len(stocks))
	copy(out, stocks)
	switch tab {
	case "gainers":
		sort.Slice(out, func(i, j int) bool { return out[i].Pct > out[j].Pct })
	case "losers":
		sort.Slice(out, func(i, j int) bool { return out[i].Pct < out[j].Pct })
	case "amount":
		sort.Slice(out, func(i, j int) bool { return out[i].Amount > out[j].Amount })
	case "turnover":
		sort.Slice(out, func(i, j int) bool { return out[i].Turnover > out[j].Turnover })
	case "volratio":
		sort.Slice(out, func(i, j int) bool { return out[i].VolumeRatio > out[j].VolumeRatio })
	default:
		sort.Slice(out, func(i, j int) bool { return out[i].HeatScore > out[j].HeatScore })
	}
	if len(out) > 100 {
		out = out[:100]
	}
	return out
}

func (s *Service) Rank(ctx context.Context, f RankFilter) (RankResult, error) {
	f.Tab = normalizeTab(f.Tab)
	// 搜索必须遍历全市场，不能只在热点/榜单子集里查。
	if strings.TrimSpace(f.Query) != "" {
		f.Tab = "all"
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Size <= 0 {
		f.Size = 100
	}
	if f.Size > 200 {
		f.Size = 200
	}
	res := RankResult{Tab: f.Tab, Page: f.Page, Size: f.Size, Source: s.sourceName()}
	if f.SectorCode != "" {
		f.Industry, f.Concept = "", ""
		codes, err := s.sectorMemberCodes(ctx, f.SectorCode)
		if err != nil {
			return res, fmt.Errorf("板块成分加载失败: %w", err)
		}
		f.Codes = codes
	}
	if f.Tab == "all" {
		snap, err := s.Snapshot(ctx)
		if err != nil {
			return res, err
		}
		rows := filterStocks(snap.Stocks, f)
		sortStocks(rows, f.Sort, f.Order)
		res.AsOf = snap.AsOf.Format("2006-01-02 15:04:05")
		res.Total = len(rows)
		res.Stale = snap.Stale
		res.Rows = pageRows(rows, f.Page, f.Size)
		return res, nil
	}
	rows, at, stale, err := s.rankRows(ctx, f.Tab, f.Scope, f.Page*f.Size)
	if err != nil {
		return res, err
	}
	rows = filterStocks(rows, f)
	if f.Tab == "hot" && len(rows) > f.Size {
		rows = rows[:f.Size]
	}
	if f.Sort != "" {
		sortStocks(rows, f.Sort, f.Order)
	}
	res.AsOf = at.Format("2006-01-02 15:04:05")
	res.Total = len(rows)
	res.Stale = stale
	res.Rows = pageRows(rows, f.Page, f.Size)
	return res, nil
}

func pageRows(rows []Stock, page, size int) []RankRow {
	if page < 1 {
		page = 1
	}
	start := (page - 1) * size
	if start >= len(rows) {
		return []RankRow{}
	}
	end := start + size
	if end > len(rows) {
		end = len(rows)
	}
	out := make([]RankRow, 0, end-start)
	for i := start; i < end; i++ {
		out = append(out, RankRow{Rank: i + 1, Stock: rows[i]})
	}
	return out
}

func filterStocks(in []Stock, f RankFilter) []Stock {
	out := make([]Stock, 0, len(in))
	q := strings.ToLower(strings.TrimSpace(f.Query))
	codeSet := map[string]bool{}
	for _, c := range f.Codes {
		codeSet[strings.ToLower(strings.TrimSpace(c))] = true
	}
	for _, st := range in {
		if f.Scope != nil && !f.Scope.AllowsStock(st.Code, st.Name) {
			continue
		}
		if f.SectorCode != "" {
			if len(codeSet) == 0 || !codeSet[strings.ToLower(st.Code)] {
				continue
			}
		}
		if f.ExHalt && (st.IsHalt || st.Price <= 0) {
			continue
		}
		if f.ExST && st.IsST {
			continue
		}
		if f.ExNew && st.IsNew {
			continue
		}
		if f.Industry != "" && st.Industry != f.Industry {
			continue
		}
		if f.Concept != "" && !hasConcept(st, f.Concept) {
			continue
		}
		if f.Board != "" && f.Board != "all" && !matchBoard(st, f.Board) {
			continue
		}
		if q != "" {
			h := strings.ToLower(st.Code + " " + st.Code6 + " " + st.Name + " " + st.Industry + " " + strings.Join(st.Concepts, " "))
			if !strings.Contains(h, q) {
				continue
			}
		}
		out = append(out, st)
	}
	return out
}

func matchBoard(st Stock, board string) bool {
	switch board {
	case "sh", "沪市":
		return st.Market == "sh"
	case "sz", "深市":
		return st.Market == "sz"
	case "main", "主板":
		return st.Board == "主板"
	case "gem", "创业板":
		return st.Board == "创业板"
	case "star", "科创板":
		return st.Board == "科创板"
	case "bse", "北交所":
		return st.Board == "北交所"
	case "etf", "ETF", "ETF/LOF", "基金":
		return st.Board == "ETF/LOF"
	case "cb", "可转债":
		return st.Board == "可转债"
	default:
		return true
	}
}

func hasConcept(st Stock, concept string) bool {
	for _, c := range st.Concepts {
		if strings.Contains(c, concept) || strings.Contains(concept, c) {
			return true
		}
	}
	return false
}

func sortStocks(rows []Stock, field, order string) {
	if field == "" {
		return
	}
	asc := strings.EqualFold(order, "asc")
	get := func(s Stock) float64 {
		switch field {
		case "pct":
			return s.Pct
		case "speed":
			return s.Speed
		case "amount":
			return s.Amount
		case "turnover":
			return s.Turnover
		case "volume_ratio":
			return s.VolumeRatio
		case "main_inflow":
			return s.MainInflow
		case "pe":
			return s.PE
		case "pb":
			return s.PB
		case "total_cap":
			return s.TotalCap
		case "float_cap":
			return s.FloatCap
		case "pct60":
			return s.Pct60
		case "ytd":
			return s.YTD
		case "heat":
			return s.HeatScore
		default:
			return s.Amount
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if asc {
			return get(rows[i]) < get(rows[j])
		}
		return get(rows[i]) > get(rows[j])
	})
}

// Sectors 返回行业/概念板块，失败时用全市场快照聚合兜底。
func (s *Service) Sectors(ctx context.Context, kind string, scopes ...*eligibility.Scope) ([]Sector, bool, time.Time, error) {
	if kind != "concept" {
		kind = "industry"
	}
	var scope *eligibility.Scope
	if len(scopes) > 0 {
		scope = scopes[0]
	}
	s.sectorMu.Lock()
	defer s.sectorMu.Unlock()
	if c, ok := s.sectors[kind]; ok && time.Since(c.at) < sectorTTL {
		return sanitizeSectorLeaders(c.rows, scope), c.stale, c.at, nil
	}
	// 非交易日直接读取持久化板块日度读模型，避免依赖外部行情源实时拉取。
	if s.db != nil && !s.db.IsTradingDay(time.Now().Format("2006-01-02")) {
		if date, rm, ok := s.db.MarketSectorDailyLatest(kind); ok {
			dataAt := sectorReadModelTime(date)
			return sanitizeSectorLeaders(sectorRowsFromStore(rm), scope), false, dataAt, nil
		}
	}
	rows, err := s.src.Sectors(ctx, kind)
	var at = time.Now()
	stale := false
	if err != nil {
		snap, serr := s.Snapshot(ctx)
		if serr != nil {
			if s.db != nil {
				if date, rm, ok := s.db.MarketSectorDailyLatest(kind); ok {
					dataAt := sectorReadModelTime(date)
					return sanitizeSectorLeaders(sectorRowsFromStore(rm), scope), true, dataAt, nil
				}
			}
			return nil, true, at, err
		}
		rows = aggregateSectors(snap.Stocks, kind)
		at = snap.AsOf
		stale = true
		if s.db != nil {
			_ = s.db.SaveMarketSectorDaily(at.Format("2006-01-02"), kind, sectorRowsToStore(rows))
		}
	} else if s.db != nil {
		// 写模型回写：外部源成功刷新后同步持久化，供非交易日与源故障时读取。
		_ = s.db.SaveMarketSectorDaily(at.Format("2006-01-02"), kind, sectorRowsToStore(rows))
	}
	s.sectors[kind] = sectorCache{at: at, rows: rows, stale: stale, err: errString(err)}
	return sanitizeSectorLeaders(rows, scope), stale, at, nil
}

// BuildSectors 从全市场快照按行业或概念聚合板块，供收盘读模型落库使用。
func BuildSectors(stocks []Stock, kind string) []Sector {
	return aggregateSectors(stocks, kind)
}

func sectorReadModelTime(date string) time.Time {
	if t, err := time.ParseInLocation("2006-01-02", date, time.Local); err == nil {
		return t.Add(15 * time.Hour)
	}
	return time.Now()
}

func sectorRowsFromStore(rows []store.MarketSectorRow) []Sector {
	out := make([]Sector, 0, len(rows))
	for _, r := range rows {
		out = append(out, Sector{
			Kind: r.Kind, Name: r.Name, Pct: r.Pct, Amount: r.Amount, MainInflow: r.MainInflow,
			Count: r.Count, Up: r.Up, Down: r.Down,
			Leader: r.Leader, LeaderCode: r.LeaderCode, LeaderPct: r.LeaderPct,
			SecondLeader: r.SecondLeader, SecondCode: r.SecondCode,
		})
	}
	return out
}

func sectorRowsToStore(rows []Sector) []store.MarketSectorRow {
	out := make([]store.MarketSectorRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, store.MarketSectorRow{
			Kind: r.Kind, Name: r.Name, Pct: r.Pct, Amount: r.Amount, MainInflow: r.MainInflow,
			Up: r.Up, Down: r.Down, Count: r.Count,
			Leader: r.Leader, LeaderCode: r.LeaderCode, LeaderPct: r.LeaderPct,
			SecondLeader: r.SecondLeader, SecondCode: r.SecondCode,
		})
	}
	return out
}

// sanitizeSectorLeaders 不泄露不可交易龙头：板块整体保留为市场背景，但龙头姓名与代码清空。
func sanitizeSectorLeaders(rows []Sector, scope *eligibility.Scope) []Sector {
	if scope == nil {
		return rows
	}
	out := make([]Sector, len(rows))
	copy(out, rows)
	for i := range out {
		if out[i].LeaderCode != "" && !scope.AllowsStock(out[i].LeaderCode, out[i].Leader) {
			out[i].Leader, out[i].LeaderCode, out[i].LeaderPct = "", "", 0
		}
		if out[i].SecondCode != "" && !scope.AllowsStock(out[i].SecondCode, out[i].SecondLeader) {
			out[i].SecondLeader, out[i].SecondCode = "", ""
		}
	}
	return out
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func aggregateSectors(stocks []Stock, kind string) []Sector {
	m := map[string]*Sector{}
	for _, st := range stocks {
		if st.IsHalt || st.Price <= 0 {
			continue
		}
		if kind == "industry" {
			addSectorStock(m, st.Industry, st, kind)
		} else {
			for _, c := range st.Concepts {
				addSectorStock(m, c, st, kind)
			}
		}
	}
	out := make([]Sector, 0, len(m))
	for _, s := range m {
		if s.Count > 0 {
			s.Pct = s.Pct / float64(s.Count)
		}
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Pct > out[j].Pct })
	if len(out) > 120 {
		out = out[:120]
	}
	return out
}

func addSectorStock(m map[string]*Sector, name string, st Stock, kind string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	s, ok := m[name]
	if !ok {
		s = &Sector{Kind: kind, Name: name}
		m[name] = s
	}
	s.Amount += st.Amount
	s.MainInflow += st.MainInflow
	if st.Pct > 0 {
		s.Up++
	} else if st.Pct < 0 {
		s.Down++
	}
	if s.Leader == "" || st.Pct > s.LeaderPct {
		s.Leader = st.Name
		s.LeaderCode = st.Code
		s.LeaderPct = st.Pct
	}
	// 平均涨跌幅按成分股等权累计，最后统一除以 Count。
	s.Pct += st.Pct
	s.Count++
}

// Radar 返回四类规则评分榜。
func (s *Service) Radar(ctx context.Context, kind string, limit int, scopes ...*eligibility.Scope) ([]RadarItem, bool, error) {
	snap, err := s.Snapshot(ctx)
	if err != nil {
		return nil, true, err
	}
	var scope *eligibility.Scope
	if len(scopes) > 0 {
		scope = scopes[0]
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	rows := make([]Stock, 0, len(snap.Stocks))
	for _, st := range snap.Stocks {
		if st.IsHalt || st.Price <= 0 {
			continue
		}
		if kind != "risk" && st.IsST {
			continue
		}
		if scope != nil && !scope.AllowsStock(st.Code, st.Name) {
			continue
		}
		rows = append(rows, st)
	}
	score := func(st Stock) float64 {
		switch kind {
		case "risk":
			return st.RiskScore
		case "confidence":
			return st.ConfidenceScore
		case "speculation":
			return st.SpeculationScore
		default:
			return st.LongScore
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		si, sj := score(rows[i]), score(rows[j])
		if si == sj {
			return rows[i].Amount > rows[j].Amount
		}
		return si > sj
	})
	if len(rows) > limit {
		rows = rows[:limit]
	}
	out := make([]RadarItem, 0, len(rows))
	for i, st := range rows {
		out = append(out, RadarItem{
			Rank: i + 1, Score: score(st),
			Reasons: ScoreDetails(st)[kind].Reasons,
			Stock:   st,
		})
	}
	return out, snap.Stale, nil
}

func (s *Service) Stock(ctx context.Context, code string, scopes ...*eligibility.Scope) (StockDetail, bool, error) {
	return s.stock(ctx, code, false, scopes...)
}

// StockAny 返回全市场个股详情，不因板块资格而拒绝；Tradeable 仍按当前账号资格判定。
// 仅用于“全市场股票查询”的只读查看，不得用于交易入口。
func (s *Service) StockAny(ctx context.Context, code string, scopes ...*eligibility.Scope) (StockDetail, bool, error) {
	return s.stock(ctx, code, true, scopes...)
}

func (s *Service) stock(ctx context.Context, code string, includeIneligible bool, scopes ...*eligibility.Scope) (StockDetail, bool, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	if !strings.Contains(code, ".") && len(code) == 6 {
		// 前端一般传带市场前缀；纯 6 位时按前缀推断。
		code = marketOf(code[:1], 0) + code
	}
	snap, err := s.Snapshot(ctx)
	if err != nil {
		return StockDetail{}, false, err
	}
	st, ok := snap.ByCode[code]
	if !ok {
		return StockDetail{}, false, nil
	}
	var scope *eligibility.Scope
	if len(scopes) > 0 {
		scope = scopes[0]
	}
	tradeable := !st.IsHalt && st.Price > 0
	if scope != nil && !scope.AllowsStock(st.Code, st.Name) {
		// 已持仓但资格失效的标的仍允许查询详情，用于持仓页“仅可卖出”，但不允许交易。
		if !includeIneligible && !scope.SellOnly[st.Code] {
			return StockDetail{}, false, nil
		}
		tradeable = false
	}
	detail := StockDetail{
		Stock: *st, ScoreDetails: ScoreDetails(*st),
		Tradeable: tradeable,
	}
	// 快照没有分档资金（新浪兜底 / 北交所）时按单票补抓，允许失败留空。
	detail.Flow = s.StockFlow(ctx, st.Code, st.Amount, st.Flow)
	detail.Advice = BuildAdvice(detail)
	return detail, true, nil
}

func (s *Service) Probe(ctx context.Context) ProbeResult {
	if p, ok := s.src.(interface {
		Probe(context.Context) ProbeResult
	}); ok {
		return p.Probe(ctx)
	}
	return ProbeResult{Health: "error", Error: "当前来源不支持探活", CheckedAt: time.Now().Format("2006-01-02 15:04:05")}
}
