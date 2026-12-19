# AI股灵 v4.5.0 部署说明（Windows · 无 Docker）
> 版本提示（v7.13.0）：管理端已收敛为 9 个一级模块 / 27 个页签，详见 [v7.13.0 管理端重构报告](V7.13.0_ADMIN_REFACTOR_REPORT.md)。


## 1. 环境要求

- Windows 10/11 x64
- 无需安装 Go / 数据库；发行包自带 `bin\web2_v4.5.0.exe` 与内嵌 SQLite
- 可访问外网（腾讯/新浪/搜狐/东方财富行情，东方财富/新浪资讯）

## 2. 目录结构

```
aiguling/
├─ bin/web2_v4.5.0.exe          # 主程序（约 12.3MB，-s -w 构建）
├─ config.json           # 运行配置（账号、资金、LLM、榜单）
├─ data/                 # 自动生成：SQLite、令牌密钥、日志
├─ scripts/              # start/stop/restart/build 脚本
├─ docs/                 # 部署、用户、存储、UI 文档
└─ README.md
```

## 3. 启动 / 停止

双击 `scripts\start.bat`（后台静默，无命令行窗口），或 PowerShell：

```powershell
scripts\start.bat
```

- 玩家端：<http://localhost:8800>
- 管理端：<http://localhost:8900/admin>（使用已配置的管理员账号；不要把管理员账号用于玩家端登录）
- 玩家端口的 `/admin` 会自动跳转到管理端口，但管理页面与管理 API 只在 8900 提供
- 停止：`scripts\stop.bat`（同时释放 8800/8900）
- 重启：`scripts\restart.bat`

## 3.1 启动方式：完全手动（无自启、无守护）

**不注册任何计划任务，服务也不常驻自愈。进程退出即停止全部工作，必须人工重新启动。**

| 操作 | 命令 |
| --- | --- |
| 启动 | `scripts\start.bat`（内部调用项目根 `start.bat`，需先 `scripts\build.bat` 产出 `bin\web2_v*.exe`） |
| 停止 | `scripts\stop.bat`（同时释放 8800/8900） |
| 重启 | `scripts\restart.bat` |
| 状态 | `curl http://127.0.0.1:8800/api/health` |

设计约定（2026-12-17 变更）：

- 服务进程退出后，AI 决策、行情采集、定时任务**全部停止**，不会自动恢复，也不会有任何后台进程替你拉起。
- 计划任务 `AI股灵-开机自启`、`AI股灵-进程守护` 已删除。前者的每次触发都会在桌面闪一次黑窗，后者每 5 分钟一次。
- 8 个 `AI股灵-前向采集-*` 计划任务已**禁用**（保留定义，需要时 `Enable-ScheduledTask -TaskName "AI股灵-前向采集-EOD"` 恢复，或 `Disable-ScheduledTask` 再次关闭）。
- `scripts\watch.bat` / `scripts\watch_web.ps1` 是早期 watchdog（每 60 秒探活并拉起），**与手动模式冲突，不要使用**；如需彻底清理可直接删除这两个文件。

端口可用环境变量覆盖：

```powershell
$env:AIGULING_PORT="9000"          # 玩家端
$env:AIGULING_ADMIN_PORT="9001"    # 管理端
.\bin\web2_v4.5.0.exe
```

两个端口必须不同。默认仅监听 `127.0.0.1`，不对外网开放；如需局域网访问，显式设置 `$env:AIGULING_BIND="0.0.0.0"`（管理端也可单独设置 `AIGULING_ADMIN_BIND`），并自行配置防火墙与 HTTPS 反向代理。若管理端通过反向代理映射到其他公开地址，可设置 `AIGULING_ADMIN_PUBLIC_URL`，玩家端口跳转与管理端同源校验都会使用该地址。

管理端写请求会校验浏览器来源（`Origin`/`Referer`/`Sec-Fetch-Site`），反向代理应保留 `Host` 与 `X-Forwarded-Proto`，或配置 `AIGULING_ADMIN_PUBLIC_URL`。审计与登录记录的客户端 IP 默认取 TCP 对端地址；只有来源在 `AIGULING_TRUSTED_PROXIES`（IP 或 CIDR，逗号分隔）中时才会解析 `X-Forwarded-For`。

需要由程序直接提供 HTTPS 时，设置证书与私钥路径后启动：

```powershell
$env:AIGULING_TLS_CERT="D:\certs\aiguling.crt"
$env:AIGULING_TLS_KEY="D:\certs\aiguling.key"
scripts\start.bat
```

未配置 TLS 且监听非回环地址时，启动日志会打印明文传输警告。玩家与管理员令牌均保存在 HttpOnly + SameSite=Strict Cookie 中，页面脚本不可读取；改密、禁用、重置会立即吊销旧令牌。同一账号登录失败 5 次后锁定 15 分钟，不区分来源 IP；管理员登录另有 IP 维度限流，限流期间持有正确凭据仍可登录，成功登录后失败计数清零。

首次启动自动生成随机管理员口令并写入 `data\INITIAL_ADMIN_PASSWORD.txt`（0600）；也可用 `$env:AIGULING_ADMIN_PASSWORD` 指定初始口令。登录后请立即在管理端修改密码。

## 4. 构建（开发）

```powershell
$env:GOPROXY="https://goproxy.cn,direct"
$env:GOTOOLCHAIN="local"
go build -ldflags "-s -w" -o bin\web2_v4.5.0.exe .\cmd\web
```

> 必须带 `-ldflags "-s -w"`：产物约 12.3MB。不加时约 16.7MB，可能被本机安全策略判为可疑并在构建后删除。本项目不做混淆/加壳，避免杀软误报。

## 5. 配置要点（config.json）

| 段 | 字段 | 说明 |
|---|---|---|
| game | max_capital / min_deposit | 单账户累计上限 100 万 / 单次最低 1 万 |
| game | min_positions / max_positions | 持仓 5–10 只（常规卖出不得跌破下限，止损除外） |
| game | max_single_weight | 单票最大权重 25% |
| game | max_users | 注册人数上限，0=不限 |
| rank | settle_time / top_n | 每日 15:05 结算 / 榜单 100 名 |
| llm.models / llm.default_model_id | 平台模型目录与默认模型 | 可配置多个模型（id、展示名、备注、接口协议、Base URL、API Key、模型名、启用、允许玩家选择、独立日预算）；`default_model_id` 指定平台默认模型；**默认全部为空/零值，无内置模型或凭据**，必须在管理端配置中心逐项输入保存 |
| llm.* | 大模型全局运行参数 | 总开关、超时、共享日预算、允许会员自接、工具轮次、决策优先、重试/熔断、自进化等；**默认全部为空/零值**，必须在管理端配置中心填写 |
| web_search | provider | `builtin` 内置检索，或 `tavily/serper/bocha` |
| auto_execute | interval_minutes | AI 自主模式的决策间隔（分钟） |

平台模型目录与全局参数通过管理端配置中心保存写入 `config.json` 并热更新（直接修改文件后需重启生效）；玩家的模型选择偏好保存到 `user_llm.selected_model_id`（`self:<id>` 表示某个自建模型），玩家自接模型配置须在网页「设置 → AI 模型」显式输入，多个模型加密保存到 `user_llm_models` 并即时生效。升级到 schema 28 时，旧版单模型会迁移为玩家的第一条自建模型记录，原有配置与选择保持不变。

## 6. 数据与备份

- 数据库：`data/aiguling.db`（WAL 模式，另有 `-wal/-shm`）；`data/` 只存数据库文件
- 令牌密钥：`secrets/token.key`（删除会导致所有登录态失效）
- 用户 API Key 加密密钥：`secrets/secret.key`
- 管理员初始口令：`secrets/INITIAL_ADMIN_PASSWORD.txt`
- 运行日志：`logs/web_<版本>.err.log`
- 备份：`backups/`（管理端生成的 zip）、`backups/manual/`（升级前手工备份）、`backups/legacy/`（历史库）

自动备份默认每天 02:00 生成到 `backups/aiguling-auto-backup-*.zip` 并保留最近 14 份；可用 `AIGULING_AUTO_BACKUP=0` 关闭，用 `AIGULING_BACKUP_HOUR`（0-23）与 `AIGULING_BACKUP_KEEP`（1-365）调整。

从 v2 升级：首次启动自动把旧表重命名为 `*_v2` 并迁移到多租户 schema，旧数据归管理员（user_id=1），迁移后原表删除；升级前请先备份 `data`。

## 7. 定时任务（进程内）

| 时间 | 任务 |
|---|---|
| 交易时段每分钟检查 | AI 自主用户按 `interval_minutes` 决策下单 |
| 每日 15:05 | 排行榜结算（Modified Dietz，剔除出入金） |
| 每日 15:30 | 候选池日线 + 交易日历 + 分红送配落库 |

管理员可在「管理端 → 结算与同步」一键结算/同步，或调用 API：

```powershell
# 登录后使用 HttpOnly Cookie 会话（推荐）
$s = New-Object Microsoft.PowerShell.Commands.WebRequestSession
Invoke-RestMethod -Method Post -WebSession $s -Uri http://localhost:8900/api/admin/login `
  -ContentType 'application/json' -Body (@{username='管理员账号';password='管理员密码'} | ConvertTo-Json)
Invoke-RestMethod -Method Post -WebSession $s http://localhost:8900/api/admin/settle
Invoke-RestMethod -Method Post -WebSession $s http://localhost:8900/api/admin/sync
```

## 8. 常见问题

- **页面能开但数据为空**：检查 `logs/web_<版本>.err.log`；行情源被限流时等待 1–2 分钟或手动触发 `/api/admin/sync`。
- **登录态重启后失效**：确认 `secrets/token.key` 存在且未被删除。
- **端口占用**：`netstat -ano | findstr ":8800 :8900"`，先运行 `scripts\stop.bat`；或改 `AIGULING_PORT` / `AIGULING_ADMIN_PORT`。
- **杀软拦截**：将 `bin\web2_v5.3.0.exe` 加入信任；不要使用加壳版本。
