<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v2/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# Phase 4 Resource Optimization and Release Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在不改变训练语义的前提下降低 padding、DPO 参考计算和默认资源开销，并完成系统复评、文档与发布验收。

**Architecture:** 优化全部置于可关闭策略层：资源预设只产生 RuntimePlan，长度分桶只改变 batch 组成，DPO 缓存只替代冻结参考模型的重复前向。每项优化必须能与基准实现做数值对照。

**Tech Stack:** Python、PyTorch、NumPy memmap、JSON/CSV、现有 CLI 与测试框架。

**Spec:** `docs/superpowers/specs/2026-09-23-low-resource-system-redesign.md`

## Global Constraints

- 不新增重量级依赖。
- 优化必须默认安全、可关闭、可测量。
- 资源测试不得绑定某个 GPU 型号或固定吞吐门槛。
- 4GB 指 `minimal` tiny 流程；6–8GB 指默认微型三阶段目标，不承诺全量数据训练时长。
- 发布前必须重新执行完整设计与实现评分。

## Review Focus

- 长度分桶不得丢样本、重复样本或改变 epoch 样本集合。
- DPO 缓存必须与 checkpoint、数据和 tokenizer 指纹绑定。
- 资源预设不得覆盖用户显式配置。
- benchmark 失败或无 CUDA 时必须给出可解释结果而不是伪造指标。
- 文档中的硬件承诺必须与自动化资源测试范围一致。

---

### Task 1: 资源预设与优先级

**Files:**
- Create: `llm_lab/runtime/__init__.py`
- Create: `llm_lab/runtime/profiles.py`
- Modify: `llm_lab/config/schema.py`
- Modify: `core/hardware.py`
- Test: `tests/test_resource_profiles.py`

**Interfaces:**
- Produces: `ResourceProfile.MINIMAL/BALANCED/THROUGHPUT`。
- Produces: `resolve_runtime_plan(config, hardware) -> RuntimePlan`。

- [ ] **Step 1: 写配置优先级失败测试**

断言优先级为“用户显式字段 > profile 默认值 > 硬件自动值”；测试 CPU、4GB、8GB、16GB 合成硬件画像。

- [ ] **Step 2: 实现三个 profile**

profile 只提供缺省策略：序列长度上限建议、检查点偏好、auto-tune 上限和目标有效 batch；不得直接修改模型数学配置。

- [ ] **Step 3: 将现有硬件计划迁移为纯函数**

输入相同配置与 HardwareProfile 必须得到相同 RuntimePlan；真实 batch 探针作为独立校准步骤更新计划副本。

- [ ] **Step 4: 记录决策来源**

RuntimePlan 每个关键字段记录 `user`、`profile`、`auto` 或 `calibrated` 来源，写入 run artifacts。

- [ ] **Step 5: 运行资源预设测试**

Expected: 优先级、确定性和非法 profile 测试 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `feat: add explicit low-resource runtime profiles`。

### Task 2: 长度分桶与 padding 指标

**Files:**
- Create: `llm_lab/data/batching.py`
- Modify: `llm_lab/data/datasets.py`
- Modify: `llm_lab/training/trainer.py`
- Test: `tests/test_length_bucketing.py`

**Interfaces:**
- Produces: `LengthBucketBatchSampler(lengths, batch_size, seed, bucket_size)`。
- Produces: 每 epoch 的 `padding_ratio` 指标。

- [ ] **Step 1: 写覆盖性与确定性测试**

断言每个样本每 epoch 恰好出现一次；同 seed 顺序相同；不同 epoch 顺序变化；恢复到 batch_index 后剩余序列相同。

- [ ] **Step 2: 写 padding 改善测试**

使用长短混合合成数据，断言分桶后的 padding token 数严格少于普通随机 batch；不设置具体百分比门槛。

- [ ] **Step 3: 实现局部随机分桶**

先按 seed 打乱，再分大 bucket，bucket 内按长度排序并切 batch；batch 顺序再次打乱，避免全局按长度排序造成训练偏差。

- [ ] **Step 4: 接入 Trainer 与指标**

仅当 manifest 提供实际长度时启用；关闭时行为与当前 DataLoader 一致。

- [ ] **Step 5: 运行分桶测试**

Expected: 覆盖、恢复和 padding 测试 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `perf: reduce padding with resumable length buckets`。

### Task 3: DPO 参考 log-prob 缓存

**Files:**
- Create: `llm_lab/training/reference_cache.py`
- Modify: `llm_lab/training/strategies.py`
- Modify: `pipeline/train/dpo.py`
- Test: `tests/test_dpo_reference_cache.py`

**Interfaces:**
- Produces: `ReferenceLogProbCache.build(...) -> ReferenceLogProbCache`。
- Produces: `ReferenceLogProbCache.get(indices) -> tuple[Tensor, Tensor]`。

- [ ] **Step 1: 写在线/缓存数值等价测试**

固定模型和数据，比较 chosen/rejected reference log-prob、DPO loss 和 policy 梯度。

- [ ] **Step 2: 写失效测试**

模型 checkpoint、数据 manifest、tokenizer 或 max sequence length 任一指纹变化时，缓存必须拒绝加载。

- [ ] **Step 3: 实现磁盘缓存格式**

使用 float32 memmap 保存每条偏好对的两个序列 log-prob；metadata 原子写入并包含格式版本和全部兼容指纹。

- [ ] **Step 4: 接入 DPO 策略**

`reference_mode` 支持 `online`、`cache`、`auto`；首次 auto 构建缓存，后续复用。构建过程支持断点标记，未完成缓存不得被训练读取。

- [ ] **Step 5: 运行缓存测试**

Expected: 数值等价、失效、部分缓存和空 response 测试 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `perf: cache frozen DPO reference scores`。

### Task 4: 可重复资源基准

**Files:**
- Create: `llm_lab/evaluation/benchmark.py`
- Create: `tests/test_benchmark_schema.py`
- Modify: `llm_lab/cli.py`

**Interfaces:**
- Produces: `LLM-Lab benchmark --profile <name> --steps <n>`。
- Produces: 版本化 `benchmark.json`。

- [ ] **Step 1: 写 benchmark schema 测试**

要求包含硬件画像、软件版本、profile、模型参数、序列长度、micro/effective batch、tokens/s、峰值内存、warmup 和 measured steps。

- [ ] **Step 2: 实现 warmup 与同步计时**

CUDA 测量前后调用 synchronize；CPU 使用 `perf_counter`。warmup 数据不得计入均值。

- [ ] **Step 3: 实现无 CUDA 行为**

CPU 正常输出 CPU 指标；请求 CUDA-only 指标时返回 `available: false` 和原因，不写 0 冒充测量值。

- [ ] **Step 4: 加入优化对照**

支持开关 AMP、checkpoint、KV Cache、长度分桶和 DPO cache；每次只改变一个变量。

- [ ] **Step 5: 运行 schema 与 CPU 冒烟测试**

Expected: JSON schema、计时和 unavailable 行为 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `feat: add reproducible resource benchmarks`。

### Task 5: 配置、日志与运行产物整理

**Files:**
- Create: `llm_lab/training/artifacts.py`
- Modify: `llm_lab/training/trainer.py`
- Modify: `llm_lab/evaluation/evaluator.py`
- Test: `tests/test_run_artifacts.py`

**Interfaces:**
- Produces: `RunArtifacts.create(output_root, stage) -> RunArtifacts`。
- Produces: 唯一 run ID、原子 JSON、最终状态摘要。

- [ ] **Step 1: 写 run ID 冲突测试**

同一毫秒创建多个运行目录，断言路径唯一且不覆盖已有文件。

- [ ] **Step 2: 实现结构化目录**

每次运行保存 resolved config、environment、data manifest、runtime plan、metrics、samples、checkpoint index 和 summary。

- [ ] **Step 3: 实现生命周期状态**

进入训练写 `running`；正常结束写 `completed`；异常写 `failed` 及异常类型；KeyboardInterrupt 写 `interrupted`。所有状态在 context manager 的 `__exit__` 中落盘。

- [ ] **Step 4: 记录可复现信息**

记录 Python、PyTorch、Transformers、CUDA、GPU、配置/数据/tokenizer 指纹和 seed；Git 不可用时写 `git.available=false`。

- [ ] **Step 5: 运行产物测试**

Expected: 并发目录、异常退出、原子 JSON 和非 Git 环境测试 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `feat: make experiment artifacts unique and reproducible`。

### Task 6: 全面复评、文档和发布验收

**Files:**
- Modify: `README.md`
- Modify: `docs/guide.md`
- Modify: `docs/faq.md`
- Modify: `CHANGELOG.md`
- Create: `docs/architecture.md`
- Create: `docs/evaluation-report.md`

**Interfaces:**
- Produces: 最终设计说明、功能矩阵、硬件档位说明和量化评分报告。

- [ ] **Step 1: 运行完整静态与测试验证**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe -m compileall -q llm_lab core pipeline labs experiments tests quickstart.py check_env.py`

逐个运行 `tests/test_*.py`；任何失败均阻止评分和发布结论。

- [ ] **Step 2: 运行 CPU 端到端与资源模式测试**

执行 minimal CPU 流程；有 CUDA 时再执行 minimal 与 balanced 冒烟基准。记录实际硬件，不推断未测试 GPU 的吞吐。

- [ ] **Step 3: 按固定评分维度复评**

总分 100：架构 15、正确性 20、低资源效率 20、可靠性 15、可测试性 10、可复现性 8、易用性 7、文档 5。每项必须给出证据、扣分原因和剩余风险。

- [ ] **Step 4: 更新全部用户文档**

README 保留快速入口；guide 解释教学层与工程层；FAQ 覆盖恢复、OOM、资源 profile、缓存、服务安全与兼容边界；CHANGELOG 列出不兼容点。

- [ ] **Step 5: 写最终评估报告**

`docs/evaluation-report.md` 包含测试环境、功能矩阵、资源结果、评分、已知限制和下一版本候选项。不得把未测量结果写成事实。

- [ ] **Step 6: 执行发布前冒烟**

依次验证 `LLM-Lab doctor`、`prepare` 的离线错误信息、微型训练、resume、evaluate、generate、serve health、非流式与流式 API。

- [ ] **Step 7: 提交阶段结果**

Git 可用时提交 `release: complete low-resource LLM-Lab redesign`。

