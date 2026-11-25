<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../../architecture.md)、[教程说明](../../../v2/README.md) 和 [CHANGELOG](../../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# SDD ledger — plan: docs/superpowers/plans/2026-09-24-console-phase3-training-lifecycle.md

Setup: 当前工作区非 Git 仓库，原生就地实施；每项以失败测试、聚焦回归和全量回归作为检查点。

Task 1: complete (训练控制协议仅在完整 optimizer/scaler/scheduler 更新后轮询；暂停/终止保存完整 checkpoint；8 focused tests passed).

Task 2: complete (三阶段 TrainTaskSpec、文件 revision 控制、paused/terminated 结果、保留阶段子目录的精确恢复路径、公开 exit_code 与硬终止确认；focused lifecycle/process/domain/API tests passed).

Task 3: complete (checkpoint/产物安全索引、隔离校验、有界文本预览、暂停引用保护、项目回收区删除；3 focused tests passed).

Task 4: complete (评估/基准复用 CLI 核心装配；生成流式迭代器在取消和异常路径关闭；11 focused/core regression tests passed).

Task 5: complete (回环 ServeTaskSpec、忙端口预检、Uvicorn started 就绪事件后才进入 running、受监督优雅停止、Chat Completions 保持不变；focused/API regression tests passed).

Task 6: complete (训练、checkpoint、评估、试验场、推理服务、基准页面与 ECharts 有界序列；二次强制终止对话框；lifecycle tests 2 passed; typecheck passed).

Task 7: CPU 集成验收覆盖安全暂停、checkpoint 恢复、完成和生成适配；浏览器验收覆盖完整生命周期导航与任务创建。
