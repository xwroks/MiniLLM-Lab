package forwarddata

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// DefaultEMFlowBase 是本机唯一可达的东财 push2 镜像（push2test 测试环境）。
	// 沪深真实股票数据经 20 只 pilot 与 datacenter 对账 20/20 一致后才用于历史回补；
	// 北交所/合成标的不使用；写入 source='em_push2test'。
	DefaultEMFlowBase = "https://push2test.eastmoney.com"
	// EMFlowBaseProduction 是东财生产 fflow 主机（本机被阻断，保留供其他网络环境使用）。
	EMFlowBaseProduction = "https://push2his.eastmoney.com"
	emFlowUT             = "fa5fd1943c7b386f172d6893dbfba10b"
	emFlowFields1        = "f1,f2,f3,f7"
	emFlowFields2        = "f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61,f62,f63,f64,f65"
)

// FlowRow 是 mkt_fund_flow_daily 一行 + 源解析统计。
type FlowRow struct {
	Date       string  `json:"date"`
	Code       string  `json:"code"`
	MainNet    float64 `json:"main_net"`
	SuperNet   float64 `json:"super_net"`
	BigNet     float64 `json:"big_net"`
	MidNet     float64 `json:"mid_net"`
	SmallNet   float64 `json:"small_net"`
	MainRatio  float64 `json:"main_ratio"`
	SuperRatio float64 `json:"super_ratio"`
	BigRatio   float64 `json:"big_ratio"`
	MidRatio   float64 `json:"mid_ratio"`
	SmallRatio float64 `json:"small_ratio"`
	Close      float64 `json:"close"`
	PctChg     float64 `json:"pct_chg"`
}

// FFlowParseStats 是单票 fflow 解析统计。
type FFlowParseStats struct {
	Rows          int `json:"rows"`
	Skipped       int `json:"skipped"`
	MainMismatch  int `json:"main_mismatch"`  // |main - (super+big)| > 1 元
	RatioMismatch int `json:"ratio_mismatch"` // |main_ratio-(big_ratio+super_ratio)| > 0.02 或 |五档占比和| > 0.05
}

// ParseFFlowDayKline 解析东财 fflow/daykline。
// 字段：f51 日期, f52 主力净额, f53 小单净额, f54 中单净额, f55 大单净额, f56 超大单净额,
// f57 主力净占比, f58 小单占比, f59 中单占比, f60 大单占比, f61 超大单占比, f62 收盘价, f63 涨跌幅(%)。
// 口径：主力=超大单+大单；占比=净额/成交额×100（单位 %）。
func ParseFFlowDayKline(raw []byte, code string) ([]FlowRow, FFlowParseStats, error) {
	var st FFlowParseStats
	var payload struct {
		RC   int `json:"rc"`
		Data *struct {
			Code   string   `json:"code"`
			Name   string   `json:"name"`
			Klines []string `json:"klines"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, st, fmt.Errorf("fflow decode: %w", err)
	}
	if payload.Data == nil || len(payload.Data.Klines) == 0 {
		return nil, st, fmt.Errorf("fflow empty klines")
	}
	rows := make([]FlowRow, 0, len(payload.Data.Klines))
	for _, line := range payload.Data.Klines {
		parts := strings.Split(strings.TrimSpace(line), ",")
		if len(parts) < 13 {
			st.Skipped++
			continue
		}
		date := strings.TrimSpace(parts[0])
		if _, err := time.ParseInLocation("2006-01-02", date, cst); err != nil {
			st.Skipped++
			continue
		}
		nums := make([]float64, 13)
		bad := false
		for i := 1; i <= 12; i++ {
			v, err := parseFloat(strings.TrimSpace(parts[i]))
			if err != nil {
				bad = true
				break
			}
			nums[i] = v
		}
		if bad || nums[12] <= 0 {
			st.Skipped++
			continue
		}
		r := FlowRow{
			Date: date, Code: code,
			MainNet: nums[1], SmallNet: nums[2], MidNet: nums[3], BigNet: nums[4], SuperNet: nums[5],
			MainRatio: nums[6], SmallRatio: nums[7], MidRatio: nums[8], BigRatio: nums[9], SuperRatio: nums[10],
			Close: nums[11], PctChg: nums[12],
		}
		if diff := absf(r.MainNet - (r.SuperNet + r.BigNet)); diff > 1 {
			st.MainMismatch++
		}
		if absf(r.MainRatio-(r.BigRatio+r.SuperRatio)) > 0.02 || absf(r.SmallRatio+r.MidRatio+r.BigRatio+r.SuperRatio) > 0.05 {
			st.RatioMismatch++
		}
		rows = append(rows, r)
	}
	st.Rows = len(rows)
	if len(rows) == 0 {
		return nil, st, fmt.Errorf("fflow no valid row")
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Date < rows[j].Date })
	return rows, st, nil
}

// FlowOptions 是资金流采集参数。
type FlowOptions struct {
	DB                *DB
	Date              string
	OutDir            string
	Mode              string // backfill（120d）| forward（仅目标日）
	Limit             int
	CodesFile         string
	QPS               float64
	Workers           int
	MaxAttempts       int
	RunID             string
	Resume            bool
	DryRun            bool
	IgnoreWindowGuard bool
	BaseURL           string // 默认 push2test；测试可注入 httptest
	SourceTag         string // 默认 em_push2test（当 BaseURL 非默认时可用）
	Logf              func(format string, args ...any)
	ProgressEvery     int
}

// FlowRun 是资金流采集汇总（写入 summary JSON 与 data_ingest_run.params_json）。
type FlowRun struct {
	RunID           string         `json:"run_id"`
	Date            string         `json:"date"`
	Mode            string         `json:"mode"`
	Source          string         `json:"source"`
	BaseURL         string         `json:"base_url"`
	StartedAt       string         `json:"started_at"`
	FinishedAt      string         `json:"finished_at"`
	ElapsedMS       int64          `json:"elapsed_ms"`
	TargetCodes     int            `json:"target_codes"`
	OK              int            `json:"ok"`
	Failed          int            `json:"failed"`
	SkippedResume   int            `json:"skipped_resume"`
	RowsTotal       int            `json:"rows_total"`
	RowsTargetDate  int            `json:"rows_target_date"`
	MinDate         string         `json:"min_date"`
	MaxDate         string         `json:"max_date"`
	MainMismatch    int            `json:"main_mismatch"`
	RatioMismatch   int            `json:"ratio_mismatch"`
	Anomalies       int            `json:"anomalies"`
	Requests        int            `json:"requests"`
	Retries         int            `json:"retries"`
	EffectiveQPS    float64        `json:"effective_qps"`
	FailedCodes     []string       `json:"failed_codes"`
	ResumeCodes     []string       `json:"resume_skipped_codes,omitempty"`
	Warnings        []string       `json:"warnings"`
	RunIDSuffixHint string         `json:"resume_command_hint"`
	DryRun          bool           `json:"dry_run"`
	RowsByDate      map[string]int `json:"rows_by_date_top,omitempty"`
}

// ReadCodesFile 读取代码清单（忽略空行与 # 注释；每行取第一个 token；支持 sh600000/600000）。
func ReadCodesFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []string
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		c := normalizeCNCode(fields[0])
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out, sc.Err()
}

// CollectFlow 回补/前向采集个股资金流（东财 fflow/daykline，经 push2test 镜像；北交所不做）。
func CollectFlow(ctx context.Context, opt FlowOptions) (*FlowRun, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("CollectFlow: nil db")
	}
	db := opt.DB
	if opt.Date == "" {
		opt.Date = TodayCST()
	}
	if opt.Mode == "" {
		opt.Mode = "backfill"
	}
	if opt.Mode != "backfill" && opt.Mode != "forward" {
		return nil, fmt.Errorf("invalid mode %q (backfill|forward)", opt.Mode)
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
		base = DefaultEMFlowBase
	}
	source := opt.SourceTag
	if source == "" {
		if strings.Contains(base, "push2test") {
			source = "em_push2test"
		} else {
			source = "eastmoney"
		}
	}
	// 目标代码：mkt_security 沪深（北交所不做，列缺口）。
	universe, err := db.Universe(ctx)
	if err != nil {
		return nil, err
	}
	uni := make(map[string]Security, len(universe))
	for _, s := range universe {
		uni[s.Code] = s
	}
	var codes []string
	if opt.CodesFile != "" {
		fileCodes, ferr := ReadCodesFile(opt.CodesFile)
		if ferr != nil {
			return nil, fmt.Errorf("read codes file: %w", ferr)
		}
		for _, c := range fileCodes {
			if _, ok := uni[c]; ok {
				codes = append(codes, c)
			}
		}
	} else {
		for _, s := range universe {
			if s.Exchange == "sh" || s.Exchange == "sz" {
				codes = append(codes, s.Code)
			}
		}
	}
	sort.Strings(codes)
	if opt.Limit > 0 && opt.Limit < len(codes) {
		codes = codes[:opt.Limit]
	}
	runID := opt.RunID
	if runID == "" {
		if opt.Mode == "backfill" {
			runID = "fwd-fflow-120d-" + strings.ReplaceAll(opt.Date, "-", "")
		} else {
			runID = "fwd-fflow-" + strings.ReplaceAll(opt.Date, "-", "")
		}
	}
	startedAt := NowStr()
	t0 := time.Now()
	run := &FlowRun{
		RunID: runID, Date: opt.Date, Mode: opt.Mode, Source: source, BaseURL: base,
		StartedAt: startedAt, TargetCodes: len(codes), FailedCodes: []string{}, Warnings: []string{}, DryRun: opt.DryRun,
		RunIDSuffixHint: fmt.Sprintf("再次运行同一 run_id 并加 --resume 可续跑；或直接重跑（幂等 UPSERT）"),
	}
	if opt.Mode == "backfill" {
		run.RunIDSuffixHint = "断点续跑：go run ./cmd/forwarddata collect-flow --mode backfill --date " + opt.Date + " --run-id " + runID + " --resume"
	} else {
		run.RunIDSuffixHint = "重跑：go run ./cmd/forwarddata collect-flow --mode forward --date " + opt.Date + " --run-id " + runID
	}
	if td, terr := db.TradingDay(ctx, opt.Date); terr == nil {
		if skip, reason := guardCollectWindow(td, opt.Date, opt.DryRun, opt.IgnoreWindowGuard, "15:05"); skip {
			run.Warnings = append(run.Warnings, reason)
			run.FinishedAt = NowStr()
			run.ElapsedMS = time.Since(t0).Milliseconds()
			logf("flow: 跳过（%s）", reason)
			return run, nil
		}
	}
	if !opt.DryRun {
		if err := db.BeginRun(ctx, RunInfo{RunID: runID, Dataset: "fund_flow_daily", Source: source, Mode: opt.Mode, StartedAt: startedAt, ParamsJSON: "{}"}); err != nil {
			return nil, fmt.Errorf("begin run: %w", err)
		}
	}
	// 续跑：跳过 DB 中已存在目标日期（forward）或任意行（backfill）的代码。
	skip := map[string]bool{}
	if opt.Resume && !opt.DryRun {
		if opt.Mode == "forward" {
			rows, qerr := db.SQL.QueryContext(ctx, `SELECT DISTINCT code FROM mkt_fund_flow_daily WHERE date=?`, opt.Date)
			if qerr != nil {
				return nil, qerr
			}
			for rows.Next() {
				var c string
				if err := rows.Scan(&c); err == nil {
					skip[c] = true
				}
			}
			rows.Close()
		} else {
			rows, qerr := db.SQL.QueryContext(ctx, `SELECT DISTINCT code FROM mkt_fund_flow_daily`)
			if qerr != nil {
				return nil, qerr
			}
			for rows.Next() {
				var c string
				if err := rows.Scan(&c); err == nil {
					skip[c] = true
				}
			}
			rows.Close()
		}
	}
	// 过滤待抓取列表。
	todo := make([]string, 0, len(codes))
	for _, c := range codes {
		if skip[c] {
			run.SkippedResume++
			continue
		}
		todo = append(todo, c)
	}
	logf("flow: run_id=%s mode=%s source=%s target=%d todo=%d skipped_resume=%d workers=%d qps=%.1f", runID, opt.Mode, source, len(codes), len(todo), run.SkippedResume, workers, qps)

	var (
		mu          sync.Mutex
		okN, failN  int
		rowsTotal   int
		rowsTarget  int
		minDate     string
		maxDate     string
		mainMis     int
		ratioMis    int
		anomalies   int
		reqCount    int64
		consecutive int64
	)
	failedCodes := make([]string, 0)
	rowsByDate := map[string]int{}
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
				secid := emSecid(code)
				lmt := 120
				if opt.Mode == "forward" {
					lmt = 1
				}
				q := url.Values{}
				q.Set("lmt", fmt.Sprintf("%d", lmt))
				q.Set("klt", "101")
				q.Set("secid", secid)
				q.Set("fields1", emFlowFields1)
				q.Set("fields2", emFlowFields2)
				q.Set("ut", emFlowUT)
				u := joinURL(base, "/api/qt/stock/fflow/daykline/get?"+q.Encode())
				res, ferr := f.Get(ctx, u, map[string]string{"Referer": datacenterReferer})
				atomic.AddInt64(&reqCount, 1)
				part := Part{RunID: runID, Code: code, DateFrom: opt.Date, DateTo: opt.Date, Source: source + ":fflow", Attempts: 1}
				if ferr != nil {
					part.Status, part.Error = "failed", clipErr(ferr)
					if !opt.DryRun {
						_ = db.UpsertPart(ctx, part)
					}
					mu.Lock()
					failN++
					failedCodes = append(failedCodes, code)
					mu.Unlock()
					if n := atomic.AddInt64(&consecutive, 1); n >= 15 {
						logf("flow: %d consecutive failures, cooling down 15s (last: %v)", n, ferr)
						atomic.StoreInt64(&consecutive, 0)
						select {
						case <-ctx.Done():
						case <-time.After(15 * time.Second):
						}
					}
					continue
				}
				atomic.StoreInt64(&consecutive, 0)
				part.Attempts = res.Attempts
				part.RawSHA256 = res.SHA256
				rows, pst, perr := ParseFFlowDayKline(res.Body, code)
				if perr != nil {
					part.Status, part.Error = "failed", clipErr(perr)
					if !opt.DryRun {
						_ = db.UpsertPart(ctx, part)
					}
					mu.Lock()
					failN++
					failedCodes = append(failedCodes, code)
					mu.Unlock()
					continue
				}
				// 过滤：不写未来日期；forward 仅写目标日。
				toWrite := make([]FlowRow, 0, len(rows))
				for _, r := range rows {
					if r.Date > opt.Date {
						continue
					}
					if opt.Mode == "forward" && r.Date != opt.Date {
						continue
					}
					toWrite = append(toWrite, r)
				}
				if len(toWrite) == 0 {
					part.Status, part.Error = "failed", fmt.Sprintf("no row for target date %s (source rows=%d max=%s)", opt.Date, len(rows), rows[len(rows)-1].Date)
					if !opt.DryRun {
						_ = db.UpsertPart(ctx, part)
					}
					mu.Lock()
					failN++
					failedCodes = append(failedCodes, code)
					mu.Unlock()
					continue
				}
				if opt.DryRun {
					mu.Lock()
					okN++
					rowsTotal += len(toWrite)
					mu.Unlock()
					continue
				}
				werr := db.withTx(ctx, func(tx *sqlTx) error {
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
					for _, r := range toWrite {
						if _, e := stmt.ExecContext(ctx, r.Date, code, r.MainNet, r.SuperNet, r.BigNet, r.MidNet, r.SmallNet,
							r.MainRatio, r.SuperRatio, r.BigRatio, r.MidRatio, r.SmallRatio, r.Close, r.PctChg, source, now); e != nil {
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
					failedCodes = append(failedCodes, code)
					mu.Unlock()
					continue
				}
				part.Status, part.Rows = "ok", len(toWrite)
				part.DateFrom = toWrite[0].Date
				part.DateTo = toWrite[len(toWrite)-1].Date
				_ = db.UpsertPart(ctx, part)
				mu.Lock()
				okN++
				rowsTotal += len(toWrite)
				for _, r := range toWrite {
					rowsByDate[r.Date]++
				}
				if opt.Mode == "forward" {
					rowsTarget += len(toWrite)
				}
				mainMis += pst.MainMismatch
				ratioMis += pst.RatioMismatch
				anomalies += pst.Skipped
				if minDate == "" || toWrite[0].Date < minDate {
					minDate = toWrite[0].Date
				}
				if toWrite[len(toWrite)-1].Date > maxDate {
					maxDate = toWrite[len(toWrite)-1].Date
				}
				done := okN + failN + run.SkippedResume
				if done%progressEvery == 0 {
					el := time.Since(t0).Seconds()
					rate := float64(okN+failN) / el
					logf("flow progress: done=%d/%d ok=%d fail=%d rows=%d elapsed=%.0fs rate=%.2f/s", done, len(codes), okN, failN, rowsTotal, el, rate)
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
	run.OK, run.Failed, run.RowsTotal = okN, failN, rowsTotal
	run.RowsTargetDate = rowsTarget
	run.MinDate, run.MaxDate = minDate, maxDate
	run.MainMismatch, run.RatioMismatch, run.Anomalies = mainMis, ratioMis, anomalies
	run.Requests = int(reqCount)
	if run.ElapsedMS > 0 {
		run.EffectiveQPS = Round2(float64(okN+failN) / (float64(run.ElapsedMS) / 1000))
	}
	sort.Strings(failedCodes)
	if len(failedCodes) > 200 {
		failedCodes = failedCodes[:200]
	}
	run.FailedCodes = failedCodes
	if opt.Mode == "forward" && run.RowsTargetDate == 0 {
		run.Warnings = append(run.Warnings, "no_target_date_rows")
	}
	status := "ok"
	if failN > 0 {
		if okN == 0 {
			status = "failed"
		} else {
			status = "partial"
		}
	}
	run.RowsByDate = topRowsByDate(rowsByDate, 5)
	if !opt.DryRun {
		params, _ := json.Marshal(run)
		errMsg := ""
		if failN > 0 {
			errMsg = fmt.Sprintf("%d codes failed (first: %s)", failN, strings.Join(failedCodes, ","))
			if len(errMsg) > 600 {
				errMsg = errMsg[:600]
			}
		}
		_ = db.FinishRun(ctx, RunInfo{RunID: runID, Dataset: "fund_flow_daily", Source: source, Mode: opt.Mode, Status: status, RowsOK: rowsTotal, RowsFail: failN, ParamsJSON: string(params), Error: errMsg})
	}
	logf("flow done: run_id=%s ok=%d fail=%d skipped=%d rows=%d target_date_rows=%d min=%s max=%s elapsed=%.1fs rate=%.2f/s", runID, okN, failN, run.SkippedResume, rowsTotal, rowsTarget, minDate, maxDate, float64(run.ElapsedMS)/1000, run.EffectiveQPS)
	return run, nil
}

func emSecid(code string) string {
	c := strings.ToLower(strings.TrimSpace(code))
	switch {
	case strings.HasPrefix(c, "sh") && len(c) == 8:
		return "1." + c[2:]
	case strings.HasPrefix(c, "sz") && len(c) == 8:
		return "0." + c[2:]
	case strings.HasPrefix(c, "bj") && len(c) == 8:
		return "0." + c[2:]
	}
	return ""
}

func topRowsByDate(m map[string]int, n int) map[string]int {
	type kv struct {
		k string
		v int
	}
	list := make([]kv, 0, len(m))
	for k, v := range m {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].v != list[j].v {
			return list[i].v > list[j].v
		}
		return list[i].k < list[j].k
	})
	if len(list) > n {
		list = list[:n]
	}
	out := make(map[string]int, len(list))
	for _, x := range list {
		out[x.k] = x.v
	}
	return out
}

func clipErr(err error) string {
	if err == nil {
		return ""
	}
	s := err.Error()
	if len(s) > 300 {
		s = s[:300]
	}
	return s
}

func parseFloat(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" || s == "--" {
		return 0, fmt.Errorf("empty number")
	}
	var v float64
	_, err := fmt.Sscanf(s, "%g", &v)
	if err != nil {
		return 0, err
	}
	return v, nil
}

func absf(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// FlowValidation 是 12-16 资金流与东财 datacenter / 快照的对账结果。
type FlowValidation struct {
	Date                string   `json:"date"`
	FlowCodes           int      `json:"flow_codes"`
	DatacenterCodes     int      `json:"datacenter_codes"`
	MatchedCodes        int      `json:"matched_codes"`
	MainNetMatch        int      `json:"main_net_match"`
	MainNetMismatch     int      `json:"main_net_mismatch"`
	MismatchSamples     []string `json:"mismatch_samples,omitempty"`
	CloseChecked        int      `json:"close_checked"`
	CloseMatched        int      `json:"close_matched"`
	PctChecked          int      `json:"pct_checked"`
	PctMatched          int      `json:"pct_matched"`
	FlowOnlyCodes       int      `json:"flow_only_codes"`
	DatacenterOnlyCodes int      `json:"datacenter_only_codes"`
	Note                string   `json:"note"`
}

// ValidateFlowDate 把 mkt_fund_flow_daily 目标日与东财 datacenter PRIME_INFLOW（权威真实源）及快照 close/pct 对账。
func ValidateFlowDate(ctx context.Context, db *DB, f *Fetcher, date string, dcURL string, outDir string) (*FlowValidation, error) {
	if f == nil || f.Limiter == nil {
		nf, err := NewFetcher(DefaultQPS, 3)
		if err != nil {
			return nil, err
		}
		f = nf
	}
	dc, err := FetchDatacenterFlow(ctx, f, dcURL, date, func(format string, args ...any) { log.Printf("[forwarddata] "+format, args...) })
	if err != nil {
		return nil, err
	}
	rows, err := db.SQL.QueryContext(ctx, `SELECT code,main_net,close,pct_chg FROM mkt_fund_flow_daily WHERE date=?`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	flow := map[string][3]float64{}
	for rows.Next() {
		var c string
		var main, closePx, pct float64
		if err := rows.Scan(&c, &main, &closePx, &pct); err != nil {
			return nil, err
		}
		flow[c] = [3]float64{main, closePx, pct}
	}
	snapRows, _ := db.LoadSnapshot(ctx, date)
	snap := map[string]SnapshotRow{}
	for _, r := range snapRows {
		snap[r.Code] = r
	}
	v := &FlowValidation{Date: date, FlowCodes: len(flow), DatacenterCodes: len(dc.MainInflow), Note: "datacenter=RPT_DMSK_TS_STOCKNEW.PRIME_INFLOW（真实权威）；flow 来自 em_push2test；仅沪深"}
	for c, fr := range flow {
		dv, ok := dc.MainInflow[c]
		if !ok {
			v.FlowOnlyCodes++
			continue
		}
		v.MatchedCodes++
		if absf(fr[0]-dv) <= 1.0 {
			v.MainNetMatch++
		} else {
			v.MainNetMismatch++
			if len(v.MismatchSamples) < 20 {
				v.MismatchSamples = append(v.MismatchSamples, fmt.Sprintf("%s flow=%.0f dc=%.0f", c, fr[0], dv))
			}
		}
		if sr, ok := snap[c]; ok && sr.Close > 0 {
			v.CloseChecked++
			if absf(fr[1]-sr.Close) <= 0.005 {
				v.CloseMatched++
			}
		}
		if sr, ok := snap[c]; ok {
			v.PctChecked++
			if absf(fr[2]-sr.Pct) <= 0.02 {
				v.PctMatched++
			}
		}
	}
	for c := range dc.MainInflow {
		if _, ok := flow[c]; !ok {
			v.DatacenterOnlyCodes++
		}
	}
	return v, nil
}
