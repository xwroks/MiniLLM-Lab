<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../../architecture.md)、[教程说明](../../../v2/README.md) 和 [CHANGELOG](../../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# SDD ledger — plan: docs/superpowers/plans/2026-09-23-phase2-unified-training-core.md

Setup Ruling: 非 Git 工作区且 Bash 计划脚本不可执行，沿用 Phase 1 的手工账本与逐任务测试门禁。若判断错误，代价是无 Git 提交范围与自动 review package。

Pre-flight: Task 1 produces ExperimentConfig consumed by Tasks 2, 4, 5, 6; configuration names follow the approved spec.
Pre-flight: Task 2 produces DataManifest and datasets consumed by Tasks 5-6; fingerprint fields align with Task 4 compatibility metadata.
Pre-flight: Task 3 produces StageStrategy consumed by Trainer in Task 5 and entry points in Task 6; StageOutput is stable.
Pre-flight: Task 4 produces TrainerState and CheckpointManager consumed by Task 5; checkpoint compatibility uses Task 1/2 fingerprints.
Pre-flight: Task 5 produces Trainer.fit consumed by Task 6; no interface conflict found.

Task 1: Ruling: 配置 dataclass 保持可变以兼容现有教学测试和运行时计划修改；配置指纹仍基于规范化快照。若判断错误，代价是调用方可在加载后修改配置，因此运行记录必须保存最终 resolved config。
Task 1: complete (no git commits; tests: config schema 3/3, regressions 9/9, core 11/11 pass)
Task 2: complete (no git commits; tests: data manifest 3/3 pass; compileall pass)
Task 3: complete (no git commits; tests: stage strategies 3/3, core 11/11 pass)
Task 4: complete (no git commits; tests: checkpoint manager 3/3 pass)
Task 5: Ruling: 统一 Trainer 默认每次完整 optimizer update 保存恢复点，以优先保证精确恢复；磁盘频率优化延后通过 `checkpoint_every_updates` 配置。若判断错误，代价是默认 checkpoint I/O 较高，但不会牺牲正确性。
Task 5: complete (no git commits; tests: unified trainer 2/2 pass)
Task 6: Ruling: 旧三个入口改为薄包装器并默认严格要求上游 checkpoint；不再静默从随机初始化进入 SFT/DPO。若判断错误，代价是教学演示少了“强行跑通”路径，但避免生成无意义结果被误认为有效训练。
Task 6: complete (no git commits; tests: training pipeline 2/2, core 11/11, compileall pass)
