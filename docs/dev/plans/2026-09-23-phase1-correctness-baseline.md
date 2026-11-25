<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v2/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# Phase 1 Correctness Baseline Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 修复当前训练、生成、配置和 Windows 运行中的确定性缺陷，并用回归测试锁定行为。

**Architecture:** 保持现有目录和公开入口不变，先在 `core/`、`pipeline/` 与 `quickstart.py` 内完成最小修复。OOM 处理移入公共训练循环，以 epoch 起点恢复点保证失败重试不会保留部分训练状态；完整的中断恢复留到 Phase 2。

**Tech Stack:** Python 3.10+、PyTorch、Transformers、标准库、现有脚本式测试框架。

**Spec:** `docs/superpowers/specs/2026-09-23-low-resource-system-redesign.md`

## Global Constraints

- 不新增运行时依赖。
- 保持现有 `python -m pipeline.*` 命令可用。
- CPU 路径必须可运行；CUDA 特性测试允许按能力跳过。
- 所有新输出在 GBK 终端中不得因 UnicodeEncodeError 中断。
- 本阶段不创建新的 `llm_lab/` 包。

## Review Focus

- 数据步数不能整除累积步数时，尾组梯度应与按尾组大小求平均的参考结果一致。
- 连续 OOM 超过上限必须失败，绝不能打印训练成功。
- OOM 重试前后模型和优化器必须回滚到同一个 epoch 起点。
- prompt 已达到或超过最大长度时必须得到明确结果或参数错误，不能产生 RoPE 维度异常。
- Windows GBK 输出测试不能因 emoji 崩溃。

---

### Task 1: 建立独立回归测试入口

**Files:**
- Create: `tests/test_regressions.py`
- Modify: `tests/test_core.py`

**Interfaces:**
- Consumes: 当前 `generate()`、`train_loop()`、`load_config()`。
- Produces: `python tests/test_regressions.py`，作为本阶段回归测试入口。

- [ ] **Step 1: 创建可单独运行的测试骨架**

```python
TESTS = []


def regression(fn):
    TESTS.append(fn)
    return fn


def main():
    failures = []
    for test in TESTS:
        try:
            test()
        except Exception as exc:
            failures.append((test.__name__, exc))
    if failures:
        raise AssertionError(failures)


if __name__ == "__main__":
    main()
```

- [ ] **Step 2: 运行空测试入口**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_regressions.py`

Expected: PASS，退出码为 0。

- [ ] **Step 3: 在 `tests/test_core.py` 中将符号输出集中为可降级函数**

新增 `safe_status(ok: bool, text: str) -> str`；当 `sys.stdout.encoding` 不能编码符号时使用 `[PASS]`/`[FAIL]`。

- [ ] **Step 4: 验证 GBK 输出**

Run: `$env:PYTHONIOENCODING='gbk'; .\.venv\Scripts\python.exe tests\test_core.py`

Expected: 11 项测试通过，无 `UnicodeEncodeError`。

- [ ] **Step 5: 提交检查点**

若执行目录是 Git checkout，提交 `test: add correctness regression harness`；当前快照不是 Git 仓库时记录测试结果并继续。

### Task 2: 配置约束与警告阈值生效

**Files:**
- Modify: `core/config.py`
- Modify: `core/hardware.py`
- Modify: `pipeline/train/trainer.py`
- Test: `tests/test_regressions.py`

**Interfaces:**
- Produces: `validate_config(config: FullConfig) -> None`。
- Produces: `RuntimePlan.warn_threshold: float`。

- [ ] **Step 1: 写失败测试**

覆盖以下非法配置：`hidden_size % num_heads != 0`、`num_heads % num_kv_heads != 0`、非正 `seq_len`、非正目标 batch、`warn_threshold` 不在 `(0, 1]`、非法 dataset_size。断言错误包含完整字段路径。

- [ ] **Step 2: 确认测试失败**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_regressions.py`

Expected: FAIL，原因是 `validate_config` 尚不存在或非法配置未被拒绝。

- [ ] **Step 3: 实现集中校验**

```python
def validate_config(config: FullConfig) -> None:
    errors: list[str] = []
    if config.model.hidden_size % config.model.num_heads != 0:
        errors.append("model.hidden_size 必须能被 model.num_heads 整除")
    if config.model.num_heads % config.model.num_kv_heads != 0:
        errors.append("model.num_heads 必须能被 model.num_kv_heads 整除")
    # 对三个训练阶段和硬件字段执行范围校验
    if errors:
        raise ValueError("配置校验失败:\n- " + "\n- ".join(errors))
```

`load_config()` 返回前必须调用该函数。

- [ ] **Step 4: 传递警告阈值**

在 `RuntimePlan` 增加 `warn_threshold`，由 `build_stage_plan()` 从配置赋值；`train_loop()` 将硬编码 `0.95` 替换为 `plan.warn_threshold`。

- [ ] **Step 5: 运行测试**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_regressions.py`

Expected: 配置校验及阈值测试 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `fix: validate configuration and honor memory threshold`。

### Task 3: 修复 Quickstart padding 与生成边界

**Files:**
- Modify: `quickstart.py`
- Modify: `pipeline/model/architecture.py`
- Modify: `pipeline/serve/server.py`
- Test: `tests/test_regressions.py`

**Interfaces:**
- Produces: `generate()` 对空输入、批量 EOS、上下文边界的明确行为。

- [ ] **Step 1: 写失败测试**

验证 Quickstart 构造的 labels 在 padding 位置均为 `-100`；验证长度等于 `max_seq_len` 的 prompt 不执行越界前向；验证 batch size 为 2 时生成不调用 `.item()`；验证服务使用 tokenizer 的 EOS ID。

- [ ] **Step 2: 确认测试失败**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_regressions.py`

Expected: 至少 padding mask 或 batch 生成测试失败。

- [ ] **Step 3: 抽取 Quickstart 样本构造**

```python
def build_training_example(tokens: list[int], seq_len: int, pad_id: int):
    tokens = tokens[:seq_len]
    padding = seq_len - len(tokens)
    inputs = tokens + [pad_id] * padding
    labels = tokens + [-100] * padding
    return inputs, labels
```

- [ ] **Step 4: 修复生成停止状态**

`generate()` 使用每个 batch 元素独立的 `finished: BoolTensor`；已结束序列后续填 EOS。调用模型前先验证 prompt 非空且不超过 `max_seq_len`，并在剩余空间为 0 时直接返回输入。

- [ ] **Step 5: 移除硬编码 EOS**

服务和训练样本生成显式传入 `TOKENIZER.eos_token_id`；若 tokenizer 未配置 EOS，启动时给出明确错误。

- [ ] **Step 6: 运行核心与回归测试**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_core.py`

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_regressions.py`

Expected: 全部 PASS。

- [ ] **Step 7: 提交检查点**

Git 可用时提交 `fix: mask quickstart padding and enforce generation bounds`。

### Task 4: 修复梯度累积尾组

**Files:**
- Modify: `pipeline/train/trainer.py`
- Modify: `pipeline/train/dpo.py`
- Test: `tests/test_regressions.py`

**Interfaces:**
- Produces: `accumulation_group_size(micro_idx: int, total: int, configured: int) -> int`。

- [ ] **Step 1: 写数值失败测试**

构造 5 个 micro batch、累积步数 4 的线性模型。比较训练循环的两次 optimizer update 与参考实现：第一组平均 4 个 loss，第二组只按 1 个 loss 归一化。

- [ ] **Step 2: 确认旧实现失败**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_regressions.py`

Expected: 第二次更新的参数与参考实现不一致。

- [ ] **Step 3: 实现当前累积组大小计算**

```python
def accumulation_group_size(micro_idx: int, total: int, configured: int) -> int:
    group_start = (micro_idx // configured) * configured
    return min(configured, total - group_start)
```

普通训练和 DPO 均用当前组实际大小除 loss，不再固定除以 `accum`。

- [ ] **Step 4: 修正日志中的 loss 与 LR**

日志记录未缩放 loss；LR 记录实际用于该次 optimizer update 的值。未发生 update 的 micro step 可记录当前 optimizer LR，但字段名保持不变。

- [ ] **Step 5: 运行数值测试**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_regressions.py`

Expected: 普通训练与 DPO 尾组测试 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `fix: normalize partial accumulation groups correctly`。

### Task 5: 使 OOM 重试有界、可回滚且不会假成功

**Files:**
- Modify: `pipeline/train/trainer.py`
- Modify: `pipeline/train/pretrain.py`
- Modify: `pipeline/train/sft.py`
- Modify: `pipeline/train/dpo.py`
- Test: `tests/test_regressions.py`

**Interfaces:**
- Produces: `EpochRecoveryState.capture(model, optimizer, scaler) -> EpochRecoveryState`。
- Produces: `EpochRecoveryState.restore(model, optimizer, scaler) -> None`。
- Produces: `TrainingResult(status, completed_epochs, oom_retries)`。

- [ ] **Step 1: 写失败测试**

用注入式 step 回调在指定 micro step 抛出模拟 OOM，验证：失败更新未保留；batch 减半；epoch 从恢复点重跑；超过三次时抛异常；logger 被关闭；调用方不打印完成。

- [ ] **Step 2: 确认测试失败**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_regressions.py`

Expected: 当前实现保留部分训练或在耗尽重试后返回成功。

- [ ] **Step 3: 在训练循环内部建立 epoch 恢复点**

恢复点保存模型、optimizer、scaler 和 logger step 的 CPU 状态；只在 epoch 开始建立一次。OOM 后先清梯度和缓存，再恢复该状态，然后用新 batch 重建 DataLoader 并重跑当前 epoch。

- [ ] **Step 4: 统一有限重试条件**

```python
for attempt in range(max_retries + 1):
    try:
        return run_attempt()
    except torch.cuda.OutOfMemoryError:
        if attempt == max_retries or current_batch == 1:
            raise
        current_batch = max(1, current_batch // 2)
raise AssertionError("unreachable")
```

不得使用循环自然结束表示成功。

- [ ] **Step 5: 统一资源关闭**

`ExperimentLogger` 实现 context manager；成功、OOM 和普通异常均在 `finally` 路径关闭文件，并在摘要记录 `completed` 或 `failed`。

- [ ] **Step 6: 删除三个入口的重复 OOM while 循环**

入口只构造模型、数据和计划，然后调用公共训练函数；DPO 通过阶段回调复用同一重试控制器。

- [ ] **Step 7: 运行回归测试**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_regressions.py`

Expected: 所有 OOM 状态测试 PASS。

- [ ] **Step 8: 提交检查点**

Git 可用时提交 `fix: make OOM retries bounded and rollback-safe`。

### Task 6: 修复 checkpoint 选择并完成阶段验收

**Files:**
- Modify: `pipeline/train/trainer.py`
- Test: `tests/test_regressions.py`
- Modify: `README.md`
- Modify: `docs/faq.md`

**Interfaces:**
- Produces: `find_latest_checkpoint(stage: str) -> Path`，按数值 epoch 排序。

- [ ] **Step 1: 写 epoch 排序失败测试**

创建 `stage_epoch2.pth`、`stage_epoch9.pth`、`stage_epoch10.pth`，断言最新文件为 epoch 10。

- [ ] **Step 2: 实现数值排序**

使用严格正则 `rf"^{re.escape(stage)}_epoch(\d+)\.pth$"` 提取 epoch；无法解析的文件不参与候选。

- [ ] **Step 3: 更新文档**

说明当前 checkpoint 仍是阶段权重/epoch 恢复点，完整跨进程精确恢复将在 Phase 2 引入；说明 Windows 编码与安全文本输出行为。

- [ ] **Step 4: 运行全部验证**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe -m compileall -q core pipeline labs experiments quickstart.py check_env.py`

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_core.py`

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_regressions.py`

Expected: 编译通过，旧测试 11/11，新回归测试全部通过。

- [ ] **Step 5: 记录 Phase 1 基线**

运行 `check_env.py`，记录设备、精度和预算；确认未修改模型数学语义和现有命令。

- [ ] **Step 6: 提交阶段结果**

Git 可用时提交 `fix: establish reliable training baseline`。

