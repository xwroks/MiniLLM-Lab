# WAVE3 任务板（v2.0 实施方案执行跟踪）

> 更新：2026-12-16 晚（W0 完成 / W1 进行中）
> 基线：`837afee` → W0 收口后 `HEAD` 见 `reports/deploy/2026-12-16_w0/MANIFEST.json`
> 写边界：共享文件（`pkg/strategy/strategy.go`、`pkg/loop/loop.go`、`cmd/web/v3_handlers.go`、`cmd/web/main.go`、`config.json`）改动必须在下方登记并串行。

## W0 收口治理

| ID | 状态 | 证据 / 备注 |
|---|---|---|
| W0-01 未提交改动分组提交 | ✅ 完成 | 3 个提交：`feat(v7.16)` 78 文件 / `feat(research)` 59 文件 / `docs` 28 文件；工作树干净 |
| W0-02 构建 + 全量测试 | ✅ 完成 | `go build ./...` 0；`go test ./... -count=1 -timeout 300s -p 1` 39 包 ok / 0 FAIL；日志 `reports/deploy/2026-12-16_w0/test.log` |
| W0-03 基线冻结存档 | ✅ 完成 | DB 备份（integrity ok，68 表）+ config 备份 + 二进制 SHA256 `7272df15…` + PID 12044 / 8800 / 8900；见 `reports/deploy/2026-12-16_w0/MANIFEST.json` |
| W0-04 文档与任务板 | ✅ 完成 | 本文件；`AI_AUTONOMOUS_UPGRADE_PLAN.md` 状态行更新指向 v2 |

## W1 可信收口 + 数据补缺

| ID | 状态 | 改动 / 证据 | 验收 |
|---|---|---|---|
| W1-01 12-17 前向首日实跑复核 | ⏳ 待 12-17 执行 | 任务已注册（09:15 竞价 / 09:28 盘中 / 15:12 分钟 / 15:35 EOD / 15:45 板块 / 16:00 资金流） | 首日 run ok、行数/质量报告 |
| W1-02 EOD ST 10% 修正与重导 | ✅ 已闭环（前置完成） | `SecurityLimitPct(main, ST)=0.10` 已落地；`research.db` 已有 `eod-20261216-stfix` recompute=ok，`mkt_security` 主板 ST 186 行 `limit_pct=0.10` | 单测 `g1_stfix_test.go`/`g1_test.go` 通过；库内已应用 |
| W1-03 数据缺口关闭 | ✅ 已关闭（声明） | 报告 `docs/G1_DATA_GAP_CLOSURE.md`：名称历史 3,755 行/2,966 只（深市官方 PIT + 13 只 fallback）✅；退市清单 108 只（`mkt_security.status='delisted'` + `delist_date` 2024-01-16~2026-12-14 + `mkt_security_status` 33,500 行，105 只有 29,500 行 bar）✅；行业历史仅 12-16 一日（221 行）→ 仅前向；120 日资金流无历史（5,217 行仅 12-16）→ 仅前向；北交所 359 只/199,580 行纳入数据层并声明 G2 分交易所报告 | 缺口逐条关闭或标注“仅前向” |
| W1-04 统计与留痕口径收口 | ✅ 完成 | ✅ 快速退出留痕：`pkg/loop.FastExit` 返回决策、`cmd/web/execution.go` 抽出 `writeDecisionLogs` 共用、`fastExitTick` 写 decision_logs + 证据链（source=fast_exit）+ 审计；`fastExitTick` 成交计入 `auto_runtime.DayTrades/DayAmount`（与主轮/续撮同口径，仅 ai_auto）。✅ Worker 部分成交累计：`pkg/order.Service.SetFillObserver` 在挂单续撮成交落库后回调，`cmd/web.onOrderWorkerFill` → `accumulateAutoTrades`（跨日不污染，人工/风控不计）；`pkg/order/a3_partial_test.go` 新增回调测试、`cmd/web/worker_fill_stats_test.go` 新增统计测试。✅ 口径文档：`docs/STORAGE.md` 写明 `DayStartEquity` 定义、`DayTrades/DayAmount/ConsecutiveLosses` 口径、6R（闸门 10% 封顶 vs 策略无封顶）已知差异与边界 | 测试通过；口径文档更新 |
| W1-05 手动执行与超时对齐 | ✅ 完成 | ✅ `pkg/loop/loop.go`：LLM 硬超时改为覆盖整轮（含重试），避免 attempts×预算 超过 WriteTimeout 150s；✅ `handleRunAuto` 增加 `auto_execute.enabled` 关闭拦截（`code=auto_disabled`）；✅ `config.json` 显式写出 `budget_seconds=90 / retry=1 / circuit_break_fails=5 / circuit_break_min=10`（保持“LLM 配置只来自保存文件、不补默认”的既有测试策略）；✅ 同步执行超时保证：`cmd/web/llm_config.go` 将 `llm.budget_seconds` 上限由 600 收紧至 120 秒（整轮含重试共用，最坏 120s + 落库开销 < WriteTimeout 150s，余量 ≥30s），保留同步 `/api/me/run-auto` 接口 | 测试通过；配置生效 |
| W1-06 配置权威 A | ✅ 完成 | 新增 `pkg/loop/config_override.go`：`applyExplicitAIParams` 在插件 Apply 之后按“与 DefaultConfig 不同即显式覆盖”覆盖白名单（min_candidate_score / time_stop_days / atr_stop_mult / atr_trail_mult / take_profit_r / max_sector_weight / max_sector_count / fast_exit_seconds / risk_per_trade_pct）；未修改字段保持插件基线；现网 `config.json` 的 ai.* 全等于默认值 → 线上行为零变化。新增 `pkg/loop/config_override_test.go`；`cmd/web/admin_page.go` 配置页文案改为“显式覆盖生效”，`p0_04b_copy_test.go` 同步。**改共享文件：pkg/loop/loop.go、cmd/web/admin_page.go** | 测试通过；管理端改 ai.min_candidate_score 即生效 |
| W1-07 LLM 残余收口 | ✅ 完成 | ✅ 阈值/上限配置化（`config.LLMConfig.min_sell_confidence`/`max_extra_exits_per_round`，0 回退 0.5/2；`reviewLimitsFromConfig`）。✅ 拒绝记录落库：`model.ReviewRejection` + `ai_traces` 新列 `prompt_version`/`prompt_hash`/`review_rejects_json`（`migrateV717AITraceMeta` 幂等补列），`mergeStrategyReviewAudit` 返回全部拒绝明细（低置信/自相矛盾/`portfolio_note` 矛盾/未持仓/已被策略卖出/超单轮上限），`preview` 写入 `lastTrace`。✅ `portfolio_note` 一致性校验：`portfolioNoteRejectReason`——note 声称“无卖出/不退出/仅持有”却出 sell → 全拒；note 以“仅含/只有/仅限”排他列举而 sell 代码与名称均未出现 → 拒（现场五粮液样本复现通过）。✅ 提示词版本：`llmagent.PromptVersion="llm-review-v2"`、`PromptHash`（system prompt SHA-256 前 16 位）、`PromptChars` 写入 `ai_traces`。新增 `pkg/loop/review_note_test.go`、`pkg/store/ai_trace_meta_test.go`、`pkg/llmagent` 断言；31 条现场语料回归全过 | 31 条评测集回归 |
| W1-08 交易制度边界 | ✅ 已完成（ST 口径对齐） | 以研究库实测为准：2026-12-16 修正后 ST 涨跌停池均值 涨停 +10.06% / 跌停 −9.93%，主板 ST 失配 0 行（5% 旧口径失配 11 行，见 `reports/g1/st_rule_audit.json`）。`pkg/instrument.LimitPctFor` 移除主板 ST 5% 特例，统一 10%，与 `researchdata.SecurityLimitPct` 一致；`limits_test.go` 与 `pkg/gateway/limits_test.go` 同步（ST 10.00→11.00/9.00、10.30→11.33/9.27、10.10→11.11/9.09；网关「ST 10% 口径」子测）；instrument/gateway/risk/loop/forwarddata/researchdata 测试通过。③ shadow 零股截断修正：`pkg/shadow/shadow.go` 卖出请求 ≥ 可卖数量时按可卖全部卖出（允许零股一次性清仓，如 130 股），部分卖出仍整手向下取整，与 `pkg/loop`/`pkg/order` 口径一致；新增 `TestShadowSellOddLotFullClear`。② 零股全清后残余挂单清理：现有 `pkg/order/oddlot_test.go` 已覆盖零股全清后无残留持仓/卖单，本期未再改。未覆盖并登记为已知限制：新股前 5 日无涨跌幅（缺上市日参数）、退市整理期、ETF/LOF 子类差异（`LimitPctFor` 注释已标明） | 单测通过 |
| W1-09 影子与证据看板修复 | ✅ 完成 | 根因：`shadow_portfolios` 仅有历史 6 组合（缺 swing_v1），旧 `Ensure` 见任一组合即 return，`Run` 查不到当前策略组合即静默 0 交易。修复：`Ensure` 按 strategy_id 逐插件幂等补齐；`Run` 组合缺失时按需 `Create("基准-"+插件名, pluginID, "sh000300", 1000000)` 再执行；新增 `TestEnsureBackfillsMissingStrategyPortfolios` / `TestRunCreatesMissingPortfolioOnDemand`；`pkg/shadow`、`cmd/web`、`pkg/loop` 测试通过。运行态：下次自动轮次自动补建 swing_v1 影子组合并出单 | 影子产生交易 |

## W2 预注册假设族（H1–H9）

| ID | 状态 |
|---|---|
| H1 形态条件收紧（swing_v2） | ✅ 已预注册 `reports/research/registry/H1-2026-001.md`（2026-12-16 21:24，早于任何回测）：V0 基线 / V1 突破确认 / V2 动量确认 / V3 回踩确认 / V4 连续分位形态门 F=0.6·pos20+0.4·volRank250≥0.80（主假设）；主判定 OOS ΔExcess≥+2.0pp、MDD 恶化≤3pp、换手≤30x；含证伪条件与多重检验族。✅ 实现：`strategy.ExperimentConfig.SwingV2Variant`（0–4，零值=原逻辑）、`Metrics.VolRank250`（`volumeRank250` 仅用截至当日 250 日量比分位，预热 25 根、样本<20 返回 0）、`kindEligible` KindSwing 分支实现 V1–V4、内置插件 `swing_v2`（参数同 swing_v1 仅默认 V4，不进自动路由）；新增 `pkg/strategy/h1_swing_v2_test.go`；strategy/backtest/research/loop/shadow/web 测试全过。🟡 核心池 dev 探索预演（`cmd/research -stage h1-dev-explore`，仅 dev、未开 OOS/lockbox）：V0 -1.45%/MDD 15.92%/换手 35.9x；V1 同 V0（rangeOK 非约束）；V2 -0.14%/15.98%/35.7x；V3 -0.19%/14.77%/36.9x；V4 +5.76%/7.80%/21.6x/91 笔（降回撤降换手但超额 HS300 仍 -8.98pp）。⛔ 全市场 PIT 池 OOS 一次性判定（commit b80ba5b；数据 codes=5193 bars=3,237,102 指纹 55bf3df4…）：dev V0 -8.07% vs V4 +9.54%（MDD 13.53%→9.69%）；OOS V0 +8.32%/超额HS300年化 -19.07pp/MDD 9.94% vs V4 +16.45%/-10.55pp/MDD 11.54%/Sharpe 1.15/换手 18.0x。Δ年化超额 +8.51pp、Δ收益 +8.14pp、MDD +1.59pp、成本敏感性方向不变均达标；但统计不显著（NW t=0.73，bootstrap 76.6%）、F 邻域 F0.88 反转（-4.07%）、去最大贡献股/去最优月后超额≤0 → 按预注册证伪归档为负结果，保留 swing_v1，**lockbox 未打开**；报告 reports/p2/H1-2026-001_REPORT.{md,json} |
| H2 情绪周期状态机 | ⬜ 未预注册 |
| H3 主线板块/龙头因子 | ⬜ 未预注册 |
| H4 资金流因子 | ⬜ 未预注册 |
| H5 市场级主动降仓 | ⬜ 未预注册 |
| H6 入场时点/竞价 | ⬜ 未预注册（依赖前向竞价数据） |
| H7 仓位管理/加仓 | ⬜ 未预注册 |
| H8 退出规则第二轮 | ⬜ 未预注册 |
| H9 swing_v2 组合与 G2 | ⬜ 未开始 |