// cmd/research 是 P1-03 最小研究引擎 CLI：
//
//	-stage build-dataset  从 data/research.db 只读构建复权数据集快照（fallback）
//	-stage validate       只读校验数据集快照（manifest 指纹/文件 SHA/行数/OHLC）
//	-stage prelockbox     运行 dev+OOS、冻结 OOS（不评估 lockbox）
//	-stage lockbox        校验 OOS 冻结后打开 lockbox 一次并输出最终报告
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"aiguling/pkg/research"
)

func main() {
	cfgPath := flag.String("config", "config.json", "配置文件路径（只读）")
	stage := flag.String("stage", "prelockbox", "build-dataset | validate | prelockbox | lockbox | h1-dev-explore")
	snapshot := flag.String("snapshot", "reports/research/E2-2026-001/dataset", "数据集快照目录（validate/prelockbox/lockbox）")
	datasetOut := flag.String("dataset-out", "reports/research/E2-2026-001/dataset", "build-dataset 输出目录")
	dbPath := flag.String("db", "data/research.db", "研究库路径（只读；build-dataset）")
	start := flag.String("start", research.DefaultStart, "数据起始日（build-dataset）")
	end := flag.String("end", research.DefaultEnd, "数据结束日（build-dataset）")
	baseDir := flag.String("base-dir", "reports/research/E2-2026-001", "研究产物目录（冻结/runs/OOS 报告）")
	outDir := flag.String("out-dir", "reports/p2", "最终报告目录")
	runsDir := flag.String("runs-dir", "", "运行产物目录（默认 base-dir/runs）")
	officialSnapshot := flag.String("official-snapshot", "", "g1-data 正式快照目录（可选；空则自动探测 data/snapshots）")
	force := flag.Bool("force", false, "允许重复打开 lockbox（仅调试；正式实验禁用）")
	flag.Parse()

	logf := func(format string, args ...any) { fmt.Fprintf(os.Stdout, format+"\n", args...) }
	switch *stage {
	case "build-dataset":
		m, err := research.BuildAdjustedDataset(*dbPath, *datasetOut, *start, *end)
		if err != nil {
			fatalf("build-dataset 失败: %v", err)
		}
		logf("快照已生成：%s", m.SnapshotID)
		logf("manifest_sha256=%s", m.ManifestSHA256)
		logf("目录：%s；区间 %s..%s；%d 日 × %d 只 + 指数；质量门 rows=%d ohlc_invalid=%d non_positive=%d；除权事件 %d",
			*datasetOut, m.StartDate, m.EndDate, m.TradingDays, len(m.Codes), m.Quality.RowsChecked, m.Quality.OHLCInvalid, m.Quality.NonPositive, m.Quality.ExRightCount)
	case "validate":
		m, q, err := research.ValidateSnapshot(*snapshot)
		if err != nil {
			fatalf("validate 失败: %v", err)
		}
		logf("OK：snapshot=%s manifest=%s 区间 %s..%s；质量门 rows=%d ohlc_invalid=%d non_positive=%d missing=%d",
			m.SnapshotID, m.ManifestSHA256, m.StartDate, m.EndDate, q.RowsChecked, q.OHLCInvalid, q.NonPositive, q.MissingDates)
	case "h1-dev", "h1-oos", "h1-lockbox":
		opts := research.RunOptions{
			ConfigPath: *cfgPath, SnapshotDir: *snapshot, BaseDir: *baseDir,
			OutDir: *outDir, RunsDir: *runsDir, Stage: strings.TrimPrefix(*stage, "h1-"),
			OfficialSnapshotDir: *officialSnapshot,
		}
		if _, err := research.RunH1Stage(opts, *dbPath, logf); err != nil {
			fatalf("H1 运行失败: %v", err)
		}
	case "h1-dev-explore":
		outPath := filepath.Join(*baseDir, "dev_explore.json")
		if _, err := research.RunH1DevExplore(*snapshot, *cfgPath, outPath, logf); err != nil {
			fatalf("H1 dev 探索失败: %v", err)
		}
		logf("H1 dev 探索结果：%s（仅 dev 探索，未打开 OOS/lockbox）", outPath)
	case "prelockbox", "lockbox":
		opts := research.RunOptions{
			ConfigPath: *cfgPath, SnapshotDir: *snapshot, BaseDir: *baseDir,
			OutDir: *outDir, RunsDir: *runsDir, Stage: *stage, Force: *force,
			OfficialSnapshotDir: *officialSnapshot,
		}
		b, err := research.RunE2(opts, logf)
		if err != nil {
			fatalf("E2 运行失败: %v", err)
		}
		md, js, err := research.WriteReportOutputs(b, *baseDir, *outDir)
		if err != nil {
			fatalf("写报告失败: %v", err)
		}
		fmt.Print("\n" + research.FormatTableBrief(b))
		logf("报告：%s", md)
		logf("JSON：%s", js)
	default:
		if *stage == "render-oos" {
			// 由最终 bundle 重渲染不含 lockbox 的 OOS 报告（不重开 lockbox、不改冻结 JSON）。
			bp := filepath.Join(*baseDir, "final_bundle.json")
			raw, err := os.ReadFile(bp)
			if err != nil {
				fatalf("render-oos 需要 %s: %v", bp, err)
			}
			var b research.E2Bundle
			if err := json.Unmarshal(raw, &b); err != nil {
				fatalf("解析 final_bundle.json: %v", err)
			}
			b.Stage = "prelockbox"
			b.Lockbox = nil
			b.GeneratedAt = time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05 -0700")
			b.Verdict = research.EvaluateVerdict(&b)
			md, js, err := research.WriteReportOutputs(&b, *baseDir, *outDir)
			if err != nil {
				fatalf("写 OOS 报告失败: %v", err)
			}
			logf("OOS 报告（重渲染，不含 lockbox）：%s / %s", md, js)
			return
		}
		if *stage == "render" {
			bp := filepath.Join(*baseDir, "final_bundle.json")
			raw, err := os.ReadFile(bp)
			if err != nil {
				fatalf("render 需要 %s: %v", bp, err)
			}
			var b research.E2Bundle
			if err := json.Unmarshal(raw, &b); err != nil {
				fatalf("解析 final_bundle.json: %v", err)
			}
			offDir := *officialSnapshot
			if offDir == "" {
				offDir = research.DetectOfficialSnapshot()
			}
			if offDir != "" {
				if cc, cerr := research.CrossCheckSnapshots(b.SnapshotDir, offDir); cerr == nil {
					b.CrossCheck = cc
					if cb, jerr := json.MarshalIndent(cc, "", " "); jerr == nil {
						_ = os.WriteFile(filepath.Join(*baseDir, "g1_crosscheck.json"), append(cb, '\n'), 0o644)
					}
					note := fmt.Sprintf(" g1-data 正式快照交叉核对（重渲染时补充）：官方 `%s`（manifest `%s`）；核对 %d 只 × %d 日共 %d 根 bar；%s", cc.OfficialSnapshotID, cc.OfficialManifestSHA256, cc.Codes, cc.Days, cc.BarsCompared, cc.Summary())
					base := b.FallbackDisclosure
					if i := strings.Index(base, " g1-data 正式快照"); i >= 0 {
						base = base[:i]
					}
					if i := strings.Index(base, " 截至本报告生成时，g1-data"); i >= 0 {
						base = base[:i]
					}
					b.FallbackDisclosure = base + note
					logf("交叉核对：%s", cc.Summary())
				} else {
					logf("交叉核对失败：%v", cerr)
				}
			} else {
				logf("未发现 g1-data 正式快照；仅重渲染现有内容")
			}
			if fb, jerr := json.MarshalIndent(&b, "", " "); jerr == nil {
				_ = os.WriteFile(bp, append(fb, '\n'), 0o644)
			}
			md, js, err := research.WriteReportOutputs(&b, *baseDir, *outDir)
			if err != nil {
				fatalf("写报告失败: %v", err)
			}
			logf("报告：%s", md)
			logf("JSON：%s", js)
			return
		}
		fatalf("未知 -stage：%s（build-dataset|validate|prelockbox|lockbox|render）", *stage)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
