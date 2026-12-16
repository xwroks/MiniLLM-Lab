// cmd/forwarddata 是 P1-02 前向采集命令入口：
//
//	probe-sources / collect-sector / collect-minute / collect-flow / validate-flow /
//	collect-news / collect-intraday / collect-auction / collect-ext
//
// 只写 data/research.db 前向表与 reports/p1/forward/**；不写生产库、不改业务包/config、不注册 OS 任务。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"aiguling/pkg/forwarddata"
)

const defaultOutDir = "reports/p1/forward"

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
	case "probe-sources":
		err = cmdProbe(ctx, args)
	case "collect-sector":
		err = cmdSector(ctx, args)
	case "collect-minute":
		err = cmdMinute(ctx, args)
	case "collect-flow":
		err = cmdFlow(ctx, args)
	case "collect-flow-daily":
		err = cmdFlowDaily(ctx, args)
	case "validate-flow":
		err = cmdValidateFlow(ctx, args)
	case "collect-news":
		err = cmdNews(ctx, args)
	case "collect-intraday":
		err = cmdIntraday(ctx, args)
	case "collect-auction":
		err = cmdAuction(ctx, args)
	case "collect-ext":
		err = cmdExt(ctx, args)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `forwarddata — P1-02 前向采集

Commands:
  probe-sources   --out DIR                               # 源可用性探测证据 probes_p1_02b.json
  collect-sector  --db PATH --date 2026-12-16 [--dry-run] # 新浪行业/概念日度+成分 → mkt_sector_daily/member
  collect-minute  --db PATH --date 2026-12-16 [--pool-limit 800] [--codes-file F] [--resume]
  collect-flow    --db PATH --date 2026-12-16 --mode backfill|forward [--limit 20] [--resume]
  collect-flow-daily --db PATH --date 2026-12-16                  # 当日全市场五档资金流（clist+datacenter 三重校验）
  validate-flow   --db PATH --date 2026-12-16             # 与东财 datacenter PRIME_INFLOW 对账
  collect-news    --db PATH [--loop --interval 90s] [--body-limit 6]
  collect-intraday --db PATH (--loop | --once | --replay-snapshot) [--dry-run]
  collect-auction --db PATH --mode live|open-fallback [--times 09:20,09:23,09:25]
  collect-ext     --db PATH --date 2026-12-16             # 快照扩展字段 → 独立表 mkt_market_snapshot_ext

Common flags: --out reports/p1/forward --qps 2 --workers 2 --max-attempts 3 --dry-run
约束：每源 ≤2 QPS、并发 ≤2；SQLite WAL + busy_timeout=30s + 短事务；仅写前向表 + fwd-* run 记录。`)
}

func commonFlags(fs *flag.FlagSet) (db, date, out *string, qps *float64, workers, maxAttempts *int, dry *bool) {
	db = fs.String("db", "data/research.db", "research.db path")
	date = fs.String("date", "auto", "YYYY-MM-DD or auto(today CST)")
	out = fs.String("out", defaultOutDir, "output dir for summary/evidence")
	qps = fs.Float64("qps", 2, "per-source QPS (<=2)")
	workers = fs.Int("workers", 2, "workers (<=2)")
	maxAttempts = fs.Int("max-attempts", 3, "HTTP max attempts")
	dry = fs.Bool("dry-run", false, "fetch/parse only; no DB writes")
	return
}

func resolveDate(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "auto" {
		return forwarddata.TodayCST(), nil
	}
	if _, err := time.ParseInLocation("2006-01-02", s, time.FixedZone("CST", 8*3600)); err != nil {
		return "", fmt.Errorf("invalid --date %q (want YYYY-MM-DD or auto)", s)
	}
	return s, nil
}

func openDB(path string) (*forwarddata.DB, error) {
	db, err := forwarddata.Open(path)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func printJSON(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}

func cmdProbe(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("probe-sources", flag.ContinueOnError)
	out := fs.String("out", defaultOutDir, "output dir")
	qps := fs.Float64("qps", 2, "qps")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rep, err := forwarddata.RunProbes(ctx, forwarddata.ProbeOptions{OutDir: *out, QPS: *qps})
	if err != nil {
		return err
	}
	printJSON(map[string]any{"probes": len(rep.Probes), "out": filepath.Join(*out, "probes_p1_02b.json"), "conclusions": rep.Conclusions})
	return nil
}

func cmdSector(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("collect-sector", flag.ContinueOnError)
	dbp, date, out, qps, workers, maxAttempts, dry := commonFlags(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := resolveDate(*date)
	if err != nil {
		return err
	}
	db, err := openDB(*dbp)
	if err != nil {
		return err
	}
	defer db.Close()
	run, err := forwarddata.CollectSectors(ctx, db, forwarddata.SectorOptions{
		Date: d, OutDir: *out, QPS: *qps, Workers: *workers, MaxAttempts: *maxAttempts, DryRun: *dry,
	})
	if err != nil {
		return err
	}
	if !*dry && *out != "" {
		_ = forwarddata.WriteJSONFile(filepath.Join(*out, "sector_"+strings.ReplaceAll(d, "-", "")+"_summary.json"), run)
	}
	printJSON(map[string]any{
		"run_id": run.RunID, "date": run.Date, "daily_rows": run.DailyRows,
		"industry_daily": run.IndustryDaily, "concept_daily": run.ConceptDaily,
		"member_rows": run.MemberRows, "failed_boards": len(run.FailedBoards),
		"flow_stocks": run.FlowStocks, "elapsed_ms": run.ElapsedMS, "warnings": run.Warnings,
		"coverage_note": "新浪行业49/概念172；不达 80/300 目标（东财 push2 被阻断），已记 gap",
	})
	return nil
}

func cmdMinute(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("collect-minute", flag.ContinueOnError)
	dbp, date, out, qps, workers, maxAttempts, dry := commonFlags(fs)
	poolLimit := fs.Int("pool-limit", 800, "pool size (top N by snapshot amount, SH/SZ)")
	codesFile := fs.String("codes-file", "", "optional explicit codes file")
	resume := fs.Bool("resume", false, "skip codes already stored for trade_date")
	dryLimit := fs.Int("dry-limit", 3, "codes to fetch in dry-run")
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := resolveDate(*date)
	if err != nil {
		return err
	}
	db, err := openDB(*dbp)
	if err != nil {
		return err
	}
	defer db.Close()
	run, err := forwarddata.CollectMinute(ctx, forwarddata.MinuteOptions{
		DB: db, Date: d, OutDir: *out, PoolLimit: *poolLimit, CodesFile: *codesFile,
		QPS: *qps, Workers: *workers, MaxAttempts: *maxAttempts, Resume: *resume, DryRun: *dry, DryLimit: *dryLimit,
	})
	if err != nil {
		return err
	}
	printJSON(map[string]any{
		"run_id": run.RunID, "date": run.Date, "pool_size": run.PoolSize, "ok": run.OK, "failed": run.Failed,
		"coverage_pct": run.CoveragePct, "bars_total": run.BarsTotal, "min_bars": run.MinBars, "max_bars": run.MaxBars,
		"by_board": run.ByBoard, "first_bar": run.FirstBar, "last_bar": run.LastBar,
		"elapsed_ms": run.ElapsedMS, "effective_qps": run.EffectiveQPS, "pool_file": run.PoolFile,
		"pool_ref_date": run.PoolRefDate, "pool_rule": run.PoolRule,
		"failed_samples": run.FailedSamples, "warnings": run.Warnings, "dry_run": run.DryRun,
	})
	return nil
}

func cmdFlow(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("collect-flow", flag.ContinueOnError)
	dbp, date, out, qps, workers, maxAttempts, dry := commonFlags(fs)
	mode := fs.String("mode", "backfill", "backfill(120d)|forward(target date only)")
	limit := fs.Int("limit", 0, "limit codes (0=all SH/SZ)")
	codesFile := fs.String("codes-file", "", "optional codes file")
	runID := fs.String("run-id", "", "explicit run id")
	resume := fs.Bool("resume", false, "skip codes already present in DB")
	baseURL := fs.String("base-url", forwarddata.EMFlowBaseProduction, "fflow base URL (120d 回补需东财生产 push2his；push2test 历史行不可信，勿用于回补)")
	sourceTag := fs.String("source-tag", "", "source tag override")
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := resolveDate(*date)
	if err != nil {
		return err
	}
	db, err := openDB(*dbp)
	if err != nil {
		return err
	}
	defer db.Close()
	run, err := forwarddata.CollectFlow(ctx, forwarddata.FlowOptions{
		DB: db, Date: d, OutDir: *out, Mode: *mode, Limit: *limit, CodesFile: *codesFile,
		QPS: *qps, Workers: *workers, MaxAttempts: *maxAttempts, RunID: *runID, Resume: *resume,
		DryRun: *dry, BaseURL: *baseURL, SourceTag: *sourceTag,
	})
	if err != nil {
		return err
	}
	if !*dry && *out != "" && run.TargetCodes > 0 {
		name := "flow_" + run.Mode + "_" + strings.ReplaceAll(d, "-", "")
		if *limit > 0 && *limit < 1000 {
			name += fmt.Sprintf("_limit%d", *limit)
		}
		name += "_summary.json"
		_ = forwarddata.WriteJSONFile(filepath.Join(*out, name), run)
	}
	printJSON(map[string]any{
		"run_id": run.RunID, "mode": run.Mode, "target_codes": run.TargetCodes, "ok": run.OK, "failed": run.Failed,
		"skipped_resume": run.SkippedResume, "rows_total": run.RowsTotal, "rows_target_date": run.RowsTargetDate,
		"min_date": run.MinDate, "max_date": run.MaxDate, "main_mismatch": run.MainMismatch, "ratio_mismatch": run.RatioMismatch,
		"elapsed_ms": run.ElapsedMS, "effective_qps": run.EffectiveQPS, "failed_codes": run.FailedCodes,
		"warnings": run.Warnings, "resume_hint": run.RunIDSuffixHint, "dry_run": run.DryRun,
	})
	return nil
}

func cmdFlowDaily(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("collect-flow-daily", flag.ContinueOnError)
	dbp, date, out, qps, _, maxAttempts, dry := commonFlags(fs)
	sourceTag := fs.String("source-tag", "em_push2test", "source tag")
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := resolveDate(*date)
	if err != nil {
		return err
	}
	db, err := openDB(*dbp)
	if err != nil {
		return err
	}
	defer db.Close()
	run, err := forwarddata.CollectFlowDaily(ctx, forwarddata.FlowDailyOptions{
		DB: db, Date: d, OutDir: *out, QPS: *qps, MaxAttempts: *maxAttempts, DryRun: *dry, SourceTag: *sourceTag,
	})
	if err != nil {
		return err
	}
	printJSON(map[string]any{
		"run_id": run.RunID, "date": run.Date, "source": run.Source, "universe_target_shsz": run.UniverseTarget,
		"accepted": run.Accepted, "written": run.Written, "clist_pages": run.ClistPages,
		"datacenter_rows": run.DatacenterRows, "datacenter_matched": run.DatacenterMatched,
		"datacenter_match_rate_pct": run.DatacenterMatchRate, "datacenter_missing_but_accepted": run.DatacenterMissing,
		"rejected_internal": run.RejectedInternal, "rejected_snapshot": run.RejectedSnapshot,
		"rejected_datacenter": run.RejectedDatacenter, "rejected_missing": run.RejectedMissing,
		"rejected_samples": run.RejectedSamples, "rows_by_board": run.RowsByBoard,
		"elapsed_ms": run.ElapsedMS, "effective_qps": run.EffectiveQPS, "warnings": run.Warnings,
		"history_note": run.HistoryNote, "dry_run": run.DryRun,
	})
	return nil
}

func cmdValidateFlow(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("validate-flow", flag.ContinueOnError)
	dbp := fs.String("db", "data/research.db", "db path")
	date := fs.String("date", "auto", "date")
	out := fs.String("out", defaultOutDir, "output dir")
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := resolveDate(*date)
	if err != nil {
		return err
	}
	db, err := openDB(*dbp)
	if err != nil {
		return err
	}
	defer db.Close()
	f, err := forwarddata.NewFetcher(2, 3)
	if err != nil {
		return err
	}
	v, err := forwarddata.ValidateFlowDate(ctx, db, f, d, "", *out)
	if err != nil {
		return err
	}
	if *out != "" {
		_ = forwarddata.WriteJSONFile(filepath.Join(*out, "flow_validation_"+strings.ReplaceAll(d, "-", "")+".json"), v)
	}
	printJSON(v)
	return nil
}

func cmdNews(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("collect-news", flag.ContinueOnError)
	dbp, _, out, qps, _, maxAttempts, dry := commonFlags(fs)
	loop := fs.Bool("loop", false, "poll continuously")
	intervalStr := fs.String("interval", "90s", "poll interval in loop mode (e.g. 90s or 90)")
	maxPolls := fs.Int("max-polls", 0, "stop after N polls (0=unlimited)")
	stopAt := fs.String("stop-at", "", "HH:MM (CST) stop loop at/after this time; empty=unlimited")
	bodyLimit := fs.Int("body-limit", 6, "max new items per poll to fetch article body")
	noBody := fs.Bool("no-body", false, "skip article body fetch")
	if err := fs.Parse(args); err != nil {
		return err
	}
	db, err := openDB(*dbp)
	if err != nil {
		return err
	}
	defer db.Close()
	interval, perr := parseInterval(*intervalStr)
	if perr != nil {
		return perr
	}
	run, err := forwarddata.CollectNews(ctx, forwarddata.NewsOptions{
		DB: db, OutDir: *out, Loop: *loop, Interval: interval, MaxPolls: *maxPolls, StopAt: *stopAt, BodyLimit: *bodyLimit,
		QPS: *qps, MaxAttempts: *maxAttempts, DryRun: *dry, DisableBody: *noBody,
	})
	if err != nil {
		return err
	}
	printJSON(map[string]any{
		"run_id": run.RunID, "polls": run.Polls, "items_fetched": run.ItemsFetched, "items_new": run.ItemsNew,
		"items_today_in_db": run.ItemsToday, "body_ok": run.BodyOK, "body_failed": run.BodyFailed,
		"body_skipped": run.BodySkipped, "last_sources": run.LastSources, "last_poll_at": run.LastPollAt,
		"warnings": run.Warnings, "dry_run": run.DryRun,
	})
	return nil
}

// parseInterval 接受 "90s"/"1m30s" 或纯数字秒（"90"）——兼容任务计划脚本与手工命令。
func parseInterval(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 90 * time.Second, nil
	}
	if n, err := strconv.Atoi(s); err == nil {
		if n < 10 {
			return 0, fmt.Errorf("interval %ds too small (min 10s)", n)
		}
		return time.Duration(n) * time.Second, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("invalid --interval %q: %w", s, err)
	}
	if d < 10*time.Second {
		return 0, fmt.Errorf("interval %s too small (min 10s)", d)
	}
	return d, nil
}

func cmdIntraday(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("collect-intraday", flag.ContinueOnError)
	dbp, date, out, qps, _, maxAttempts, dry := commonFlags(fs)
	loop := fs.Bool("loop", false, "run 09:30–11:30 / 13:00–15:00 every 3 min (next trading day)")
	once := fs.Bool("once", false, "run one sample now")
	replay := fs.Bool("replay-snapshot", false, "replay aggregation from DB close snapshot (read-only validation)")
	ts := fs.String("ts", "", "slot ts HH:MM for --once/probe")
	allowOutside := fs.Bool("allow-outside-session", false, "allow --once outside trading session (dry-run probe)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := resolveDate(*date)
	if err != nil {
		return err
	}
	db, err := openDB(*dbp)
	if err != nil {
		return err
	}
	defer db.Close()
	run, err := forwarddata.CollectIntraday(ctx, forwarddata.IntradayOptions{
		DB: db, OutDir: *out, Date: d, TS: *ts, Once: *once, Loop: *loop, DryRun: *dry,
		AllowOutside: *allowOutside, ReplayFromDB: *replay, QPS: *qps, MaxAttempts: *maxAttempts,
	})
	if err != nil {
		return err
	}
	printJSON(map[string]any{
		"run_id": run.RunID, "date": run.Date, "mode": run.Mode, "slots_ok": run.SlotsOK, "slots_fail": run.SlotsFail,
		"slots_missed": run.SlotsMissed, "rows_total": run.RowsTotal, "last_agg": run.LastAgg,
		"replay_compare": run.ReplayCompare, "warnings": run.Warnings, "dry_run": run.DryRun,
	})
	return nil
}

func cmdAuction(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("collect-auction", flag.ContinueOnError)
	dbp, date, out, qps, _, maxAttempts, dry := commonFlags(fs)
	mode := fs.String("mode", "live", "live|open-fallback")
	poolLimit := fs.Int("pool-limit", 800, "pool size")
	times := fs.String("times", "09:20,09:23,09:25", "comma separated sample times (live)")
	ts := fs.String("ts", "", "single sample ts override (probe/test)")
	allowOutside := fs.Bool("allow-outside-session", false, "allow ts outside auction window (probe)")
	force := fs.Bool("force", false, "force open-fallback even if live rows exist")
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := resolveDate(*date)
	if err != nil {
		return err
	}
	db, err := openDB(*dbp)
	if err != nil {
		return err
	}
	defer db.Close()
	var tl []string
	for _, t := range strings.Split(*times, ",") {
		if t = strings.TrimSpace(t); t != "" {
			tl = append(tl, t)
		}
	}
	run, err := forwarddata.CollectAuction(ctx, forwarddata.AuctionOptions{
		DB: db, OutDir: *out, Date: d, Mode: *mode, PoolLimit: *poolLimit, Times: tl, TS: *ts,
		AllowOutside: *allowOutside, DryRun: *dry, Force: *force, QPS: *qps, MaxAttempts: *maxAttempts,
	})
	if err != nil {
		return err
	}
	printJSON(map[string]any{
		"run_id": run.RunID, "date": run.Date, "mode": run.Mode, "source": run.Source, "pool_size": run.PoolSize,
		"pool_ref_date": run.PoolRefDate, "samples": run.Samples, "samples_ok": run.SamplesOK,
		"rows_total": run.RowsTotal, "rows_valid_price": run.ValidPrice, "rows_positive_vol": run.PositiveVol,
		"requests": run.Requests, "warnings": run.Warnings, "sample_rows": run.SampleRows,
		"phase_note": run.PhaseNote, "auction_probe": run.AuctionProbe, "dry_run": run.DryRun,
	})
	return nil
}

func cmdExt(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("collect-ext", flag.ContinueOnError)
	dbp, date, out, qps, _, maxAttempts, dry := commonFlags(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := resolveDate(*date)
	if err != nil {
		return err
	}
	db, err := openDB(*dbp)
	if err != nil {
		return err
	}
	defer db.Close()
	run, err := forwarddata.CollectSnapshotExt(ctx, forwarddata.EnrichOptions{
		DB: db, Date: d, OutDir: *out, QPS: *qps, MaxAttempts: *maxAttempts, DryRun: *dry,
	})
	if err != nil {
		return err
	}
	compact := strings.ReplaceAll(d, "-", "")
	if *out != "" {
		_ = forwarddata.WriteJSONFile(filepath.Join(*out, "enrichment_"+compact+".json"), run)
		if !*dry {
			_ = forwarddata.WriteTextFile(filepath.Join(*out, "eod_"+compact+"_enrichment.md"), forwarddata.RenderEnrichmentMarkdown(run))
		}
	}
	printJSON(map[string]any{
		"run_id": run.RunID, "date": run.Date, "rows_upserted": run.RowsUpserted, "coverage": run.Coverage,
		"by_board": run.ByBoard, "cross_checks": run.CrossCheck, "warnings": run.Warnings, "dry_run": run.DryRun,
		"elapsed_ms": run.ElapsedMS,
	})
	return nil
}

// 保持 strconv 引用（部分平台/构建标签下用于调试）。
var _ = strconv.Itoa
