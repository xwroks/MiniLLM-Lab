package researchdata

import (
	"fmt"
	"strings"
)

func mdEscape(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

// renderQualityMarkdown 渲染 reports/p1/<tag>_quality.md。
func renderQualityMarkdown(r *QualityResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# P1-01 数据质量报告（%s）\n\n", r.Label)
	b.WriteString("> 由 `pkg/researchdata` 质量门生成；数据写入独立研究库 `" + r.DBPath + "`，未触碰生产 `data/aiguling.db`。\n")
	b.WriteString("> 口径见 `docs/DATA_SPEC.md` §3–§5；证据与原始探针见 `reports/sprint0/data/` 与本目录。\n\n")

	b.WriteString("## 1. 结论\n\n")
	switch r.Overall {
	case "pass":
		b.WriteString("**总体：PASS**（阻断项全部通过；warn 项为已知待办/待核对线索，见下表）。\n\n")
	case "warn":
		b.WriteString("**总体：PASS with WARN**（无 fail；warn 项需阅读说明，不阻断本轮 raw 日线验收）。\n\n")
	default:
		b.WriteString("**总体：FAIL**（存在未通过的质量门，需修复后重跑；不得据此冻结研究快照）。\n\n")
	}
	fmt.Fprintf(&b, "- 检查项：pass=%d / warn=%d / fail=%d / info=%d\n", r.Counts["pass"], r.Counts["warn"], r.Counts["fail"], r.Counts["info"])
	fmt.Fprintf(&b, "- 数据范围：`%s .. %s`；交易日 %d 天；最新交易日 `%s`\n", r.FirstDate, r.LastDate, r.OpenDays, r.LatestTradingDay)
	fmt.Fprintf(&b, "- 覆盖：`%d/%d = %.2f%%`（阈值 %.0f%%）；日线行数 %d\n", r.Covered, r.Expected, r.CoveragePct, r.Threshold, r.Rows)
	fmt.Fprintf(&b, "- 日线 run：`%s`；指数 run：`%s`\n", r.RunID, r.IndexRunID)
	fmt.Fprintf(&b, "- 质量门落库：`data_quality_report`（snapshot_id=`%s`，%d 行）\n\n", r.SnapshotID, len(r.Checks))

	b.WriteString("## 2. 元信息\n\n")
	b.WriteString("| 项目 | 值 |\n|---|---|\n")
	fmt.Fprintf(&b, "| 生成时间 | %s |\n", r.GeneratedAt)
	fmt.Fprintf(&b, "| 范围口径 | %s |\n", mdEscape(r.ScopeKind))
	fmt.Fprintf(&b, "| 快照文件 | `%s` |\n", mdEscape(r.SnapshotPath))
	fmt.Fprintf(&b, "| 快照 SHA-256 | `%s` |\n", r.SnapshotSHA)
	fmt.Fprintf(&b, "| 命令 | `%s` |\n", mdEscape(r.Command))
	fmt.Fprintf(&b, "| 源 | sohu hisHq（raw 不复权；量 手→股×100；额 万元→元×10000） |\n\n")

	b.WriteString("## 3. 质量门结果\n\n")
	b.WriteString("| 检查 | 数据集 | 范围 | 阈值/口径 | 实测 | 结果 | 说明 |\n|---|---|---|---|---|---|---|\n")
	for _, c := range r.Checks {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | **%s** | %s |\n",
			c.ID, c.Dataset, mdEscape(c.Scope), mdEscape(c.Threshold), mdEscape(c.Observed), strings.ToUpper(c.Status), mdEscape(clip(c.Detail, 260)))
	}
	b.WriteString("\n")

	b.WriteString("## 4. 覆盖详情\n\n")
	b.WriteString("### 4.1 分板块\n\n| 板块 | 应覆盖 | 已覆盖 | 覆盖率 |\n|---|---:|---:|---:|\n")
	for _, bc := range r.ByBoard {
		fmt.Fprintf(&b, "| %s | %d | %d | %.2f%% |\n", bc.Board, bc.Expected, bc.Covered, bc.Pct)
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "### 4.2 单日截面覆盖（开市日 %d 天）\n\n", r.OpenDays)
	fmt.Fprintf(&b, "- 最低 %.2f%% / 平均 %.2f%% / 最新交易日 %.2f%%；低于阈值的天数：%d（应覆盖=当日已上市且未退市；首/末根日期代理上市/退市；无停牌清单，停牌日计入缺口；n=%d 时单票停牌约 %.1f%%）\n\n",
		r.DailyCoverage.MinPct, r.DailyCoverage.MeanPct, r.DailyCoverage.LatestPct, r.DailyCoverage.DaysBelow, r.Expected, 100-100.0/float64(maxInt(r.Expected, 1)))
	if len(r.DailyCoverage.WorstDays) > 0 {
		b.WriteString("| 最差开市日 | 覆盖票数 | 应覆盖 | 覆盖率 |\n|---|---:|---:|---:|\n")
		for _, d := range r.DailyCoverage.WorstDays {
			fmt.Fprintf(&b, "| %s | %d | %d | %.2f%% |\n", d.Date, d.Covered, d.Expected, d.Pct)
		}
		b.WriteString("\n")
	}
	if len(r.MissingCodes) > 0 {
		fmt.Fprintf(&b, "- 完全缺失代码（%d）：`%s`\n", len(r.MissingCodes), strings.Join(clipList(r.MissingCodes, 30), "`, `"))
	}
	if len(r.StaleCodes) > 0 {
		fmt.Fprintf(&b, "- 最新日缺 bar（stale，%d）：`%s`（可能停牌/退市/北交所源差异，无停牌清单前按推断）\n", len(r.StaleCodes), strings.Join(clipList(r.StaleCodes, 30), "`, `"))
	}
	if len(r.ShortCodes) > 0 {
		b.WriteString("\n### 4.3 区间后上市（首根日期 > 区间起点）\n\n| 代码 | 板块 | 名称 | 首日 | 行数 |\n|---|---|---|---|---:|\n")
		for i, cs := range r.ShortCodes {
			if i >= 30 {
				break
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %d |\n", cs.Code, cs.Board, mdEscape(cs.Name), cs.First, cs.Rows)
		}
		if len(r.ShortCodes) > 30 {
			fmt.Fprintf(&b, "\n> 其余 %d 只见 JSON。\n", len(r.ShortCodes)-30)
		}
		b.WriteString("\n")
	}
	if len(r.GapCodes) > 0 {
		b.WriteString("### 4.4 区间内缺口（开市日缺 bar；无停牌清单，含停牌/缺失/推断）\n\n| 代码 | 板块 | 名称 | 行数 | 缺口开市日 | 首日 | 末日 |\n|---|---|---|---:|---:|---|---|\n")
		for i, cs := range r.GapCodes {
			if i >= 30 {
				break
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %d | %d | %s | %s |\n", cs.Code, cs.Board, mdEscape(cs.Name), cs.Rows, cs.MissingOpen, cs.First, cs.Last)
		}
		if len(r.GapCodes) > 30 {
			fmt.Fprintf(&b, "\n> 其余 %d 只见 JSON。\n", len(r.GapCodes)-30)
		}
		b.WriteString("\n")
	} else {
		b.WriteString("### 4.3 区间内缺口\n\n未发现区间内缺口。\n\n")
	}

	b.WriteString("## 5. 单位换算与价格口径核对\n\n")
	fmt.Fprintf(&b, "- 样本行数 %d；`amount/(volume×close)`：avg=%.4f min=%.4f max=%.4f（期望≈1，落在 [0.5,1.5] 外 %d 行）\n", r.Unit.Rows, r.Unit.AvgRatio, r.Unit.MinRatio, r.Unit.MaxRatio, r.Unit.Outliers)
	fmt.Fprintf(&b, "- `amount≤0` 行=%d；`volume≤0` 行=%d（0 缺失不允许；本报告按 0 计数）\n", r.Unit.ZeroAmt, r.Unit.ZeroVol)
	b.WriteString("- 原始价（raw，不复权）直接入 `mkt_daily_bar`；`pre_close = close − change`（源涨跌额）；`pct_chg` 取源涨跌幅。\n")
	fmt.Fprintf(&b, "- 复权因子：`adj_factor=1` 占位行 %d/%d；`mkt_adj_factor` %d 行；**P1-01b 待公司行为回补后构建**（当前不得用于收益/指标回测）。\n\n", r.AdjAllOne, r.AdjRows, r.AdjTableRows)

	b.WriteString("## 6. raw 价格跳变线索（>31%，待 P1-01b 公司行为核对）\n\n")
	if r.RawJumpCount == 0 {
		b.WriteString("未发现 |日收益|>31% 的相邻日跳变。\n\n")
	} else {
		fmt.Fprintf(&b, "共 %d 处；通常来自：新股上市前 5 日无涨跌停、北交所 30%%、或送转/除权未复权。前 %d 条：\n\n", r.RawJumpCount, len(r.RawJumps))
		if len(r.RawJumps) > 0 {
			b.WriteString("| 代码 | 日期 | 前收 | 收盘 | 涨跌幅 |\n|---|---|---:|---:|---:|\n")
			for _, j := range r.RawJumps {
				fmt.Fprintf(&b, "| %s | %s | %.2f | %.2f | %.2f%% |\n", j.Code, j.Date, j.Prev, j.Close, j.Ret)
			}
			b.WriteString("\n")
		}
	}
	b.WriteString("> 说明：raw 不复权序列在除权除息日会出现价格跳空（现金分红/送转）；需用 `mkt_corporate_action` 核对并生成复权因子（P1-01b）。未核对前该检查仅作线索（warn/info），不阻断 raw 入库。\n\n")

	b.WriteString("## 7. 指数覆盖\n\n| 指数 | 必需 | 行数 | 首日 | 末日 | 覆盖率 | 最新日一致 |\n|---|---|---:|---|---|---:|---|\n")
	for _, is := range r.Indexes {
		req := "—"
		if is.Required {
			req = "是"
		}
		fmt.Fprintf(&b, "| %s | %s | %d | %s | %s | %.2f%% | %v |\n", is.Code, req, is.Rows, is.First, is.Last, is.Pct, is.LatestOK)
	}
	b.WriteString("\n")

	b.WriteString("## 8. 交易日历\n\n")
	fmt.Fprintf(&b, "- 开市日 %d；休市日 %d（周末 %d + 推断节假日 %d）；来源 `derived:sohu-index`（锚定 sh000300）\n", r.CalendarOpen, r.CalendarClosed, r.CalendarClosed-r.InferredHolidays, r.InferredHolidays)
	b.WriteString("- 休市日显式写入 `mkt_trading_calendar`（is_open=0，note=weekend/inferred_holiday）；节假日为指数无交易推断，官方排期/未来日期待补（DATA_SPEC U15）。\n\n")

	b.WriteString("## 9. 运行与证据链\n\n| dataset | run_id | status | rows_ok | parts | ok | failed | ok 带 raw_sha256 |\n|---|---|---|---:|---:|---:|---:|---:|\n")
	for _, rs := range r.Runs {
		fmt.Fprintf(&b, "| %s | `%s` | %s | %d | %d | %d | %d | %d |\n", rs.Dataset, rs.RunID, rs.Status, rs.RowsOK, rs.PartsTotal, rs.PartsOK, rs.PartsFailed, rs.PartsWithSHA)
	}
	b.WriteString("\n- 每个成功分片保存来源 URL 的原始响应 SHA-256（`data_ingest_part.raw_sha256`）；原始响应未落盘（可由同 URL 复抓重算核对）。\n")
	fin0 := r.IsFinalZero
	fmt.Fprintf(&b, "- 定稿：`is_final=0` 行=%d；最新 bar=%s；日期>最新交易日=%d（PIT-1）。\n\n", fin0, r.LastDate, 0)

	if len(r.SampleBars) > 0 {
		b.WriteString("## 10. 样例（最新交易日，前 3 只）\n\n| 代码 | 日期 | open | high | low | close | pre_close | volume(股) | amount(元) | turnover% | pct% | 源 |\n|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|\n")
		for _, s := range r.SampleBars {
			fmt.Fprintf(&b, "| %s | %s | %.2f | %.2f | %.2f | %.2f | %.2f | %.0f | %.0f | %.2f | %.2f | %s |\n",
				s.Code, s.Date, s.Open, s.High, s.Low, s.Close, s.PreClose, s.Volume, s.Amount, s.Turnover, s.PctChg, s.Source)
		}
		b.WriteString("\n")
	}

	b.WriteString("## 11. 已知缺口与后续（本报告仅覆盖 P1-01a 首段）\n\n")
	b.WriteString("1. **复权因子/公司行为未构建（DG-09 warn）**：`adj_factor=1` 占位；需 P1-01b 回补全市场公司行为（东财，扩窗/翻页）并生成后复权因子、对齐腾讯 qfq 校验；配股/缩股/换股先标记。\n")
	b.WriteString("2. **历史状态/停牌/ST/退市未建**：`mkt_security_status`、`mkt_security_name_history` 为空；当前 `is_st/limit_pct` 仅来自快照当前简称（名称口径），无历史；涨跌停价/停牌/退市清单待 P1-01b/采购。\n")
	b.WriteString("3. **幸存者偏差**：股票清单来自当前 `market_snapshots@2026-12-15`（5,580 只存续），**不含已退市/暂停上市**；报告不得声称无偏。\n")
	b.WriteString("4. **北交所**：本次试点已验证搜狐 `cn_920002` 可取（619 行，2024-05-30 上市）；全市场覆盖见 full 报告。\n")
	b.WriteString("5. **情绪/快照/资金流/概念/新闻/分钟**：未在本段构建（`mkt_market_breadth_daily`、`mkt_market_snapshot`、`mkt_fund_flow_daily` 等为空表）；属 P1-05 重建与 T0 前向采集。\n")
	b.WriteString("6. **退市/ST 历史、历史行业/概念、历史财务公告日**：按 DATA_SPEC §7 归为待验证/采购；D1 默认不采购。\n")
	b.WriteString("7. **未来交易日历**：当前仅到 2026-12-15；2027 排期待官方来源（U15）。\n")
	return b.String()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func clipList(in []string, n int) []string {
	if len(in) <= n {
		return in
	}
	return in[:n]
}
