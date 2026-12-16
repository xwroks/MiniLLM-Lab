# AI股灵 v3.2.4 存储设计

## 1. 总览

单文件 SQLite（`data/aiguling.db`，WAL）。所有业务表带 `user_id`，实现多租户隔离；`users` 为账号主表。

## 2. 表清单

| 表 | 主键/索引 | 用途 |
|---|---|---|
| users | id, username UNIQUE | 账号、昵称、头像、角色、状态、风险偏好 |
| user_llm | user_id PK | 玩家模型选择（`selected_model_id`：平台默认/平台模型/`self:<id>`）、模式、联网开关；旧版单模型字段保留兼容 |
| user_llm_models | id, user_id | 玩家自建的多个模型（展示名、协议、Base URL、Key 加密存储、模型名、日预算、联网开关、启用状态） |
| accounts | user_id PK | 现金、累计投入、总成本、累计手续费 |
| positions | user_id+code | 持仓、成本、现价、市值、买入日、止损状态 |
| trades | id, user_id+time | 成交流水（买卖、股数、价格、费用、印花税、原因） |
| orders | id, user_id | 委托（当前撮合即时成交，保留表结构） |
| cash_flows | id, user_id+time | 注资/提现流水 |
| daily_ledger | user_id+date | 每日资产快照（总资产、现金、市值、盈亏） |
| rankings | date+user_id, date+rank | 每日榜单（收益率、净流入、成交数、异常标记） |
| ai_advice | id, user_id+status, user_id+status+expires_at | AI 建议（待处理/采纳/忽略/过期；批次、来源、优先级、有效期、证据、影响、结果） |
| ai_traces | id, user_id+date | LLM 调用流水（模型、耗时、token、降级原因、摘要、prompt_version/prompt_hash 提示词版本、review_rejects_json 复核拒绝明细） |
| system_logs | id, user_id+id, category+id | 失败日志（分类、来源、原文、去重键、时间） |
| decision_logs | id, user_id+date | 决策流水（模式、建议ID、运行ID、状态、风控快照、是否执行） |
| auto_mandates | user_id PK | AI 自主授权（仓位、金额、笔数、亏损、止损止盈、股票池、版本） |
| auto_runtime | user_id PK | 自主运行状态（armed/paused/stopped/disarmed、当日计数、上次/下次运行） |
| auto_runs | id, user_id+started_at | 每轮自主运行审计（触发、计划、决策、成交、拒绝、状态） |
| mode_events | id, user_id+created_at | 模式切换审计（来源、目标、原因） |
| daily_bars | code+date | 候选池日线（前复权，源 tencent-qfq） |
| stock_meta | code PK | 板块、涨跌停比例、状态 |
| corporate_actions | code+ex_date | 除权除息（每股现金、送转比例） |
| trading_calendar | date PK | 真实交易日历（由上证指数日线生成） |
| audit_log | id | 管理操作审计 |

## 3. 关键口径

- **总资产** = 现金 + Σ(持仓股数 × 最新价)
- **累计收益率** = (总资产 − 累计投入) / 累计投入
- **当日收益率**（榜单）= Modified Dietz：
  `ret = (期末资产 − 期初资产 − 净流入) / (期初资产 + 0.5 × 净流入)`
  新用户首日以累计投入为分母、初始入金不计为当日流入
- **异常标记**：|当日收益率| > `rank.mark_abnormal_pct`（默认 20%）
- **手续费**：佣金 max(成交额×0.00025, 5)；印花税 卖出×0.0005；过户费 双边×0.00001

## 4. 迁移

v2 → v3 首次启动：
1. 旧表改名为 `*_v2`
2. 建 v3 表
3. 旧账户/持仓/成交/账本归 `user_id=1`（管理员）
4. 删除 `*_v2`

v3 → v4（v3.2.0）：
1. 给 `ai_advice` 补批次、来源、优先级、有效期、证据、影响与结果字段
2. 给 `decision_logs` 补模式、建议/运行关联、状态与风控快照
3. 新建 `auto_mandates`、`auto_runtime`、`auto_runs`、`mode_events`
4. 旧 pending 建议按创建时间补 30 分钟有效期；旧 auto 用户初始化 `auto_runtime.status='paused'`

迁移幂等，可重复启动；升级前备份 `data/`。迁移代码：`pkg/store/sqlite.go` 的 `migrateV2()` / `migrateV4()`。

## 5. 备份与恢复

```powershell
# 停服冷备
Copy-Item data -Destination data_backup -Recurse

# 运行中热备
sqlite3 data/aiguling.db ".backup data/backup_$(Get-Date -f yyyyMMdd).db"
```

恢复：停止服务 → 用备份替换 `data/aiguling.db`（连同 `-wal/-shm` 删除）→ 启动。

## 6. 容量

15 只候选池 × 250 交易日 ≈ 3,765 行日线/年，单库 < 10MB；百人规模一年内 < 100MB。

## 公司行为幂等

- `corporate_actions`：分红/送转原始记录（code, ex_date, type）
- `corporate_applied`：用户级已应用标记（user_id, code, ex_date），防止重复分红/送转
- `system_logs`：专用失败日志；`category` 为错误类型（llm_auth/llm_session/llm_rate/llm_network/llm_format/llm_other/data/trade/system），`dedupe_key` 用于历史 `ai_traces` 回填幂等
