<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../../architecture.md)、[教程说明](../../../v2/README.md) 和 [CHANGELOG](../../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# SDD ledger — plan: docs/superpowers/plans/2026-09-24-console-phase2-frontend-core.md

Setup: Ruling: current workspace is not a Git repository, so execute in place without implicit Git initialization — cost if wrong: no commit-level rollback; rely on focused tests and this ledger.

Setup: user authorized completing all planned tasks, including the explicitly listed frontend dependencies.

Pre-flight: Task 1 produces the Vite/TypeScript workspace consumed by all later tasks; Node 24.13.0 and npm 11.6.2 are available.

Pre-flight: Task 2 produces AppShell/theme state consumed by Tasks 4-6; routes and labels match the spec.

Pre-flight: Task 3 produces HTTP/event clients consumed by Tasks 4-6; cursor semantics match Phase 1 API.

Pre-flight: Task 4 produces task primitives consumed by Task 6 and Phase 3; server `allowed_actions` remains authoritative.

Pre-flight: Task 5 adds config/data APIs consumed by their frontend views; paths remain server-owned aliases.

Pre-flight: Task 7 packages the build produced by Tasks 1-6; FastAPI remains the only production server.

Task 1: Ruling: TypeScript 6 removed `baseUrl` and current Vite types require Vitest's `defineConfig` for the `test` key — use relative path mappings and `vitest/config` rather than downgrading — cost if wrong: future toolchain updates may require another config adjustment.

Task 1: complete (dependencies locked; typecheck passed; Vitest found zero tests and exited 0 as configured; production build completed).

Task 2: complete (theme/navigation tests → 4 passed; TypeScript strict typecheck passed).

Task 3: complete (HTTP/cursor tests → 5 passed; TypeScript strict typecheck passed).

Task 4: complete (任务列表、服务端授权动作、详情抽屉与虚拟日志；组件测试 2 passed；typecheck passed).

Task 5: complete (配置/数据只读 API 与页面、类型化校验和运行时解析；Python 2 passed；前端 1 passed；重型硬件导入改为请求时延迟加载).

Task 6: complete (总览、首次运行引导、doctor/prepare 快捷入口；组件测试 2 passed；Edge E2E 2 passed).

Task 6: Ruling: 项目安装的是 `playwright` 完整包而非 `@playwright/test`，测试导入统一使用 `playwright/test` — cost if wrong: 若未来切换精简测试包需同步改回导入路径。

Task 7: complete (Vite 生产构建、FastAPI 静态挂载、Python 静态回退测试 2 passed；构建产物已同步到包内 static 目录).

Cross-cutting: 浏览器同源 GET 通常不发送 Origin；只读 GET/HEAD/OPTIONS 在令牌和 Host 有效时允许缺省 Origin，若提供 Origin 仍严格校验；所有变更请求和 WebSocket 继续强制可信 Origin（安全/API focused tests 10 passed, 1 skipped）。
