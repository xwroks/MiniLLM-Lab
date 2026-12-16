package forwarddata

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// 腾讯分钟线两个等价主机：ifzq.gtimg.cn 为主（2026-12-16 实测 web.ifzq 在约 400 次请求后被 501 限流，
	// 同数据 ifzq.gtimg.cn 仍可用）；web.ifzq 为回退。
	defaultTencentMinuteURL         = "https://ifzq.gtimg.cn/appstock/app/minute/query"
	defaultTencentMinuteFallbackURL = "https://web.ifzq.gtimg.cn/appstock/app/minute/query"
	tencentReferer                  = "http://finance.qq.com"
)

// MinuteBar 是 mkt_minute_bar 一行（period_min=1）。
type MinuteBar struct {
	Code      string  `json:"code"`
	TradeDate string  `json:"trade_date"`
	BarTime   string  `json:"bar_time"` // HH:MM
	PeriodMin int     `json:"period_min"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    float64 `json:"volume"` // 股
	Amount    float64 `json:"amount"` // 元
	Source    string  `json:"source"`
	FetchedAt string  `json:"fetched_at"`
}

// MinuteParseStats 是单票分钟解析统计。
type MinuteParseStats struct {
	RawRows     int  `json:"raw_rows"`
	Bars        int  `json:"bars"`
	Skipped     int  `json:"skipped"`
	AfterHours  int  `json:"after_hours_dropped"`
	ZeroVolBars int  `json:"zero_volume_bars"`
	Anomalies   int  `json:"anomalies"`
	HasAmount   bool `json:"has_amount"`
}

// ParseTencentMinute 解析腾讯当日分钟线（minute/query）。
// 原始行："HHMM price cum_volume(手) cum_amount(元)"，价格为该分钟末价；09:30 起、无竞价。
// 仅保留连续竞价时段 09:30–11:30 / 13:00–15:00（剔除 15:06–15:30 盘后固定价格交易行）。
// 1 分钟 OHLC 近似口径：首根 open=close=price；其后 open=前收，high=max(open,close)，low=min(open,close)；
// 成交量=累计量差分×100（手→股）；成交额=累计额差分。与 pkg/source/tencent.go 保持一致。
func ParseTencentMinute(raw []byte, code, wantDate string) (string, []MinuteBar, MinuteParseStats, error) {
	var st MinuteParseStats
	var payload struct {
		Code int `json:"code"`
		Data map[string]struct {
			Data struct {
				Data []string `json:"data"`
				Date string   `json:"date"`
			} `json:"data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", nil, st, fmt.Errorf("tencent minute decode: %w", err)
	}
	entry, ok := payload.Data[code]
	if !ok {
		for _, v := range payload.Data {
			entry, ok = v, true
			break
		}
	}
	if !ok || len(entry.Data.Data) == 0 {
		return "", nil, st, fmt.Errorf("tencent minute empty for %s", code)
	}
	rawDate := strings.TrimSpace(entry.Data.Date)
	tradeDate := ""
	if len(rawDate) == 8 {
		tradeDate = rawDate[:4] + "-" + rawDate[4:6] + "-" + rawDate[6:8]
	}
	if tradeDate == "" {
		return "", nil, st, fmt.Errorf("tencent minute missing date for %s", code)
	}
	st.RawRows = len(entry.Data.Data)
	if wantDate != "" && tradeDate != wantDate {
		return tradeDate, nil, st, fmt.Errorf("tencent minute date mismatch: got %s want %s", tradeDate, wantDate)
	}
	bars := make([]MinuteBar, 0, 242)
	prevClose := 0.0
	prevCumVol := 0.0
	prevCumAmt := 0.0
	for _, row := range entry.Data.Data {
		fields := strings.Fields(strings.TrimSpace(row))
		if len(fields) < 3 || len(fields[0]) != 4 {
			st.Skipped++
			continue
		}
		hhmm := fields[0]
		if !inRegularSession(hhmm) {
			st.AfterHours++
			continue
		}
		price, perr := strconv.ParseFloat(fields[1], 64)
		cumVolHands, verr := strconv.ParseFloat(fields[2], 64)
		if perr != nil || verr != nil || price <= 0 {
			st.Skipped++
			continue
		}
		cumAmt := 0.0
		hasAmt := false
		if len(fields) >= 4 {
			if v, aerr := strconv.ParseFloat(fields[3], 64); aerr == nil {
				cumAmt = v
				hasAmt = true
				st.HasAmount = true
			}
		}
		barTime := hhmm[:2] + ":" + hhmm[2:]
		var open, high, low float64
		var vol, amt float64
		if len(bars) == 0 {
			open = price
			high, low = price, price
			vol = cumVolHands * 100
			amt = cumAmt
		} else {
			open = prevClose
			high, low = open, open
			if price > high {
				high = price
			}
			if price < low {
				low = price
			}
			vol = (cumVolHands - prevCumVol) * 100
			if vol < 0 {
				st.Anomalies++
				vol = 0
			}
			if hasAmt {
				amt = cumAmt - prevCumAmt
				if amt < 0 {
					st.Anomalies++
					amt = 0
				}
			}
		}
		if vol <= 0 {
			st.ZeroVolBars++
		}
		bars = append(bars, MinuteBar{
			Code: code, TradeDate: tradeDate, BarTime: barTime, PeriodMin: 1,
			Open: Round4(open), High: Round4(high), Low: Round4(low), Close: Round4(price),
			Volume: vol, Amount: Round2(amt), Source: "tencent:minute", FetchedAt: NowStr(),
		})
		prevClose, prevCumVol, prevCumAmt = price, cumVolHands, cumAmt
	}
	st.Bars = len(bars)
	if len(bars) == 0 {
		return tradeDate, nil, st, fmt.Errorf("tencent minute no regular-session bar for %s", code)
	}
	return tradeDate, bars, st, nil
}

// inRegularSession 判断 HHMM 是否属于 09:30–11:30 / 13:00–15:00。
func inRegularSession(hhmm string) bool {
	if len(hhmm) != 4 {
		return false
	}
	return (hhmm >= "0930" && hhmm <= "1130") || (hhmm >= "1300" && hhmm <= "1500")
}

// PoolStock 是池内标的一行。
type PoolStock struct {
	Rank   int     `json:"rank"`
	Code   string  `json:"code"`
	Name   string  `json:"name"`
	Board  string  `json:"board"`
	Amount float64 `json:"amount"`
	Pct    float64 `json:"pct"`
}

// SelectMinutePool 按 date 快照成交额降序选池（仅沪深、剔除停牌/无成交；默认 800 只）。
// 规则：观察池/流动性前 800 只（DATA_SPEC §3.11 建议范围）；全市场 1 分钟不落 SQLite。
func SelectMinutePool(ctx context.Context, db *DB, date string, limit int) ([]PoolStock, error) {
	pool, _, err := SelectMinutePoolWithRef(ctx, db, date, limit)
	return pool, err
}

// SelectMinutePoolWithRef 返回池与「实际使用的快照日」refDate：
//   - 目标日快照存在（EOD 已跑）→ refDate=date（原行为）；
//   - 目标日快照缺失（如分钟任务 15:12 早于 EOD 15:35）→ 回退到 date 当日或之前最近的快照（T-1），
//     12-17 首日即回退到 2026-12-16 快照（池 = 12-16 同一批 800 只）。池规则/摘要记录 pool_ref_date，
//     不伪造目标日数据；若回退也无快照则返回空池（由调用方报错）。
func SelectMinutePoolWithRef(ctx context.Context, db *DB, date string, limit int) ([]PoolStock, string, error) {
	if limit <= 0 {
		limit = 800
	}
	snap, err := db.LoadSnapshot(ctx, date)
	if err != nil {
		return nil, "", err
	}
	refDate := date
	if len(snap) == 0 {
		if latest, lerr := db.LatestSnapshotDate(ctx, date); lerr == nil && latest != "" && latest != date {
			if prev, perr := db.LoadSnapshot(ctx, latest); perr == nil && len(prev) > 0 {
				snap = prev
				refDate = latest
			}
		}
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

// MinuteOptions 是池内分钟采集参数。
type MinuteOptions struct {
	DB                *DB
	Date              string
	OutDir            string
	PoolLimit         int
	CodesFile         string
	QPS               float64
	Workers           int
	MaxAttempts       int
	Resume            bool
	DryRun            bool
	IgnoreWindowGuard bool
	DryLimit          int
	BaseURL           string
	FallbackBaseURL   string
	Logf              func(format string, args ...any)
	ProgressEvery     int
}

// MinuteRun 是分钟采集汇总。
type MinuteRun struct {
	RunID         string         `json:"run_id"`
	Date          string         `json:"date"`
	Source        string         `json:"source"`
	StartedAt     string         `json:"started_at"`
	FinishedAt    string         `json:"finished_at"`
	ElapsedMS     int64          `json:"elapsed_ms"`
	PoolRule      string         `json:"pool_rule"`
	PoolRefDate   string         `json:"pool_ref_date,omitempty"`
	PoolSize      int            `json:"pool_size"`
	OK            int            `json:"ok"`
	Failed        int            `json:"failed"`
	SkippedResume int            `json:"skipped_resume"`
	BarsTotal     int            `json:"bars_total"`
	BarsInDB      int            `json:"bars_in_db"`
	StocksInDB    int            `json:"stocks_in_db"`
	CoveragePct   float64        `json:"coverage_pct"`
	ByBoard       map[string]int `json:"covered_by_board"`
	MinBars       int            `json:"min_bars_per_stock"`
	MaxBars       int            `json:"max_bars_per_stock"`
	ZeroVolBars   int            `json:"zero_volume_bars"`
	Anomalies     int            `json:"anomalies"`
	Requests      int            `json:"requests"`
	EffectiveQPS  float64        `json:"effective_qps"`
	FailedCodes   []string       `json:"failed_codes"`
	FailedSamples []string       `json:"failed_samples,omitempty"`
	Warnings      []string       `json:"warnings"`
	DryRun        bool           `json:"dry_run"`
	PoolFile      string         `json:"pool_file,omitempty"`
	FirstBar      string         `json:"first_bar_time"`
	LastBar       string         `json:"last_bar_time"`
}

// CollectMinute 拉取池内当日 1 分钟线（腾讯 minute/query，15:05 后可得）。
func CollectMinute(ctx context.Context, opt MinuteOptions) (*MinuteRun, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("CollectMinute: nil db")
	}
	db := opt.DB
	if opt.Date == "" {
		opt.Date = TodayCST()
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
	base := opt.BaseURL
	if base == "" {
		base = defaultTencentMinuteURL
	}
	fallbackBase := opt.FallbackBaseURL
	if fallbackBase == "" && opt.BaseURL == "" {
		fallbackBase = defaultTencentMinuteFallbackURL
	}
	runID := "fwd-minute-" + strings.ReplaceAll(opt.Date, "-", "")
	startedAt := NowStr()
	t0 := time.Now()
	run := &MinuteRun{
		RunID: runID, Date: opt.Date, Source: "tencent:minute", StartedAt: startedAt,
		FailedCodes: []string{}, ByBoard: map[string]int{}, Warnings: []string{}, DryRun: opt.DryRun,
		PoolRule: "沪深 A 股；按 2026-12-16 快照 amount 降序取前 N（剔除停牌/无成交）；不含北交所",
	}
	// 交易日历 / 收盘后时段守卫（与 sector/ext/flow/flow-daily 一致）：休市日或今日 <15:05 跳过、不采集、不写库。
	// 必须在选池之前：休市日没有当日快照，先选池会因 pool empty 报错而不是优雅跳过。
	if td, terr := db.TradingDay(ctx, opt.Date); terr == nil {
		if skip, reason := guardCollectWindow(td, opt.Date, opt.DryRun, opt.IgnoreWindowGuard, "15:05"); skip {
			run.Warnings = append(run.Warnings, reason)
			run.FinishedAt = NowStr()
			run.ElapsedMS = time.Since(t0).Milliseconds()
			logf("minute: 跳过（%s）", reason)
			return run, nil
		}
	}
	// 构造池。
	var codes []string
	boardOf := map[string]string{}
	var poolDetail []PoolStock
	if opt.CodesFile != "" {
		fileCodes, ferr := ReadCodesFile(opt.CodesFile)
		if ferr != nil {
			return nil, fmt.Errorf("read codes file: %w", ferr)
		}
		run.PoolRule = "codes-file:" + opt.CodesFile
		codes = fileCodes
		uni, _ := db.Universe(ctx)
		for _, s := range uni {
			boardOf[s.Code] = s.Board
		}
	} else {
		pool, refDate, perr := SelectMinutePoolWithRef(ctx, db, opt.Date, opt.PoolLimit)
		if perr != nil {
			return nil, perr
		}
		run.PoolRefDate = refDate
		for _, p := range pool {
			codes = append(codes, p.Code)
			boardOf[p.Code] = p.Board
			poolDetail = append(poolDetail, p)
		}
		if len(poolDetail) > 0 {
			if refDate != "" && refDate != opt.Date {
				run.PoolRule = fmt.Sprintf("沪深 A 股；目标日 %s 快照缺失，回退最近快照 %s；按该快照 amount 降序取前 %d（剔除停牌/无成交）", opt.Date, refDate, opt.PoolLimit)
			} else {
				run.PoolRule = fmt.Sprintf("沪深 A 股；按 %s 快照 amount 降序取前 %d（剔除停牌/无成交）", opt.Date, opt.PoolLimit)
			}
		}
	}
	run.PoolSize = len(codes)
	if opt.DryRun {
		dl := opt.DryLimit
		if dl <= 0 {
			dl = 3
		}
		if dl < len(codes) {
			codes = codes[:dl]
		}
	}
	if len(codes) == 0 {
		return nil, fmt.Errorf("minute pool is empty for %s", opt.Date)
	}
	if !opt.DryRun {
		if err := db.BeginRun(ctx, RunInfo{RunID: runID, Dataset: "minute_bar", Source: "tencent:minute", Mode: "forward", StartedAt: startedAt, ParamsJSON: "{}"}); err != nil {
			return nil, fmt.Errorf("begin run: %w", err)
		}
	}
	skip := map[string]bool{}
	if opt.Resume && !opt.DryRun {
		rows, qerr := db.SQL.QueryContext(ctx, `SELECT DISTINCT code FROM mkt_minute_bar WHERE trade_date=? AND period_min=1`, opt.Date)
		if qerr == nil {
			for rows.Next() {
				var c string
				if err := rows.Scan(&c); err == nil {
					skip[c] = true
				}
			}
			rows.Close()
		}
	}
	todo := make([]string, 0, len(codes))
	for _, c := range codes {
		if skip[c] {
			run.SkippedResume++
			continue
		}
		todo = append(todo, c)
	}
	logf("minute: run_id=%s pool=%d todo=%d skipped_resume=%d workers=%d qps=%.1f", runID, run.PoolSize, len(todo), run.SkippedResume, workers, qps)

	var (
		mu         sync.Mutex
		okN, failN int
		barsTotal  int
		minBars    = 1 << 30
		maxBars    int
		firstBar   string
		lastBar    string
		zeroVol    int
		anomalies  int
		reqCount   int64
	)
	failed := make([]string, 0)
	failedSamples := make([]string, 0)
	byBoard := map[string]int{}
	jobs := make(chan string)
	progressEvery := opt.ProgressEvery
	if progressEvery <= 0 {
		progressEvery = 100
	}
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for code := range jobs {
				if ctx.Err() != nil {
					return
				}
				u := base + "?code=" + code
				res, ferr := f.Get(ctx, u, map[string]string{"Referer": tencentReferer})
				if ferr != nil && fallbackBase != "" && fallbackBase != base {
					res2, ferr2 := f.Get(ctx, fallbackBase+"?code="+code, map[string]string{"Referer": tencentReferer})
					if ferr2 == nil {
						res, ferr = res2, nil
					} else {
						ferr = fmt.Errorf("primary: %v | fallback: %v", clipErr(ferr), clipErr(ferr2))
					}
				}
				atomic.AddInt64(&reqCount, 1)
				part := Part{RunID: runID, Code: code, DateFrom: opt.Date, DateTo: opt.Date, Source: "tencent:minute", Attempts: 1}
				if ferr != nil {
					part.Status, part.Error = "failed", clipErr(ferr)
					if !opt.DryRun {
						_ = db.UpsertPart(ctx, part)
					}
					mu.Lock()
					failN++
					failed = append(failed, code)
					if len(failedSamples) < 30 {
						failedSamples = append(failedSamples, code+": "+clipErr(ferr))
					}
					mu.Unlock()
					continue
				}
				part.Attempts = res.Attempts
				part.RawSHA256 = res.SHA256
				td, bars, pst, perr := ParseTencentMinute(res.Body, code, opt.Date)
				if perr != nil {
					part.Status, part.Error = "failed", clipErr(perr)
					if !opt.DryRun {
						_ = db.UpsertPart(ctx, part)
					}
					mu.Lock()
					failN++
					failed = append(failed, code)
					if len(failedSamples) < 30 {
						failedSamples = append(failedSamples, code+": "+clipErr(perr))
					}
					mu.Unlock()
					continue
				}
				_ = td
				if opt.DryRun {
					mu.Lock()
					okN++
					barsTotal += len(bars)
					mu.Unlock()
					continue
				}
				werr := db.withTx(ctx, func(tx *sqlTx) error {
					if _, e := tx.ExecContext(ctx, `DELETE FROM mkt_minute_bar WHERE code=? AND trade_date=? AND period_min=1`, code, opt.Date); e != nil {
						return e
					}
					stmt, e := tx.PrepareContext(ctx, `INSERT INTO mkt_minute_bar(code,trade_date,bar_time,period_min,open,high,low,close,volume,amount,source,fetched_at)
						VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
						ON CONFLICT(code,trade_date,bar_time,period_min) DO UPDATE SET open=excluded.open,high=excluded.high,low=excluded.low,close=excluded.close,
						volume=excluded.volume,amount=excluded.amount,source=excluded.source,fetched_at=excluded.fetched_at`)
					if e != nil {
						return e
					}
					defer stmt.Close()
					now := NowStr()
					for _, b := range bars {
						if _, e := stmt.ExecContext(ctx, code, opt.Date, b.BarTime, 1, b.Open, b.High, b.Low, b.Close, b.Volume, b.Amount, b.Source, now); e != nil {
							return e
						}
					}
					return nil
				})
				if werr != nil {
					part.Status, part.Error = "failed", clipErr(werr)
					_ = db.UpsertPart(ctx, part)
					mu.Lock()
					failN++
					failed = append(failed, code)
					if len(failedSamples) < 30 {
						failedSamples = append(failedSamples, code+": "+clipErr(werr))
					}
					mu.Unlock()
					continue
				}
				part.Status, part.Rows = "ok", len(bars)
				part.DateFrom, part.DateTo = opt.Date, opt.Date
				_ = db.UpsertPart(ctx, part)
				mu.Lock()
				okN++
				barsTotal += len(bars)
				if len(bars) < minBars {
					minBars = len(bars)
				}
				if len(bars) > maxBars {
					maxBars = len(bars)
				}
				if firstBar == "" || bars[0].BarTime < firstBar {
					firstBar = bars[0].BarTime
				}
				if bars[len(bars)-1].BarTime > lastBar {
					lastBar = bars[len(bars)-1].BarTime
				}
				zeroVol += pst.ZeroVolBars
				anomalies += pst.Anomalies
				byBoard[boardOf[code]]++
				done := okN + failN + run.SkippedResume
				if done%progressEvery == 0 {
					el := time.Since(t0).Seconds()
					logf("minute progress: done=%d/%d ok=%d fail=%d bars=%d elapsed=%.0fs rate=%.2f/s", done, len(codes), okN, failN, barsTotal, el, float64(okN+failN)/el)
				}
				mu.Unlock()
			}
		}()
	}
	for _, c := range todo {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return run, ctx.Err()
		case jobs <- c:
		}
	}
	close(jobs)
	wg.Wait()
	run.FinishedAt = NowStr()
	run.ElapsedMS = time.Since(t0).Milliseconds()
	run.OK, run.Failed, run.BarsTotal = okN, failN, barsTotal
	if minBars == 1<<30 {
		minBars = 0
	}
	run.MinBars, run.MaxBars, run.ZeroVolBars, run.Anomalies = minBars, maxBars, zeroVol, anomalies
	run.FirstBar, run.LastBar = firstBar, lastBar
	run.ByBoard = byBoard
	run.Requests = int(reqCount)
	// 覆盖口径：DB 中当日已落库的池内股票数 / 池大小（resume 时已存在的行也计入；不重复计）。
	if !opt.DryRun {
		_ = db.SQL.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(DISTINCT code) FROM mkt_minute_bar WHERE trade_date=? AND period_min=1`, opt.Date).Scan(&run.BarsInDB, &run.StocksInDB)
	}
	if opt.DryRun {
		run.BarsInDB, run.StocksInDB = barsTotal, okN
	}
	if run.PoolSize > 0 {
		covered := run.StocksInDB
		if len(codes) < run.PoolSize { // dry-run 只取子集时按子集计
			run.CoveragePct = Round2(float64(okN) / float64(len(codes)) * 100)
		} else {
			run.CoveragePct = Round2(float64(covered) / float64(run.PoolSize) * 100)
		}
	}
	if run.ElapsedMS > 0 {
		run.EffectiveQPS = Round2(float64(okN+failN) / (float64(run.ElapsedMS) / 1000))
	}
	sort.Strings(failed)
	if len(failed) > 200 {
		failed = failed[:200]
	}
	run.FailedCodes = failed
	run.FailedSamples = failedSamples
	if run.CoveragePct < 95 && !opt.DryRun {
		run.Warnings = append(run.Warnings, fmt.Sprintf("coverage_below_95pct:%.2f", run.CoveragePct))
	}
	status := "ok"
	if failN > 0 {
		if okN == 0 {
			status = "failed"
		} else {
			status = "partial"
		}
	}
	if !opt.DryRun {
		// 写池文件与 summary。
		outDir := opt.OutDir
		if outDir != "" {
			compact := strings.ReplaceAll(opt.Date, "-", "")
			if len(poolDetail) > 0 {
				poolPath := outDir + string(os.PathSeparator) + "minute_pool_" + compact + ".txt"
				pf, perr := os.Create(poolPath)
				if perr == nil {
					fmt.Fprintf(pf, "# P1-02 池内分钟观察池 date=%s rule=%s n=%d\n", opt.Date, run.PoolRule, len(poolDetail))
					fmt.Fprintf(pf, "# rank code name board amount pct\n")
					for _, p := range poolDetail {
						fmt.Fprintf(pf, "%s  # rank=%d %s %s amount=%.0f pct=%.2f\n", p.Code, p.Rank, p.Name, p.Board, p.Amount, p.Pct)
					}
					pf.Close()
					run.PoolFile = poolPath
				}
			}
			_ = WriteJSONFile(outDir+string(os.PathSeparator)+"minute_"+compact+"_summary.json", run)
		}
		params, _ := json.Marshal(run)
		errMsg := ""
		if failN > 0 {
			errMsg = fmt.Sprintf("%d codes failed", failN)
		}
		_ = db.FinishRun(ctx, RunInfo{RunID: runID, Dataset: "minute_bar", Source: "tencent:minute", Mode: "forward", Status: status, RowsOK: run.BarsInDB, RowsFail: failN, ParamsJSON: string(params), Error: errMsg})
	}
	logf("minute done: run_id=%s pool=%d ok=%d fail=%d coverage=%.2f%% bars_new=%d bars_in_db=%d elapsed=%.1fs rate=%.2f/s", runID, run.PoolSize, okN, failN, run.CoveragePct, barsTotal, run.BarsInDB, float64(run.ElapsedMS)/1000, run.EffectiveQPS)
	return run, nil
}
