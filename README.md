# AI股灵 v7.41.4 · 投资达人

一款贴近真实 A 股的网页模拟投资游戏：真实行情同步、AI 建议 / AI 自主两种执行方式、风险 / 平衡 / 稳重三档风险风格、平台多模型与玩家自接模型、每日 15:05 投资达人榜。

## 核心目标（不可修改）

在遵守中华人民共和国法律法规、交易所规则、账户授权与资金风控的前提下，像普通投资者一样合法使用股票操作能力，**优先追求短期（未来 1–2 个交易日）获利，其次兼顾长期（数周至数月）获利**。目标编译在 `pkg/charter`，强制注入 AI 决策提示词并有 SHA-256 防篡改测试，详见 [docs/CORE_OBJECTIVE.md](docs/CORE_OBJECTIVE.md)。

## 快速开始

```powershell
# 后台启动（隐藏窗口运行，不弹控制台）
scripts\start.bat

# 停止 / 重启
scripts\stop.bat
scripts\restart.bat
```

- 玩家端：<http://localhost:8800>；管理端：<http://localhost:8900/admin>
- 首次启动管理员随机口令写入 `secrets\INITIAL_ADMIN_PASSWORD.txt`，登录后请立即修改并妥善保管。
- 启动脚本自动选择 `bin\` 下最新构建的 `web2_v*.exe`；不注册计划任务，进程退出即停止。
- 数据库：当前 `config.json` 使用 MySQL（`storage.type=mysql`），本地与线上保持同一套 MySQL 结构。

## 当前能力

- **全市场选池与短期策略**：面向全 A 股扫描，默认策略 `swing_v1`，并支持 `t1_rotation_v2` 等短线策略；支持 AI 建议与 AI 自主执行，AI 自主启用后仅人工手动停止 / 暂停 / 接管才会终止。
- **三档风险风格**：风险模式 / 平衡模式 / 稳重模式，实时引擎与回测共用参数，详见 [docs/RISK_MODES.md](docs/RISK_MODES.md) 与 [docs/RISK_POLICY.md](docs/RISK_POLICY.md)。
- **决策与复盘**：AI 决策（含被风控拒绝的动作）与候选评分前 30 名写入 `decisions(kind='record')`，供日复盘、执行质量与管理端统计使用；每日收盘复盘并生成下一交易日参考条件。
- **多模型接入**：管理端维护平台模型目录与默认模型；玩家可选择平台模型或自行接入多个模型，模型失败时回退量化策略草案。
- **交易与风控**：统一订单网关、T+1、涨跌停 / 停牌校验、组合风控、强制止损止盈与盘中快速退出。
- **行情与资讯**：腾讯行情为主、多源自动切换；资讯中心聚合中文财经源，支持板块、公告、研报、宏观日历与自选股优先。
- **管理控制台**：独立端口与登录态，覆盖运营概览、用户、市场与数据、交易与资金、AI 决策、榜单与运维、审计与安全、系统与配置。
- **交互页**：市场脉搏、操作复盘、条件预测与盘面问答，位于左侧导航「AI」之后，详见 [docs/INTERACT.md](docs/INTERACT.md)。
- **每日任务与段位**：注资、成交、持仓、采纳建议任务与青铜→钻石段位；排行榜每日 15:05 结算。

## 文档

- [系统核心目标](docs/CORE_OBJECTIVE.md)
- [三档风险风格](docs/RISK_MODES.md) · [风控政策](docs/RISK_POLICY.md) · [风险模式回测](docs/RISK_MODE_BACKTEST.md)
- [交互页说明](docs/INTERACT.md) · [UI 组件规范](docs/UI_STYLE_GUIDE.md) · [P5 压测与混沌工具](docs/P5_SOAK_BENCH_CHAOS.md)
- [回测基线与验证记录](docs/backtests/README.md)

## 构建与验证

```powershell
scripts\build.bat
go test ./...
```

- 构建产物带 `-s -w`，输出到 `bin\`；版本规则：X=架构/内核，Y=模块级代码，Z=功能/BUG 修复。
- 当前版本 **v7.41.4**：已下线证据页与天梯页，清理前向评估、漏斗与回填数据，保留决策/候选留痕及排名能力。
