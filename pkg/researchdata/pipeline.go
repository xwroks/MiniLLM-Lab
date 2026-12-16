package researchdata

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// DefaultRunID 生成确定性 run_id（同一 tag/区间/源 = 同一 run，便于断点续跑）。
func DefaultRunID(dataset, from, to, source, tag string) string {
	short := map[string]string{
		"daily_bar": "daily", "index_bar": "index", "security": "seed", "calendar": "cal",
	}[dataset]
	if short == "" {
		short = dataset
	}
	r := fmt.Sprintf("%s-%s-%s-%s", short, from, to, source)
	if tag != "" {
		r += "-" + tag
	}
	return r
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

func defaultNow() time.Time                  { return time.Now() }
func defaultLogf(format string, args ...any) { fmt.Printf(format+"\n", args...) }

func todayStr(now time.Time) string { return now.Format("2006-01-02") }

func sleepCtx(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// BackfillDaily 回补/增量抓取股票 raw 日线（搜狐），幂等 upsert 到 mkt_daily_bar。
func BackfillDaily(ctx context.Context, db *DB, opt BackfillOptions) (BackfillSummary, error) {
	return backfillSeries(ctx, db, opt, "daily_bar", "mkt_daily_bar", false)
}

// BackfillIndices 回补指数日线到 mkt_index_bar（同一搜狐 hisHq 接口，remote code 为 zs_xxxxxx）。
func BackfillIndices(ctx context.Context, db *DB, opt BackfillOptions) (BackfillSummary, error) {
	return backfillSeries(ctx, db, opt, "index_bar", "mkt_index_bar", true)
}

func backfillSeries(ctx context.Context, db *DB, opt BackfillOptions, dataset, table string, isIndex bool) (BackfillSummary, error) {
	start, err := NormalizeDate(opt.Start)
	if err != nil {
		return BackfillSummary{}, err
	}
	end, err := NormalizeDate(opt.End)
	if err != nil {
		return BackfillSummary{}, err
	}
	if start > end {
		return BackfillSummary{}, fmt.Errorf("researchdata: start %s > end %s", start, end)
	}
	source := strings.ToLower(strings.TrimSpace(opt.Source))
	if source == "" {
		source = SourceSohu
	}
	if source != SourceSohu {
		return BackfillSummary{}, fmt.Errorf("researchdata: 当前仅实现 sohu 源，收到 %q", opt.Source)
	}
	qps, workers, err := NormalizeQPSWorkers(opt.QPS, opt.Workers)
	if err != nil {
		return BackfillSummary{}, err
	}
	maxAttempts := opt.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	retryBase := opt.RetryBase
	if retryBase <= 0 {
		retryBase = 500 * time.Millisecond
	}
	now := defaultNow
	if opt.Now != nil {
		now = opt.Now
	}
	logf := defaultLogf
	if opt.Logf != nil {
		logf = opt.Logf
	}
	fetcher := opt.Fetcher
	if fetcher == nil {
		fetcher = NewHTTPFetcher()
	}
	runID := strings.TrimSpace(opt.RunID)
	if runID == "" {
		runID = DefaultRunID(dataset, start, end, source, "")
	}
	runStart := now()
	startedAt := runStart.Format("2006-01-02 15:04:05")

	// 去重并保持顺序。
	seen := map[string]bool{}
	codes := make([]string, 0, len(opt.Codes))
	for _, c := range opt.Codes {
		c = strings.ToLower(strings.TrimSpace(c))
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		codes = append(codes, c)
	}
	if len(codes) == 0 {
		return BackfillSummary{}, fmt.Errorf("researchdata: %s 代码列表为空", dataset)
	}

	// 1) 运行记录：存在则重置为 running（保留 started_at）。
	paramsJSON, _ := json.Marshal(map[string]any{
		"from": start, "to": end, "codes": len(codes), "workers": workers, "qps": qps,
		"max_attempts": maxAttempts, "source": source, "index": isIndex,
	})
	if _, err := db.SQL.ExecContext(ctx, `INSERT INTO data_ingest_run
		(run_id,dataset,source,mode,params_json,started_at,finished_at,status,rows_ok,rows_fail,error)
		VALUES(?,?,?,'backfill',?,?,'','running',0,0,'')
		ON CONFLICT(run_id) DO UPDATE SET dataset=excluded.dataset, source=excluded.source,
			mode=excluded.mode, params_json=excluded.params_json, status='running',
			finished_at='', rows_ok=0, rows_fail=0, error=''`,
		runID, dataset, source, string(paramsJSON), startedAt); err != nil {
		return BackfillSummary{}, fmt.Errorf("researchdata: create run: %w", err)
	}

	// 2) 已完成分片（断点续跑；不按 source 过滤，回退分片同样计入）。
	done := map[string]bool{}
	if !opt.Force {
		rows, err := db.SQL.QueryContext(ctx, `SELECT code FROM data_ingest_part
			WHERE run_id=? AND date_from=? AND date_to=? AND status='ok' AND rows>0`,
			runID, start, end)
		if err != nil {
			return BackfillSummary{}, fmt.Errorf("researchdata: load parts: %w", err)
		}
		for rows.Next() {
			var c string
			if rows.Scan(&c) == nil {
				done[c] = true
			}
		}
		rows.Close()
	}

	// 3) 并发 worker + 全局限速。
	limiter, err := NewRateLimiter(qps)
	if err != nil {
		return BackfillSummary{}, err
	}
	type outcome struct {
		code       string
		ok         bool
		rows       int
		attempts   int
		skipped    bool
		rawSHA     string
		sourceUsed string
		fallback   bool
		err        string
		elapsed    time.Duration
	}
	results := make(chan outcome, workers*2)
	jobs := make(chan string)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for code := range jobs {
				if ctx.Err() != nil {
					return
				}
				if done[code] {
					results <- outcome{code: code, skipped: true}
					continue
				}
				t0 := time.Now()
				remote, rerr := SohuRemoteCode(code, isIndex)
				if rerr != nil {
					results <- outcome{code: code, attempts: 0, err: rerr.Error(), elapsed: time.Since(t0)}
					continue
				}
				var (
					raw         []byte
					bars        []Bar
					rawSHA      string
					lastErr     error
					attempts    int
					sourceUsed  = source
					fallbackUse bool
				)
				for attempt := 1; attempt <= maxAttempts; attempt++ {
					attempts = attempt
					sourceUsed, fallbackUse = source, false
					raw, bars, rawSHA, lastErr = nil, nil, "", nil
					if werr := limiter.Wait(ctx); werr != nil {
						lastErr = werr
						break
					}
					raw, lastErr = fetcher.FetchHisHq(ctx, remote, start, end)
					if lastErr == nil {
						rawSHA = SHA256Hex(raw)
						fetchedAt := now().Format("2006-01-02 15:04:05")
						bars, _, lastErr = ParseSohuHisHq(code, raw, start, end, fetchedAt)
					}
					// 指数回退：Sohu 无 sh000985（实测 empty hq）→ 腾讯 K 线（同日起止，实测 715 行覆盖）。
					if (lastErr != nil || len(bars) == 0) && isIndex {
						if tf, ok := fetcher.(TencentFallbackFetcher); ok {
							if werr := limiter.Wait(ctx); werr == nil {
								if traw, terr := tf.FetchTencentKline(ctx, code, start, end); terr == nil {
									tfetched := now().Format("2006-01-02 15:04:05")
									if tbars, _, tperr := ParseTencentKline(code, traw, start, end, tfetched); tperr == nil && len(tbars) > 0 {
										bars, raw, rawSHA = tbars, traw, SHA256Hex(traw)
										sourceUsed, fallbackUse, lastErr = "tencent", true, nil
									}
								}
							}
						}
					}
					if lastErr == nil && len(bars) > 0 {
						break
					}
					if lastErr == nil {
						lastErr = fmt.Errorf("empty bars")
					}
					if attempt < maxAttempts && !sleepCtx(ctx, retryBase*time.Duration(attempt)) {
						break
					}
				}
				if lastErr != nil || len(bars) == 0 {
					if lastErr == nil {
						lastErr = fmt.Errorf("empty bars")
					}
					results <- outcome{code: code, attempts: attempts, sourceUsed: sourceUsed, fallback: fallbackUse, err: lastErr.Error(), elapsed: time.Since(t0)}
					continue
				}
				// 定稿标记：bar 日期 < 今天 => is_final=1；当日及以后 => 0（禁止盘中未完成 bar 进快照）。
				today := todayStr(now())
				for i := range bars {
					bars[i].IsFinal = bars[i].Date < today
					bars[i].AdjFactor = 1 // 占位：P1-01b 用公司行为回填
				}
				if err := upsertBars(ctx, db, table, bars, isIndex); err != nil {
					results <- outcome{code: code, attempts: attempts, sourceUsed: sourceUsed, fallback: fallbackUse, err: "upsert: " + err.Error(), elapsed: time.Since(t0)}
					continue
				}
				results <- outcome{code: code, ok: true, rows: len(bars), attempts: attempts, rawSHA: rawSHA, sourceUsed: sourceUsed, fallback: fallbackUse, elapsed: time.Since(t0)}
			}
		}()
	}
	// 结果聚合器（与 worker 并发，避免 results 缓冲阻塞）。
	summary := BackfillSummary{RunID: runID, Dataset: dataset, Source: source, Start: start, End: end, Total: len(codes)}
	var mu sync.Mutex
	allDone := make(chan struct{})
	go func() {
		defer close(allDone)
		for r := range results {
			mu.Lock()
			if r.skipped {
				summary.Skipped++
				summary.SkippedCodes = append(summary.SkippedCodes, r.code)
			} else {
				summary.Attempts += r.attempts
				if r.ok {
					summary.OK++
					summary.RowsOK += r.rows
				} else {
					summary.Failed++
					summary.FailedCodes = append(summary.FailedCodes, r.code)
				}
			}
			mu.Unlock()
			fin := now().Format("15:04:05")
			status := "ok"
			if r.skipped {
				status = "skip"
			} else if !r.ok {
				status = "FAIL"
			}
			// 逐票日志（全市场 5,580 行；用 --log 重定向留证）。
			if r.skipped {
				logf("[%s][%s] %-8s %-8s rows=0", fin, dataset, r.code, status)
			} else if r.ok {
				logf("[%s][%s] %-8s %-8s rows=%d attempts=%d src=%s elapsed=%dms", fin, dataset, r.code, status, r.rows, r.attempts, r.sourceUsed, r.elapsed.Milliseconds())
			} else {
				logf("[%s][%s] %-8s %-8s attempts=%d err=%s", fin, dataset, r.code, status, r.attempts, clip(r.err, 120))
			}
			if r.ok || r.skipped {
				// 跳过已有 ok 分片时不重写 part（保留原 rows/attempts/raw_sha256）。
				if !r.skipped {
					su := r.sourceUsed
					if su == "" {
						su = source
					}
					if r.fallback {
						summary.Fallbacks++
						summary.FallbackCodes = append(summary.FallbackCodes, r.code)
					}
					finishPart(runID, db, r.code, start, end, su, "ok", r.rows, r.attempts, "", r.rawSHA, now)
				}
			} else {
				su := r.sourceUsed
				if su == "" {
					su = source
				}
				finishPart(runID, db, r.code, start, end, su, "failed", 0, r.attempts, clip(r.err, 240), "", now)
			}
		}
	}()

	// 分发（可被 ctx 取消）。
dispatch:
	for _, c := range codes {
		select {
		case jobs <- c:
		case <-ctx.Done():
			break dispatch
		}
	}
	close(jobs)
	wg.Wait()
	close(results)
	<-allDone

	// 未处理代码（ctx 取消）记为失败分片，保证可续跑/可审计。
	processed := map[string]bool{}
	for _, c := range summary.SkippedCodes {
		processed[c] = true
	}
	for _, c := range summary.FailedCodes {
		processed[c] = true
	}
	// OK 代码不在 Failed/Skipped 中：由 results 聚合计数，但 processed 需要包含它们；
	// 用 part 表状态补全（本次 run 已写入的 ok part 亦在 processed）。
	for _, c := range codes {
		if processed[c] {
			continue
		}
		var n int
		_ = db.SQL.QueryRowContext(ctx, `SELECT COUNT(1) FROM data_ingest_part WHERE run_id=? AND code=? AND date_from=? AND date_to=? AND status='ok'`,
			runID, c, start, end).Scan(&n)
		if n > 0 {
			continue
		}
		summary.Failed++
		summary.FailedCodes = append(summary.FailedCodes, c)
		finishPart(runID, db, c, start, end, source, "failed", 0, 0, "not processed (canceled/timeout)", "", now)
	}

	if summary.Attempts > summary.OK+summary.Failed {
		summary.Retries = summary.Attempts - (summary.OK + summary.Failed)
	}
	// rows_ok 以分片表为准（包含本次跳过、上次已完成的 ok 分片；含指数回退分片）。
	_ = db.SQL.QueryRowContext(context.Background(), `SELECT COALESCE(SUM(rows),0) FROM data_ingest_part
		WHERE run_id=? AND date_from=? AND date_to=? AND status='ok'`, runID, start, end).Scan(&summary.RowsOK)
	sort.Strings(summary.FailedCodes)
	sort.Strings(summary.SkippedCodes)
	sort.Strings(summary.FallbackCodes)
	switch {
	case summary.Failed == 0 && summary.OK+summary.Skipped > 0:
		summary.Status = "ok"
	case summary.OK+summary.Skipped == 0:
		summary.Status = "failed"
	default:
		summary.Status = "partial"
	}
	errText := ""
	if summary.Failed > 0 {
		errText = fmt.Sprintf("failed=%d first=%s", summary.Failed, strings.Join(summary.FailedCodes[:min(8, len(summary.FailedCodes))], ","))
	}
	finished := now()
	summary.Elapsed = finished.Sub(runStart)
	summary.ElapsedMS = summary.Elapsed.Milliseconds()
	if _, err := db.SQL.ExecContext(context.Background(), `UPDATE data_ingest_run SET finished_at=?, status=?, rows_ok=?, rows_fail=?, error=? WHERE run_id=?`,
		finished.Format("2006-01-02 15:04:05"), summary.Status, summary.RowsOK, summary.Failed, clip(errText, 500), runID); err != nil {
		return summary, fmt.Errorf("researchdata: finalize run: %w", err)
	}
	return summary, nil
}

func finishPart(runID string, db *DB, code, start, end, source, status string, rows, attempts int, errText, rawSHA string, now func() time.Time) {
	c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = db.SQL.ExecContext(c, `INSERT INTO data_ingest_part
		(run_id,code,date_from,date_to,source,status,rows,attempts,error,raw_sha256,finished_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(run_id,code,date_from,date_to) DO UPDATE SET
			status=excluded.status, rows=excluded.rows, attempts=excluded.attempts,
			error=excluded.error, raw_sha256=CASE WHEN excluded.raw_sha256<>'' THEN excluded.raw_sha256 ELSE data_ingest_part.raw_sha256 END,
			finished_at=excluded.finished_at`,
		runID, code, start, end, source, status, rows, attempts, errText, rawSHA, now().Format("2006-01-02 15:04:05"))
}

func upsertBars(ctx context.Context, db *DB, table string, bars []Bar, isIndex bool) error {
	tx, err := db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if isIndex {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_index_bar
			(code,date,open,high,low,close,pre_close,volume,amount,pct_chg,source,fetched_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT(code,date) DO UPDATE SET
				open=excluded.open, high=excluded.high, low=excluded.low, close=excluded.close,
				pre_close=excluded.pre_close, volume=excluded.volume, amount=excluded.amount,
				pct_chg=excluded.pct_chg, source=excluded.source, fetched_at=excluded.fetched_at`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, b := range bars {
			if _, err := stmt.ExecContext(ctx, b.Code, b.Date, b.Open, b.High, b.Low, b.Close, b.PreClose,
				b.Volume, b.Amount, b.PctChg, b.Source, b.FetchedAt); err != nil {
				return fmt.Errorf("index %s %s: %w", b.Code, b.Date, err)
			}
		}
		return tx.Commit()
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_daily_bar
		(code,date,open,high,low,close,pre_close,volume,amount,turnover,pct_chg,adj_factor,is_final,source,fetched_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(code,date) DO UPDATE SET
			open=excluded.open, high=excluded.high, low=excluded.low, close=excluded.close,
			pre_close=excluded.pre_close, volume=excluded.volume, amount=excluded.amount,
			turnover=excluded.turnover, pct_chg=excluded.pct_chg,
			adj_factor=CASE WHEN excluded.adj_factor=1 THEN mkt_daily_bar.adj_factor ELSE excluded.adj_factor END,
			is_final=excluded.is_final, source=excluded.source, fetched_at=excluded.fetched_at`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, b := range bars {
		if _, err := stmt.ExecContext(ctx, b.Code, b.Date, b.Open, b.High, b.Low, b.Close, b.PreClose,
			b.Volume, b.Amount, b.Turnover, b.PctChg, b.AdjFactor, boolInt(b.IsFinal), b.Source, b.FetchedAt); err != nil {
			return fmt.Errorf("bar %s %s: %w", b.Code, b.Date, err)
		}
	}
	return tx.Commit()
}

// BuildCalendar 由指数交易日生成区间内显式交易日历（开市/周末/推断休市）。
// 优先用 sh000300，其次任一有数据的指数；无指数数据时报错（不静默回退周末规则）。
func BuildCalendar(ctx context.Context, db *DB, start, end string, now time.Time) (CalendarSummary, error) {
	start, err := NormalizeDate(start)
	if err != nil {
		return CalendarSummary{}, err
	}
	end, err = NormalizeDate(end)
	if err != nil {
		return CalendarSummary{}, err
	}
	if start > end {
		return CalendarSummary{}, fmt.Errorf("researchdata: start %s > end %s", start, end)
	}
	anchor := ""
	openSet := map[string]bool{}
	for _, pref := range IndexCodes {
		rows, err := db.SQL.QueryContext(ctx, `SELECT DISTINCT date FROM mkt_index_bar WHERE code=? AND date>=? AND date<=? ORDER BY date`, pref, start, end)
		if err != nil {
			return CalendarSummary{}, err
		}
		for rows.Next() {
			var d string
			if rows.Scan(&d) == nil {
				openSet[d] = true
			}
		}
		rows.Close()
		if len(openSet) > 0 {
			anchor = pref
			break
		}
	}
	if anchor == "" {
		return CalendarSummary{}, fmt.Errorf("researchdata: 无指数日线可用于生成交易日历（先跑 BackfillIndices）")
	}
	d0, _ := time.Parse("2006-01-02", start)
	d1, _ := time.Parse("2006-01-02", end)
	ts := now.Format("2006-01-02 15:04:05")
	tx, err := db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return CalendarSummary{}, err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_trading_calendar(date,is_open,note,source,updated_at) VALUES(?,?,?,?,?)
		ON CONFLICT(date) DO UPDATE SET is_open=excluded.is_open, note=excluded.note, source=excluded.source, updated_at=excluded.updated_at`)
	if err != nil {
		return CalendarSummary{}, err
	}
	defer stmt.Close()
	sum := CalendarSummary{Anchor: anchor, Start: start, End: end}
	for d := d0; !d.After(d1); d = d.AddDate(0, 0, 1) {
		ds := d.Format("2006-01-02")
		isOpen := 0
		note := ""
		switch {
		case openSet[ds]:
			isOpen, note = 1, "index:"+anchor
			sum.OpenDays++
			if sum.FirstOpen == "" {
				sum.FirstOpen = ds
			}
			sum.LastOpen = ds
		case d.Weekday() == time.Saturday || d.Weekday() == time.Sunday:
			isOpen, note = 0, "weekend"
			sum.Weekends++
			sum.Closed++
		default:
			isOpen, note = 0, "inferred_holiday"
			sum.Holidays++
			sum.Closed++
		}
		if _, err := stmt.ExecContext(ctx, ds, isOpen, note, "derived:sohu-index", ts); err != nil {
			return CalendarSummary{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return CalendarSummary{}, err
	}
	return sum, nil
}

// Run 执行完整垂直切片：seed → indices → daily backfill → calendar → quality → 报告。
func Run(ctx context.Context, opt RunOptions) (*RunSummary, error) {
	now := defaultNow
	if opt.Now != nil {
		now = opt.Now
	}
	logf := defaultLogf
	if opt.Logf != nil {
		logf = opt.Logf
	}
	tag := strings.ToLower(strings.TrimSpace(opt.Tag))
	if tag == "" {
		if opt.All {
			tag = "full"
		} else {
			tag = "pilot"
		}
	}
	for _, r := range tag {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
			return nil, fmt.Errorf("researchdata: 非法 tag %q（仅 a-z0-9_-）", tag)
		}
	}
	from := opt.From
	if strings.TrimSpace(from) == "" {
		from = DefaultFrom
	}
	to := opt.To
	if strings.TrimSpace(to) == "" {
		to = DefaultTo
	}
	from, err := NormalizeDate(from)
	if err != nil {
		return nil, err
	}
	to, err = NormalizeDate(to)
	if err != nil {
		return nil, err
	}
	workers := opt.Workers
	if workers == 0 {
		workers = MaxWorkers
	}
	qps := opt.QPS
	if qps == 0 {
		qps = DefaultQPS
	}
	if _, _, err := NormalizeQPSWorkers(qps, workers); err != nil {
		return nil, err
	}
	if strings.TrimSpace(opt.DBPath) == "" {
		opt.DBPath = "data/research.db"
	}
	if strings.TrimSpace(opt.SnapshotPath) == "" {
		opt.SnapshotPath = "reports/sprint0/backup/aiguling_pre_p0.db"
	}
	if strings.TrimSpace(opt.OutDir) == "" {
		opt.OutDir = "reports/p1"
	}
	if err := os.MkdirAll(opt.OutDir, 0o755); err != nil {
		return nil, err
	}
	if opt.Fetcher == nil {
		opt.Fetcher = NewHTTPFetcher()
	}
	started := now()
	run := &RunSummary{
		Tag: tag, DBPath: opt.DBPath, SnapshotPath: opt.SnapshotPath,
		From: from, To: to, Source: SourceSohu, StartedAt: started.Format("2006-01-02 15:04:05"),
	}
	db, err := Open(opt.DBPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	// 1) 快照股票清单 → mkt_security
	snap, err := ReadSnapshot(opt.SnapshotPath)
	if err != nil {
		return nil, err
	}
	run.SnapshotSHA = snap.Info.SHA256
	seed, err := SeedSecurities(ctx, db, snap, now())
	if err != nil {
		return nil, err
	}
	run.Seed = seed
	logf("[run:%s] seed: snapshot=%s sha=%s kept=%d excluded=%d boards=%v st=%d core=%d",
		tag, seed.SnapshotDate, clip(seed.SnapshotSHA, 12), seed.Kept, seed.Excluded, seed.ByBoard, seed.ST, seed.CorePool)

	// 2) 选择回补范围
	var codes []string
	switch {
	case len(opt.Codes) > 0:
		seen := map[string]bool{}
		for _, c := range opt.Codes {
			c = strings.ToLower(strings.TrimSpace(c))
			if c == "" || seen[c] {
				continue
			}
			seen[c] = true
			codes = append(codes, c)
		}
		run.Mode = "custom"
	case opt.All:
		for _, s := range snap.Securities {
			codes = append(codes, s.Code)
		}
		run.Mode = "full"
	default:
		size := opt.PilotSize
		if size <= 0 {
			size = 42
		}
		codes = SelectPilot(snap.Securities, snap.CorePool, size)
		run.Mode = "pilot"
	}
	sort.Strings(codes)
	run.Codes = codes
	run.CodeCount = len(codes)
	codesFile := filepath.Join(opt.OutDir, tag+"_codes.txt")
	writeCodesFile(codesFile, tag, from, to, started, codes)
	run.CodesFile = filepath.ToSlash(codesFile)
	logf("[run:%s] mode=%s codes=%d from=%s to=%s workers=%d qps=%.2f", tag, run.Mode, len(codes), from, to, workers, qps)

	// 3) 指数日线（9 条；必需 4 + 可选 5）。
	idxRunID := DefaultRunID("index_bar", from, to, SourceSohu, tag)
	idxOpt := BackfillOptions{
		RunID: idxRunID, Source: SourceSohu, Start: from, End: to, Codes: IndexCodes,
		Workers: workers, QPS: qps, MaxAttempts: opt.MaxAttempts, Force: opt.Force,
		Fetcher: opt.Fetcher, Now: now, Logf: logf,
	}
	idxSummary, err := BackfillIndices(ctx, db, idxOpt)
	if err != nil {
		return nil, fmt.Errorf("researchdata: indices: %w", err)
	}
	run.Indices = idxSummary
	logf("[run:%s] indices: status=%s ok=%d failed=%d rows=%d skipped=%d elapsed=%dms", tag, idxSummary.Status, idxSummary.OK, idxSummary.Failed, idxSummary.RowsOK, idxSummary.Skipped, idxSummary.ElapsedMS)

	// 4) 股票日线（pilot：42 只；full：全市场）。
	dailyRunID := DefaultRunID("daily_bar", from, to, SourceSohu, tag)
	dailyOpt := BackfillOptions{
		RunID: dailyRunID, Source: SourceSohu, Start: from, End: to, Codes: codes,
		Workers: workers, QPS: qps, MaxAttempts: opt.MaxAttempts, Force: opt.Force,
		Fetcher: opt.Fetcher, Now: now, Logf: logf,
	}
	dailySummary, err := BackfillDaily(ctx, db, dailyOpt)
	if err != nil {
		return nil, fmt.Errorf("researchdata: daily: %w", err)
	}
	run.Daily = dailySummary
	logf("[run:%s] daily: status=%s ok=%d failed=%d skipped=%d rows=%d attempts=%d elapsed=%dms", tag, dailySummary.Status, dailySummary.OK, dailySummary.Failed, dailySummary.Skipped, dailySummary.RowsOK, dailySummary.Attempts, dailySummary.ElapsedMS)

	// 5) 交易日历（由指数日期生成）。
	cal, err := BuildCalendar(ctx, db, from, to, now())
	if err != nil {
		return nil, fmt.Errorf("researchdata: calendar: %w", err)
	}
	run.Calendar = cal
	logf("[run:%s] calendar: anchor=%s open=%d closed=%d (weekends=%d holidays=%d) first=%s last=%s", tag, cal.Anchor, cal.OpenDays, cal.Closed, cal.Weekends, cal.Holidays, cal.FirstOpen, cal.LastOpen)

	// 6) 质量门 + 报告。
	qopt := QualityOptions{
		DB: db, SnapshotID: tag, Label: strings.ToUpper(tag),
		RunID: dailyRunID, IndexRunID: idxRunID, OutDir: opt.OutDir,
		From: from, To: to,
		GeneratedAt:  now().Format("2006-01-02 15:04:05"),
		Command:      fmt.Sprintf("researchdata run --tag %s --from %s --to %s --workers %d --qps %g", tag, from, to, workers, qps),
		SnapshotPath: opt.SnapshotPath, SnapshotSHA: snap.Info.SHA256,
		Threshold: 98, Now: now,
	}
	qres, err := RunQuality(ctx, db, qopt)
	if err != nil {
		return nil, fmt.Errorf("researchdata: quality: %w", err)
	}
	run.Quality = qres
	run.ReportMD = qres.ReportMD
	run.ReportJSON = qres.ReportJSON
	logf("[run:%s] quality: overall=%s checks=%d report=%s", tag, qres.Overall, len(qres.Checks), qres.ReportMD)

	finished := now()
	run.FinishedAt = finished.Format("2006-01-02 15:04:05")
	run.ElapsedMS = finished.Sub(started).Milliseconds()
	run.RunManifest = filepath.ToSlash(filepath.Join(opt.OutDir, tag+"_run.json"))
	if raw, err := json.MarshalIndent(run, "", "  "); err == nil {
		if err := os.WriteFile(run.RunManifest, raw, 0o644); err != nil {
			return run, fmt.Errorf("researchdata: write run manifest: %w", err)
		}
	}
	return run, nil
}

func writeCodesFile(path, tag, from, to string, at time.Time, codes []string) {
	var b strings.Builder
	fmt.Fprintf(&b, "# researchdata codes tag=%s from=%s to=%s source=%s generated_at=%s count=%d\n",
		tag, from, to, SourceSohu, at.Format("2006-01-02 15:04:05"), len(codes))
	for _, c := range codes {
		b.WriteString(c)
		b.WriteByte('\n')
	}
	_ = os.WriteFile(path, []byte(b.String()), 0o644)
}

// ReadCodesFile 读取 codes 文件（忽略空行与 # 注释）。
func ReadCodesFile(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out, nil
}
