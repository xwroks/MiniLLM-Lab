<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../../architecture.md)、[教程说明](../../../v1/README.md) 和 [CHANGELOG](../../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# SDD ledger — plan: docs/superpowers/plans/2026-09-23-phase4-resource-optimization-and-release.md

Setup Ruling: 非 Git 工作区且 Bash 辅助脚本不可执行，继续手工账本和逐任务测试。

Pre-flight: Task 1 runtime profile feeds benchmark and run artifacts.
Pre-flight: Task 2 batching is independent of Task 3 reference cache; both feed final resource assessment.
Pre-flight: Task 4 benchmark consumes profiles; Task 5 artifacts consumes resolved runtime plan.
Pre-flight: Task 6 begins only after Tasks 1-5 and regression suites pass.

Task 1: 完成。三个资源档位、纯决策、来源记录及 user > profile > auto 优先级测试通过。
Task 1 Ruling: 显式值为 `auto` 代表委托决策，不得错误地覆盖 profile 默认值。
Task 2: 完成。实际长度 memmap、确定性局部分桶、epoch/recovery 语义和 padding 指标已接入。
Task 3: 完成。DPO float32 参考缓存、四项指纹、完整标记及在线/缓存 loss 与梯度等价测试通过。
Task 3 Ruling: Windows 下长期持有 memmap 会阻止目录清理；缓存加载后复制两个一维 float32 数组并关闭句柄，磁盘构建仍使用 memmap。
Task 4: 完成。CPU/CUDA 可重复基准、unavailable 语义与 CLI benchmark 已实现。
Task 5: 完成。唯一 run ID、原子 JSON、环境/Git 状态和 running/completed/failed/interrupted 生命周期已接入 Trainer/Evaluator。
Task 6: 完成。compileall、19 个测试脚本共 66 项检查通过；本机 minimal/balanced CUDA 基准已记录；架构、FAQ、CHANGELOG 和 94/100 复评报告已完成。
Task 6 Ruling: 4GB/8GB 为合成硬件决策覆盖，未作为实体硬件吞吐保证；真实全量三阶段因本地无数据而列为剩余验收项。
