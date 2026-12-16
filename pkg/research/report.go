package research

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func pct(x float64) string  { return fmt.Sprintf("%+.2f%%", x*100) }
func pct2(x float64) string { return fmt.Sprintf("%.2f%%", x*100) }
func pp(x float64) string   { return fmt.Sprintf("%+.2fpp", x*100) }
func f2(x float64) string   { return fmt.Sprintf("%.2f", x) }
func f3(x float64) string   { return fmt.Sprintf("%.3f", x) }

func signed(x, digits float64) string {
	format := fmt.Sprintf("%%.%df", int(digits))
	if x > 0 {
		return "+" + fmt.Sprintf(format, x)
	}
	return fmt.Sprintf(format, x)
}

func exitSparkline(exits []ExitAgg) string {
	parts := make([]string, 0, len(exits))
	for _, e := range exits {
		parts = append(parts, fmt.Sprintf("%s %d(%.1f%%)", e.Reason, e.Count, e.WinRate*100))
	}
	return strings.Join(parts, "；")
}

// RenderReport 将 E2Bundle 渲染为 Markdown 报告（结论先行；含预注册、数据/代码指纹、
// dev/OOS/lockbox、统计/多重检验、成本/邻域、归因分解、限制与复现）。
func RenderReport(b *E2Bundle) string {
	var s strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&s, format, args...) }
	mode := "最终报告（含 lockbox 非盲确认）"
	if b.Stage != "lockbox" || b.Lockbox == nil {
		mode = "OOS 冻结报告（lockbox 尚未打开）"
	}
	w("# E2-2026-001 实验报告：动能衰竭退出消融与退出规则稳健性\n\n")
	w("> 生成时间：%s｜阶段：**%s**｜实验：`%s`（预注册：`reports/research/registry/E2-2026-001.md`）｜生成器：`pkg/research` + `cmd/research`\n\n", b.GeneratedAt, mode, b.ExpID)

	// 0. 结论先行
	w("## 0. 结论先行\n\n")
	w("| 项 | 结论 |\n|---|---|\n")
	w("| 主假设 H1（V1 移除动能衰竭） | **%s** |\n", verdictBool(b.Verdict.H1Supported))
	w("| G2 最低线（OOS 12 个月，成本后） | **%s** |\n", verdictBool(b.Verdict.G2GateMet))
	w("| 是否建议进入 G3 影子/纸面候选 | **%s** |\n", verdictBool(b.Verdict.PromoteToShadow))
	w("| 判定说明 | %s |\n", b.Verdict.Recommendation)
	if v1, v0, ok := findTwo(b, "V1", "V0"); ok {
		dEx := v1.OOS.ExcessHS300Ann - v0.OOS.ExcessHS300Ann
		w("| 核心对比（OOS，5bp） | V0 %s（年化 %s，超额HS300 %s，MDD %s，Sharpe %s）；V1 %s（年化 %s，超额HS300 %s，MDD %s，Sharpe %s）；Δ年化超额HS300 **%s** |\n",
			pct(v0.OOS.TotalReturn), pct(v0.OOS.Annualized), pp(v0.OOS.ExcessHS300Ann), pct2(v0.OOS.MaxDrawdown), f2(v0.OOS.Sharpe),
			pct(v1.OOS.TotalReturn), pct(v1.OOS.Annualized), pp(v1.OOS.ExcessHS300Ann), pct2(v1.OOS.MaxDrawdown), f2(v1.OOS.Sharpe), pp(dEx))
	}
	w("| 多重检验/过拟合 | 族内 p/q：%s；PBO(OOS)=%s；DSR(V1)=%s |\n", familyBrief(b), f3(b.PBOOOS.PBO), f3(dsrOf(b, "V1")))
	if b.Lockbox != nil {
		w("| lockbox（非盲确认） | V0 %s vs V1 %s；V1−V0 收益差 %s、年化超额差 %s；%s |\n",
			pct(b.Lockbox.V0.TotalReturn), pct(b.Lockbox.V1.TotalReturn), pp(b.Lockbox.V1VsV0Return), pp(b.Lockbox.V1VsV0Excess),
			map[bool]string{true: "V1 相对 V0 改善（与 H1 方向一致）", false: "V1 未优于 V0（与 OOS 一致，非方向反转）"}[b.Lockbox.V1ImprovesBoth])
	} else {
		w("| lockbox（非盲确认） | 尚未打开（按预注册：OOS 冻结后才打开一次） |\n")
	}
	w("\n**一句话**：%s\n\n", oneLiner(b))
	if len(b.Verdict.H1Reasons) > 0 {
		w("H1 未通过项：\n")
		for _, r := range b.Verdict.H1Reasons {
			w("- %s\n", r)
		}
		w("\n")
	}
	if len(b.Verdict.G2GateReasons) > 0 {
		w("G2 未达项：\n")
		for _, r := range b.Verdict.G2GateReasons {
			w("- %s\n", r)
		}
		w("\n")
	}

	// 1. 预注册与污染披露
	w("## 1. 预注册、执行顺序与 lockbox 污染披露\n\n")
	w("- 预注册文件：`reports/research/registry/E2-2026-001.md`（写入时间 2026-12-16 16:12 +0800，早于任何 E2 变体回测）；`exp_id=%s`，变体 V0–V5、指标、检验族 `exit-rules-2026Q4`、证伪条件与判定规则均在运行前写定；本次未修改假设/变体/判定，仅追加数据与实现指纹。\n", b.ExpID)
	w("- 执行顺序：先写预注册 → 实现 `pkg/research`/`cmd/research` 与 `strategy.ExperimentConfig`（默认零值）→ 运行 dev+OOS 并冻结（`reports/research/E2-2026-001/oos_frozen.json`）→ 打开 lockbox 一次（`lockbox_opened.json`）。\n")
	w("- **lockbox 污染披露**：G0 主基线（`docs/backtests/2026-12-16_swing_v1_baseline.md/.json`）已公开展示全区间（2024-12-18..2026-12-10）+10.30%%、2024/2025/2026 年度收益、退出归因（含动能衰竭 58 笔/-164,846.14 元/6.9%%）、换手与拒绝；Wave 2 复核报告同样展示这些分年/归因结果。因此 **2026-07-01..2026-12-15（lockbox）已被暴露、不是盲测**；OOS 2025-07-01..2026-06-30 也受 2025/2026 年度聚合与全区间归因的部分污染。本报告以 OOS 为主判定，lockbox 仅作一次非盲确认，不用于选择变体或调参。\n")
	w("- 数据供给说明：原 data-spec 探针后异常退出；由 g1-data（task-19）接手。若运行时所引用的快照为 data-spec/g1-data 正式交付，则 `snapshot_id` 以其 manifest 为准；若为 16:45 fallback 自建，则 manifest 的 `source` 字段明确标注 `self-built from data/research.db`。本报告数据快照：`%s`（manifest `%s`）。\n\n", b.SnapshotID, b.ManifestSHA256)
	if b.FallbackDisclosure != "" {
		w("- **数据来源与时序偏离披露**：%s\n\n", b.FallbackDisclosure)
	}

	// 2. 数据/代码指纹
	w("## 2. 数据快照与代码指纹\n\n")
	w("| 项 | 值 |\n|---|---|\n")
	w("| 数据快照 | `%s`（manifest SHA-256 `%s`） |\n", b.SnapshotID, b.ManifestSHA256)
	w("| 快照目录 | `%s` |\n", b.SnapshotDir)
	w("| 数据区间/交易日 | %s .. %s / %d 日；15 只核心池 + sh000300 |\n", b.DataStart, b.DataEnd, b.TradingDays)
	w("| 复权口径 | %s；`%s` |\n", b.Adjustment, b.AdjMethod)
	w("| 质量门 | rows=%d，ohlc_invalid=%d，non_positive=%d，missing=%d，exrights=%d |\n", b.DataQuality.RowsChecked, b.DataQuality.OHLCInvalid, b.DataQuality.NonPositive, b.DataQuality.MissingDates, b.DataQuality.ExRightCount)
	w("| 代码 HEAD | `%s`（实际运行时的 git HEAD；工作区含未提交实现） |\n", b.Head)
	w("| 代码快照说明 | %s |\n", b.CodeNote)
	if diffSHA, fileSHA, files, csHead, ok := e2CodeSnapshot(); ok {
		w("| E2 实现快照 | HEAD `%s`；`code_snapshot.diff` SHA-256 `%s`（%d 个依赖 .go 文件哈希）；`code_snapshot.json` SHA-256 `%s`（`reports/research/E2-2026-001/code_snapshot.json`） |\n", csHead, diffSHA, files, fileSHA)
	}
	w("| 配置 | `%s`（SHA-256 `%s`；仅用 pool/game/ai 基线，未改 config.json） |\n", b.ConfigPath, b.ConfigSHA256)
	w("| 成本模型 | cost-v1：佣金 0.025%%（最低 5 元）、印花税 0.05%%（卖出）、过户费 0.001%%（双边）、滑点 5bp（单边）、参与率 ≤1%%、T+1、涨跌停/停牌/整手/现金/仓位/行业/在险约束；敏感性 10/20bp |\n")
	w("| 数据来源 | %s |\n\n", b.DataOrigin)
	w("数据构建与质量要点：\n")
	w("- 15 只核心池每只 %d 根、与 sh000300 %d 根逐日对齐；原始 `pre_close` 为复权唯一权威来源（`adj_t = adj_{t-1} × prev_raw_close / pre_close`，基期 2024-01-02=1；前复权因子 = adj_t/adj_last；价 4 位小数；量=股/因子/100 转手；指数量/100 转手）。\n", b.DataQuality.TradingDays, b.DataQuality.TradingDays)
	w("- 除权除息事件（阈值 |prev_close/pre_close−1| > 0.05%% 即 0.0005）共 **%d 个**；全部事件最小约 0.36%%，故在 0.01%%–0.2%% 任意阈值下计数均为 %d；最大为 sz002594 2025-07-29（ratio≈3.04，10 转 20 类拆股），另有银行/白酒/家电/券商等年度分红除权（详见快照 `exrights_events.json`）。\n", b.DataQuality.ExRightCount, b.DataQuality.ExRightCount)
	if b.CrossCheck != nil {
		cc := b.CrossCheck
		w("- **g1-data 正式快照交叉核对（15 只×715 日）**：官方快照 `%s`（manifest `%s`；`backtest_core15.json` SHA-256 `afabb87a…`，与 `research_dataset/bars_qfq.json` 逐字节相同） vs 本报告自建快照 `%s`；核对 %d 只 × %d 日共 %d 根 bar。差异：收盘价最大绝对差 %g（差异 %d 根）、日收益最大差 %.3g（差异 %d/%d 个交易日对）、OHLC 最大绝对差 %g（容差 0.0001，差异 %d 根）、成交量最大差 %d 手（容差 1 手，差异 %d 根）、qfq 因子最大差 %g、adj 因子最大差 %g、raw bars 逐值一致=%v、指数 sh000300 价格最大差 %g/量差异 %d 根；**容差内一致=%v**。%s\n", cc.OfficialSnapshotID, cc.OfficialManifestSHA256, b.SnapshotID, cc.Codes, cc.Days, cc.BarsCompared, cc.CloseMaxAbsDiff, cc.CloseDiffBars, cc.ReturnMaxAbsDiff, cc.ReturnDiffDays, cc.ReturnPairs, cc.PriceMaxAbsDiff, cc.DiffBarsPrice, cc.VolumeMaxAbsDiff, cc.DiffBarsVolume, cc.QfqFactorMaxAbsDiff, cc.AdjFactorMaxAbsDiff, cc.RawBarsIdentical, cc.IndexPriceMaxAbsDiff, cc.IndexVolumeDiffBars, cc.BarsWithinTolerance && cc.QfqFactorsWithinTolerance, cc.Summary())
		w("- **g1-data 最终冻结与重导说明**：g1-data 最终冻结（17:32）G1 快照 `ds-20261216-237d2a44`（manifest `237d2a4415bc9038…`；research_dataset `ds-20261216-3ab8ef2e`，manifest `3ab8ef2ea9229bfd…`；`g1-latest` 指向最终快照）；此前 M1 多次重导 `ds-20261216-481beb97` / `be102533` / `f6166e1a`（dataset `201d6505` / `a87c6f30` / `55cb69b5`），各次 `backtest_core15.json` SHA-256 均为 `afabb87af27480511d0234e2438f595136d9f56b02100f243f62e01407f1c520`（逐字节相同；最终冻结亦同）。本报告交叉核对采用最终 `g1-latest`；最终快照已用 `research.ValidateSnapshot` 复测通过（VALIDATE OK / LOAD OK）。\n")
	}
	w("- 口径限制：幸存者偏差（仅当前 15 只，不含退市/ST 历史）、日线近似、无逐日 ST/停牌/涨跌停状态表（回测撮合按板块涨跌停幅度与价格近似）；详见 §11。\n\n")

	// 3. V0 复权基线与 G0 差异
	d := b.Decomposition
	w("## 3. V0 复权基线及与 G0 基线（+10.30%%）的差异归因\n\n")
	w("| 运行 | 数据 | 有效区间 | 区间收益 | 年化 | MDD | Sharpe | 换手（区间） | 交易/平仓/拒绝 |\n|---|---|---|---:|---:|---:|---:|---:|---|\n")
	row := func(label, data string, r DecompRun) {
		w("| %s | %s | %s..%s | **%s** | %s | %s | %s | %.2fx | %d/%d/%d |\n", label, data, r.EffectiveStart, r.EffectiveEnd, pct(r.TotalReturn), pct(r.Annualized), pct2(r.MaxDD), f2(r.Sharpe), r.Turnover, r.Trades, r.ClosedTrades, r.Rejects)
	}
	row("G0 缓存（旧源前复权）", "`cache/backtest_dataset.json`", d.G0Cache)
	row("复权快照截取 G0 窗口", "`bars_qfq.json` 2024-06-24..2026-12-10", d.AdjG0Window)
	row("未复权原始价截取 G0 窗口（示意）", "`bars_raw.json` 2024-06-24..2026-12-10", d.RawG0Window)
	row("复权快照全区间", "`bars_qfq.json` 2024-01-02..2026-12-15", d.AdjFull)
	row("未复权原始价全区间（示意）", "`bars_raw.json` 2024-01-02..2026-12-15", d.RawFull)
	w("\n- **G0 复现校验**：用 `cache/backtest_dataset.json`（与 G0 相同口径）重跑 V0 得 **%s**，与 G0 文档 +10.30%% 的差为 %s（判定 `g0_cache_reproduces_doc_baseline=%v`）；说明引擎/配置与 G0 一致。\n", pct(d.G0Cache.TotalReturn), pp(d.G0Cache.TotalReturn-d.G0DocExpected), d.G0DocMatch)
	w("- **为什么 V0（复权快照全区间）不等于 G0 +10.30%%**：\n")
	w("  1. **复权口径不同（主因）**：G0 旧缓存是旧数据源的**减法前复权**（现金分红从价格中扣减、送转按比例除权；基准 2026-12-10），其日收益与原始价日收益在大量交易日不一致——诊断：15 只池共 %d 个交易日缓存日收益与原始日收益差 >0.05%%，最大差 %s；例如 sh600036 在 2024-06-24 缓存 28.08 vs 原始 34.07，且 2024-06-24..07-10 差值恒为约 5.99（≈未来现金分红 1.97+2.00+1.01+1.00=5.98），sz002594 2024-06-24 缓存 80.60≈原始 249.94/3.04（拆股）。减法复权会系统性抬高分红股的历史收益率、并扭曲拆股前后收益。本快照改用**乘法总收益复权**（交易所 pre_close 比例链），是标准总收益口径。\n", d.G0VsRawDiffDays, pct2(d.G0VsRawDiffMaxPct/100))
	w("  2. **数据区间不同**：G0 为 2024-12-18..2026-12-10（600 根缓存、预热 120）；本实验为 2024-01-02..2026-12-15（715 根、预热 120，有效净值自 %s 起），多出 2024 下半年与 2026-12-11..15，少了 G0 窗口的起始段。\n", d.AdjFull.EffectiveStart)
	w("  3. 量化分解（同一引擎）：同窗复权(%s) − G0 缓存(%s) = **%s**（调整口径效应，含数据源差异）；全区间复权(%s) − 同窗复权(%s) = **%s**（区间延长效应）；未复权同窗(%s) 仅作对照（除权跳空未处理，不具可比性）。\n", pct(d.AdjG0Window.TotalReturn), pct(d.G0Cache.TotalReturn), pp(d.AdjustmentEffect), pct(d.AdjFull.TotalReturn), pct(d.AdjG0Window.TotalReturn), pp(d.WindowEffect), pct(d.RawG0Window.TotalReturn))
	w("  - 结论：G0 +10.30%% **不是**在乘法总收益复权数据上的可比值；本报告所有变体统一在同一复权快照、同一窗口内比较，内部可比。旧 +10.30%% 继续作为 G0 历史记录保留，不用于本实验晋级判定。\n\n")

	// 4. 主结果表
	w("## 4. 各变体 dev / OOS 主结果（成本后，滑点 5bp）\n\n")
	w("| 变体 | 名称 | 窗口 | 收益 | 年化 | 超额HS300(年化) | 超额池(年化) | MDD | Sharpe | Sortino | Calmar | 换手(区间/年化) | 平仓 | 胜率 | 盈亏比 | 持有日 | 动能衰竭笔数 |\n|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, v := range b.Variants {
		for _, wm := range []struct {
			name string
			m    WindowMetrics
		}{{"dev", v.Dev}, {"oos", v.OOS}} {
			w("| %s %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %.2fx / %.1fx | %d | %s | %s | %s | %d |\n",
				v.ID, v.Name, wm.name, pct(wm.m.TotalReturn), pct(wm.m.Annualized), pp(wm.m.ExcessHS300Ann), pp(wm.m.ExcessPoolAnn),
				pct2(wm.m.MaxDrawdown), f2(wm.m.Sharpe), f2(wm.m.Sortino), f2(wm.m.Calmar),
				wm.m.TurnoverPeriod, wm.m.TurnoverAnnualized, wm.m.ClosedTrades, pct2(wm.m.WinRate), f2(wm.m.ProfitFactor), f1(wm.m.AvgHoldDays), exitCount(wm.m.ExitAttribution, "动能衰竭"))
		}
	}
	w("\n注：`dev` 有效起点受 120 根预热限制（%s 起），dev+OOS 合计覆盖全部有效交易日；OOS 为 2025-07-01..2026-06-30（12 个月，主判定）；年化按 252/交易日数；超额=年化策略收益−年化基准；换手/年化换手=区间累计成交额/平均权益（年化×252/交易日数；非全窗口为逐笔近似，全窗口为精确 TurnoverAmount）。\n\n", b.Variants[0].Dev.EffectiveStart)

	// 5. 退出归因（OOS，V0 vs V1 及主要变体）
	w("## 5. OOS 退出归因（按 reason 前缀）\n\n")
	w("| 变体 | 退出归因（OOS） |\n|---|---|\n")
	for _, v := range b.Variants {
		w("| %s %s | %s |\n", v.ID, v.Name, exitSparkline(v.OOS.ExitAttribution))
	}
	w("\n")

	// 6. 统计检验与多重检验
	w("## 6. 统计检验、多重检验与过拟合诊断\n\n")
	w("检验族 `exit-rules-2026Q4` = {V1,V2,V3,V4,V5}；主检验为 OOS 日收益差（变体−V0）单侧 Newey-West t（lag=5）；BH-FDR 5 检验；Bonferroni α=0.05/5=0.01；V0 不参与检验。\n\n")
	w("| 变体 | Δ日收益(年化) vs V0 | NW t | 单侧 p | BH q | Bonferroni | 超额HS300 NW t | 超额HS300 p | 超额HS300 90%%CI(年化) | 超额池 NW t | 超额池 p | DSR |\n|---|---:|---:|---:|---:|---|---:|---:|---|---:|---:|---:|\n")
	for _, v := range b.Variants {
		ds := b.Family.QValuesBH[v.ID]
		bonf := "—"
		if v.ID != "V0" {
			bonf = map[bool]string{true: "通过", false: "未过"}[b.Family.PassBonferroni[v.ID]]
			if ds == 0 && b.Family.QValuesBH[v.ID] == 0 {
				ds = 1
			}
		}
		w("| %s | %s | %s | %s | %s | %s | %s | %s | [%s, %s] | %s | %s | %s |\n",
			v.ID, pp(v.DiffVsV0OOS.AnnMean), f2(v.DiffVsV0OOS.NWT), f3(v.DiffVsV0OOS.NWPOneSide),
			func() string {
				if v.ID == "V0" {
					return "—"
				}
				return f3(b.Family.QValuesBH[v.ID])
			}(), bonf,
			f2(v.ExcessHS300OOS.NWT), f3(v.ExcessHS300OOS.NWPOneSide), pp(v.ExcessHS300OOS.CI90LowAnn), pp(v.ExcessHS300OOS.CI90HighAnn),
			f2(v.ExcessPoolOOS.NWT), f3(v.ExcessPoolOOS.NWPOneSide), f3(v.DeflatedSharpeOOS.DSR))
	}
	w("\n- PBO/CSCV（OOS，6 策略×12 块，924 组合）：**PBO=%s**（IS 最优策略在 OOS 的排名低于中位数的比例；<0.5 视为过拟合风险可接受）；dev 同期 PBO=%s。\n", f3(b.PBOOOS.PBO), f3(b.PBODEVE.PBO))
	w("- **PBO 口径更正披露**：OOS 冻结（16:28）时 PBO 初次实现把“相对 OOS 排名 <0.5”误计为过拟合（当时 OOS PBO=0.472）；最终报告前更正为 CSCV 标准定义“IS 最优策略的 OOS 排名差于中位数（排名 1=最好，相对排名 >0.5）”，更正后 OOS PBO=%s、dev PBO=%s（≥0.5，提示过拟合风险高）。冻结 JSON（SHA-256 `71a98b71…`）按 Lead 要求保持不动；OOS 指标、`RoundTrips` 哈希、成本/邻域与 H1 判定方向均不变（H1 原本已因多项不通过而失败，更正后新增 PBO 不通过项）。\n", f3(b.PBOOOS.PBO), f3(b.PBODEVE.PBO))
	w("- deflated Sharpe（Bailey & López de Prado；N=5 试验，SR0 由 V1–V5 日 Sharpe 方差估计）：%s；阈值 DSR>0.8。\n", dsrSummary(b.Variants))
	w("- PBO 说明：%s。PBO/CSCV 对仅 6 个预注册策略、单一样本窗口的诊断力有限，仅作过拟合风险参考（预注册已声明）。\n\n", b.PBOOOS.Note)

	// 7. 成本敏感性
	w("## 7. 成本敏感性（滑点 5/10/20bp；OOS）\n\n")
	w("| 变体 | 滑点 | OOS收益 | OOS年化 | 超额HS300(年化) | 超额池(年化) | MDD | Sharpe | 年化换手 | ΔvsV0(超额) | ΔvsV0(收益) |\n|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, c := range b.CostSensitivity {
		w("| %s | %.0fbp | %s | %s | %s | %s | %s | %s | %.1fx | %s | %s |\n", c.VariantID, c.SlippageBps, pct(c.OOSReturn), pct(c.OOSAnn), pp(c.OOSExcessHS300Ann), pp(c.OOSExcessPoolAnn), pct2(c.OOSMaxDD), f2(c.OOSSharpe), c.OOSTurnoverAnn, pp(c.DeltaVsV0ExcessHS), pp(c.DeltaVsV0Return))
	}
	w("\n")

	// 8. 邻域
	w("## 8. 参数邻域 ±20%%（OOS，单参数扰动，V0 与 V1 同参数对照）\n\n")
	w("| 参数 | 基准值 | 扰动 | 取值 | V0 OOS收益 | V1 OOS收益 | Δ年化超额HS300 | Δ年化超额池 | V1 优于 V0 |\n|---|---:|---|---:|---:|---:|---:|---:|---|\n")
	for _, n := range b.Neighborhood {
		w("| %s | %.4g | ×%.1f | %.4g | %s | %s | %s | %s | %v |\n", n.Param, n.BaseValue, n.Factor, n.Value, pct(n.V0OOSReturn), pct(n.V1OOSReturn), pp(n.DeltaExcessHS300Ann), pp(n.DeltaExcessPoolAnn), n.V1BeatsV0)
	}
	w("\n- 邻域稳健性计数：**%d/%d** 保持 V1 优于 V0（预注册要求 ≥7/10）。%s\n\n", countNeighBeats(b.Neighborhood), len(b.Neighborhood), b.NeighborhoodNote)

	// 9. lockbox
	w("## 9. lockbox 非盲确认（2026-07-01..2026-12-15）\n\n")
	if b.Lockbox == nil {
		w("**尚未打开**。按预注册：dev+OOS 结果已冻结，lockbox 仅在冻结后打开一次；本阶段未评估/未展示 2026-07-01 之后表现。\n\n")
	} else {
		lb := b.Lockbox
		w("> 打开时间：%s｜`non_blind=true`｜污染披露：%s\n\n", lb.OpenedAt, lb.Disclosure)
		w("| 变体 | 收益 | 年化 | 超额HS300(年化) | 超额池(年化) | MDD | Sharpe | 换手(区间/年化) | 平仓 |\n|---|---:|---:|---:|---:|---:|---:|---:|---:|\n")
		for _, v := range Variants {
			m := lb.AllVariants[v.ID]
			w("| %s | %s | %s | %s | %s | %s | %s | %.2fx / %.1fx | %d |\n", v.ID, pct(m.TotalReturn), pct(m.Annualized), pp(m.ExcessHS300Ann), pp(m.ExcessPoolAnn), pct2(m.MaxDrawdown), f2(m.Sharpe), m.TurnoverPeriod, m.TurnoverAnnualized, m.ClosedTrades)
		}
		w("\n- OOS 判定 vs lockbox 确认：V1−V0 区间收益差 **%s**、年化超额HS300 差 **%s**；%s。%s\n\n", pp(lb.V1VsV0Return), pp(lb.V1VsV0Excess),
			map[bool]string{true: "V1 在 lockbox 相对 V0 改善（与 H1 方向一致）", false: "V1 在 lockbox 未优于 V0（与 OOS 方向一致：不改善；非方向反转）"}[lb.V1ImprovesBoth],
			map[bool]string{true: "因 lockbox 已暴露，仅作非盲参考，不单独作为晋级依据。", false: "若 OOS 通过而 lockbox 未改善，按预注册降级为不进入影子/G3；本实验 OOS 已不通过。"}[lb.V1ImprovesBoth])
	}

	// 10. 假设判定与次要变体
	w("## 10. 假设判定与次要变体\n\n")
	w("- **H1（V1 移除动能衰竭）**：%s\n", verdictBool(b.Verdict.H1Supported))
	if len(b.Verdict.H1Reasons) > 0 {
		for _, r := range b.Verdict.H1Reasons {
			w("  - 未通过：%s\n", r)
		}
	}
	w("- **G2 最低线（OOS 12 个月，V1）**：%s\n", verdictBool(b.Verdict.G2GateMet))
	if len(b.Verdict.G2GateReasons) > 0 {
		for _, r := range b.Verdict.G2GateReasons {
			w("  - 未达：%s\n", r)
		}
	}
	w("- 次要变体（V2–V5，全部登记于同族）：\n")
	for _, s := range b.Verdict.SecondarySummaries {
		w("  - %s\n", s)
	}
	if v2, v1, ok := findTwo(b, "V2", "V1"); ok {
		sameRT := "（RoundTrips 哈希与 V1 相同）"
		if v2.OOS.TotalReturn != v1.OOS.TotalReturn || v2.OOS.ClosedTrades != v1.OOS.ClosedTrades {
			sameRT = fmt.Sprintf("（与 V1 不同：收益 %s vs %s、平仓 %d vs %d）", pct(v2.OOS.TotalReturn), pct(v1.OOS.TotalReturn), v2.OOS.ClosedTrades, v1.OOS.ClosedTrades)
		}
		w("  - V2 机理说明：初始止损在“价格≤成本−ATRStopMult×ATR（风险距离≥1.5%%价格）”时先于动能衰竭检查触发；数学上 profitR≤−1 等价于价格≤stop（使用同一风险定义），故“仅浮亏<−1R 才动能衰竭”分支被策略止损前置支配；实测 V2 %s。\n", sameRT)
	}
	if v5, v0, ok := findTwo(b, "V5", "V0"); ok {
		same := v5.OOS.TotalReturn == v0.OOS.TotalReturn && v5.OOS.ClosedTrades == v0.OOS.ClosedTrades
		w("  - V5 说明：本回测持仓恒为 100 股整数倍，<200 股只可能是 100 股；`partialShares` 在 100 股时无论如何都返回 0，故开关不产生交易差异（实测 OOS 与 V0 %s）。开关保留并已单测验证在 100<total<200 时生效；本 15 只池回测不适用。\n", map[bool]string{true: "完全一致", false: "存在差异"}[same])
	}
	w("- **决策**：%s\n\n", b.Verdict.Recommendation)

	// 11. 限制
	w("## 11. 已知限制与偏差来源\n\n")
	w("1. **lockbox 非盲/污染**：G0 已公开全区间、2025/2026 年度与退出归因；OOS 与 lockbox 均受污染，结论只能视为“预注册框架下的非盲复算/探索性证据”，不满足严格 G2 的干净样本外要求；真正干净样本外为 G4 前向（2026-12-16 起）。\n")
	w("2. **样本小且选择偏差**：仅 15 只核心蓝筹（当前池），约 2.5–3 年日线；不含退市/ST 历史，存在幸存者偏差；OOS 仅 12 个月、单一市况；不可外推全 A 股或作为收益承诺。\n")
	w("3. **G0 旧缓存口径问题**：G0 +10.30%% 基于旧源减法前复权缓存；本实验改用乘法总收益复权快照，V0 数值与 G0 不可直接比较（见 §3）；G0 文档继续作为历史基线保留，但后续 G2 比较应以复权快照 V0 为基线。\n")
	w("4. **日线级近似**：T 日收盘信号→T+1 开盘成交；无分钟/竞价/盘口；涨跌停/停牌/成交量拒单按日线近似；成本按固定比例/最低佣金/滑点近似（可能低估冲击成本）；换手/成本粗估与逐笔费用分开报告。\n")
	w("5. **V2/V5 预期等价/无影响**：见 §10；V2 不能作为独立证据；V5 不适用于本回测。V3 交易日计数的交易日历来自 sh000300 指数 bar；V4 冻结 R 使用入场日及之前 260 根内的 ATR14 与收盘价（若持仓超过 260 根会回退动态 R，本回测应无回退；可作为后续检查项）。\n")
	w("6. **参数邻域/成本敏感性为一维诊断**：未覆盖多参数交互；PBO/CSCV 仅 6 策略、单一样本，统计功效有限；Newey-West lag=5 与块自助 block=10 为预注册设定，未做多设定挑选。\n")
	w("7. **未验证**：未做 walk-forward、未做滚动 OOS、未做全市场/其他股票池、未做容量/冲击模型校准、未验证实盘成交；未在影子账户运行。所有建议仅为后续候选，不构成部署或收益承诺。\n\n")

	// 12. 复现与产物
	w("## 12. 复现命令、产物与代码/数据指纹\n\n")
	w("```bash\n# 1) 构建/校验数据快照（fallback 自建；若使用 g1-data 正式快照则跳过构建、直接 validate）\n")
	w("go run ./cmd/research -stage build-dataset -db data/research.db -dataset-out %s -start %s -end %s\n", b.SnapshotDir, b.DataStart, b.DataEnd)
	w("go run ./cmd/research -stage validate -snapshot %s\n", b.SnapshotDir)
	w("# 2) OOS 冻结（dev+OOS；不评估 lockbox）\n")
	w("go run ./cmd/research -stage prelockbox -config %s -snapshot %s -base-dir reports/research/E2-2026-001 -runs-dir reports/research/E2-2026-001/runs -out-dir reports/p2\n", b.ConfigPath, b.SnapshotDir)
	w("# 3) 打开 lockbox 一次（校验与冻结 OOS 一致；已打开则拒绝重复运行）\n")
	w("go run ./cmd/research -stage lockbox -config %s -snapshot %s -base-dir reports/research/E2-2026-001 -runs-dir reports/research/E2-2026-001/runs -out-dir reports/p2\n", b.ConfigPath, b.SnapshotDir)
	w("# 4) 测试\n")
	w("go test ./pkg/backtest ./cmd/backtest ./pkg/strategy ./pkg/research ./cmd/research\n```\n\n")
	w("- 产物：`reports/p2/E2-2026-001_REPORT.md`、`reports/p2/E2-2026-001_REPORT.json`、`reports/p2/logs/`；`reports/research/E2-2026-001/{dataset,runs,oos_frozen.json,lockbox_opened.json}`；预注册 `reports/research/registry/E2-2026-001.md`。\n")
	w("- 运行产物：`runs/{V0..V5}_{5,10,20}bp.json`（完整 PortfolioResult，含 RoundTrips/EquityCurve，可逐笔复核）；OOS RoundTrips SHA-256：%s。\n", rtHashes(b))
	w("- 复现校验：同一快照/同一代码下重复运行 prelockbox 与 lockbox，dev/OOS 指标与 OOS RoundTrips 哈希一致（lockbox 阶段强制校验）；见 `reports/p2/logs/`。\n\n")

	// 13. 附录：变体与生效参数
	w("## 13. 附录：变体精确定义与生效参数\n\n")
	w("| 变体 | 名称 | Experiment 开关 | 精确行为 |\n|---|---|---|---|\n")
	for _, v := range Variants {
		w("| %s | %s | %s | %s |\n", v.ID, v.Name, expStr(v.Experiment), v.Description)
	}
	w("\n- V0 生效参数（`swing_v1` + `Plugin.Apply`）：风险 1.2%%、初始止损 1.6×ATR14、移动 1.8×ATR、三段止盈 1.0R/1.8R/2.8R（30%%/30%%/清仓）、保本 0.7R、移动启用 0.9R、时间止损 10 日、最低分 54、最大持仓 10、单票 18%%、行业 34%%/3 只、现金下限 3%%、组合在险 8%%；`-tp-r`/参数覆盖在研究中仅用于邻域（默认无覆盖）。\n")
	w("- 所有实验开关零值=线上默认行为；未改 `pkg/strategy` 默认参数、未改 `pkg/risk` 语义、未改 `config.json`/生产 DB/服务；`params_sha256` 默认仍为 `19c3ddd654bc…`（由回归测试锁定）。\n")
	w("- 判定阈值回顾（预注册）：G2：OOS 年化超额 vs sh000300 ≥+3.0pp、MDD ≤15%%、Sharpe ≥0.8、年化换手 ≤30x；H1 额外：Δ vs V0 ≥+2.0pp、MDD 恶化 ≤3.0pp、换手上升 ≤20%%、NW p<0.05 且 BH q<0.10（或 Bonferroni）、PBO<0.5、DSR>0.8、10/20bp 仍优于 V0、邻域 ≥7/10；lockbox 方向反转则降级。\n\n")
	w("---\n\n*本报告由 `pkg/research` 自动生成；所有数字来自冻结快照 + 指定代码快照的实际回测，不构成投资建议或收益承诺。*\n")
	return s.String()
}

func f1(x float64) string { return fmt.Sprintf("%.1f", x) }

// e2CodeSnapshot 读取 E2 实现快照（若由仓库根目录生成报告）。
func e2CodeSnapshot() (diffSHA, fileSHA string, files int, head string, ok bool) {
	for _, p := range []string{"reports/research/E2-2026-001/code_snapshot.json", "../../reports/research/E2-2026-001/code_snapshot.json"} {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var cs struct {
			GitHead         string `json:"git_head"`
			DiffSHA256      string `json:"diff_sha256"`
			DependencyFiles []struct {
				Path string `json:"path"`
			} `json:"dependency_files"`
		}
		if json.Unmarshal(raw, &cs) != nil || cs.DiffSHA256 == "" {
			continue
		}
		hb := sha256Hex(raw)
		return cs.DiffSHA256, hb, len(cs.DependencyFiles), cs.GitHead, true
	}
	return "", "", 0, "", false
}

func verdictBool(b bool) string {
	if b {
		return "通过"
	}
	return "未通过"
}

func findTwo(b *E2Bundle, idA, idB string) (VariantEval, VariantEval, bool) {
	var a, c VariantEval
	okA, okB := false, false
	for _, v := range b.Variants {
		if v.ID == idA {
			a, okA = v, true
		}
		if v.ID == idB {
			c, okB = v, true
		}
	}
	return a, c, okA && okB
}

func dsrOf(b *E2Bundle, id string) float64 {
	for _, v := range b.Variants {
		if v.ID == id {
			return v.DeflatedSharpeOOS.DSR
		}
	}
	return 0
}

func familyBrief(b *E2Bundle) string {
	var parts []string
	for _, id := range []string{"V1", "V2", "V3", "V4", "V5"} {
		if q, ok := b.Family.QValuesBH[id]; ok {
			parts = append(parts, fmt.Sprintf("%s p=%.3f/q=%.3f", id, b.Family.PValues[id], q))
		}
	}
	return strings.Join(parts, "，")
}

func oneLiner(b *E2Bundle) string {
	v0, v1, ok := findTwo(b, "V0", "V1")
	if !ok {
		return "数据不足。"
	}
	dRet := v1.OOS.TotalReturn - v0.OOS.TotalReturn
	dEx := v1.OOS.ExcessHS300Ann - v0.OOS.ExcessHS300Ann
	return fmt.Sprintf("在乘法总收益复权的 15 只核心池上，V1（移除动能衰竭）相对 V0 的 OOS 收益差 %s、年化超额HS300 差 %s；统计显著性（NW p=%.3f，BH q=%.3f）与 G2 门槛（超额 %s、MDD %s、Sharpe %s、年化换手 %.1fx）共同决定：%s。",
		pp(dRet), pp(dEx), v1.DiffVsV0OOS.NWPOneSide, b.Family.QValuesBH["V1"], pp(v1.OOS.ExcessHS300Ann), pct2(v1.OOS.MaxDrawdown), f2(v1.OOS.Sharpe), v1.OOS.TurnoverAnnualized, b.Verdict.Recommendation)
}

func rtHashes(b *E2Bundle) string {
	var parts []string
	for _, v := range b.Variants {
		if h, ok := b.OOSRoundTrips[v.ID]; ok {
			parts = append(parts, fmt.Sprintf("%s=%s", v.ID, h[:12]))
		}
	}
	return strings.Join(parts, "、")
}

func expStr(e interface{}) string {
	// 避免对 strategy 包做类型断言；使用 JSON 文本展示字段。
	b, _ := json.Marshal(e)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	var parts []string
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := m[k]
		switch vv := v.(type) {
		case bool:
			if vv {
				parts = append(parts, k+"=true")
			}
		case float64:
			if vv != 0 {
				parts = append(parts, fmt.Sprintf("%s=%g", k, vv))
			}
		}
	}
	if len(parts) == 0 {
		return "（全关）"
	}
	return strings.Join(parts, ", ")
}

// WriteReportOutputs 写出报告 Markdown/JSON；prelockbox 写到 baseDir 的 oos_report.*，
// lockbox 写到 outDir 的 E2-2026-001_REPORT.*。
func WriteReportOutputs(b *E2Bundle, baseDir, outDir string) (mdPath, jsonPath string, err error) {
	md := RenderReport(b)
	jb, err := json.MarshalIndent(b, "", " ")
	if err != nil {
		return "", "", err
	}
	jb = append(jb, '\n')
	if b.Stage == "lockbox" {
		mdPath = filepath.Join(outDir, "E2-2026-001_REPORT.md")
		jsonPath = filepath.Join(outDir, "E2-2026-001_REPORT.json")
	} else {
		mdPath = filepath.Join(baseDir, "oos_report.md")
		jsonPath = filepath.Join(baseDir, "oos_report.json")
	}
	if err := os.MkdirAll(filepath.Dir(mdPath), 0o755); err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(filepath.Dir(jsonPath), 0o755); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(mdPath, []byte(md), 0o644); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(jsonPath, jb, 0o644); err != nil {
		return "", "", err
	}
	return mdPath, jsonPath, nil
}

// FormatTableBrief 为 CLI 控制台输出简报。
func FormatTableBrief(b *E2Bundle) string {
	var s strings.Builder
	fmt.Fprintf(&s, "E2 %s stage=%s snapshot=%s\n", b.ExpID, b.Stage, b.SnapshotID)
	for _, v := range b.Variants {
		fmt.Fprintf(&s, "%-2s dev=%+6.2f%% oos=%+6.2f%% ann=%+6.2f%% exHS300=%+6.2fpp MDD=%5.2f%% Sharpe=%5.2f turnAnn=%5.1fx closed=%3d | ΔvsV0(ann)=%+7.2fpp p=%.3f q=%.3f DSR=%.2f\n",
			v.ID, v.Dev.TotalReturn*100, v.OOS.TotalReturn*100, v.OOS.Annualized*100, v.OOS.ExcessHS300Ann*100, v.OOS.MaxDrawdown*100, v.OOS.Sharpe, v.OOS.TurnoverAnnualized, v.OOS.ClosedTrades,
			v.DiffVsV0OOS.AnnMean*100, v.DiffVsV0OOS.NWPOneSide, b.Family.QValuesBH[v.ID], v.DeflatedSharpeOOS.DSR)
	}
	fmt.Fprintf(&s, "PBO(OOS)=%.3f PBO(dev)=%.3f | H1=%v G2=%v promote=%v\n", b.PBOOOS.PBO, b.PBODEVE.PBO, b.Verdict.H1Supported, b.Verdict.G2GateMet, b.Verdict.PromoteToShadow)
	fmt.Fprintf(&s, "判定：%s\n", b.Verdict.Recommendation)
	return s.String()
}
