<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../../architecture.md)、[教程说明](../../../v2/README.md) 和 [CHANGELOG](../../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# SDD ledger — plan: docs/superpowers/plans/2026-09-24-console-phase4-monitoring-release.md

Setup: 当前工作区非 Git 仓库，原生就地实施；监控故障与训练状态完全隔离。

Task 1: complete (标准库主机/磁盘采样、计数器回退保护、十秒 SQLite 汇总、原始 deque 与查询点数双重上限；3 focused tests passed).

Task 2: complete (NVML 惰性可选适配器，unsupported/permission_denied/driver_error 能力状态；未安装 NVML 时可启动；2 focused tests passed；仅声明 monitoring extra，未安装依赖).

Task 3: complete (磁盘阈值规则、去重/恢复告警、alerts/telemetry API、checkpoint 临时写失败保持旧索引；11 focused/regression tests passed).

Task 4: complete (result→验证进程身份→缺失进程的证据顺序；可收养已证明 worker，不自动结束 stale heartbeat；5 focused/process tests passed).

Task 5: complete (主机/GPU 监控、能力空态、LTTB 双重下采样、告警时间线；monitoring tests 2 passed; typecheck passed).

Task 6: complete (token/origin/host 回归、任务路径仅允许服务端别名/runs 根、worker crash 不误报完成、WebSocket 自动重连、危险对话框焦点与 Escape 恢复；backend focused tests passed).

Task 7: complete (路由懒加载、生产静态资源、wheel/空闲资源测试、Windows 构建脚本、控制台运维文档；初始 JS 292.97 kB，ECharts Canvas 独立懒加载 chunk；distribution tests 2 passed).
