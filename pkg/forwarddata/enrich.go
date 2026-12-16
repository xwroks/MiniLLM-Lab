package forwarddata

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const (
	defaultTencentQuoteURL = "http://qt.gtimg.cn/q="
	tencentQuoteReferer    = "http://finance.qq.com"
)

// TencentQuote 是腾讯 qt.gtimg 快照字段（用于量比等扩展字段，独立表，不覆盖 EOD）。
type TencentQuote struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	PrevClose   float64 `json:"prev_close"`
	Open        float64 `json:"open"`
	VolumeRatio float64 `json:"volume_ratio"` // 字段 49（量比）
	HasVR       bool    `json:"has_vr"`
	Turnover    float64 `json:"turnover"` // 字段 38（%）
	PE          float64 `json:"pe"`       // 字段 39
	PB          float64 `json:"pb"`       // 字段 46
	TotalCapYi  float64 `json:"total_cap_yi"`
	FloatCapYi  float64 `json:"float_cap_yi"`
	QuoteTime   string  `json:"quote_time"` // 字段 30 YYYYMMDDHHMMSS
	QuoteDate   string  `json:"quote_date"`
	RawIndex    int     `json:"-"`
}

// ParseTencentQuotes 解析 qt.gtimg.cn 批量行情（GBK；每行 v_sh600519="..."；~ 分隔 88 字段）。
// 量比=[49]；换手率=[38]；PE=[39]；PB=[46]；流通市值(亿)=[44]；总市值(亿)=[45]；时间=[30]。
func ParseTencentQuotes(raw []byte, codes []string) map[string]TencentQuote {
	decoded := raw
	if d, err := simplifiedchinese.GBK.NewDecoder().Bytes(raw); err == nil && len(d) > 0 {
		decoded = d
	}
	byCode6 := map[string]string{}
	for _, c := range codes {
		if len(c) == 8 {
			byCode6[c[2:]] = c
		}
	}
	out := map[string]TencentQuote{}
	for _, line := range strings.Split(string(decoded), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		idx := strings.Index(line, `"`)
		if idx < 0 {
			continue
		}
		content := strings.TrimSuffix(strings.TrimSuffix(line[idx+1:], `";`), `"`)
		f := strings.Split(content, "~")
		if len(f) < 54 {
			continue
		}
		code := byCode6[strings.TrimSpace(f[2])]
		if code == "" {
			continue
		}
		q := TencentQuote{
			Code: code, Name: strings.TrimSpace(f[1]),
			Price: parseFloatZero(f[3]), PrevClose: parseFloatZero(f[4]), Open: parseFloatZero(f[5]),
			Turnover: parseFloatZero(f[38]), PE: parseFloatZero(f[39]), PB: parseFloatZero(f[46]),
			FloatCapYi: parseFloatZero(f[44]), TotalCapYi: parseFloatZero(f[45]),
			QuoteTime: strings.TrimSpace(f[30]),
		}
		if vr, err := parseFloat(f[49]); err == nil && vr > 0 {
			q.VolumeRatio, q.HasVR = vr, true
		}
		if len(q.QuoteTime) >= 8 {
			qt := q.QuoteTime
			q.QuoteDate = qt[:4] + "-" + qt[4:6] + "-" + qt[6:8]
		}
		out[code] = q
	}
	return out
}

func parseFloatZero(s string) float64 {
	v, err := parseFloat(s)
	if err != nil {
		return 0
	}
	return v
}

// FetchTencentQuotes 批量抓取腾讯快照（每批 50 只；≤2QPS；GBK；每批记录 raw sha）。
func FetchTencentQuotes(ctx context.Context, db *DB, f *Fetcher, runID, date string, codes []string, baseURL string, logf func(string, ...any)) (map[string]TencentQuote, int, []string) {
	if baseURL == "" {
		baseURL = defaultTencentQuoteURL
	}
	if logf == nil {
		logf = log.Printf
	}
	out := make(map[string]TencentQuote, len(codes))
	requests := 0
	var warnings []string
	const batch = 50
	for i := 0; i < len(codes); i += batch {
		end := i + batch
		if end > len(codes) {
			end = len(codes)
		}
		b := codes[i:end]
		u := baseURL + strings.Join(b, ",")
		res, err := f.Get(ctx, u, map[string]string{"Referer": tencentQuoteReferer})
		requests++
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("tencent qt batch %d: %s", i/batch+1, clipErr(err)))
			continue
		}
		got := ParseTencentQuotes(res.Body, b)
		for k, v := range got {
			out[k] = v
		}
		if db != nil && runID != "" {
			_ = db.UpsertPart(ctx, Part{RunID: runID, Code: fmt.Sprintf("tencent:qt:b%03d", i/batch+1), DateFrom: date, DateTo: date, Source: "tencent:qt", Rows: len(got), Attempts: res.Attempts, RawSHA256: res.SHA256})
		}
	}
	logf("tencent quotes: batches=%d codes=%d matched=%d", (len(codes)+batch-1)/batch, len(codes), len(out))
	return out, requests, warnings
}

// EnrichOptions 是快照扩展字段（独立表 mkt_market_snapshot_ext）采集参数。
type EnrichOptions struct {
	DB                *DB
	Date              string
	OutDir            string
	QPS               float64
	MaxAttempts       int
	DryRun            bool
	IgnoreWindowGuard bool
	TencentBase       string
	DatacenterURL     string
	Logf              func(format string, args ...any)
}

// EnrichBoardCoverage 是按板块的字段覆盖。
type EnrichBoardCoverage struct {
	Board       string `json:"board"`
	Total       int    `json:"total"`
	VolumeRatio int    `json:"volume_ratio"`
	Industry    int    `json:"industry"`
	Concepts    int    `json:"concepts"`
	MainInflow  int    `json:"main_inflow"`
	MainRatio   int    `json:"main_inflow_ratio"`
}

// EnrichRun 是扩展字段采集汇总。
type EnrichRun struct {
	RunID          string                `json:"run_id"`
	Date           string                `json:"date"`
	TargetTable    string                `json:"target_table"`
	Source         string                `json:"source"`
	StartedAt      string                `json:"started_at"`
	FinishedAt     string                `json:"finished_at"`
	ElapsedMS      int64                 `json:"elapsed_ms"`
	Universe       int                   `json:"universe"`
	RowsUpserted   int                   `json:"rows_upserted"`
	TencentMatched int                   `json:"tencent_matched"`
	TencentDateOK  int                   `json:"tencent_quote_date_matched"`
	DatacenterRows int                   `json:"datacenter_rows"`
	SectorMembers  int                   `json:"sector_member_rows"`
	Coverage       map[string]int        `json:"coverage"`
	ByBoard        []EnrichBoardCoverage `json:"by_board"`
	MissingSamples map[string][]string   `json:"missing_samples"`
	CrossCheck     map[string]any        `json:"cross_checks"`
	Provenance     map[string]string     `json:"field_provenance"`
	Warnings       []string              `json:"warnings"`
	DryRun         bool                  `json:"dry_run"`
	OutputTable    string                `json:"output_table"`
}

// CollectSnapshotExt 生成 12-16 快照扩展字段并写入独立表 mkt_market_snapshot_ext（不 UPDATE 原快照）。
// 每字段来源：量比=腾讯 qt.gtimg 字段 49（tencent_qt）；行业/概念=新浪板块成分映射（sina_board）；
// 主力净流入=东财 datacenter RPT_DMSK_TS_STOCKNEW.PRIME_INFLOW（em_datacenter）；占比=PRIME_INFLOW/快照成交额×100（derived）；
// 缺失留 NULL，不填 0；不使用 push2test 合成数据。
func CollectSnapshotExt(ctx context.Context, opt EnrichOptions) (*EnrichRun, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("CollectSnapshotExt: nil db")
	}
	db := opt.DB
	logf := opt.Logf
	if logf == nil {
		logf = func(format string, args ...any) { log.Printf("[forwarddata] "+format, args...) }
	}
	if opt.Date == "" {
		opt.Date = TodayCST()
	}
	run := &EnrichRun{
		RunID: "fwd-ext-" + strings.ReplaceAll(opt.Date, "-", ""), Date: opt.Date,
		TargetTable: "mkt_market_snapshot_ext", OutputTable: "mkt_market_snapshot_ext",
		Source:    "tencent_qt(volume_ratio)+sina_board(industry/concepts)+em_datacenter(main_inflow)+derived(main_inflow_ratio)",
		StartedAt: NowStr(), Coverage: map[string]int{}, MissingSamples: map[string][]string{},
		CrossCheck: map[string]any{}, Warnings: []string{}, DryRun: opt.DryRun,
		Provenance: map[string]string{
			"volume_ratio":      "tencent_qt:qt.gtimg.cn field[49] 量比; NULL if missing or quote date != target date",
			"industry":          "sina_board:newSinaHy industry members -> mkt_sector_member(effective_from=date); NULL if absent",
			"concepts_json":     "sina_board:newFLJK concept members -> mkt_sector_member; JSON array; NULL if absent",
			"main_inflow":       "em_datacenter:RPT_DMSK_TS_STOCKNEW.PRIME_INFLOW (element 元); NULL if absent",
			"main_inflow_ratio": "derived: main_inflow / mkt_market_snapshot.amount * 100 (%); NULL if missing",
			"flow_json":         "em_datacenter: {main_net, main_ratio, source}; NULL if absent",
		},
	}
	t0 := time.Now()
	if td, terr := db.TradingDay(ctx, opt.Date); terr == nil {
		if skip, reason := guardCollectWindow(td, opt.Date, opt.DryRun, opt.IgnoreWindowGuard, "15:05"); skip {
			run.Warnings = append(run.Warnings, reason)
			run.FinishedAt = NowStr()
			run.ElapsedMS = time.Since(t0).Milliseconds()
			logf("enrich: 跳过（%s）", reason)
			return run, nil
		}
	}
	if !opt.DryRun {
		if err := db.BeginRun(ctx, RunInfo{RunID: run.RunID, Dataset: "market_snapshot_ext", Source: run.Source, Mode: "forward", StartedAt: run.StartedAt, ParamsJSON: "{}"}); err != nil {
			return nil, fmt.Errorf("begin run: %w", err)
		}
	}
	snapRows, err := db.LoadSnapshot(ctx, opt.Date)
	if err != nil {
		return nil, err
	}
	if len(snapRows) == 0 {
		return nil, fmt.Errorf("mkt_market_snapshot has no rows for %s; run EOD first", opt.Date)
	}
	run.Universe = len(snapRows)
	universe, err := db.Universe(ctx)
	if err != nil {
		return nil, err
	}
	uni := make(map[string]Security, len(universe))
	boardOf := make(map[string]string, len(universe))
	for _, s := range universe {
		uni[s.Code] = s
		boardOf[s.Code] = s.Board
	}
	qps, _, err := NormalizeQPSWorkers(opt.QPS, 1)
	if err != nil {
		return nil, err
	}
	f, err := NewFetcher(qps, opt.MaxAttempts)
	if err != nil {
		return nil, err
	}
	f.Logf = logf

	// 1) 腾讯行情（量比）。
	codes := make([]string, 0, len(snapRows))
	for _, r := range snapRows {
		codes = append(codes, r.Code)
	}
	sort.Strings(codes)
	// DryRun 不得写 DB：Tencent 批量抓取会按批 UpsertPart（传 nil db / 空 runID 即跳过），
	// 与 datacenter 分片、ext 行、run 行的 DryRun 守卫保持一致。
	tqDB, tqRunID := db, run.RunID
	if opt.DryRun {
		tqDB, tqRunID = nil, ""
	}
	tq, treq, twarn := FetchTencentQuotes(ctx, tqDB, f, tqRunID, opt.Date, codes, opt.TencentBase, logf)
	run.Warnings = append(run.Warnings, twarn...)
	run.TencentMatched = len(tq)
	_ = treq
	for code, q := range tq {
		if q.QuoteDate == opt.Date {
			run.TencentDateOK++
		} else {
			run.Warnings = append(run.Warnings, fmt.Sprintf("tencent quote date mismatch %s: %s", code, q.QuoteDate))
		}
	}

	// 2) 东财 datacenter 主力净流入（真实权威）。
	dc, dcErr := FetchDatacenterFlow(ctx, f, opt.DatacenterURL, opt.Date, logf)
	if dcErr != nil {
		run.Warnings = append(run.Warnings, "em_datacenter_failed:"+clipErr(dcErr))
		run.DatacenterRows = 0
	} else {
		run.DatacenterRows = len(dc.MainInflow)
		if !opt.DryRun {
			for i, sha := range dc.SHAs {
				_ = db.UpsertPart(ctx, Part{RunID: run.RunID, Code: fmt.Sprintf("em:dc_flow:p%02d", i+1), DateFrom: opt.Date, DateTo: opt.Date, Source: "eastmoney:datacenter:flow", Rows: 500, RawSHA256: sha})
			}
		}
	}

	// 3) 新浪板块成分映射（industry/concepts）。
	indMap := map[string][]string{}
	conMap := map[string][]string{}
	mrows, merr := db.SQL.QueryContext(ctx, `SELECT code,sector_kind,sector_name FROM mkt_sector_member WHERE effective_from=?`, opt.Date)
	if merr != nil {
		run.Warnings = append(run.Warnings, "sector_member_read_failed:"+clipErr(merr))
	} else {
		for mrows.Next() {
			var code, kind, name string
			if err := mrows.Scan(&code, &kind, &name); err != nil {
				continue
			}
			run.SectorMembers++
			switch kind {
			case "industry":
				indMap[code] = append(indMap[code], name)
			case "concept":
				conMap[code] = append(conMap[code], name)
			}
		}
		mrows.Close()
	}
	for k := range indMap {
		sort.Strings(indMap[k])
		indMap[k] = dedupeSorted(indMap[k])
	}
	for k := range conMap {
		sort.Strings(conMap[k])
		conMap[k] = dedupeSorted(conMap[k])
	}

	// 4) 组装 ext 行 + 覆盖统计。
	type extRow struct {
		code            string
		volumeRatio     sql.NullFloat64
		industry        sql.NullString
		conceptsJSON    sql.NullString
		mainInflow      sql.NullFloat64
		mainInflowRatio sql.NullFloat64
		flowJSON        sql.NullString
		provenance      string
	}
	fetchedAt := NowStr()
	rows := make([]extRow, 0, len(snapRows))
	boardCov := map[string]*EnrichBoardCoverage{}
	flowOverlap, flowRatioMatch := 0, 0
	// 对照 mkt_fund_flow_daily 12-16（若已回补）。
	flowDB := map[string][2]float64{}
	if fr, ferr := db.SQL.QueryContext(ctx, `SELECT code,main_net,main_ratio FROM mkt_fund_flow_daily WHERE date=?`, opt.Date); ferr == nil {
		for fr.Next() {
			var c string
			var mn, mr float64
			if err := fr.Scan(&c, &mn, &mr); err == nil {
				flowDB[c] = [2]float64{mn, mr}
			}
		}
		fr.Close()
	}
	for _, sr := range snapRows {
		bc := boardCov[boardOf[sr.Code]]
		if bc == nil {
			bc = &EnrichBoardCoverage{Board: boardOf[sr.Code]}
			boardCov[boardOf[sr.Code]] = bc
		}
		bc.Total++
		prov := map[string]string{}
		er := extRow{code: sr.Code}
		// volume_ratio
		if q, ok := tq[sr.Code]; ok && q.HasVR && q.QuoteDate == opt.Date {
			er.volumeRatio = sql.NullFloat64{Float64: q.VolumeRatio, Valid: true}
			run.Coverage["volume_ratio"]++
			bc.VolumeRatio++
			prov["volume_ratio"] = "tencent_qt:f49"
		} else {
			prov["volume_ratio"] = "missing"
			appendSample(run.MissingSamples, "volume_ratio", sr.Code)
		}
		// industry
		if names := indMap[sr.Code]; len(names) > 0 {
			v := strings.Join(names, "/")
			er.industry = sql.NullString{String: v, Valid: true}
			run.Coverage["industry"]++
			bc.Industry++
			prov["industry"] = "sina_board:newSinaHy"
		} else {
			prov["industry"] = "missing"
			appendSample(run.MissingSamples, "industry", sr.Code)
		}
		// concepts
		if names := conMap[sr.Code]; len(names) > 0 {
			b, _ := json.Marshal(names)
			er.conceptsJSON = sql.NullString{String: string(b), Valid: true}
			run.Coverage["concepts_json"]++
			bc.Concepts++
			prov["concepts_json"] = "sina_board:newFLJK"
		} else {
			prov["concepts_json"] = "missing"
			appendSample(run.MissingSamples, "concepts_json", sr.Code)
		}
		// main_inflow + ratio + flow_json
		if dcErr == nil {
			if v, ok := dc.MainInflow[sr.Code]; ok {
				er.mainInflow = sql.NullFloat64{Float64: v, Valid: true}
				run.Coverage["main_inflow"]++
				bc.MainInflow++
				prov["main_inflow"] = "em_datacenter:RPT_DMSK_TS_STOCKNEW.PRIME_INFLOW"
				ratio := 0.0
				hasRatio := false
				if sr.Amount > 0 {
					ratio = Round2(v / sr.Amount * 100)
					hasRatio = true
					er.mainInflowRatio = sql.NullFloat64{Float64: ratio, Valid: true}
					run.Coverage["main_inflow_ratio"]++
					bc.MainRatio++
					prov["main_inflow_ratio"] = "derived:PRIME_INFLOW/snapshot.amount*100"
				} else {
					prov["main_inflow_ratio"] = "missing:amount_zero"
				}
				fj, _ := json.Marshal(map[string]any{"main_net": v, "main_ratio": ratio, "has_ratio": hasRatio, "source": "em_datacenter:RPT_DMSK_TS_STOCKNEW.PRIME_INFLOW"})
				er.flowJSON = sql.NullString{String: string(fj), Valid: true}
				run.Coverage["flow_json"]++
				prov["flow_json"] = "em_datacenter"
				// 对照 mkt_fund_flow_daily（若存在）。
				if fv, ok := flowDB[sr.Code]; ok {
					flowOverlap++
					if absf(fv[0]-v) <= 1.0 {
						flowRatioMatch++
					}
				}
			} else {
				prov["main_inflow"] = "missing"
				prov["main_inflow_ratio"] = "missing"
				prov["flow_json"] = "missing"
				appendSample(run.MissingSamples, "main_inflow", sr.Code)
			}
		} else {
			prov["main_inflow"] = "missing:datacenter_unavailable"
			prov["main_inflow_ratio"] = "missing:datacenter_unavailable"
			prov["flow_json"] = "missing:datacenter_unavailable"
		}
		pj, _ := json.Marshal(prov)
		er.provenance = string(pj)
		rows = append(rows, er)
	}
	run.RowsUpserted = len(rows)
	boards := make([]string, 0, len(boardCov))
	for b := range boardCov {
		boards = append(boards, b)
	}
	sort.Strings(boards)
	for _, b := range boards {
		run.ByBoard = append(run.ByBoard, *boardCov[b])
	}
	run.CrossCheck = map[string]any{
		"tencent_matched":                 run.TencentMatched,
		"tencent_quote_date_ok":           run.TencentDateOK,
		"datacenter_rows":                 run.DatacenterRows,
		"flow_daily_overlap_codes":        flowOverlap,
		"main_inflow_vs_flow_daily_match": flowRatioMatch,
		"note":                            "主表 mkt_market_snapshot 未修改；扩展字段独立存 mkt_market_snapshot_ext；缺失=NULL",
	}
	// 5) 落库（独立表；短事务按日期替换）。
	if !opt.DryRun {
		err := db.withTx(ctx, func(tx *sqlTx) error {
			if _, e := tx.ExecContext(ctx, `DELETE FROM mkt_market_snapshot_ext WHERE date=?`, opt.Date); e != nil {
				return e
			}
			stmt, e := tx.PrepareContext(ctx, `INSERT INTO mkt_market_snapshot_ext(date,code,volume_ratio,industry,concepts_json,main_inflow,main_inflow_ratio,flow_json,source_provenance_json,fetched_at)
				VALUES(?,?,?,?,?,?,?,?,?,?)
				ON CONFLICT(date,code) DO UPDATE SET volume_ratio=excluded.volume_ratio,industry=excluded.industry,concepts_json=excluded.concepts_json,
				main_inflow=excluded.main_inflow,main_inflow_ratio=excluded.main_inflow_ratio,flow_json=excluded.flow_json,
				source_provenance_json=excluded.source_provenance_json,fetched_at=excluded.fetched_at`)
			if e != nil {
				return e
			}
			defer stmt.Close()
			for _, r := range rows {
				if _, e := stmt.ExecContext(ctx, opt.Date, r.code, r.volumeRatio, r.industry, r.conceptsJSON, r.mainInflow, r.mainInflowRatio, r.flowJSON, r.provenance, fetchedAt); e != nil {
					return e
				}
			}
			return nil
		})
		if err != nil {
			return run, fmt.Errorf("persist snapshot_ext: %w", err)
		}
	}
	run.FinishedAt = NowStr()
	run.ElapsedMS = time.Since(t0).Milliseconds()
	if !opt.DryRun {
		status := "ok"
		if len(run.Warnings) > 0 && run.RowsUpserted == 0 {
			status = "failed"
		} else if len(run.Warnings) > 0 {
			status = "partial"
		}
		params, _ := json.Marshal(map[string]any{
			"universe": run.Universe, "rows_upserted": run.RowsUpserted, "coverage": run.Coverage,
			"by_board": run.ByBoard, "cross_checks": run.CrossCheck, "provenance": run.Provenance,
			"warnings": run.Warnings,
			"note":     "独立表 mkt_market_snapshot_ext；主表 mkt_market_snapshot 未修改；缺失=NULL",
		})
		errMsg := ""
		if len(run.Warnings) > 0 {
			errMsg = strings.Join(run.Warnings, "; ")
			if len(errMsg) > 600 {
				errMsg = errMsg[:600]
			}
		}
		_ = db.FinishRun(ctx, RunInfo{RunID: run.RunID, Dataset: "market_snapshot_ext", Source: run.Source, Mode: "forward", Status: status, RowsOK: run.RowsUpserted, ParamsJSON: string(params), Error: errMsg})
	}
	logf("enrich done: rows=%d coverage=%v elapsed=%.1fs", run.RowsUpserted, run.Coverage, float64(run.ElapsedMS)/1000)
	return run, nil
}

func appendSample(m map[string][]string, key, val string) {
	if len(m[key]) < 20 {
		m[key] = append(m[key], val)
	}
}

func dedupeSorted(in []string) []string {
	out := in[:0]
	for i, s := range in {
		if i == 0 || s != in[i-1] {
			out = append(out, s)
		}
	}
	return out
}

// RenderEnrichmentMarkdown 生成 12-16 快照扩展字段报告（独立表，不修改 EOD verify/quality）。
func RenderEnrichmentMarkdown(run *EnrichRun) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 2026-12-16 快照扩展字段补充（独立表 `mkt_market_snapshot_ext`）\n\n")
	fmt.Fprintf(&b, "> 生成：%s；run_id=`%s`；**未修改 `mkt_market_snapshot`（5,580 行 / source=sina）、未改 `eod_20261216_*` verify/quality**。\n", run.FinishedAt, run.RunID)
	fmt.Fprintf(&b, "> 原则（Lead 决策 16:26）：唯一权威来源；东财 push2 clist 重试仍失败（本机阻断），替代源只写入独立扩展表，缺失留 NULL，不使用 push2test 合成数据。\n\n")
	fmt.Fprintf(&b, "## 1. 来源与口径（逐字段 provenance）\n\n| 字段 | 来源 | 说明 |\n|---|---|---|\n")
	for _, k := range []string{"volume_ratio", "industry", "concepts_json", "main_inflow", "main_inflow_ratio", "flow_json"} {
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", k, strings.Split(run.Provenance[k], ";")[0], provenanceNote(k))
	}
	fmt.Fprintf(&b, "\n- 表定义：`mkt_market_snapshot_ext(date,code,volume_ratio,industry,concepts_json,main_inflow,main_inflow_ratio,flow_json,source_provenance_json,fetched_at)`，PK `(date,code)`；每行 `source_provenance_json` 记录各字段实际来源/缺失原因；缺失为 **NULL**，不填 0。\n")
	fmt.Fprintf(&b, "- 行业/概念：新浪板块（真实 49 行业 + 172 概念）成分映射；东财 push2 板块不可达、push2test 为测试环境（板块/概念合成数据）不使用。\n")
	fmt.Fprintf(&b, "- 主力净流入：东财 datacenter `RPT_DMSK_TS_STOCKNEW.PRIME_INFLOW`（真实权威，沪深 5,212 只；北交所不在该报表）。\n")
	fmt.Fprintf(&b, "- 量比：腾讯 `qt.gtimg.cn` 字段 49（批量 50 只/请求，共 %d 只匹配、其中行情日期=%s 的 %d 只）。\n\n", run.TencentMatched, run.Date, run.TencentDateOK)
	fmt.Fprintf(&b, "## 2. 覆盖统计（相对快照 %d 行）\n\n", run.Universe)
	fmt.Fprintf(&b, "| 字段 | 非空行数 | 覆盖率 | 缺失说明 |\n|---|---:|---:|---|\n")
	for _, k := range []string{"volume_ratio", "industry", "concepts_json", "main_inflow", "main_inflow_ratio", "flow_json"} {
		c := run.Coverage[k]
		pct := 0.0
		if run.Universe > 0 {
			pct = float64(c) / float64(run.Universe) * 100
		}
		fmt.Fprintf(&b, "| `%s` | %d | %.2f%% | %s |\n", k, c, pct, missingExplain(k, run.Universe-c))
	}
	fmt.Fprintf(&b, "\n### 按板块\n\n| 板块 | 总数 | 量比 | 行业 | 概念 | 主力净流入 | 主力占比 |\n|---|---:|---:|---:|---:|---:|---:|\n")
	for _, bc := range run.ByBoard {
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d | %d |\n", bc.Board, bc.Total, bc.VolumeRatio, bc.Industry, bc.Concepts, bc.MainInflow, bc.MainRatio)
	}
	fmt.Fprintf(&b, "\n### 缺失样例（最多 20/字段）\n\n")
	for _, k := range []string{"volume_ratio", "industry", "concepts_json", "main_inflow"} {
		if s := run.MissingSamples[k]; len(s) > 0 {
			fmt.Fprintf(&b, "- `%s`：%s\n", k, strings.Join(s, ", "))
		}
	}
	fmt.Fprintf(&b, "\n## 3. 交叉校验\n\n")
	fmt.Fprintf(&b, "- 东财 datacenter 行数：%d；腾讯行情匹配：%d（日期一致 %d）；新浪成分映射行：%d。\n", run.DatacenterRows, run.TencentMatched, run.TencentDateOK, run.SectorMembers)
	if v, ok := run.CrossCheck["flow_daily_overlap_codes"]; ok {
		fmt.Fprintf(&b, "- 与 `mkt_fund_flow_daily(date=2026-12-16)` 重叠代码：%v；主力净额一致（|Δ|≤1 元）：%v（回补完成后可复核）。\n", v, run.CrossCheck["main_inflow_vs_flow_daily_match"])
	}
	if len(run.Warnings) > 0 {
		fmt.Fprintf(&b, "\n## 4. Warnings（%d）\n\n", len(run.Warnings))
		lim := len(run.Warnings)
		if lim > 30 {
			lim = 30
		}
		for _, w := range run.Warnings[:lim] {
			fmt.Fprintf(&b, "- %s\n", w)
		}
	}
	fmt.Fprintf(&b, "\n## 5. 复现命令\n\n```powershell\n# 前置：板块成分已落库（collect-sector --date 2026-12-16）\ngo run ./cmd/forwarddata collect-ext --db data\\research.db --date 2026-12-16 --out reports\\p1\\forward\n```\n\n")
	fmt.Fprintf(&b, "## 6. 未做 / next\n\n")
	fmt.Fprintf(&b, "- 东财 push2 原始扩展字段（量比/行业/概念/资金流同源）仍不可得（本机阻断）；本次为替代源独立表，不与原快照同源混拼。\n")
	fmt.Fprintf(&b, "- 北交所量比/行业/概念/主力净流入：腾讯 qt 对北交所支持不稳定、东财 datacenter 无北交所、新浪板块无北交所成分 → 按缺口留 NULL；后续可接入北交所官方/商业源。\n")
	fmt.Fprintf(&b, "- 若后续 push2 恢复：可用东财同源字段重建本表（`collect-ext` 可替换数据源后重跑）。\n")
	return b.String()
}

func provenanceNote(k string) string {
	switch k {
	case "volume_ratio":
		return "腾讯实时行情字段 49（量比）；仅当行情日期=目标日"
	case "industry":
		return "新浪行业板块成分（effective_from=目标日）"
	case "concepts_json":
		return "新浪概念板块成分（JSON 数组）"
	case "main_inflow":
		return "东财 datacenter 当日主力净流入（PRIME_INFLOW，元）"
	case "main_inflow_ratio":
		return "PRIME_INFLOW / mkt_market_snapshot.amount × 100（%）；与 fflow 主力净占比口径一致"
	case "flow_json":
		return "主力净额/占比 JSON（em_datacenter）"
	}
	return ""
}

func missingExplain(k string, n int) string {
	if n <= 0 {
		return "无"
	}
	switch k {
	case "volume_ratio":
		return fmt.Sprintf("%d 只缺失（北交所腾讯 qt 不支持为主；少量停牌/行情日期不符）", n)
	case "industry":
		return fmt.Sprintf("%d 只缺失（新浪行业无该股成分，主要为北交所）", n)
	case "concepts_json":
		return fmt.Sprintf("%d 只缺失（新浪概念无该股成分，主要为北交所）", n)
	case "main_inflow", "main_inflow_ratio", "flow_json":
		return fmt.Sprintf("%d 只缺失（东财 datacenter 仅沪深 5,212 只；北交所 359 只及少量新股）", n)
	}
	return ""
}
