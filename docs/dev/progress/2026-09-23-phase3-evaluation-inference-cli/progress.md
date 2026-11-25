<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../../architecture.md)、[教程说明](../../../v2/README.md) 和 [CHANGELOG](../../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# SDD ledger — plan: docs/superpowers/plans/2026-09-23-phase3-evaluation-inference-cli.md

Setup Ruling: 非 Git 工作区且 Bash 辅助脚本不可执行，继续手工账本和逐任务测试。若判断错误，代价是无自动 review package。

Pre-flight: Task 1 produces GenerationEngine consumed by Tasks 2, 4, 5, 6.
Pre-flight: Task 2 produces Evaluator consumed by CLI Task 3 and integration Task 6.
Pre-flight: Task 3 produces CLI consumed by Task 6 and later resource benchmark.
Pre-flight: Tasks 4-5 share create_app and concurrency lifecycle; schemas remain stable between non-streaming and streaming.

Task 1: 完成。GenerationEngine 统一输入、上下文、停止原因和 usage；3 项生成测试通过。
Task 1 Ruling: Transformers 5 的 apply_chat_template 返回 BatchEncoding，必须读取 input_ids，不能直接 list()。
Task 2: 完成。Evaluator 按有效 token/样本加权，原子写入 JSON 与文本报告；3 项测试通过。
Task 3: 完成。统一 argparse CLI 与 console script 已注册；旧入口保留；2 项测试通过。
Task 4: 完成。严格 Pydantic schema、非流式响应、实际 usage 与并发信号量；3 项测试通过。
Task 5: 完成。SSE role/content/finish/[DONE]、异常脱敏、迭代器清理与槽位释放；2 项测试通过。
Task 6: 完成。CPU 上验证训练中断、精确恢复、评估、生成与非流式 API；文档已更新。
Task 6 Ruling: 无本地训练语料且集成测试不得下载数据，prepare 的文件级行为由独立 manifest/data 测试覆盖，端到端使用合成张量。
