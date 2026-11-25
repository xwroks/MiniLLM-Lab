<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v2/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# Phase 2 Unified Training Core Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 建立类型化配置、统一阶段策略、精确 checkpoint 和单一训练状态机，替换三套重复训练循环。

**Architecture:** 新增 `llm_lab` 核心包；现有 `core/` 与 `pipeline/` 逐步变为兼容包装器。Trainer 只处理状态、累积、优化和恢复，阶段差异全部进入 `StageStrategy`。

**Tech Stack:** Python dataclasses、PyTorch、NumPy、PyYAML、现有 memmap 数据格式。

**Spec:** `docs/superpowers/specs/2026-09-23-low-resource-system-redesign.md`

## Global Constraints

- 不新增运行时依赖。
- Checkpoint 必须版本化并原子保存。
- 旧入口在迁移完成后仍可调用。
- CPU 微型训练必须作为默认集成测试。
- 任何兼容性差异必须明确失败，不允许静默部分加载。

## Review Focus

- checkpoint 写入中断时旧 checkpoint 必须仍可加载。
- 恢复后的下一次参数更新必须与不中断训练一致。
- SFT 与 DPO 的 mask 为空时不得产生 NaN。
- tokenizer、模型维度或数据指纹变化时必须拒绝恢复。
- 旧 `pipeline.train.*` 入口必须调用统一 Trainer，而不是保留复制循环。

---

### Task 1: 建立核心包与类型化配置

**Files:**
- Create: `llm_lab/__init__.py`
- Create: `llm_lab/config/__init__.py`
- Create: `llm_lab/config/schema.py`
- Create: `llm_lab/config/loader.py`
- Test: `tests/test_config_schema.py`
- Modify: `core/config.py`

**Interfaces:**
- Produces: `ExperimentConfig.from_mapping(raw: Mapping[str, Any]) -> ExperimentConfig`。
- Produces: `load_experiment_config(path: Path) -> ExperimentConfig`。
- Produces: `ExperimentConfig.fingerprint() -> str`。

- [ ] **Step 1: 写配置默认值、非法值和指纹测试**

测试同一语义但键顺序不同的配置生成相同 SHA-256；关键训练字段变化生成不同指纹。

- [ ] **Step 2: 运行并确认失败**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_config_schema.py`

- [ ] **Step 3: 实现不可变 dataclass 配置**

定义 `ModelConfig`、`StageConfig`、`HardwareConfig`、`DataConfig`、`ExperimentConfig`，在 `__post_init__` 聚合字段错误。规范化映射后使用排序 JSON 计算指纹。

- [ ] **Step 4: 将 `core.config.load_config` 改为兼容包装器**

旧函数返回新 `ExperimentConfig`，保留现有属性访问；删除重复的配置解析逻辑。

- [ ] **Step 5: 运行配置测试与旧核心测试**

Expected: 全部 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `refactor: introduce typed experiment configuration`。

### Task 2: 数据 manifest 与兼容性校验

**Files:**
- Create: `llm_lab/data/__init__.py`
- Create: `llm_lab/data/manifest.py`
- Create: `llm_lab/data/datasets.py`
- Modify: `pipeline/data/prepare.py`
- Modify: `pipeline/train/trainer.py`
- Test: `tests/test_data_manifest.py`

**Interfaces:**
- Produces: `DataManifest.load(path: Path) -> DataManifest`。
- Produces: `DataManifest.validate(expected_stage, seq_len, tokenizer_fingerprint) -> None`。

- [ ] **Step 1: 写 manifest round-trip 与不兼容测试**

覆盖版本、stage、seq_len、tokenizer 指纹、有效/跳过样本数和源文件标识。

- [ ] **Step 2: 实现 manifest 模型和稳定 tokenizer 指纹**

指纹基于 tokenizer 配置与 tokenizer 文件内容哈希，不使用绝对路径或修改时间。

- [ ] **Step 3: 修改三阶段预处理输出**

保留现有 meta 文件名，但写入 `format_version`、`tokenizer_fingerprint`、`source`、`valid_count`、`skipped_count`。

- [ ] **Step 4: 将 Dataset 移入核心包**

`MemmapDataset` 和 `DPODataset` 加载前校验 manifest；`pipeline.train.trainer` 重新导出兼容名称。

- [ ] **Step 5: 运行数据测试**

Expected: round-trip、损坏文件、不兼容 seq_len 和 tokenizer 指纹测试 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `feat: version and validate processed datasets`。

### Task 3: 定义阶段策略

**Files:**
- Create: `llm_lab/training/__init__.py`
- Create: `llm_lab/training/strategies.py`
- Test: `tests/test_stage_strategies.py`
- Modify: `pipeline/train/dpo.py`

**Interfaces:**
- Produces: `StageOutput(loss: Tensor, metrics: dict[str, float])`。
- Produces: `StageStrategy.compute(model, batch, context) -> StageOutput`。
- Produces: `PretrainStrategy`、`SFTStrategy`、`DPOStrategy`。

- [ ] **Step 1: 写三个策略的失败测试**

Pretrain/SFT 验证 token mask；DPO 验证初始 loss 为 `ln(2)`、奖励差方向正确；全 `-100` labels 必须抛带阶段名称的 `ValueError`。

- [ ] **Step 2: 实现共享序列 log-prob**

```python
def sequence_log_probs(model, input_ids, labels):
    mask = labels[:, 1:] != -100
    if not mask.any(dim=1).all():
        raise ValueError("DPO batch 包含没有有效 response token 的样本")
    # gather 后按 mask 求和
```

- [ ] **Step 3: 实现三个无状态策略**

DPO context 明确包含冻结 `reference_model`；策略不得创建 optimizer、保存 checkpoint 或操作 logger。

- [ ] **Step 4: 将旧 DPO 函数改为重导出**

保持旧测试导入路径可用，不保留第二份公式实现。

- [ ] **Step 5: 运行策略测试**

Expected: 全部 PASS。

- [ ] **Step 6: 提交检查点**

Git 可用时提交 `refactor: isolate training stage strategies`。

### Task 4: TrainerState 与原子 CheckpointManager

**Files:**
- Create: `llm_lab/training/state.py`
- Create: `llm_lab/training/checkpoints.py`
- Test: `tests/test_checkpoint_manager.py`

**Interfaces:**
- Produces: `TrainerState(epoch, batch_index, micro_step, update_step, best_metric, oom_retries)`。
- Produces: `CheckpointManager.save(...) -> Path`。
- Produces: `CheckpointManager.load(...) -> LoadedCheckpoint`。

- [ ] **Step 1: 写完整 round-trip 测试**

保存后修改模型和随机状态，再恢复并验证模型、optimizer、scheduler、scaler、TrainerState 及 Python/NumPy/Torch RNG 一致。

- [ ] **Step 2: 写原子失败测试**

通过注入 writer 在替换前抛异常，断言旧正式 checkpoint 内容未改变，临时文件被清理。

- [ ] **Step 3: 实现版本化 payload**

```python
payload = {
    "format_version": 1,
    "model": model.state_dict(),
    "optimizer": optimizer.state_dict(),
    "scheduler": scheduler.state_dict(),
    "scaler": scaler.state_dict() if scaler else None,
    "trainer_state": asdict(state),
    "rng_state": capture_rng_state(),
    "compatibility": compatibility.as_dict(),
}
```

- [ ] **Step 4: 实现同目录原子替换与索引**

临时文件完成 `torch.save` 并重新读取校验后使用 `Path.replace()`；`index.json` 同样原子更新。latest 由索引决定，不依赖文件名字典序。

- [ ] **Step 5: 实现兼容性拒绝**

比较模型配置指纹、tokenizer 指纹、数据 manifest 版本和 stage；错误必须列出每个不一致字段。

- [ ] **Step 6: 运行 checkpoint 测试**

Expected: round-trip、写入失败、损坏、不兼容测试 PASS。

- [ ] **Step 7: 提交检查点**

Git 可用时提交 `feat: add atomic resumable checkpoints`。

### Task 5: 统一 Trainer 状态机

**Files:**
- Create: `llm_lab/training/trainer.py`
- Create: `llm_lab/training/events.py`
- Test: `tests/test_unified_trainer.py`
- Modify: `pipeline/train/trainer.py`

**Interfaces:**
- Produces: `Trainer.fit(resume_from: Path | None = None) -> TrainingSummary`。
- Produces: `TrainingEvent` 和同步 event sink 接口。

- [ ] **Step 1: 写微型训练、恢复和 OOM 测试**

固定种子训练 6 次 update；在第 3 次保存并恢复，断言最终参数与连续训练相同。模拟 OOM 时断言 update_step 不前进且恢复后结果一致。

- [ ] **Step 2: 实现确定性 batch 顺序**

每个 epoch 用 `base_seed + epoch` 创建 generator，并在 `TrainerState.batch_index` 跳过已完成 batch；恢复时不得重新应用已完成更新。

- [ ] **Step 3: 实现训练循环**

Trainer 负责 AMP、累积、梯度裁剪、optimizer/scheduler step、事件、评估触发、checkpoint 与状态；所有 loss 来自 `StageStrategy`。

- [ ] **Step 4: 实现 OOM 状态转换**

只恢复最近完整 update checkpoint，降低 micro batch 并重建剩余数据迭代；超过限制设置 `failed` 并抛出 `TrainingOOMError`。

- [ ] **Step 5: 使旧 trainer 成为兼容包装器**

保留旧导入名称，内部委托新 Trainer；标注旧 `train_loop` 为兼容 API。

- [ ] **Step 6: 运行统一训练测试**

Expected: 连续、恢复、OOM 和尾组全部 PASS。

- [ ] **Step 7: 提交检查点**

Git 可用时提交 `feat: unify training in resumable state machine`。

### Task 6: 迁移 Pretrain、SFT、DPO 入口

**Files:**
- Modify: `pipeline/train/pretrain.py`
- Modify: `pipeline/train/sft.py`
- Modify: `pipeline/train/dpo.py`
- Create: `tests/test_training_pipeline.py`

**Interfaces:**
- Consumes: 新配置、Dataset、StageStrategy、Trainer、CheckpointManager。
- Produces: 三个保持命令兼容的薄入口。

- [ ] **Step 1: 写 CPU 微型三阶段集成测试**

使用临时目录、小词表、1 层模型和内存生成数据，每阶段执行 1–2 次 update；验证 SFT 从 pretrain 权重开始、DPO policy/ref 从同一 SFT 权重开始。

- [ ] **Step 2: 将三个入口缩减为装配代码**

每个入口只负责读取配置、创建数据/模型/策略/Trainer、选择上游 checkpoint、调用 `fit()` 和打印摘要。

- [ ] **Step 3: 增加 `--resume` 与 `--no-resume`**

默认存在兼容 checkpoint 时恢复；显式参数覆盖默认。错误 checkpoint 必须失败而不是退回随机初始化。

- [ ] **Step 4: 运行集成测试与全部旧测试**

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_training_pipeline.py`

Run: `$env:PYTHONUTF8='1'; .\.venv\Scripts\python.exe tests\test_core.py`

Expected: 全部 PASS。

- [ ] **Step 5: 更新指南中的恢复说明**

精确说明自动恢复、显式禁用、checkpoint 不兼容和失败状态。

- [ ] **Step 6: 提交阶段结果**

Git 可用时提交 `refactor: migrate all stages to unified trainer`。

