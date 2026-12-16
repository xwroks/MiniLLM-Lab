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

// AuctionOptions 是集合竞价采样参数（前向-only；12-17 09:15–09:30 首次真实验证）。
type AuctionOptions struct {
	DB           *DB
	OutDir       string
	Date         string
	Mode         string // live | open-fallback
	PoolLimit    int
	Times        []string // 默认 09:20,09:23,09:25
	TS           string   // 单次/探针：直接指定 ts（HH:MM 或 HH:MM:SS）
	AllowOutside bool
	DryRun       bool
	Force        bool
	QPS          float64
	MaxAttempts  int
	EMBaseURL    string
	SinaBaseURL  string
	Logf         func(format string, args ...any)
}

// AuctionRow 是 mkt_auction_snapshot 一行。
type AuctionRow struct {
	Date       string  `json:"date"`
	Code       string  `json:"code"`
	TS         string  `json:"ts"`
	Phase      string  `json:"phase"`
	Price      float64 `json:"price"`
	MatchedVol float64 `json:"matched_vol"`
	MatchedAmt float64 `json:"matched_amt"`
	Source     string  `json:"source"`
	FetchedAt  string  `json:"fetched_at"`
}

// AuctionRun 是竞价采集汇总。
type AuctionRun struct {
	RunID        string         `json:"run_id"`
	Date         string         `json:"date"`
	Mode         string         `json:"mode"`
	Source       string         `json:"source"`
	StartedAt    string         `json:"started_at"`
	FinishedAt   string         `json:"finished_at"`
	ElapsedMS    int64          `json:"elapsed_ms"`
	PoolSize     int            `json:"pool_size"`
	PoolRefDate  string         `json:"pool_ref_date"`
	Samples      int            `json:"samples"`
	SamplesOK    int            `json:"samples_ok"`
	RowsTotal    int            `json:"rows_total"`
	ValidPrice   int            `json:"rows_valid_price"`
	PositiveVol  int            `json:"rows_positive_matched_vol"`
	Requests     int            `json:"requests"`
	Warnings     []string       `json:"warnings"`
	DryRun       bool           `json:"dry_run"`
	PhaseNote    string         `json:"phase_note"`
	SampleRows   []AuctionRow   `json:"sample_rows,omitempty"`
	AuctionProbe map[string]any `json:"auction_source_probe,omitempty"`
}

const auctionSourceLive = "eastmoney:push2test:ulist:candidate"
const auctionSourceFallback = "derived:open_price"

// SelectAuctionPool 选取竞价采样池：优先使用 date 之前最近交易日快照成交额前 N（沪深，剔除停牌）。
// 若之前无快照（例如 T0 当日收盘后探针），退化为使用 <= date 的最近快照。
func SelectAuctionPool(ctx context.Context, db *DB, date string, limit int) ([]PoolStock, string, error) {
	if limit <= 0 {
		limit = 800
	}
	var refDate string
	err := db.SQL.QueryRowContext(ctx, `SELECT MAX(date) FROM mkt_market_snapshot WHERE date < ?`, date).Scan(&refDate)
	if err != nil || refDate == "" {
		_ = db.SQL.QueryRowContext(ctx, `SELECT MAX(date) FROM mkt_market_snapshot WHERE date <= ?`, date).Scan(&refDate)
	}
	if refDate == "" {
		return nil, "", fmt.Errorf("no mkt_market_snapshot available for pool (date=%s)", date)
	}
	snap, err := db.LoadSnapshot(ctx, refDate)
	if err != nil {
		return nil, refDate, err
	}
	uni, err := db.Universe(ctx)
	if err != nil {
		return nil, refDate, err
	}
	board := map[string]string{}
	for _, s := range uni {
		board[s.Code] = s.Board
	}
	cands := make([]PoolStock, 0, len(snap))
	for _, r := range snap {
		if r.IsHalt || r.Volume <= 0 || r.Amount <= 0 || r.Open <= 0 {
			continue
		}
		if r.Code[:2] != "sh" && r.Code[:2] != "sz" {
			continue
		}
		cands = append(cands, PoolStock{Code: r.Code, Name: r.Name, Board: board[r.Code], Amount: r.Amount, Pct: r.Pct})
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].Amount != cands[j].Amount {
			return cands[i].Amount > cands[j].Amount
		}
		return cands[i].Code < cands[j].Code
	})
	if len(cands) > limit {
		cands = cands[:limit]
	}
	for i := range cands {
		cands[i].Rank = i + 1
	}
	return cands, refDate, nil
}

// FetchAuctionQuotes 用东财 ulist 批量拉取竞价参考价/匹配量/匹配额（每批 50 只，池内 800 只≈16 请求）。
// 字段：f2 竞价参考价/最新价、f5 匹配量(手)、f6 匹配额(元)、f17 开盘价、f18 昨收。
// 注意：竞价时段语义（09:15–09:25 f2/f5/f6 是否为竞价匹配值）在本机 16:xx 无法验证，
// 需 2026-12-17 09:20 首次实采验证；未验证前 source 标 candidate。
func FetchAuctionQuotes(ctx context.Context, f *Fetcher, baseURL string, codes []string, universe map[string]Security) (map[string]QuoteRow, int, int, []string, error) {
	if baseURL == "" {
		baseURL = defaultEMClistBase
	}
	out := make(map[string]QuoteRow, len(codes))
	requests := 0
	var shas []string
	var warnings []string
	const batch = 50
	for i := 0; i < len(codes); i += batch {
		end := i + batch
		if end > len(codes) {
			end = len(codes)
		}
		b := codes[i:end]
		secids := make([]string, 0, len(b))
		for _, c := range b {
			if sid := emSecid(c); sid != "" {
				secids = append(secids, sid)
			}
		}
		if len(secids) == 0 {
			continue
		}
		q := url.Values{}
		q.Set("fltt", "2")
		q.Set("invt", "2")
		q.Set("secids", strings.Join(secids, ","))
		q.Set("fields", "f2,f5,f6,f12,f13,f14,f17,f18")
		q.Set("ut", emFlowUT)
		u := joinURL(baseURL, "/api/qt/ulist.np/get?"+q.Encode())
		res, err := f.Get(ctx, u, map[string]string{"Referer": "https://quote.eastmoney.com/"})
		requests++
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("batch %d: %s", i/batch+1, clipErr(err)))
			continue
		}
		shas = append(shas, res.SHA256)
		var payload struct {
			Data *struct {
				Diff []map[string]any `json:"diff"`
			} `json:"data"`
		}
		if err := json.Unmarshal(res.Body, &payload); err != nil {
			warnings = append(warnings, fmt.Sprintf("batch %d decode: %s", i/batch+1, clipErr(err)))
			continue
		}
		if payload.Data == nil {
			warnings = append(warnings, fmt.Sprintf("batch %d: empty data", i/batch+1))
			continue
		}
		for _, item := range payload.Data.Diff {
			code := eastmoneyFullCode(emText(item["f12"]), emNum(item["f13"]))
			if code == "" {
				continue
			}
			if _, ok := universe[code]; !ok {
				continue
			}
			out[code] = QuoteRow{
				Code: code, Name: emText(item["f14"]),
				Price: emNum(item["f2"]), Open: emNum(item["f17"]), PrevClose: emNum(item["f18"]),
				Volume: emNum(item["f5"]) * 100, Amount: emNum(item["f6"]),
			}
		}
	}
	return out, requests, 0, warnings, nil
}

func auctionPhase(ts string) string {
	hm := ts
	if len(hm) > 5 {
		hm = hm[:5]
	}
	switch {
	case hm < "09:20":
		return "pre_open"
	case hm < "09:25":
		return "call_auction"
	case hm < "09:30":
		return "post_auction"
	default:
		return "open"
	}
}

// CollectAuction 运行集合竞价采样（live：09:20/09:23/09:25 池内 800 只；open-fallback：09:30 开盘价兜底）。
func CollectAuction(ctx context.Context, opt AuctionOptions) (*AuctionRun, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("CollectAuction: nil db")
	}
	db := opt.DB
	logf := opt.Logf
	if logf == nil {
		logf = func(format string, args ...any) { log.Printf("[forwarddata] "+format, args...) }
	}
	if opt.Date == "" {
		opt.Date = TodayCST()
	}
	if opt.Mode == "" {
		opt.Mode = "live"
	}
	if opt.Mode != "live" && opt.Mode != "open-fallback" {
		return nil, fmt.Errorf("invalid auction mode %q", opt.Mode)
	}
	runID := "fwd-auction-" + strings.ReplaceAll(opt.Date, "-", "")
	run := &AuctionRun{
		RunID: runID, Date: opt.Date, Mode: opt.Mode, StartedAt: NowStr(),
		Warnings: []string{}, DryRun: opt.DryRun,
		PhaseNote: "live=09:15–09:30 竞价采样（东财 ulist 竞价语义待 12-17 09:20 实采验证）；open-fallback=仅记录 09:30 开盘价，标注无竞价数据",
	}
	t0 := time.Now()
	td, err := db.TradingDay(ctx, opt.Date)
	if err != nil {
		return nil, err
	}
	if !td.IsOpen {
		run.Source = "skipped"
		run.Warnings = append(run.Warnings, "non_trading_day:"+opt.Date+":"+td.Note)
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
	qps, _, err := NormalizeQPSWorkers(opt.QPS, 1)
	if err != nil {
		return nil, err
	}
	f, err := NewFetcher(qps, opt.MaxAttempts)
	if err != nil {
		return nil, err
	}
	f.Logf = logf
	emBase := opt.EMBaseURL
	if emBase == "" {
		emBase = defaultEMClistBase
	}
	sinaBase := opt.SinaBaseURL
	if sinaBase == "" {
		sinaBase = defaultSinaListBase
	}
	pool, refDate, perr := SelectAuctionPool(ctx, db, opt.Date, opt.PoolLimit)
	if perr != nil {
		return nil, perr
	}
	run.PoolSize, run.PoolRefDate = len(pool), refDate
	codes := make([]string, 0, len(pool))
	for _, p := range pool {
		codes = append(codes, p.Code)
	}
	if len(codes) == 0 {
		return nil, fmt.Errorf("auction pool empty")
	}

	if opt.Mode == "open-fallback" {
		// 已有 live 竞价行时默认不覆盖。
		var existing int
		_ = db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM mkt_auction_snapshot WHERE date=? AND phase<>'open_fallback'`, opt.Date).Scan(&existing)
		if existing > 0 && !opt.Force {
			run.Mode = "open_fallback_skipped_existing"
			run.Source = "existing_live_rows"
			run.Warnings = append(run.Warnings, fmt.Sprintf("skip: %d live auction rows already exist (use --force to override fallback rows only)", existing))
			run.FinishedAt = NowStr()
			return run, nil
		}
		qrows, mf, ferr := FetchEastmoneyMarket(ctx, f, emBase, uni, nil)
		source := mf.Source
		run.Requests += mf.Requests
		if ferr != nil || len(qrows) < len(uni)*8/10 {
			run.Warnings = append(run.Warnings, "eastmoney_market_failed:"+clipErr(ferr))
			srows, smf, serr := FetchSinaMarket(ctx, f, sinaBase, uni, nil)
			if serr != nil {
				return run, fmt.Errorf("open-fallback market fetch failed: eastmoney=%v sina=%v", ferr, serr)
			}
			qrows, mf = srows, smf
			source = mf.Source
			run.Requests += smf.Requests
		}
		qmap := make(map[string]QuoteRow, len(qrows))
		for _, r := range qrows {
			qmap[r.Code] = r
		}
		fetchedAt := NowStr()
		rows := make([]AuctionRow, 0, len(codes))
		for _, c := range codes {
			r, ok := qmap[c]
			if !ok || r.Open <= 0 {
				continue
			}
			rows = append(rows, AuctionRow{
				Date: opt.Date, Code: c, TS: "09:30:00", Phase: "open_fallback",
				Price: Round2(r.Open), MatchedVol: 0, MatchedAmt: 0,
				Source: auctionSourceFallback + ":" + source, FetchedAt: fetchedAt,
			})
		}
		run.Source = auctionSourceFallback + ":" + source
		run.Samples, run.SamplesOK = 1, 1
		run.RowsTotal = len(rows)
		for _, r := range rows {
			if r.Price > 0 {
				run.ValidPrice++
			}
		}
		if !opt.DryRun {
			if !opt.DryRun {
				if err := db.BeginRun(ctx, RunInfo{RunID: runID, Dataset: "auction_snapshot", Source: run.Source, Mode: "forward", StartedAt: run.StartedAt, ParamsJSON: "{}"}); err != nil {
					return nil, err
				}
			}
			werr := db.withTx(ctx, func(tx *sqlTx) error {
				if _, e := tx.ExecContext(ctx, `DELETE FROM mkt_auction_snapshot WHERE date=? AND phase='open_fallback'`, opt.Date); e != nil {
					return e
				}
				stmt, e := tx.PrepareContext(ctx, `INSERT INTO mkt_auction_snapshot(date,code,ts,phase,price,matched_vol,matched_amt,source,fetched_at)
					VALUES(?,?,?,?,?,?,?,?,?)
					ON CONFLICT(date,code,ts) DO UPDATE SET phase=excluded.phase,price=excluded.price,matched_vol=excluded.matched_vol,
					matched_amt=excluded.matched_amt,source=excluded.source,fetched_at=excluded.fetched_at`)
				if e != nil {
					return e
				}
				defer stmt.Close()
				for _, r := range rows {
					if _, e := stmt.ExecContext(ctx, r.Date, r.Code, r.TS, r.Phase, r.Price, r.MatchedVol, r.MatchedAmt, r.Source, r.FetchedAt); e != nil {
						return e
					}
				}
				return nil
			})
			if werr != nil {
				_ = db.FinishRun(ctx, RunInfo{RunID: runID, Dataset: "auction_snapshot", Source: run.Source, Mode: "forward", Status: "failed", Error: werr.Error()})
				return run, werr
			}
			params, _ := json.Marshal(run)
			_ = db.FinishRun(ctx, RunInfo{RunID: runID, Dataset: "auction_snapshot", Source: run.Source, Mode: "forward", Status: "ok", RowsOK: len(rows), ParamsJSON: string(params)})
			if opt.OutDir != "" {
				_ = WriteJSONFile(opt.OutDir+"/auction_"+strings.ReplaceAll(opt.Date, "-", "")+"_summary.json", run)
			}
		}
		run.FinishedAt = NowStr()
		run.ElapsedMS = time.Since(t0).Milliseconds()
		logf("auction fallback: rows=%d valid=%d source=%s", len(rows), run.ValidPrice, run.Source)
		return run, nil
	}

	// live 模式：按 times 采样（默认 09:20/09:23/09:25）。TS 指定时单次采样（探针/测试）。
	times := opt.Times
	if opt.TS != "" {
		times = []string{opt.TS}
	}
	if len(times) == 0 {
		times = []string{"09:20", "09:23", "09:25"}
	}
	run.Source = auctionSourceLive
	if !opt.DryRun {
		if err := db.BeginRun(ctx, RunInfo{RunID: runID, Dataset: "auction_snapshot", Source: run.Source, Mode: "forward", StartedAt: run.StartedAt, ParamsJSON: "{}"}); err != nil {
			return nil, err
		}
	}
	existingLive := 0
	_ = db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM mkt_auction_snapshot WHERE date=? AND phase<>'open_fallback'`, opt.Date).Scan(&existingLive)
	if existingLive > 0 && !opt.Force && opt.TS == "" {
		run.Warnings = append(run.Warnings, fmt.Sprintf("existing_live_rows=%d (idempotent upsert; 同一 ts 覆盖)", existingLive))
	}
	for _, t := range times {
		ts := t
		if len(ts) == 5 {
			ts += ":00"
		}
		now := NowCST()
		hm := now.Format("15:04")
		if opt.TS == "" {
			// 真实采样：等待到目标时刻；过窗（>90s）跳过。
			tgt, perr := time.ParseInLocation("2006-01-02 15:04", opt.Date+" "+t, cst)
			if perr == nil {
				if now.After(tgt.Add(90 * time.Second)) {
					run.Warnings = append(run.Warnings, "time_missed:"+t)
					continue
				}
				if wait := time.Until(tgt); wait > 0 {
					timer := time.NewTimer(wait)
					select {
					case <-ctx.Done():
						timer.Stop()
						return run, ctx.Err()
					case <-timer.C:
					}
				}
			}
		} else if !opt.DryRun && !opt.AllowOutside && (hm < "09:15" || hm > "09:30") {
			run.Warnings = append(run.Warnings, "outside_auction_window:"+hm)
			continue
		}
		quotes, requests, _, warns, ferr := FetchAuctionQuotes(ctx, f, emBase, codes, uni)
		run.Requests += requests
		run.Warnings = append(run.Warnings, warns...)
		if ferr != nil {
			run.Warnings = append(run.Warnings, "auction_fetch_failed:"+clipErr(ferr))
			continue
		}
		phase := auctionPhase(ts)
		if opt.TS != "" && (hm < "09:15" || hm > "09:30") {
			phase = "probe_outside_session"
		}
		fetchedAt := NowStr()
		rows := make([]AuctionRow, 0, len(codes))
		for _, c := range codes {
			r, ok := quotes[c]
			if !ok || r.Price <= 0 {
				continue
			}
			rows = append(rows, AuctionRow{
				Date: opt.Date, Code: c, TS: ts, Phase: phase,
				Price: Round4(r.Price), MatchedVol: r.Volume, MatchedAmt: r.Amount,
				Source: auctionSourceLive, FetchedAt: fetchedAt,
			})
		}
		run.Samples++
		if len(rows) > 0 {
			run.SamplesOK++
		}
		run.RowsTotal += len(rows)
		for _, r := range rows {
			if r.Price > 0 {
				run.ValidPrice++
			}
			if r.MatchedVol > 0 {
				run.PositiveVol++
			}
		}
		if len(run.SampleRows) < 5 && len(rows) > 0 {
			run.SampleRows = append(run.SampleRows, rows[0])
		}
		if opt.DryRun {
			logf("auction DRY-RUN ts=%s phase=%s rows=%d valid=%d posvol=%d source=%s", ts, phase, len(rows), run.ValidPrice, run.PositiveVol, run.Source)
			continue
		}
		werr := db.withTx(ctx, func(tx *sqlTx) error {
			stmt, e := tx.PrepareContext(ctx, `INSERT INTO mkt_auction_snapshot(date,code,ts,phase,price,matched_vol,matched_amt,source,fetched_at)
				VALUES(?,?,?,?,?,?,?,?,?)
				ON CONFLICT(date,code,ts) DO UPDATE SET phase=excluded.phase,price=excluded.price,matched_vol=excluded.matched_vol,
				matched_amt=excluded.matched_amt,source=excluded.source,fetched_at=excluded.fetched_at`)
			if e != nil {
				return e
			}
			defer stmt.Close()
			for _, r := range rows {
				if _, e := stmt.ExecContext(ctx, r.Date, r.Code, r.TS, r.Phase, r.Price, r.MatchedVol, r.MatchedAmt, r.Source, r.FetchedAt); e != nil {
					return e
				}
			}
			return nil
		})
		if werr != nil {
			run.Warnings = append(run.Warnings, "persist_failed:"+clipErr(werr))
			continue
		}
		logf("auction sample ts=%s phase=%s rows=%d valid_price=%d positive_vol=%d", ts, phase, len(rows), run.ValidPrice, run.PositiveVol)
	}
	run.FinishedAt = NowStr()
	run.ElapsedMS = time.Since(t0).Milliseconds()
	status := "ok"
	if run.SamplesOK == 0 {
		status = "failed"
	} else if run.SamplesOK < run.Samples || len(run.Warnings) > 0 {
		status = "partial"
	}
	if run.Mode == "live" {
		run.AuctionProbe = map[string]any{
			"verified_in_auction_window": false,
			"note":                       "本机 16:xx 仅验证 ulist 可达（非竞价时段）；f2/f5/f6 竞价语义需 2026-12-17 09:20–09:25 首次实采确认；若无效自动走 open-fallback",
		}
	}
	if !opt.DryRun {
		params, _ := json.Marshal(run)
		_ = db.FinishRun(ctx, RunInfo{RunID: runID, Dataset: "auction_snapshot", Source: run.Source, Mode: "forward", Status: status, RowsOK: run.RowsTotal, RowsFail: run.Samples - run.SamplesOK, ParamsJSON: string(params), Error: strings.Join(run.Warnings, "; ")})
		if opt.OutDir != "" {
			_ = WriteJSONFile(opt.OutDir+"/auction_"+strings.ReplaceAll(opt.Date, "-", "")+"_summary.json", run)
		}
	}
	logf("auction live done: samples_ok=%d/%d rows=%d valid_price=%d positive_vol=%d elapsed=%.1fs", run.SamplesOK, run.Samples, run.RowsTotal, run.ValidPrice, run.PositiveVol, float64(run.ElapsedMS)/1000)
	return run, nil
}

// 占位，避免 sort 未使用（pool 排序在本文件使用 sort.SliceStable）。
var _ = sort.Strings
