# AI股灵 用户端全面分析

- 审查对象：玩家端（`:8800`）页面、玩家接口，以及这些接口背后的用户侧业务链路
- 代码基线：v7.10.0（`cmd/web/main.go` 中 `appVersion = "7.10.0"`）
- 审查方式：静态代码审计 + 现有自动化测试；未对运行中的生产数据库执行写操作验证

## 0. 结论摘要

**总体判断：用户端的功能纵深和工程基础明显强于一般原型级项目，决策留痕、风控闸门、组合风控、证据回测、影子组合、数据源降级这些能力已形成闭环；但当前存在 3 个必须在多用户/公网部署前关闭的高风险问题，另有若干用户可感知的数据正确性与体验问题。现阶段适合作为“受控部署的内部验证版”，不适合直接对外公开注册使用。**

最需要先处理的问题：

1. **全局参数版本接口暴露给普通玩家。** `/api/risk/profiles` 在玩家端注册，任何普通玩家都能创建并激活全站生效的 AI 参数版本，且该路由没有管理员校验（F-01）。
2. **“停止/暂停 AI 自主”无法跨服务重启保持。** 当前启动逻辑会无视 `resume_on_restart` 和 `stopped` 状态，把有授权的用户直接强制恢复为 `armed`；而玩家界面的停止弹窗明确承诺“停止后不会自动恢复”（F-02）。
3. **遗留的 `/api/execute` 仍允许玩家构造决策并直接执行。** 该入口仅做风控闸门校验，不经过 AI 建议、采纳预览或自主授权约束，破坏了“交易只能由 AI 决策产生”的当前产品口径（F-03）。

建议的修复顺序：

| 顺序 | 事项 | 理由 |
|---|---|---|
| 1 | 收回 `/api/risk/profiles` 的玩家端访问权限 | 跨用户权限边界问题，影响全站参数 |
| 2 | 修正重启恢复状态机 | 自动交易安全，涉及用户明确停止后的资金行为 |
| 3 | 删除或重做 `/api/execute` | 决策来源可信性与榜单公平性 |
| 4 | 修复账户并发锁、LLM 预算、翻译崩溃 | 资金一致性、成本控制、用户功能可用性 |
| 5 | 恢复前端状态/定时器生命周期，补齐首页数据口径 | 跨账号状态污染与用户可见的数据错误 |
| 6 | 对齐文档和页面说明 | 目前 README、玩家手册与运行行为相互矛盾 |

---

## 1. 范围与方法

### 1.1 已读与已核对的范围

- 玩家端路由、双端口隔离与认证：`cmd/web/main.go`（含 `playerMux`、`adminMux`、`authGuardWith`、`handleLogin` 等）
- 玩家端页面与交互：`cmd/web/page_v3.go`（约 43 万字节、7029 行，HTML/CSS/JS 内联）、`cmd/web/market_page.go`、`cmd/web/ui_kit.go`、`cmd/web/page_loader.go`
- 玩家端接口实现：`handleMe`、`handleAdvice`、`handleMandate`、`handleAutopilot`、`handleInteract`、`handleProof`、`handleMarket`、`handleNews*`、`handleUserSources`、`handleRiskProfiles`、`handleExecute`、`handleFund/Withdraw` 等
- 用户侧业务内核：`pkg/autopilot`、`pkg/advice`、`pkg/loop`、`pkg/order`、`pkg/risk`、`pkg/eligibility`、`pkg/proof`、`pkg/shadow`、`pkg/backtest`、`pkg/llm`、`pkg/engine`、`pkg/arena`、`pkg/insight`、`pkg/news`、`pkg/store`
- 文档口径：`README.md`、`USER_GUIDE.md`、`docs/USER_GUIDE.md`、`docs/UI_STYLE_GUIDE.md`、各版本报告中的相关条款

规模参考：玩家端注册接口 64 条（含 3 个前缀路由），前端 JS 直接调用了约 50 条；仓库共有 93 个 `*_test.go` 文件、319 个 `Test*` 函数。

### 1.2 已执行的验证

| 验证项 | 命令 | 结果 |
|---|---|---|
| 全量单元测试 | `go test ./...` | 全部通过（`cmd/web` 及各 `pkg` 均通过，部分包无测试文件） |
| 静态检查 | `go vet ./...` | 无输出 |
| 编译 | `go build ./...` | 成功 |
| 运行中玩家端口 | `GET http://127.0.0.1:8800/` | 返回 200 |

### 1.3 未覆盖的范围

- 未做真实浏览器端到端测试（导航、点击、移动端与四套主题仅通过代码审查）；
- 未做并发压测，F-04（账户并发）属于锁关系静态分析结论，未经 `-race` 或故障注入复现；
- 未对运行中的 `data/aiguling.db` 执行注资、下单、改密、删除等写操作；
- 未实测公网部署、TLS、反向代理场景。

---

## 2. 用户端全貌

### 2.1 端口、认证与每请求用户视图

玩家端与管理端由同一进程提供，但使用完全独立的两套 `http.ServeMux`：

- 玩家端口：页面 `/`、登录/注册/会话、玩家令牌保护的 `/api/*`；
- 管理端口：`/admin` 与管理令牌保护的 `/api/admin/*`；
- Cookie：`agl_token`（玩家）与 `agl_admin_token`（管理），均 `HttpOnly` + `SameSite=Strict`；签发密钥分别为 `secret` 与 `secret+"-admin-scope"`；管理员在玩家端登录会被 403 拒绝；
- 玩家令牌校验包含用户状态与令牌版本（改密、禁用后旧令牌失效）；登录失败按账号计数，5 次锁定 15 分钟。

每次通过 `authGuard` 后，请求会获得一个应用副本：绑定该用户的 `Loop`、`UserStore`、账户、交易记录与 `eligibility.Scope`。玩家接口将资源访问限制在自身 `user_id` 下，这块结构总体是清晰的。

### 2.2 页面模块地图

导航固定为 11 个模块，全部为单页壳内的 `<section class="screen">`，切换不刷新页面：

| 导航 | 主要能力 | 主要数据/接口 | 当前评价 |
|---|---|---|---|
| 大厅 home | 资产总览、段位、任务、市场脉搏、涨跌分布、温度、资金流、资产曲线、现金与持仓、持仓雷达、天梯、行业/概念、AI 今日优选、AI 今日观点 | `/api/data`、`/api/ledger`、`/api/rank`、`/api/me/tasks`、`/api/market/overview`、`/api/market/sectors`、`/api/ai/opportunities`、`/api/advice` | 信息密度最高的驾驶舱；但存在“今日盈亏”口径错误、部分面板只在登录时加载、AI 观点不从服务端恢复的问题 |
| 行情 market | 指数、宽度、温度、行业/概念热力、全市场查询、多榜单、筛选、分页、四类策略雷达、个股检查器、F10 | `/api/market/overview`、`/api/market/rank`、`/api/market/sectors`、`/api/market/radar`、`/api/market/stock`、`/api/market/f10`、`/api/market/suggest` | 数据健康度展示最完整的一页：快照、来源、延迟、完整度、LIVE/收盘/陈旧标签都有，避免“假实时”；查询覆盖全市场但标注是否可交易 |
| 资讯 news | 5 个中文财经源聚合、7 板块、排序、自选优先、未读、站内正文、事件簇、独立频道、推荐、翻译、来源卡 | `/api/news`、`/api/news/article|read|translate` | 产品完整；但翻译在平台 OpenAI 兼容模型下会触发空指针，用户选择的“检索来源”完全未生效，来源偏好是硬过滤而非“优先” |
| 交易 trade | 只读行情与盘口、K 线、分钟线、AI 机会榜、股票查询、持仓/成交/委托/资讯/成就、盘口检查器、AI 建议 | `/api/data`、`/api/kline`、`/api/ai/opportunities`、`/api/orders`、`/api/advice`、`/api/trades`、`/api/preview` | 页面明确“买卖由 AI 决策执行”，与产品口径一致；但后端仍保留可绕过该口径的 `/api/execute`；AI 决策状态在刷新后丢失 |
| 持仓 portfolio | 持仓/成本/浮盈/仓位、组合风控（6R 在险、回撤熔断、权益峰值、最大行业）、持仓明细、资产构成、成交、归因、影子组合、策略回测 | `/api/portfolio` 相关接口、`/api/risk/portfolio`、`/api/attribution`、`/api/shadow`、`/api/strategies`、`/api/backtest/portfolio` | 能力最深的一页；“真实仓 vs 影子仓”分离清楚；但提现不扣在途冻结资金，账户写入与引擎并发存在锁风险 |
| AI | 建议/自主模式切换、自主授权、运行控制（启用/暂停/恢复/停止/接管）、建议队列、预览、决策流水 | `/api/me/mode`、`/api/me/mandate`、`/api/me/autopilot`、`/api/advice`、`/api/preview`、`/api/trace` | 授权、运行锁、执行前后复核的骨架扎实；重启恢复行为与界面承诺冲突；AI 自主标签页标题仍写“AI 建议”；手动执行无冷却 |
| 交互 interact | 市场脉搏、情绪分、操作解释、被拒原因、条件预测、问答、候选观察 | `/api/interact`、`/api/interact/ask` | 事实约束和来源标注做得好；问答依赖用户/平台 LLM 但预算未生效，历史只存在内存中 |
| 证据 proof | 证据样本、T+1/3/5 收益、Wilson 区间、t 值、分维度归因、IC、影子对照、决策流水、CSV | `/api/proof` | 口径诚实（样本不足、区间跨 0 不改策略）；玩家可触发全站重算是一个权限/负载问题 |
| 天梯 rank | 名次、我的排名、近 30 日、领奖台、榜单 | `/api/rank`、`/api/me/tasks` | 排名口径（Modified Dietz、异常标记、成交次数破同分）清楚；异常标记只在“我的”行展示，榜单行不显示 |
| 日志 logs | 失败总数/分类、原始报文展开、范围切换 | `/api/logs` | 按用户隔离；`scope=all` 仅在用户角色为 admin 时生效（玩家端无法成为 admin，实际不可用，无越权） |
| 设置 settings | 角色资料、资金、AI 模型、数据与来源、交易资格、系统设置（主题/动效） | `/api/me`、`/api/me/llm`、`/api/sources/*`、`/api/me/eligibility` | 关键能力齐全；修改密码用浏览器原生 `prompt`（明文可见），部分确认也用原生 `confirm`；存在说明与实现不一致（见 F-09/F-14） |

### 2.3 玩家接口面

`playerMux` 注册的主要能力可按域分为：

- 账户与会话：`/api/login`、`/api/register`、`/api/session`、`/api/logout`、`/api/me`
- 资金与账本：`/api/fund`、`/api/withdraw`、`/api/ledger`、`/api/flows`、`/api/trades`
- 行情与市场：`/api/data`、`/api/kline`、`/api/indexes`、`/api/watchlist`、`/api/sectors`、`/api/momentum`、`/api/moneyflow`、`/api/market/*`、`/api/ai/opportunities`
- 资讯：`/api/news`、`/api/news/*`
- 交易资格：`/api/me/eligibility`、`/api/me/eligibility/apply`、`/api/me/eligibility/quiz`
- AI 与自动交易：`/api/preview`、`/api/advice`、`/api/advice/stats`、`/api/me/mode`、`/api/me/llm`、`/api/me/mandate`、`/api/me/autopilot`、`/api/me/autopilot/runs`、`/api/me/run-auto`、`/api/trace`、`/api/execute`
- 风控与交易：`/api/risk/portfolio`、`/api/orders`、`/api/risk/profiles`（性质不属于玩家）
- 研究类：`/api/backtest`、`/api/backtest/portfolio`、`/api/shadow`、`/api/strategies`、`/api/attribution`、`/api/proof`、`/api/evolve`
- 互动与杂项：`/api/interact`、`/api/interact/ask`、`/api/logs`、`/api/health/full`、`/api/journal*`、`/api/instrument/spec`、`/api/game`、`/api/brief`、`/api/decisions`、`/api/pnl`、`/api/monthly`、`/api/behavior`、`/api/stats`、`/api/pool`

**接口面问题：** 64 条玩家注册项中，当前页面没有直接调用的有 23 条（含 `/api/execute`、`/api/risk/profiles`、`/api/journal*`、`/api/brief`、`/api/decisions` 等旧接口或仅在 API 层存在的能力）。其中多数只是历史包袱，但 `/api/execute` 与 `/api/risk/profiles` 已经构成实际风险。清单见附录 A。

### 2.4 后台任务

进程启动后会为所有 active 且非管理员的会员预加载 `Loop`，并运行以下任务：

- `adviceLoop`：为建议模式用户定时生成 AI 建议；
- `autoExecuteLoop` + `autoFastExitLoop`：自主模式定时执行与盘中快速退出；
- `deepScanLoop`、`proofLoop`、`rankSettleLoop`、`dataSyncLoop`、`quoteSampleLoop`、`sourceHealthLoop`、`newsRefreshLoop`、通知调度等；
- 排行榜在每日 15:05 结算；账本日快照在该结算流程中写入（这一点直接导致 F-10）。

数据源与口径：行情主链支持腾讯/新浪/搜狐/东方财富等动态切换；行情面板通过 `marketboard` 产出快照、来源健康、延迟、覆盖度与规则版本；资讯通过多个中文财经来源聚合；用户的资讯/自选/已读/来源偏好按 `user_id` 存储。

---

## 3. 核心用户旅程与模块评价

### 3.1 注册、登录与资料

- 注册只创建身份，不自动注资；登录/注册接口有用户名/密码校验、人数上限、登录限流，校验实现完整。
- 玩家和管理员分别走不同端口与令牌作用域，管理员无法从玩家端登录/进入玩家 API；这一点经代码与现有测试确认。
- 改密和资料修改在同一个接口内先做全部校验再写库；改密会递增令牌版本并吊销旧令牌，随后重签本端 Cookie。

**问题：** 改密入口是三个依次出现的浏览器原生 `prompt`（`page_v3.go:6854-6866`），密码输入在提示框里是明文可见的，且不符合项目统一的弹窗/输入框规范；交易资格申请与“恢复平台默认来源”也使用原生 `confirm`（`page_v3.go:3755`、`6298`）。

### 3.2 大厅

能力密度很高，包括资产总览、市场脉搏、资金结构、持仓雷达、天梯/任务、AI 优选、行业/概念热力等，空态、加载态和颜色语义都有处理，四套主题也具备。

**主要问题：**

- “今日盈亏”取自账本最后两条记录（`page_v3.go:2981-2986`、`3841-3860`），而账本只在 15:05 结算时写入（`pkg/arena/arena.go:101-102`）。在当日结算前，这个数字实际是上一交易日的盈亏，却被标为“今日盈亏 / 较昨日”。对以真实感为卖点的投资游戏，这是优先级较高的口径错误。
- 首页数据只在首次进入大厅时通过 `loadHomeBundle()` 加载一次（`page_v3.go:3059-3081`）；进入后的定时器只轮询 `/api/data`、机会榜与首页市场（`2920-2923`），账本、排名、任务、建议与 AI 观点不会自动刷新。
- AI 今日观点/交易页 AI 摘要只依赖内存变量 `S.lastSummary`、`S.lastDecisions`，只有“生成建议/执行自主/盘前计划”会赋值；页面刷新后即使服务端有待处理建议或决策流水，也会回到“尚未生成今日建议”（`page_v3.go:4158-4170`、`5353-5365`）。
- AI 建议摘要不足 10 条时由前端补入账户事实、把长句按逗号拆开，再到“AI 建议摘要”里展示（`page_v3.go:5637-5679`）。这会让非 AI 生成的事实看起来像 AI 分析内容，建议区分来源或取消“必须凑够 10 条”的规则。

### 3.3 行情

行情页是用户端完成度最高的模块之一：

- 指数、涨跌分布、温度、量能、行业/概念热力、榜单（热度/涨幅/跌幅/成交额/换手/量比/全市场）、筛选、分页、查询、F10、个股检查器、四类雷达都可用；
- 前端在页面不可见或不在行情页时停止自动刷新（`market_page.go:444-454`），并在顶部显示快照新鲜度、数据源、覆盖度、完整度、LIVE/收盘/陈旧状态；
- 全市场查询（`universe=all`）明确不受账号资格限制，但详情会返回可交易标记；股票查询复用共享 `data-stock-suggest` 组件，键盘支持完整。

**改进点：** 页面轮询节奏很密（15 秒主刷新、30 秒板块、60 秒雷达），宽屏下同时发起的请求较多；行情面板本身有缓存，但可考虑合并接口或把概览/榜单/板块的刷新错峰。`loadData`、机会榜和首页市场等玩家端定时器没有统一检查 `document.visibilityState`（`page_v3.go:2920-2923`，资讯与市场页各自单独处理）。

### 3.4 资讯

资讯是用户端另一个重投入模块：

- 5 个免费中文财经源聚合、7 板块、三种排序（最可靠/最新/多源确认）、自选优先、只看未读、站内正文弹窗、事件簇时间线、公告/研报/宏观日历独立频道、推荐、来源可靠性、读状态同步；
- 正文抓取失败时保留摘要并明确标记降级；外链地址经 `newsSafeUrl` 只允许 `http(s)`；
- 读取/已读均按 `user_id` 存储。

**问题：**

- 用户选择的“检索来源”并不参与 AI 联网检索（F-09）；
- “资讯来源”偏好被当作严格白名单，界面却写“平台会保留备用源”（F-11）；
- 平台大模型翻译在 OpenAI 兼容 provider 下会触发空指针（F-06）；
- 翻译和资讯刷新接口没有频率限制，`force=1` 会推动一次全源抓取。

### 3.5 交易

交易页现在是“只读行情 + AI 决策执行”的设计：

- 顶部直接写明“行情只读；买卖由 AI 决策执行”；
- 有 K 线（分时/日/周/月）、分钟线只在页面可见时 5 秒轮询（`page_v3.go:6947-6952`）、AI 机会榜、股票查询、持仓/成交/委托/资讯/成就；
- `/api/orders` 的 POST 明确返回“手工下单已下线”（`cmd/web/order_handlers.go:56-60`），订单只能由 AI 决策产生；
- AI 自主 → 建议之间通过授权边界、预览令牌、运行锁、执行前后状态复核保护，流程设计正确。

**问题：**

- 遗留 `/api/execute` 与上述口径冲突（F-03）；
- AI 自主标签页的卡片标题仍是“AI 建议”（`page_v3.go:6044-6047`），“立即执行”也在这个区域；
- AI 摘要/决策不持久化（F-13）；
- `/api/preview` 没有限流且不受后台重型计划信号量约束；玩家可反复触发全量扫描与 LLM 复核（F-16）。

### 3.6 持仓、归因、影子组合与回测

这是用户端功能纵深最强的一块：

- 组合风控直接暴露 6R 在险、回撤、权益峰值、最大行业等指标，且说明口径来自 ATR 止损距离；
- 归因按来源/策略汇总成交、买卖额、费用、已实现盈亏与胜率；
- 影子组合与真实仓分离，展示超额、回撤、信息比率、真实账户同期偏差；
- 策略回测复用同一套手续费、手数、T+1 与风控规则，并给基准对比。

**问题：**

- 提现只校验 `Cash`，不扣除挂单冻结资金（F-12）；
- 账户写入与引擎自动执行的锁不在同一把锁上（F-04）；
- 影子/回测都是同步长请求，没有并发或频率上限，公开部署时可能被反复调用。

### 3.7 AI 决策中心

设计上最值得肯定的一块：

- 建议模式：后台生成、落库、去重、有效期、待处理上限、必须预览后才能采纳、采纳前再次读取并校验有效期；
- 自主模式：保存授权时自动暂停已启用状态，启用需二次确认，运行锁 + 租约心跳，执行前后复核账号状态、授权状态、交易时段；
- 执行来源统一经 `executeDecisions`，决策流水区分 executed/blocked 并关联成交；
- 授权校验（股票池、ST、单笔/每日金额、持仓数、总仓位、现金保留）与硬风控分离，结构清晰。

**问题：**

- 重启恢复状态机与用户预期相反（F-02）；
- 手动执行 `/api/me/run-auto` 绕过 `NextRunAt` 冷却，且没有限频（F-16）；在交易时段用脚本连续触发会不断消耗 LLM 配额（平台模型时消耗平台预算）；
- LLM 日预算没有真正被检查（F-05）；
- 授权版本只由客户端回传，服务端 `SaveMandate` 不校验旧版本，两个并发编辑可能后写覆盖前写；影响较小但可加乐观锁。

### 3.8 交互

- 问答优先使用用户自己的模型（或平台模型），失败降级到 `insight.AnswerRule`；回答明确标注 `llm` / `rule`；
- 所有事实（持仓、决策、被拒原因、市场脉搏）来自服务端实时数据，提示词要求不编造；
- 条件预测是固定权重的确定性实现，且输出区间与失效条件。

**问题：** 模型调用预算不生效（F-05），问答未做频控；对话只保存在前端内存，刷新即丢失（“保留最近 12 轮”是会话内保留）；输入上限 500 字、8KB 请求体限制做得好，可推广到其他接口。

### 3.9 证据中心

- 对 T+1/3/5 前向收益、相对全市场等权基准的超额、Wilson 区间、t 值、IC、分维度归因都有明确口径；
- 样本不足、区间跨 0 就不给结论；被风控拒绝的决策也进入留痕；
- 通过 `/api/proof` 返回用户自己的统计；日常由 `proofLoop` 每 10 分钟增量评估。

**问题：** 玩家可调用 `/api/proof?evaluate=1` 触发全局最新 2000 条记录的重算（F-07），该参数应只保留给后台/管理端。

### 3.10 天梯与任务

- 每天 15:05 结算；收益用 Modified Dietz 扣除出入金；同日收益相同按成交次数少者在前；有异常收益标记与最低资产门槛；
- 任务由服务端按中国时区计算并幂等发 XP，段位只由累计 XP 决定、不影响交易权限与排名。

**小问题：**

- 榜单行没有展示异常标记，只有“我的”行显示（`page_v3.go:6780-6807`）；
- “完成注资”任务一旦历史累计注资 > 0 就每天自动完成（`cmd/web/task_handlers.go:63-65`）；如果设计本意是“每日新注资”，当前条件不符；
- “持仓达到 3 只”同样会对已满足的用户每天自动发 XP。资源消耗不大，但属于任务口径问题。

### 3.11 日志

失败日志按用户隔离，`scope=all` 仅当用户 `role === admin` 时开启（`cmd/web/v3_handlers.go:420-428`），而玩家端登录/守卫都会拒绝管理员，故不存在玩家读取全站日志的越权；分类统计与明细一致，原始报文可展开。页面上的“仅我的/全部玩家”范围切换因此对正常玩家永不可见，逻辑上是安全的，但 UI 是历史遗留。

### 3.12 设置

- 资料修改校验完整，改密需当前密码，风险偏好变化会重建该用户引擎；
- AI 模型 Key 用 AES-GCM 加密落库（`pkg/store/crypto.go`），GET 不返回 Key；
- 数据与来源页展示行情锁定、可选资讯/检索来源、用量与成本；
- 主题/动效只作用于显示，不改变数据。

**问题：** 设置页副标题写“改动即时保存”，但大部分页签需要显式点保存；搜索来源偏好不生效（F-09）；改密是原生 prompt（F-14）。

### 3.13 跨页面状态与加载

- 页面切屏时才调用对应加载器（`runScreenLoaders`），方向正确；市场/资讯/AI 远程页使用全屏加载，其他页面只用内容区提示，符合 v7.9/v7.10 的“页面感知懒加载”思路；
- 滚动位置、导航页存在 `sessionStorage`，切换与刷新可恢复；
- 但登录后的状态对象 `S`、定时器从未在退出时清理（F-08），首页数据加载一次后不刷新（F-13）。

---

## 4. 审计发现（按严重度）

### 4.1 高危

#### F-01 普通玩家可创建/激活全站风险参数版本（越权 + 全局配置污染）

- **证据：**
  - 玩家端口白名单含 `/api/risk/profiles`：`cmd/web/main.go:395`；
  - 该路由只经过玩家 `authGuard`，`handleRiskProfiles` 的 GET/POST/PUT 均没有 `requireAdmin`：`cmd/web/ops_handlers.go:49-93`；
  - POST 直接把请求体解码为 `model.RiskProfile`，允许客户端传 `active`、`params_json` 并写库：`ops_handlers.go:59-70`，`pkg/store/journal_store.go:114-127`；
  - 启动时读取 active 版本并覆盖 `cfg.AI`：`cmd/web/main.go:140-147`；
  - 管理端白名单没有这个路由，页面也没有任何调用（接口为“玩家端专属”），仓库无相关测试。
- **影响：** 任意已登录玩家可写入并激活一个持久化的全站参数版本。下次进程启动时，`cfg.AI` 被其 `params_json` 覆盖，影响所有用户的 AI 策略与风险参数；POST 时直接置 `active=true` 即可绕过单独激活，且缺少参数结构校验。对多用户部署是严重的权限边界问题；攻击者还能通过 GET 读取全部参数版本。
- **建议：** 立即从玩家白名单移除该路径；迁到管理端口并加 `requireAdmin`；POST 忽略客户端传入的 `active/id`，对参数做结构化校验与范围校验；至少加一个“非管理员调用被拒”的回归测试。如果该功能本就不打算对外提供，直接删除路由与处理函数更稳妥。
- **验证状态：** 静态代码路径确认；未在运行库执行写操作复现。

#### F-02 重启强制恢复 AI 自主，破坏“停止/暂停”语义

- **证据：**
  - `Recover` 只要存在 mandate，就把任意非 armed 状态（包括 `stopped`、带暂停原因的 `paused`、冷却中的 `PausedUntil`）强制改成 `armed`，并清空 `PausedReason/PausedUntil/NextRunAt`：`pkg/autopilot/controller.go:197-224`；
  - 启动时 `loadAutoLoops` 对每个 auto 模式用户调用 `Recover`：`cmd/web/main.go:625-648`；
  - 玩家界面停止弹窗明确写“停止后不会自动恢复，需要重新启用才能自动交易”：`cmd/web/page_v3.go:5783-5796`；授权弹窗中的“服务重启后自动恢复”是 `checked disabled` 且提交时恒为 true（`page_v3.go:5836`、`5851`）；
  - `resume_on_restart` 字段在库里存在，但除 UI 提交与存储读写外，没有任何业务判断使用它；原 `Recover` 曾按它决定是否恢复；
  - README 仍写“重启默认暂停”：`README.md:61`；`docs/USER_GUIDE.md:18` 同样如此；`pkg/autopilot/recover_test.go:12-40` 目前断言强制 armed，说明这是 v7.1.0 的有意改动而非偶发 bug。
- **影响：** 用户点击“停止”（或系统因风控暂停）后只要服务重启，自动交易就会恢复；`NextRunAt` 被清空导致重启后可能立刻执行一轮。对所有处于 auto 模式的用户构成资金行为风险，且与产品文案、文档和 `resume_on_restart` 开关的语义冲突。
- **建议：** 二选一，需产品明确：
  1. 保留“重启默认暂停”的默认安全：`Recover` 仅在 `m.ResumeOnRestart == true` 且状态不是 `stopped` 时恢复；`stopped` 永远不自动恢复；保留 `PausedUntil`；
  2. 若确实要“固定开启”，则界面、文档、mandate 字段应统一，必须区分“用户主动停止”和“系统重启导致的中断”，至少确保 `stopped` 不被复活。
  同时修改现有测试，增加 stopped/paused/自动恢复关闭三种用例，并让 UI 能配置 `resume_on_restart`。

#### F-03 `/api/execute` 可绕过 AI 建议/授权链路直接下单

- **证据：**
  - `/api/execute` 仍在玩家白名单：`cmd/web/main.go:385`；
  - `handleExecute` 仅要求交易时段，直接解码客户端提交的 `decisions` 并调用 `a.l.Execute`：`cmd/web/main.go:1338-1375`；
  - `Loop.Execute` 只做通用风控闸门（T+1、资格、仓位、资金、组合风控、涨跌停等），不校验决策是否来自 AI、是否经过建议预览，也不应用自主授权的股票池/每日笔数/单日金额限制：`pkg/loop/loop.go:910-951`、`pkg/risk/gate.go:112-306`；
  - 当前前端不调用 `/api/execute`，`/api/orders` 的 POST 已明确返回“手工下单已下线”（`cmd/web/order_handlers.go:56-60`），README 的 v4.31.0 变更记录也写明“下线手动交易”；
  - 下单/成交会以 `ai_auto` 作为 Actor/Source 记录（`pkg/loop/loop.go:1018-1023`），审计上难以区分人为构造的决策与真正的 AI 决策。
- **影响：** 任意已登录玩家用脚本即可按自己的意图构造买卖决策（仍须通过硬风控），绕过“AI 建议需预览确认 / 自主需授权”的产品规则和授权限额，影响榜单公平性与审计可信度；并让“手动交易已下线”的安全承诺不成立。
- **建议：** 从玩家端口移除或将 `/api/execute` 改为只接受服务端签发的建议 ID + 预览令牌；所有执行统一走 `executeDecisions` 并带上可校验的 `ExecutionSource`。若继续保留给工具/运维，则移到管理端并加管理员权限。补路由级回归测试：伪造决策请求应被拒绝。

#### F-04 资金操作与引擎自动执行可能并发写同一账户对象

- **证据（锁关系静态分析）：**
  - 请求视图的 `c.acct` 直接指向引擎的实时账户指针（`cmd/web/main.go:944-954`，`pkg/loop/loop.go:246`），请求锁是每用户的 `userLock(uid)`；
  - `handleFund`、`handleWithdraw` 只在 `a.mu`（即该用户锁）内修改 `a.acct.Cash` 等并 `SaveAccount`：`cmd/web/main.go:1377-1449`；
  - 引擎自动执行在 `Loop.mu` 下使用同一账户指针；订单服务通过 `SetAccountProvider` 拿到的也是这个指针（`cmd/web/main.go:266`、`pkg/order/service.go:218-225`），并以自己的 `s.mu` 序列化成交写入。两把锁不是同一把。
- **影响：** 交易时段内，若用户/脚本在自动执行的同时注资或提现，可能出现 Go 数据竞争、账户字段或 `SaveAccount` 的“后写覆盖前写”，进而影响现金和持仓一致性。此问题未在现有并发测试中覆盖。
- **建议：** 所有账户写操作统一通过 `Loop` 的方法在 `l.mu` 下完成（或引入统一的账户服务锁），不要由 HTTP 层直接改实时账户；`Withdraw` 应在同一把锁内校验并写入；增加 `go test -race` 的并发注资/成交用例与故障注入验证。另把在途冻结资金（F-12）纳入提现校验。

### 4.2 中高危

#### F-05 “LLM 每日预算”完全不生效，且重启/重载会重置

- **证据：**
  - `Budget.CanSpend` 已实现但全仓没有任何调用点，只有 `Spend` 被调用：`pkg/llm/client.go:50-58`、`164-166`、`208-209`；`pkg/llm/chat.go:164-166`、`248-250`；
  - 每个引擎客户端在创建时各拿一个内存 `Budget`：`pkg/engine/manager.go:238`；用户保存资料/模型/风险偏好时 `mgr.Reload` 会重建 Loop 与客户端（`cmd/web/v3_handlers.go:233、348`、`pkg/engine/manager.go:264-270`）；进程重启同样清零；
  - 平台默认 `daily_budget_usd` 也是同一套客户端内预算；
  - UI 和后端配置均把“每日预算（USD）”当作可生效配置展示（`page_v3.go:2654`、`config.json` 的 `llm.daily_budget_usd`）。
- **影响：** 用户与管理员都无法通过“每日预算”限制模型调用成本；多用户场景下平台模型实际没有总成本上限，只有每次调用的超时与模型侧额度。配合 F-16 的无频控入口，成本可被放大。
- **建议：** 在真正发起请求前用 `CanSpend` 做前置检查（按估算成本或保守预留），调用后记录实际成本；把日消费与日期持久化，按“用户预算”和“平台全局预算”分别计量；或明确把该字段改名为“仅统计、不限额”以免误导；并发调用需要锁/原子计数。

#### F-06 平台 LLM 翻译必然触发空指针

- **证据：**
  - `translateNews` 构造客户端时传入 `nil` 预算：`cmd/web/news_extra_handlers.go:177`；
  - `ChatCompletion` 对 OpenAI 兼容 provider 走 `openAIChat`，其结尾无条件执行 `c.budget.Spend(cost)`：`pkg/llm/client.go:159-163、207-209`；`pkg/llm/chat.go` 的 tools 路径有 `if c.budget != nil` 保护，但这条普通聊天路径没有；
  - Anthropic 分支 `anthropicChat` 不触碰 budget，所以只在平台模型为 OpenAI 兼容或其它非 anthropic provider 时暴露。
- **影响：** 当管理员配置了平台大模型（默认 provider 即 `openai-compat`），英文资讯弹窗点击“翻译为中文”会走 nil 指针 panic。Go `net/http` 会恢复 handler panic，但请求失败、连接被关闭，用户只看到“翻译失败”，并可能留下大量堆栈日志；翻译功能在最常见配置下不可用。
- **建议：** `openAIChat`/`anthropicChat` 对 budget 做 nil 守卫，或给 `translateNews` 传入独立预算；补齐 OpenAI 兼容路径的单测，覆盖 `budget=nil`、`budget!=nil`，并验证翻译结果解析与失败降级。同时为翻译输入长度设上限。

#### F-07 玩家可触发全站证据重算

- **证据：**
  - `handleProof` 在 `evaluate=1` 时直接调用 `a.proof.Evaluate(2000)` 并返回：`cmd/web/proof_handlers.go:20-25`；
  - `Evaluate` 对全库最近 2000 条 `decision_records` 先删除结果再逐条重算（跨所有用户）：`pkg/proof/proof.go:312-349`；
  - 该逻辑同时由后台 `proofLoop` 定时调用，但接口没有管理员校验、没有节流，也没有“距离上次重算多久”的判断。
- **影响：** 任意玩家可反复触发一次较重的全局读/写任务，占用数据库、行情回读与 CPU，影响其他用户；同时对证据中心数据造成并发重算。后台任务本身已提供定时重算，这个入口对玩家没有正当用途。
- **建议：** 删除 `evaluate=1` 的玩家入口，或仅在管理端提供并加并发/频率保护；补一个“玩家调用 evaluate 被拒”的测试。

#### F-08 前端退出/切换账号不清理状态与定时器

- **证据：**
  - `logout` 只清空 DOM 外壳并调用 `/api/logout`，不重置全局状态 `S`、不清理定时器、不重新加载页面：`cmd/web/page_v3.go:2894-2899`；
  - `enter()` 每次登录都会重新 `startClock()` 并再注册 4 个 `setInterval`（资讯、数据、机会榜、首页市场）：`page_v3.go:2901-2925`；`startClock` 自身又注册一个 1 秒 interval；没有任何 `clearInterval`；
  - 退出后这些定时器继续请求接口，收到 401 后 `api()` 会再次调用 `logout(true)`（`page_v3.go:2850`），形成后台无效轮询；
  - `S.lastSummary`/`S.lastDecisions`/`S.aiData`/`S.advices`、自选、日志、资讯已读等状态不在 `loadMe` 中整体重置（见 `page_v3.go:2926-2952`）。
- **影响：**
  - 同一浏览器退出后登录另一个账号时，新账号可能短暂看到上一账号的 AI 摘要/决策/自选等内存数据；当前只依赖后续按屏幕加载覆盖，若启动屏幕不是对应加载器则可能持续显示旧用户数据；
  - 反复退出/登录会叠加轮询定时器，前端请求成倍增长，服务端负载与“每日预算”消耗都被放大；
  - 退出后网络控制台持续出现 401 请求。
- **建议：** 退出时失效并清理全部定时器、重置 `S` 和所有会话级缓存，最简单可靠的是退出时 `location.reload()`；或把定时器集中管理、登录只建立一次；同时用统一的服务端状态来恢复 AI 摘要等数据，避免依赖登录时的内存。

#### F-09 “数据与来源”的检索来源偏好保存了但从不生效

- **证据：**
  - 用户端保存 `news`/`search` 两类偏好：`cmd/web/source_handlers.go:751-790`；页面展示“检索来源”可勾选：`page_v3.go:6273`；
  - 服务端读取用户偏好只出现在资讯接口，且 category 为 `"news"`：`cmd/web/news_handlers.go:124-132`；全仓没有读取 `search` 偏好的调用；
  - AI 联网检索的构造只使用全局 `cfg.WebSearch`：`pkg/engine/manager.go:239-242`、`pkg/loop/llmsetup.go`；
  - 来源页和 AI 页的来源条却显示用户所选检索来源，容易让用户误以为已生效。
- **影响：** 一个可配置项完全无效，用户在设置页做的选择不影响任何行为；`/api/sources/preferences` 返回的数据还被界面当成“已选择”。
- **建议：** 把 `search` 偏好接入每用户 Searcher 构造（按已发布来源/适配器映射），或在界面明确标注“首版仅登记、暂不影响检索”并禁用控件；补对应的生效测试。

#### F-10 首页“今日盈亏”是账本相邻两日差额，结算前实为昨日收益

- **证据：**
  - HUD 与首页都用 `S.ledger` 最后两条 `total_assets` 相减：`page_v3.go:2981-2986`、`3841-3860`；页面标签写“今日盈亏 / 较昨日收盘”（`1901`）；
  - `/api/ledger` 只返回 `RecentDays(30)`（`cmd/web/main.go:1768-1770`）；账本只在排行榜结算时写入（`pkg/arena/arena.go:101-102`），检索不到日内写账本的调用；
  - 因此每天 15:05 之前，最新两条分别是昨天和前天，展示的是昨天的盈亏；当天注资/提现也不体现在这个差额里（`RecordDay` 不处理当日现金流）。
- **影响：** 用户会看到与事实不符的“今日盈亏”；对投资类产品，这是高可见度的数据口径错误，可能影响用户对平台整体数据可信度的判断。
- **建议：** 在服务端计算日内 P&L（当前实时权益 − 上一交易日收盘权益 − 当日净入金），随 `/api/data` 返回；或前端用实时权益与最近一次结算日权益计算并明确标注。不要在结算前把账本最后一行称作“今日”。

#### F-11 资讯来源偏好被当严格白名单，界面却承诺保留备用源

- **证据：**
  - 界面文案：“选择你希望优先使用的资讯来源；平台会保留备用源。”：`page_v3.go:6272`；
  - 服务端将偏好来源直接传给 `news.FilterSources` 做白名单过滤：`cmd/web/news_handlers.go:124-132`；`FilterSources` 只保留来源在黑名单中的条目：`pkg/news/feed.go:346-364`；所选来源全部失败时不会回退到其他已发布来源。
- **影响：** 用户选择一个失效或不活跃的来源后可能看到空资讯流；与“优先、保留备用”的承诺不一致，也让来源健康问题直接变成用户体验问题。
- **建议：** 改为“优先排序 + 其他发布来源兜底”；若确实要严格过滤，则改 UI 文案并展示“当前选定来源不可用”的空态原因。

### 4.3 中等

#### F-12 提现不扣除在途挂单的冻结资金

- **证据：**
  - `handleWithdraw` 只判断 `req.Amount > a.acct.Cash`：`cmd/web/main.go:1416-1434`；
  - 挂单冻结在订单服务里以 `effectiveAccountGroup` 临时扣减可用现金/持仓实现（`pkg/order/service.go:826-852`），但账户本身的 `Cash` 未在挂单创建时扣减；
  - UI 说明写“提现受可用现金与在途资金约束”：`page_v3.go:2627`；
  - AI 的 LLM 决策允许 `order_type=limit`（`pkg/llmagent/agent.go:407,524` 的输出带 `order_type`，`pkg/loop/loop.go:1010-1023` 会按 limit 下单），所以确实可能出现待成交冻结单（虽然策略通常产生市价决策）。
- **影响：** 用户可在存在冻结买单时把现金提走，使该买单之后无法成交或资金校验异常；提现承诺与实现不符。
- **建议：** 提现前按 `effectiveAccount` 计算可用现金（当前现金 − 所有未完成买单的 `FrozenCash`），卖出挂单同理扣减可卖数量；或把冻结改成账户层的显式可用字段。

#### F-16 高成本与重计算接口缺少限流/重计算信号量

- **证据：**
  - 手动触发 `/api/preview` 直接执行完整 LLM 复核（`cmd/web/main.go:1273-1335`），没有 `heavyPlanSlots` 限制（该信号量只用于后台 `generateAdviceFor` 与 `autoExecuteUser`：`cmd/web/v3_handlers.go:900-903、1208-1211`）；
  - `/api/me/run-auto` 每次都可跑一轮（`handleRunAuto`），`CheckRuntime` 不检查 `NextRunAt`，手动触发无冷却；在交易时段脚本反复请求可持续触发 LLM 调用与订单尝试；
  - `/api/ai/opportunities?refresh=1` 绕过 30 秒量化缓存与 10 分钟 LLM 缓存（`cmd/web/ai_opportunity.go:100-113、150`），每次刷新都请求模型；
  - `/api/proof?evaluate=1`（F-07）、`/api/news?force=1`（全源抓取）、`/api/news/translate`、`/api/backtest`、`/api/backtest/portfolio` 都是按请求同步执行的重/外呼任务，无统一限频；
  - 平台 LLM 被用于机会榜深析、交互问答、翻译、AI 预览，其中前两者在用户未自配模型时会使用平台 Key（`pkg/engine/manager.go:219-244`）。
- **影响：** 单个已登录用户即可放大外部调用和 LLM 成本；公开注册时平台 Key 的账单和响应时间可能被拖垮。即便预算功能修复，单用户并发也需要频率上限。
- **建议：** 对上述请求统一加“每用户/全局”令牌桶；对重型分析复用 `heavyPlanSlots` 或异步任务；手动“立即执行”增加最小间隔；`refresh=1` 需要冷却时间；机会榜按用户/指纹合并首次 LLM 请求；在管理端配置中明确平台 LLM 的全局并发上限。

#### F-13 首页/交易页 AI 摘要不持久化，首页多处数据不刷新

- **证据：**
  - `loadHomeBundle` 只在首次调用时执行，`homeLoaded` 置真后 `ensureHomeBundle` 直接返回：`page_v3.go:3059-3081`；大厅的账本、排名、任务、建议只在首次加载；
  - 定时器只有 `/api/data`（20 秒）、机会榜（30 秒）、首页市场（60 秒）：`page_v3.go:2920-2923`；
  - `S.lastSummary` 只有三处赋值：盘前计划、`askAI()`、`runAuto()`（`page_v3.go:3008、5899、5925`）；`loadHomeBundle` 虽调用 `loadAdvice`，但它只更新 `S.advices`，不会恢复 `S.lastSummary`/`S.lastDecisions`；
  - 因此建议模式下，后台已经生成了建议、页面刷新后首页仍显示“尚未生成今日建议”；交易页 AI 面板同理（`page_v3.go:4158-4170、5353-5365`）。
- **影响：** 用户可能误以为系统没有产出；后台自动建议、自动交易的结果只能进入 AI/证据页才能看到；页面长时间停留时天梯、任务、资产曲线、AI 观点会过期。
- **建议：** 增加“最新 AI 摘要/决策”的持久化读取接口（如由最新 AI trace + 决策流水恢复）；首页数据在可见/切回页时刷新；为摘要补 `source`/`generated_at` 显示。前端定时器统一加可见性判断，避免后台页持续轮询。

#### F-15 文档与版本/运行行为不一致

- **证据：**
  - `README.md:1` 版本标题为 v7.7.1，实际 `appVersion` 为 7.10.0；
  - `README.md:61` 仍宣称“手工交易与条件单通过订单网关开放……重启默认暂停”，与 v4.31.0 的“下线手动交易”变更记录（`README.md:179`）、当前 `/api/orders` 拒绝手工下单、以及 v7.1.0 强制恢复的实现均矛盾；
  - 根目录 `USER_GUIDE.md`（v4.5.0）仍描述“预览今日建议 → 投票/否决 → 执行今日决策”（`USER_GUIDE.md:44-47`）、旧的手续费和“非交易时间可执行”等口径；README 的“玩家手册”链接指向它（`README.md:95`）；
  - 较新的 `docs/USER_GUIDE.md` 仍写“服务重启默认暂停”（`:18`）。
- **影响：** 新用户按官方手册操作会找不到对应按钮；安全预期（重启是否自动恢复交易）与实际相反，属于产品契约风险而不只是文案问题。
- **建议：** 以当前实现为基准重写一个“玩家手册”并在 README 只保留一个入口；把版本号与功能描述交给构建/文档检查；对“重启自动恢复”的最终语义先做产品决定，再同步全部文档与界面。

### 4.4 低严重度与体验问题

- **F-17 原生对话框与统一 UI 规范不一致**：改密三个 `prompt`、资格申请与来源重置两个 `confirm`。密码在 prompt 中明文显示，是安全与体验双重问题。应改用现有 `uiConfirm`/弹窗与 `type=password` 输入，并统一说明。
- **F-18 AI 自主标签仍写“AI 建议”**：`page_v3.go:6044-6047` 的 auto 分支左侧卡片标题与副标题未切换为自主语义；用户可能误以为该区域的“立即执行”是建议操作。
- **F-19 设置页“即时保存”与显式保存按钮不一致**：`page_v3.go:2580` 的说明与实际保存方式不符。
- **F-20 任务口径**：“完成注资”在历史任意注资后每天自动完成；“持仓达到 3 只”对已有 3 只的用户每天自动完成（`cmd/web/task_handlers.go:63-68`）。若意图是“当日行为”，条件需改为当日数据。
- **F-21 天梯异常标记未在榜单行显示**：`page_v3.go:6780-6807` 只有“我的”行显示异常收益标记，表格行无标记，与说明“异常收益会被标记”不完全一致。
- **F-22 AI 摘要凑满 10 条**：前端把账户事实与句子拆分补入 AI 建议摘要（`page_v3.go:5637-5679`），容易把平台事实误读为模型观点；建议标注补入内容的来源，或取消硬性最少 10 条。
- **F-23 请求体大小限制仅 `interact/ask` 有**：`decodeJSON` 直接 `json.NewDecoder(r.Body)`（`cmd/web/main.go:2539-2540`），注册、登录、注资、资讯翻译、LLM 配置等都没有 `MaxBytesReader`；默认回环部署风险低，公开部署建议统一限制（如 64KB/1MB 按接口区分）。
- **F-24 方法语义不严格**：`handlePreview` 没有限定 POST（GET 也会生成并保存建议）；`handleMeLLM` 只要不是 GET 就按写入处理；建议统一显式方法校验，避免缓存/预取/自动化触发副作用。
- **F-25 日志页范围切换**：前端按 `S.me.user.role === 'admin'` 决定是否显示“全部玩家”，而玩家端不可能登录管理员，界面可删掉这段死代码，避免误导；后端检查是正确的。

---

## 5. 工程结构与性能观察

### 5.1 结构

- `page_v3.go` 单个 Go 文件承载 7000+ 行、约 430KB 的 HTML/CSS/JS；`admin_page.go` 同样 37 万字节。没有前端构建步骤、没有 JS 模块化拆分、没有 JS 单元测试；回归测试以 Go 源码字符串断言为主（`ui_style_test.go` 有 24 个 `Test*`，检查选择器、字号、类名、固定文案）。这种结构在当前规模下可维护性已明显下降，任何样式/脚本改动都容易影响其余页面。
- 页面通过 `{{MARKET_HTML}}`/`{{MARKET_JS}}` 等占位符拼装，校验只靠 `TestUIPages*` 的字符串匹配；真实浏览器渲染/交互没有自动化门禁（仓库里的 `scripts/qa_v680.py` 是脚本而非测试套件）。
- 服务端结构相对清晰：接口分派、用户视图、引擎/订单网关/风控/授权分层明确；`execution.go` 统一执行入口是好的演进方向，但遗留接口没有跟随收口。

### 5.2 性能与资源

- 可取的优化：页面感知加载、行情页可见性检查、分钟线只在可见时轮询、K 线按需加载、市场/资讯/AI 全屏加载。
- 仍存在的浪费：
  - `enter()` 注册的三个非市场定时器不检查 `document.hidden`，后台标签持续请求 `/api/data`、机会榜、首页市场；
  - 首页没有按需刷新账本/排名/任务/建议；
  - 登录首屏的顺序 `await`（`loadMe → loadEligibility → loadData → loadLedger`）可合并为并行请求；这是首屏延迟的一部分；
  - 手动重计算接口无并发限制（F-16）；
  - `/api/data` 20 秒轮询对每个在线用户都请求全量池行情，用户规模增加时应评估把行情推送/批量接口独立出来。
- 成本：LLM 预算未生效（F-05），而且多个入口会消耗平台模型；这是比 CPU 更直接的可扩展性风险。

---

## 6. 安全与隔离评估

### 做得好的部分

- 双端口隔离 + 独立令牌作用域 + 管理员不能从玩家端登录；`authGuardWith` 对非管理员/非玩家角色都有显式拒绝；
- Cookie `HttpOnly` + `SameSite=Strict`；`X-Auth-Token` 仅作为显式头；令牌版本随改密和禁用递增；登录失败限流；
- 管理端接口均使用 `adminAuthGuard`/`requireAdmin`；玩家端主要写接口（注资、提现、订单、自选、模式、授权、自动控制、建议）都要求登录并按用户隔离；
- API Key 加密保存，GET 不返回 Key；LLM 端点校验了 `netguard.ValidateEndpoint`；
- 资讯正文 URL 白名单校验、CSP、`frame-ancestors 'none'`、安全响应头；
- 交易资格在行情、AI 候选、建议、订单等多处服务端硬校验；
- 管理端/玩家端日志范围 `scope=all` 做了角色检查。

### 仍需补强的部分

- `/api/risk/profiles`（F-01）与 `/api/proof?evaluate=1`（F-07）的权限边界；
- `/api/execute`（F-03）绕过产品交易流程；
- 没有 CSRF token（依赖 SameSite=Strict）；若未来需要跨站嵌入/子域共享 Cookie，需要重新评估；
- 全域请求体大小未限制（F-23）；高成本接口无限频（F-16）；
- 账户写操作的锁统一（F-04）；
- 退出后的浏览器状态与定时器未清理（F-08）。

---

## 7. 测试覆盖与验证缺口

- 全仓 93 个测试文件、319 个测试函数，`go test ./...` 全通过；本次改动范围内最重要的既有测试是路由一致性、鉴权 Cookie、资格、订单、风控、证据、自动交易恢复与页面源码规则。
- 明显的空白：
  - 没有任何 `risk_profiles` / `/api/risk/profiles` 测试（也就没有拦住越权）；
  - 没有“玩家调用 `/api/execute` 应被拒”或等价的产品规则测试；
  - `Recover` 的测试只验证强制 armed，没有覆盖 `stopped` 或 `resume_on_restart=false` 的安全语义；
  - LLM 预算未被任何测试调用（`CanSpend` 无调用点），翻译的 nil budget 场景也无测试；
  - 没有前端浏览器端到端测试，也没有 JS 单元测试；404 死接口、按钮可用性、刷新状态恢复只能靠人工检查；
  - 没有对账户并发的 `-race` 测试；
  - 没有管理端与玩家端的“遗留接口分级”清单测试（例如规定玩家端口不得注册全局配置/全局任务类接口）。
- 建议新增的门禁：
  1. 路由白名单测试：玩家端口禁止注册 `risk/profiles`、`proof?evaluate=1`（或显式标注 `public=0`）；
  2. 交易入口测试：`/api/execute` 不存在，或仅凭服务端签发的建议令牌才能执行；
  3. 重启状态机测试：`stopped`、`paused(with reason)`、`resume_on_restart=false` 的重启结果；
  4. LLM：nil budget、预算超限、重启后日消费保持、并发扣费；
  5. 前端：至少一个 Playwright smoke 流程（登录 → 看首页 → 切页 → 退出 → 换号 → 确认无上一账号残留）。

---

## 8. 建议的修复批次

### 第一批（发布阻断项）

1. 收回 `/api/risk/profiles`（F-01）。
2. 修正 `Recover` 与停止/暂停语义，统一 UI 与文档（F-02）。
3. 下线或重做 `/api/execute`（F-03）。
4. 统一账户写锁并处理在途冻结（F-04、F-12）。
5. 真正执行 LLM 预算，并修掉翻译 nil budget（F-05、F-06）。
6. 把 `/api/proof?evaluate=1` 限定为后台/管理端（F-07）。

### 第二批（用户可见正确性与体验）

7. 前端退出/登录生命周期与定时器清理（F-08）。
8. 今日 P&L 改为服务端实时口径（F-10）。
9. 接入或隐藏“检索来源”偏好（F-09）。
10. 修复资讯来源兜底逻辑或改文案（F-11）。
11. 首页/交易页 AI 摘要持久化，首页按需刷新（F-13）。
12. 用统一弹窗替换原生 prompt/confirm（F-17），并修 AI 自主标签（F-18）。

### 第三批（成本、可扩展性与工程）

13. 对重型/外呼接口加统一限流与信号量（F-16）；手动执行增加冷却；机会榜合并首次 LLM 请求。
14. 清理 23 条未被页面调用的玩家接口，明确“保留/迁管理端/删除”；
15. 补请求体大小限制（F-23）、严格方法校验（F-24）；
16. 文档统一与版本同步（F-15）；
17. 引入前端 E2E/JS 测试与 `-race` 并发测试，降低 430KB 单文件继续膨胀的风险。

---

## 附录 A：玩家注册但当前页面未直接调用的接口

共 23 条（含 `/api/health` 这类供外部探活的接口；已排除通过变量拼接调用的 `/api/logs` 与直接 `fetch` 的登录注册接口）：

`/api/advice/stats`、`/api/backtest`、`/api/behavior`、`/api/brief`、`/api/decisions`、`/api/evolve`、`/api/execute`、`/api/flows`、`/api/game`、`/api/health`、`/api/health/full`、`/api/instrument/spec`、`/api/journal`、`/api/journal/export`、`/api/journal/review`、`/api/me/autopilot/runs`、`/api/me/eligibility/quiz`、`/api/momentum`、`/api/monthly`、`/api/pnl`、`/api/pool`、`/api/risk/profiles`、`/api/stats`

其中应优先处理：`/api/execute`、`/api/risk/profiles`。可保留但需明确用途：`/api/health`、`/api/health/full`、`/api/journal*`、`/api/evolve` 等。

## 附录 B：关键证据文件与行号

| 编号 | 关键位置 |
|---|---|
| F-01 | `cmd/web/main.go:395`、`cmd/web/ops_handlers.go:49-93`、`cmd/web/main.go:140-147`、`pkg/store/journal_store.go:114-181` |
| F-02 | `pkg/autopilot/controller.go:197-224`、`cmd/web/main.go:625-648`、`cmd/web/page_v3.go:5783-5796`、`5836`、`pkg/autopilot/recover_test.go:12-40` |
| F-03 | `cmd/web/main.go:385`、`cmd/web/main.go:1338-1375`、`pkg/loop/loop.go:910-951`、`cmd/web/order_handlers.go:56-60` |
| F-04 | `cmd/web/main.go:944-954`、`cmd/web/main.go:1377-1449`、`pkg/loop/loop.go:246`、`pkg/order/service.go:218-225` |
| F-05 | `pkg/llm/client.go:50-58`、`pkg/llm/client.go:164-166`、`208-209`、`pkg/llm/chat.go:164-166`、`248-250`、`pkg/engine/manager.go:238`、`264-270` |
| F-06 | `cmd/web/news_extra_handlers.go:176-179`、`pkg/llm/client.go:159-163`、`207-209` |
| F-07 | `cmd/web/proof_handlers.go:20-25`、`pkg/proof/proof.go:312-349` |
| F-08 | `cmd/web/page_v3.go:2894-2925`、`cmd/web/page_v3.go:2850` |
| F-09 | `cmd/web/source_handlers.go:751-790`、`cmd/web/news_handlers.go:124-132`、`pkg/engine/manager.go:239-242` |
| F-10 | `cmd/web/page_v3.go:2981-2986`、`3841-3860`、`pkg/arena/arena.go:101-102`、`cmd/web/main.go:1768-1770` |
| F-11 | `cmd/web/page_v3.go:6272`、`cmd/web/news_handlers.go:124-132`、`pkg/news/feed.go:346-364` |
| F-12 | `cmd/web/main.go:1416-1434`、`pkg/order/service.go:826-852`、`cmd/web/page_v3.go:2627` |
| F-13 | `cmd/web/page_v3.go:2920-2923`、`3059-3081`、`4158-4170`、`5353-5365` |
| F-15 | `README.md:1`、`61`、`179`、`USER_GUIDE.md:44-47`、`docs/USER_GUIDE.md:18` |
| F-16 | `cmd/web/main.go:1273-1335`、`cmd/web/ai_opportunity.go:100-113`、`150`、`cmd/web/v3_handlers.go:1549-1570` |
| 测试 | 93 个测试文件 / 319 个 `Test*`；`go test ./...`、`go vet ./...`、`go build ./...` 均通过 |

## 附录 C：v7.11.0 实施状态（按本报告建议）

> 说明：以下为玩家端审计项的落地记录；同一工作区同时包含管理端加固改动，管理端项不在本表。

| 编号 | 状态 | 落地摘要 |
|---|---|---|
| F-01 | 已修复 | `/api/risk/profiles` 迁至管理端口并强制 `requireAdmin`；新增参数结构/范围校验、审计与迁移测试（`cmd/web/risk_profiles_test.go`、`routes_test.go`） |
| F-02 | 已修复 | `Recover` 默认暂停；`stopped`/`paused` 保留原状态与 `PausedUntil`；仅 `armed` 且 `resume_on_restart=true` 时恢复；授权弹窗可配置该开关（`pkg/autopilot/controller.go`、`pkg/autopilot/recover_test.go`） |
| F-03 | 已修复 | 玩家端口与 `handlerFor` 移除 `/api/execute` 与处理函数；新增路由回归测试（`cmd/web/user_portal_fixes_test.go`） |
| F-04 | 已修复（静态+并发单测） | 注资/提现改走 `Loop.UpdateAccount/Deposit/Withdraw`（`pkg/loop/account_ops.go`）；挂单 Worker 通过 `SetAccountLocker` 与引擎共享同一把账户锁并按 `l.mu → s.mu` 顺序加锁；新增 `-race` 并发存取测试 |
| F-05 | 已修复 | 新增持久化日预算（`llm_daily_spend` 表，schema 24）：平台共享 `platform` 预算、用户 `user:<id>` 预算；调用前检查 `Exhausted`；翻译使用平台预算；补齐预算单测 |
| F-06 | 已修复 | 所有 LLM 调用路径对 `nil` 预算安全；OpenAI 兼容普通聊天补齐消费记账；翻译输入增加长度上限与 16KB 请求体限制 |
| F-07 | 已修复 | 玩家 `/api/proof` 忽略 `evaluate=1`，不再触发全站重算；后台 `proofLoop` 保留定时评估；新增测试 |
| F-08 | 已修复 | 退出登录改为整页重载并提示；后台标签页停止轮询；AI 摘要/决策在换页/刷新后可恢复，避免跨账号残留 |
| F-09 | 已处理（隐藏） | 检索来源由平台统一配置：用户端只读展示、保存接口拒绝 `search`、个人来源条显示平台来源 |
| F-10 | 已修复 | `/api/data` 返回 `today_pnl`/`today_pnl_pct`（当前权益 − 上一交易日结算权益 − 当日净入金）；HUD 与首页改用该口径 |
| F-11 | 已修复 | 资讯来源偏好按“优先过滤”，所选来源全不可用时回退平台其他已发布来源并返回 `preferred_fallback`，页面提示已回退 |
| F-12 | 已修复 | 提现前扣除全部未完成买单的 `FrozenCash`；余额不足明确提示可提现金额 |
| F-13 | 已修复 | 首页账本/天梯/任务/AI 建议按 60 秒节流刷新（回到首页也刷新）；从当日 AI 流水恢复首页/交易页 AI 摘要，建议模式从待处理建议恢复决策列表 |
| F-15 | 已修复 | README v7.11.0 增补用户端修复与正确口径；`docs/USER_GUIDE.md` 同步重启恢复/日预算/执行冷却；旧 `USER_GUIDE.md` 标记归档 |
| F-16 | 已修复 | 每用户冷却：AI 预览 15 秒（独立手动槽位 2 并发）、手动自主执行 30 秒、机会榜刷新 15 秒、资讯强刷与翻译 10 秒、回测 10 秒、交互问答 5 秒；统一请求体上限 1–2 MiB |
| F-17 | 已修复 | 修改密码改为站内弹窗（三段密码框）；资格申请、来源重置改用共享 `uiConfirm` |
| F-18/F-19/F-21/F-22 | 已修复 | AI 自主标签标题、设置页保存文案、天梯异常标记、AI 摘要补入内容标注“系统补充” |
| F-20 | 部分处理 | “完成注资”任务改为当日有注资流水才算完成；“持仓 3 只”保留为状态型每日任务 |
| F-23/F-24 | 已修复 | 服务包装器统一限制请求体；`/api/ai/opportunities`、`/api/preview`、`/api/me/llm` 显式限定 HTTP 方法 |

已执行验证：`go test ./...`、`go vet ./...`、`go build ./...`、`go test -race ./pkg/loop ./pkg/order` 均通过。未执行真实浏览器 E2E、生产库写操作验证与压测。
