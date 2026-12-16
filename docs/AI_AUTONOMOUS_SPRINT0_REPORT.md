# AI 自主决策 Sprint 0 第一波报告（P0：可信基线）

> **后续进展**：Wave 2 已完成，G0 终审见 [AI_AUTONOMOUS_G0_REPORT.md](AI_AUTONOMOUS_G0_REPORT.md) / [HTML](AI_AUTONOMOUS_G0_REPORT.html)（2026-12-16 12:45）。本文件保留为第一波（72h 首报）历史记录。
>
> **启动**：2026-12-16 10:44（用户「按默认启动」）
> **报告时间**：2026-12-16 11:40（北京时间）
> **范围**：按 [AI_AUTONOMOUS_UPGRADE_PLAN.md](AI_AUTONOMOUS_UPGRADE_PLAN.md) 的 P0（W1–W2）启动，先交付原计划 **72 小时首报**：回测时钟/参数覆盖修复、当前基线、LLM 护栏、数据规格、规则语义审计、备份与全量验证。
> **状态**：**第一波完成；G0 尚未正式关闭**（剩余 P0-04a 项与 P0-04b 产品决策见 §5）。本波未构建/重启服务、未改 `config.json` 与生产数据库、未 git commit。

---

## 0. 一页结论

1. **回测可信了**：修掉“回测用真实系统时间算持有天数”的坏时钟（旧结果 −17.80% 无效）与“CLI 参数被插件覆盖失效”；当前默认 `swing_v1` 在唯一 15 只蓝筹/480 日样本上：
   - **主基线（当前工作区，含 P0-04a 语义修复）**：**+10.30%** vs 等权基准 **+14.52%**（超额 **−4.22pp**），最大回撤 **7.87%**（基准 14.93%），Sharpe **0.55**，522 笔/306 平仓，换手 69.19x，成本粗估 **7.29%**；
   - **参考锚点（固定 HEAD gate，P0 前）**：+9.72% vs +14.52%（超额 −4.80pp），MDD 8.06%，Sharpe 0.51；
   - **结论未变**：仍跑输等权基准、无统计意义上的 Alpha；且 **“动能衰竭”退出是新暴露的最大亏损源（58 笔、−164,846 元、胜率 6.9%）**，应作为 P2-02 退出/换手重审的第一对象。
2. **LLM 矛盾输出已被拦**：现场 `ai_traces.id=375` 五粮液“`action=sell`、`confidence=0`、thesis 写‘暂不提前退出’”样本在回放中 **1/1 被拒**；30 条正常提前退出 **30/30 放行**，58 条 buy、31 条 hold 无误判；阈值 `minLLMSellConfidence=0.5`（正常 sell 下界 0.56）。16 个新测试 + 120 条现场语料。
3. **审计与数据规格落地**：114KB 只读审计（配置权威/授权只读/下限豁免/withQuote/退出语义/state/涨跌停/零股等，含 P0-04a/b/c 清单）；74KB `DATA_SPEC.md` 给出 **3 年全 A 股 raw 日线（搜狐 5.9 年可回补）+ 复权/公司行为/情绪重建 + 前向采集** 的 G1 路径与 8 项默认决策。
4. **本波额外修复**：`afterEquity` 用执行前账户、持仓下限误拦“动能衰竭”、HTTP 60s 写超时、预开盘 15→60 分钟、**涨跌停价按板块/ST/可转债归一化（创业板 +12% 可买、−10% 可卖；ST −5% 不可卖）**、**130 股零股可一次清仓**。
5. **验证**：`go build ./...` 通过；`go test ./... -count=1 -timeout 240s -p 1` **35 个包 ok、0 FAIL**（11:35，日志 `reports/sprint0/g0_full_test.log`）；`config.json` 哈希未变；`docs/V5.1.0_*` 未改；备份与回滚点在 `reports/sprint0/backup/`。
6. **部署状态（重要）**：Sprint 0 代码只进入**工作区**。当前运行服务由**并行会话**于 11:07:54 重新构建、11:07:55 重启（PID 30852，binary SHA `dffd2d…`，随后 11:27:50 提交 `8f348d7` 风险模式）；**不是本波的正式部署**，当前运行二进制是否含全部 P0 修复未逐一验证，切勿当作 G0 上线。

---

## 1. 交付物与证据（本波）

| 任务 | 交付 | 位置 / 验证 |
|---|---|---|
| P0-01/02/03 回测时钟/参数/基线 | `EffectiveStrategy` + `AnalyzeAt(..., clock)`；`StrategyOverrides`；`cmd/backtest` 重写（版本化/防覆盖）；年度/退出归因/成本/时间止损审计；两份基线报告 | [baseline](backtests/2026-12-16_swing_v1_baseline.md)、[reference](backtests/2026-12-16_swing_v1_gate_head_reference.md)、[README](backtests/README.md)、`reports/sprint0/backtest/SUMMARY.md`；测试 `pkg/backtest` 9 项 + `cmd/backtest` 8 项全过；回退时钟实测旧逻辑失败（“持有958日”/2 日退出） |
| P0-05 LLM 护栏 | `pkg/loop/review_guard.go`（sell 矛盾/低置信拒绝、buy 矛盾转 hold、hold 矛盾仅日志）；接入 `mergeStrategyReview` | `reports/sprint0/llm/SUMMARY.md`、`confidence_stats.txt`、`recovered_decisions.json`；`go test ./pkg/loop ./pkg/llmagent` 通过；16 新测试 + 120 条语料 |
| P0-05b 预开盘限频 | 非交易时段盘前分析最小间隔 60 分钟（交易时段不变） | `cmd/web/v3_handlers.go`、`cmd/web/preopen_schedule_test.go` |
| P0-04 规则语义审计 | 114KB 只读审计 + 探针；配置权威/授权只读/下限/withQuote/退出/state/涨跌停/零股等；P0-04a/b/c 清单 | `reports/sprint0/P0-04_semantics_audit.md`、`reports/sprint0/semantics/` |
| P0-04a Lead 修复 | ① `afterEquity` 改用成交后账户 + 核心池/持仓全量行情；② 下限豁免补“动能”；③ `WriteTimeout` 150s；④ 预开盘 60min | `cmd/web/execution.go`、`cmd/web/v3_handlers.go`、`cmd/web/main.go`、`pkg/risk/gate.go`；`execution_equity_test.go`、`gate_test.go`、`preopen_schedule_test.go` |
| P0-04a-2 追加修复 | ⑤ 涨跌停价按主板/创业板/科创板/北交所/可转债/ETF/主板 ST 归一化（Gateway 统一层）；⑥ 零股全清不截断、部分卖仍整手、订单校验放行零股一次性清仓 | `pkg/instrument/rules.go`、`pkg/gateway/limits.go`、`pkg/gateway/cache.go`、`pkg/gateway/policy.go`、`pkg/loop/loop.go`、`pkg/order/service.go`；`reports/sprint0/p0-04a2/SUMMARY.md` + 4 个测试文件 |
| P0-06 数据规格 | `DATA_SPEC.md`：现状/源实测/25 表 DDL/PIT/质量门/回补/采购决策树/默认 D1–D8 | [DATA_SPEC.md](DATA_SPEC.md)；`reports/sprint0/data/`（inventory、source_capability、probes、target_schema_draft.sql、db_checks） |
| P0-07 备份/验证 | 备份 config/DB 快照、manifest、回滚点；全量 build/test；本报告 | `reports/sprint0/backup/`（10:46，config SHA `1d074a8c…`、DB `49583131…`、binary `0ba2ff1d…`）；`g0_full_test.log` |

---

## 2. 基线结果（最关键）

数据：`cache/backtest_dataset.json`（SHA-256 `6b7888cf…`），15 只蓝筹 + `sh000300`，600 根（2024-06-24..2026-12-10），预热 120，回测 480 日（2024-12-18..2026-12-10）；收盘信号、次日开盘成交；含佣金/印花税/过户费/5bp 滑点/1% 参与率；等权 15 只基准。

| 指标 | 主基线（P0-04a 后，当前规则） | 参考锚点（P0 前 HEAD gate） | 旧 v5.1（旧参数，文档） | 坏时钟旧代码（无效） |
|---|---:|---:|---:|---:|
| 区间收益 | **+10.30%** | +9.72% | +15.33% | −17.80% |
| 等权基准 | +14.52% | +14.52% | +14.52% | +14.52% |
| 超额 | **−4.22pp** | −4.80pp | +0.81pp | −32.32pp |
| 最大回撤 | **7.87%** | 8.06% | 11.12% | 20.54% |
| Sharpe | **0.55** | 0.51 | 0.73 | −1.02 |
| 交易/平仓 | 522 / 306 | 499 / 299 | 137 / 73 | 1059 / 561 |
| 胜率 / 盈亏比 | 55.2% / 1.18 | 61.9% / 1.18 | 46.6% / 1.33 | 50.8% / 0.79 |
| 平均持有 | 11.7 日 | 12.6 日 | 41.6 日 | 4.9 日 |
| 换手 | 69.19x | 64.43x | 19.44x | 167.1x |
| 时间止损 | 71 笔（10~34 日，0 违规） | 101 笔（10~34 日） | — | 466 笔（434 笔 <10 日） |

**主基线 vs 参考锚点差异原因**：P0-04a 修复了“持仓≤下限时动能衰竭整仓退出被误拦”；首处分歧 2024-12-24，之后路径级联（动能衰竭退出 3 笔 → 58 笔）；**不是参数调优，是门禁语义修正**。

**关键观察（直接指向下一阶段）**：

- 退出归因（主基线）：分批止盈①+②+③ 合计 **+450,604 元**；**动能衰竭 58 笔、胜率 6.9%、合计 −164,846 元**；策略止损 36 笔 −145,155 元；趋势破位 31 笔 −67,500 元；时间止损 71 笔 +18,013 元。**“动能衰竭”在样本内是明显负贡献，应先做单因素消融/重审，而不是继续加参数。**
- 成本粗估：约 **72,864 元（初始资金 7.29%）**；加回估算成本后区间收益约 +17.59%，即**成本吃掉了全部超额并转负**；换手 69x 是 P2-02 的首要治理对象。
- 年度：2024 尾段 +0.98% vs +0.27%；2025 **+4.48% vs +18.12%**；2026 **+4.55% vs −3.31%**——仍是“低波动、抗跌、牛市跑输”的防御画像，不是全能型优秀操作手。
- 参考锚点与评估报告临时副本（`reports/rule_evaluation/clockfix`）的 RoundTrips 逐笔一致；旧参数无法仅靠 CLI 复现 +15.33%（旧退出引擎不同），已如实写入报告。
- 报告已记录：数据/代码快照（22 文件、diff SHA `acc07d36…`）、生效参数 SHA `19c3dd…`、逐年/归因/成本/限制；可复现命令；复跑逐位一致（除时间戳/label）。

---

## 3. LLM 护栏与新增修复摘要

### 3.1 LLM 复核护栏（P0-05）

- 现场事故：`ai_traces.id=375`（09:47:38）五粮液 `action=sell, confidence=0.0`, thesis 写“不列入本轮决策……暂不提前退出”，`portfolio_note` 又称仅含新泉股份；系统仍成交（`decision_logs.id=536`、`trades.id=42`）。
- 规则（`pkg/loop/review_guard.go` + `mergeStrategyReview`）：
  - sell：`confidence<=0`、`<0.5`、NaN/Inf → 拒绝；文字含“不提前退出/不列入本轮决策/维持持有/继续持有（且无退出意图）”等 → 拒绝；被拒 sell 不进入输出、不改变量化草案。
  - buy：文字明确“不建议买入/否决/回避/放弃（非否定、非‘回避追高’）” → 转 hold 否决买入。
  - hold：文字明确“建议卖出/清仓/应退出” → 仅日志告警，保持否决买入、不新增卖出。
  - 硬止损不可被 hold 否决、策略卖单不可被 LLM 覆盖、LLM 不能卖未持仓/新增买入等既有语义保持不变。
- 证据：31 条 sell 中除事故 0.0 外 30 条正常 sell 全部在 0.56–0.78（中位 0.68），阈值 0.5 保留 0.06 余量；离线回放正常 sell 30/30 放行、事故 1/1 拦截；buy 58、hold 31 无误判；195 条 AI 复核日志仅事故 id=536 命中。
- 未完成（P0-05b 后续）：`portfolio_note` 一致性校验、拒绝原因持久化（目前仅日志）、阈值配置化、预开盘“数据/资讯变化触发”与跨重启节流。

### 3.2 其他修复

- **afterEquity**：成交后用 `l.AccountCopy()` + “核心池 + 全部持仓”行情算 `afterEquity`，修复 DayPnl/ConsecutiveLosses/冷却失真；`quoteUniverse` 单测。
- **持仓下限**：`gate.go` 豁免词补“动能”，并补 `TestMomentumExhaustionFullExitAllowedBelowMinPositions`；**LLM 退出是否一律豁免/单轮降仓上限仍待 P0-04b 决策**（现场 7→2 仍可发生）。
- **涨跌停价**：Gateway 统一按品种/板块/ST/CB 首日重算；GEM +12% 可买、−10% 可卖、ST −5% 不可卖；可转债首日脏数据容差适配；新股首日/退市整理/ETF 子类未覆盖（P1）。
- **零股清仓**：`sellOrderShares`：130 全清→130、请求 120→100、买入仍整手；`order` 仅放行“零股一次性清仓”，非整手部分卖拒绝；真实 SQLite 撮合测试通过。
- **预开盘限频**：非交易时段盘前分析最小 60 分钟（原 15min；12-15 生成 88 份计划、12-16 截至 09:23 37 份），交易轮次不变；首轮立即执行；测试通过。后续仍可做“变化触发/去重/持久化节流”。

---

## 4. 数据规格与审计结论（要点）

### 4.1 数据（P0-06，详见 [DATA_SPEC.md](DATA_SPEC.md)）

- 现状：`daily_bars` 仅 15 只×260 日（腾讯前复权，amount 全 0、adj 全 1、量=手、含 12-16 盘中 bar）；`market_snapshots` 仅 5 个 EOD 日（新浪兜底、industry 空）；`market_daily_stats` 5 行且 12-10/14 为盘中脏值；资金流/概念/龙头仅实时内存；新闻 15 篇；深析仅 5 条。
- 源实测：**搜狐 5.9 年 raw 日线可取**（sh600519 1,442 行，2021-01-04..2026-12-15，2.7s/145KB，不复权）；腾讯前复权单次约 641 根（2.6 年）；东财个股资金流 120 日可取；腾讯分钟仅当日、无竞价；东财 kline 本次连接被重置（未验证）。
- G1 推荐路径：**3 年全 A raw 日线（搜狐）+ 公司行为自建复权因子 + 9 条指数 + 重建 EOD 情绪/涨停池**；资金流 120d 可回补；富字段/概念/新闻/公告/分钟/竞价前向采集；独立 `data/research.db` + 不可变 `dataset_snapshot`，不写生产库。3 年约 420 万行、1–3 小时回补（规划级）。
- 默认决策（D1–D8）：**暂不采购**；G1 用 **3 年**；全 A 含北交所、不含 ETF/LOF/CB；**T0 今天起前向采集**；研究库 `data/research.db`；历史行业接受“当前分类回溯”并声明；新闻/公告仅前向；退市/ST 缺失时声明幸存者偏差。**如不反对，P1-01 按此启动。**
- 主要缺口/风险：历史退市/ST、概念历史、分钟/竞价历史、3–5 年资金流/PE-PB、新闻公告历史需采购或仅前向；采购报价待询。

### 4.2 规则语义审计（P0-04，详见 `reports/sprint0/P0-04_semantics_audit.md`）

- 配置：`swing_v1.Apply` 覆盖 25 项，9 项 `ai.*` 对策略无效；`risk_per_trade_pct/max_sector_weight/atr_stop_mult` 只作用于闸门 → 策略/闸门双口径；风险模式 `MinScore/TimeStop` 仍被插件覆盖。
- 授权 `stop_loss_pct/take_profit_pct` 仍**完全只读**（风险模式 WIP 将其 cap 5%/15% 且 UI 称“已生效”，实际无消费方）；建议先按 P0-04a 改文案/标只读。
- 数据口径：Tencent 主源含当日未完成 bar（旧“窗口错位”在备用源才成立）；入场 `withQuote`、退出/`portfolioHeat` 用原始 bars，备源会覆盖昨日 bar；DB 盘中同步已写入 12-16 未完成 bar。
- 状态：`auto_runs.market_state` 从未写入；日志/证据 `state` 用核心池、策略用 `plan.Regime`（10:44 实测日志 `neutral` 而记录 `bear`）。
- 退出/成交：时间止损=自然日；R 随 ATR 漂移；<200 股不分段；`take_stage` 仅全成推进；市价部分成交余单不续撮（潜在）；零股截断（已修）；涨跌停 ±10%（已修）；T+1 正确（`boughtToday` 时区待统一）。
- 明确误报/修正：主源 `withQuote` 窗口错位不成立（备源成立）；`auto_runs.market_state` 是未写入而非写错；afterEquity/60s/动能/预开盘已修；风险档“全无效”部分过时。

---

## 5. G0 尚未关闭的项（下一步）

### 5.1 P0-04a 剩余（预计 3–4 人日；建议下一波）

| 项 | 内容 | 文件 | 估 |
|---|---|---|---:|
| A1 | `state/Regime` 统一 + 写 `auto_runs.market_state`；证据/日志口径一致 | `loop.go`、`provider.go`、`controller.go`、`store`、`v3_handlers.go` | 1 |
| A3 | 部分成交：`take_stage` 推进、市价余单续撮/撤余量、不超卖 | `loop.go`、`order`、`store` | 1 |
| A5 | `withQuote` 日期守卫；入场/退出/portfolioHeat 统一 basis（含备源测试） | `strategy.go` + 测试 | 0.5 |
| A6 | 文案/UI：授权止损止盈标“仅记录”；去掉“止损≤5%已生效”；配置页标“生效值/只读”；下限豁免/40%/自然日/<200 股说明 | `page_v3.go`、`mandate.go`、`admin_page.go`、`manager.go`、`strategy.go`、`gate.go` | 0.5 |
| A7 | 用户自接 LLM `llmCfg` 热更新 | `loop.go` | 0.25 |
| A8 | T+1 时区统一 `chinaTZ` | `loop.go`、`gate.go`、`matching.go` | 0.25 |
| A9 | 补回归：afterEquity 直测、`WriteTimeout` 断言、plugin/风险档、授权只读、自然日/R/<200、state 等 | 各包 `*_test.go` | 0.5–1 |

完成后：**冻结代码 → 重跑主/参考基线（确认数值不漂移）→ 全量测试 → 正式 G0 评审**。

### 5.2 P0-04b 需你确认（建议默认值）

| 决策 | 选项 | 建议默认 |
|---|---|---|
| 配置权威 | A：显式管理员覆盖白名单（会改变当前“改了不生效”的配置行为，需影子/回测） / B：承认插件权威，管理端/文档标只读生效值，闸门与策略同源 | **先 B（零行为变化、立即消除误导）；A 作为 P1 目标，影子验证后再切** |
| 授权止损/止盈 | A：标“仅记录、不参与执行” / B：实现为硬兜底（优先级/与 2.8R 冲突需定义） | **A；B 仅在明确需要固定百分比兜底时立项** |
| 时间止损 | 自然日 / 交易日；10 自然日≈6–8 交易日；改交易日会降换手、拉长持有 | **先保持现状并写清；纳入 P2-02 消融回测后决定** |
| R 分母 | 每轮按最新 ATR 漂移 / 入场风险单位冻结（需持仓字段/迁移） | **P2-02 对照回测后决定** |
| <200 股 | 保持不分段并写清 / 小仓首段全卖 / 最小仓位≥200 | **先保持并写清；与 P2-03 仓位管理一起评估** |
| LLM 与持仓下限 | ① LLM 可降仓但单轮最多降 2 只 + 文档标“软目标”；② 严格 5 只地板（7→2 会被拦）；③ 仅授权开关允许降仓 | **建议 ①（保留熊市降仓能力，但限制单轮、披露）；需你选** |
| 6R/风险单位 | 闸门按用户风险档 vs 固定全局保守值 | **P0-04b/P1 统一，先记录口径；不在本波改** |
| 手动执行 | 同步 150s / 异步+轮询；`run-auto` 是否受全局开关约束 | **P1 评估异步化；当前 150s 覆盖 90s 预算** |
| 日笔/冷却 | `DayTrades` 决策/成交口径、fast exit 是否计入、`DayStartEquity` 基准 | **P0-04b 统一定义并测试** |
| 数据 D1–D8 | 见 §4.1 | **按默认启动：不采购、3 年、全 A 含北交所、T0 前向、research.db** |

### 5.3 其它

- P0-05b 后续：预开盘“变化触发/计划去重/跨重启节流”；`portfolio_note` 一致性；拒绝原因落库。
- P1-01 数据管线：按 DATA_SPEC 默认启动（3 年全市场回补 + 公司行为/指数/情绪重建 + T0 前向采集）；需要 0.5–1 个工作日回补与验收。
- **部署**：需你批准后在维护窗口执行 `go test ./...` → 构建 → 备份 → 重启 → 健康/页面/决策冒烟；当前运行二进制为并行会话 11:07 构建，**不是正式 Sprint 0 发布**。

---

## 6. 安全与并行会话说明

- 本波**未修改 `config.json`**（SHA `1d074a8c…` 与 10:46 备份一致）、未写生产 `data/aiguling.db`（只读快照）、未重启服务、未 git commit。
- **并行会话**：11:07:54 构建新二进制（SHA `dffd2d…`）、11:07:55 重启（PID 30852）；11:27:50 提交 `8f348d7 feat(risk): add risk/balanced/stable decision modes and safeguards`（25 文件、+1485/−64）。`cmd/web/main.go`、`v3_handlers.go`、`loop.go`、`gateway/*` 等共享文件同时含并行改动与本波改动；本报告只对上述本波 hunk 负责。工作区仍有并行未提交改动（`docs/RISK_MODES.md`、`pkg/store/order_store.go`、`cmd/riskeval/` 等）。
- 全量测试（11:35，包含并行已提交/当前工作区改动）：**35 ok / 0 FAIL**；`go build ./...` 通过。
- 备份/回滚：`reports/sprint0/backup/`（config、DB 快照、MANIFEST）；`reports/sprint0/backtest/code_snapshot.{json,diff}` 记录主基线对应代码；`g0_full_test.log` 记录全量测试。
- **未验证/边界**：仅 15 只蓝筹、日线、次日开盘、不含快速退出/LLM/授权/盘前；A2/A4 为代码+合成/真实撮合测试，非线上长时间观察；LLM 阈值来自有限现场样本；预开盘 60min 尚未观察完整隔夜；数据源探针仅 5 次单标的；新股/退市整理/ETF 子类、部分成交、历史 ST/退市等仍待 P1。

---

## 7. 证据链接

- 方案 / 评估：[AI_AUTONOMOUS_UPGRADE_PLAN.md](AI_AUTONOMOUS_UPGRADE_PLAN.md) · [AI_AUTONOMOUS_RULES_EVALUATION.md](AI_AUTONOMOUS_RULES_EVALUATION.md)
- 基线：[主基线](backtests/2026-12-16_swing_v1_baseline.md) · [参考锚点](backtests/2026-12-16_swing_v1_gate_head_reference.md) · [README](backtests/README.md)
- 数据：[DATA_SPEC.md](DATA_SPEC.md)
- 审计与内部证据：`reports/sprint0/P0-04_semantics_audit.md`、`reports/sprint0/backtest/SUMMARY.md`、`reports/sprint0/llm/SUMMARY.md`、`reports/sprint0/p0-04a2/SUMMARY.md`、`reports/sprint0/data/`、`reports/sprint0/semantics/`、`reports/sprint0/g0_full_test.log`、`reports/sprint0/backup/`

*Sprint 0 第一波报告 · 2026-12-16 11:40 · Lead*
