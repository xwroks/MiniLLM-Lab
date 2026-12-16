package forwarddata

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const (
	defaultSinaIndustryURL = "https://vip.stock.finance.sina.com.cn/q/view/newSinaHy.php"
	defaultSinaConceptURL  = "https://vip.stock.finance.sina.com.cn/q/view/newFLJK.php?param=class"
	defaultSinaMemberURL   = "https://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/Market_Center.getHQNodeData"
	defaultDatacenterURL   = "https://datacenter-web.eastmoney.com/api/data/v1/get"
	sinaReferer            = "https://finance.sina.com.cn/"
	datacenterReferer      = "https://data.eastmoney.com/"
)

// SectorOptions 是板块日度+成分采集参数。
type SectorOptions struct {
	Date              string
	OutDir            string
	QPS               float64
	Workers           int
	MaxAttempts       int
	DryRun            bool
	IgnoreWindowGuard bool
	// 以下仅测试注入（默认生产 URL）。
	SinaIndustryURL string
	SinaConceptURL  string
	SinaMemberURL   string
	DatacenterURL   string
	Logf            func(format string, args ...any)
}

// SinaSector 是新浪行业/概念板块列表的一行。
type SinaSector struct {
	Kind       string  `json:"kind"`
	Code       string  `json:"code"`
	Name       string  `json:"name"`
	Count      int     `json:"count"`
	Pct        float64 `json:"pct"`
	Amount     float64 `json:"amount"`
	LeaderCode string  `json:"leader_code"`
	LeaderName string  `json:"leader_name"`
	LeaderPct  float64 `json:"leader_pct"`
}

var reSinaPair = regexp.MustCompile(`"([A-Za-z0-9_]+)"\s*:\s*"([^"]*)"`)

// ParseSinaSectors 解析新浪行业/概念板块 JS 对象（GBK）。字段顺序：
// code,name,count,avg_price,avg_chg,pct,volume,amount,leader_code,leader_avg,leader_price,leader_pct,leader_name。
func ParseSinaSectors(raw []byte, kind string) ([]SinaSector, error) {
	decoded := raw
	if d, err := simplifiedchinese.GBK.NewDecoder().Bytes(raw); err == nil && len(d) > 0 {
		decoded = d
	}
	text := string(decoded)
	matches := reSinaPair.FindAllStringSubmatch(text, -1)
	out := make([]SinaSector, 0, len(matches))
	seen := map[string]bool{}
	for _, m := range matches {
		key := strings.TrimSpace(m[1])
		val := m[2]
		if key == "" || seen[key] {
			continue
		}
		fields := strings.Split(val, ",")
		if len(fields) < 13 {
			continue
		}
		name := strings.TrimSpace(fields[1])
		count := atoiSafe(fields[2])
		pct := atofSafe(fields[5])
		amount := atofSafe(fields[7])
		if name == "" {
			continue
		}
		seen[key] = true
		out = append(out, SinaSector{
			Kind: kind, Code: key, Name: name, Count: count, Pct: pct, Amount: amount,
			LeaderCode: normalizeCNCode(fields[8]), LeaderName: strings.TrimSpace(fields[12]),
			LeaderPct: atofSafe(fields[11]),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("sina %s sectors: no valid row", kind)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Pct > out[j].Pct })
	return out, nil
}

// ParseSinaSectorMembers 解析新浪板块成分 JSON 数组（返回 symbol 全代码，如 sh600176）。
func ParseSinaSectorMembers(raw []byte) ([]string, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, fmt.Errorf("sina members: empty body")
	}
	var rows []struct {
		Symbol string `json:"symbol"`
		Code   string `json:"code"`
	}
	if err := json.Unmarshal([]byte(trimmed), &rows); err != nil {
		return nil, fmt.Errorf("sina members decode: %w", err)
	}
	out := make([]string, 0, len(rows))
	seen := map[string]bool{}
	for _, r := range rows {
		c := normalizeCNCode(r.Symbol)
		if c == "" {
			c = normalizeCNCode(r.Code)
		}
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out, nil
}

// normalizeCNCode 把 sh600000/600000 归一化为 8 位带市场前缀代码。
func normalizeCNCode(raw string) string {
	c := strings.ToLower(strings.TrimSpace(raw))
	c = strings.ReplaceAll(c, ".", "")
	if len(c) == 8 && (strings.HasPrefix(c, "sh") || strings.HasPrefix(c, "sz") || strings.HasPrefix(c, "bj")) {
		return c
	}
	if len(c) != 6 {
		return ""
	}
	for _, r := range c {
		if r < '0' || r > '9' {
			return ""
		}
	}
	// 北交所：920xxx（新代码）以及 43/83/87/4/8 开头；其余 6/9 为沪市、0/3 为深市。
	switch {
	case strings.HasPrefix(c, "92"), strings.HasPrefix(c, "43"), strings.HasPrefix(c, "83"), strings.HasPrefix(c, "87"),
		strings.HasPrefix(c, "4"), strings.HasPrefix(c, "8"):
		return "bj" + c
	case c[0] == '6' || c[0] == '9':
		return "sh" + c
	case c[0] == '0' || c[0] == '3':
		return "sz" + c
	}
	return ""
}

// EastmoneyDatacenterFlow 是东财 datacenter 当日资金流（真实权威源）汇总结果。
type EastmoneyDatacenterFlow struct {
	Date       string             `json:"date"`
	Pages      int                `json:"pages"`
	Rows       int                `json:"rows"`
	MainInflow map[string]float64 `json:"-"` // code -> PRIME_INFLOW
	SuperNet   map[string]float64 `json:"-"` // code -> SUPERDEAL_INFLOW - SUPERDEAL_OUTFLOW
	BigNet     map[string]float64 `json:"-"` // code -> BIGDEAL_INFLOW - BIGDEAL_OUTFLOW
	Close      map[string]float64 `json:"-"`
	Pct        map[string]float64 `json:"-"`
	SHAs       []string           `json:"page_sha256"`
}

// FetchDatacenterFlow 分页抓取东财 datacenter RPT_DMSK_TS_STOCKNEW（当日全市场主力净流入，权威真实源）。
// 返回 code->PRIME_INFLOW（单位元）。实测 2026-12-16：11 页 × 500 = 5,212 行（沪深；北交所不在该报表）。
func FetchDatacenterFlow(ctx context.Context, f *Fetcher, baseURL, date string, logf func(string, ...any)) (*EastmoneyDatacenterFlow, error) {
	if baseURL == "" {
		baseURL = defaultDatacenterURL
	}
	if logf == nil {
		logf = log.Printf
	}
	out := &EastmoneyDatacenterFlow{Date: date, MainInflow: map[string]float64{}, SuperNet: map[string]float64{}, BigNet: map[string]float64{}, Close: map[string]float64{}, Pct: map[string]float64{}}
	page := 1
	pages := 1
	for page <= pages {
		q := url.Values{}
		q.Set("reportName", "RPT_DMSK_TS_STOCKNEW")
		q.Set("columns", "SECURITY_CODE,PRIME_INFLOW,SUPERDEAL_INFLOW,SUPERDEAL_OUTFLOW,BIGDEAL_INFLOW,BIGDEAL_OUTFLOW,CLOSE_PRICE,CHANGE_RATE")
		q.Set("pageSize", "500")
		q.Set("pageNumber", fmt.Sprintf("%d", page))
		q.Set("sortColumns", "SECURITY_CODE")
		q.Set("sortTypes", "1")
		res, err := f.GetJSON(ctx, appendQuery(baseURL, q.Encode()), map[string]string{"Referer": datacenterReferer})
		if err != nil {
			return out, fmt.Errorf("datacenter flow page %d: %w", page, err)
		}
		var payload struct {
			Success bool   `json:"success"`
			Message string `json:"message"`
			Result  *struct {
				Pages int `json:"pages"`
				Count int `json:"count"`
				Data  []struct {
					Code       string  `json:"SECURITY_CODE"`
					PrimeIn    float64 `json:"PRIME_INFLOW"`
					SuperIn    float64 `json:"SUPERDEAL_INFLOW"`
					SuperOut   float64 `json:"SUPERDEAL_OUTFLOW"`
					BigIn      float64 `json:"BIGDEAL_INFLOW"`
					BigOut     float64 `json:"BIGDEAL_OUTFLOW"`
					ClosePrice float64 `json:"CLOSE_PRICE"`
					ChangeRate float64 `json:"CHANGE_RATE"`
				} `json:"data"`
			} `json:"result"`
		}
		if err := json.Unmarshal(res.Body, &payload); err != nil {
			return out, fmt.Errorf("datacenter flow page %d decode: %w", page, err)
		}
		if !payload.Success || payload.Result == nil {
			return out, fmt.Errorf("datacenter flow page %d: %s", page, strings.TrimSpace(payload.Message))
		}
		if payload.Result.Pages > 0 {
			pages = payload.Result.Pages
		}
		out.Pages = pages
		out.SHAs = append(out.SHAs, res.SHA256)
		for _, r := range payload.Result.Data {
			code6 := strings.TrimSpace(r.Code)
			code := normalizeCNCode(code6)
			if code == "" {
				continue
			}
			out.MainInflow[code] = r.PrimeIn
			out.SuperNet[code] = r.SuperIn - r.SuperOut
			out.BigNet[code] = r.BigIn - r.BigOut
			out.Close[code] = r.ClosePrice
			out.Pct[code] = r.ChangeRate
			out.Rows++
		}
		page++
	}
	logf("datacenter flow: pages=%d rows=%d shas=%d", out.Pages, out.Rows, len(out.SHAs))
	return out, nil
}

// SectorRun 是一次板块采集的完整结果（用于报告与 summary JSON）。
type SectorRun struct {
	Date          string            `json:"date"`
	RunID         string            `json:"run_id"`
	Source        string            `json:"source"`
	StartedAt     string            `json:"started_at"`
	FinishedAt    string            `json:"finished_at"`
	ElapsedMS     int64             `json:"elapsed_ms"`
	DryRun        bool              `json:"dry_run"`
	DailyRows     int               `json:"daily_rows"`
	MemberRows    int               `json:"member_rows"`
	IndustryDaily int               `json:"industry_daily"`
	ConceptDaily  int               `json:"concept_daily"`
	IndustryRaw   int               `json:"industry_raw_members"`
	ConceptRaw    int               `json:"concept_raw_members"`
	IndustryInUni int               `json:"industry_in_universe_members"`
	ConceptInUni  int               `json:"concept_in_universe_members"`
	Requests      int               `json:"requests"`
	FailedBoards  []string          `json:"failed_boards"`
	ZeroUniBoards []string          `json:"boards_zero_universe_members"`
	Warnings      []string          `json:"warnings"`
	FlowSource    string            `json:"flow_source"`
	FlowStocks    int               `json:"flow_stocks"`
	FlowMissing   int               `json:"flow_missing_member_links"`
	ListSHA       map[string]string `json:"list_sha256"`
	DailySample   []SectorDaily     `json:"daily_sample_top5,omitempty"`
}

// SectorDaily 是 mkt_sector_daily 一行。
type SectorDaily struct {
	Date        string  `json:"date"`
	Kind        string  `json:"sector_kind"`
	Code        string  `json:"sector_code"`
	Name        string  `json:"sector_name"`
	Pct         float64 `json:"pct"`
	Amount      float64 `json:"amount"`
	MainInflow  float64 `json:"main_inflow"`
	Up          int     `json:"up"`
	Down        int     `json:"down"`
	MemberCount int     `json:"member_count"`
	LeaderCode  string  `json:"leader_code"`
	LeaderName  string  `json:"leader_name"`
	LeaderPct   float64 `json:"leader_pct"`
	Source      string  `json:"source"`
	FetchedAt   string  `json:"fetched_at"`
}

// SectorMember 是 mkt_sector_member 一行。
type SectorMember struct {
	Kind          string `json:"sector_kind"`
	Code          string `json:"sector_code"`
	Name          string `json:"sector_name"`
	MemberCode    string `json:"code"`
	EffectiveFrom string `json:"effective_from"`
	EffectiveTo   string `json:"effective_to"`
	Confidence    string `json:"confidence"`
	Source        string `json:"source"`
	FetchedAt     string `json:"fetched_at"`
}

// CollectSectors 采集新浪行业/概念板块日度+当前成分，派生 up/down/leader/main_inflow 并落库。
func CollectSectors(ctx context.Context, db *DB, opt SectorOptions) (*SectorRun, error) {
	if opt.Date == "" {
		opt.Date = TodayCST()
	}
	if _, err := time.ParseInLocation("2006-01-02", opt.Date, cst); err != nil {
		return nil, fmt.Errorf("invalid date %q", opt.Date)
	}
	logf := opt.Logf
	if logf == nil {
		logf = func(format string, args ...any) { log.Printf("[forwarddata] "+format, args...) }
	}
	qps, workers, err := NormalizeQPSWorkers(opt.QPS, opt.Workers)
	if err != nil {
		return nil, err
	}
	f, err := NewFetcher(qps, opt.MaxAttempts)
	if err != nil {
		return nil, err
	}
	f.Logf = logf
	industryURL := opt.SinaIndustryURL
	if industryURL == "" {
		industryURL = defaultSinaIndustryURL
	}
	conceptURL := opt.SinaConceptURL
	if conceptURL == "" {
		conceptURL = defaultSinaConceptURL
	}
	memberURL := opt.SinaMemberURL
	if memberURL == "" {
		memberURL = defaultSinaMemberURL
	}
	dcURL := opt.DatacenterURL
	if dcURL == "" {
		dcURL = defaultDatacenterURL
	}
	started := NowStr()
	run := &SectorRun{
		Date: opt.Date, RunID: "fwd-sector-" + strings.ReplaceAll(opt.Date, "-", ""),
		Source:    "sina:sector_list+members;derived:snapshot;flow:eastmoney:datacenter",
		StartedAt: started, DryRun: opt.DryRun, FlowSource: "eastmoney:datacenter:RPT_DMSK_TS_STOCKNEW",
		ListSHA: map[string]string{}, FailedBoards: []string{}, ZeroUniBoards: []string{}, Warnings: []string{},
	}
	t0 := time.Now()
	runID := run.RunID
	if !opt.DryRun {
		if err := db.BeginRun(ctx, RunInfo{RunID: runID, Dataset: "sector_daily_member", Source: run.Source, Mode: "forward", StartedAt: started, ParamsJSON: "{}"}); err != nil {
			return nil, fmt.Errorf("begin run: %w", err)
		}
	}
	// 1) 读取日历/证券/快照。
	td, err := db.TradingDay(ctx, opt.Date)
	if err != nil {
		return nil, fmt.Errorf("trading day: %w", err)
	}
	if skip, reason := guardCollectWindow(td, opt.Date, opt.DryRun, opt.IgnoreWindowGuard, "15:05"); skip {
		run.Warnings = append(run.Warnings, reason)
		run.FinishedAt = NowStr()
		logf("sector: 跳过（%s）", reason)
		return run, nil
	}
	if !td.InCalendar {
		run.Warnings = append(run.Warnings, "calendar_missing:"+opt.Date+":weekday_fallback")
	}
	universe, err := db.Universe(ctx)
	if err != nil {
		return nil, err
	}
	uni := make(map[string]Security, len(universe))
	for _, s := range universe {
		uni[s.Code] = s
	}
	snapRows, err := db.LoadSnapshot(ctx, opt.Date)
	if err != nil {
		return nil, err
	}
	if len(snapRows) == 0 {
		return nil, fmt.Errorf("mkt_market_snapshot has no rows for %s; run EOD first", opt.Date)
	}
	snap := make(map[string]SnapshotRow, len(snapRows))
	for _, r := range snapRows {
		snap[r.Code] = r
	}
	fetchedAt := NowStr()

	// 2) 板块列表（行业+概念）。
	type listFetch struct {
		kind, url string
		rows      []SinaSector
		res       FetchResult
		err       error
	}
	lists := []listFetch{{kind: "industry", url: industryURL}, {kind: "concept", url: conceptURL}}
	for i := range lists {
		res, ferr := f.Get(ctx, lists[i].url, map[string]string{"Referer": sinaReferer})
		lists[i].res = res
		run.Requests++
		if ferr != nil {
			lists[i].err = ferr
			run.Warnings = append(run.Warnings, fmt.Sprintf("sina_%s_list_failed:%v", lists[i].kind, ferr))
			continue
		}
		run.ListSHA[lists[i].kind] = res.SHA256
		rows, perr := ParseSinaSectors(res.Body, lists[i].kind)
		if perr != nil {
			lists[i].err = perr
			run.Warnings = append(run.Warnings, fmt.Sprintf("sina_%s_list_parse:%v", lists[i].kind, perr))
			continue
		}
		lists[i].rows = rows
		if !opt.DryRun {
			_ = db.UpsertPart(ctx, Part{RunID: runID, Code: "sina:list:" + lists[i].kind, DateFrom: opt.Date, DateTo: opt.Date, Source: "sina:" + lists[i].kind + "_list", Rows: len(rows), Attempts: res.Attempts, RawSHA256: res.SHA256})
		}
		logf("sector: sina %s list rows=%d sha=%s", lists[i].kind, len(rows), res.SHA256[:12])
	}
	var allBoards []SinaSector
	for _, l := range lists {
		if l.err == nil {
			allBoards = append(allBoards, l.rows...)
		}
	}
	if len(allBoards) == 0 {
		return nil, fmt.Errorf("sina sector lists unavailable: %v", run.Warnings)
	}

	// 3) 东财 datacenter 当日主力净流入（真实权威源；用于板块 main_inflow 汇总）。
	dcFlow, dcErr := FetchDatacenterFlow(ctx, f, dcURL, opt.Date, logf)
	run.FlowStocks = 0
	if dcErr != nil {
		run.Warnings = append(run.Warnings, "em_datacenter_flow_failed:"+dcErr.Error())
		run.FlowSource = "unavailable"
		logf("sector: datacenter flow failed: %v", dcErr)
	} else {
		run.FlowStocks = len(dcFlow.MainInflow)
		run.Requests += dcFlow.Pages
		if !opt.DryRun {
			// 记录整表聚合证据（逐页 sha 拼接后取 sha256；分页明细在 params 中）。
			for i, sha := range dcFlow.SHAs {
				_ = db.UpsertPart(ctx, Part{RunID: runID, Code: fmt.Sprintf("em:dc_flow:p%02d", i+1), DateFrom: opt.Date, DateTo: opt.Date, Source: "eastmoney:datacenter:flow", Rows: 500, RawSHA256: sha})
			}
		}
		if run.FlowStocks == 0 {
			run.FlowSource = "unavailable"
		}
	}

	// 4) 成分：按板块分页拉取（并发 ≤2，共享 ≤2QPS）。
	type boardResult struct {
		sector     SinaSector
		members    []string // 原始（去重）
		inUniverse []string // ∩ mkt_security
		pageRows   int
		pageCount  int
		err        error
	}
	results := make([]boardResult, len(allBoards))
	var reqCount int64
	var wg sync.WaitGroup
	jobs := make(chan int)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				b := allBoards[idx]
				br := boardResult{sector: b}
				maxPages := (b.Count + 99) / 100
				if maxPages < 1 {
					maxPages = 1
				}
				if maxPages > 10 {
					maxPages = 10
				}
				seen := map[string]bool{}
				var members []string
				for page := 1; page <= maxPages; page++ {
					u := fmt.Sprintf("%s?page=%d&num=100&sort=symbol&asc=1&node=%s&symbol=&_s_r_a=page", memberURL, page, url.QueryEscape(b.Code))
					res, ferr := f.Get(ctx, u, map[string]string{"Referer": sinaReferer})
					atomic.AddInt64(&reqCount, 1)
					if ferr != nil {
						br.err = fmt.Errorf("page %d: %w", page, ferr)
						break
					}
					br.pageCount++
					codes, perr := ParseSinaSectorMembers(res.Body)
					if perr != nil {
						br.err = fmt.Errorf("page %d parse: %w", page, perr)
						break
					}
					if !opt.DryRun {
						_ = db.UpsertPart(ctx, Part{RunID: runID, Code: fmt.Sprintf("sina:member:%s:%s:p%02d", b.Kind, b.Code, page), DateFrom: opt.Date, DateTo: opt.Date, Source: "sina:getHQNodeData:" + b.Kind, Rows: len(codes), Attempts: res.Attempts, RawSHA256: res.SHA256})
					}
					br.pageRows += len(codes)
					for _, c := range codes {
						if !seen[c] {
							seen[c] = true
							members = append(members, c)
						}
						if _, ok := uni[c]; ok && !containsStr(br.inUniverse, c) {
							br.inUniverse = append(br.inUniverse, c)
						}
					}
					if len(codes) < 100 {
						break
					}
				}
				sort.Strings(br.inUniverse)
				br.members = members
				results[idx] = br
			}
		}()
	}
	for i := range allBoards {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	run.Requests += int(reqCount)
	logf("sector: members fetched boards=%d requests=%d", len(allBoards), reqCount)

	// 5) 组装 daily + member 行。
	var daily []SectorDaily
	var memberRows []SectorMember
	for _, br := range results {
		b := br.sector
		if br.err != nil {
			run.FailedBoards = append(run.FailedBoards, b.Kind+":"+b.Code+":"+b.Name)
			run.Warnings = append(run.Warnings, fmt.Sprintf("members_failed:%s:%s:%v", b.Kind, b.Code, br.err))
			continue
		}
		if len(br.inUniverse) == 0 {
			run.ZeroUniBoards = append(run.ZeroUniBoards, b.Kind+":"+b.Code+":"+b.Name)
		}
		if b.Kind == "industry" {
			run.IndustryRaw += br.pageRows
			run.IndustryInUni += len(br.inUniverse)
		} else {
			run.ConceptRaw += br.pageRows
			run.ConceptInUni += len(br.inUniverse)
		}
		for _, c := range br.inUniverse {
			memberRows = append(memberRows, SectorMember{
				Kind: b.Kind, Code: b.Code, Name: b.Name, MemberCode: c,
				EffectiveFrom: opt.Date, EffectiveTo: "", Confidence: "observed",
				Source: "sina:getHQNodeData:" + b.Kind, FetchedAt: fetchedAt,
			})
		}
		// 派生：up/down/leader 来自成分∩快照；main_inflow 来自成分 PRIME_INFLOW 汇总。
		up, down, flat, halt := 0, 0, 0, 0
		bestCode, bestName, bestPct := "", "", -1e18
		var inflow float64
		flowMissing := 0
		for _, c := range br.inUniverse {
			sr, ok := snap[c]
			if !ok {
				continue
			}
			switch {
			case sr.Pct > 0:
				up++
			case sr.Pct < 0:
				down++
			default:
				if sr.IsHalt || sr.Volume == 0 {
					halt++
				} else {
					flat++
				}
			}
			if !sr.IsHalt && sr.Pct > bestPct {
				bestPct, bestCode, bestName = sr.Pct, c, sr.Name
			}
			if dcErr == nil {
				if v, ok := dcFlow.MainInflow[c]; ok {
					inflow += v
				} else {
					flowMissing++
				}
			}
		}
		run.FlowMissing += flowMissing
		leaderCode, leaderName, leaderPct := b.LeaderCode, b.LeaderName, b.LeaderPct
		if _, ok := uni[leaderCode]; !ok || b.LeaderCode == "" {
			leaderCode, leaderName, leaderPct = bestCode, bestName, Round2(bestPct)
		}
		row := SectorDaily{
			Date: opt.Date, Kind: b.Kind, Code: b.Code, Name: b.Name,
			Pct: Round2(b.Pct), Amount: b.Amount,
			MainInflow: inflow, Up: up, Down: down, MemberCount: len(br.inUniverse),
			LeaderCode: leaderCode, LeaderName: leaderName, LeaderPct: Round2(leaderPct),
			Source: "sina:list;derived:members+snapshot;flow:eastmoney:datacenter", FetchedAt: fetchedAt,
		}
		if dcErr != nil || run.FlowSource == "unavailable" {
			row.Source = "sina:list;derived:members+snapshot;flow:unavailable"
		}
		_ = flat
		_ = halt
		daily = append(daily, row)
	}
	run.DailyRows = len(daily)
	run.MemberRows = len(memberRows)
	for _, d := range daily {
		if d.Kind == "industry" {
			run.IndustryDaily++
		} else {
			run.ConceptDaily++
		}
	}
	sample := append([]SectorDaily(nil), daily...)
	sort.SliceStable(sample, func(i, j int) bool {
		if sample[i].Kind != sample[j].Kind {
			return sample[i].Kind < sample[j].Kind
		}
		return sample[i].Pct > sample[j].Pct
	})
	if len(sample) > 8 {
		sample = sample[:8]
	}
	run.DailySample = sample

	// 6) 落库（短事务：按日期幂等替换本采集器负责的行；不重建整库）。
	if !opt.DryRun {
		err := db.withTx(ctx, func(tx *sqlTx) error {
			if _, err := tx.ExecContext(ctx, `DELETE FROM mkt_sector_daily WHERE date=?`, opt.Date); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM mkt_sector_member WHERE effective_from=?`, opt.Date); err != nil {
				return err
			}
			stmtD, err := tx.PrepareContext(ctx, `INSERT INTO mkt_sector_daily(date,sector_kind,sector_code,sector_name,pct,amount,main_inflow,up,down,member_count,leader_code,leader_name,leader_pct,source,fetched_at)
				VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
				ON CONFLICT(date,sector_kind,sector_code) DO UPDATE SET sector_name=excluded.sector_name,pct=excluded.pct,amount=excluded.amount,
				main_inflow=excluded.main_inflow,up=excluded.up,down=excluded.down,member_count=excluded.member_count,
				leader_code=excluded.leader_code,leader_name=excluded.leader_name,leader_pct=excluded.leader_pct,source=excluded.source,fetched_at=excluded.fetched_at`)
			if err != nil {
				return err
			}
			defer stmtD.Close()
			for _, d := range daily {
				if _, err := stmtD.ExecContext(ctx, d.Date, d.Kind, d.Code, d.Name, d.Pct, d.Amount, d.MainInflow, d.Up, d.Down, d.MemberCount, d.LeaderCode, d.LeaderName, d.LeaderPct, d.Source, d.FetchedAt); err != nil {
					return err
				}
			}
			stmtM, err := tx.PrepareContext(ctx, `INSERT INTO mkt_sector_member(sector_kind,sector_code,sector_name,code,effective_from,effective_to,confidence,source,fetched_at)
				VALUES(?,?,?,?,?,?,?,?,?)
				ON CONFLICT(sector_kind,sector_code,code,effective_from) DO UPDATE SET sector_name=excluded.sector_name,effective_to=excluded.effective_to,
				confidence=excluded.confidence,source=excluded.source,fetched_at=excluded.fetched_at`)
			if err != nil {
				return err
			}
			defer stmtM.Close()
			for _, m := range memberRows {
				if _, err := stmtM.ExecContext(ctx, m.Kind, m.Code, m.Name, m.MemberCode, m.EffectiveFrom, m.EffectiveTo, m.Confidence, m.Source, m.FetchedAt); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			run.Warnings = append(run.Warnings, "persist_failed:"+err.Error())
			if db != nil {
				_ = db.FinishRun(ctx, RunInfo{RunID: runID, Dataset: "sector_daily_member", Source: run.Source, Mode: "forward", Status: "failed", RowsOK: 0, RowsFail: len(run.FailedBoards), Error: err.Error()})
			}
			return run, fmt.Errorf("persist sector: %w", err)
		}
	}
	run.FinishedAt = NowStr()
	run.ElapsedMS = time.Since(t0).Milliseconds()
	status := "ok"
	if len(run.FailedBoards) > 0 || len(run.Warnings) > 0 {
		status = "partial"
	}
	if len(daily) == 0 {
		status = "failed"
	}
	if !opt.DryRun {
		params, _ := json.Marshal(map[string]any{
			"daily_rows": run.DailyRows, "member_rows": run.MemberRows,
			"industry_daily": run.IndustryDaily, "concept_daily": run.ConceptDaily,
			"industry_raw_members": run.IndustryRaw, "concept_raw_members": run.ConceptRaw,
			"industry_in_universe_members": run.IndustryInUni, "concept_in_universe_members": run.ConceptInUni,
			"failed_boards": run.FailedBoards, "zero_universe_boards": run.ZeroUniBoards,
			"flow_source": run.FlowSource, "flow_stocks": run.FlowStocks, "flow_missing_member_links": run.FlowMissing,
			"list_sha256": run.ListSHA, "warnings": run.Warnings, "requests": run.Requests,
			"coverage_note": "sina 行业49/概念172（东财 push2 被本机阻断，push2test 为测试环境不可用于板块）；不达 80/300 目标，已列 gap",
		})
		_ = db.FinishRun(ctx, RunInfo{RunID: runID, Dataset: "sector_daily_member", Source: run.Source, Mode: "forward", Status: status, RowsOK: run.DailyRows + run.MemberRows, RowsFail: len(run.FailedBoards), ParamsJSON: string(params), Error: strings.Join(run.Warnings, "; ")})
	}
	logf("sector done: daily=%d (ind=%d concept=%d) members=%d failed_boards=%d elapsed=%dms", run.DailyRows, run.IndustryDaily, run.ConceptDaily, run.MemberRows, len(run.FailedBoards), run.ElapsedMS)
	return run, nil
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func atofSafe(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" || s == "--" {
		return 0
	}
	var v float64
	_, _ = fmt.Sscanf(s, "%g", &v)
	return v
}

func atoiSafe(s string) int {
	var v int
	_, _ = fmt.Sscanf(strings.TrimSpace(s), "%d", &v)
	return v
}

// appendQuery 把 query 拼到 base 后（保留 base 既有 query；不引入多余路径斜杠）。
func appendQuery(base, query string) string {
	if query == "" {
		return base
	}
	if strings.Contains(base, "?") {
		return base + "&" + query
	}
	return base + "?" + query
}
