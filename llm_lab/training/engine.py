"""
训练工具模块（公共）

包含：
- 数据集类（从 memmap .bin 读取）
- 训练循环：混合精度(AMP)、梯度累积、梯度裁剪、学习率调度、显存监控
- GPU 实测校准（用真实前向+反向确定最稳的 micro_batch）
- loss 记录到 CSV、checkpoint 保存（含最佳 checkpoint）
- 定期生成样本记录（推理默认走 KV cache，更快）
"""

import csv
import json
import math
import re
import time
from collections.abc import Callable
from datetime import datetime
from pathlib import Path
from typing import TypeVar
from uuid import uuid4

import numpy as np
import torch
from torch.utils.data import DataLoader, Dataset

from core.hardware import (
    RuntimePlan,
    autocast_context,
    calibrate_micro_batch,
    make_grad_scaler,
)

# 项目根目录（训练产物统一落在仓库根下）
ROOT_DIR = Path(__file__).resolve().parents[2]
PROCESSED_DIR = ROOT_DIR / "data" / "processed"
RUNS_DIR = ROOT_DIR / "runs"
CKPT_DIR = ROOT_DIR / "checkpoints"
T = TypeVar("T")


# ============================================
# 数据集类
# ============================================
class MemmapDataset(Dataset):
    """
    从 memmap .bin 文件读取的数据集

    教学点：
    - memmap 让我们不需要把整个数据集加载到内存
    - 训练时按需读取，节省内存
    """

    def __init__(self, stage: str):
        """
        Args:
            stage: 数据阶段 (pretrain / sft)
        """
        meta_path = PROCESSED_DIR / f"{stage}_meta.json"
        if not meta_path.exists():
            raise FileNotFoundError(
                f"未找到 {meta_path}\n请先运行数据预处理: uv run python -m llm_lab.data.prepare"
            )

        with open(meta_path, encoding="utf-8") as f:
            self.meta = json.load(f)

        # 打开 memmap 文件
        self.input_ids = np.memmap(
            PROCESSED_DIR / self.meta["input_ids_file"],
            dtype=np.int32,
            mode="r",
            shape=(self.meta["count"], self.meta["seq_len"]),
        )
        self.labels = np.memmap(
            PROCESSED_DIR / self.meta["labels_file"],
            dtype=np.int32,
            mode="r",
            shape=(self.meta["count"], self.meta["seq_len"]),
        )

    def __len__(self) -> int:
        return self.meta["count"]

    def __getitem__(self, idx: int):
        return (
            torch.tensor(self.input_ids[idx], dtype=torch.long),
            torch.tensor(self.labels[idx], dtype=torch.long),
        )


class DPODataset(Dataset):
    """
    DPO 偏好对数据集

    每个样本包含 chosen 和 rejected 两组 input_ids/labels
    """

    def __init__(self):
        meta_path = PROCESSED_DIR / "dpo_meta.json"
        if not meta_path.exists():
            raise FileNotFoundError(
                f"未找到 {meta_path}\n请先运行数据预处理: uv run python -m llm_lab.data.prepare"
            )

        with open(meta_path, encoding="utf-8") as f:
            self.meta = json.load(f)

        shape = (self.meta["count"], self.meta["seq_len"])
        self.chosen_input = np.memmap(
            PROCESSED_DIR / self.meta["chosen_input_ids_file"],
            dtype=np.int32,
            mode="r",
            shape=shape,
        )
        self.chosen_labels = np.memmap(
            PROCESSED_DIR / self.meta["chosen_labels_file"], dtype=np.int32, mode="r", shape=shape
        )
        self.rejected_input = np.memmap(
            PROCESSED_DIR / self.meta["rejected_input_ids_file"],
            dtype=np.int32,
            mode="r",
            shape=shape,
        )
        self.rejected_labels = np.memmap(
            PROCESSED_DIR / self.meta["rejected_labels_file"], dtype=np.int32, mode="r", shape=shape
        )

    def __len__(self) -> int:
        return self.meta["count"]

    def __getitem__(self, idx: int):
        return (
            torch.tensor(self.chosen_input[idx], dtype=torch.long),
            torch.tensor(self.chosen_labels[idx], dtype=torch.long),
            torch.tensor(self.rejected_input[idx], dtype=torch.long),
            torch.tensor(self.rejected_labels[idx], dtype=torch.long),
        )


# ============================================
# 实验记录器
# ============================================
class ExperimentLogger:
    """
    实验记录器

    每次训练自动创建一个 runs/<timestamp>/ 目录，记录：
    - config.json: 这次训练用了什么配置
    - loss.csv: 每一步的 loss
    - samples.txt: 每隔几步生成的样本

    教学点：
    - 实验要可复现：记录配置
    - 实验要可对比：记录 loss 曲线
    - 实验要可观察：记录生成样本
    """

    def __init__(self, stage: str, config: dict):
        self.stage = stage
        self.start_time = datetime.now()
        suffix = uuid4().hex[:8]
        self.run_name = f"{self.start_time.strftime('%Y%m%d_%H%M%S_%f')}_{stage}_{suffix}"
        self.run_dir = RUNS_DIR / self.run_name
        self.run_dir.mkdir(parents=True, exist_ok=True)

        # 保存配置
        self.config = config
        with open(self.run_dir / "config.json", "w", encoding="utf-8") as f:
            json.dump(config, f, ensure_ascii=False, indent=2, default=str)

        # 初始化 loss.csv
        self.loss_file = open(self.run_dir / "loss.csv", "w", newline="", encoding="utf-8")
        self.loss_writer = csv.writer(self.loss_file)
        self.loss_writer.writerow(["step", "epoch", "loss", "lr", "vram_gb"])

        # 样本文件
        self.samples_file = open(self.run_dir / "samples.txt", "w", encoding="utf-8")

        self.step = 0
        self.best_loss = float("inf")
        self._closed = False

    def __enter__(self):
        return self

    def __exit__(self, exc_type, exc, traceback):
        self.close(status="failed" if exc_type else "completed", error=exc)
        return False

    def log_loss(self, epoch: int, loss: float, lr: float, vram_gb: float = 0):
        """记录一步的 loss"""
        self.step += 1
        self.loss_writer.writerow([self.step, epoch, round(loss, 4), lr, round(vram_gb, 2)])
        self.loss_file.flush()

    def log_sample(self, epoch: int, prompt: str, response: str):
        """记录一个生成样本"""
        self.samples_file.write(f"=== Epoch {epoch} | Step {self.step} ===\n")
        self.samples_file.write(f"Prompt: {prompt}\n")
        self.samples_file.write(f"Response: {response}\n\n")
        self.samples_file.flush()

    def close(self, status: str = "completed", error: Exception | None = None):
        """关闭文件"""
        if self._closed:
            return
        self._closed = True
        self.loss_file.close()
        self.samples_file.close()

        # 保存训练摘要
        duration = (datetime.now() - self.start_time).total_seconds()
        summary = {
            "stage": self.stage,
            "duration_seconds": round(duration, 1),
            "total_steps": self.step,
            "best_loss": round(self.best_loss, 4),
            "status": status,
        }
        if error is not None:
            summary["error_type"] = type(error).__name__
            summary["error"] = str(error)
        with open(self.run_dir / "summary.json", "w", encoding="utf-8") as f:
            json.dump(summary, f, ensure_ascii=False, indent=2)


# ============================================
# 显存监控
# ============================================
def get_vram_usage_gb() -> float:
    """获取当前显存占用（GB）"""
    if torch.cuda.is_available():
        return torch.cuda.memory_allocated() / 1024**3
    return 0.0


def get_vram_total_gb() -> float:
    """获取显存总量（GB）"""
    if torch.cuda.is_available():
        props = torch.cuda.get_device_properties(0)
        # 新版 PyTorch 为 total_memory，旧版别名 total_mem
        total_memory = getattr(props, "total_memory", getattr(props, "total_mem", 0))
        return total_memory / 1024**3
    return 0.0


def clear_cuda_cache():
    """清空 CUDA 缓存（OOM 后调用）"""
    if torch.cuda.is_available():
        torch.cuda.empty_cache()


def handle_oom_error(e: Exception, batch_size: int) -> int:
    """
    处理 OOM 错误，返回建议的新 batch_size（减半，至少为 1）。

    教学点：
    - OOM 是训练中最常见的问题之一
    - 自动降低 batch_size 是最简单的解决方案
    - batch_size 减半是一个比较保守的策略
    """
    clear_cuda_cache()
    new_batch_size = max(1, batch_size // 2)

    print("\n  ⚠️  检测到 CUDA OOM（显存不足）！")
    print(f"  当前 batch_size: {batch_size}")
    print(f"  建议降到: {new_batch_size}")
    print("  (已清空 CUDA 缓存)\n")

    return new_batch_size


def run_with_oom_retries(
    attempt_fn: Callable[[], T],
    on_retry: Callable[[int], None],
    max_retries: int = 3,
) -> T:
    """执行一次训练尝试；OOM 时先回滚再有限重试。"""
    if max_retries < 0:
        raise ValueError("max_retries 必须大于等于 0")
    for attempt in range(max_retries + 1):
        try:
            return attempt_fn()
        except torch.cuda.OutOfMemoryError:
            if attempt == max_retries:
                raise
            on_retry(attempt + 1)
    raise AssertionError("unreachable")


# ============================================
# 学习率调度（warmup + cosine decay）
# ============================================
def get_lr(step: int, total_steps: int, base_lr: float, warmup_steps: int = 100) -> float:
    """
    计算当前步的学习率

    策略：
    - 前 warmup_steps 步：lr 线性增加到 base_lr
    - 之后：cosine decay，lr 从 base_lr 平滑降到 base_lr × 0.1

    教学点：
    - warmup：训练开始时梯度不稳定，用小 lr 热身
    - cosine decay：后期慢慢降低 lr，让模型收敛更稳

    注意：`step=0` 恒为 0，所以调用方要传 **1 起的步号**（`step + 1`），
    否则第一次参数更新会拿到 lr=0，白跑一步。
    """
    if step < warmup_steps:
        # 线性 warmup
        return base_lr * step / max(1, warmup_steps)

    # cosine decay：从 base_lr 平滑降到 min_lr（base_lr 的 10%）
    min_lr_ratio = 0.1
    progress = (step - warmup_steps) / max(1, total_steps - warmup_steps)
    progress = min(1.0, max(0.0, progress))
    cosine = 0.5 * (1.0 + math.cos(math.pi * progress))
    return base_lr * (min_lr_ratio + (1.0 - min_lr_ratio) * cosine)


def accumulation_group_size(micro_idx: int, total: int, configured: int) -> int:
    """返回当前 micro step 所在累积组的实际大小。"""
    if total <= 0 or configured <= 0 or micro_idx < 0 or micro_idx >= total:
        raise ValueError("micro_idx、total 和 configured 不是合法的累积参数")
    group_start = (micro_idx // configured) * configured
    return min(configured, total - group_start)


# ============================================
# 保存 / 加载 checkpoint
# ============================================
def save_checkpoint(model, stage: str, epoch: int, loss: float, is_best: bool = False) -> Path:
    """
    保存模型 checkpoint

    Args:
        model: 模型
        stage: 训练阶段 (pretrain / sft / dpo)
        epoch: 当前 epoch
        loss: 当前 loss
        is_best: 是否是目前最好的模型

    Returns:
        checkpoint 文件路径
    """
    CKPT_DIR.mkdir(parents=True, exist_ok=True)

    ckpt_path = CKPT_DIR / f"{stage}_epoch{epoch}.pth"
    torch.save(model.state_dict(), ckpt_path)
    print(f"  💾 保存 checkpoint: {ckpt_path.name}")

    # 如果是最佳模型，额外保存一份
    if is_best:
        best_path = CKPT_DIR / f"{stage}_best.pth"
        torch.save(model.state_dict(), best_path)
        print(f"  🏆 新的最佳模型！保存为: {best_path.name}")

    return ckpt_path


def load_checkpoint(model, stage: str, epoch: int | None = None, use_best: bool = False):
    """
    加载模型 checkpoint

    Args:
        model: 模型
        stage: 训练阶段
        epoch: 指定 epoch（None = 加载最新的）
        use_best: 是否加载最佳模型

    Returns:
        加载后的模型
    """
    if use_best:
        best_path = CKPT_DIR / f"{stage}_best.pth"
        if best_path.exists():
            print(f"  📂 加载最佳 checkpoint: {best_path.name}")
            model.load_state_dict(torch.load(best_path, map_location="cpu", weights_only=True))
            return model

    if epoch is not None:
        ckpt_path = CKPT_DIR / f"{stage}_epoch{epoch}.pth"
    else:
        ckpt_path = find_latest_checkpoint(stage)

    print(f"  📂 加载 checkpoint: {ckpt_path.name}")
    model.load_state_dict(torch.load(ckpt_path, map_location="cpu", weights_only=True))
    return model


def find_latest_checkpoint(stage: str) -> Path:
    """按数值 epoch 选择最新 checkpoint。"""
    pattern = re.compile(rf"^{re.escape(stage)}_epoch(\d+)\.pth$")
    candidates: list[tuple[int, Path]] = []
    for path in CKPT_DIR.glob(f"{stage}_epoch*.pth"):
        match = pattern.match(path.name)
        if match:
            candidates.append((int(match.group(1)), path))
    if not candidates:
        raise FileNotFoundError(f"未找到 {stage} 的 checkpoint")
    return max(candidates, key=lambda item: item[0])[1]


# ============================================
# GPU 实测校准（pretrain / sft 单模型场景）
# ============================================
def calibrate_training_batch(
    model,
    plan: RuntimePlan,
    seq_len: int,
    vocab_size: int,
    theoretical_batch: int,
    verbose: bool = True,
    hard_max: int = 128,
) -> int:
    """
    在 GPU 上用真实的"前向+反向"逐级试探，校准 micro_batch_size。

    为什么需要实测？
    - 理论公式无法精确覆盖 PyTorch 缓存、cuDNN workspace、不同算子临时显存
    - 同样的模型在不同显卡 / CUDA / PyTorch 版本上占用都不同
    - 实测 torch.cuda.max_memory_allocated() 的峰值最可靠

    探测只做 forward+backward（不 optimizer.step），因此不会改动模型权重；
    AdamW 状态显存是确定值（参数字节数），由 calibrate_micro_batch 理论补上。
    无 GPU 时直接返回理论估算值。
    """
    if plan.device != "cuda":
        return max(1, theoretical_batch)

    model.train()
    if plan.gradient_checkpointing:
        model.gradient_checkpointing_enable()

    params = sum(p.numel() for p in model.parameters())
    optimizer_state_gb = params * plan.optimizer_bytes_per_param / 1024**3
    scaler = make_grad_scaler(plan)

    def probe(batch: int):
        ids = torch.randint(0, vocab_size, (batch, seq_len), device=plan.device)
        model.zero_grad(set_to_none=True)
        with autocast_context(plan):
            out = model(ids, labels=ids)
            loss = out["loss"]
        if scaler is not None:
            scaler.scale(loss).backward()
        else:
            loss.backward()
        model.zero_grad(set_to_none=True)
        del ids, out, loss

    best = calibrate_micro_batch(
        forward_backward_fn=probe,
        usable_vram_gb=plan.usable_vram_gb,
        theoretical_batch=theoretical_batch,
        optimizer_state_gb=optimizer_state_gb,
        verbose=verbose,
        hard_max=hard_max,
    )
    model.zero_grad(set_to_none=True)
    clear_cuda_cache()
    return best


# ============================================
# 为某个训练阶段构造运行时计划（硬件自适应总入口）
# ============================================
def build_stage_plan(
    config,
    stage_name: str,
    stage_cfg,
    model_cfg,
    model=None,
    custom_calibrate=None,
    verbose: bool = True,
):
    """
    综合"用户配置 + 真实硬件"，为 pretrain/sft/dpo 某个阶段确定运行时计划。

    流程：
    1. 探测 GPU（显存、bf16、TF32 等）
    2. 决定设备、混合精度、是否梯度检查点
    3. 理论估算 micro_batch
    4. GPU 且开启 auto_tune 时，用真实前向+反向实测校准（最准）
    5. 计算梯度累积步数，凑到目标等效大 batch

    Args:
        config: FullConfig
        stage_name: "pretrain" / "sft" / "dpo"
        stage_cfg: 该阶段的 TrainingConfig
        model_cfg: core.config.ModelConfig
        model: 待训练模型；传入时会被原地移动（nn.Module.to）到决策设备并用于实测。
               DPO 这种多模型场景可传 None，自行移动后再做自定义实测。
        custom_calibrate: DPO 等特殊场景的自定义实测回调 (plan, theo)->batch

    Returns:
        (plan, hardware_profile) 二元组。
        传入的 model 由 nn.Module.to 原地移动到决策设备，调用方继续使用原对象即可，
        因此不通过返回值回传模型（DPO 传 None 时由调用方自行移动 policy/ref）。
    """
    from core.config import auto_calculate_batch_size
    from core.hardware import (
        compute_accumulation_steps,
        detect_hardware,
        enable_tf32_if_needed,
        plan_runtime,
        resolve_usable_vram,
    )

    hw = detect_hardware()
    from llm_lab.runtime import PROFILE_DEFAULTS, ResourceProfile, resolve_runtime_plan

    profile_plan = resolve_runtime_plan(config, hw, stage_name)
    defaults = PROFILE_DEFAULTS[ResourceProfile(profile_plan.profile)]
    target_effective_batch = (
        config.hardware.target_effective_batch_size
        if profile_plan.decision_sources["target_effective_batch_size"] == "user"
        else defaults.target_effective_batch_size
    )

    # 1. 设备：GPU 优先；GPU 不可用时 CPU 兜底并打印醒目警告（resolve_device 内部处理）
    device = profile_plan.device

    # 2. 可用显存预算
    usable, _ = resolve_usable_vram(hw, config.hardware.vram_limit_gb)

    # 3. 精度与梯度检查点
    precision = profile_plan.precision
    checkpointing = profile_plan.gradient_checkpointing

    # 4. 理论 micro_batch
    manual_batch = stage_cfg.micro_batch_size is not None
    if manual_batch:
        theo_batch = stage_cfg.micro_batch_size
    elif device == "cuda":
        theo_batch = auto_calculate_batch_size(
            model_cfg,
            usable,
            stage_cfg.seq_len,
            stage_name,
            precision=precision,
            gradient_checkpointing=checkpointing,
        )
        theo_batch = min(theo_batch, profile_plan.auto_tune_max_batch)
    else:
        theo_batch = 2  # CPU 保守值，避免内存爆炸

    # 5. 构造计划（先用理论值）
    plan = plan_runtime(
        hw,
        precision_pref=config.hardware.precision,
        checkpoint_pref=config.hardware.gradient_checkpointing,
        configured_vram_limit=config.hardware.vram_limit_gb,
        theoretical_batch=theo_batch,
        target_effective_batch=target_effective_batch,
    )
    plan.device = device
    plan.usable_vram_gb = usable
    plan.gradient_checkpointing = checkpointing
    plan.micro_batch_size = max(1, theo_batch)
    plan.warn_threshold = config.hardware.warn_threshold
    plan.profile = profile_plan.profile
    plan.sequence_length_limit = profile_plan.sequence_length_limit
    plan.auto_tune_max_batch = profile_plan.auto_tune_max_batch
    plan.decision_sources = dict(profile_plan.decision_sources)

    # 把传入的模型移动到决策设备（nn.Module.to 为原地移动；DPO 传 None 自行处理）
    # 这样实测校准的探针输入与模型权重必在同一设备，避免 cuda/cpu 混用报错
    if model is not None:
        model = model.to(device)

    # 6. GPU 实测校准（自动模式且用户未手动锁死 batch）
    #    单模型场景传入 model 可直接实测；DPO 传 model=None 且无 custom_calibrate
    #    时跳过本步（DPO 入口会自行做双模型实测），避免对 None 调用而打印误导性警告
    can_calibrate = model is not None or custom_calibrate is not None
    if device == "cuda" and config.hardware.auto_tune and not manual_batch and can_calibrate:
        if verbose:
            print("  实测校准 micro_batch_size（真实前向+反向探测显存）...")
        try:
            if custom_calibrate is not None:
                measured = custom_calibrate(plan, theo_batch)
            else:
                measured = calibrate_training_batch(
                    model,
                    plan,
                    stage_cfg.seq_len,
                    model_cfg.vocab_size,
                    theo_batch,
                    verbose=verbose,
                    hard_max=profile_plan.auto_tune_max_batch,
                )
            plan.micro_batch_size = max(1, measured)
            plan.calibrated = True
            if verbose:
                print(f"  ✅ 实测安全 micro_batch_size = {plan.micro_batch_size}")
        except Exception as e:
            print(f"  ⚠️ 实测校准失败（{e}），回退理论值 {theo_batch}")
            plan.micro_batch_size = max(1, theo_batch)

    # 7. 梯度累积步数
    if stage_cfg.gradient_accumulation_steps is not None:
        plan.accumulation_steps = max(1, stage_cfg.gradient_accumulation_steps)
    else:
        plan.accumulation_steps = compute_accumulation_steps(
            plan.micro_batch_size,
            config.hardware.target_effective_batch_size
            if profile_plan.decision_sources["target_effective_batch_size"] == "user"
            else target_effective_batch,
        )
    plan.effective_batch_size = plan.micro_batch_size * plan.accumulation_steps

    # 8. TF32（Ampere+）
    if device == "cuda":
        enable_tf32_if_needed(plan)

    return plan, hw


# ============================================
# 通用训练循环（AMP + 梯度累积）
# ============================================
def train_loop(
    model,
    dataloader: DataLoader,
    optimizer,
    logger: ExperimentLogger,
    device: str,
    epochs: int,
    stage: str,
    tokenizer=None,
    plan: RuntimePlan | None = None,
    sample_interval: int = 200,
    grad_clip: float = 1.0,
    warmup_steps: int = 100,
    sample_prompt: str = "人工智能",
):
    """
    通用训练循环

    性能特性（由 plan 决定，plan 来自 core/hardware.py 的自适应决策）：
    - 混合精度 AMP：bf16/fp16 前向，激活值显存减半、计算更快
    - 梯度累积：micro_batch × accumulation_steps 等效大 batch，小显存也能稳定训练
    - 梯度裁剪：防止梯度爆炸
    - 学习率调度：warmup + cosine decay（按"参数更新步"计数）

    Args:
        plan: 运行时计划（精度、累积步数、显存预算等）；None 时用保守默认
        其余参数同名。
    """
    if plan is None:
        plan = RuntimePlan(device=device)

    model.train()
    if plan.gradient_checkpointing:
        model.gradient_checkpointing_enable()

    # fp16 需要 GradScaler；bf16/fp32 不需要
    scaler = make_grad_scaler(plan)

    accum = max(1, plan.accumulation_steps)
    micro_steps_per_epoch = len(dataloader)
    # 参数更新步数（每个完整累积组算一步，末尾不足一组也更新一次）
    updates_per_epoch = math.ceil(micro_steps_per_epoch / accum)
    total_update_steps = updates_per_epoch * epochs
    base_lr = optimizer.param_groups[0]["lr"]

    print(f"\n{'=' * 60}")
    print(f"  开始训练: {stage}")
    print(
        f"  精度: {plan.precision.upper()} | 梯度检查点: {'开' if plan.gradient_checkpointing else '关'}"
    )
    print(
        f"  micro_batch={plan.micro_batch_size} × 累积{accum}步 = 等效batch {plan.micro_batch_size * accum}"
    )
    print(f"  总参数更新步: {total_update_steps} ({epochs} epochs × {updates_per_epoch} updates)")
    print(f"  基础学习率: {base_lr} | Warmup: {warmup_steps} 步 | 梯度裁剪: {grad_clip}")
    print(f"{'=' * 60}\n")

    update_step = 0
    vram_warned = False

    for epoch in range(epochs):
        epoch_loss = 0.0
        epoch_micro_count = 0
        epoch_start = time.time()
        optimizer.zero_grad()

        for micro_idx, (input_ids, labels) in enumerate(dataloader):
            input_ids = input_ids.to(device)
            labels = labels.to(device)

            # ---- 前向（混合精度）----
            # 梯度累积：把 loss 除以累积步数，累积完的梯度恰好等于"大 batch 平均梯度"
            group_size = accumulation_group_size(micro_idx, micro_steps_per_epoch, accum)
            with autocast_context(plan):
                outputs = model(input_ids, labels=labels)
                loss = outputs["loss"] / group_size

            # ---- 反向（fp16 走 scaler，bf16/fp32 直接反传）----
            if scaler is not None:
                scaler.scale(loss).backward()
            else:
                loss.backward()

            # 记录还原后的真实 loss（乘回累积步数）
            real_loss = loss.item() * group_size
            epoch_loss += real_loss
            epoch_micro_count += 1

            vram = get_vram_usage_gb()
            current_lr = optimizer.param_groups[0]["lr"]
            logger.log_loss(epoch, real_loss, current_lr, vram)

            # 显存峰值接近预算时警告（只警告一次）
            budget = plan.usable_vram_gb if plan.usable_vram_gb > 0 else 0
            if not vram_warned and budget > 0 and vram > budget * plan.warn_threshold:
                print(f"\n  ⚠️  显存峰值接近预算: {vram:.2f}/{budget:.2f} GB\n")
                vram_warned = True

            is_last_micro = micro_idx == micro_steps_per_epoch - 1
            is_accum_boundary = (micro_idx + 1) % accum == 0

            # ---- 累积够一组，执行一次参数更新 ----
            if is_accum_boundary or is_last_micro:
                # 学习率调度（按参数更新步；get_lr 的 step=0 恒为 0，故传 step+1）
                current_lr = get_lr(update_step + 1, total_update_steps, base_lr, warmup_steps)
                for pg in optimizer.param_groups:
                    pg["lr"] = current_lr

                # 梯度裁剪（fp16 时先 unscale 再裁剪，阈值才准确）
                if grad_clip > 0:
                    if scaler is not None:
                        scaler.unscale_(optimizer)
                    torch.nn.utils.clip_grad_norm_(model.parameters(), grad_clip)

                if scaler is not None:
                    scaler.step(optimizer)
                    scaler.update()
                else:
                    optimizer.step()
                optimizer.zero_grad()
                update_step += 1

                # 定期生成样本（推理默认走 KV cache，更快）
                if tokenizer is not None and update_step % sample_interval == 0:
                    _generate_and_log_sample(
                        model, tokenizer, plan, logger, epoch, device, sample_prompt
                    )
                    model.train()
                    if plan.gradient_checkpointing:
                        model.gradient_checkpointing_enable()

            # 打印进度（按 micro batch）
            if micro_idx % 10 == 0 or is_last_micro:
                print(
                    f"[{stage}] Epoch {epoch + 1}/{epochs} | "
                    f"Micro {micro_idx + 1}/{micro_steps_per_epoch} | "
                    f"Loss: {real_loss:.4f} | "
                    f"LR: {current_lr:.2e} | "
                    f"VRAM: {vram:.2f} GB"
                )

        # epoch 结束
        avg_loss = epoch_loss / max(1, epoch_micro_count)
        epoch_time = time.time() - epoch_start

        print(f"\n  📊 Epoch {epoch + 1} 完成")
        print(f"     平均 Loss: {avg_loss:.4f}")
        print(f"     耗时: {epoch_time:.1f} 秒\n")

        # 判断是否最佳
        is_best = avg_loss < logger.best_loss
        if is_best:
            logger.best_loss = avg_loss

        # 保存 checkpoint
        save_checkpoint(model, stage, epoch + 1, avg_loss, is_best=is_best)

    print(f"\n{'=' * 60}")
    print(f"  ✅ 训练完成: {stage}")
    print(f"  最佳 Loss: {logger.best_loss:.4f}")
    print(f"  实验记录: {logger.run_dir}")
    print(f"{'=' * 60}\n")

    logger.close()


def _generate_and_log_sample(model, tokenizer, plan, logger, epoch, device, prompt):
    """训练中生成一个样本并记录（内部使用，推理走 KV cache）"""
    from llm_lab.model.architecture import generate

    model.eval()
    try:
        prompt_ids = tokenizer.encode(prompt, add_special_tokens=False)
        prompt_tensor = torch.tensor([prompt_ids], dtype=torch.long).to(device)
        with torch.no_grad():
            generated = generate(
                model,
                prompt_tensor,
                max_new_tokens=40,
                temperature=0.8,
                top_p=0.9,
                eos_token_id=tokenizer.eos_token_id,
                use_cache=True,
            )
        gen_tokens = generated[0].tolist()[len(prompt_ids) :]
        response = tokenizer.decode(gen_tokens, skip_special_tokens=True)
        logger.log_sample(epoch + 1, prompt, response)
        print(f"\n  📝 样本记录: '{prompt}' -> '{response[:50]}'\n")
    except Exception as e:
        print(f"  (样本生成失败: {e})")
