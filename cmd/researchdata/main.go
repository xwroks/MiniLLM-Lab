// Command researchdata 是 P1-01 研究数据管线首段 CLI：
//
//	init           幂等初始化 data/research.db schema
//	run            seed 快照清单 → 指数日线 → 股票 raw 日线（pilot/全市场）→ 交易日历 → 质量门报告
//	backfill-daily 仅执行股票日线回补（支持断点续跑/补齐）
//	quality        仅运行质量门并生成报告
//	status         查看研究库计数与最近运行
//
// 限速：搜狐 ≤2 QPS、并发 ≤2（硬上限）；不读写生产 data/aiguling.db。
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"aiguling/pkg/researchdata"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var err error
	switch cmd {
	case "init":
		err = cmdInit(args)
	case "run":
		err = cmdRun(ctx, args)
	case "backfill-daily":
		err = cmdBackfillDaily(ctx, args)
	case "quality":
		err = cmdQuality(ctx, args)
	case "collect-eod":
		err = cmdCollectEOD(ctx, args)
	case "collect-actions":
		err = cmdCollectActions(ctx, args)
	case "build-adj":
		err = cmdBuildAdj(ctx, args)
	case "export-g1":
		err = cmdExportG1(ctx, args)
	case "verify-g1":
		err = cmdVerifyG1(ctx, args)
	case "update-calendar":
		err = cmdUpdateCalendar(ctx, args)
	case "refresh-security":
		err = cmdRefreshSecurity(ctx, args)
	case "build-status":
		err = cmdBuildStatus(ctx, args)
	case "build-emotion":
		err = cmdBuildEmotion(ctx, args)
	case "classify-jumps":
		err = cmdClassifyJumps(ctx, args)
	case "calendar-check":
		err = cmdCalendarCheck(ctx, args)
	case "shadow-stfix":
		err = cmdShadowSTFix(ctx, args)
	case "rederive-eod-stfix":
		err = cmdRederiveEODSTFix(ctx, args)
	case "p0-merge":
		err = cmdP0Merge(ctx, args)
	case "status":
		err = cmdStatus(args)
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "未知子命令 %q\n\n", cmd)
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `用法:
  researchdata init           --db data/research.db
  researchdata run            --db data/research.db --snapshot reports/sprint0/backup/aiguling_pre_p0.db --tag pilot [--pilot-size 42] [--from 2024-01-02] [--to 2026-12-15] [--workers 2] [--qps 2] [--max-attempts 3] [--force] [--out reports/p1]
  researchdata run            --db data/research.db --tag full --all ...        # 全市场（约 5,580 只；2 QPS 下 ~50–60 分钟，建议后台/重定向日志）
  researchdata backfill-daily --db data/research.db --tag full --all [--codes-file ...] [--force] [--workers 2] [--qps 2]
  researchdata quality        --db data/research.db --tag pilot [--run-id ...] [--snapshot ...] [--out reports/p1]
  researchdata collect-actions --db data/research.db [--from 2024-01-02] [--to 2026-12-15] [--from-json FILE] [--out reports/g1/raw]
  researchdata build-adj      --db data/research.db [--from 2024-01-02] [--to 2026-12-15] [--out reports/g1/adj_summary.json]
  researchdata export-g1      --db data/research.db [--out data/snapshots] [--reports reports/g1] [--built-at "2026-12-16 ..."] [--adj-summary FILE]
  researchdata verify-g1      --db data/research.db [--snapshot ds-...] [--full-hash]
  researchdata update-calendar   --db data/research.db [--out reports/g1/calendar_summary.json]
  researchdata refresh-security  --db data/research.db [--out reports/g1/security_refresh.json]
  researchdata build-status      --db data/research.db [--out reports/g1/status_summary.json]
  researchdata build-emotion     --db data/research.db [--out reports/g1/emotion_summary.json]
  researchdata classify-jumps    --db data/research.db [--out reports/g1/dg06_jumps.json]
  researchdata calendar-check    --db data/research.db [--date auto]   # 退出码 0=开市 3=休市 4=日历未覆盖
  researchdata shadow-stfix      --db data/research.db [--date 2026-12-16] [--manifest reports/p1/forward/eod_20261216_manifest.json] [--out-dir reports/g1]  # 只读影子重算，不写库
  researchdata rederive-eod-stfix --db data/research.db [--date 2026-12-16] [--shadow reports/g1/st_fix_shadow_20261216.json] [--legacy-manifest reports/p1/forward/eod_20261216_manifest.json] [--forward-dir reports/p1/forward] [--g1-dir reports/g1] [--backup-json reports/g1/stfix_backup.json]  # 批准后的确定性 ST 补丁（单事务）
  researchdata p0-merge --phase name|delist|all [--db data/research.db] [--staging-name data/staging/p0_name] [--staging-delist data/staging/p0_delist] [--out-dir reports/g1]  # P0 合并：深市名称/ST PIT + 退市清单/日线/状态（task-28）
  researchdata status         --db data/research.db`)
}

// common 收集 run/quality/backfill 共用参数。
type common struct {
	db, snapshot, tag, from, to, out, codesFile string
	all, force                                  bool
	workers                                     int
	qps                                         float64
	maxAttempts                                 int
	pilotSize                                   int
}

func (c *common) bind(fs *flag.FlagSet, withSnapshot bool) {
	fs.StringVar(&c.db, "db", "data/research.db", "研究库路径（独立于 data/aiguling.db）")
	if withSnapshot {
		fs.StringVar(&c.snapshot, "snapshot", "reports/sprint0/backup/aiguling_pre_p0.db", "只读备份快照路径")
	}
	fs.StringVar(&c.tag, "tag", "pilot", "运行标签（pilot/full/自定义 a-z0-9_-）")
	fs.StringVar(&c.from, "from", researchdata.DefaultFrom, "起始交易日 YYYY-MM-DD")
	fs.StringVar(&c.to, "to", researchdata.DefaultTo, "结束交易日 YYYY-MM-DD")
	fs.StringVar(&c.out, "out", "reports/p1", "报告/清单输出目录")
	fs.BoolVar(&c.all, "all", false, "全市场（tag=full 时默认 true）")
	fs.BoolVar(&c.force, "force", false, "忽略已完成分片重新抓取")
	fs.IntVar(&c.workers, "workers", researchdata.MaxWorkers, "并发（硬上限 2）")
	fs.Float64Var(&c.qps, "qps", researchdata.DefaultQPS, "全局 QPS（硬上限 2）")
	fs.IntVar(&c.maxAttempts, "max-attempts", 3, "单票最大尝试次数（含首次）")
	fs.IntVar(&c.pilotSize, "pilot-size", 42, "pilot 抽样数量（默认 42）")
}

func cmdInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	fmt.Printf("[init] schema ok: %s\n", *dbPath)
	return nil
}

func cmdRun(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	var c common
	c.bind(fs, true)
	codesCSV := fs.String("codes", "", "显式代码列表（逗号分隔；优先于 pilot/all）")
	_ = fs.Parse(args)
	if c.all && strings.EqualFold(c.tag, "pilot") {
		c.tag = "full"
	}
	if strings.EqualFold(c.tag, "full") {
		c.all = true
	}
	var codes []string
	if strings.TrimSpace(*codesCSV) != "" {
		for _, s := range strings.Split(*codesCSV, ",") {
			if s = strings.TrimSpace(s); s != "" {
				codes = append(codes, s)
			}
		}
	}
	now := time.Now()
	opt := researchdata.RunOptions{
		DBPath: c.db, SnapshotPath: c.snapshot, Tag: c.tag, All: c.all, PilotSize: c.pilotSize,
		Codes: codes, From: c.from, To: c.to, Workers: c.workers, QPS: c.qps,
		MaxAttempts: c.maxAttempts, Force: c.force, OutDir: c.out,
	}
	_ = now
	run, err := researchdata.Run(ctx, opt)
	if err != nil {
		return err
	}
	fmt.Printf("\n[summary] tag=%s mode=%s codes=%d daily=%s rows=%d (ok=%d failed=%d skipped=%d) elapsed=%dms\n",
		run.Tag, run.Mode, run.CodeCount, run.Daily.Status, run.Daily.RowsOK, run.Daily.OK, run.Daily.Failed, run.Daily.Skipped, run.ElapsedMS)
	fmt.Printf("[summary] indices=%s (%d/%d ok) calendar open=%d closed=%d\n", run.Indices.Status, run.Indices.OK, run.Indices.Total, run.Calendar.OpenDays, run.Calendar.Closed)
	if run.Quality != nil {
		fmt.Printf("[summary] quality=%s checks=%d report=%s json=%s\n", run.Quality.Overall, len(run.Quality.Checks), run.Quality.ReportMD, run.Quality.ReportJSON)
		if run.Quality.Overall == "fail" {
			return errors.New("质量门存在 fail 项，详见报告")
		}
	}
	fmt.Printf("[summary] manifest=%s\n", run.RunManifest)
	return nil
}

func cmdBackfillDaily(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("backfill-daily", flag.ExitOnError)
	var c common
	c.bind(fs, false)
	_ = fs.Parse(args)
	if c.tag == "" {
		c.tag = "pilot"
	}
	start, err := researchdata.NormalizeDate(c.from)
	if err != nil {
		return err
	}
	end, err := researchdata.NormalizeDate(c.to)
	if err != nil {
		return err
	}
	db, err := researchdata.Open(c.db)
	if err != nil {
		return err
	}
	defer db.Close()
	var codes []string
	switch {
	case c.codesFile != "":
		codes, err = researchdata.ReadCodesFile(c.codesFile)
		if err != nil {
			return err
		}
	case c.all:
		rows, err := db.SQL.Query(`SELECT code FROM mkt_security ORDER BY code`)
		if err != nil {
			return err
		}
		for rows.Next() {
			var s string
			if rows.Scan(&s) == nil {
				codes = append(codes, s)
			}
		}
		rows.Close()
	default:
		return fmt.Errorf("backfill-daily 需要 --all（全市场）或 --codes-file（pilot 可用 run 子命令）")
	}
	if len(codes) == 0 {
		return fmt.Errorf("代码列表为空")
	}
	runID := researchdata.DefaultRunID("daily_bar", start, end, researchdata.SourceSohu, c.tag)
	sum, err := researchdata.BackfillDaily(ctx, db, researchdata.BackfillOptions{
		RunID: runID, Source: researchdata.SourceSohu, Start: start, End: end, Codes: codes,
		Workers: c.workers, QPS: c.qps, MaxAttempts: c.maxAttempts, Force: c.force,
	})
	if err != nil {
		return err
	}
	fmt.Printf("[summary] run=%s status=%s ok=%d failed=%d skipped=%d rows=%d attempts=%d retries=%d elapsed=%s\n",
		sum.RunID, sum.Status, sum.OK, sum.Failed, sum.Skipped, sum.RowsOK, sum.Attempts, sum.Retries, sum.Elapsed.Round(time.Second))
	return nil
}

func cmdQuality(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("quality", flag.ExitOnError)
	var c common
	c.bind(fs, false)
	runID := fs.String("run-id", "", "日线 run_id（空=按 tag/区间推导）")
	idxRunID := fs.String("index-run-id", "", "指数 run_id（空=按 tag/区间推导）")
	_ = fs.Parse(args)
	start, err := researchdata.NormalizeDate(c.from)
	if err != nil {
		return err
	}
	end, err := researchdata.NormalizeDate(c.to)
	if err != nil {
		return err
	}
	if *runID == "" {
		*runID = researchdata.DefaultRunID("daily_bar", start, end, researchdata.SourceSohu, c.tag)
	}
	if *idxRunID == "" {
		*idxRunID = researchdata.DefaultRunID("index_bar", start, end, researchdata.SourceSohu, c.tag)
	}
	db, err := researchdata.Open(c.db)
	if err != nil {
		return err
	}
	defer db.Close()
	sha := ""
	if c.snapshot != "" {
		if snap, serr := researchdata.ReadSnapshot(c.snapshot); serr == nil {
			sha = snap.Info.SHA256
		}
	}
	res, err := researchdata.RunQuality(ctx, db, researchdata.QualityOptions{
		DB: db, SnapshotID: c.tag, Label: strings.ToUpper(c.tag),
		RunID: *runID, IndexRunID: *idxRunID, OutDir: c.out, From: start, To: end,
		GeneratedAt:  time.Now().Format("2006-01-02 15:04:05"),
		Command:      fmt.Sprintf("researchdata quality --tag %s --run-id %s", c.tag, *runID),
		SnapshotPath: c.snapshot, SnapshotSHA: sha, Threshold: 98,
	})
	if err != nil {
		return err
	}
	fmt.Printf("[quality] overall=%s checks=%d (pass=%d warn=%d fail=%d info=%d) report=%s json=%s\n",
		res.Overall, len(res.Checks), res.Counts["pass"], res.Counts["warn"], res.Counts["fail"], res.Counts["info"], res.ReportMD, res.ReportJSON)
	if res.Overall == "fail" {
		return errors.New("质量门存在 fail 项")
	}
	return nil
}

func cmdStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	tables := []string{
		"mkt_security", "mkt_trading_calendar", "mkt_daily_bar", "mkt_index_bar", "mkt_adj_factor",
		"mkt_corporate_action", "mkt_security_status", "mkt_market_snapshot", "mkt_market_breadth_daily",
		"data_ingest_run", "data_ingest_part", "data_quality_report", "dataset_snapshot",
	}
	fmt.Printf("== research.db: %s ==\n", *dbPath)
	for _, t := range tables {
		var n int
		if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM ` + t).Scan(&n); err != nil {
			fmt.Printf("  %-26s ERR %v\n", t, err)
			continue
		}
		if n > 0 {
			fmt.Printf("  %-26s %d\n", t, n)
		}
	}
	fmt.Println("-- runs --")
	rows, err := db.SQL.Query(`SELECT run_id, dataset, source, status, rows_ok, rows_fail, started_at, finished_at FROM data_ingest_run ORDER BY started_at DESC, run_id LIMIT 12`)
	if err == nil {
		for rows.Next() {
			var runID, ds, src, st, started, finished string
			var ok, fail int
			if rows.Scan(&runID, &ds, &src, &st, &ok, &fail, &started, &finished) == nil {
				fmt.Printf("  %-46s %-10s %-8s ok=%d fail=%d %s..%s\n", runID, ds, st, ok, fail, started, finished)
			}
		}
		rows.Close()
	}
	var minD, maxD string
	_ = db.SQL.QueryRow(`SELECT COALESCE(MIN(date),''), COALESCE(MAX(date),'') FROM mkt_daily_bar`).Scan(&minD, &maxD)
	fmt.Printf("-- mkt_daily_bar date range: %s .. %s --\n", minD, maxD)
	var qN int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM data_quality_report`).Scan(&qN)
	fmt.Printf("-- quality rows: %d --\n", qN)
	if qRows, qerr := db.SQL.Query(`SELECT snapshot_id, COUNT(*), COALESCE(SUM(CASE WHEN status='pass' THEN 1 ELSE 0 END),0), COALESCE(SUM(CASE WHEN status='warn' THEN 1 ELSE 0 END),0), COALESCE(SUM(CASE WHEN status='fail' THEN 1 ELSE 0 END),0) FROM data_quality_report GROUP BY snapshot_id ORDER BY snapshot_id`); qerr == nil {
		for qRows.Next() {
			var snap string
			var n, pass, warn, fail int
			if qRows.Scan(&snap, &n, &pass, &warn, &fail) == nil {
				fmt.Printf("  snapshot=%-8s rows=%d pass=%d warn=%d fail=%d\n", snap, n, pass, warn, fail)
			}
		}
		qRows.Close()
	}
	return nil
}

// cmdCollectEOD 执行 P1-02 T0 前向 EOD 采集（全市场富字段快照 + 宽度/情绪 + 涨停池）。
// 仅支持当日实时 EOD（15:05 后；--dry-run 可在盘中验证但不写库/不落正式文件）。
func cmdCollectEOD(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("collect-eod", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径（独立于生产 data/aiguling.db）")
	date := fs.String("date", "auto", "采集日：auto=当日（必须为运行日；实时源不能回补历史）")
	outDir := fs.String("out", "reports/p1/forward", "输出目录（manifest/quality/summary）")
	qps := fs.Float64("qps", researchdata.DefaultQPS, "全局 QPS（硬上限 2）")
	workers := fs.Int("workers", researchdata.MaxWorkers, "并发（硬上限 2）")
	maxAttempts := fs.Int("max-attempts", 3, "每页最大尝试次数")
	source := fs.String("source", "auto", "auto|eastmoney|sina")
	dryRun := fs.Bool("dry-run", false, "抓取/派生/质量但不写 DB、不写正式产物（仅落 eod_<date>_dryrun.json）")
	allowIntraday := fs.Bool("allow-intraday", false, "允许 15:05 前写入（不推荐；默认拒绝）")
	force := fs.Bool("force", false, "允许覆盖同日已有快照（默认同日重跑也覆盖；保留显式参数）")
	retryBaseMS := fs.Int("retry-base-ms", 500, "重试退避基数（毫秒）")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	now := time.Now
	res, err := researchdata.CollectEOD(ctx, researchdata.EODOptions{
		DB: db, Date: *date, OutDir: *outDir, QPS: *qps, Workers: *workers, MaxAttempts: *maxAttempts,
		RetryBase: time.Duration(*retryBaseMS) * time.Millisecond, Source: *source,
		DryRun: *dryRun, AllowIntraday: *allowIntraday, Force: *force, Now: now,
	})
	if err != nil {
		fmt.Printf("[eod] FAILED: %v\n", err)
		return err
	}
	m := res.Manifest
	fmt.Printf("[eod] date=%s run=%s source=%s fallback=%v quality=%s rows=%d valid=%d missing=%d halt=%d st=%d new=%d limit_up=%d limit_down=%d broken=%d temp=%d amount=%.0f elapsed=%dms\n",
		m.Date, m.RunID, m.SourceKind, m.FallbackUsed, m.QualityOverall, m.SnapshotRows, m.ValidRows, m.MissingRows, m.HaltRows,
		m.Counts["st"], m.Counts["new"], m.Counts["limit_up"], m.Counts["limit_down"], m.Counts["broken"], m.Breadth.Temperature, m.Breadth.Amount, m.ElapsedMS)
	for _, c := range m.Checks {
		if c.Status != "pass" && c.Status != "info" {
			fmt.Printf("[eod] %s %s: %s | %s\n", strings.ToUpper(c.Status), c.ID, c.Observed, c.Detail)
		}
	}
	if *dryRun {
		if res.SummaryPath != "" {
			fmt.Printf("[eod] DRY-RUN manifest=%s\n", res.SummaryPath)
		}
		return nil
	}
	fmt.Printf("[eod] manifest=%s quality=%s summary=%s raw_sha256=%s summary_sha256=%s\n", res.ManifestPath, res.QualityPath, res.SummaryPath, m.RawSHA256, m.SummarySHA256)
	if m.QualityOverall == "fail" {
		return errors.New("EOD 质量门存在 fail 项，详见质量摘要")
	}
	return nil
}

// cmdCollectActions 采集/导入东财 RPT_SHAREBONUS_DET 全市场公司行为 → mkt_corporate_action。
func cmdCollectActions(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("collect-actions", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	from := fs.String("from", researchdata.G1StartDate, "起始除权日 YYYY-MM-DD")
	to := fs.String("to", researchdata.G1EndDate, "结束除权日 YYYY-MM-DD")
	fromJSON := fs.String("from-json", "", "从已保存原始行 JSON 导入（离线可复现）；空=实时抓取东财 datacenter-web")
	outDir := fs.String("out", "reports/g1/raw", "原始证据输出目录")
	summary := fs.String("summary", "reports/g1/actions_summary.json", "摘要输出路径")
	qps := fs.Float64("qps", 2, "抓取 QPS 上限（串行分页）")
	baseURL := fs.String("base-url", "", "东财 datacenter 基地址（测试/代理用）")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	res, err := researchdata.CollectActions(ctx, researchdata.ActionsOptions{
		DB: db, From: *from, To: *to, FromJSON: *fromJSON, OutDir: *outDir, QPS: *qps, BaseURL: *baseURL,
	})
	if err != nil {
		return err
	}
	if b, e := json.MarshalIndent(res, "", " "); e == nil {
		_ = os.MkdirAll("reports/g1", 0o755)
		_ = os.WriteFile(*summary, append(b, '\n'), 0o644)
	}
	fmt.Printf("[actions] run=%s method=%s events=%d action_rows=%d (cash=%d bonus=%d both=%d) raw_rows=%d dedup=%d in_range=%d out_of_range=%d unmapped=%d raw=%s sha=%s\n",
		res.RunID, res.Method, res.Events, res.ActionRows, res.CashEvents, res.BonusEvents, res.BothEvents,
		res.RawRows, res.DedupRows, res.InRangeRows, res.OutOfRangeRows, res.UnmappedRows, res.RawFile, res.RawSHA256)
	return nil
}

// cmdBuildAdj 计算后复权累计因子、回填 mkt_daily_bar.adj_factor、生成 mkt_daily_bar_qfq。
func cmdBuildAdj(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("build-adj", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	from := fs.String("from", researchdata.G1StartDate, "起始日")
	to := fs.String("to", researchdata.G1EndDate, "结束日")
	out := fs.String("out", "reports/g1/adj_summary.json", "摘要输出路径")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	lastLog := time.Now()
	res, err := researchdata.BuildAdjFactors(ctx, researchdata.AdjOptions{
		DB: db, Start: *from, End: *to, WriteQFQ: true,
		Progress: func(msg string) {
			if time.Since(lastLog) >= 10*time.Second {
				fmt.Println(msg)
				lastLog = time.Now()
			}
		},
	})
	if err != nil {
		return err
	}
	if b, e := json.MarshalIndent(res, "", " "); e == nil {
		_ = os.MkdirAll("reports/g1", 0o755)
		_ = os.WriteFile(*out, append(b, '\n'), 0o644)
	}
	fmt.Printf("[build-adj] codes=%d bars=%d events=%d em_matched=%d em_unmatched=%d ratio_lt1=%d adj_rows=%d bar_updates=%d qfq_rows=%d max_adj=%.6f max_ret_diff=%.4fpp(over0.05=%d) em_only=%d(no_bar=%d with_bar=%d) anomalies=%d elapsed=%dms\n",
		res.Codes, res.Bars, res.Events, res.EMMatched, res.EMUnmatched, res.RatioLt1, res.AdjRows, res.BarUpdates, res.QFQRows,
		res.MaxAdj, res.MaxReturnDiff, res.ReturnDiffOver, res.EMOnly, res.EMOnlyNoBar, res.EMOnlyWithBar, res.AnomalyTotal, res.ElapsedMS)
	return nil
}

// cmdExportG1 导出 15 只核心池+sh000300 复权回测数据集、计算全库表指纹并冻结 dataset_snapshot。
func cmdExportG1(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("export-g1", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	outRoot := fs.String("out", "data/snapshots", "快照根目录")
	reportsDir := fs.String("reports", "reports/g1", "报告输出目录")
	adjSummary := fs.String("adj-summary", "reports/g1/adj_summary.json", "build-adj 摘要路径（存在则写入 manifest）")
	builtAt := fs.String("built-at", "", "冻结时间（空=当前 CST；复现可固定）")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	res, err := researchdata.ExportG1Snapshot(ctx, researchdata.G1ExportOptions{
		DB: db, SnapRoot: *outRoot, ReportsDir: *reportsDir, AdjSummaryPath: *adjSummary, BuiltAt: *builtAt,
		Progress: func(msg string) { fmt.Println(msg) },
	})
	if err != nil {
		return err
	}
	fmt.Printf("[export-g1] snapshot=%s dataset_snapshot=%s manifest_sha=%s dataset_manifest_sha=%s overall=%s dir=%s latest=%s backtest=%s elapsed=%dms\n",
		res.SnapshotID, res.DatasetSnapshotID, res.ManifestSHA256, res.DatasetManifestSHA256, res.Overall,
		res.SnapshotDir, res.LatestDir, res.BacktestFile, res.ElapsedMS)
	return nil
}

// cmdVerifyG1 只读校验 dataset_snapshot（manifest 指纹/文件 SHA/表行数；--full-hash 重算表内容 SHA）。
func cmdVerifyG1(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("verify-g1", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	snapshot := fs.String("snapshot", "", "snapshot_id（空=最新 built_at）")
	fullHash := fs.Bool("full-hash", false, "重算全部表内容 SHA（较慢）")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	res, err := researchdata.VerifyG1Snapshot(ctx, db, *snapshot, *fullHash)
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(res, "", " ")
	fmt.Println(string(b))
	if !res.OK {
		return errors.New("verify-g1: 校验失败")
	}
	return nil
}

func g1AnyFail(checks []researchdata.G1QualityCheck) bool {
	for _, c := range checks {
		if c.Status == "fail" {
			return true
		}
	}
	return false
}

// cmdUpdateCalendar 补齐 2026-12-16..12-31 与 2027 交易日历。
func cmdUpdateCalendar(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("update-calendar", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	out := fs.String("out", "reports/g1/calendar_summary.json", "摘要输出路径")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	res, err := researchdata.UpdateG1Calendar(ctx, db, time.Now())
	if err != nil {
		return err
	}
	if b, e := json.MarshalIndent(res, "", " "); e == nil {
		_ = os.MkdirAll("reports/g1", 0o755)
		_ = os.WriteFile(*out, append(b, '\n'), 0o644)
	}
	fmt.Printf("[calendar] added=%d updated=%d 2026-12-16..31 open=%d closed=%d | 2027 open=%d closed=%d holidays_workday=%d | total_open=%d\n",
		res.Added, res.Updated, res.OpenDays2026Rest, res.Closed2026Rest, res.OpenDays2027, res.Closed2027, res.HolidayWorkdays, res.OpenDaysTotal)
	if g1AnyFail(res.Checks) {
		return errors.New("update-calendar: 检查项 fail")
	}
	return nil
}

// cmdRefreshSecurity 刷新 mkt_security（list_date 回填/名称 ST 对齐/新增代码）。
func cmdRefreshSecurity(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("refresh-security", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	out := fs.String("out", "reports/g1/security_refresh.json", "摘要输出路径")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	res, err := researchdata.RefreshG1Security(ctx, db, time.Now())
	if err != nil {
		return err
	}
	if b, e := json.MarshalIndent(res, "", " "); e == nil {
		_ = os.MkdirAll("reports/g1", 0o755)
		_ = os.WriteFile(*out, append(b, '\n'), 0o644)
	}
	fmt.Printf("[refresh-security] total=%d list_date_filled=%d post2024=%d pre2024_unknown=%d name_st_changed=%d added=%d snapshot_missing=%d delisted_known=%d\n",
		res.Total, res.ListDateFilled, res.ListDatePost2024, res.ListDatePre2024Unk, res.NameOrSTChanged, res.AddedFromSnapshot, res.SnapshotMissing, res.DelistedKnown)
	return nil
}

// cmdBuildStatus 构建 mkt_security_status（全市场 3 年逐日）。
func cmdBuildStatus(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("build-status", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	out := fs.String("out", "reports/g1/status_summary.json", "摘要输出路径")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	lastLog := time.Now()
	res, err := researchdata.BuildSecurityStatus(ctx, researchdata.StatusOptions{DB: db, Progress: func(msg string) {
		if time.Since(lastLog) >= 10*time.Second {
			fmt.Println(msg)
			lastLog = time.Now()
		}
	}})
	if err != nil {
		return err
	}
	if b, e := json.MarshalIndent(res, "", " "); e == nil {
		_ = os.MkdirAll("reports/g1", 0o755)
		_ = os.WriteFile(*out, append(b, '\n'), 0o644)
	}
	fmt.Printf("[build-status] rows=%d bars=%d suspended=%d no_limit=%d(known=%d inferred_old=%d) band_inferred=%d band_mismatch=%d limit_up=%d limit_down=%d broken=%d elapsed=%dms\n",
		res.Rows, res.Bars, res.SuspendedRows, res.NoLimitRows, res.NoLimitKnownNew, res.NoLimitInferredOld, res.BandInferredRows, res.BandMismatchRows, res.LimitUpRows, res.LimitDownRows, res.BrokenRows, res.ElapsedMS)
	if g1AnyFail(res.Checks) {
		return errors.New("build-status: 检查项 fail")
	}
	return nil
}

// cmdBuildEmotion 重建 3 年宽度/情绪与涨停池，并做 12-09/12-15 与 12-16 回归。
func cmdBuildEmotion(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("build-emotion", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	out := fs.String("out", "reports/g1/emotion_summary.json", "摘要输出路径")
	baseline := fs.String("baseline-db", "reports/sprint0/backup/aiguling_pre_p0.db", "生产 EOD 基线库（只读）")
	manifest := fs.String("eod-manifest", "reports/p1/forward/eod_20261216_manifest.json", "12-16 EOD manifest")
	only1216 := fs.Bool("only-1216", false, "仅刷新 12-16 回归/检查（不重跑 3 年重建；用于 ST 重导后）")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	opt := researchdata.EmotionOptions{DB: db, BaselineDB: *baseline, EODManifestPath: *manifest,
		Progress: func(msg string) { fmt.Println(msg) }}
	var res *researchdata.EmotionSummary
	if *only1216 {
		res, err = researchdata.RefreshEmotion1216(ctx, opt, *out, *out)
	} else {
		res, err = researchdata.BuildEmotion(ctx, opt)
	}
	if err != nil {
		return err
	}
	if b, e := json.MarshalIndent(res, "", " "); e == nil {
		_ = os.MkdirAll("reports/g1", 0o755)
		_ = os.WriteFile(*out, append(b, '\n'), 0o644)
	}
	fmt.Printf("[build-emotion] breadth=%d (%s..%s) pool=%d(up=%d down=%d broken=%d) preserved1216=%v elapsed=%dms\n",
		res.BreadthRows, res.BreadthStart, res.BreadthEnd, res.LimitPoolRows, res.LimitUpRows, res.LimitDownRows, res.BrokenRows, res.Preserved1216, res.ElapsedMS)
	for _, rg := range res.RegressionProd {
		fmt.Printf("[emotion] prod-regression %s status=%s diffs=%v\n", rg.Date, rg.Status, rg.Diffs)
	}
	if res.Regression1216 != nil {
		fmt.Printf("[emotion] 1216-snapshot-regression status=%s rebuilt_temp=%d base_temp=%v diffs=%v\n", res.Regression1216.Status, res.Regression1216.Rebuilt.Temperature, res.Regression1216.Base["temperature"], res.Regression1216.Diffs)
	}
	fmt.Printf("[emotion] 1216-limit-pool-check=%v\n", res.LimitPool1216)
	if g1AnyFail(res.Checks) {
		return errors.New("build-emotion: 检查项 fail")
	}
	return nil
}

// cmdClassifyJumps DG-06 294 跳变分类 + sh601091 专项审计。
func cmdClassifyJumps(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("classify-jumps", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	out := fs.String("out", "reports/g1/dg06_jumps.json", "摘要输出路径")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	res, err := researchdata.ClassifyDG06Jumps(ctx, db)
	if err != nil {
		return err
	}
	if b, e := json.MarshalIndent(res, "", " "); e == nil {
		_ = os.MkdirAll("reports/g1", 0o755)
		_ = os.WriteFile(*out, append(b, '\n'), 0o644)
	}
	fmt.Printf("[classify-jumps] total=%d counts=%v unresolved=%d sh601091_first=%s before=%d verdict_len=%d\n",
		res.Total, res.Counts, len(res.Unresolved), res.Sh601091First, res.Sh601091Before, len(res.Sh601091Verdict))
	for _, r := range res.Sh601091 {
		fmt.Printf("  sh601091 %s close=%.2f pre=%.2f pct=%+.2f%% raw=%+.2f%% day=%d class=%s\n", r.Date, r.Close, r.PreClose, r.PctChg, r.RawRet, r.ListDay, r.Class)
	}
	if g1AnyFail(res.Checks) {
		return errors.New("classify-jumps: 检查项 fail")
	}
	return nil
}

// cmdCalendarCheck 供 run_eod.ps1 等脚本做日历守卫：0=开市；3=休市（应跳过）；4=日历未覆盖（脚本按周末/工作日决定）。
func cmdCalendarCheck(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("calendar-check", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	date := fs.String("date", "auto", "日期 YYYY-MM-DD；auto=当日")
	_ = fs.Parse(args)
	now := time.Now()
	d := *date
	if d == "" || d == "auto" {
		d = now.Format("2006-01-02")
	}
	if _, err := researchdata.NormalizeDate(d); err != nil {
		return err
	}
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	var isOpen int
	var note, src string
	err = db.SQL.QueryRowContext(ctx, `SELECT is_open,note,source FROM mkt_trading_calendar WHERE date=?`, d).Scan(&isOpen, &note, &src)
	if err == nil {
		if isOpen == 1 {
			fmt.Printf("[calendar-check] date=%s state=open note=%q source=%q\n", d, note, src)
			return nil
		}
		fmt.Printf("[calendar-check] date=%s state=closed note=%q source=%q\n", d, note, src)
		os.Exit(3)
	}
	// 未覆盖：周末→休市(3)；工作日→未知(4)。
	if t, perr := time.ParseInLocation("2006-01-02", d, time.Local); perr == nil {
		if wd := t.Weekday(); wd == time.Saturday || wd == time.Sunday {
			fmt.Printf("[calendar-check] date=%s state=closed_weekend note=not_in_calendar\n", d)
			os.Exit(3)
		}
	}
	fmt.Printf("[calendar-check] date=%s state=unknown_weekday note=not_in_calendar\n", d)
	os.Exit(4)
	return nil
}

// cmdShadowSTFix 只读影子重算：修正后 ST 10% 规则下 12-16 flags/breadth/limit pool 预览；不写 data/research.db。
// 默认读 reports/p1/forward/eod_20261216_manifest.json 作为指数/prevAmount/旧 breadth 权威输入；输出 reports/g1/st_fix_shadow_<date>.{json,md}。
func cmdShadowSTFix(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("shadow-stfix", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径（只读打开）")
	date := fs.String("date", "2026-12-16", "日期 YYYY-MM-DD")
	manifest := fs.String("manifest", "", "EOD manifest 路径（默认 reports/p1/forward/eod_<yyyymmdd>_manifest.json）")
	outDir := fs.String("out-dir", "reports/g1", "输出目录（st_fix_shadow_<yyyymmdd>.{json,md}）")
	_ = fs.Parse(args)
	if _, err := researchdata.NormalizeDate(*date); err != nil {
		return err
	}
	proof := researchdata.STFixReadOnly(*dbPath)
	sqlDB, err := researchdata.OpenReadOnly(*dbPath)
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	mp := *manifest
	if mp == "" {
		mp = filepath.Join("reports", "p1", "forward", "eod_"+strings.ReplaceAll(*date, "-", "")+"_manifest.json")
	}
	res, err := researchdata.ShadowSTFix(ctx, sqlDB, *date, mp)
	if err != nil {
		return err
	}
	researchdata.STFixReadOnlyFinish(&proof)
	res.ReadOnly = proof
	jsonPath, mdPath, err := researchdata.WriteSTFixShadow(res, *outDir)
	if err != nil {
		return err
	}
	flags := res.Flags
	oldT, _ := flags["old_totals"].(map[string]int)
	newT, _ := flags["new_totals"].(map[string]int)
	br, _ := res.Breadth["new_fixed"].(researchdata.STFixBreadthSide)
	oldB, _ := res.Breadth["old_manifest"].(researchdata.STFixBreadthSide)
	fmt.Printf("[shadow-stfix] %s diff_rows=%d non_st=%d | flags old=%v new=%v | breadth limit_up %d→%d limit_down %d→%d broken %d→%d seal %.2f→%.2f temp %d→%d | pool %d→%d (removed=%d added=%d board_changed=%d) | all_ok=%v | read_only_unchanged=%v\n",
		*date, len(res.DiffRows), flags["non_st_diff_rows"], oldT, newT,
		oldB.LimitUp, br.LimitUp, oldB.LimitDown, br.LimitDown, oldB.Broken, br.Broken, oldB.SealRate, br.SealRate, oldB.Temperature, br.Temperature,
		res.LimitPool.OldRows, res.LimitPool.NewRows, len(res.LimitPool.Removed), len(res.LimitPool.Added), len(res.LimitPool.BoardChanged),
		res.Verification["all_ok"], proof.Unchanged)
	fmt.Printf("[shadow-stfix] wrote %s ; %s\n", jsonPath, mdPath)
	return nil
}

// cmdRederiveEODSTFix 执行经批准的 12-16 ST 10% 确定性补丁（task-25；不重抓源、不改 legacy 证据；单事务、幂等）。
func cmdRederiveEODSTFix(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("rederive-eod-stfix", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	date := fs.String("date", "2026-12-16", "日期 YYYY-MM-DD")
	shadow := fs.String("shadow", "reports/g1/st_fix_shadow_20261216.json", "已批准 shadow JSON")
	legacy := fs.String("legacy-manifest", "", "legacy EOD manifest 路径（默认 reports/p1/forward/eod_<yyyymmdd>_manifest.json）")
	forwardDir := fs.String("forward-dir", "reports/p1/forward", "stfix 证据输出目录")
	g1Dir := fs.String("g1-dir", "reports/g1", "st_fix_applied 输出目录")
	backupJSON := fs.String("backup-json", "reports/g1/stfix_backup.json", "写前备份记录 JSON")
	_ = fs.Parse(args)
	if _, err := researchdata.NormalizeDate(*date); err != nil {
		return err
	}
	lm := *legacy
	if lm == "" {
		lm = filepath.Join("reports", "p1", "forward", "eod_"+strings.ReplaceAll(*date, "-", "")+"_manifest.json")
	}
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	res, err := researchdata.ApplyEODSTFix(ctx, db, *date, *shadow, lm, *forwardDir, *g1Dir, *backupJSON, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("[rederive-eod-stfix] %s\n", researchdata.StfixApplySummaryLine(res))
	fmt.Printf("[rederive-eod-stfix] pre=%v\n", res.PreState)
	fmt.Printf("[rederive-eod-stfix] post=%v\n", res.PostState)
	fmt.Printf("[rederive-eod-stfix] removed=%d added=%d board_changed=%d\n", len(res.PoolRemoved), len(res.PoolAdded), len(res.PoolChanged))
	if mp, ok := res.Files["stfix_manifest"].(map[string]any); ok {
		fmt.Printf("[rederive-eod-stfix] evidence: %v (sha %v); summary sha=%s\n", mp["path"], mp["sha256"], res.StfixSumSHA)
	}
	return nil
}

// cmdP0Merge 执行 P0 合并（task-28）：--phase name（P0-B）/ delist（P0-A）/ all。
func cmdP0Merge(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("p0-merge", flag.ExitOnError)
	dbPath := fs.String("db", "data/research.db", "研究库路径")
	phase := fs.String("phase", "all", "name|delist|all")
	stName := fs.String("staging-name", "data/staging/p0_name", "P0-B staging 目录")
	stDelist := fs.String("staging-delist", "data/staging/p0_delist", "P0-A staging 目录")
	outDir := fs.String("out-dir", "reports/g1", "结果 JSON 输出目录")
	_ = fs.Parse(args)
	db, err := researchdata.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	now := time.Now()
	if *phase == "name" || *phase == "all" {
		r, err := researchdata.ApplyP0Name(ctx, db, *stName, now)
		if err != nil {
			return err
		}
		p := filepath.Join(*outDir, "p0_merge_name.json")
		if err := researchdata.P0WriteJSON(p, r); err != nil {
			return err
		}
		for _, c := range r.Checks {
			fmt.Printf("[p0-name] %s %s: %s\n", c.ID, strings.ToUpper(c.Status), c.Observed)
		}
		fmt.Printf("[p0-name] all_ok=%v -> %s\n", r.AllOK, p)
		if !r.AllOK {
			return errors.New("p0-name: 检查项 fail")
		}
	}
	if *phase == "delist" || *phase == "all" {
		r, err := researchdata.ApplyP0Delist(ctx, db, *stDelist, now)
		if err != nil {
			return err
		}
		p := filepath.Join(*outDir, "p0_merge_delist.json")
		if err := researchdata.P0WriteJSON(p, r); err != nil {
			return err
		}
		for _, c := range r.Checks {
			fmt.Printf("[p0-delist] %s %s: %s\n", c.ID, strings.ToUpper(c.Status), c.Observed)
		}
		fmt.Printf("[p0-delist] all_ok=%v -> %s\n", r.AllOK, p)
		if !r.AllOK {
			return errors.New("p0-delist: 检查项 fail")
		}
	}
	return nil
}
