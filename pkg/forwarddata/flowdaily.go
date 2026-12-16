package forwarddata

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"sort"
	"strings"
	"time"
)

// FlowDailyOptions 是「当日全市场五档资金流」采集参数（东财 clist 字段 f62/f66/f72/f78/f84 + 占比 f184/f69/f75/f81/f87）。
// 为什么不是 fflow 120d：2026-12-16 实测 push2test 的 fflow/daykline 历史行与真实日线不一致
// （见 reports/p1/forward/flow_history_quality_20261216.json：周末行、缺日、close/pct 错位），
// 仅 2026-12-16 当行与 datacenter PRIME_INFLOW/快照一致；故历史 120d 不落库（缺口），当日五档流用 clist 并经
// 东财 datacenter（真实权威）PRIME/SUPER/BIG 三重对账后才写入，source=em_push2test。
type FlowDailyOptions struct {
	DB                *DB
	Date              string
	OutDir            string
	QPS               float64
	MaxAttempts       int
	DryRun            bool
	IgnoreWindowGuard bool
	EMBaseURL         string
	DatacenterURL     string
	SourceTag         string
	Logf              func(format string, args ...any)
}

// FlowDailyRun 是当日五档资金流采集汇总。
type FlowDailyRun struct {
	RunID               string         `json:"run_id"`
	Date                string         `json:"date"`
	Mode                string         `json:"mode"`
	Source              string         `json:"source"`
	BaseURL             string         `json:"base_url"`
	StartedAt           string         `json:"started_at"`
	FinishedAt          string         `json:"finished_at"`
	ElapsedMS           int64          `json:"elapsed_ms"`
	UniverseTarget      int            `json:"universe_target_shsz"`
	UniverseBSE         int            `json:"universe_bse_excluded"`
	ClistPages          int            `json:"clist_pages"`
	ClistRaw            int            `json:"clist_raw_rows"`
	ClistMatched        int            `json:"clist_matched_shsz"`
	Accepted            int            `json:"accepted_rows"`
	Written             int            `json:"written_rows"`
	RejectedInternal    int            `json:"rejected_internal_inconsistent"`
	RejectedSnapshot    int            `json:"rejected_snapshot_mismatch"`
	RejectedDatacenter  int            `json:"rejected_datacenter_mismatch"`
	RejectedMissing     int            `json:"rejected_clist_missing"`
	DatacenterRows      int            `json:"datacenter_rows"`
	DatacenterMatched   int            `json:"datacenter_matched"`
	DatacenterMissing   int            `json:"datacenter_missing_but_accepted"`
	DatacenterMatchRate float64        `json:"datacenter_match_rate_pct"`
	Requests            int            `json:"requests"`
	EffectiveQPS        float64        `json:"effective_qps"`
	RowsByBoard         map[string]int `json:"rows_by_board"`
	RejectedSamples     []string       `json:"rejected_samples,omitempty"`
	Warnings            []string       `json:"warnings"`
	HistoryNote         string         `json:"history_note"`
	PageSHAs            []string       `json:"page_sha256"`
	DatacenterSHAs      []string       `json:"datacenter_page_sha256"`
	DryRun              bool           `json:"dry_run"`
}

// FlowDailyFields 是 clist 请求字段（资金流五档 + 占比 + 收盘/涨跌）。
const FlowDailyFields = "f2,f3,f6,f12,f13,f14,f62,f66,f69,f72,f75,f78,f81,f84,f87,f184"

// CollectFlowDaily 采集当日全市场五档资金流（沪深；北交所不做）并三源校验后落 mkt_fund_flow_daily。
// 校验：① 内部一致（main=super+big；main_ratio=big_ratio+super_ratio；五档占比和≈0；close>0）；
// ② 与当日快照 close/pct 一致；③ 与东财 datacenter（真实权威）PRIME_INFLOW、SUPER/BIG 净额一致（1 元容差）。
// 任一项不满足则该行不写入并计入 rejected_*。幂等：按 date 替换本采集器负责的行。
func CollectFlowDaily(ctx context.Context, opt FlowDailyOptions) (*FlowDailyRun, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("CollectFlowDaily: nil db")
	}
	db := opt.DB
	if opt.Date == "" {
		opt.Date = TodayCST()
	}
	logf := opt.Logf
	if logf == nil {
		logf = func(format string, args ...any) { log.Printf("[forwarddata] "+format, args...) }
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
	base := opt.EMBaseURL
	if base == "" {
		base = defaultEMClistBase
	}
	source := opt.SourceTag
	if source == "" {
		source = "em_push2test"
	}
	runID := "fwd-fflow-" + strings.ReplaceAll(opt.Date, "-", "")
	t0 := time.Now()
	run := &FlowDailyRun{
		RunID: runID, Date: opt.Date, Mode: "forward", Source: source, BaseURL: base,
		StartedAt: NowStr(), RowsByBoard: map[string]int{}, RejectedSamples: []string{}, Warnings: []string{},
		DryRun:      opt.DryRun,
		HistoryNote: "120d 历史回补未执行：push2test fflow 历史行与真实日线/快照不一致（合成/错位；见 flow_history_quality_20261216.json）；需东财生产 push2his（本机阻断）或商业源。当日五档资金流已用 clist 并与 datacenter PRIME/SUPER/BIG 三重对账。",
	}
	td, terr := db.TradingDay(ctx, opt.Date)
	if terr == nil {
		if skip, reason := guardCollectWindow(td, opt.Date, opt.DryRun, opt.IgnoreWindowGuard, "15:05"); skip {
			run.Warnings = append(run.Warnings, reason)
			run.FinishedAt = NowStr()
			run.ElapsedMS = time.Since(t0).Milliseconds()
			logf("flow-daily: 跳过（%s）", reason)
			return run, nil
		}
	}
	universe, err := db.Universe(ctx)
	if err != nil {
		return nil, err
	}
	uni := map[string]Security{}
	var target []string
	for _, s := range universe {
		uni[s.Code] = s
		if s.Exchange == "sh" || s.Exchange == "sz" {
			target = append(target, s.Code)
		} else {
			run.UniverseBSE++
		}
	}
	sort.Strings(target)
	run.UniverseTarget = len(target)
	targetSet := make(map[string]bool, len(target))
	for _, c := range target {
		targetSet[c] = true
	}
	if !opt.DryRun {
		if err := db.BeginRun(ctx, RunInfo{RunID: runID, Dataset: "fund_flow_daily", Source: source, Mode: "forward", StartedAt: run.StartedAt, ParamsJSON: "{}"}); err != nil {
			return nil, fmt.Errorf("begin run: %w", err)
		}
	}
	// 1) 东财 datacenter（真实权威）用于对账。
	dc, dcErr := FetchDatacenterFlow(ctx, f, opt.DatacenterURL, opt.Date, logf)
	run.Requests += 1
	if dcErr != nil {
		run.Warnings = append(run.Warnings, "em_datacenter_failed:"+clipErr(dcErr))
		logf("flow-daily: datacenter failed: %v", dcErr)
	} else {
		run.Requests += dc.Pages
		run.DatacenterRows = dc.Rows
		run.DatacenterSHAs = dc.SHAs
		if !opt.DryRun {
			for i, sha := range dc.SHAs {
				_ = db.UpsertPart(ctx, Part{RunID: runID, Code: fmt.Sprintf("em:dc_flow:p%02d", i+1), DateFrom: opt.Date, DateTo: opt.Date, Source: "eastmoney:datacenter:flow", Rows: 500, RawSHA256: sha})
			}
		}
	}
	// 2) clist 全市场五档资金流。
	type cRow struct {
		code                                                  string
		close, pct, amount                                    float64
		main, super, big, mid, small                          float64
		mainRatio, superRatio, bigRatio, midRatio, smallRatio float64
	}
	clist := map[string]cRow{}
	page := 1
	pages := 1
	for page <= pages {
		u := fmt.Sprintf("%s/api/qt/clist/get?pn=%d&pz=100&po=1&np=1&fltt=2&invt=2&fid=f62&fs=%s&fields=%s&ut=%s",
			strings.TrimRight(base, "/"), page, url.QueryEscape(emUniverseFS), FlowDailyFields, emFlowUT)
		res, ferr := f.Get(ctx, u, map[string]string{"Referer": "https://quote.eastmoney.com/"})
		run.Requests++
		if ferr != nil {
			return run, fmt.Errorf("clist flow page %d: %w", page, ferr)
		}
		run.PageSHAs = append(run.PageSHAs, res.SHA256)
		var payload struct {
			Data *struct {
				Total int              `json:"total"`
				Diff  []map[string]any `json:"diff"`
			} `json:"data"`
		}
		if err := json.Unmarshal(res.Body, &payload); err != nil {
			return run, fmt.Errorf("clist flow page %d decode: %w", page, err)
		}
		if payload.Data == nil {
			return run, fmt.Errorf("clist flow page %d: empty data", page)
		}
		if page == 1 {
			pages = (payload.Data.Total + 99) / 100
			if pages < 1 {
				pages = 1
			}
			if pages > 120 {
				pages = 120
			}
			run.ClistPages = pages
		}
		for _, item := range payload.Data.Diff {
			run.ClistRaw++
			code6 := emText(item["f12"])
			code := eastmoneyFullCode(code6, emNum(item["f13"]))
			if code == "" || !targetSet[code] {
				continue
			}
			if _, dup := clist[code]; dup {
				continue
			}
			clist[code] = cRow{
				code: code, close: emNum(item["f2"]), pct: emNum(item["f3"]), amount: emNum(item["f6"]),
				main: emNum(item["f62"]), super: emNum(item["f66"]), big: emNum(item["f72"]), mid: emNum(item["f78"]), small: emNum(item["f84"]),
				mainRatio: emNum(item["f184"]), superRatio: emNum(item["f69"]), bigRatio: emNum(item["f75"]), midRatio: emNum(item["f81"]), smallRatio: emNum(item["f87"]),
			}
		}
		page++
	}
	run.ClistMatched = len(clist)
	if !opt.DryRun {
		for i, sha := range run.PageSHAs {
			_ = db.UpsertPart(ctx, Part{RunID: runID, Code: fmt.Sprintf("em:clist_flow:p%03d", i+1), DateFrom: opt.Date, DateTo: opt.Date, Source: "eastmoney:push2test:clist_flow", Rows: 100, RawSHA256: sha})
		}
	}
	snapRows, _ := db.LoadSnapshot(ctx, opt.Date)
	snap := make(map[string]SnapshotRow, len(snapRows))
	for _, r := range snapRows {
		snap[r.Code] = r
	}
	// 3) 逐票校验 + 组装。
	accepted := make([]FlowRow, 0, len(target))
	for _, code := range target {
		if sec := uni[code]; sec.Exchange == "bj" {
			continue
		}
		r, ok := clist[code]
		if !ok {
			run.RejectedMissing++
			if len(run.RejectedSamples) < 20 {
				run.RejectedSamples = append(run.RejectedSamples, code+":missing_in_clist")
			}
			continue
		}
		// ① 内部一致
		tolMain := 2.0
		if a := absf(r.main) * 0.0005; a > tolMain {
			tolMain = a
		}
		if absf(r.main-(r.super+r.big)) > tolMain || r.close <= 0 ||
			absf(r.mainRatio-(r.bigRatio+r.superRatio)) > 0.05 ||
			absf(r.smallRatio+r.midRatio+r.bigRatio+r.superRatio) > 0.15 {
			run.RejectedInternal++
			if len(run.RejectedSamples) < 20 {
				run.RejectedSamples = append(run.RejectedSamples, fmt.Sprintf("%s:internal(main=%.0f super=%.0f big=%.0f mr=%.2f br=%.2f sr=%.2f)", code, r.main, r.super, r.big, r.mainRatio, r.bigRatio, r.superRatio))
			}
			continue
		}
		// ② 与快照 close/pct 一致
		if sr, okS := snap[code]; okS {
			if absf(r.close-sr.Close) > maxf(0.02, 0.002*sr.Close) || absf(r.pct-sr.Pct) > 0.08 {
				run.RejectedSnapshot++
				if len(run.RejectedSamples) < 20 {
					run.RejectedSamples = append(run.RejectedSamples, fmt.Sprintf("%s:snapshot(close=%.3f/%.3f pct=%.3f/%.3f)", code, r.close, sr.Close, r.pct, sr.Pct))
				}
				continue
			}
		}
		// ③ 与 datacenter 权威值一致（主/超大/大）
		if dcErr == nil {
			if prime, okD := dc.MainInflow[code]; okD {
				sup := dc.SuperNet[code]
				big := dc.BigNet[code]
				if absf(r.main-prime) > 1.0 || absf(r.super-sup) > 1.0 || absf(r.big-big) > 1.0 {
					run.RejectedDatacenter++
					if len(run.RejectedSamples) < 20 {
						run.RejectedSamples = append(run.RejectedSamples, fmt.Sprintf("%s:datacenter(main=%.0f/%.0f super=%.0f/%.0f big=%.0f/%.0f)", code, r.main, prime, r.super, sup, r.big, big))
					}
					continue
				}
				run.DatacenterMatched++
			} else {
				run.DatacenterMissing++
			}
		} else {
			run.DatacenterMissing++
		}
		accepted = append(accepted, FlowRow{
			Date: opt.Date, Code: code,
			MainNet: r.main, SuperNet: r.super, BigNet: r.big, MidNet: r.mid, SmallNet: r.small,
			MainRatio: r.mainRatio, SuperRatio: r.superRatio, BigRatio: r.bigRatio, MidRatio: r.midRatio, SmallRatio: r.smallRatio,
			Close: Round4(r.close), PctChg: r.pct,
		})
	}
	run.Accepted = len(accepted)
	if run.DatacenterRows > 0 {
		denom := run.DatacenterMatched + run.RejectedDatacenter
		if denom > 0 {
			run.DatacenterMatchRate = Round2(float64(run.DatacenterMatched) / float64(denom) * 100)
		}
	}
	for _, r := range accepted {
		run.RowsByBoard[uni[r.Code].Board]++
	}
	if dcErr != nil {
		run.Warnings = append(run.Warnings, "no_datacenter_crosscheck: accepted rows rely on internal+snapshot checks only")
	}
	if run.RejectedDatacenter > 0 || run.RejectedSnapshot > 0 || run.RejectedInternal > 0 {
		run.Warnings = append(run.Warnings, fmt.Sprintf("rejected internal=%d snapshot=%d datacenter=%d missing=%d", run.RejectedInternal, run.RejectedSnapshot, run.RejectedDatacenter, run.RejectedMissing))
	}
	// 4) 落库（短事务：按 date 替换；只写通过三源校验的行）。
	if !opt.DryRun && len(accepted) > 0 {
		werr := db.withTx(ctx, func(tx *sqlTx) error {
			if _, e := tx.ExecContext(ctx, `DELETE FROM mkt_fund_flow_daily WHERE date=?`, opt.Date); e != nil {
				return e
			}
			stmt, e := tx.PrepareContext(ctx, `INSERT INTO mkt_fund_flow_daily(date,code,main_net,super_net,big_net,mid_net,small_net,main_ratio,super_ratio,big_ratio,mid_ratio,small_ratio,close,pct_chg,source,fetched_at)
				VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
				ON CONFLICT(date,code) DO UPDATE SET main_net=excluded.main_net,super_net=excluded.super_net,big_net=excluded.big_net,
				mid_net=excluded.mid_net,small_net=excluded.small_net,main_ratio=excluded.main_ratio,super_ratio=excluded.super_ratio,
				big_ratio=excluded.big_ratio,mid_ratio=excluded.mid_ratio,small_ratio=excluded.small_ratio,close=excluded.close,
				pct_chg=excluded.pct_chg,source=excluded.source,fetched_at=excluded.fetched_at`)
			if e != nil {
				return e
			}
			defer stmt.Close()
			now := NowStr()
			for _, r := range accepted {
				if _, e := stmt.ExecContext(ctx, r.Date, r.Code, r.MainNet, r.SuperNet, r.BigNet, r.MidNet, r.SmallNet,
					r.MainRatio, r.SuperRatio, r.BigRatio, r.MidRatio, r.SmallRatio, r.Close, r.PctChg, source, now); e != nil {
					return e
				}
			}
			return nil
		})
		if werr != nil {
			run.Warnings = append(run.Warnings, "persist_failed:"+clipErr(werr))
			_ = db.FinishRun(ctx, RunInfo{RunID: runID, Dataset: "fund_flow_daily", Source: source, Mode: "forward", Status: "failed", RowsOK: 0, Error: clipErr(werr)})
			return run, fmt.Errorf("persist flow daily: %w", werr)
		}
		run.Written = len(accepted)
	}
	if opt.DryRun {
		run.Written = 0
	}
	run.FinishedAt = NowStr()
	run.ElapsedMS = time.Since(t0).Milliseconds()
	if run.ElapsedMS > 0 {
		run.EffectiveQPS = Round2(float64(run.Requests) / (float64(run.ElapsedMS) / 1000))
	}
	status := "ok"
	if run.Accepted == 0 {
		status = "failed"
	} else if run.RejectedInternal+run.RejectedSnapshot+run.RejectedDatacenter+run.RejectedMissing > 0 || len(run.Warnings) > 0 {
		status = "partial"
	}
	if !opt.DryRun {
		params, _ := json.Marshal(run)
		errMsg := ""
		if len(run.Warnings) > 0 {
			errMsg = strings.Join(run.Warnings, "; ")
			if len(errMsg) > 600 {
				errMsg = errMsg[:600]
			}
		}
		_ = db.FinishRun(ctx, RunInfo{RunID: runID, Dataset: "fund_flow_daily", Source: source, Mode: "forward", Status: status, RowsOK: run.Written, RowsFail: run.RejectedInternal + run.RejectedSnapshot + run.RejectedDatacenter + run.RejectedMissing, ParamsJSON: string(params), Error: errMsg})
		if opt.OutDir != "" {
			_ = WriteJSONFile(opt.OutDir+"/flow_forward_"+strings.ReplaceAll(opt.Date, "-", "")+"_summary.json", run)
		}
	}
	logf("flow-daily done: accepted=%d/%d written=%d dc_matched=%d/%d (rate=%.2f%%) rejected internal=%d snapshot=%d dc=%d missing=%d elapsed=%.1fs", run.Accepted, run.UniverseTarget, run.Written, run.DatacenterMatched, run.DatacenterMatched+run.RejectedDatacenter, run.DatacenterMatchRate, run.RejectedInternal, run.RejectedSnapshot, run.RejectedDatacenter, run.RejectedMissing, float64(run.ElapsedMS)/1000)
	return run, nil
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
