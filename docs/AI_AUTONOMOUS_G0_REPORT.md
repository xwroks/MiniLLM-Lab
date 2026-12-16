# AI 自主决策 G0 终审报告（Sprint 0 Wave 2 / 可信基线）

> **闸门**：G0 可信基线（Baseline Truth）· **评审**：2026-12-16 16:15（终稿，北京时间；初评 12:45；15:02–15:06 本流部署；16:08 并行 v7.16 部署并通过测试/冒烟，见 §2/§5 R8 与 `reports/deploy/2026-12-16_v716/VERIFY_REPORT.md`）· **P1/G1/P2 收口追加于 17:55，见 §9**
> **范围**：Wave 1（P0-01/02/03/05/06/07 + P0-04a 首批，见 [第一波报告](AI_AUTONOMOUS_SPRINT0_REPORT.md)）+ Wave 2（P0-04a 剩余 A1–A9、P0-04b 已确认默认、P0-05c、P1-01a 数据管线首段）
> **结论**：**G0 通过（P0-04a A0–A8 清零、A9 回归大部分完成；P0-04b 已确认项落地；A9 残留与延后项登记为遗留；P1-01a full 回补与 P1-02 T0 首采已完成，G1 继续 P1-01b）**；**本流已于 2026-12-16 15:02–15:06 按用户批准完成部署并验证**（候选 `141009fb…`、PID 29504；config 未改；见 §2 与 `reports/deploy/2026-12-16_G0/`）；**并行 v7.16 于 16:08 完成部署（binary `286c2c04…`、PID 3520），16:12 全量测试 37 ok/0 FAIL、冒烟 PASS、DB 迁移有备份；Step 1 决定保留 v7.16 二进制，不回滚 G0**（详见 `reports/deploy/2026-12-16_v716/VERIFY_REPORT.md`）；**P1-02 首个 T0 EOD 已于 15:35 后采集落库**（5,580 快照；每日 15:35 任务已注册）。

---

## 0. G0 判定

| G0 出口条件（升级方案 §3） | 证据 | 状态 |
|---|---|---|
| P0-01/02/03：回测时钟/覆盖修复、真实基线可复现、限制写入 `docs/backtests/` | 主基线 + 参考锚点 + Wave 2 复核（RoundTrips/equity_curve 逐项一致）；代码快照 24 文件 diff `c2a061c4…`；复现命令 | ✅ |
| P0-04：规则语义修复通过测试 | P0-04a A0–A8 落地；A9 回归大部分（残留：afterEquity/DayPnl/ConsecutiveLosses handler 级直测；B3–B5 行为测试延后 P2-02；见 R4）；P0-04 审计 114KB、探针/回归测试 | ✅（A0–A8；A9 部分） |
| P0-04b：需决策项 | 用户「按建议继续」确认：B1=B、B2=只读、B6=LLM 单轮≤2+市价+软目标；B3–B5→P2-02；B7–B9→P1 | ✅（已决策项落地；延后项登记） |
| P0-05：LLM 护栏与预开盘限频 | 矛盾/低置信拒绝（trace 375 1/1 拦截、正常 sell 30/30 放行）；单轮≤2；preopen 最小 60min | ✅ |
| P0-06/G1 前置：数据/研究协议获批 | `DATA_SPEC.md`（+§11 实施状态）、`RESEARCH_PROTOCOL.md`；用户确认 D1–D8 默认 | ✅ |
| P0-07：备份/回滚、全量验证、基线限制 | `reports/sprint0/backup/`；`go build ./...` + `go test ./...` 37 包 ok / 0 FAIL；基线限制已写入报告 | ✅ |
| 数据/研究协议批准 | 用户「按建议继续」；D1 不采购、D2 3 年全 A、D3 含北交所、D4 T0 前向、D5 research.db | ✅ |
| P1-01a 数据首段（非 G0 阻塞） | pilot 42/42；full **5,580/5,580 ok、0 failed、3,844,746 行**、质量门 **pass 16/warn 3/fail 0**；P1-01b 复权/公司行为/状态/情绪/快照待做 | ✅（P1-01a；P1-01b 为 G1 阻塞） |
| 部署（用户 14:32「全部确认」） | 已部署候选 `141009fb…`；最终 PID 29504（15:06:08，经 `AI股灵-进程守护`）；health 200、页面文案/生效值可见、CDP 玩家端冒烟 PASS、uid=9 `armed` 恢复、config 哈希未变 | ✅（`reports/deploy/2026-12-16_G0/`；未 git commit） |
| 并行 v7.16 部署与 Step 1 验证（16:08） | 并行会话 15:46 过渡构建后，于 **16:08:26 重建 `bin/web2_v7.14.0.exe`（`286c2c04…`，17,170,432 B），16:08:27 重启（PID 3520）**；16:08:25 先备份 DB `backups/pre_multi_personal_llm_20261216_1610.db`（67 表，integrity ok），随后 68 表迁移；**16:12 全量测试 37 ok / 16 无测试 / 0 FAIL**；页面含“个人模型/注销/彻底清除”、CDP 冒烟 PASS、uid9 armed、config 未变。**决定：保留 v7.16 二进制，不回滚 G0**（G0 候选 `141009fb…` 仍保留作回滚参考） | ✅（`reports/deploy/2026-12-16_v716/VERIFY_REPORT.md`、`reports/sprint0/step1_full_test.log`、`e2e_smoke.log`） |
| P1-02 T0 前向 EOD（用户 14:32 确认 15:35 起） | 首采 15:35:25→15:36:00、幂等重跑 15:38:50→15:39:24；`mkt_market_snapshot` 5,580 行（100% 覆盖）、`mkt_limit_pool_daily` 107 行、`mkt_market_breadth_daily` 1 行（temp=43，涨停 38/跌停 42/炸板 27）；质量门 PASS with WARN（7/3/0）；`eod_20261216_verify` ALL_OK=True；OS 任务 `AI股灵-前向采集-EOD` 已注册（下次 12-17 15:35） | ✅（`reports/p1/forward/`；详 §4.0） |

**G0 不是“策略已优秀”的结论**：当前默认 `swing_v1` 样本内仍 **+10.30% vs 基准 +14.52%（超额 −4.22pp）**，成本粗估 7.29%，且“动能衰竭”退出是最大亏损源。G0 只证明“基线可信、规则语义与护栏可审计、数据/研究协议就绪”；**未完成 P1/G1 前不进入参数寻优/G2**。

---

## 1. 相对第一波新增交付（Wave 2）

| 项 | 内容 | 证据/验证 |
|---|---|---|
| **A1 state/Regime** | 删除核心池 `detectMarket` 二次判定；`Preview/PreviewPlan` 返回 state 与 `plan.Regime` 同源；`auto_runs.market_state` 经 `RunLease` 落库（成功/跳过/取消/失败/暂停）；10:44 型“neutral 买入记 bear”回放修正 | `reports/sprint0/statefix/SUMMARY.md`；`pkg/loop/state_regime_test.go`（4 场景）、`cmd/web/state_records_test.go`、`pkg/autopilot/run_state_test.go`；`go test` 过 |
| **A3 部分成交** | 部分成交即推进对应阶段（①/②/止损标记；③/普通卖不设 stage）；市价余单由 Worker 按剩余数量续撮（跳过 marketable 限制）；不超卖、T+1/跌停仍拦截 | `reports/sprint0/p0-04a2b/SUMMARY.md`；`pkg/loop/a3_partial_test.go`、`a3_integration_test.go`、`pkg/order/a3_partial_test.go` |
| **A7 用户 LLM 热更新** | 保留用户端点/密钥/模型/预算，`l.llmCfg` 全量跟随全局（预算/重试/优先级/熔断/工具轮次/超时）；`allow_user_override=false` 才禁用；平台 `enabled=false` 不误杀用户模型 | `pkg/loop/llm_hot_test.go`；`reports/sprint0/p0-04a2b/SUMMARY.md` |
| **A8 T+1 时区** | `boughtToday`、`risk.Gate`、`matching`、`order` 的 T+1/日期统一北京时间（UTC+8）；`matching.SetClock` 注入兼容回测；其他展示日期残留登记 | `pkg/loop/tz_t1_test.go`、`pkg/risk/tz_t1_test.go`、`pkg/matching/tz_t1_test.go`、`pkg/order/tz_t1_test.go` |
| **A5 withQuote/统一 basis** | `effectiveBars`：仅当末根日线=报价交易日才用实时价覆盖 Close/High/Low；入场/退出/在险统一使用；备源不污染昨日 bar；`holdingPlan` 仍用 `q.Price` 触发/R | `reports/sprint0/p0-04a3/SUMMARY.md`；`pkg/strategy/effective_bars_test.go`（5 测试）；回测结果不变（§2） |
| **A6 文案/规则说明** | `Strategy.Summary` 对齐：1.0/1.8/2.8R 30%/30%/剩余、趋势破位 R<0.2、时间止损 10 **自然日**、<200 股不分段；不改策略行为 | `pkg/strategy/summary_test.go`；`reports/sprint0/p0-04a3/SUMMARY.md` |
| **B1/B2 文案/只读** | 玩家端授权弹窗：止损/止盈标“仅记录、不参与执行；实际由 ATR/R 规则决定”，删除“止损≤5%/止盈≤15% 已生效”；保留字段/存储兼容；管理端配置页标“策略固定/仅闸门生效/需重启生效”+当前生效值，删除旧默认值提示；`manager.For` 不再打印被插件覆盖的最低分/时间止损；下限拒绝文案列全豁免 | `reports/sprint0/p0-04b-copy/SUMMARY.md`；`cmd/web/p0_04b_copy_test.go`、`risk_mode_ui_test.go`、`pkg/engine/manager_test.go`、`pkg/risk/gate_test.go`；`node --check` 6/6 JS 通过 |
| **B6 LLM 单轮上限/市价** | `maxLLMExtraExitsPerRound=2`：仅对有效额外整仓退出按 confidence 降序稳定取前 2；策略卖单/硬止损不占额度；LLM 提前退出清空 `OrderType/LimitPrice` 走市价；提示词对齐“单轮≤2、5 只为软目标、退出豁免下限、硬约束不可绕过” | `reports/sprint0/llm/P0-05c_SUMMARY.md`；`review_guard_test.go` 新增 7 测试（3/5 条→2 条、策略卖单不占额、稳定排序、限价清空等） |
| **A2/A4（Wave 1 已交付）** | 涨跌停按板块/ST/CB 归一化；130 股零股全清、部分卖整手、订单校验仅放行零股一次性清仓 | `reports/sprint0/p0-04a2/SUMMARY.md` |
| **A9 回归测试** | 新增/扩展：`state_regime_test`、`state_records_test`、`a3_partial*`、`llm_hot_test`、`tz_t1_test`（loop/order/matching/risk）、`effective_bars_test`、`summary_test`、`p0_04b_copy_test`、`review_guard_test`（上限/市价 7 项）、`gate_test`、`oddlot_test`、`limits_test` 等；`TestHTTPServerWriteTimeoutCoversLLMBudget` 补齐；**残留**：`afterEquity/DayPnl/ConsecutiveLosses` handler 级直测未补；B3–B5 行为测试延后 P2-02 | 全量 `go test ./...` 37 包 ok / 0 FAIL（12:39；12:5x 补 timeout 测试后 `cmd/web` 再跑通过）；残留登记 R4 |
| **P0-05b** | 预开盘非交易时段最小 60min（原 15min）；交易轮次不变 | `cmd/web/preopen_schedule_test.go` |
| **P1-01a 数据首段** | `pkg/researchdata` + `cmd/researchdata`：schema 25 表+2 视图、搜狐 raw 日线/指数、北交所支持、腾讯 sh000985 回退、日历、质量门 13 项、断点续跑、原始响应 SHA-256；pilot 42/42、29,346 行；**full 5,580/5,580 ok、0 failed、3,844,746 行**、质量门 PASS with WARN（pass 16/warn 3/fail 0） | `reports/p1/SUMMARY.md` §5、`full_quality.{md,json}`、`full_run.json`、`docs/DATA_SPEC.md §11`；`go test ./pkg/researchdata` 23 测试 |
| **研究协议** | `RESEARCH_PROTOCOL.md`：预注册模板、dev/OOS/lockbox 切分、成本/统计/多检验、G0–G4 闸门、报告要求、上线/回滚 | [RESEARCH_PROTOCOL.md](RESEARCH_PROTOCOL.md) |
| **基线复核** | Wave 2 代码冻结后重跑：主基线/参考锚点与 Wave 1 全部结果字段、RoundTrips、equity_curve 逐项一致；仅时间戳/快照刷新 | `reports/sprint0/backtest/wave2_rerun.md`、`baseline_metrics.json`（`wave2_rerun.all_result_equal=true`）；代码快照 `c2a061c4…`（24 文件，HEAD `837afee`） |

**核心修复对应的现场问题**：10:44 轮“日志 neutral/记录 bear 且买入 2 笔”→ A1 后统一为 `sideways`；09:32 单轮 LLM 3 只退出 → B6 后单轮最多 2 只（策略卖单不受限）；A2 修正创业板 −10% 被误判跌停导致止损/退出被阻断；A4 修正 130 股永远无法清仓；A3 修正部分成交重复同阶段/市价余单不续撮；A5 修正备源把今日价写进昨日 bar、入场/退出指标不一致；A8 消除非东八区服务器 T+1 错位风险。

---

## 2. 验证与不变式

| 检查 | 结果 | 证据 |
|---|---|---|
| `go build ./...` | 通过（无输出） | 12:39 |
| `go test ./... -count=1 -timeout 300s -p 1` | **13:27 稳定树：37 包 ok / 16 无测试 / 0 FAIL**（`g0_final_test.log`）；15:52 并行 v7.16 迁移 WIP 曾 36 ok/FAIL `pkg/store`（已由并行修复）；**16:12 当前树（v7.16）：37 ok / 16 无测试 / 0 FAIL**（`step1_full_test.log`） | `reports/sprint0/{g0_final_test.log,g0_final3_test.log,step1_full_test.log}` |
| 基线复核 | 主基线 **+10.30% / +14.52% / MDD 7.87% / Sharpe 0.55 / 522-306 / 换手 69.19x**；参考锚点 **+9.72% / 499-299** 不变；逐字段/RoundTrips/equity_curve 一致 | `wave2_rerun.md`、`docs/backtests/*.json` |
| 代码快照 | 24 文件；`git_head=837afee`；diff SHA-256 `c2a061c4…` 与实际文件哈希一致 | `reports/sprint0/backtest/code_snapshot.{json,diff}` |
| `config.json` | 哈希 `1d074a8c651d2f11afe65ad34862c3643c93c018d9e11a6674583e6efe194fc7`，与 10:46 备份一致；本波未改 | `reports/sprint0/backup/MANIFEST.json` |
| 生产 DB 隔离 | `data/aiguling.db` 无任何 `mkt_*` 研究表（67 表）；`data/research.db` 独立（26 表）；研究写入只进 research.db | 只读核验 `reports/sprint0/_chk_db.py` |
| `docs/V5.1.0_*` | 未改动；旧报告不可与 G0 基线混用 | `git status` |
| 备份/回滚 | config、DB 快照、MANIFEST 完整；回滚见 `RESEARCH_PROTOCOL.md` §8 | `reports/sprint0/backup/` |
| 部署与当前服务 | **本流部署（15:02–15:06）**：旧 PID 14564/binary `474ff9f6…` → 候选 **`141009fb…`** → PID 29504（15:06:08 经 `AI股灵-进程守护` 拉起）；health 200、uid=9 `armed`、实时页面新文案/生效值、CDP PASS；config 未变。**当前运行（16:08 起）**：并行 v7.16 binary **`286c2c04…`**、**PID 3520**（16:08:27 启动）；16:12 全量 37 ok/0 FAIL、CDP 冒烟 PASS、DB 68 表迁移备份；**Step 1 决定保留 v7.16 二进制** | `reports/deploy/2026-12-16_G0/`（本流部署/回滚备份）；`reports/deploy/2026-12-16_v716/VERIFY_REPORT.md`（当前运行验证） |
| 并行未提交改动 | `pkg/config`（LLM 默认值清理等）、`pkg/store/sqlite.go`、`pkg/llm/client.go`、`cmd/evolve` 等由并行会话修改；与本波共享文件（loop/gateway/order/web 等）共存；全量测试通过 | `git status`；本报告只对本波 hunk 负责 |

---

## 3. P0-04b 决策落地矩阵

| ID | 决策（用户「按建议继续」） | 落地 | 状态/后续 |
|---|---|---|---|
| B1 配置权威 | 先 **B**：插件显式权威 + 只读生效值；A（显式覆盖白名单）留 P1 影子验证 | 管理端徽标/生效值/旧默认值清理；`manager.For` 日志修正；不改保存/读取/策略 | ✅ 最小落地；**残留**：输入框仍可编辑（未 readonly）；生效值字符串部分硬编码，风险档变化需同步；A 未实现 |
| B2 授权止损/止盈 | **A 只读**：仅记录，不参与执行；不实现硬兜底 | 玩家端/`mandate.go` 文案；保留字段存储/API 兼容；删除“已生效”误导 | ✅；硬兜底未立项；`stop_loss_pct/take_profit_pct` 仍无执行消费方 |
| B6 LLM/持仓下限 | **允许 LLM 退出但单轮≤2 只；5 只为软目标并披露**；退出强制市价；提示词对齐 | `maxLLMExtraExitsPerRound=2`；清空 OrderType/LimitPrice；提示词 4 处；测试 | ✅；常量未配置化；拒绝仅日志；`portfolio_note` 一致性未做 |
| B3 时间止损 | 先文档说明；P2-02 消融回测后定 | `Strategy.Summary` 标 10 自然日；未改行为 | ⏸ 延后（P2-02）；`daysHeld` 自然日仍生效 |
| B4 R 冻结 | 同上 | 未改行为 | ⏸ 延后（P2-02） |
| B5 <200 股 | 同上 | Summary 注明不分段；未改行为 | ⏸ 延后（P2-02） |
| B7 6R/风险单位 | P1 统一；当前口径记录 | 未改 | ⏸ P1 |
| B8 手动执行异步/全局开关 | P1 评估异步化；当前 150s 覆盖 90s 预算 | WriteTimeout 150s（Wave 1）；其余未改 | ⏸ P1；`retry=1` 最坏 180s 残留 |
| B9 日笔/冷却/日亏口径 | P0-04b/P1 统一定义 | 未改；afterEquity 已修但缺直接单测；worker 部分成交不计入 DayTrades；fast exit 不计日笔；`DayStartEquity`=首轮权益；`ConsecutiveLosses` 为“成交后权益低于当日起点” | ⏸ P1（已登记 R4） |
| D1–D8 数据默认 | 不采购、3 年全 A 含北交所、T0 前向、research.db、当前行业回溯并声明、新闻前向、缺失退市/ST 声明 | DATA_SPEC §8.3 + RESEARCH_PROTOCOL | ✅ 已按此推进 P1-01a |

---

## 4. P1-01a 数据进展（G1 前置）

### 4.0 P1-02 T0 前向 EOD 首采（2026-12-16 15:35 后，已完成）

- **来源/耗时**：东财 push2 clist 连续 EOF（3 次尝试）→ 自动新浪 `hs_a` 57 页兜底；指数走新浪 6 条；64 请求/次，≤2 QPS、并发≤2；首采 15:35:25→15:36:00（exit 0，34.5s）；幂等重跑 15:38:50→15:39:24（content 指纹一致，`ALL_OK=True`）。
- **落库**：`mkt_market_snapshot('2026-12-16')` **5,580 行**（valid=5,580，missing=0，停牌 5；close/pb/total_cap/float_cap/pct 100%，OHLC/量额/换手 99.91%，PE 99.82%，pct60 99.35%，ytd 97.26%）；`mkt_market_breadth_daily` 1 行（universe 5,580；up 1,513 / down 3,943 / flat 119 / halted 5；涨停 38 / 跌停 42 / 炸板 27；seal_rate 58.46%；median −0.843%；amount 1.410 万亿；**temperature 43**；emotion-v1/is_eod=1）；`mkt_limit_pool_daily` **107 行**（近似派生，无分钟/历史状态）；`eod-20261216` run `forward/ok`/rows_ok 5,580/rows_fail 0；parts 58（57 新浪 ok 均带 raw_sha256 + 1 东财失败页）；`mkt_daily_bar` 未混写（12-16 行=0）；DB 700,203,008 B、integrity ok。
- **质量门**：**PASS with WARN（pass 7 / warn 3 / fail 0 / info 1）**：EOD-03 新浪兜底缺 `volume_ratio/industry/concepts/flow`（0%）；EOD-07 东财失败切新浪；EOD-08 日历未含 2026-12-16（工作日+实时判定）；OHLC 非法 0、单位异常 0/5,575、宽度/涨停池自洽。
- **自动化**：已注册 Windows 计划任务 **`AI股灵-前向采集-EOD`**（工作日 15:35，运行 `reports/p1/forward/run_eod.ps1`，下次 **2026-12-17 15:35**）；今日首采由脚本手动执行两次（幂等重跑），**未在首采后再触发任务**以保持冻结证据一致；脚本重复执行已验证；停用：`Unregister-ScheduledTask -TaskName 'AI股灵-前向采集-EOD' -Confirm:$false`。
- **遗留**：本次新浪兜底缺量比/行业/概念/资金流（东财镜像/备源或后续重试）；`mkt_trading_calendar` 补 12-16/12-17 与 2027 排期（否则工作日节假日可能误采、EOD-08 持续 warn）；行业/概念日度+成分、资金流、新闻、池内分钟、3 分钟聚合、竞价、`mkt_security` 当日新上市刷新、`dataset_snapshot` 前向 manifest 待后续（§5 R7）。

### 4.1 P1-01a 全市场回补（已完成）

- **pilot（已完成）**：42 只 = main 16 / gem 10 / star 8 / bse 8（含核心池 15、ST 2、北交所 8）；日线 **42/42 ok、29,346 行**；指数 **9/9 ok、6,435 行**（8 搜狐 + `sh000985` 腾讯回退）；日历 **715 开市 + 364 休市**；质量门 **PASS with WARN**（pass 15 / warn 4 / fail 0：DG-01D 小样本停牌、DG-06 4 处 raw 跳变含比亚迪 −66.94% 疑送转、DG-09 复权因子待 P1-01b、DG-10 2 新上市+6 缺口）；单位 avg=1.0008；重复/OHLC 非法 0；断点续跑与源回退实测通过。
- **full（全市场 5,580 只，已完成）**：12:20:36 启动 → 12:26 在 660/5,580 暂停 → 12:39:35 断点续跑 → **13:20:57 完成**（活跃约 47m；续跑 41m22s；≤2 QPS/并发≤2，5,591 次请求，2 次重试均成功）。
  - **覆盖**：5,580/5,580 = **100%**（main 3,193、gem 1,411、star 617、bse 359 均 100%）；**3,844,746 行**；最新日 5,577/5,580 = 99.95%（stale 3：sh600180/sh603213/sh603359）；分日覆盖 min 99.23%、mean 99.87%、0/715 天低于 98%；**failed=0**；分片 5,640 全 ok、`raw_sha256` 全非空；DB 698,744,832 B、`integrity_check=ok`。
  - **质量门 PASS with WARN（16 pass / 3 warn / 0 fail）**：DG-06 raw 跳变 **294 行**（含新股无涨跌停、除权送转如 sz002594 −66.94%，另有 `sh601091 2026-09-18 +177.74%` 待核对）；DG-09 复权因子待 P1-01b；DG-10 区间后上市 361 只、区间内缺口 842 只/4,965 开市日。**raw 不可直接用于收益/指标回测**（与 P1-01b 结论一致）。
- 关键发现：搜狐 `cn_920xxx` 支持北交所（8/8）；搜狐指数 8 条（含 `bj899050`），`sh000985` 需腾讯回退；3 年请求 0.2–0.3s/60–73KB；新浪 `datalen` 取最早 N 条不适用；raw 3 年即出现大跳变，**raw 不可直接当复权收益**；工作区内自编译 exe 打不开 `data/` SQLite（沙箱环境问题，`%TEMP%`/`go run` 正常）。
- **P1-01b（下一步，G1 阻塞）**：全市场公司行为（东财扩窗/翻页）+ `mkt_adj_factor` 后复权因子 + 前复权校验；`mkt_security_status`（涨跌停/停牌/ST/上市天数）+ 名称历史；退市/暂停清单；情绪/涨停池重建（12-09/12-15 回归）；`dataset_snapshot` 冻结；补采 full 失败/缺口代码。
- **P1-02（T0 前向）**：**EOD 全市场富字段快照 + 宽度/涨停池已启动并完成首采（§4.0）**；行业/概念日度+成分、资金流、新闻、池内分钟、3 分钟聚合、竞价、东财备源重试为后续；日历补 2027；计划任务已注册。
- **P1-03 研究引擎**：未开始（只读快照、实验登记/runner、PBO/deflated Sharpe、报告模板）。

---

## 5. 遗留与风险登记（不阻塞 G0，但阻塞 G1/G2/上线）

| ID | 项 | 级别 | 处理/门 |
|---|---|---|---|
| R1 | P1-01a full 回补 | — | **已关闭**：5,580/5,580 ok、0 failed、3,844,746 行、质量门 16/3/0；证据 `reports/p1/full_quality.md`、`SUMMARY.md §5` |
| R2 | 复权因子/公司行为/状态/情绪/`dataset_snapshot`（P1-01b）；DG-06 294 跳变、DG-10 361 新上市+842 缺口/4,965 天、DG-09 因子、stale 3、`sh601091` 异常 | 高（G1/G2） | **已关闭（17:55，见 §9）**：G1 通过（带 warn/声明）；最终快照 `ds-20261216-237d2a44`；DG-06 294 全归因、`sh601091`=新股首 5 日无涨跌幅；ST 10% 实测/11 行 EOD 误标已审计披露。残余：名称历史/退市清单缺失、12-16 ST 口径、2027 日历 provisional |
| R3 | B3–B5 时间止损自然日/R 漂移/<200 股；换手 69x、成本 7.29%、动能衰竭 −16.5 万 | 高（P2） | **P2-02 首实验已完成（17:55，见 §9）**：E2-2026-001 预注册 → OOS/lockbox；**H1 未通过、G2 未达 → 不晋级、不改线上**；B3–B5 消融（V3/V4/V5）均未改善/无影响，保留现有规则。残余：换手/成本治理与下一轮预注册假设 |
| R4 | A9 残留：afterEquity/DayPnl/ConsecutiveLosses 缺 handler 级直测；B3–B5 行为测试延后；B7 6R 风险单位、B8 手动异步/retry、B9 日笔/冷却/日亏口径 | 中（P1） | P0-04b/P1 统一；worker 部分成交统计、fast exit 计数、DayStartEquity 口径写入文档/测试 |
| R5 | 配置权威 A（显式覆盖白名单）未实现；输入框仍可编辑；UI 生效值部分硬编码 | 中 | P1 影子验证后引入；先保持 B 与文档/测试一致 |
| R6 | 代码残留：FastExit 仍覆盖 UI state；worker 后续成交不进 auto_runs/DayTrades；其他展示日期本地时区；盘中未完成 bar 仍入指标；LLM 拒绝仅日志；`portfolio_note` 未校验；预开盘仅内存 60min（跨重启失效、无变化触发）；涨跌停新股/退市整理/ETF 子类；shadow 零股截断；回测不含部分成交/零股/LLM/授权 | 中 | 已登记审计/各 SUMMARY；P1/P2 逐项收敛；不改变 G0 基线 |
| R7 | 数据缺口：幸存者偏差（无退市/暂停清单）、行业/概念历史仅当前回溯、分钟/竞价/新闻/公告历史仅前向、3–5 年资金流/PE-PB 需采购；T0 EOD 新浪兜底缺量比/行业/概念/资金流；日历未含 12-16/2027 | 高（G2/G4） | **部分关闭（17:55，见 §9）**：日历已补至 2027（provisional，1,460 行）；T0 扩展字段落独立表 `mkt_market_snapshot_ext`（量比 5,574/行业 2,625/概念 2,619/主力 5,210；缺失 NULL）；板块/分钟/新闻/当日资金流已落库。仍未关闭：退市/名称历史、行业历史、120d 资金流（push2test 历史不可信）、北交所排除、竞价语义待 12-17 实采；G2 结论必须声明边界 |
| R8 | **Step 1 已闭环**：本流 G0 部署成功（15:02–15:06，`141009fb`/PID 29504）；并行 v7.16 最终部署（16:08，`286c2c04`/PID 3520）；**16:12 全量测试 37 ok/0 FAIL、冒烟 PASS、DB 迁移有备份、config 未变；决定保留 v7.16 二进制**。残余：v7.16 非本流逐行审计；真实交易时段登录后/个人模型/注销流程未口令冒烟；并行会话若继续改动需末次复核 | 中（运行观察） | **17:55 追加**：并行会话 16:58–17:52 继续更新 v7.16（LLM 配置/页面/测试/脚本），二进制多次重建/重启；末次复核见 `reports/deploy/2026-12-16_v716/VERIFY_REPORT.md` 与 `reports/sprint0/STATUS.md §7`（以最终稳定树为准）；观察 `logs/web_7.14.0.err.log`、`auto_runs.market_state`；回滚参考 G0 `141009fb`/`474ff9f6` + DB 备份 |
| R9 | 并行改动：风险模式已提交（`b7185f8..837afee`）；`pkg/config` LLM 默认清理、v7.16 会员个人模型/注销/彻底清除等未提交改动与 G0 共存；本波未 commit | 高 | 提交前按文件归属拆分/评审；v7.16 已通过全量测试与冒烟但未提交；本报告不替并行改动背书 |

---

## 6. 复现/证据索引

- 回测：`docs/backtests/2026-12-16_swing_v1_baseline.{md,json}`、`..._gate_head_reference.{md,json}`、`docs/backtests/README.md`、`reports/sprint0/backtest/{SUMMARY.md,wave2_rerun.md,code_snapshot.*,baseline_metrics.json,g0_full_test.log}`
- 审计/修复：`reports/sprint0/P0-04_semantics_audit.md`；`reports/sprint0/{statefix,p0-04a2b,p0-04a3,p0-04b-copy,p0-04a2}/SUMMARY.md`；`reports/sprint0/llm/{SUMMARY.md,P0-05c_SUMMARY.md,confidence_stats.txt}`
- 数据：`docs/DATA_SPEC.md`（+§11）、`docs/RESEARCH_PROTOCOL.md`、`reports/p1/{SUMMARY.md,pilot_quality.*,full_run*.log,FORWARD_COLLECT_PLAN.md}`、`data/research.db`
- 测试：`go test ./... -count=1 -timeout 300s -p 1`（12:39 与 13:27 两次，均 37 ok / 0 FAIL，`reports/sprint0/g0_wave2_test.log`、`g0_final_test.log`）；各包专项测试见上述 SUMMARY
- 部署/回滚：`reports/deploy/2026-12-16_G0/{DEPLOY_REPORT.md,MANIFEST.json,MANIFEST_pre.json,SUPERSEDED_NOTE.md}`（pre binary `474ff9f6…`、candidate `141009fb…`、config bak、DB 在线备份 14:36:47、git diff；并行覆盖说明）；**当前运行 v7.16 验证：`reports/deploy/2026-12-16_v716/{VERIFY_REPORT.md,MANIFEST.json,page_*.html,e2e_smoke.log}`**；`RESEARCH_PROTOCOL.md` §8
- P1-02 T0：`reports/p1/forward/{README.md,eod_20261216_manifest.json,eod_20261216_quality.md,eod_20261216_summary.json,eod_20261216.log,eod_20261216_verify.txt,run_eod.ps1}`；`reports/p1/FORWARD_COLLECT_PLAN.md §7.4`；任务 `AI股灵-前向采集-EOD`（工作日 15:35，下次 12-17）
- 第一波报告（历史）：[AI_AUTONOMOUS_SPRINT0_REPORT.md](AI_AUTONOMOUS_SPRINT0_REPORT.md) / `.html`

---

## 7. 诚实边界与未验证项

1. **G0 通过不等于策略有效**：当前策略仍跑输等权基准、样本仅 15 只蓝筹/480 日/样本内；不得据此调参或对外承诺。
2. **Wave 2 修复仅经单元/集成/回放测试**，未在真实运行服务上长周期观察；`afterEquity`/`DayPnl` 缺直接 handler 测试；A3 部分成交/余单续撮只在测试与合成场景验证；A5/A8 回测等价性已验证，但实盘盘中行为待影子观察；A2 涨跌停覆盖范围有限（新股/退市整理/ETF 子类未覆盖）；A4 零股仅全清。
3. **P1-01a full 已完成但仍是 raw 日线**：5,580/5,580 覆盖、0 failed，但有 294 行 raw 跳变、842 只缺口/4,965 开市日、3 只 stale、361 只新上市；**复权因子/公司行为/状态/情绪/快照尚未建**，不能用于收益评估；`mkt_security` 来自当前快照，**存在幸存者偏差**；G1 仍需 P1-01b。
4. **测试通过范围**：`go test ./...` 在当前共享工作区通过，包含并行未提交改动（如 LLM 默认值清理）；这些改动非本波交付，本报告不声称对其审计；提交/部署前需统一评审与冻结。
5. **服务与部署**：本流 G0 部署（15:02–15:06，`141009fb`/PID 29504）已完成并验证；并行 v7.16 于 16:08 部署（`286c2c04`/PID 3520），16:12 全量测试 37 ok/0 FAIL、CDP 冒烟 PASS、DB 68 表迁移有备份（`backups/pre_multi_personal_llm_20261216_1610.db`）、uid9 armed、页面含新文案/个人模型/注销；**Step 1 决定保留 v7.16 二进制**（详见 `reports/deploy/2026-12-16_v716/VERIFY_REPORT.md`）。**未验证/边界**：v7.16 由并行会话开发，本流未逐行审计；真实交易时段上线后的 LLM 复核上限/涨跌停/零股/部分成交、管理端登录后的个人模型/注销/彻底清除交互未用口令冒烟；`pkg/store` 的迁移/删除/个人模型由全量测试覆盖；回滚参考 `DEPLOY_REPORT.md §2/§6` 与 `reports/deploy/2026-12-16_G0/`。
6. **LLM 护栏**：阈值 0.5 来自 30 条正常 sell（样本有限）；关键词规则不能覆盖反讽/双重否定/英文；单轮上限 2 为固定常量；拒绝日志未落库；`portfolio_note` 一致性未校验。
7. **时间/时区**：T+1 路径已统一北京时间；其他展示/账本日期残留；服务器非东八区部署需复核；回测注入时钟行为已核对。
8. **数据/许可**：全部数据来自公开免费源，未采购；商业数据报价/许可未询价；金十/东财等接口稳定性未验证；不含实盘券商。

---

*G0 终审报告 · 2026-12-16 · Lead；本报告与 `RESEARCH_PROTOCOL.md` 共同构成 G0 交付。*

---

## 9. P1/G1/P2 收口（2026-12-16 17:55 追加；不改 §0–§8 历史结论）

> 17:55 时的 P1/G1/P2 状态；详细验收与证据见 `reports/g1/G1_GATE_REPORT.md`、`reports/g1/DATA_G1_REPORT.md`、`reports/p2/E2-2026-001_REPORT.md`、`reports/p1/forward/README_P1_02B.md`、`reports/sprint0/STATUS.md §7`。§5 中 R2/R3/R7/R8 的“当前状态”以本节为准。

- **P1-01b → G1：通过（带 warn/声明）**。最终快照 `ds-20261216-237d2a44`（manifest `237d2a4415bc…`；dataset snapshot `ds-20261216-3ab8ef2e`；`verify-g1 --full-hash` OK；quality 32 pass/3 warn/0 fail/4 info）。`mkt_daily_bar`/`mkt_adj_factor`/`mkt_daily_bar_qfq` 各 **3,844,746**；公司行为 15,593/14,510 事件；复权事件 14,500（东财命中 99.39%；复权收益≡pct，max diff 0.005pp）；`mkt_security_status` 3,849,721；日历 1,460（开市 970；2027 provisional）；`mkt_market_breadth_daily` 716、`mkt_limit_pool_daily` 89,596；DG-06 294 全归因、`sh601091`=2026-09-17 新股首 5 日无涨跌幅（raw 不改）；核心池 `backtest_core15.json` sha `afabb87a…`（15×715+index715）。
- **重要发现**：主板 ST/*ST 实际按 **10%** 交易；3 年重建/状态用 10% 带；12-16 EOD 按 5% 规则有 **11 行主板 ST 误标**（本轮保留原行不改，`st_rule_audit.json` 披露；建议下一版 EOD 修正后经批准重导）。其余声明：名称历史=0/退市未回补（幸存者偏差）、2027 交易所公告待核验、12-09/12-15 生产基线差异 warn 已归因。
- **P1-03 研究引擎 + P2-02 / E2-2026-001：完成；不晋级**。预注册 16:12 → dev+OOS 冻结 → lockbox 一次（16:48:18，非盲）→ 最终报告 `reports/p2/E2-2026-001_REPORT.md`。**H1（移除动能衰竭）未通过；G2 未达**：V0 OOS +9.91%（年化 +10.34%，超额 HS300 −17.40pp，MDD 8.15%，Sharpe 0.94）vs V1 +6.34%（Δ年化 −3.43pp，NW p=0.746，BH q=1.0，MDD 12.20%，Sharpe 0.63）；V2≡V1、V5≡V0、V3/V4 更差；PBO(OOS)=0.528（旧口径更正已披露）、DSR 0.656；成本 10/20bp 下 V1 均更差；邻域 4/10；lockbox V1 仍劣于 V0（−1.23pp）。**不进入影子/G3、不部署策略、不改线上/默认参数**（默认参数哈希 `19c3ddd654bc…` 不变）；G0 缓存 +10.30% 复现且 RoundTrips 哈希一致；fallback 16:28 提前触发/非盲 lockbox 已披露；与官方快照容差内一致。
- **P1-02 前向采集：核心完成、带缺口**。T0：板块 221/9,864、分钟 193,600（800×242，100%）、当日资金流 5,217（5,206 全字段对账一致）、新闻 286、快照扩展 5,580（主表未动）、盘中/竞价 0（首日 12-17）；`_verify_forward.py` 19/19。缺口：板块 49/172（未达 80/300）、120d 资金流未回补（push2test 历史不可信，未落库）、北交所 359 排除、竞价语义待 12-17 实采。8 个 OS 任务已注册（竞价 09:15/盘中 09:28/新闻 08:55/分钟 15:12/EOD 15:35/板块 15:45/增强 15:56/资金流 16:00）；`run_eod.ps1` 日历守卫已实测（休市 exit 3 跳过）。
- **Step 1 / 并行会话**：并行 v7.16 在 16:58–17:59 继续更新 LLM 配置/页面/测试/脚本并多次重建/重启（16:59 PID 11296 `b326d292…` → 17:12 PID 24216 `a121e730…` → 17:47 PID 12872 `19d91761…` → **17:52 PID 27596 `eb4da2c8…` → **17:59 PID 12044 `7272df15…`**，末次源码编辑 17:58:37）。**末次复核（18:08–18:09）：全量测试 39 ok / 19 无测试 / 0 FAIL（`step1g_full_test.log`，exit 0）、CDP 冒烟 PASS、health 200、DB 68 表/integrity ok、config 未变；决定保留 `7272df15…`（PID 12044）**；详见 `reports/deploy/2026-12-16_v716/VERIFY_REPORT.md`。本流不代并行改动逐行背书，未 commit；若并行在 18:09 后继续编辑需重跑复核。
- **未关闭/下一步**：① 12-17 首日实跑并复核 8 个前向任务；② EOD ST 10% 修正→批准后重导 12-16→重算快照；③ 名称历史/退市清单/行业历史/120d 资金流源；④ 2027 交易所公告核验；⑤ 新预注册假设（不得用 E2 结果调参）；⑥ `mkt_daily_bar` 当日增量；⑦ 可选 `VACUUM`（DB 2.55 GiB，WAL 0，integrity ok）；⑧ 并行未提交改动的归属评审与提交。
