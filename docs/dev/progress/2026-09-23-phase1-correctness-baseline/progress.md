<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../../architecture.md)、[教程说明](../../../v2/README.md) 和 [CHANGELOG](../../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# SDD ledger — plan: docs/superpowers/plans/2026-09-23-phase1-correctness-baseline.md

Setup Ruling: 当前目录不是 Git 仓库，无法创建 worktree、提取 BASE 或提交；在用户已授权的独立工作区原地实施，以逐任务测试和本账本替代提交边界。若判断错误，代价是缺少 Git 级回滚点，但不会扩大文件写入范围。

Setup Ruling: sdd-workspace/task-start/task-done Bash 脚本因 Windows Bash 服务 E_ACCESSDENIED 无法运行；手工维护同格式账本并直接执行计划测试。若判断错误，代价是缺少脚本自动生成的 review package。

Pre-flight: Task 2 produces validated config and RuntimePlan.warn_threshold consumed by Tasks 4-5; names are consistent.
Pre-flight: Task 3 changes generate behavior consumed by existing training sample generation and server; EOS is supplied by tokenizer at call sites.
Pre-flight: Task 4 produces partial-group normalization consumed by Task 5 common training loop; helper remains in trainer module for Phase 1.
Pre-flight: Task 5 centralizes OOM flow consumed by three stage entry points; DPO uses the same retry controller through callbacks.
Pre-flight: Task 6 depends on Task 5 logger lifecycle and checkpoint naming; no conflict found.

Task 1: Ruling: 采用 `core.output.make_console_safe()` 统一将不可编码字符替换，而不是仅修改测试状态文本；原因是 Windows 主程序同样包含状态符号。若判断错误，代价是旧控制台显示 `?`，但进程不会中断。
Task 1: complete (no git commits; tests: `python tests/test_regressions.py` → 1/1 pass; `PYTHONIOENCODING=gbk python tests/test_core.py` → 11/11 pass)
Task 2: Ruling: 配置加载时把 YAML 科学计数法字符串规范化为数值；否则新增范围校验会暴露原配置中的字符串类型。若判断错误，代价是非法数字更早失败，但不会改变合法配置值。
Task 2: complete (no git commits; tests: `python tests/test_regressions.py` → 3/3 pass; `PYTHONUTF8=1 python tests/test_core.py` → 11/11 pass)
Task 3: complete (no git commits; tests: `python tests/test_regressions.py` → 6/6 pass; `PYTHONUTF8=1 python tests/test_core.py` → 11/11 pass)
Task 4: complete (no git commits; tests: `python tests/test_regressions.py` → 7/7 pass; `PYTHONUTF8=1 python tests/test_core.py` → 11/11 pass)
Task 5: Ruling: Phase 1 采用“整次阶段起点 CPU 权重快照”回滚，而非 epoch 内精确恢复；这是在 Phase 2 完整 CheckpointManager 前能保证不保留部分更新的最小安全实现。若判断错误，代价是 OOM 后重复本次阶段且增加一份 CPU 权重内存。
Task 5: complete (no git commits; tests: `python tests/test_regressions.py` → 8/8 pass; `PYTHONUTF8=1 python tests/test_core.py` → 11/11 pass)
Task 6: complete (no git commits; tests: compileall pass; `python tests/test_core.py` → 11/11 pass; `python tests/test_regressions.py` → 9/9 pass)
