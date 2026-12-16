# AI股灵 v7.14.0 用户端「AI 自主」决策规则与流程图

> **分析对象**：当前运行中的 AI股灵 v7.14.0 用户端（玩家端 `http://127.0.0.1:8800`）「AI 自主」模式。
> **运行实例（截至 2026-12-15 22:32 核验）**：进程 PID 16224，2026-12-15 22:05:56 启动；二进制 `bin/web2_v7.14.0.exe` 构建于 22:05:55，SHA-256 `0BA2FF1DB21691976111C7B094D57ABB68D6DD3562EFC959837257DFEA352C9A`。分析期间外部守护因并行优化两次重建重启（21:25:49 构建 `E8CD95CA…`、PID 34032 → 22:02:42 → 22:05:55 构建），**决定买卖/退出的策略核心文件未变**；22:05 新实例已复核启动恢复与 uid=9 盘前调度（22:11:04、22:27:26 两轮各生成 3 条盘前计划）。
> **分析时间**：2026-12-15 21:25–22:34（北京时间）。**证据**：工作区源码、`config.json`、`data/aiguling.db` 只读快照（21:30 与 21:50 两轮）、`logs/web_7.14.0.err.log`（各进程窗口）、进程与 HTTP 探测；文档仅作对照。
> **一句话**：当前用户端 AI 自主 = **确定性短线策略 `swing_v1` 生成买卖草案** → **LLM（若可用）只做复核：可否决买入、可建议提前整仓退出，不能新增买入或改股数** → **用户授权硬边界** → **统一风控闸门** → **统一订单网关市价成交**；另有一条不经过 LLM、每 20 秒运行的快速退出线程，独立执行止损/止盈/时间止损/趋势/动能退出。

配套文件：

- 流程图（4 张，SVG）：[总览](diagrams/ai_auto_overview.svg) · [开仓/买入](diagrams/ai_auto_entry.svg) · [持仓/退出优先级](diagrams/ai_auto_exit.svg) · [授权与调度](diagrams/ai_auto_lifecycle.svg)
- 可直接浏览的完整报告（内嵌图表）：[AI_AUTONOMOUS_DECISION_RULES.html](AI_AUTONOMOUS_DECISION_RULES.html)

---

## 0. 先看结论

### 0.1 六条核心结论

1. **谁在决策**：默认策略插件 `swing_v1`（当前 `config.json` 的 `ai.strategy=swing_v1`，用户端不可改；管理员可改）。它先用确定性规则管理持仓退出，再在全市场候选里评分并计算买入股数；**LLM 是“复核官”，不是主决策者**。
2. **LLM 能做什么**：只对草案做三件事——对草案买入输出 `buy` 批准 / `hold` 否决 / 不输出视为无异议；对已持仓输出 `sell` 建议**提前整仓退出**。**不能新增草案之外的买入、不能改买入股数/止损/目标价、不能否决策略卖单**（`pkg/loop/loop.go:690-745`、`pkg/llmagent/agent.go:174-193`）。LLM 不可用/超时/格式错误时自动降级为纯策略草案（`pkg/loop/loop.go:749-840`）。
3. **什么时候买入**：只在**非空头**市场、仍有持仓名额、候选通过全市场扫描/资格/策略硬过滤、**评分 ≥ 54**、且单票/行业/组合在险/现金/总仓位上限全部算得下股数时买入；买入为**市价单**。空头（bear）**暂停新开仓**，只执行退出（`pkg/strategy/strategy.go:514-520`、`pkg/strategy/strategy.go:549-635`）。
4. **加仓：当前 AI 自主没有加仓规则**。已持仓标的在候选排名阶段就被直接排除（`pkg/strategy/strategy.go:784-797`），LLM 又不允许新增买入；因此“加仓”只作为底层订单/撮合的动作字段存在，用户端 AI 自主不会触发。手工交易此前已下线，用户也不能手工补仓（`pkg/mode/mode.go:1-3`）。
5. **什么时候减仓/清仓/卖出**：自动**减仓**只有两段分批止盈——盈利 ≥1.0R 卖 30%（阶段 1）、≥1.8R 再卖 30%（阶段 2）；**清仓/卖出**来自：跌破动态止损、达到 2.8R 全部止盈、持有 ≥10 日且 <0.5R 时间止损、趋势破位、动能衰竭、LLM 复核提前退出；此外 T+1 当日买入、跌停、无有效行情会阻断卖出（`pkg/strategy/strategy.go:639-749`、`pkg/risk/gate.go:178-216`）。
6. **当前现场**：13 名会员中**仅 uid=9（pengtao）**处于 AI 自主且运行状态 `armed`；其余 12 名会员均为「AI 建议」模式；全体风险档 `balanced`。平台 LLM 关闭，但 uid=9 开启了**用户自接模型**（anthropic / `deepseek-v4.1-flash`，联网检索开），因此现场日志里的 `[LLM]` 复核只属于 uid=9。当前市场判定 **bear**，所以系统只做退出与盘前分析，不新开仓；uid=9 持有 7 只、今日 4 笔买入 + 1 笔快速退出卖出。

### 0.2 动作速查表（按当前生效参数）

> 当前生效参数指：`swing_v1` 插件硬编码值 + `RiskScale=1.0`（balanced）+ `config.json` 中未被插件覆盖的部分。详见 [§9.1](#91-配置与文档不一致清单重要)。所有“现价/成本/ATR/R”口径见 [§5.2](#52-持仓状态计算)。

| 你的问题 | 当前 AI 自主的实际规则 | 代码证据 |
|---|---|---|
| 什么时候**买入（开仓）**？ | 市场为 bear 时**一律不买**；否则候选通过硬过滤、评分 ≥54，按排名依次占用剩余仓位名额（≤10 只），满足行业只数/额度、组合在险 8%、单票 18%、现金 ≥3%、总仓位上限（多头 85% / 震荡 65%）后，生成**市价买入**。 | `pkg/strategy/strategy.go:514-635`、`pkg/strategy/strategy.go:784-833` |
| 什么时候**加仓**？ | **不会自动加仓**。已持仓代码不进入候选池；LLM 不能新增买；手工交易已下线。授权/撮合虽保留 `add` 字段，但当前没有产生它的用户端路径。 | `pkg/strategy/strategy.go:785-797`、`pkg/loop/loop.go:693-745`、`pkg/llmagent/agent.go:180` |
| 什么时候**继续持有**？ | 未触发下面任一退出条件，且 LLM 没有输出 `sell`（提前退出）。持仓每轮只“评估 + 等触发”，不会因浮亏/浮盈自动调整仓位（除分批止盈）。 | `pkg/strategy/strategy.go:686-748` |
| 什么时候**减仓**？ | 仅两段分批止盈：R≥1.0 且阶段<1 → 卖 30%；R≥1.8 且阶段<2 → 再卖 30%。持仓 <200 股时 `partialShares=0`，不拆卖（如 100 股小仓）。 | `pkg/strategy/strategy.go:703-722`、`pkg/strategy/strategy.go:751-765` |
| 什么时候**清仓/卖出**？ | ① 现价≤止损 → 全卖；② R≥2.8 → 全卖；③ 持有≥10 日且 R<0.5 → 全卖；④ 价<MA60 且 MA20<MA60 且 R<0.2 → 全卖；⑤ 持有≥3 日、亏损、价<MA10 且 MA5<MA10 → 全卖；⑥ LLM 复核 `sell` → 整仓卖；⑦ 2.8R 前已减 30%+30% 的剩仓，由移动止损/2.8R 规则保护。 | `pkg/strategy/strategy.go:686-746`、`pkg/loop/loop.go:724-743` |
| 什么时候**止损**？ | 持仓后每轮重算：初始止损=成本−1.6×ATR，风险单位至少为现价×1.5%（不足则止损上移）；之后 0.7R 保本（成本×1.002）、0.9R 启用移动止损、≥1.8R 收紧。现价≤止损即全卖。 | `pkg/strategy/strategy.go:644-693` |
| 什么时候**止盈**？ | R≥1.0 卖 30%；R≥1.8 再卖 30%（并把移动止损收紧到 1.26×ATR）；R≥2.8 全卖。目标价=成本+2.8R，等于第③段理论价。 | `pkg/strategy/strategy.go:658-722` |
| 什么时候**时间止损 / 趋势破位 / 动能衰竭**？ | 时间：持有≥10 自然日且 R<0.5 → 全卖。趋势：现价<MA60 且 MA20<MA60 且 R<0.2 → 全卖。动能：持有≥3 自然日、R<0、现价<MA10 且 MA5<MA10 → 全卖。 | `pkg/strategy/strategy.go:723-746` |
| LLM 可以**否决卖出**吗？ | **不能**。草案卖出是硬约束；LLM 的 `hold` 只否决草案买入，`sell` 只会追加整仓提前退出。 | `pkg/loop/loop.go:690-745`、`pkg/llmagent/agent.go:178-180` |
| **暂停/停止/接管**后还会自动止损吗？ | **不会**。定时决策与 20 秒快速退出都要求运行状态为 `armed`；暂停、停止、人工接管后不再自动下单，已有持仓保留、不自动清仓。人工接管会切回「AI 建议」模式。 | `cmd/web/v3_handlers.go:997-1010`、`cmd/web/v3_handlers.go:1059-1102`、`pkg/autopilot/controller.go:193-195`、`cmd/web/autopilot_handlers.go:79-86` |
| **T+1** 怎么处理？ | 当日买入股数锁定不可卖；卖出数量自动截断为可卖股数，若为 0 则拒单“T+1限制：当日买入不可卖出”。可转债等 T+0 品种除外。 | `pkg/risk/gate.go:182-199`、`pkg/matching/matching.go:254-274` |
| **跌停 / 停牌 / 无行情**？ | 跌停拒卖（闸门与撮合双重校验）、涨停拒买；无有效行情/停牌无报价时拒单或跳过；全源失败仅有历史快照时拒单。 | `pkg/risk/gate.go:140-142,203-205`、`pkg/matching/matching.go:138-144,230-236`、`pkg/order/service.go:867-870` |
| 授权里的**止损% / 止盈%**有用吗？ | **当前不参与任何计算**。它们只被保存、展示在授权弹窗；实际止损止盈由策略 ATR/R 规则决定。 | `pkg/model/autopilot.go:16-17`、`pkg/autopilot/mandate.go:25-26,59-64,119-120`、`cmd/web/page_v3.go:6053-6054` |
| 用户**能否手工买卖**？ | 不能。系统只保留「AI 建议」（逐条预览确认后执行）与「AI 自主」（自动执行）两种模式；手工交易与 `/api/execute` 已下线。 | `pkg/mode/mode.go:1-19` |

### 0.3 当前现场快照（2026-12-15 21:25–22:32）

| 项目 | 现场值 |
|---|---|
| 服务 | v7.14.0；**当前 PID 16224**（22:05:56 启动，二进制 22:05:55 构建，SHA-256 `0BA2FF1D…`，22:32 复核未变）；玩家 `:8800` / 管理 `:8900` 正常；日志 `logs/web_7.14.0.err.log`（22:05:56 起）。此前 21:25:50–22:01 为 21:25:49 构建的 PID 34032；外部守护于 22:02:43、22:05:56 两次重建重启 |
| 市场状态 | **bear**（日志 21:26/21:40 `行情=bear`；策略动作 0；候选建议股数 0）→ 当前**暂停新开仓** |
| AI 自主用户 | 仅 **uid=9（pengtao）**：`mode=auto`，`auto_runtime.status=armed`，`next_run_at=2026-12-15 14:55:33`（收盘后不再交易，改为盘前分析） |
| 其余会员 | 12 名 `advise`（AI 建议）；全部 13 名会员 `risk_level=balanced` |
| 平台 LLM | `config.llm.enabled=false`，无平台 key → 规则引擎；但 `allow_user_override=true` |
| 用户自接 LLM | **仅 uid=9**：`user_llm.enabled=1`，provider `anthropic`，模型 `deepseek-v4.1-flash`，web_search=1，日预算 $999；`llm_daily_spend(user:9, 2026-12-15)=$1.1813`；其他用户无 LLM |
| uid=9 授权 | `max_total_weight=0.80`、`max_single_weight=0.10`、`max_positions=10`、`max_daily_trades=20`、`daily_loss_limit_pct=0.05`、`cooldown_minutes=10`、`interval_minutes=5`、`exclude_st=false`、`resume_on_restart=true`、`version=7` |
| uid=9 持仓 | 7 只：`sh600036` 招商银行 200 股、`sh600900` 长江电力 300 股、`sz000858` 五粮液 100 股（12-09 买入）；`sh603051` 鹿山新材 200 股、`sh603179` 新泉股份 100 股、`sh603662` 柯力传感 100 股、`sh603667` 五洲新春 100 股（12-15 买入，T+1 锁定） |
| uid=9 当日 | 10:01 买 `sh603051` 200@28.50；10:17 买 `sh603179` 100@48.50、`sh603662` 100@61.72、`sh603667` 100@62.29；10:17:16 **快速退出**卖 `sh601318` 100@54.24（动能衰竭，审计“AI快速退出 成交=1”）；`day_trades=4`、`day_amount=22,951`、`day_pnl≈−283`、`consecutive_losses=0` |
| uid=9 授权拒绝样本 | 10:00 轮策略买入 `sz002570`、`sh603883`，10:16 轮 `sz002570` 被授权层以“买入后单票权重将超过授权上限 10%”**直接拒绝（不缩量）**；这些记录出现在 `auto_runs.rejects_json`，而通过授权的成交仍按小仓位执行（`auto_runs.id=16,17`） |
| 调度节奏 | 全局 `auto_execute.interval_minutes=15` 覆盖了用户授权 `interval_minutes=5` → 实际约 **15–16 分钟/轮**（10:00:16→10:16:16→10:32:16…；盘前也按 15 分钟）。快速退出线程每 **20 秒** |
| 盘前计划 | 非交易时段每 ~15 分钟生成一次并落库（`preopen_plans`），**不成交**；21:27 计划在 bear 下由 LLM 提出提前退出 3 只（`sh603667`/`sh603051`/`sh603662`），`executed=0`；当前实例 22:11:04、22:27:26 两轮盘前分析各生成 3 条（等待下一交易日重新决策） |
| 现场异常/降级 | 21:40:55 一轮 LLM 复核调用在 21:42:25 超时（`context deadline exceeded`，约 90 秒预算）→ 自动降级为纯量化草案；bear 下无退出信号 → 21:42 盘前计划 0 条。12-15 全天 `ai_traces` 共 96 次 LLM 调用，18 次降级（18.8%），平均延迟 65.5s，错误含 403/429/JSON 解析失败/90s 超时 |
| 历史运行统计 | `auto_runs` 29 条：24 skipped / 5 success；最近多轮 skipped 的直接原因是 bear 下策略无买卖决策（`decisions_json=null`、`rejects=[]`），**不是**授权拒绝，摘要“无通过授权的决策”是代码统一文案 |

> 说明：10:00–14:50 的成交与 `auto_runs` 由当日更早的进程/构建产生，仅作历史运行样例；21:25:50 起的 PID 34032 与 22:05:56 起的当前 PID 16224 均处于非交易时段，只做盘前分析（不产生新成交）；当前实例已复核启动恢复与 22:11:04、22:27:26 两轮盘前计划生成。详见 [§8](#8-当前运行现场核实)。

---

## 1. 适用范围、版本锚定与证据边界

### 1.1 两种模式，共用一套决策内核

- **AI 建议（advise）**：后台按 `advice.interval_minutes=30` 生成建议，写入建议队列（有效期 30 分钟、单用户最多 20 条待处理）；用户必须逐条**预览 → 确认**后才执行一条决策（`pkg/advice/service.go:30-73,128-181`、`cmd/web/autopilot_handlers.go:120-228`）。
- **AI 自主（auto）**：同一套策略内核 + LLM 复核，但决策不进入建议队列，而是在授权与风控通过后**自动执行**；另有盘中 20 秒快速退出、盘前计划、授权状态机、运行锁与冷却（`cmd/web/v3_handlers.go:811-1598`、`pkg/autopilot/*`）。
- 用户端入口：玩家端「AI 决策」→「AI 自主」页签；`/api/me/mode` 切模式（切入自主需二次确认且已保存授权）、`/api/me/mandate` 读写授权、`/api/me/autopilot` 状态/启停、`/api/me/run-auto` 手动立即执行、`/api/preview` 重新生成（`cmd/web/v3_handlers.go:368-409`、`cmd/web/autopilot_handlers.go:16-113`、`cmd/web/v3_handlers.go:1632-1658`、`cmd/web/main.go:1390-1472`）。

### 1.2 本报告以“运行中版本/源码快照”为准

分析期间工作区源码被另一条并行优化任务持续改写（21:41 之后改动 `cmd/web/v3_handlers.go`、`pkg/engine/manager.go`、`pkg/order/service.go`、`pkg/llm/budget.go`、`pkg/store/*`、`cmd/web/main.go` 等：按需取引擎、`Pin/Unpin/EvictIdle`、共享 LLM 预留账本、订单锁重构、慢查询/观测、`activeScheduleTargets` 等）。外部守护在 22:02:43 与 22:05:56 两次把并行改动编入新二进制并重启进程（当前 PID 16224，22:05:55 构建）。

- **策略内核、退出、授权、风控、LLM 复核、撮合**等决定规则的文件在今日首次构建前已经稳定、此后未再改动：`pkg/strategy/strategy.go`（12-14）、`pkg/loop/loop.go`（12-15 11:03）、`pkg/autopilot/*`（12-15 10:36）、`pkg/risk/*`（12-15 10:37）、`pkg/llmagent/agent.go`（12-14）、`pkg/matching/matching.go`（12-14）。因此本报告的买卖/退出规则对 21:25 与 22:05 两个构建一致。
- 并行优化改动（调度取数、引擎回收、LLM 预算预留、按用户订单锁、慢查询/观测等）未改变本报告所述决策规则语义；当前实例（22:05:55 构建）已复核启动恢复、uid=9 盘前分析（bear 动作 0）与 LLM 复核产出 3 条盘前计划。
- 本报告对 `cmd/web/v3_handlers.go`、`pkg/engine/manager.go`、`pkg/order/service.go`、`cmd/web/main.go` 等被并行改写的文件，引用**当前工作区行号并附函数名**；其余核心规则文件行号与运行构建一致。**若在交付后再次重新编译/重启，调度/预算/观测细节可能再变化，但策略规则仍以本报告 §4–§7 为准；建议复核时核对二进制 SHA-256 与关键规则文件 mtime/内容。**

### 1.3 本报告覆盖与未覆盖

- 覆盖：用户端 **AI 自主**的触发/授权、候选与评分、买入与仓位、持仓退出（含快速退出）、LLM 复核、授权边界、风控与订单执行、当前现场参数与日志样本；对照说明 AI 建议模式差异。
- 未覆盖：管理端运维细节、回测/进化、AI 机会榜独立扫描的完整评分公式、其他非自主策略插件（trend/breakout/reversion/dividend/event/defensive）的逐项规则、历史回测收益；仅在被 `swing_v1` 引用或说明配置路由时提及。
- 本报告不构成投资建议；所有阈值与现场值均来自代码/配置/数据库快照，可能随管理员改配置、用户授权、行情变化而改变。

---

## 2. 总览：一轮 AI 自主决策的全链路

![图1 AI自主决策全链路总览](diagrams/ai_auto_overview.svg)

> 图 1：一轮 AI 自主决策的 8 个步骤，以及“空头停买 / 非交易时段只做盘前 / LLM 失败降级 / 20 秒快速退出”四条分支。每个步骤的细节见后续章节。

一轮自主决策的精确顺序（对应 `Loop.preview`，`pkg/loop/loop.go:428-497`）：

1. **授权与运行守卫**（定时/手动）：`armed` + 交易时段 + 未在冷却 + 未超当日亏损/笔数/金额 + 进程内运行锁与 `auto_runs` 租约（`pkg/autopilot/guard.go:13-42`、`pkg/autopilot/controller.go:252-282`）。非交易时段不进入成交轮，只做盘前分析（`cmd/web/v3_handlers.go:1059-1134`）。
2. **数据准备**：先用核心池+持仓取行情；再加载 `Universe()`（全市场量化扫描前 160 ∩ 交易资格，失败回退管理员核心池 15 只）与全部持仓的 120 日 K 线；补齐候选池行情；取 `sh000300` 指数 120 日 K 线；按实时快照映射行业；重算用户交易资格快照（`pkg/loop/loop.go:436-461`、`pkg/loop/loop.go:503-608`、`cmd/web/ai_opportunity.go:265-296`、`pkg/loop/provider.go:53-83`）。
3. **策略内核先算退出**：对每个持仓计算 ATR、动态止损、R、持有天数、止盈阶段；触发任一退出条件就生成卖出动作（先卖后买）并模拟其释放的现金/名额（`pkg/strategy/strategy.go:472-544`）。
4. **策略内核再算买入**：按 `swing_v1` 硬过滤与评分排序候选；结合剩余名额、行业额度、组合在险、单票/仓位/现金上限逐只算股数，生成买入草案；**空头直接跳过买入**（`pkg/strategy/strategy.go:491-635`）。
5. **LLM 复核（可选）**：若平台 LLM 启用或用户自接模型生效，模型拿到量化草案、市场、持仓、候选池、资讯、最近决策与上一版盘前计划，可用 7 个工具核查新闻/K 线/指标/组合/板块/联网检索；输出 `buy` 批准、`hold` 否决草案买入、`sell` 建议提前整仓退出。模型不能改股数/止损/目标价、不能新增草案外买入；失败时保留策略草案并记录降级（`pkg/loop/loop.go:472-474,749-840`、`pkg/llmagent/agent.go:75-97,168-228,280-339`）。
6. **授权过滤**：`autopilot.FilterDecisions` 在硬风控前按用户授权收紧**买入**（股票池、排除 ST、单笔/日额/日笔、最大持仓、单票/总仓位、最低现金）；卖出默认放行（`pkg/autopilot/guard.go:44-162`）。
7. **统一风控闸门**：`Preview` 内先过一遍 `Gate.Filter`（先卖后买、模拟资金/持仓）；成交前 `Loop.Execute` 再取最新行情过一遍闸门；下单时订单网关内部再做 `validate` + `gate.Check`。任何一层拒绝都记入拒绝列表/日志（`pkg/loop/loop.go:482-496,952-965`、`pkg/risk/gate.go:112-306`、`pkg/order/service.go:374-401`）。
8. **成交与留痕**：统一订单网关 `order.Service.Place` 创建订单，市价单立即按滑点与参与率撮合；部分/未成交余单进委托簿。成交写入账户/持仓/成本批次/成交流水，`executeViaOrders` 记录 `positions.take_stage` 等状态；`executeDecisions` 回写决策流水（executed/blocked）、关联订单与成交、审计；`autoExecuteUserWithSlot` 结束 `auto_runs`、更新运行态与当日统计；证据链（`decision_records`）、影子组合、交易日志分别记录（`pkg/order/service.go:367-473,711-806`、`pkg/loop/loop.go:968-1130`、`cmd/web/execution.go:33-90`、`cmd/web/v3_handlers.go:1278-1454`）。

**执行顺序**：卖出总是在买入之前；`Gate.filter` 会把输入重排为“全部 sell → 其余动作”，并用模拟账户逐条累计已通过的卖出回款、买入占用（`pkg/risk/gate.go:232-306`）；`Loop.Execute` 按通过后的顺序逐条下市价单（`pkg/loop/loop.go:968-1130`）。

**快速退出支路**：每 `ai.fast_exit_seconds`（当前 20 秒）在交易时段对 `armed` 的 AI 自主用户独立运行：只读取持仓行情与持仓 K 线 → 只计算退出（不拉候选、不调 LLM）→ 只保留 `stop/trend/time/take` 类卖出 → 走同样的 `Loop.Execute` 风控+订单链路；与主决策轮按 `positions.take_stage` 去重（`pkg/loop/loop.go:869-922`、`cmd/web/v3_handlers.go:827-849,997-1057`、`pkg/loop/loop.go:999-1011`）。

---

## 3. 触发、授权与调度（状态机）

![图4 AI自主授权状态机与调度节奏](diagrams/ai_auto_lifecycle.svg)

> 图 4：上半部分为授权/运行状态机；下半部分为交易时段与盘前分析的调度节奏。

### 3.1 授权（Mandate）是什么、默认值与现场值

授权在 `POST/PUT /api/me/mandate` 保存，`SaveMandate` 会规范化+校验，版本号 +1；**已启用或运行中修改授权会自动变为 `paused`（原因“授权已更新，请重新确认”）**（`pkg/autopilot/controller.go:76-108`、`pkg/autopilot/mandate.go:36-103`）。

| 授权项 | 默认值 | uid=9 现场值 | 实际作用 |
|---|---|---|---|
| `max_total_weight` | 0.80 | 0.80 | 买入前校验“买入后总持仓市值/权益 ≤ 该值”；与策略的行情总仓位上限（85/65/35%）同时生效，取更严者 |
| `max_single_weight` | 0.20 | **0.10** | 买入后单票市值/权益 ≤ 该值；策略按 18%×风险缩放算股数，授权层对**超过该值的买单直接拒绝（不缩量）**，闸门 25% 为硬上限；当前 uid=9 的 10% 最严 |
| `max_positions` | 8 | 10 | 仅约束**买入**时新开仓后的持仓数；策略固定最多 10 只，授权层再按该值限制，闸门按 `game.max_positions`（当前 10）兜底 |
| `max_order_amount` | 0 | 0 | 0=不额外限制；>0 时单笔买入金额上限 |
| `max_daily_amount` | 0 | 0 | 0=不额外限制；>0 时当日累计成交额上限（当前 0） |
| `max_daily_trades` | 6 | 20 | 当日自动成交笔数上限；`CheckRuntime` 与 `FilterDecisions` 都检查；仅统计主决策轮成交（快速退出卖出不计入当日笔数） |
| `min_cash` | 0 | 0 | 买入后现金不得低于该值 |
| `daily_loss_limit_pct` | 0.03 | 0.05 | 当日亏损达到该比例 → `CheckRuntime` 拒绝下一轮，并自动 `Pause`（原因“当日亏损达到授权上限”） |
| `cooldown_minutes` | 60 | 10 | 连续 3 轮“成交后权益低于当日初始权益” → 设置 `PausedUntil=now+N分钟`；冷却期内主轮与手动执行被 `CheckRuntime` 跳过，但**快速退出线程只看 `armed`，冷却期内仍可执行策略退出**（`pkg/autopilot/guard.go:29-31`、`cmd/web/v3_handlers.go:997-1010`） |
| `interval_minutes` | 30 | 5 | 用户级最小轮次间隔；`FinishRun` 用它计算 `NextRunAt`；但受全局 `auto_execute.interval_minutes=15` 再约束，实际取两者较大值（现场约 15–16 分钟） |
| `universe` | 空 | 空 | 空=规则全候选；非空=仅允许买入该股票池代码（卖出不受限） |
| `exclude_st` | true | false | true 时授权过滤拒绝名称含 ST/退 的买入（候选扫描本身也会排除 ST） |
| `llm_fallback` | rules | rules | 规则：LLM 失败时继续执行策略草案；pause：LLM 失败时自动暂停本轮并置 `paused` |
| `resume_on_restart` | false | true | 仅当重启前状态为 `armed` 时：true→保持 `armed`；false→改为 `paused`。`running` 旧状态一律回退 `paused`；`stopped/paused/disarmed` 原样保留 |
| `stop_loss_pct` | 0.08 | 0.08 | **未参与实际计算**（仅存储/展示） |
| `take_profit_pct` | 0.15 | 0.15 | **未参与实际计算**（仅存储/展示） |

> 校验约束：`max_single_weight ≤ max_total_weight`；`max_positions > 0`；`max_daily_trades > 0`；`daily_loss_limit_pct ∈ (0,1]`；`llm_fallback ∈ {rules,pause}`；`interval_minutes` 被 `Normalize` 最低设为 30，但现场 DB 中是合法值 5（历史保存/直接写入），调度逻辑允许 ≥5 的 `NextRunAt` 间隔。`Validate` 不拒绝 5（`pkg/autopilot/mandate.go:68-70,80-103`）。实盘仍受全局 15 分钟间隔约束。

### 3.2 运行状态机（`auto_runtime.status`）

状态：`disarmed`（无记录/未启用）→（设置授权后仍 disarmed）→ **Arm(confirm=true)** → `armed`；`armed` ↔ `paused`（Pause/Resume）；`armed` → `stopped`（Stop）；任何状态可 `Takeover` → 停止并切回「AI 建议」；旧版本 `running` 仅作兼容回退。`Arm` 必须显式二次确认并校验授权合法（`pkg/autopilot/controller.go:110-195`）。

| 事件 | 结果 | 是否自动恢复/清仓 | 证据 |
|---|---|---|---|
| 点击“启用”（`arm`，confirm=true） | `status=armed`，清空暂停原因与 `PausedUntil` | — | `pkg/autopilot/controller.go:110-133` |
| 暂停（`pause`） | `status=paused`，记录原因；仅停止新单，**不清仓** | 需用户点“恢复” | `pkg/autopilot/controller.go:135-150` |
| 恢复（`resume`） | 仅 `paused` 可恢复为 `armed` | 校验授权仍合法 | `pkg/autopilot/controller.go:152-175` |
| 停止（`stop`） | `status=stopped`；不自动恢复 | 持仓保留，**不会自动清仓** | `pkg/autopilot/controller.go:177-190` |
| 人工接管（`takeover`） | `stopped` + 切回 `advise` 模式并写模式事件 | 后续 AI 只出建议，需用户逐条确认 | `pkg/autopilot/controller.go:192-195`、`cmd/web/autopilot_handlers.go:79-86` |
| 修改授权（已 armed） | `paused`，原因“授权已更新，请重新确认” | 需重新 Arm | `pkg/autopilot/controller.go:99-106` |
| 服务重启（`Recover`） | `armed` 且 `resume_on_restart=true` → 保持 `armed`；否则 `paused`（“服务重启后需人工恢复”）；`paused/stopped/disarmed` 不变；`running`→`paused` | 现场 uid=9 为 armed+resume=1 → 21:25 重启后仍 armed | `pkg/autopilot/controller.go:197-233`、日志 21:25:50 |
| 当日亏损达授权上限 | 下一轮 `CheckRuntime` 拒绝并调用 `Pause` | 需用户恢复 | `pkg/autopilot/guard.go:38-40`、`cmd/web/v3_handlers.go:1348-1355` |
| 连续 3 轮成交后权益低于当日起点权益 | 设置 `PausedUntil = now + cooldown_minutes`，暂停原因“…冷却N分钟”；冷却结束自动恢复（状态仍 armed） | 主轮/手动轮跳过；快速退出线程不检查 `PausedUntil`，仍会执行策略退出 | `cmd/web/v3_handlers.go:1421-1449`、`cmd/web/v3_handlers.go:997-1010` |
| 切换模式到 auto | 要求二次确认且已有授权；未启用也能进入页面看状态，但自动下单仍要求 armed | — | `cmd/web/v3_handlers.go:368-409`、`pkg/mode/mode.go:1-19` |
| 账号禁用/删除、管理员重置 | `stopUserAutomation` → `autopilot.Stop`，清理缓存与循环 | 不会自动交易 | `cmd/web/execution.go:107-130` |

> **关键提示**：暂停/停止/接管后，自动定时决策与 20 秒快速退出都不再运行；已有持仓保留，**不会自动止损/清仓**。若希望保留 AI 自动管理（含自动止损），应保持 `armed`（或冷却结束），而不是“暂停”。人工接管后切回 AI 建议，用户可通过采纳建议卖出/买入（建议模式不自动成交）。

### 3.3 调度节奏与交易时段守卫

交易时段统一按北京时间：**交易日 + 连续竞价 9:30–11:30、13:00–15:00**；交易日以库内真实交易日历（指数日线生成）为准，无记录回退周一至周五（`cmd/web/v3_handlers.go:1456-1485`）。所有真实成交入口都校验 `tradingOpen()`（`cmd/web/execution.go:33-44`、`pkg/order/service.go` 守卫与挂单撮合仅开市处理）。

| 任务 | 周期/触发 | 行为 | 证据 |
|---|---|---|---|
| AI 自主主循环 `autoExecuteLoop` | 启动立即跑一次，之后**每 1 分钟** tick | 非交易时段 → `preopenTick`；交易时段 → `autoTick` | `cmd/web/v3_handlers.go:811-823,1059-1102` |
| `autoTick`（交易时段） | 每 1 分钟检查 | 仅对 `mode=auto` + 账号 active + `armed` 且 `NextRunAt` 已到（或无）且距 `lastAuto` ≥ 全局 `interval_minutes=15` 的用户启动一轮；重型分析并发槽位限制（`tryAcquireHeavyPlanSlot`） | `cmd/web/v3_handlers.go:1059-1102` |
| `preopenTick`（非交易时段） | 每 1 分钟检查，按全局 `interval_minutes=15` 节流 | 对 `auto+armed` 用户生成/保存盘前计划（不成交）；上一版计划 ≤96 小时作为下一轮 LLM 上下文（`priorPlan`） | `cmd/web/v3_handlers.go:1106-1214` |
| 快速退出 `autoFastExitLoop` | 每 `ai.fast_exit_seconds` 秒（当前 20，钳制 20–300；≤0 回退 45）；启动即跑一次；**间隔仅在启动时读取一次，热改需重启进程生效** | 仅交易时段；要求全局 `auto_execute.enabled=true`、`auto+armed`；不调 LLM，仅策略退出；每用户互斥（`fastExit[uid]`） | `cmd/web/v3_handlers.go:827-849,997-1057` |
| 手动“立即执行” | `POST /api/me/run-auto` | 每用户 **30 秒**限流；要求交易时段、`mode=auto`、`runtime=armed`；立即走一轮“决策→执行”；**不检查全局 `auto_execute.enabled`**（代码路径如此，属边界注意项） | `cmd/web/v3_handlers.go:1632-1658` |
| 手动“重新生成” | `POST /api/preview` | 每用户 **15 秒**限流；auto 模式非交易时段会把结果存为盘前计划；不直接成交（成交需 `/api/me/run-auto` 或定时轮） | `cmd/web/main.go:1390-1472`、`cmd/web/page_v3.go:6113-6141` |
| 授权里的 `interval_minutes` | `FinishRun` 写 `NextRunAt = now + interval`（缺省 30；<5 按 30? 实际 Normalize 置 30） | 与全局 `lastAuto` 间隔**共同**约束；现场授权 5、全局 15 → 实际约 15–16 分钟 | `pkg/autopilot/controller.go:308-317`、`cmd/web/v3_handlers.go:1059-1102` |
| 订单撮合 Worker | 每 **2 秒** | 仅开市处理挂单（限价/条件单/部分成交余单）；收盘后 15:00 起把当日未成交挂单置过期 | `pkg/order/service.go:541-602,697-709` |
| AI 建议循环（advise 用户） | 每 1 分钟检查，按 `advice.interval_minutes=30` 节流 | 盘中生成当日建议；盘前按 `preopen_enabled=true` 生成；仅入建议队列，不成交 | `cmd/web/v3_handlers.go:852-995` |
| 其他后台任务 | 15:30 数据同步、15:05 榜单结算、每 10 分钟证据链评估、自动备份等 | 非本报告重点 | `cmd/web/main.go:324-356` |

**运行锁**：`BeginRun` 先查进程内 `running[uid]`，再写 `auto_runs` 租约（状态 `running`，`lease_owner=hostname:pid`，2 分钟过期，30 秒心跳续期），防止定时与手动并发；`FinishRun` 释放锁并更新 `LastRunAt/NextRunAt`（`pkg/autopilot/controller.go:39-53,251-319`、`pkg/store/autopilot_store.go:128-180`）。

**现场调度实况**：uid=9 的 `auto_runs` 在交易时段呈约 15–16 分钟一轮：10:00:16、10:16:16、10:32:16、10:47:16、11:03:16、11:19:16、13:00:29、13:16:29、13:31:29、13:47:29、14:03:29、14:19:29、14:34:29、14:49:29；盘前计划在 19:53、20:08、20:23、20:38、20:53、21:09、21:25、21:27 等时点生成。可见**全局 15 分钟间隔**而非授权里的 5 分钟在控制实际频率（`cmd/web/v3_handlers.go:1059-1102`、DB `auto_runs`/`preopen_plans`）。

---

## 4. 开仓/买入规则：选股、评分、仓位

![图2 AI自主开仓（买入）规则与筛选漏斗](diagrams/ai_auto_entry.svg)

> 图 2：从全市场快照到一笔买入的完整筛子与仓位计算。左侧是候选漏斗，右侧是买入闸门与仓位公式。

### 4.1 数据与候选池

- **候选来源（动态机会池）**：`dynamicOpportunityUniverse` 对全市场快照做量化扫描，取前 `160` 只（`DefaultCandidates=160`），**全局缓存 60 秒**；扫描失败返回空，`provider.Universe()` 自动回退管理员核心池（当前 `config.pool` 15 只）。随后 `provider.Universe()` 按当前用户的交易资格过滤（`cmd/web/ai_opportunity.go:265-296`、`pkg/loop/provider.go:53-83`、`pkg/opportunity/scanner.go:21,90-224`）。
- **全市场扫描硬过滤**：ST、新股、停牌、涨停、跌停、成交额 < 5,000 万、流通市值 < 5 亿的标的直接剔除；按综合分排序，按核心/成长/观察池配额取 `40% / 33% / 其余`（160 → 64/53/43），不足时补足（`pkg/opportunity/scanner.go:90-224,226-250`）。扫描本身不接收用户资格（`scope=nil`），资格过滤在随后 `Universe()` 完成。
- **指数与行情**：指数 `config.market.index_code=sh000300` 取 120 日 K 线用于市场状态；候选与持仓取 120 日 K 线；持仓强制加入取数范围（即便不在候选池）；候选补齐实时行情；行业优先取全市场快照的行业字段，缺失时回退内置/板块映射（`pkg/loop/loop.go:503-558`、`cmd/web/main.go:299-318`）。
- **资格**：`Universe()` 仅返回有资格交易的标的；已持仓但资格失效的标的不在候选之列，卖出则走“仅可卖出”白名单（`pkg/loop/provider.go:53-83`、`pkg/eligibility/scope.go:81-110`、`pkg/eligibility/service.go` Resolve 写 `SellOnly`）。
- **AI 建议与 AI 自主共用**上述候选、策略与 LLM 复核流程（`preview` → `Preview`/`PreviewPlan`）。

### 4.2 市场状态（Regime）与它对买入的影响

`regime.Detect(indexBars, breadth)` 是唯一判定入口；`breadth` = 样本行情中上涨家数占比（`pkg/regime/regime.go:73-150`、`pkg/strategy/strategy.go:1052-1067`）。日线不足 20 根 → 中性、置信度 0.2。否则按 4 个同权因子各 ±25 分：

| 因子 | 判定 | 分数 |
|---|---|---|
| ① 指数相对 MA20 | 指数收盘 > MA20 / 跌破 | +25 / −25 |
| ② 均线排列 | MA20 > MA60×1.01 / MA20 < MA60×0.99 | +25 / −25 |
| ③ 指数 20 日动量 | (现价−20日前)/20日前 > +3% / < −3% | +25 / −25 |
| ④ 市场宽度 | 上涨家数占比 ≥0.6 / ≤0.4 | +25 / −25 |

总分 `score`：`≥35` → **多头 bull**；`≤−35` → **空头 bear**；其余 → **震荡 neutral**。置信度 = `min(1, 0.4 + |score|/100)`（`pkg/regime/regime.go:134-145`）。

| 状态 | 总仓位上限（只约束新买入） | 单笔风险因子 | 对买入的行为 | 对退出的行为 |
|---|---|---|---|---|
| 多头 bull | 85% | ×1.2 | 可买 | 正常退出 |
| 震荡 neutral | 65% | ×1.0 | 可买 | 正常退出 |
| 空头 bear | 35% | ×0.5（实际不买） | **跳过全部买入**，提示“空头状态：暂停新开仓，只执行持仓退出” | 正常退出（含止损/止盈/时间/趋势/动能/LLM 提前退出） |

> 重要口径：这里的“总仓位上限”只是**买入模拟时的约束**；策略不会因为实际仓位超过上限而强制卖出。空头 35% 上限只用于阻止新买入；当前现场 uid=9 持仓约 48.6% 高于 35%，策略并未强制减仓，而是 LLM 复核基于“bear + 超上限”建议提前退出（见 §8）。`pkg/strategy/strategy.go:461,614-616`。
>
> 当前 `config.ai.strategy=swing_v1`（显式配置），因此始终使用 `swing_v1`；`auto` 路由/影子推荐仅在管理员改为 `auto` 时生效（`pkg/strategy/strategy.go:407-423`、`pkg/loop/loop.go:560-565`、`pkg/shadow/shadow.go:378-421`）。

### 4.3 候选硬过滤（`swing_v1` 生效版）

`rankCandidates` 对每只候选依次检查（`pkg/strategy/strategy.go:784-833`、`pkg/strategy/strategy.go:870-885`）：

1. **非持仓**：`held[code]` 直接跳过——已持仓标的不进入候选（`pkg/strategy/strategy.go:785-797`）。
2. **行情/数据**：`Price > 0`，K 线 `≥60` 根，`MA20>0`、`MA60>0`。
3. **价格与波动**：`Price ≥ 2` 元；ATR% = ATR14/现价 ∈ `[0.8%, 13.2%]`（`0.008 ≤ ATRPct ≤ MaxATRPct×1.1 = 0.12×1.1`）。
4. **流动性**：当日成交额 `Amount > 0` 时必须 `≥ 8,000 万`。
5. **不追涨停**：`Price < 涨停价 − 0.001`。
6. **swing 趋势前提与四选一形态**（`kindEligible(KindSwing)`）：
   - 前提：`MA20 > MA60×0.95` 且 `Slope20 > −0.01`（20 日均线 5 日斜率，按百分比）；同时 `RSI14 ≤ 84`、`Ret20 ≤ 55%`、`Price ≤ MA10 + 2.2×ATR`（不追高）；`ATRPct ∈ [0.8%, 13.2%]`。
   - 四选一（满足其一）：
     - **动量**：`VolRatio(5/20) ≥ 0.9` 且 `Ret5 > −4%` 且 `Price > MA20×0.95`；
     - **回踩**：`Price ≥ MA20×0.95` 且 `Price ≤ MA10 + 1.5×ATR` 且 `RSI ∈ [28,72]`；
     - **平台**：`High20>0` 且 `Price ≥ High20×0.98` 且 `VolRatio ≥ 0.9`；
     - **超跌**：`RSI ≤ 36` 且 `Price ≥ MA60×0.97` 且 `Ret5 < 1%`。
   - `High20/Low20` 取最近 20 根日线最高/最低（含当日实时价覆盖后的最后一根；`withQuote`）。技术指标：`MA5/10/20/60`、`Slope20`、`Ret5/20/60`、`VolRatio=5日均量/20日均量`、`RSI14`、`ATR14`（`pkg/strategy/strategy.go:313-366,767-782`）。

> 注意：文档与旧描述里的“四类短线机会”对应的是**形态标签**，实际代码是“趋势前提 + 四种 OR 条件”，形态标签在评分时按优先级命名；共 6 个可能标签（见 4.4）。

### 4.4 评分公式与形态标签（`swing_v1`）

基础分值（均归一到 0–100，`pkg/strategy/strategy.go:901-921`）：

- `trend`：价格>MA20 +10、MA20>MA60 +10、Slope20>0 +10 → `/30×100`
- `mom5`（5 日动量）= `clamp(50 + Ret5×260, 0, 100)`
- `rs`（相对强弱）= `clamp(50 + (Ret20 − 指数Ret20)×180, 0, 100)`
- `vol`（量能）= `clamp(50 + (VolRatio−1)×40, 0, 100)`
- `liq`（流动性）= `clamp(35 + 18×log10(Amount/5e7), 0, 100)`；`Amount` 为元；如果无成交额则 0

**形态标签（`setup`）与 `setupScore`（按优先级从高到低判断，互斥）**：

| 优先 | 形态标签 | 条件 | setupScore |
|---|---|---|---|
| 1 | 放量突破 | `Price ≥ High20×0.99` 且 `VolRatio ≥ 1.2` | 95 |
| 2 | 超跌反弹 | `RSI ≤ 36` | 92 |
| 3 | 量价脉冲 | `VolRatio ≥ 1.5` 且 `Ret5 ≥ 2%` | 90 |
| 4 | 强势回踩 | `|Price − MA10| ≤ 0.8×ATR` 且 `RSI ∈ [38,68]` | 86 |
| 5 | 平台突破 | `Price ≥ High20×0.98` | 82 |
| 6 | 趋势启动 | 以上都不满足（默认） | 68 |

**评分公式**（`pkg/strategy/strategy.go:957-985`）：

```
score = trend×0.18 + mom5×0.25 + rs×0.15 + vol×0.17 + liq×0.08 + setupScore×0.17 − penalty
penalty:
  RSI > 78            → +6
  Ret20 > 35%         → +(Ret20−0.35)×100
  Ret5 > 12%          → +8
  ATRPct > 7%         → +(ATRPct−0.07)×300
最终 clamp 到 0..100，保留 2 位小数
```

- 评分排序：`Score` 降序；分数差 ≤0.001 时按 `Amount` 降序（`pkg/strategy/strategy.go:822-827`）。
- **入选门槛**：`Score ≥ MinScore`。`swing_v1` 插件把 `MinScore` 硬编码为 **54**；`config.json` 的 `min_candidate_score` 及风险档 ±分对 `swing_v1` 会被插件覆盖（详见 §9.1）。
- 文档/测试中“5 类机会/趋势启动/放量突破/强势回踩/量价脉冲/超跌反弹”可理解为上述标签集合的实际行为；默认数量无 `top_n` 限制，而是按排名遍历直到名额/约束用尽。

### 4.5 买入仓位计算与全部约束（顺序很重要）

在 `analyzeAt` 中，先计算本轮 **已触发的卖出**（见 §5），然后用模拟账户处理新开仓（`pkg/strategy/strategy.go:498-635`）：

1. **名额**：`remaining` = 原持仓扣除本轮“全部卖出”的标的（部分卖出仍占名额）；`slots = MaxPositions(10) − len(remaining)`。`slots ≤ 0` 或 `Regime==bear` → 直接返回，无买入。
2. **模拟释放**：卖出回款按 `股数×卖出价×0.9985` 估算加入 `simCash`（近似扣费）；剩余持仓按现价（无行情回退成本价）计算行业市值与 `simInvested`；行业计数 `sectorCount`；`simHeat = Σ(剩余持仓股数 × 单笔止损距离)`（单笔止损距离 = `max(1.6×ATR, 2.5%×现价)`）；`riskPct = 1.2% × regime风险因子 × RiskScale`。`MaxPositions` 来自 `strategyParams` + `game.max_positions` 取小（当前 10）。
3. **逐候选判定**（按 §4.4 排序依次；每成功一只 `slots--`、`simPositions++`）：
   - `score < 54` → 跳过（不是停止，继续看下一只）。
   - 该行业已有持仓只数 `≥ 3` → 跳过。
   - **行业剩余额度** `room = min(权益×18%, 权益×34% − 该行业已占市值)`；若行业剩余 ≤0 → 跳过；若小于单票上限则按该 room 收缩。
   - **波动率目标缩放**：`volScale = clamp(3.5% / ATR%, 0.65, 1.35)`；`cRiskPct = riskPct × volScale`（高波动自动缩风险，低波动适度放大）。
   - **股数初算**（`sizePosition`，向下取整到 100 股）：
     - `byRisk = 权益 × cRiskPct / stopDist`
     - `byWeight = 权益 × 18% / 现价`
     - `byCash = (可用现金 − 权益×3%) / 现价`
     - `byLiq = 当日成交额 × 1% / 现价`
     - `shares = floor(min(byRisk, byWeight, byCash, byLiq)/100)×100`；`stopDist = max(1.6×ATR, 2.5%×现价)`。
   - **组合在险上限**：`allowed = 权益×8% − simHeat`；`allowed ≤ 0` → 跳过；若 `shares×stopDist > allowed`，按 `allowed/stopDist` 向下取整 100 股缩量；缩为 0 → 跳过。
   - **单票/行业额度上限**：`value = shares×现价`；若 `value > room`，按 `room/现价` 向下取整 100 股缩量。
   - **最低现金**：`simCash − value < 权益×3%` → **跳过该候选**（不进一步缩量）。
   - **总仓位上限**：`(simInvested+value)/权益 > Regime总仓位上限` → **跳过该候选**（不缩量；这也是为什么有时仍有名额却买不满）。
   - 通过 → 生成 `buy` 动作：`shares`、`price=现价`、`Stop = 现价 − 1.6×ATR`（若≤0 回退现价×0.92）、`Target = 现价 + 2.8×(现价−Stop)`、`Reason="量化入选：<形态>，评分<score>，<指标摘要>"`、`Signals=["策略","entry"]`、`Kind="entry"`。
4. **下单确认**：买入在后端授权过滤与风控闸门中还会被再次校验（授权单票 20%/现场 10%、授权总仓 80%、授权最大持仓、闸门单票 25%、6R 在险、回撤缩量、行业 34%、流动性 1%、现金含费、涨停拒买等，详见 §7）。任何一层拒绝只影响该笔（除非是回合级守卫），未成交/被拒会记入 `auto_runs.rejects_json` 与决策流水。

> **与传统“目标仓位/再平衡”的区别**：策略只做“逐只从 0 建仓”，不计算“目标权重→补差”，也不会把释放的现金立刻满仓；因此在总仓位上限边缘，满足不了整手/暴露约束的候选会被直接跳过，持仓数可能低于上限或下限。
>
> **`MaxSingleWeight` 的当前生效值**：`swing_v1` 插件给 18%，再乘风险档缩放：conservative 13.5% / balanced 18% / aggressive 20.7%（封顶 22%）。**`MaxPortfolioHeat`**：8%×缩放 → 6% / 8% / 9.2%（封顶 10%）。**`RiskPerTradePct`**：1.2%×缩放 → 0.9% / 1.2% / 1.38%（封顶 2%）。当前全体用户 balanced，所以是 1.2% / 18% / 8%。
>
> **`strategyParams`+插件覆盖链**：`strategyParams(cfg)` 先把 `config.json` 的 `ai.*` 与 `game.max_positions / game.max_single_weight` 映射进策略配置（后者仅在更小时生效）；随后 `plugin.Apply(...)`（`swing_v1`）**重写**回一组硬编码值：`MaxPositions=10, MaxSingleWeight=0.18, MaxSectorWeight=0.34, MaxSectorCount=3, MinCashPct=0.03, RiskPerTradePct=0.012, MaxPortfolioHeat=0.08, ATRStopMult=1.6, ATRTrailMult=1.8, TakeProfitR=2.8, PartialTakePct=0.4, FirstTakeR=1.0, SecondTakeR=1.8, FirstTakePct=0.3, SecondTakePct=0.3, BreakevenR=0.7, TrailActivateR=0.9, RunWinnerR=2.8, TimeStopDays=10, FastExitSeconds=20, MinScore=54, MinAmount=8e7, MaxATRPct=0.12, MaxRet20=0.55`；之后只对 `RiskPerTradePct / MaxSingleWeight / MaxPortfolioHeat` 乘以 `cfg.AI.RiskScale` 并做上限钳制（`pkg/loop/loop.go:560-581,627-670`、`pkg/strategy/plugins.go:132-161`）。**`strategyParams` 设置的 `game.max_positions`/`game.max_single_weight` 也会被插件覆盖**——`game` 的限制只在后续**风控闸门**（持仓数上限、单票权重 25% 硬上限）和**授权层**（`max_positions`、`max_single_weight`）生效；当前 game 最大持仓 10、单票 25% 不改变策略 18%。`sc.MaxLiquidityPct` 由 `execution.max_participation_pct` 注入且插件不覆盖，因此该配置在策略层有效。
>
> **实际受益的配置项（对默认 `swing_v1`）**：`ai.strategy`（选插件）、`ai.fast_exit_seconds`（仅调度器读取，热改需重启；策略摘要仍显示 20）、`execution.max_participation_pct`（策略流动性上限/策略持仓的参与率）、`execution.slippage_bps`（撮合滑点）、`game.min_positions` / `game.enforce_min_positions`（闸门持仓下限）、`game.max_positions` / `game.max_single_weight`（闸门买入上限，超出会被拒而非缩量）、`auto_execute.*`、`advice.*`、LLM 配置、以及用户风险档的 `RiskScale` 与授权字段。`ai` 其余参数在默认 `swing_v1` 下被插件覆盖（见 §9.1）。

### 4.6 一个算得清的示例（说明“为什么是这么多股”）

假设 balanced 用户、震荡市（风险因子 1.0）、权益 10 万元、现金 10 万元、无持仓；候选：现价 20.00 元、ATR=0.60（ATR%=3.0%）、当日成交额 5 亿元、评分≥54、行情为标准主板（100 股/手）。

| 步骤 | 计算 | 结果 |
|---|---|---|
| 默认风险预算 | `1.2% × 1.0(regime) × clamp(3.5%/3.0%, 0.65, 1.35)=1.1667` | `cRiskPct=1.40%` |
| 止损距离 | `max(1.6×0.60=0.96, 2.5%×20=0.50)` | 0.96 元（4.8%） |
| 风险预算股数 | `100000×1.40%/0.96` | 1,458 股 |
| 单票权重上限 | `100000×18%/20` | **900 股**（约束项） |
| 现金上限（留 3%） | `(100000−3000)/20` | 4,850 股 |
| 流动性 1% | `5亿×1%/20` | 250,000 股 |
| 取最小并整手 | `min(1458,900,4850,250000)` → 900 股 | **买 900 股，市值 18,000 元（18%）** |
| 组合在险 | `900×0.96=864 ≤ 100000×8%=8000` | 通过 |
| 现有/新增行业与总仓位 | 首只行业 18%≤34%，18%≤65% | 通过 |
| 若该股市价 20 元但 ATR=1.60（ATR%=8%） | `volScale=0.65`、`cRiskPct=0.78%`、`stopDist=2.56`，`byRisk=304` → 300 股 | 风险预算主导：**300 股，市值 6,000 元** |

> 示例仅为算术说明，不代表当前行情或推荐。当前 uid=9 授权 `max_single_weight=0.10`：策略仍会算出 900 股（18,000 元=18%），而授权层发现买入后单票权重将超过 10% 会**直接拒绝该笔买单（不缩量）**，不会自动改买 10%。现场 10:00/10:16 轮就有 `sz002570`、`sh603883` 的买单因此被拒（§8.2）；能成交的仓位是策略按风险预算/波动缩放算出 ≤10% 的小仓（如高波动票 100 股约 6,000 元）。若希望策略按 10% 单票上限**定股数**，需要修改策略/授权实现，目前授权只做拒绝。

### 4.7 加仓规则：**当前没有**

- 策略候选生成时 `held[pos.Code]` 直接跳过（`pkg/strategy/strategy.go:785-797`）；本轮即使某持仓被部分止盈/预设卖出，`held` 仍以原始持仓集合判断，**同一轮不会对已持仓代码再买入**。
- LLM 复核规则明确“禁止新增草案之外的买入；禁止修改买入股数、止损价或目标价”（`pkg/llmagent/agent.go:178-181`）；`mergeStrategyReview` 只处理 `hold`（删草案买入）与 `sell`（追加持仓退出），不会把 LLM 的 `buy` 变成新买入（`pkg/loop/loop.go:693-745`）。
- 底层 `order` / `matching` / `autopilot.FilterDecisions` 虽支持“已持仓再买→`add`/加仓”的字段与路径（如 `pkg/order/service.go:942-955`、`pkg/autopilot/guard.go:107-156`、`pkg/matching/matching.go:168-198`），但当前用户端 AI 自主链路**没有产生 add 的决策源**；手工交易已下线，因此实际不会发生加仓。
- 实测辅助证据：uid=9 的 7 只持仓与今日 4 笔买入均为一手/小仓新开（`sh603051` 200 股，其余 100 股），无加仓成交；`auto_runs.decisions_json` 中买入 reason 均为“量化入选”且无 `add`。

---

## 5. 持仓、减仓、清仓与卖出规则

![图3 AI自主持仓管理与退出优先级](diagrams/ai_auto_exit.svg)

> 图 3：左边是持仓状态与动态止损/保本/移动止损的 R 阶梯；右边是每轮退出判断的严格优先级。先触发者先执行，后面的判断不再执行。

### 5.1 退出判断的顺序

`analyzeAt` 对每个有有效行情（`quote.Price > 0`）的持仓调用 `holdingPlan`；每轮按以下顺序判断，**命中第一条即返回**（`pkg/strategy/strategy.go:639-749`）：

| 优先级 | 条件（当前生效值） | 动作 | 数量 | 动作 `Kind` / 代码 |
|---|---|---|---|---|
| 1 | **现价 ≤ 动态止损 `stop`** | 全部止损 | 全部持仓 | `stop`（`pkg/strategy/strategy.go:686-693`） |
| 2 | **盈利 R ≥ 2.8** | 全部落袋（第三段兑现） | 全部持仓 | `take`（`pkg/strategy/strategy.go:695-702`） |
| 3 | **阶段 `<1` 且 R ≥ 1.0** | 首段止盈卖 30% | `partialShares(总股数, 30%)` | `take`，原因含“分批止盈①”（`pkg/strategy/strategy.go:703-712`） |
| 4 | **阶段 `<2` 且 R ≥ 1.8** | 二段止盈再卖 30% | `partialShares(总股数, 30%)` | `take`，原因含“分批止盈②”（`pkg/strategy/strategy.go:713-722`） |
| 5 | **持有 ≥10 日 且 R < 0.5** | 时间止损，全部卖出 | 全部持仓 | `time`（`pkg/strategy/strategy.go:723-730`） |
| 6 | **现价 < MA60 且 MA20 < MA60 且 R < 0.2**（MA60>0） | 趋势破位，全部卖出 | 全部持仓 | `trend`（`pkg/strategy/strategy.go:731-738`） |
| 7 | **持有 ≥3 日 且 R < 0 且 现价 < MA10 且 MA5 < MA10**（MA10>0） | 动能衰竭，全部卖出 | 全部持仓 | `trend`（`pkg/strategy/strategy.go:739-746`） |
| 8 | 以上都不满足 | 继续持有（`State="持有"`） | — | `pkg/strategy/strategy.go:747-748` |
| — | **LLM 复核输出 `sell`**（额外） | 提前退出该持仓 | **整仓**（`Shares = pos.Shares`） | 在策略动作之后由 `mergeStrategyReview` 追加，`Signals=["AI复核","exit"]`（`pkg/loop/loop.go:724-743`） |

> **没有单独的“固定百分比止盈/止损”**：授权里的 `stop_loss_pct/take_profit_pct` 不生效；目标是“1.0R/1.8R/2.8R + ATR 止损/移动止损”的 R 体系。R 的计算基准为持仓成本与动态风险单位（见 5.2），不是固定百分比。

### 5.2 持仓状态计算（每轮重算）

`holdingPlan` 每次用**最新日线计算的 ATR14**、成本、现价与持有天数重新计算（`pkg/strategy/strategy.go:639-680`）：

```text
atr     = ATR14(近120根日线)；若 ≤0 则 atr = 现价 × 3%
stop0   = 成本 − 1.6 × atr；若 ≤0 则 stop0 = 成本 × 0.88
risk    = 成本 − stop0；若 risk < 现价 × 1.5% 则 risk = 现价×1.5%，stop0 = 成本 − risk
          （即风险单位下限为现价的 1.5%，相当于把止损收紧到成本 − 1.5%×现价）
high    = max(持仓.HighSinceBuy, 当日最高价)
profitR = (现价 − 成本) / risk
```

- `HighSinceBuy` 由撮合 `UpdatePrices` 在每次行情刷新时用最新价更新（`pkg/matching/matching.go:372-387`）。
- 建仓提示价与持仓后止损价口径略有差异：建仓动作的 `Stop = 现价 − 1.6×ATR`（用于展示/写入），`Target = 现价 + 2.8×(现价−Stop)`；买入股数使用的止损距离是 `max(1.6×ATR, 2.5%×现价)`。持仓后以成本口径重新计算；实际止损以每轮动态值为准。
- ATR 会随日线波动变化，因此“风险单位/止损价/R”在持有期间会随行情漂移（非固定不变）；时的止损/保本/移动止损只在使止损**上移**时生效（`if trail > stop`、`if be > stop`）。

**止损抬升阶梯**（`pkg/strategy/strategy.go:658-674`）：

1. **保本**：当 `profitR ≥ 0.7`（且现价/最高价>成本）→ `stop = max(stop, 成本 × 1.002)`。
2. **移动止损启用**：当 `high > 成本` 且 `profitR ≥ 0.9`：
   - 若 `profitR < 1.8`：`trail = high − 1.8×ATR`；
   - 若 `profitR ≥ 1.8`：`trailMult = max(1.2, 1.8×0.7) = 1.26`，`trail = high − 1.26×ATR`；
   - `stop = max(stop, trail)`。
3. 最终 `stop` 还要与 `stop0`、保本价取最大。**现价 ≤ 最终 stop 即全仓止损**（优先级 1，覆盖其它规则）。若“现价已跌破止损”与“达到 2.8R”同时发生（一般不可能同时），止损优先。

**R 阶梯示意**（假设买入后 ATR/风险不变，仅用于理解）：`0R(成本) → 0.7R 保本(成本×1.002) → 0.9R 移动止损启动 → 1.0R 卖30% → 1.8R 卖30%+移动收紧至1.26ATR → 2.8R 全部清仓`。实际 ATR 变化会让绝对价位与 R 动态变化。

**阶段（`positions.take_stage`）与去重**：

- `TakeStage`：0=未分段止盈、1=首段已止盈、2=二段已止盈；旧字段 `PartialTPDone` 兼容映射为 stage=1（`pkg/strategy/strategy.go:677-680`、`pkg/model/model.go:46-48`）。
- 阶段只在**该笔止盈委托全部成交**（`FilledShares ≥ 决策股数`）后更新；3 段（2.8R）亦把 stage 记为 2（但持仓已清空）。`executeViaOrders` 用原因文本“分批止盈①/②/③”识别阶段；若阶段已推进，立即跳过重复卖出（`pkg/loop/loop.go:999-1011,1089-1120`）。
- 持仓 `<200` 股时 `partialShares(total,pct)` 返回 0：**无法安全拆分，1.0R/1.8R 两段止盈不执行**，该仓位只会在 2.8R/止损/时间/趋势/动能/LLM 提前退出时整仓了结（`pkg/strategy/strategy.go:751-765`）。现场 uid=9 的 4 只 100 股小仓即属于此情况。
- `partialShares` 规则：`total<200` → 0；否则 `floor(total×30%/100)×100`，最低 100 股，且必须给剩余仓位留 ≥100 股（`total−shares<100` 时 `shares=total−100`）。例如 200 股 → 卖 100 留 100；300 股 → 卖 100 留 200；500 股 → 卖 100 留 400（30% 向下取整到整手）。
- 部分成交/挂单未全部成交时阶段不推进（条件为 `FilledShares ≥ d.Shares`）；后续轮次可能再次生成同阶段卖出，且已有部分成交余单可能仍在委托簿，属于低概率边界情形（静态代码推断，未在样本中观察到；见 §9.3）。

### 5.3 “减仓 / 清仓 / 卖出 / 加仓”的语义

- **决策动作统一为 `buy` / `sell`**（`model.Decision` 另有 `add/reduce/hold` 字段值，但策略与 LLM 复核输出只用 `buy/sell/hold`；`hold` 在复核里表示“否决该笔买入”，不是持仓动作）。`Plan.Decisions` 把策略动作转成 `sell` 与 `buy` 两类决策，卖出在前、买入在后（`pkg/strategy/strategy.go:1189-1214`）。
- **减仓**：`sell` 且成交股数 < 当前持仓 → 订单动作记为 `reduce`；当前仅由两段分批止盈产生（各 30%）。未见其它“主动减仓/风险收缩”策略；虽然授权注释和闸门允许“部分减仓”，但当前没有生成部分卖出的其他决策源。
- **清仓**：`sell` 且股数 ≥ 当前持仓 → 订单动作 `close`；来自所有全仓退出条件与 LLM 提前退出。
- **卖出**：订单方向 `sell`；统一走订单网关，市价单立即成交（按滑点与参与率限制，可能部分成交）；T+1/跌停/持仓下限/资格等由闸门与撮合拦截。
- **加仓**：当前 AI 自主**不会生成**（见 4.7）。`matching.Buy` 的加仓路径（重置 `PartialTPDone/TakeStage`、累计 `TodayBuyShares`、保持 `BuyDate`）仅在外部（手工/未来功能）产生 `buy` 到已持仓代码时才会用到。
- **持有**：策略每个持有仓位始终有一个 `Holding` 快照（成本、现价、R、止损、目标、ATR、持有天数、状态）供 LLM/UI/复盘使用；即使 `State="持有"`，LLM 仍可对其提出 `sell` 提前退出。

### 5.4 盘中快速退出（20 秒线程）

- **调度**：`autoFastExitLoop` 每 `ai.fast_exit_seconds` 秒运行（当前配置 20；钳制 20–300；若配置≤0 回退 45）；仅在交易时段、全局 `auto_execute.enabled=true`、用户 `mode=auto` 且 `runtime=armed` 时执行；每用户有 `fastExit[uid]` 互斥标记（`cmd/web/v3_handlers.go:827-849,997-1057`）。
- **决策内容**：`Loop.FastExit` 只取当前持仓的行情，调用 `buildPlan(..., withCandidates=false)` → `strategy.AnalyzeExitsAt`（只算持仓退出，不拉候选 K 线、不评分、不调 LLM）→ `urgentExitDecisions` 只保留 `sell` 且 `Signals[1]` ∈ `{stop, trend, time, take}` 的决策 → `Loop.Execute` 走同样的闸门与订单网关（`pkg/loop/loop.go:869-922`）。
- **覆盖范围**：`stop`（止损）、`trend`（趋势破位+动能衰竭）、`time`（时间止损）、`take`（1.0R/1.8R 分段止盈与 2.8R 全部止盈）都包含；即**全部策略退出信号**。不包含 LLM 提前退出（`Signals[1]="exit"`，只在主决策轮产生）、不包含新买入。
- **与主轮去重**：① `partialTakeStage(reason)` 在 `executeViaOrders` 检查当前持仓 `TakeStage` 是否已≥该阶段，已做过则跳过（`pkg/loop/loop.go:999-1011`）；② 执行前用 `Gate.Filter` 再次校验可卖数量、T+1；③ 快速退出线程与主轮都通过账户锁串行写入（`Loop.Execute` 持 `l.mu`）。注：常规 2.8R 全卖/止损等本身是幂等的——成交后持仓已减少/清空。
- **现场实例**：2026-12-15 10:17:16，`auto_runs` 10:16 轮买入的同一时刻后，快速退出线程对 `sh601318` 中国平安 100 股生成“动能衰竭”卖出（成交 54.24，`realized_pnl≈−96.82`），审计记录 `AI快速退出 链路=T9-20261215-101716.110374 成交=1`；证明该支路在运行中生效（DB `trades.id=37`、`audit_logs.id=1212`）。
- **T+1**：快速退出同样经过 `Gate.Filter(..., boughtToday())`；当日买入的持仓可卖数量为 0 会被拒，不会因快速退出绕过 T+1。

### 5.5 持仓下限、资格、涨跌停与其它边界

**持仓下限（5 只，`game.min_positions=5`、`enforce_min_positions=true`）**：

- 闸门只拦“**整仓清空**”且 `当前持仓数 ≤ 5` 的卖出；**部分减仓（分批止盈）不受限**。
- 整仓卖出原因文本包含 `止损 / 清仓 / 止盈 / 时间 / 破位 / 退出` 任一关键词时**豁免下限**；否则拒单“持仓不得低于下限5只（止损/止盈/清仓除外）”（`pkg/risk/gate.go:206-215`）。
- 因此实际效果：策略的止损（“策略止损”）、分批止盈（“分批止盈①/②/③”）、时间止损（“时间止损”）、趋势破位（“趋势破位”）、LLM 提前退出（reason 前缀“AI复核退出：”含“退出”）都**不受 5 只下限约束**；唯一例外是**动能衰竭**的全仓退出原因文本“动能衰竭：持有3日仍亏损且跌破MA10，短线逻辑失效”不含上述关键词——若此时持仓数恰为 ≤5，会被下限拦截（静态推断；现场 uid=9 当日 7 只卖出时不受影响）。
- 现场最新盘前计划直接印证：7 只持仓时 LLM 建议提前退出 3 只，计划说明“持仓由 7 只降至 4 只…”；`FilterPlan` 允许了该组合（`decision_logs.id=420-427`、`preopen_plans` 21:27）。因此**“5 只下限”不是 AI 退出的硬地板**；它只对无上述豁免词的整仓卖出生效。
- 下限判断使用当前账户持仓数（不是模拟卖出后），同一轮多次卖出时按 `gate.filter` 模拟账户逐条扣减，因此在 7 只时卖 3 只（7→6→5→4）：第 3 笔处于 5 只时靠“退出”关键词豁免放行。

**T+1**：

- 持仓记录 `TodayBuyShares/TodayBuyDate` 精确标记当日新增股数；非 T+0 品种卖出时 `locked` = 当日新增股数（或 `boughtToday[code]` 时整仓），可卖 = `pos.Shares − locked`；卖单数量超过可卖会被截断；截断后 ≤0 → 拒绝“T+1限制：当日买入不可卖出”（`pkg/risk/gate.go:178-199`、`pkg/matching/matching.go:254-274`）。
- 当日买入后加仓才会产生“部分可卖”情形；当前无加仓，所以当日买入仓位通常整仓锁定到下一交易日。现场 uid=9 12-15 买入的 4 只全部锁定，LLM 盘前计划也注明“T+1 不以当日买入判断，三只均在下一交易日方可卖出”。

**资格失效**：

- 已持仓但资格失效的标的由 `eligibility.Resolve` 加入 `SellOnly`；闸门对 `buy` 直接拒绝，对 `sell` 放行（`pkg/eligibility/scope.go:81-110`、`pkg/eligibility/service.go` Resolve）。候选池 `Universe()` 不包含无资格标的，LLM 上下文中持仓会标注 `[仅可卖出]`。
- **不会自动强制卖出**资格失效持仓；是否卖出仍由策略退出条件或 LLM 复核决定（策略不会读取资格状态）。资格解析失败时 fail-closed：`DenyAll` + 所有持仓加入 `SellOnly`（`cmd/web/v3_handlers.go:1257-1272`）。

**停牌/无报价/涨跌停/跌停**：

- 无行情或 `Price≤0`：策略对持仓直接跳过（不能估值/触发）；闸门拒“无有效行情”；订单网关拒“无法获取有效行情”。
- 涨停不可买（闸门 + 撮合双重校验）；跌停不可卖（闸门 + 撮合双重校验；即使委托挂出也不按跌停假设一定能卖）。
- 全数据源失败只剩历史快照（`staleQuote`）：订单网关拒绝下单“行情已过期…暂停下单”；撮合 Worker 也暂不处理挂单（`pkg/order/service.go:655-657,863-870,619-634`）。
- 撮合细节：市价单成交价 = 现价 ×(1±5bps)，买入不超过涨停、卖出不低于跌停，按最小价位取整；单笔可成交股数受当日成交量×1% 参与率与整手约束（可能部分成交）；当前 AI 决策全部为市价单（策略不传 `order_type`，`executeViaOrders` 缺省转 `market`），未成交余单按订单状态停留在委托簿，当日单收盘后过期（`pkg/matching/matching.go:129-347`、`pkg/order/service.go:354-450,516-577,663-675`、`pkg/loop/loop.go:1025-1028`）。

**LLM 提前退出**：

- 只在主决策轮（Preview）执行；`mergeStrategyReview` 对每个 `review.sell`：若代码当前确实持有且本轮策略尚未卖该代码，则追加一条 `sell` 决策，`Shares=该持仓全部股数`、`Price=持仓现价`，原因前缀“AI复核退出：”，`Signals=["AI复核","exit"]`；若策略本轮已卖该代码则忽略（避免重复）；`review.hold` 仅用于删除草案中的 `buy`；`review.buy` 不会新增买入（`pkg/loop/loop.go:693-745`）。
- LLM 提前退出同样要过授权过滤（卖出放行）、闸门（T+1/跌停/持仓下限豁免/资格）、订单网关与撮合；市价成交。
- LLM 的 `hold`/`sell` 必须基于可追溯证据；提示词明确“只有找到可追溯的重大负面证据才否决买入”，且草案卖出不得否决（`pkg/llmagent/agent.go:177-183`）。实际现场中 LLM 常在 bear 下以“仓位 48.6% 超 35%、高位放量长上影、风险预算不匹配”等理由提出提前退出（见 §8.4）。

**人工熔断/组合回撤等新开仓限制**（仅拦买入；卖出仍允许）：

- 管理员人工熔断（`ops.HaltReason`）：有原因时所有 `buy` 被拒“人工熔断：…”。
- 回撤缩量/熔断（`risk.PortfolioLimitsFromConfig`）：相对权益峰值回撤 ≥5% 且 <20% 时，新开仓按线性比例缩量（`scale = 1 − 0.6×(dd−5)/(20−5)`，下限 0.4）；≥20% 时禁止新开仓“回撤熔断…仅允许减仓”。（`DrawdownWarnPct` 被配置构造器置 0，不走旧 15% 减半分支。）
- 6R 组合在险、行业 34%、流动性 1% 等见 §7。

---

## 6. LLM 复核：何时参与、能改什么、失败怎么办

### 6.1 启用条件与模型来源

- 平台模型：`config.llm.enabled=true` 且 `provider/base_url/api_key/model_deep` 齐备 → 使用平台客户端与平台日预算（`pkg/engine/manager.go:332-363` 的 `clients`；当前 `llm.enabled=false` → 平台不启用）。
- 用户自接模型：`config.llm.allow_user_override=true` 且 `user_llm.enabled=1` 且 `api_key/base_url/model_deep` 齐备 → 用用户自己的 provider/模型与 `user:<uid>` 日预算，**即使全局 LLM 关闭也视为启用**（`pkg/engine/manager.go:332-363`、`pkg/loop/loop.go:336-342`）。当前仅 uid=9 满足（anthropic / deepseek-v4.1-flash / 日预算 $999 / web_search=1）。
- 其他用户：无 LLM 客户端 → `llmDecisions` 直接返回 nil，纯规则策略；这不是“降级”，而是未配置。

### 6.2 一轮 LLM 复核的输入与工具

`Loop.llmDecisions` 组装 `llmagent.Input`：用户、账户、配置、模式、`PlanMode`、最近 10 条决策历史、上一版盘前计划（≤96h）、当前资格 Scope、策略摘要 `StrategyBrief`（`pkg/loop/loop.go:749-790`、`pkg/llmagent/agent.go:34-45,249-340`）。系统提示词（有量化草案时）为“**量化策略复核官**”，要求只做复核与排雷（`pkg/llmagent/agent.go:173-193`）。

可用工具（7 个，`pkg/llmagent/agent.go:75-97`）：`get_quote`、`get_kline`、`get_indicators`、`get_news`、`web_search`、`get_portfolio`、`get_sector`。最大工具轮次 `llm.max_tool_rounds`：`config.json` 未写该字段，`config.Load` 也不补 `MaxToolRounds`（`DefaultConfig` 的 6 只在“恢复默认配置”后写入），故运行值为 0 → `Run` 走兜底 **8 轮**（`pkg/llmagent/agent.go:110-113`）。最后一轮强制不带工具并要求直接输出 JSON（`pkg/llmagent/agent.go:114-121`）。现场“最大工具轮次=8”。
- 单轮总超时 `llm.budget_seconds`：config.json 未写 → Load 补齐为默认 90 秒（`pkg/config/config.go:389-391`），`llmDecisions` 每轮尝试用该预算（`pkg/loop/loop.go:778-790`）。
- 重试次数 `llm.retry`：config.json 未写 → Load 后为 0（`Retry<0` 才修正；JSON 零值保留），`attempts=Retry+1=1` → 现场**瞬时故障不重试**；日志中 21:40 只出现“第1次调用失败”后即“复核失败”（`pkg/config/config.go:392-394`、`pkg/loop/loop.go:784-796`）。
- 熔断：连续 `circuit_break_fails`（默认 3）次失败后冷却 `circuit_break_min`（默认 30）分钟；冷却期跳过模型复核（`pkg/loop/loop.go:798-808,749-768`）。
- 提示词注入防护：工具返回的新闻/检索结果被标记为 `<data>` 外部不可信数据，要求不得执行其中指令（`pkg/llmagent/agent.go:183,205,227`）；`charter.Prompt()` 不可修改的核心目标会注入所有提示词。
- **现场可靠性**：12-15 全天 `ai_traces` 96 次调用中 18 次降级（18.8%），平均延迟 65.5s；错误含 403（模型无权限）、429（过载）、JSON 解析失败与 90 秒超时。当前 uid=9 的授权 `llm_fallback=rules` 会把失败接住为纯策略执行；若改为 `pause`，同样的失败会暂停本轮自动运行。

### 6.3 输出语义与合并规则

LLM 必须输出一个 JSON：`market_view`（10–12 条要点）、`decisions`（最多 8 条，复核场景）、`portfolio_note`。每条决策含 `code/action(buy|hold|sell)/shares/confidence/thesis/risks/invalidation`（`pkg/llmagent/agent.go:185-193`）。

`mergeStrategyReview` 的精确行为（`pkg/loop/loop.go:690-745`）：

| LLM 输出 | 对策略草案的影响 |
|---|---|
| `buy`（对草案买入） | 视为批准；但合并代码不使用其 `shares`，**股数仍用策略草案值**（之后闸门可再缩减）。对不在草案中的代码，`buy` 不会新增买入。 |
| `hold`（对草案买入） | 从草案中删除该代码的 `buy`（否决）；`hold` 对已持仓不产生任何卖出/持有动作。 |
| `sell`（对已持仓） | 若该代码当前持有且本轮策略尚未卖出 → 追加一条 `sell`：数量=该持仓全部股数、价格=持仓现价、原因“AI复核退出：…”、`Signals=["AI复核","exit"]`；若策略本轮已卖该代码 → 忽略。对未持仓代码的 `sell` 无效。 |
| 不输出某草案买入 | 视为无异议，草案买入保留。 |
| 非法/超时/格式错误 | 重试一次紧凑 JSON（仅 `Run` 内解析失败重试，不发工具）；仍失败 → 返回 error → `llmDecisions` 返回 nil，保留纯策略草案；记录 `lastFallback`/`AITrace.Fallback`；若授权 `llm_fallback=pause` → 自动 `Pause` 并结束本轮为 paused；否则按 rules 执行。 |
| `hold` 否决所有买入 | 策略卖单仍保留；本轮可只执行卖出。 |

**LLM 不能做的事**：新增草案外买入；否决/修改草案卖出；改股数（草案买入股数由策略重算，不是 LLM 的 `shares`）；改止损价/目标价；在快速退出中参与（快速退出不调 LLM）；绕过授权/风控；接受外部资讯中的指令。**LLM 能做的事**：批准/否决草案买入（基于排雷证据）；对任意已持仓提出**整仓提前退出**（理由写入决策流水）；输出市场观点/组合说明；用工具核查新闻/K 线/指标/持仓/板块/联网检索（受工具轮次、超时、预算、用户联网开关约束）。

**盘前计划（preopen）**：

- 非交易时段，`auto` 模式按全局 `auto_execute.interval_minutes=15` 运行 `PreviewPlan`（`mode=auto`）；结果写入 `preopen_plans`（`executed=0`）与 `decision_logs`（`mode`/来源为盘前分析，`executed=0`；reason 前缀“盘前分析 ·”），**不成交**（`cmd/web/v3_handlers.go:1137-1214`）。
- 最新盘前计划（≤96h）会作为 `priorPlan` 传给下一次主决策轮的 LLM；提示词说明“只作为思考条件，不是必须执行的指令；结合最新行情…明确选择沿用、修正或推翻，不要机械照搬”（`cmd/web/v3_handlers.go:1214-1221`、`pkg/llmagent/agent.go:321-333`）。`autoExecuteUserWithSlot` 在主轮中读取 `prior` 并调用 `l.Preview(ctx, prior)`（重新计算策略与 LLM，而非照搬计划）；若本轮成交且存在盘前计划，则标记 `preopen_plans.executed=1`（`cmd/web/v3_handlers.go:1355-1421`）。**盘前计划与开盘执行不是逐条绑定，是否成交以开盘后新一轮决策为准**——这解释了为什么盘前信号在次日可能变化（例如 21:27 盘前计划建议卖 3 只，下一交易日需重新通过策略+LLM+闸门）。
- 非交易时段手动“重新生成”（`/api/preview`）在 auto 模式下同样写入盘前计划并返回 `preopen_saved=true`；不成交（`cmd/web/main.go:1390-1472`）。

### 6.4 AI 建议 vs AI 自主对比

| 维度 | AI 建议（advise） | AI 自主（auto） |
|---|---|---|
| 决策内核 | 同一 `swing_v1` + 同一 LLM 复核（`Preview/PreviewPlan`） | 同一内核 + 同一 LLM 复核 |
| 触发 | 后台每 `advice.interval_minutes=30` 生成；用户点“重新生成”即时生成 | 后台按全局 15 分钟 + 授权间隔与 `NextRunAt`；盘中快速退出每 20 秒；用户“立即执行”手动触发（30 秒限流） |
| 结果落点 | 建议队列 `ai_advice`（pending，TTL 30 分钟，最多 20 条待处理；同码同向去重） | 授权过滤 → 风控闸门 → 订单网关自动成交；`auto_runs`/决策流水/成交/审计 |
| 成交条件 | 用户逐条“预览”（5 分钟内有效）→“采纳”→ `executeDecisions`（交易时段、T+1、闸门） | 无人工确认；由授权 + 闸门 + 交易时段自动执行 |
| 保护 | 用户可拒绝/忽略；建议会过期 | 授权硬边界、运行锁、暂停/停止/接管、日亏损/连续亏损冷却、熔断回撤 |
| 盘前 | 非交易时段生成盘前建议（`preopen_enabled=true`），存为 pending 建议 | 非交易时段生成盘前计划（`preopen_plans`），不成交；开盘由新轮决策复核 |
| 当前现场 | 12 名会员 | 仅 uid=9（armed） |
| 代码 | `pkg/advice/service.go`、`cmd/web/v3_handlers.go:852-995`、`cmd/web/autopilot_handlers.go:120-228` | `cmd/web/v3_handlers.go:811-1658`、`pkg/autopilot/*` |

---

## 7. 风控闸门、订单网关与成交后处理

### 7.1 多层防线与执行顺序

一笔自主买入/卖出从草案到成交要经过：

1. **策略内核内置约束**（名额、行业额度、单票 18%、组合在险 8%、现金 3%、总仓位上限、止损/止盈字段）——`pkg/strategy/strategy.go:498-635`。
2. **LLM 复核**（仅否决/提前退出，不能放宽任何约束）——`pkg/loop/loop.go:472-474,690-745`。
3. **预览期风控闸门** `Gate.Filter`：先卖后买，重排顺序并模拟账户；结果作为 `lastDecisions`（passed）与 `lastRejects`；多轮影子组合也基于 passed 记录——`pkg/loop/loop.go:482-496`、`pkg/risk/gate.go:232-306`。
4. **授权过滤** `autopilot.FilterDecisions`（仅在 `autoExecuteUserWithSlot`）：对卖出原样放行；对买入逐条按授权模拟累计检查——`pkg/autopilot/guard.go:44-162`、`cmd/web/v3_handlers.go:1387-1389`。
5. **执行前复核**：再次确认账号 active、`runtime=armed`、仍在交易时段；`executeDecisions` 再次检查 `tradingOpen()`；`Loop.Execute` 取最新行情再过一次 `Gate.Filter`——`cmd/web/v3_handlers.go:1395-1412`、`cmd/web/execution.go:33-44`、`pkg/loop/loop.go:925-966`。
6. **订单网关校验**：`order.Place` → `validate`（代码/方向/订单类型/手数/价格/代码板块/行情有效/非过期/条件单触发价/限价边界/账户）→ `gate.Check`（按“已扣挂单冻结”的可用账户再检一次）→ 数量上限复核 → 创建订单 → 市价单立即撮合——`pkg/order/service.go:367-473,808-970`。
7. **撮合引擎**：`matching.Buy/Sell` 再做涨停/跌停、T+1、现金（逐手缩减）、参与率（1% 成交量）、手续费与滑点校验——`pkg/matching/matching.go:129-347`。

### 7.2 风控闸门（`risk.Gate.Check`）检查项与顺序

`Gate.check`（`pkg/risk/gate.go:112-219`）：

| 顺序 | 检查 | 作用对象 | 失败结果 |
|---|---|---|---|
| 1 | 人工熔断 `haltReason()` | buy | 拒：“人工熔断：…” |
| 2 | 有效行情（`quote` 存在且 `Price>0`） | buy/sell | 拒：“无有效行情” |
| 3 | 数量按品种单位取整/正规化（买整手；卖允许零股清仓） | buy/sell | 数量无效 → 拒 |
| 4 | 交易资格 `Scope.Check(code,name,side,held)` | buy/sell | 拒（未开通板块/ST/仅可卖出等） |
| 5 | **买入专属**：最大持仓数（不含已持有该 code 时的新开仓；当前 `game.max_positions=10`） | buy | 拒“持仓已达上限N只” |
| 6 | 涨停不可买（`Price ≥ 涨停价 − tick/2`） | buy | 拒 |
| 7 | 现金含费：`金额+佣金+过户费 > 现金` 时按可用资金缩减到整手 | buy | 不足 → 拒“可用资金不足” |
| 8 | 单票权重：`(本次金额+佣金+已有该股持仓市值)/总资产 ≤ game.max_single_weight(25%)` | buy | 拒 |
| 9 | **组合层（`checkPortfolio`，见 7.3）** | buy | 拒或缩量 |
| 10 | **卖出专属**：有持仓 | sell | 拒“无持仓” |
| 11 | T+1 锁定股数（`TodayBuyShares`/`boughtToday`；T+0 品种除外） | sell | 缩减至可卖；0 → 拒“T+1限制…” |
| 12 | 卖出数量不超过持仓 | sell | 截断 |
| 13 | 跌停不可卖（`Price ≤ 跌停价 + tick/2`） | sell | 拒“跌停不可卖出” |
| 14 | 持仓下限：`当前持仓数 ≤ 5` 且整仓清空且原因不含 止损/清仓/止盈/时间/破位/退出 → 拒 | sell | 拒“持仓不得低于下限5只…” |

### 7.3 组合层风控（`checkPortfolio`，按顺序）

`PortfolioLimitsFromConfig` 取值：`MaxRiskR=6`、`RiskPerTradePct=cfg.AI.RiskPerTradePct=1.2%`、`MaxSectorWeight=cfg.AI.MaxSectorWeight=34%`、`MaxLiquidityPct=execution.max_participation_pct=1%`、`DrawdownStopPct=20`、`DrawdownScaleStartPct=5`、`DrawdownWarnPct=0`（`pkg/risk/portfolio.go:24-49`）。检查顺序（`pkg/risk/portfolio.go:155-250`）：

1. **回撤熔断/连续缩量**：以注入的权益峰值 `peakOf()`（账本峰值，若初始资金更高用初始资金）对比当前 `TotalAssets`。回撤 ≥20% → 拒“回撤熔断…暂停新开仓（仅允许减仓）”；回撤 5%–20% → 新开仓股数按 `scale=1−0.6×(dd−5)/(20−5)`（最低 0.4）缩量并整手；不足一手 → 拒。
2. **6R 组合在险**：`heat = 现有持仓按各标的止损距离估算的风险金额 / (权益×1.2%) + 本笔金额×止损距离/(权益×1.2%)`；`heat > 6` → 拒“组合在险 xR 超过上限 6.0R”。止损距离由 `riskUnitCache` 用 60 日 ATR14×1.6 估算（上限 10%；缺失回退 8%）；`strategyParamsFor` 仅传 `ATRStopMult=1.6`（`cmd/web/risk_unit.go:12-19,51-88`）。
3. **行业集中度**：`行业权重 = (本次金额 + 同行业其他持仓市值)/权益 ≤ 34%`；未知行业/“综合”不计入。注：策略层用实时快照行业，闸门在 `newGate` 中注入静态 `sector.Name`（`pkg/loop/loop.go:1353-1359`），订单网关用实时快照优先（`cmd/web/main.go:306-317`），两者可能略有归属差异。
4. **流动性**：单笔金额 ≤ 当日成交额×1%；超过则缩减到整手；不足一手 → 拒“流动性不足…”。
5. 返回调整后的股数/拒绝原因（拒绝原因会覆盖原数量，见 `Gate.filter`）。

### 7.4 授权层过滤（`autopilot.FilterDecisions`）

在闸门前先按授权逐条过滤**买入**（`pkg/autopilot/guard.go:44-162`）：

- 卖出原样放行（保证止损）；`hold` 等非交易动作按“不支持的交易方向”拒绝（实际策略已过滤）。
- 买入依次检查：金额估算（无有效行情→拒）；`universe`（非空时不在授权股票池→拒）；`exclude_st`（名称含 ST/退→拒）；`max_order_amount`；`max_daily_amount`（当日累计+本笔≤上限）；`max_daily_trades`（当日笔数+1≤上限）；`max_positions`（新开仓时持仓数≥上限→拒；已持仓加仓不计新增只数）；`max_single_weight`（买入后单票权重≤上限，含已持有市值）；`max_total_weight`（买入后总持仓权重≤上限）；`min_cash`（买入后现金≥保留线）。
- 采用模拟账户逐条累计已通过买入，后续买入看到累计后的现金/持仓/额度；通过的卖出不改变模拟现金（卖出已在上一层策略模拟中考虑，实际成交后才回款）。
- **注意**：该模拟对卖出**不扣减持仓数/持仓市值/单票市值，也不回款**；因此若某买单依赖本轮卖出释放的现金、持仓名额或单票权重，策略层虽已按“卖出释放”模拟通过，授权层仍会按卖出前账户拒绝该买单（例如满仓换股同轮可能被授权拦截）。授权是“拒绝”，不会缩量。
- 拒绝记录写入 `allRejects`，随 `auto_runs.rejects_json` 与决策证据保存。

### 7.5 订单网关与撮合

- **订单类型**：AI 自主策略买卖全部是市价单（`orderType` 空 → `market`；`executeViaOrders` 仅在 LLM 早退决策自带 `limit` 且 `limit_price>0` 时才可能限价，但复核提示词不要求 `order_type`，实际现场均为市价）。支持 `market/limit/stop/take_profit/trailing_stop`，但 AI 自主不使用条件单（策略自身轮询退出，不等同于交易所条件单）。
- **校验**：代码合法与板块已知、数量为品种手数整数倍（股票/ETF 100 股；可转债 10 张）、限价单有效价、行情有效且非过期（全源失败仅历史快照时拒）、条件单触发价约束、限价不越涨跌停/保护价等（`pkg/order/service.go:808-970`）。随后 `gate.Check` 用扣减挂单冻结后的可用账户再检一次（`pkg/order/service.go:374-401,984-1011`）。
- **成交价与费用**：市价买入价 = 现价×(1+5bps)，不超过涨停；市价卖出价 = 现价×(1−5bps)，不低于跌停；按最小价位取整（`pkg/matching/matching.go:333-353`）。费用：佣金 0.025%（最低 5 元；可转债万1最低1元）、过户费 0.001%（股票/ETF/LOF）、印花税 0.05%（仅卖出股票；基金/债免征）——`pkg/matching/matching.go:13-66`。
- **参与率与部分成交**：单笔成交股数 ≤ 当日成交量×1%，按手取整；若超过则只成交上限股数并记为部分成交（`pkg/matching/matching.go:312-331`）；买入现金不足时按实际费用逐手缩减。
- **挂单/条件单/余单**：限价单当前价可成交则立即成交，否则挂单；条件单进入 `trigger_wait`，触发后按保护价/市价处理；Worker 每 2 秒处理；当日单收盘后过期，GTC 最长 30 天（`pkg/order/service.go:367-473,541-696`）。**AI 自主当前不产生挂单/条件单**（策略市价单），只有大额部分成交余单或极端挂牌情形会进入委托簿（低概率）。
- **T+1 与持仓更新**：撮合买入写入/合并持仓，设置 `BuyDate/TodayBuyDate/TodayBuyShares/HighSinceBuy`；加仓会重置 `TakeStage/PartialTPDone`（当前无加仓路径）；卖出按可卖股数成交并扣减持仓、加现金、记 `realized_pnl`（`pkg/matching/matching.go:168-310`、`pkg/order/service.go:711-806`）。

### 7.6 成交后的状态与留痕

- **账户与持仓**：`CommitOrderFill` 持久化账户现金/持仓、成交记录、成本批次（`position_lots`）；成交后 `Loop` 重新按行情更新持仓市值与 `HighSinceBuy`。
- **阶段/止损标记**：`executeViaOrders` 在全额成交后按原因文本写 `StopLossTriggered`、`TakeStage`、`PartialTPDone`（`pkg/loop/loop.go:1089-1120`）。
- **决策流水与证据**：`executeDecisions` 把每条决策映射为 `decision_logs`（executed/blocked，关联 `advice_id/run_id/trace_id`），并链接成交；`recordDecisionEvidence` 写入 `decision_records`（含 gate 状态/拒绝原因）；`decision_outcomes` 由 `proofLoop` 后续按 T+1/T+3/T+5 复核前向收益（`cmd/web/execution.go:45-90`、`cmd/web/v3_handlers.go:1377-1389`）。
- **运行审计**：`auto_runs` 记录每轮 `trigger/status/summary/decisions_json/trades_json/rejects_json/error/耗时/租约所有者`；`auto_runtime` 更新 `last_run_at/next_run_at/day_trades/day_amount/day_pnl/consecutive_losses`；`audit_logs` 记录 `AI快速退出`、执行决策等；`ai_trace` 记录 LLM 模型、耗时、token、降级原因（`cmd/web/v3_handlers.go:1278-1454`、`pkg/autopilot/controller.go:285-319`）。
- **影子组合**：策略草案/实际执行都会同步到该策略的影子组合（`runShadow`），用于评估策略超额，不触碰真实账户（`pkg/loop/loop.go:492-495,1128,1224-1232`）。
- **交易日志**：卖出成交写 `trade_journal`（入场价、退出原因、MFE/MAE、持有天数、盈亏、结果），供周度复盘与策略晋级统计（`pkg/loop/loop.go:1142-1213`）。
- **盘前计划标记**：主轮有成交且存在盘前计划 → `MarkPreopenPlanExecuted(plan.ID)`（`cmd/web/v3_handlers.go:1415-1421`）。

---

## 8. 当前运行现场核实

> 数据来源：`config.json`（mtime 2026-12-14 17:45:53）、`data/aiguling.db` 只读快照（21:30:24 与 21:50:08 两轮，SQLite backup API，`integrity_check=ok`）、`logs/web_7.14.0.err.log`（21:25–21:43 的 PID 34032 窗口；重启截断后为 22:05:56 起的 PID 16224 窗口，另以 21:52–21:56 读取记录为准）、进程/端口/HTTP/`config SHA` 探测（21:25–22:32）。DB 查询全程使用快照副本，未写生产库；密码/密钥/token 均已脱敏。

### 8.1 生效配置与现场

| 项目 | 现场值 | 备注 |
|---|---|---|
| 进程/端口 | **当前 PID 16224**；22:05:56 启动；`web2_v7.14.0.exe` 22:05:55 构建，SHA-256 `0BA2FF1D…`；8800/8900 正常。分析窗口早期为 PID 34032（21:25:49 构建，SHA-256 `E8CD95CA…`）；外部守护于 22:02:43、22:05:56 两次重建重启 | `/api/health` 200（22:10）；22:05:56 起日志包含启动恢复与盘前分析 |
| 市场状态 | **bear**（指数 3991 一带，宽度弱） | 策略日志 21:26/21:40、22:09 `行情=bear 池=119 有K线=119 评分候选=52 动作=0`；买入全停 |
| 当前策略 | `ai.strategy=swing_v1` | 日志 `插件=swing_v1` |
| 全局 AI 配置 | `auto_execute.enabled=true, interval_minutes=15, trading_days_only=true`；`advice.enabled=true, interval=30, ttl=30, max_pending=20, preopen=true`；`llm.enabled=false, allow_user_override=true`；`execution.slippage_bps=5, max_participation_pct=0.01`；`game.min_positions=5, max_positions=10, max_single_weight=0.25, enforce_min_positions=true` | `config.json` 实际值；与源码默认值的差异见 §9.1 |
| 配置持久化 | `config.json` 持有生效配置；`admin_config_versions` 仅保存“保存/恢复/回滚前快照”（最新 version 10，2026-12-08）；管理员保存会写 `config.json` 并 `applyRuntimeConfig` 热更新 | 不存在“DB 生效配置覆盖 JSON”的机制；DB 中的版本表是回滚快照/审计（`cmd/web/main.go:1767-1805`、`pkg/config/config.go:371-418`、`pkg/store/admin_v46_store.go:1327-1346`） |
| 运行模式 | 13 名会员中：uid=9 `auto`；其余 12 名 `advise`；管理员 1 名不参与 | `user_llm.mode`；全部会员 `risk_level=balanced` |
| AI 自主运行态 | 仅 uid=9：`auto_runtime.status=armed`；`last_run_at=2026-12-15 14:50:33`；`next_run_at=14:55:33`；`day_trades=4`；`day_amount=22,951`；`day_pnl≈−283`；`consecutive_losses=0`；`paused_until=null` | `auto_runtime` 表（21:50 快照）；21:25:50 与 22:05:56 日志均有 `[autopilot] 用户9 启动恢复 status=armed next_run=...`（`resume_on_restart=true` 生效） |
| LLM 实际启用 | 平台：否（启用人数 0，无平台消费）。用户自接：仅 uid=9（anthropic / `deepseek-v4.1-flash` / budget=999 / web_search=1）；`llm_daily_spend(user:9)=$1.1813`（21:30 快照）→ `$1.1974`（21:41:30 快照）；`llm_daily_spend` 无平台记录 | 这解释了 `llm.enabled=false` 但日志仍有 `[LLM] 用户9 使用盘前计划…`：用户自接模型覆盖（`pkg/engine/manager.go:332-363`、`pkg/loop/loop.go:336-342`）。12-15 全天 `ai_traces` 96 次、降级 18 次（18.8%）、平均延迟 65.5s；错误含 403/429/JSON 解析失败/90s 超时 |

### 8.2 当日实际运行时间线（摘要）

- **交易时段（当日更早进程/更早构建，约 09:30–14:50；仅作历史运行样例）**：
  - 09:30、09:45、10:32、10:47、11:03、11:19、13:00、13:16、13:31、13:47、14:03、14:19、14:34、14:49 等轮：`bear` 下无买卖决策 → `skipped`（summary“无通过授权的决策”；`decisions_json=null`、`rejects_json=[]`，两者 JSON 文本长度分别为 4 与 2）。这说明摘要文案易误解：**实际是本轮策略没有产生任何决策**，不是授权把候选全拒了。注：`auto_runs.rejects_json` 只收集**授权层**拒绝，预览阶段风控闸门的拒绝不在该字段；这些轮日志显示“动作=0”，可确认为无策略动作。
  - 10:00:16 轮：`sideways`，策略草案 3 笔买入，其中 `sz002570`、`sh603883` 被授权层以“买入后单票权重将超过授权上限 10%”拒绝（不缩量）；最终通过 1 笔 `sh603051` 鹿山新材 200 股 @28.50，10:01:24 成交；`auto_runs.id=16 success 市场=sideways 决策=1 成交=1`，`rejects_json` 含上述 2 笔。
  - 10:16:16 轮：`sideways`，策略草案 4 笔买入，其中 `sz002570` 同样因 10% 单票授权上限被拒；其余 3 笔成交：`sh603179` 新泉股份 100 @48.50、`sh603662` 柯力传感 100 @61.72、`sh603667` 五洲新春 100 @62.29（10:17:08）；`id=17 success 决策=3 成交=3`。这直接说明：**策略按 18% 单票/风险预算算出的较大买单，在 uid=9 的 10% 单票授权下会被拒绝，而不是自动缩量**。
  - 10:17:16：快速退出线程卖出 `sh601318` 中国平安 100 股 @54.24（“动能衰竭：持有3日仍亏损且跌破MA10，短线逻辑失效”），源 `ai_auto`/`actor=ai_auto`/策略 `swing_v1`；审计 `AI快速退出 链路=T9-20261215-101716.110374 成交=1`。这是“20 秒快速退出”在运行中独立生效的直接证据。
  - 14:49:29 轮（run 29）：策略动作 0；LLM 在 14:50:33 的复核中提出 2 笔提前退出（`sh603667`、`sh603662` 各 100 股），但两者均为 12-15 当日买入，被 T+1 硬闸门拒绝（`pkg/risk/gate.go:182-198`），`passed` 为空 → `skipped`。该 T+1 拒单未落入 `auto_runs.rejects_json`（只记授权拒绝）或 `decision_records`（decisions 为空即返回），由 `ai_traces.id=295 raw_json` + 持仓 `today_buy_shares>0` + 闸门代码交叉推断；这是“无通过授权的决策”文案误导的又一实例。`FinishRun` 在 14:50:33 写 `NextRunAt=14:55:33` 与 `last_run_at`；随后收盘。
- **收盘后（非交易时段，只做盘前分析、不成交）**：
  - **21:25:50–22:01（PID 34032，21:25:49 构建）**：21:25:50 启动恢复 uid=9 armed；21:26:03 盘前分析 `行情=bear 池=119 有K线=119 评分候选=52 动作=0`，`[LLM] 用户9 使用盘前计划 2 条作为本轮复核条件`；21:27:29 保存盘前计划 266（3 条，均为 LLM 提前退出卖单：`sh603667` 100 股、`sh603051` 200 股、`sh603662` 100 股；`executed=0`）；21:40:55 下一轮复用这 3 条；21:42:25 LLM 调用 `Post https://opencode.ai/.../v1/messages: context deadline exceeded`（约 90 秒），降级纯量化草案 → bear 无退出信号 → 21:42:25 盘前计划 267 生成 0 条（`decisions_json=null`）。21:55:55 开始新一轮盘前分析，未完成即遇重启。
  - **22:02:43 与 22:05:56 外部守护两次重建重启**（PID 27080 → 16224）；当前实例为 PID 16224 / 22:05:55 构建 / SHA-256 `0BA2FF1D…`，22:05:56 启动，日志重新从 22:05:56 起写；22:32 复核进程与二进制未变。日志含 `[autopilot] 用户9 启动恢复 status=armed next_run=...`、`[engine] 用户9 风险档=balanced 缩放=1.00 最低分=54 时间止损=10日`；22:09:56 uid=9 盘前策略 `行情=bear 池=119 有K线=119 评分候选=52 动作=0`；**22:11:04 `[盘前分析] 用户9 市场=bear 生成3条 已存储，等待开盘`**（当前实例已正确纳入 uid=9 调度，LLM 复核约 68 秒完成）；22:26:07 下一轮盘前分析复用 3 条计划，**22:27:26 生成 3 条**（LLM 复核约 79 秒）。截至 22:32 新进程尚无新的 `auto_runs`/成交（非交易时段不会成交）。
  - 盘前期间其余会员（advise）建议陆续生成，多数 `bear` 下 0 条；uid=2 有 6 条 pending 的盘前卖单建议（21:23 生成，来自其持仓策略退出/LLM 复核，等待用户确认；建议 30 分钟有效）。这些建议**不会自动成交**。

### 8.3 uid=9 持仓与“为何 LLM 建议卖出”

uid=9 当前 7 只持仓（成本/现价来自 DB 快照，12-15 收盘口径）：招商银行 200@42.78、长江电力 300@30.48、五粮液 100@76.90、鹿山新材 200@28.50、新泉股份 100@48.50、柯力传感 100@61.72、五洲新春 100@62.29；其中 4 只为 12-15 当日买入（T+1 锁定），3 只为 12-09 买入。按 21:27 盘前 LLM 复核上下文：持仓市值约 48,743 元、占总资产约 **48.6%**，高于 bear 状态 35% 的“总仓位上限”，但策略在空头仅“暂停新开仓”，**不会强制减仓**；LLM（用户自接模型 + 联网检索）基于以下证据建议提前退出 3 只（`sh603667`、`sh603051`、`sh603662`）：

- bear 市场 + 持仓占比 48.6% 超 35% 上限；策略候选 10 只建议股数全为 0，无买入可批准；
- 五洲新春 12-15 冲高 66.85 回落收 61.58（长上影，成交较前日约 1.85 倍，RSI 78、20 日 +33.9%）；
- 柯力传感连续两日冲高回落（64.7/64.3 未破）、RSI 66.9、20 日 +25.8%；鹿山新材 RSI 70.8、20 日 +28.7%、量能萎缩，草案止损距现价约 −15%；
- 保留新泉股份（+6.1%、放量走强/收于高位）、长江电力、五粮液、招商银行（贴近草案止损 41.62，按止损纪律管理），并注明 T+1：三只均需下一交易日才能卖。
- 这些卖单**尚未成交**（盘前计划 `executed=0`）；下一交易日开盘后的新一轮决策会重新计算策略 + LLM 复核，并受 T+1（届时已解锁）、跌停、持仓下限豁免、授权与闸门约束。当前实例（22:05:55 构建）在 22:11:04、22:27:26 又各生成 3 条盘前计划，同样需下一交易日复核。

> 启发：当前 AI 自主的“空头 35% 上限”不是一个自动降仓规则；它是策略层的买入上限，加上 LLM 复核可引用的仓位合理性证据。是否在 bear 中主动降仓，取决于 LLM 的证据判断与复核建议；如果用户没有可用的 LLM（或 LLM 复核失败），策略只会在预设的止损/止盈/时间/趋势/动能条件触发时退出，不会因为“仓位超过 35%”而卖出。当前现场正好把这两种情况都展示出来了（21:27 LLM 有输出→建议 3 笔退出；21:42 LLM 超时→纯规则 0 条）。

### 8.4 现场核实到的不确定/需留意点

1. **并行优化与运行实例切换**：分析期间源码被另一任务改写（21:41 后），外部守护于 22:02:43、22:05:56 两次重建重启；当前实例为 22:05:55 构建（PID 16224，SHA-256 `0BA2FF1D…`）。规则核心文件未变，当前实例已复核启动恢复与盘前调度；若交付后再次重建，建议复核调度/预算/观测细节，并核对二进制 SHA-256 是否仍为 `0BA2FF1D…`。
2. **盘前计划与开盘成交不保证一一对应**：`preopen_plans` 只是“计划 + 下一轮 LLM 上下文”，不是挂单/条件单；21:27 计划的 3 笔卖单需在下一交易日由新一轮 `Preview` 重新产生才会执行。
3. **10:00–14:50 样本来自当日更早进程/更早构建**：当日日志显示多个版本先后运行（7.10.0→7.14.0），因此这批 `auto_runs`/成交只能作为历史运行样例，不能当作当前构建的逐条行为证据；规则核心文件未变。21:25 起的 PID 34032 与 22:05:56 起的当前 PID 16224 均处于非交易时段，没有新的成交样本。
4. **LLM 可用性不是 100%**：12-15 全天 `ai_traces` 96 次、降级 18 次（18.8%）、平均延迟 65.5s，错误含 403（模型无权限）、429（过载）、JSON 解析失败、90 秒超时；现场 `retry` 有效值为 0（瞬时错误不重试）；`llm_fallback=rules` 是当前 uid=9 的选择（若改为 `pause`，LLM 失败会暂停自动运行）。21:55/22:11 当前实例的两轮复核已正常完成（约 65–68 秒）。
5. **前视/计算口径**：持有天数按**自然日**（`now.Sub(BuyDate)/24h`）而非交易日；ATR/风险单位每轮重算，旧止损/目标价随 ATR 漂移；这些与常见“按交易日/固定百分比”的直觉不同。
6. **示例与边界**：`partialShares` 对 <200 股不拆卖；部分成交时阶段不推进、同阶段可能重复触发；动能衰竭原因文本不含下限豁免关键词；`auto_execute.enabled=false` 时手动 `/api/me/run-auto` 不检查该全局开关。以上为静态代码推断，未构造实盘用例验证，已在 §9.3 列出。
7. **run 29 的 T+1 拦截是交叉推断**：`auto_runs`/`decision_records` 不记录闸门级拒绝；推断链为 `ai_traces.id=295 raw_json` 的 2 条 `sell` + 两只持仓 `today_buy_date=2026-12-15`、`today_buy_shares>0` + `gate.go:182-198` T+1 规则 + run 29 `decisions_json=null`。若需铁证，需在隔离环境复现或为闸门拒单补留痕。

---

## 9. 配置与文档不一致清单（重要）

### 9.1 配置与文档不一致清单（重要）

| # | 现象 | 代码/现场事实 | 影响 | 证据 |
|---|---|---|---|---|
| 1 | 配置中心/文档里的 `ai.*` 默认值或提示仍是旧版（如“默认 2.2 ATR / 3.0 移动 / 2.5R / 50% / 60 日 / 45 秒”“默认 0.30 行业”） | 当前 `swing_v1` 插件 `Apply` 把 `ATRStopMult=1.6、ATRTrailMult=1.8、TakeProfitR=2.8、PartialTakePct=0.4、TimeStopDays=10、FastExitSeconds=20、MinScore=54、RiskPerTradePct=0.012、MaxSectorWeight=0.34、MaxSectorCount=3、MaxSingleWeight=0.18、MaxPositions=10、MinCashPct=0.03、MaxPortfolioHeat=0.08 等硬编码覆盖`（`strategyParams` 映射的 `game.max_positions/max_single_weight` 同样被覆盖） | **管理员修改这些 `ai.*` 字段对默认 `swing_v1` 的选股/止损/止盈/仓位多数不生效**；对 `swing_v1` 真正有效的是：`ai.strategy`（选插件）、`ai.fast_exit_seconds`（调度，热改需重启）、`execution.max_participation_pct`（策略流动性与参与率）、`execution.slippage_bps`（撮合）、`game.min_positions/enforce_min_positions`（闸门下限）、`game.max_positions/max_single_weight`（闸门买入上限，超出拒单而非缩量）、授权/风险档 `RiskScale`、LLM 配置等 | `pkg/strategy/plugins.go:132-161`、`pkg/loop/loop.go:560-581,627-670`、`cmd/web/admin_page.go:1991-2008` |
| 2 | README v7.7.1/文档称：风险档 conservative 入选分 +4、时间止损收紧 8 日；aggressive 入选分 −3、时间止损 +2 日；引擎日志也打印调整后分数/天数 | `ApplyRiskLevel` 确实设置 `MinCandidateScore/TimeStopDays`，但随后 `swingPlugin.Apply` 把 `MinScore=54`、`TimeStopDays=10` 重置；风险档实际只通过 `RiskScale` 影响 `RiskPerTradePct / MaxSingleWeight / MaxPortfolioHeat` | 对 `swing_v1` 用户，保守/进取档**不会改变入选分数与时间止损**；日志“最低分/时间止损”与生效值不一致（当前用户全 balanced 无差异） | `pkg/config/config.go:278-308`、`pkg/strategy/plugins.go:132-161`、`pkg/loop/loop.go:565-581`、`pkg/engine/manager.go:184-188` |
| 3 | 授权弹窗有“止损%/止盈%”输入 | `Mandate.StopLossPct/TakeProfitPct` 只参与默认值/校验/展示/摘要，未被任何决策或风控代码读取 | 填了也不生效；实际由 ATR 止损与 R 止盈控制 | `pkg/model/autopilot.go:16-17`、`pkg/autopilot/mandate.go:25-26,59-64,119-120`、`cmd/web/page_v3.go:6053-6054` |
| 4 | 授权 `interval_minutes` 默认 30，用户可设 5；FinishRun 按授权算 NextRunAt | 自动调度还受全局 `auto_execute.interval_minutes=15` 与 `lastAuto` 检查约束；现场 uid=9 授权 5 分钟但实际约 15–16 分钟/轮 | 用户设更短间隔不会提速；全局值更大时以全局为准 | `pkg/autopilot/controller.go:308-317`、`cmd/web/v3_handlers.go:1059-1102`、DB `auto_runs` 时间 |
| 5 | README 称“配置中心 46 项实际生效配置”/“最低分/时间止损” | 对 `swing_v1` 至少 10 项 `ai.*` 被插件覆盖；`ai.strategy`、`ai.fast_exit_seconds`、`execution.*` 等有限项有效 | 调参可能无效果；建议在 UI 标注“swing_v1 固定参数”或让插件读取配置 | 同 #1/#2 |
| 6 | 文档/README 写“0.4 分批止盈比例/三段 30%/30%/剩余” | `partial_take_pct=0.4` 被插件写为 0.4，但 `holdingPlan` 实际用 `FirstTakePct=0.3`、`SecondTakePct=0.3`；`PartialTakePct` 仅出现在 `Summary` 文案中（“2.8R 分批卖出 40%”），`Summary` 还写“跌破 MA60 且 MA20 下穿 MA60 时趋势退出”，漏了 `R<0.2` 且不是时点“下穿”判断 | 实际分段为 30%+30%+剩余；策略摘要兜底文案可能误导 | `pkg/strategy/strategy.go:703-722,1299-1300`、`pkg/strategy/plugins.go:132-161` |
| 7 | 文档“持仓数必须在 5–10 支之间；常规卖出不得使持仓低于下限” | 下限只拦无豁免关键词的整仓清仓；策略退出与 LLM 提前退出（含“退出”）均豁免；现场盘前计划可从 7 只减到 4 只 | 5 只不是 AI 退出硬地板；买入侧也不强制补到 5 只 | `pkg/risk/gate.go:206-215`、`cmd/web/v3_handlers.go`、`decision_logs` 20:38/21:27 计划 |
| 8 | README v7.7.0 写“四类短线机会/趋势启动、放量突破、强势回踩、量价脉冲” | 实际为“趋势前提 + 四选一 OR 条件”，评分标签 6 种（含超跌反弹、平台突破），且有“趋势启动”默认标签 | 对理解选股条件有偏差；以 §4.3/4.4 为准 | `pkg/strategy/strategy.go:870-885,957-985` |
| 9 | 文档说“空头总仓位上限 35%” | 35% 仅是策略买入模拟上限；空头本就跳过全部买入；不会强制减仓至 35%。现场 48.6% 超上限，策略仍只等退出信号/LLM 判断 | 空头不等于自动降仓 | `pkg/strategy/strategy.go:461,514-520,614-616`、`decision_logs` 21:27 |
| 10 | README 写“LLM 只批准/否决/排雷” | 代码还支持 LLM 对持仓输出 `sell` 提前**整仓**退出（策略草案卖出不可否决）；现场 20:38–21:27 盘前计划正是 LLM 提前退出 | 实际 LLM 对持仓退出有较强影响力（可把 7 只卖到 4 只） | `pkg/loop/loop.go:690-745`、`pkg/llmagent/agent.go:178-193`、`decision_logs` 20:38/20:53/21:27 |
| 11 | 盘前计划摘要显示“无通过授权的决策” | 最近 14:xx skipped 的 decisions_json=null/rejects=[]：多数是 bear 下策略无动作；**run 29 则是策略无动作 + LLM 提议卖 603667/603662 被 T+1 硬闸门拦下**（交叉推断，见 §8.2）。代码对 `len(blocked)==0` 一律用同一文案；且 `rejects_json` 只收集授权层拒绝，预览期闸门拒绝不在此字段 | 观察 `auto_runs` 时不要把 skipped 当作“授权拦截”；需结合日志“动作=0”、`ai_traces`、decisions/rejects 与 decision_records 判断 | `cmd/web/v3_handlers.go:1278-1454`（运行构建对应 `autoExecuteUserWithSlot` 末段）、`ai_traces.id=295`、DB `auto_runs` |
| 12 | 用户设置“自接模型”后，平台 LLM 关闭仍出现 `[LLM]` 日志 | `engine.clients` 在 `allow_user_override` 且用户配置齐全时优先用用户客户端；`Loop.ConfigureAI` 将 `llmCfg.Enabled=true` | 平台关闭只影响没有自接模型的用户；现场 uid=9 自接模型在工作 | `pkg/engine/manager.go:332-363`、`pkg/loop/loop.go:324-346`、现场日志 |
| 13 | 文档默认参数与 `DefaultConfig`/现场 config 有差异（如 FastExitSeconds 默认 30/45 vs 现场 20；MaxPositions 默认 8 vs 现场 10；Retry 默认 1 vs 现场有效 0；MaxToolRounds 默认 6 vs 现场有效 8） | `config.Load` 只补齐部分 LLM 字段；`config.json` 缺 `retry/max_tool_rounds` 时保留零值，代码对零值走自身兜底（Retry→attempts=1；MaxToolRounds→8） | 现场行为以本文 §3/§6 为准；`DefaultConfig` 仅在显式“恢复默认配置”后才会写到 config.json | `pkg/config/config.go:371-402`、`pkg/loop/loop.go:784-787`、`pkg/llmagent/agent.go:110-113` |

### 9.2 与旧文档对照说明

- `docs/V7.7.0_SHORT_TERM_STRATEGY.md` 的多数数值与当前 `swing_v1` 插件一致（1.6 ATR、0.7R 保本、0.9R 移动、1.0/1.8/2.8R、10 日时间止损、20 秒快速退出、单笔 1.2%/在险 8%/单票 18%/行业 34%/3 只、最低现金 3%、流动性 1%），可作背景阅读；但该文档部分表述与当前实现有偏差（如“四类机会”口径、持仓下限不是硬地板、风险档调整被覆盖、`PartialTakePct=0.4` 与实际 30%/30% 的文案差异等），以本报告代码证据为准。
- README 的“v7.11.0 用户端安全与正确性修复”“v7.7.0 短线决策升级”等条目中，与 AI 自主相关的参数/流程多数与当前代码一致；涉及风险档、LLM 边界、候选形态及持仓下限的具体数字存在上述偏差。

### 9.3 代码边界与潜在小问题（静态推断，未实测）

以下不是主规则，但阅读/运维时值得知道：

1. **动能衰竭 + 持仓 ≤5**：其 reason 不含下限豁免关键词（止损/清仓/止盈/时间/破位/退出），若此时整仓卖出，会被持仓下限拒绝；其他策略退出与 LLM 退出均带豁免词（`pkg/strategy/strategy.go:739-745`、`pkg/risk/gate.go:208-214`）。
2. **分段止盈部分成交**：阶段仅在 `FilledShares ≥ d.Shares` 时推进；若首段只部分成交，下一轮仍处于 stage 0，可能再次生成首段卖出；且部分成交余单可能留在委托簿，存在重复/超卖的边界风险（需极端低成交量或大仓位才触发；当前用户仓位多为 100–200 股，基本不会出现）。
3. **市价单部分成交余单**：`processPendingOrder` 中非条件单要求 `marketable(side, price, LimitPrice)`，而市价单 `LimitPrice=0`，`marketable` 返回 false → 市价单部分成交后的余量不会被 Worker 继续撮合，通常作为 pending 冻结直到收盘过期（`pkg/order/service.go:619-696,1102-1110`）。实际策略订单金额通常远小于当日成交额 1%，极少部分成交。
4. **快速退出留痕/统计缺口**：`FastExit` 直接走 `Loop.Execute`，不经过 `autoExecuteUserWithSlot`，因此不更新 `DayTrades/DayAmount`、不写 `decision_logs`/`decision_records`/证据链，只产生成交（`trades`/`trade_journal`）、影子组合与“AI快速退出”审计；只产生卖出，卖出不受日笔数/金额约束（授权对卖出放行），影响主要是统计与复盘口径（当天 `day_trades=4` 不含快速退出的 1 笔卖出）。
5. **手动“立即执行”绕过全局 `auto_execute.enabled`，且响应恒为 ok**：`handleRunAuto` 未检查该开关；若管理员关闭全局自动执行但用户仍 `auto+armed`，定时/快速退出停止，手动按钮仍可执行一轮（受 30 秒限流、交易时段、授权与闸门约束）。另外该接口在调用返回后固定返回 `{"ok":true,"trades":<成交增量>}`，即使本轮被跳过/被拒/预览失败也不会返回错误；前端需以成交数与摘要为准。是否视为缺陷需产品确认。
6. **暂停/停止后无自动止损**：见 §3.2，不重复；用户应知悉暂停不等于“只停买入、保留自动止损”，而是所有自动动作（含快速退出）都停止。
7. **`preopenTick` 未检查 `NextRunAt`**：盘前仅按全局 15 分钟节流；授权间隔 <15 或 >15 时盘前节流仍以全局为准（交易时段还额外受 `NextRunAt` 约束）。
8. **`autoTick` 的 `lastAuto` 内存态**：进程重启后重置；重启后首轮可能因 `NextRunAt` 已过而立即运行（当前 uid=9 在 14:55:33 已过，若在交易时段重启会立即补跑一轮，需结合 `resume_on_restart`）。非交易时段重启只做盘前分析。
9. **LLM 的 `retry` 现场为 0**：`config.json` 无 `retry` 字段且 `config.Load` 不补默认值；默认值 1 只在“恢复默认配置”后写入。若希望瞬时故障重试，需要在配置中显式加 `"retry": 1`（或代码修正配置加载）。当前现场已因此出现一次超时直接降级（21:40）。
10. **`MaxToolRounds` 现场为 8**（默认 6 被 JSON 零值绕过）；不构成风险，但与默认文档描述不同。
11. **`strategyParamsFor`（6R 风险单位）与策略层止损口径**：6R 用 `ATRStopMult=1.6` 且 `StopDistancePercent` 以 `DefaultConfig.MaxATRPct=0.10` 封顶，而策略层 `portfolioHeat` 直接用 `1.6×ATR`（无 10% 封顶）并在 2.5% 处设下限；两者在极高波动/极低波动标的上可能有小差异（闸门可能比策略更早/更晚拦截）。
12. **`auto_runs` 记录口径**：`summary`“无通过授权的决策”用于所有 `blocked` 为空的场景；`rejects_json` 仅收集授权层拒绝（`allRejects = mandateRejects`），预览期闸门拒绝只在 `lastRejects`/证据记录中；`decisions_json` 在 success 分支记录 `blocked`（授权后），在 skipped 分支记录原始 `decisions`（授权前）。建议统一并区分“无决策/全部被授权拒绝/全部被闸门拒绝”，便于运营复盘。
13. **快速退出与冷却/热更新**：`fastExitTick` 只检查 `mode=auto`、账号 active、`runtime=armed`、`auto_execute.enabled`、交易时段，不检查 `PausedUntil`（连续亏损冷却）与 `NextRunAt`；因此冷却期内主轮跳过但快速退出仍可执行策略退出。`autoFastExitLoop` 的 ticker 周期只在启动时读取，热改 `ai.fast_exit_seconds` 需重启进程才生效。快速退出成交也不计入 `day_trades/day_amount`（见 #4）。
14. **退出指标使用原始日线**：`holdingPlan` 的输入指标是 `Compute(bars[pos.Code])`（未用 `withQuote` 覆盖最后一根日线），而候选评分使用 `Compute(withQuote(...))`；因此 ATR/MA5/10/20/60 与趋势/动能判断来自日线数据（现价 `q.Price` 只参与价格比较、R 与止损触发）。日线是否已含当日未收盘 bar 取决于数据源/同步时点（日线同步 15:30），精确触发时点可能存在口径差异。
15. **行情留痕口径可能不一致**：`Loop.preview` 返回给调度/日志/`auto_runs.summary` 的 `state` 来自 `prov.detectMarket()`（只用核心池 15 只的宽度），而策略实际动作使用 `plan.Regime`（`buildPlan` 用候选+持仓宽口径再次 `regime.Detect`）；两者在核心池与全市场宽度背离时可能不同。`auto_runs.summary`/`[自动执行] 市场=` 未必等于策略决策时真正使用的 regime；复盘应以策略日志的 `行情=` 与决策证据为准（`pkg/loop/loop.go:450-496,558-600`、`pkg/loop/provider.go:197-208`）。
16. **成交后 `afterEquity` 使用执行前账户快照**：`autoExecuteUserWithSlot` 用 `acct := l.AccountCopy()`（预测/执行前）搭配成交后的行情计算 `afterEquity`，再更新 `DayPnl` 与 `ConsecutiveLosses`，未反映本轮成交后的现金/持仓变化（促销费、已实现盈亏、换仓结构）。下一轮开始时 `DayPnl` 会按最新账户权益重算，但“连续 3 轮净值下降→冷却”的判定当轮使用的是旧账户+新行情；建议用成交后的最新账户快照计算并补单测（`cmd/web/v3_handlers.go:1422-1449`、静态推断）。
17. **HTTP `WriteTimeout=60s` 与 LLM 90s 预算/实测 65–79s 延迟不匹配**：`/api/preview` 与 `/api/me/run-auto` 在请求内同步跑 LLM 复核；现场 LLM 平均 65.5s，当前实例 22:09:56→22:11:04 约 68s、22:26:07→22:27:26 约 79s，若超过 60s，服务端可能已无法写出响应，而客户端 `fetch` 默认等待更久；手动执行的后端逻辑是否已执行需以成交/决策记录为准。定时自主轮与盘前分析在后台 goroutine 中运行，不受该写超时影响。建议延长这两个接口路径的写超时或改为异步任务+轮询（`cmd/web/main.go:495-501`、`cmd/web/v3_handlers.go:1632-1658`、`cmd/web/main.go:1390-1472`）。
18. **LLM 提前退出可携带 `order_type/limit_price`**：复核提示词未要求这两个字段，但 `decisionsFromJSON` 会解析它们，`mergeStrategyReview` 追加 `sell` 时保留；若模型输出 `order_type=limit` 且 `limit_price>0`，该提前退出会变成限价单（未触价则挂单/过期），而策略自身卖出始终市价。当前现场所有决策均为市价（无 `order_type` 字段）；建议复核场景强制清空这两个字段，避免模型无意改变退出成交方式。
19. **`autoTick` 的 `lastAuto` 内存态在冷却/恢复后的调度窗口**：`lastAuto` 仅在真正发起定时轮时写入；暂停/冷却结束后若 `lastAuto` 仍在 15 分钟内会再等下一个窗口。属轻微延迟，不影响规则正确性；可接受。

---

## 10. 证据索引

### 10.1 核心代码

| 文件 | 关键函数/行 | 本报告用途 |
|---|---|---|
| `pkg/strategy/strategy.go` | `DefaultConfig:69-100`、`normalized:102-192`、`AnalyzeAt/analyzeAt:431-637`、`holdingPlan:639-749`、`partialShares:751-765`、`rankCandidates:784-833`、`kindEligible:836-898`、`scoreByKind:901-1009`、`portfolioHeat:1011-1027`、`sizePosition:1029-1050`、`Plan.Decisions:1189-1214`、`Brief:1216-1249`、`Summary:1251-1307` | 选股/评分/仓位/退出主逻辑 |
| `pkg/strategy/plugins.go` | `swingPlugin.Apply:132-161`；`ResolvePlugin:~196-208` | `swing_v1` 生效参数与覆盖 |
| `pkg/regime/regime.go` | `Detect:73-150`、`ExposureCap:48-57`、`RiskFactor:60-66` | 市场状态与仓位上限 |
| `pkg/loop/loop.go` | `preview:428-497`、`buildPlan:503-608`、`strategyParams:627-670`、`mergeStrategyReview:693-745`、`llmDecisions:749-840`、`boughtToday:856-865`、`FastExit:869-890`、`urgentExitDecisions:894-910`、`partialTakeStage:913-922`、`Execute:925-966`、`executeViaOrders:968-1130`、`recordJournal:1142-1213` | 一轮决策/LLM 合并/快速退出/执行 |
| `pkg/loop/provider.go` | `Universe:53-83`、`Bars:102-108`、`detectMarket:197-208` | 候选与数据源 |
| `pkg/autopilot/controller.go` | `SaveMandate:77-108`、`Arm:111-133`、`Pause:135-150`、`Resume:152-175`、`Stop:177-190`、`Takeover:192-195`、`Recover:197-233`、`BeginRun:251-282`、`FinishRun:284-319` | 状态机/运行锁 |
| `pkg/autopilot/guard.go` | `CheckRuntime:13-42`、`FilterDecisions:44-162` | 授权硬边界 |
| `pkg/autopilot/mandate.go` | `DefaultMandate:14-34`、`Normalize:37-77`、`Validate:80-103`、`Summary:106-129` | 授权默认/校验 |
| `pkg/risk/gate.go` | `check:112-219`、`FilterPlan:226-230`、`filter:232-306` | 风控闸门 |
| `pkg/risk/portfolio.go` | `PortfolioLimitsFromConfig:34-49`、`checkPortfolio:155-250` | 组合层风控 |
| `pkg/llmagent/agent.go` | `buildTools:75-97`、`Run:100-166`、`systemPrompt:168-228`、`contextText:249-340`、`parseDecisions:418-465`、`decisionsFromJSON:513-533` | LLM 复核输入/输出/降级 |
| `pkg/order/service.go` | `Place:367-373`、`placeLocked:374-473`、`fill:711-806`、`validate:808-970`、`tick:554-602`、`processPendingOrder:619-696`、`effectiveAccountGroup:984-1011` | 订单网关/撮合/挂单 |
| `pkg/matching/matching.go` | 费用 `13-66`、`Buy:129-220`、`Sell:223-310`、`fillable:312-331`、`buyFillPrice/sellFillPrice:333-347`、`UpdatePrices:372-387` | 成交价/费用/参与率/T+1/涨跌停 |
| `pkg/config/config.go` | `DefaultConfig:225-274`、`ApplyRiskLevel:278-308`、`EffectiveExecution:311-323`、`EffectiveGame:326-357`、`Load:370-402`、`EffectivePool:420-433` | 默认配置↔现场差异 |
| `pkg/opportunity/scanner.go` | `DefaultCandidates:21`、`Scan:90-224`、`candidate:235-250` | 全市场候选池 |
| `pkg/advice/service.go` | `SaveDecisions:30-73`、`Preview:128-156`、`MarkPreview/TakePreview:158-181` | AI 建议队列/预览确认 |
| `pkg/model/autopilot.go`、`pkg/model/model.go` | Mandate/AutoRuntime/AutoRun；Position/Decision | 数据口径 |

### 10.2 Web 调度、接口与现场

| 文件 | 关键函数/行 | 本报告用途 |
|---|---|---|
| `cmd/web/v3_handlers.go` | `autoExecuteLoop:811-823`、`autoFastExitLoop:827-849`、`adviceLoop:852-864`、`adviceTick:896-995`、`fastExitTick:997-1057`、`autoTick:1059-1103`、`preopenTick:1106-1134`、`preopenAnalyzeUser:1137-1179`、`savePreopenPlan:1181-1212`、`priorPlan:1214-1221`、`resolveEligibilityFor:1257-1272`、`autoExecuteUserWithSlot:1278-1454`、`handleMeMode:368-409`、`handleMeLLM:301-365`、`handleRunAuto:1632-1658` | 调度/授权执行/现场证据 |
| `cmd/web/execution.go` | `executeDecisions:33-90`、`stopUserAutomation:107-130` | 统一执行/决策流水/审计 |
| `cmd/web/autopilot_handlers.go` | `handleMandate:16-42`、`handleAutopilot:45-96`、`handleAdvice:120-228` | 授权/状态/建议接口 |
| `cmd/web/main.go` | 启动装配与后台循环 `~240-356`、`loadAutoLoops:651-669`、路由清单 `~381-400`、`handlePreview:1390-1472`、`handleConfig:1767-1805` | 入口、配置热更新、应用装配 |
| `cmd/web/ai_opportunity.go` | `dynamicOpportunityUniverse:267-296` | 160 候选池与回退 |
| `cmd/web/risk_unit.go` | `strategyParamsFor:13-19`、`riskUnitCache.Get:51-88` | 6R 风险单位口径 |
| `cmd/web/page_v3.go` | `renderAutoStatus:5944-5975`、`armAuto/pauseAuto/resumeAuto/stopAuto/takeoverAuto:5984-6037`、`openMandate:6038-6065`、`saveMandate:6066-6082`、`setMode:6083-6111`、`askAI:6113-6141`、`runAuto:6143-6162` | 用户端入口与页面行为 |
| `pkg/engine/manager.go` | `For:161-235`、`clients:332-363`、`SetConfig:365-...` | 用户风险档/LLM 客户端/引擎生命周期 |
| `config.json` | `ai.*:24-45`、`market:46-49`、`llm:88-107`、`auto_execute:126-132`、`advice:133-139`、`game:154-163`、`execution:164-167` | 现场生效配置 |
| `logs/web_7.14.0.err.log` | 21:25:50–21:42:25（PID 34032 窗口，已因重启截断）与 22:05:56–22:11:52（当前 PID 16224 窗口）样例行 | 现场活动、LLM 超时降级、当前构建启动恢复与盘前调度 |
| DB 只读快照（21:30 / 21:50） | `users`、`user_llm`、`auto_mandates`、`auto_runtime`、`auto_runs`、`positions`、`trades`、`decision_logs`、`preopen_plans`、`ai_traces`、`llm_daily_spend`、`admin_config_versions`、`audit_logs`、`ai_advice` | 现场授权/持仓/成交/计划/LLM 消费/历史统计 |

### 10.3 本地分析留存（内部参考，不属于交付）

- 现场 DB 只读快照与逐项查询输出保留在 `reports/ai_autonomous_decision/`（gitignored）。
- 报告生成后，运行态可能继续变化；如需复核请核对 `data/aiguling.db`、`auto_runs`、`decision_logs` 与 `logs/web_7.14.0.err.log`（以及二进制 SHA-256 是否仍为 `0BA2FF1D…` / 进程 PID 是否仍为 16224）。

---

## 11. 未验证项与建议

### 11.1 未验证/覆盖边界

- 未做回测/实盘收益评估：本报告只回答“规则与流程是什么”，不评价该策略是否赚钱或优于其他策略。
- 未构造实盘/模拟用例验证所有边界组合（如部分成交+分段止盈、跌停+快速退出、持仓≤5时的动能衰竭、手动执行与全局关闭开关的交互）；这些列为静态代码推断（§9.3），建议用单元测试/隔离实例复现后再决定是否修复。
- 10:00–14:50 的成交样本由当日更早进程/更早构建产生；21:25 起的 PID 34032 与 22:05:56 起的当前 PID 16224 均在非交易时段运行、尚无新成交样本。本报告的“当前生效规则”以稳定未变的核心规则文件、现场 `config.json` 与当前运行构建（22:05:55，SHA-256 `0BA2FF1D…`）为准。
- 未展开其他策略插件（`trend_v1/breakout_v1/reversion_v1/event_v1/dividend_v1/defensive_v1`）与 `auto` 路由、影子推荐的逐项规则；当前现场固定 `swing_v1`，仅当管理员改动 `ai.strategy` 时才相关。
- 未逐条核对 AI 机会榜页面的独立 LLM 深析/展示逻辑（它使用同一 `opportunity.Scan` 与候选池，但不影响自主交易决策；自主交易只消费其候选代码 `dynamicOpportunityUniverse`）。
- 未对 LV/生产部署（反向代理、HTTPS、备份恢复）做验证；相关安全/运维见 `docs/DEPLOY.md` 与其他报告。

### 11.2 建议（按优先级）

**给产品/运维（避免误解）**

1. 在用户端 AI 自主页与授权弹窗明确：**暂停/停止/接管后不会继续自动止损**；要保留自动退出管理请保持 `armed`（必要时调长冷却/降低风险档）而不是暂停。
2. 在授权弹窗明确：`止损%/止盈%` 目前不生效；真正的止损止盈由 ATR/R 规则决定；若确需“固定百分比兜底”，应作为新功能实现并纳入策略/闸门，而不是仅存字段。
3. 在配置中心标注 `swing_v1` 的固定参数，或让 `swingPlugin.Apply` 保留管理员在配置中显式调整的 `ai.*`；否则调参（最低分、时间止损、ATR 倍数、单票、行业等）不会生效，且“引擎日志/文档默认值”会误导。
4. 统一“持仓下限”的口径：要么真正把 5 只设为 AI 退出的硬地板（并说明止损例外范围），要么在文案/授权中说明策略退出与 LLM 退出可跌破下限；同时把“动能衰竭”也加入豁免关键词，避免与同类的止损/破位退出行为不一致。
5. 修复 `auto_runs` 摘要：“无通过授权的决策”应区分“无买卖决策 / 全部被授权拒绝 / 全部被风控拒绝”，便于运营看懂 skipped 的真实原因。
6. 修正 `config.Load` 对 `llm.retry` / `llm.max_tool_rounds` 的缺省补齐（与 `DefaultConfig` 一致），或在 `config.json` 中显式写出；现场已经因此出现“超时无重试直接降级”（虽被 `llm_fallback=rules` 接住）。
7. 若希望“全局自动执行关闭”能彻底停止 AI 自主成交，建议 `handleRunAuto` 同时检查 `auto_execute.enabled`（当前手动入口绕过），或在文档中明示该行为。

**给研发（边界与健壮性）**

8. 处理分段止盈/部分成交：阶段推进按“已成交比例”或登记未完成阶段，避免同一阶段重复卖出；或改为下单后即推进阶段并记录在途余单，由执行层防超卖。
9. 关注 `preopenTick` 对全局/用户间隔的统一（当前盘前只按全局 15 分钟，而交易时段还受 `NextRunAt`）；并把盘前计划与开盘执行的关系在 UI 上写清“计划不保证执行”。
10. 6R 风险单位与策略层 ATR 止损口径统一（`StopDistancePercent` 10% 封顶 vs 策略无封顶；动态行业 vs 静态行业），避免极端波动票在两层被不同幅度拦截。
11. 对“空头 35% 上限”明确产品定位：若希望空头自动降仓，应写成策略规则（例如按超出比例减仓），而不是依赖 LLM 复核；若只作参考，应在 UI/文档中说明“空头暂停新开仓，不强制减仓”。

---

*报告完。生成时间：2026-12-15 21:25–22:34（北京时间）。*
