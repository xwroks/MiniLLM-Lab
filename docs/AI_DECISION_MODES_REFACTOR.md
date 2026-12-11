# AI 决策三模式改造与重构方案

> **状态更新（v4.31.0）**：手动交易与限价挂单已整体下线，本文中的 `manual` 模式、`/api/trade`、`/api/trade/preview`、挂单冻结与撮合章节仅作历史设计记录；现行系统只有 `advise` / `auto` 两种模式。


目标版本：**v3.2.0**（模块级改造）
可选后续：v4.0.0（前端资源拆分 / 应用状态重构，不混入本版）

实施状态：**已完成**（2026-12-04）。执行结果、验收记录与回滚说明见 [V3.2.0_EXECUTION_REPORT.md](V3.2.0_EXECUTION_REPORT.md)。

## 1. 目标与边界

### 1.1 目标

把「手动交易、AI 建议、AI 自主」从三个并列页面，改成同一交易底座上的三种权限档位：

- 手动交易：用户决策，AI 只做研究、核算、风险提示。
- AI 建议：AI 提案，用户逐条审批，AI 不自动成交。
- AI 自主：AI 在用户签署的授权范围内自动执行，用户保留暂停、接管、急停权。

### 1.2 成功标准

1. 手动/建议模式永远不可能自动成交。
2. 建议必须经过「预览 → 确认」才能成交，不能采纳即成交。
3. AI 自主没有有效授权时不能启动，重启后不能悄悄恢复自动执行。
4. 所有成交都能追溯到：模式、来源、决策、风控结果、执行结果。
5. 同一用户不会出现两次自动执行并发。
6. 现有行情、撮合、风控公式和 LLM 决策逻辑不被重写。
7. 保留现有三 tab、每 tab 双列、摘要单行圆角容器、刷新恢复页面与滚动位置。

### 1.3 现状对照

- 手动：只有 AI 问答/参考建议，缺少下单预览、下单前风险检查和交易日志。
- 建议：主要靠手动点“重新生成”；建议无过期时间、无结果统计；采纳后直接调用执行，缺少预览确认。
- 自主：已有盘前计划、盘中定时执行、规则降级和硬风控；缺少授权额度、暂停/急停、运行锁、重启保护、事后归因。
- 模式切换：点击 tab 直接切换账户模式，切入 AI 自主没有授权确认。
- 流水：建议、决策、成交之间没有稳定的关联 ID，难以完整追溯。

### 1.4 不在本版范围

- 不改 `pkg/matching` 撮合算法。
- 不改 `pkg/risk` 的硬风控规则，只在其前面增加授权层。
- 不改 LLM prompt 和 `loop.Preview/Execute` 的核心决策逻辑。
- 不把单文件前端强行改成 React/Vue；前端资源拆分放到 v4.0.0。

## 2. 目标架构

```
三 tab UI
  ├─ 手动：下单区 + AI 副驾 + 手动流水
  ├─ 建议：建议队列 + 详情/预览确认 + 建议流水
  └─ 自主：授权仪表盘 + 计划/决策流水 + 暂停/接管
        │
HTTP API（mode / mandate / advice / autopilot）
        │
  ┌─────┴─────────────────────────────┐
  │ ModeService                       │  模式与切换守卫
  │ AdviceService                     │  建议生命周期
  │ AutopilotController               │  授权、状态机、运行锁
  └─────┬─────────────────────────────┘
        │
  ExecutionService（唯一执行入口）
        │
  loop.Preview / loop.Execute + risk.Gate
        │
  SQLite（配置、建议、运行、流水）
```

核心原则：**模式只改变审批与授权，不复制执行链路。**

## 3. 领域模型与数据库

### 3.1 新增表

```sql
-- AI 自主授权配置
CREATE TABLE IF NOT EXISTS auto_mandates (
  user_id INTEGER PRIMARY KEY,
  max_total_weight REAL NOT NULL DEFAULT 0.8,
  max_single_weight REAL NOT NULL DEFAULT 0.2,
  max_positions INTEGER NOT NULL DEFAULT 8,
  max_order_amount REAL NOT NULL DEFAULT 0,
  max_daily_amount REAL NOT NULL DEFAULT 0,
  max_daily_trades INTEGER NOT NULL DEFAULT 6,
  min_cash REAL NOT NULL DEFAULT 0,
  daily_loss_limit_pct REAL NOT NULL DEFAULT 0.03,
  stop_loss_pct REAL NOT NULL DEFAULT 0.08,
  take_profit_pct REAL NOT NULL DEFAULT 0.15,
  cooldown_minutes INTEGER NOT NULL DEFAULT 60,
  interval_minutes INTEGER NOT NULL DEFAULT 30,
  universe_json TEXT NOT NULL DEFAULT '[]',
  exclude_st INTEGER NOT NULL DEFAULT 1,
  llm_fallback TEXT NOT NULL DEFAULT 'rules', -- rules / pause
  resume_on_restart INTEGER NOT NULL DEFAULT 0,
  version INTEGER NOT NULL DEFAULT 1,
  updated_at TEXT NOT NULL
);

-- AI 自主运行状态（配置与状态分离）
CREATE TABLE IF NOT EXISTS auto_runtime (
  user_id INTEGER PRIMARY KEY,
  status TEXT NOT NULL DEFAULT 'disarmed', -- disarmed/armed/paused/stopped
  paused_reason TEXT NOT NULL DEFAULT '',
  paused_until TEXT,
  last_run_at TEXT,
  next_run_at TEXT,
  day TEXT NOT NULL DEFAULT '',
  day_trades INTEGER NOT NULL DEFAULT 0,
  day_amount REAL NOT NULL DEFAULT 0,
  day_pnl REAL NOT NULL DEFAULT 0,
  consecutive_losses INTEGER NOT NULL DEFAULT 0,
  updated_at TEXT NOT NULL
);

-- 每次自动运行审计
CREATE TABLE IF NOT EXISTS auto_runs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL,
  plan_id INTEGER NOT NULL DEFAULT 0,
  trigger TEXT NOT NULL, -- schedule/manual/preopen
  status TEXT NOT NULL,  -- running/success/skipped/failed/paused
  market_state TEXT NOT NULL DEFAULT '',
  decisions_json TEXT NOT NULL DEFAULT '[]',
  trades_json TEXT NOT NULL DEFAULT '[]',
  rejects_json TEXT NOT NULL DEFAULT '[]',
  error TEXT NOT NULL DEFAULT '',
  summary TEXT NOT NULL DEFAULT '',
  started_at TEXT NOT NULL,
  finished_at TEXT
);

-- 模式切换审计
CREATE TABLE IF NOT EXISTS mode_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL,
  from_mode TEXT NOT NULL,
  to_mode TEXT NOT NULL,
  reason TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
```

### 3.2 扩展表

`ai_advice` 增加：

- `batch_id TEXT`
- `source TEXT`：preopen / intraday / manual
- `priority INTEGER`
- `expires_at TEXT`
- `evidence_json TEXT`
- `impact_json TEXT`
- `decided_at TEXT`
- `executed_at TEXT`
- `reject_reason TEXT`
- `outcome_pct REAL`
- `outcome_status TEXT`

`decision_logs` 增加：

- `mode TEXT`
- `advice_id INTEGER`
- `run_id INTEGER`
- `status TEXT`：proposed / accepted / rejected / executed / blocked
- `risk_json TEXT`

迁移方式：

- `schemaVersion` 从 `3` 升到 `4`。
- 新增 `migrateV4()`，用 `PRAGMA table_info` + `ALTER TABLE` 幂等加列。
- 旧建议统一回填 `expires_at = created_at + 30 分钟`。
- 旧自动用户迁移后 `auto_runtime.status = 'paused'`，强制重新授权，不能直接继续自动执行。

## 4. 后端模块设计

### 4.1 新模式包 `pkg/mode`

```go
const (
    Manual = "manual"
    Advise = "advise"
    Auto   = "auto"
)

func Valid(m string) bool
func CanTransition(from, to string) bool
func NeedsConfirmation(to string) bool
```

规则：

- `manual/advise -> auto` 必须要求 `confirm=true` 且存在有效授权。
- `auto -> manual/advise` 永远允许，切换时停止自动调度。
- 非法模式直接返回 `invalid_mode`。

### 4.2 新包 `pkg/autopilot`

文件：

- `mandate.go`：授权结构、默认值、校验、与全局配置合并。
- `guard.go`：运行前检查、决策过滤。
- `controller.go`：状态机、运行锁、暂停/恢复/停止/接管。

核心接口：

```go
type Controller interface {
    Status(uid int64) (Runtime, error)
    SaveMandate(uid int64, m Mandate) error
    Arm(uid int64, confirm bool) error
    Pause(uid int64, reason string) error
    Resume(uid int64) error
    Stop(uid int64, reason string) error
    Takeover(uid int64) error
    TryBeginRun(uid int64, trigger string) (RunGuard, error)
    FinishRun(uid int64, runID int64, result RunResult) error
}
```

运行前检查：

1. 当前模式必须是 `auto`。
2. 授权状态必须是 `armed`，不能是 `paused/stopped/disarmed`。
3. 必须在交易时段。
4. 行情时间不能过期。
5. 当日亏损、交易笔数、成交额未超限。
6. 不在连续亏损冷却期。
7. 同一用户没有正在运行的自动任务。

决策过滤：

- 买入：检查授权股票池、单笔金额、单票权重、总仓位、最低现金、每日成交额、每日笔数。
- 卖出：默认放行，用于止损/降风险；只有无行情、停牌等硬条件拒绝。
- 所有决策仍必须通过现有 `risk.Gate.Filter`。
- 被授权层拒绝的决策写入 `rejects_json`，不能静默丢弃。

### 4.3 新包 `pkg/advice`

职责：

- 生成建议（盘前/盘中/手动触发）。
- 建议去重、限额、过期。
- 建议详情、证据、持仓影响。
- 预览、采纳、拒绝、统计。
- 不直接下单；执行交给统一执行入口。

关键规则：

- `expires_at` 到期自动 `expired`。
- 同一用户、同一代码、同一方向，已有 pending 时不重复生成。
- 采纳前必须调用 `Preview`，返回价格、股数、金额、手续费、现金余额、持仓权重、集中度、风控结论。
- 采纳时重新校验行情和风控；价格变化超过阈值返回 `price_changed`，让用户重新确认。
- 采纳成功后才写 `accepted`；失败保持 pending 或标记 `blocked`。
- 拒绝必须记录原因，供后续统计。

### 4.4 统一执行入口 `cmd/web/execution.go`

新增：

```go
type ExecutionSource struct {
    Mode     string
    AdviceID int64
    RunID    int64
    Trigger  string
}

func (a *app) executeDecisions(ctx context.Context, src ExecutionSource, decisions []model.Decision) ([]model.Trade, error)
```

要求：

- 所有模式最终都走这一个函数。
- 使用每用户执行锁，避免手动、建议、自动同时改账户。
- 内部调用 `l.Execute`，保留现有 `risk.Gate` 二次校验。
- 成功后写 `decision_logs`，带 `mode/advice_id/run_id/status`。
- 自动运行额外写 `auto_runs`。
- 手动交易保留 `handleTrade`，但增加预览接口；不强行并入决策流水。

### 4.5 `cmd/web` 拆分

新增：

- `mode_handlers.go`：模式切换、授权确认。
- `advice_handlers.go`：建议列表、预览、采纳、拒绝、统计。
- `autopilot_handlers.go`：状态、暂停、恢复、停止、接管、运行记录。
- `autopilot_scheduler.go`：从 `v3_handlers.go` 迁出自动调度与盘前调度。
- `execution.go`：统一执行入口。

修改：

- `main.go`：初始化 `autopilot.Controller`、`advice.Service`；注册新路由；`loadAutoLoops` 只加载 `armed` 用户。
- `v3_handlers.go`：`saveAdvice` 改为调用 `advice.Service`；`handleAdvice` 改为预览/确认流程；`autoExecuteUser` 接入授权守卫和运行锁。
- `preopenStatus`：增加授权状态、暂停原因、下次运行时间。
- `config.go`：增加建议 TTL、生成间隔、自动最小间隔等默认配置。

## 5. API 变更

| 方法 | 路径 | 用途 |
|---|---|---|
| GET | `/api/me` | 返回 mode、mandate、autopilot 状态 |
| POST | `/api/me/mode` | 切换模式；auto 必须带 `confirm:true` |
| GET/PUT | `/api/me/mandate` | 读取/保存授权 |
| GET | `/api/me/autopilot` | 状态、风险预算、下次运行 |
| POST | `/api/me/autopilot` | arm / pause / resume / stop / takeover |
| GET | `/api/me/autopilot/runs` | 自动运行审计 |
| GET | `/api/advice?status=pending` | 建议队列，支持状态筛选 |
| POST | `/api/advice` | `preview / accept / reject` |
| GET | `/api/advice/stats` | 采纳率、命中率、收益统计 |
| POST | `/api/trade/preview` | 手动下单预览与风控检查 |

兼容策略：

- 保留 `/api/advice` 现有 GET/POST 入口，先扩展 action，不破坏旧前端。
- `handleMeMode` 保留旧请求格式；没有 `confirm` 时，切 auto 返回 `need_mandate`，由前端弹授权框。
- 旧 `handleRunAuto` 保留，但内部先走 autopilot 守卫。

## 6. 前端改造

### 6.1 布局

保留现有：

- 顶部三个 `.ai-mode-tab`。
- 每个 tab 内 `.ai-tab-cols` 双列：左 AI 建议，右决策流水。
- 左列 `.ai-advice-box` 圆角背景，摘要单行。
- `#main` 滚动位置和当前 tab 的恢复逻辑。

新增：

- tab 下方 `#modeAuthority`：一行显示“谁决策、AI 能做什么、是否会自动成交”。
- 自动 tab 顶部 `#autoStatusBar`：状态、授权摘要、风险预算、下次运行、暂停/接管按钮。
- 建议 tab 左列改为建议队列：待处理/已采纳/已忽略/已过期筛选。
- 建议详情弹窗 `#adviceDetailModal`。
- 授权设置弹窗 `#mandateModal`。
- 下单预览弹窗 `#orderPreviewModal`。
- 模式切换确认弹窗 `#modeSwitchModal`。

注意：`autoStatusBar` 放在双列上方，不放进左列，避免破坏两列顶部对齐。

### 6.2 交互

手动：

- 下单前调用 `/api/trade/preview`，展示手续费、现金、权重、风控结论。
- 增加“让 AI 看一眼”按钮，结果只做提示，不自动填单。
- 流水区显示手动交易与手动决策，不混入 AI 自动流水。

建议：

- 建议卡显示：方向、代码、股数、价格、信心、理由、风险、失效条件、有效期、持仓影响。
- 点击卡片打开详情；采纳打开下单预览；确认后才调用 accept。
- 忽略时可选原因；过期建议灰显，不能采纳。
- 顶部显示待处理数量，但不刷屏；只对高优先级发通知。

自主：

- 首次进入自动 tab 显示“未授权”空态，引导设置授权，不直接启动。
- 授权表单分组：仓位、交易、风险、运行。
- 启动前二次确认，展示授权摘要和风险提示。
- 运行中显示：状态、今日交易/亏损/成交额、下次运行、上次决策、暂停/接管。
- 暂停后不再执行；恢复需确认；停止/接管立即停止后续调度，不自动清仓。

### 6.3 前端代码组织

本版仍在 `page_v3.go` 内完成，但按区块命名，避免继续堆函数：

- `renderModeAuthority()`
- `renderAutoStatus()`
- `renderAdviceQueue()`
- `renderAdviceDetail()`
- `renderOrderPreview()`
- `renderMandateForm()`

v4.0.0 再考虑 `//go:embed` + `cmd/web/ui/` 拆分；本版不做大搬迁。

## 7. 分阶段实施

### Phase 0：基线（0.5 天）

- 备份 `data/aiguling.db`、`bin/web2.exe`。
- 记录当前 `/api/health`、当前模式、当前 tab。
- 跑 `go test ./...` 建立基线。
- 加 `schemaVersion=4`、新表、新列、迁移测试。

### Phase 1：自主安全（1.5 天）

- `pkg/mode`、`pkg/autopilot`。
- 授权 CRUD、状态机、运行锁。
- 自动调度接入守卫；重启默认暂停。
- 模式切换确认；自动 tab 状态条和授权弹窗。
- 验收：无授权不能启动；暂停后不执行；重复触发不并发。

### Phase 2：建议闭环（1.5 天）

- `pkg/advice`。
- 建议生成、去重、过期、队列状态。
- 预览/确认/拒绝；统计。
- 建议 tab 队列、详情、下单预览。
- 验收：采纳不会直接成交；过期不能采纳；拒绝有记录。

### Phase 3：手动增强（1 天）

- `/api/trade/preview`。
- 下单前风控提示、AI 第二意见、交易日志。
- 验收：预览金额/费用/权重与实际成交一致；硬风控仍拦截。

### Phase 4：审计与体验（1 天）

- 统一决策流水字段。
- 自动运行记录、模式切换记录。
- 通知分级、空态/错误态、刷新恢复回归。
- 验收：每笔自动成交能追到 run_id；刷新仍回到当前 tab 和滚动位置。

### Phase 5：可选重构（单独版本）

- `page_v3.go` 拆为 `cmd/web/ui/` 静态资源。
- 引入 `go:embed`，按页面拆 JS。
- 该阶段属于架构调整，版本走 `v4.0.0`，不与 v3.2.0 混合发布。

## 8. 测试与验收

### 8.1 自动化

- `pkg/mode`：合法/非法切换、auto 确认。
- `pkg/autopilot`：授权校验、预算过滤、暂停/恢复、重复运行锁。
- `pkg/advice`：去重、过期、预览、采纳失败不改状态。
- `pkg/store`：v3 -> v4 迁移幂等、旧数据回填。
- `cmd/web`：httptest 覆盖 mode/mandate/advice/autopilot 路由。
- 全量 `go test ./...`。

### 8.2 浏览器验收

1. 手动 tab：预览下单 → 确认成交 → 流水出现；AI 建议不自动执行。
2. 建议 tab：生成建议 → 详情 → 预览 → 确认 → 成交；拒绝/过期路径。
3. 自主 tab：未授权空态 → 设置授权 → 二次确认 → 启动 → 暂停 → 恢复 → 接管。
4. 无授权直接切 auto：被拦截并弹授权框。
5. 自动运行中再次点“立即执行”：提示已有任务，不并发。
6. 刷新页面：仍在当前 tab，滚动位置不变。
7. 服务重启：自动状态为 paused，不会自动下单。
8. 非交易时段：所有成交按钮禁用，盘前分析仍可生成。
9. Console 无 error/warn；网络请求无 4xx/5xx（预期业务错误除外）。

## 9. 版本与发布

按现有规则：

- 本次是 AI 决策模块重构，架构/内核不变：`3.1.0 -> 3.2.0`（Y+1）。
- 如果只做单点 BUG 修复：`3.2.1`。
- 如果同时做前端资源拆分、应用状态重构：`4.0.0`（X+1），单独发布。

发布前：

- 数据库备份。
- 二进制备份 `bin/web2_prev.exe`。
- 先跑迁移测试，再启动新二进制。
- 观察自动模式是否全部处于 paused，确认没有意外成交。
- 健康检查返回 `3.2.0`。

## 10. 风险与回滚

| 风险 | 处理 |
|---|---|
| 旧自动用户迁移后继续自动交易 | 迁移强制 paused，要求重新授权 |
| 自动任务并发 | 每用户运行锁 + `auto_runs.status=running` CAS |
| LLM 失败后误交易 | 默认 rules 降级但记录降级；可配置 pause |
| 建议过期后仍可采纳 | 服务端二次校验 `expires_at`，前端灰显 |
| 采纳时价格跳变 | 重新预览，返回 `price_changed` |
| 暂停被误解为清仓 | 明确“暂停只停止新单，不自动卖出” |
| 新表迁移失败 | 启动前备份；迁移失败拒绝启动并保留旧库 |
| UI 改动破坏刷新恢复 | 保留 `agl_nav_v1`、`agl_scroll_v1`，回归测试 |

回滚：

- 停止新二进制，恢复 `web2_prev.exe`。
- 恢复数据库备份；新表不影响旧版读取，但回滚时建议整库恢复。
- 保留 `mode_events`、`auto_runs` 作为审计，不删除。
