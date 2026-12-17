<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v1/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# Phase 3 Evaluation Inference and CLI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 建立统一评估、生成引擎、命令行入口和受控的 OpenAI Chat Completions 服务。

**Architecture:** `Evaluator` 订阅 Trainer 事件但可独立运行；`GenerationEngine` 是所有生成路径的唯一实现；CLI 和 FastAPI 只做参数解析、协议转换和生命周期管理。

**Tech Stack:** Python、PyTorch、FastAPI、Pydantic、Uvicorn、标准库 argparse 与 asyncio。

**Spec:** `docs/superpowers/specs/2026-09-23-low-resource-system-redesign.md`

## Global Constraints

- 不新增运行时依赖。
- 服务默认监听 `127.0.0.1`，默认并发 1。
- API 只声明并实现 Chat Completions 子集。
- CLI、训练样本和 API 必须共用 `GenerationEngine`。
- 所有指标输出同时具有人类可读文本和结构化 JSON。

## Review Focus

- prompt 已占满上下文时不得继续前向。
- 多请求并发不得绕过显存并发限制。
- 客户端中断 SSE 时必须释放生成槽位。
- 空 assistant mask、空消息和非法采样参数必须返回明确错误。
- usage token 数必须来自实际输入和实际生成结果。

---

### Task 1: 统一 GenerationEngine

**Files:**
- Create: `llm_lab/inference/__init__.py`
- Create: `llm_lab/inference/generation.py`
- Create: `llm_lab/inference/context.py`
- Test: `tests/test_generation_engine.py`
- Modify: `pipeline/model/architecture.py`

**Interfaces:**
- Produces: `GenerationRequest`、`GenerationResult`、`GenerationChunk`。
- Produces: `GenerationEngine.generate(request) -> GenerationResult`。
- Produces: `GenerationEngine.stream(request) -> Iterator[GenerationChunk]`。

- [ ] **Step 1: 写采样和上下文失败测试**

覆盖 temperature/top_p/max_tokens 边界、EOS、stop 字符串、批量完成状态、空输入、上下文正好填满和超长截断。

- [ ] **Step 2: 实现上下文预算器**

保留 system 消息与最近对话；按完整消息删除最旧非 system 消息，不允许从 token 中间截断 role 标记。仍超长时抛 `ContextLengthError`。

- [ ] **Step 3: 实现统一请求与结果**

结果包含输入 token 数、输出 token 数、finish reason、文本和 token IDs。停止原因仅允许 `stop`、`length`。

- [ ] **Step 4: 将底层 `generate` 变成兼容包装器**

底层模型前向与 token 采样保留在模型模块，完整上下文和停止逻辑由 GenerationEngine 管理。

- [ ] **Step 5: 运行生成测试**

Expected: 全部 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `feat: centralize bounded text generation`。

### Task 2: 阶段评估器与结构化指标

**Files:**
- Create: `llm_lab/evaluation/__init__.py`
- Create: `llm_lab/evaluation/metrics.py`
- Create: `llm_lab/evaluation/evaluator.py`
- Test: `tests/test_evaluator.py`

**Interfaces:**
- Produces: `EvaluationResult(stage, metrics, samples, resource_metrics)`。
- Produces: `Evaluator.evaluate(model, dataloader, strategy) -> EvaluationResult`。

- [ ] **Step 1: 写指标测试**

验证 perplexity 使用受保护的 `exp(min(loss, limit))`；DPO 偏好准确率为 `chosen_reward > rejected_reward` 的比例；空数据集明确失败。

- [ ] **Step 2: 实现通用聚合器**

按有效 token 或有效样本加权，不对 batch 均值再次做非加权平均。

- [ ] **Step 3: 实现阶段指标**

Pretrain/SFT 输出 loss、perplexity、tokens/s；DPO 输出 loss、reward margin、preference accuracy；资源指标包含峰值内存与总 token。

- [ ] **Step 4: 接入固定生成样本**

固定 prompts 和采样种子通过 GenerationEngine 执行；生成失败记录为评估错误，不吞掉异常。

- [ ] **Step 5: 写入 `metrics.json` 和文本摘要**

使用原子 JSON 写入；字段包含 schema version 与 stage。

- [ ] **Step 6: 运行评估测试**

Expected: 全部 PASS。

- [ ] **Step 7: 提交检查点**

Git 可用时提交 `feat: add stage-aware evaluation metrics`。

### Task 3: 统一 CLI

**Files:**
- Create: `llm_lab/cli.py`
- Modify: `pyproject.toml`
- Modify: `check_env.py`
- Modify: `quickstart.py`
- Test: `tests/test_cli.py`

**Interfaces:**
- Produces: `LLM-Lab = "llm_lab.cli:main"` console script。

- [ ] **Step 1: 写 CLI 参数测试**

对 `doctor`、`prepare`、`train`、`evaluate`、`generate`、`serve` 使用注入式 handler，断言参数映射，不启动真实训练或服务器。

- [ ] **Step 2: 在 `pyproject.toml` 注册脚本**

```toml
[project.scripts]
LLM-Lab = "llm_lab.cli:main"
```

- [ ] **Step 3: 实现 argparse 子命令**

`train` 必须要求阶段；公共参数包含 `--config`、`--profile`、`--resume`、`--output-dir`。错误参数由 argparse 返回非零状态。

- [ ] **Step 4: 将 doctor 和 quickstart 接入公开接口**

保留旧脚本执行方式；脚本内部调用 CLI handler 或核心 API，不复制实现。

- [ ] **Step 5: 运行 CLI 测试**

Expected: help、非法阶段、参数覆盖和兼容脚本测试 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `feat: provide unified LLM-Lab CLI`。

### Task 4: OpenAI Chat Completions 数据模型与非流式 API

**Files:**
- Create: `llm_lab/api/__init__.py`
- Create: `llm_lab/api/schemas.py`
- Create: `llm_lab/api/app.py`
- Modify: `pipeline/serve/server.py`
- Test: `tests/test_api.py`

**Interfaces:**
- Produces: `create_app(engine, model_name, max_concurrency=1) -> FastAPI`。
- Produces: `/health` 与 `/v1/chat/completions`。

- [ ] **Step 1: 写 schema 与错误响应测试**

覆盖空 messages、非法 role、空 content、temperature 不在 `[0, 2]`、top_p 不在 `(0, 1]`、非正 max_tokens、超长上下文。

- [ ] **Step 2: 定义严格 Pydantic 模型**

请求支持 `model`、`messages`、`max_tokens`、`temperature`、`top_p`、`stream`、`stop`；未知字段策略明确为忽略或拒绝，并在文档固定。

- [ ] **Step 3: 实现非流式响应**

包含唯一 `id`、Unix `created`、实际 `model`、`choices`、`usage`；finish_reason 来自 GenerationResult。

- [ ] **Step 4: 实现低资源并发限制**

使用 app 生命周期内的 `asyncio.Semaphore(max_concurrency)`；所有生成路径必须在 `async with semaphore` 内执行。

- [ ] **Step 5: 将旧 server 改为兼容入口**

默认 host 改为 `127.0.0.1`；传 `--host 0.0.0.0` 时打印无认证风险提示。

- [ ] **Step 6: 运行 API 测试**

Expected: 正常响应、422/400 错误和并发限制测试 PASS。

- [ ] **Step 7: 提交检查点**

Git 可用时提交 `feat: implement validated chat completions API`。

### Task 5: SSE 流式响应与取消清理

**Files:**
- Modify: `llm_lab/api/app.py`
- Modify: `llm_lab/api/schemas.py`
- Modify: `llm_lab/inference/generation.py`
- Test: `tests/test_api_streaming.py`

**Interfaces:**
- Produces: OpenAI 风格 `data: {...}\n\n` 数据块与终止 `data: [DONE]\n\n`。

- [ ] **Step 1: 写流式协议测试**

断言首块包含 assistant role，文本块按生成顺序输出，末块包含 finish_reason，最后发送 `[DONE]`。

- [ ] **Step 2: 写客户端取消测试**

在两个 chunk 后关闭响应，断言生成器 `close()` 被调用、并发 semaphore 被释放，随后请求可以进入。

- [ ] **Step 3: 实现 SSE 生成器**

使用 `try/finally` 关闭底层生成迭代器；每个 JSON 块使用 UTF-8，禁止输出内部异常 traceback。

- [ ] **Step 4: 映射运行时异常**

生成开始前的校验错误返回 JSON HTTP 错误；流开始后的错误发送最终 error chunk 并关闭连接，同时记录服务端日志。

- [ ] **Step 5: 运行流式测试**

Expected: 正常、取消和异常测试 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `feat: add cancellable streaming generation`。

### Task 6: Phase 3 集成验收

**Files:**
- Create: `tests/test_end_to_end_cpu.py`
- Modify: `README.md`
- Modify: `docs/guide.md`
- Modify: `docs/faq.md`

**Interfaces:**
- Consumes: prepare、Trainer、Evaluator、GenerationEngine、API。

- [ ] **Step 1: 写 CPU 端到端测试**

在临时目录运行微型 prepare → pretrain → resume → sft → dpo → evaluate → generate → 非流式 API；总 update 数保持最小。

- [ ] **Step 2: 更新用户文档**

给出新 CLI、旧命令映射、恢复、评估、服务安全默认值和 API 支持范围。

- [ ] **Step 3: 运行全部测试**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe -m compileall -q llm_lab core pipeline tests`

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_core.py`

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_end_to_end_cpu.py`

Expected: 全部 PASS。

- [ ] **Step 4: 手工 API 冒烟测试**

启动本地服务后验证 `/health`、非流式和流式请求；只监听 `127.0.0.1`。

- [ ] **Step 5: 提交阶段结果**

Git 可用时提交 `feat: complete evaluation inference and CLI layer`。

