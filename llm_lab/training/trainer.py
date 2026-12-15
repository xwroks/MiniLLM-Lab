"""统一、可恢复的单机训练状态机。"""

from __future__ import annotations

import contextlib
import math
import time
from collections.abc import Callable, Iterable
from dataclasses import dataclass
from pathlib import Path

import torch

from core.hardware import is_cuda_oom
from llm_lab.data.batching import crop_to_content, move_batch_to_device
from llm_lab.training.engine import accumulation_group_size

from .checkpoints import CheckpointCompatibility, CheckpointManager
from .control import (
    ContinueTrainingControl,
    ControlDecision,
    TrainingControl,
    TrainingPaused,
    TrainingTerminated,
)
from .events import TrainingEvent
from .state import TrainerState


class TrainingOOMError(RuntimeError):
    """OOM 重试耗尽。"""


@dataclass
class TrainingSummary:
    """一次训练结束的摘要：训练状态与指标。"""

    state: TrainerState
    metrics: dict[str, float]


class Trainer:
    """可恢复训练主循环：梯度累积、AMP、OOM 重试与 checkpoint。"""

    def __init__(
        self,
        model,
        optimizer,
        scheduler,
        strategy,
        dataloader: Iterable,
        checkpoint_manager: CheckpointManager,
        compatibility: CheckpointCompatibility,
        *,
        epochs: int,
        device: str,
        context=None,
        scaler=None,
        accumulation_steps: int = 1,
        grad_clip: float = 1.0,
        checkpoint_every_updates: int = 1,
        checkpoint_min_interval_seconds: float = 0.0,
        max_oom_retries: int = 3,
        autocast_factory: Callable = contextlib.nullcontext,
        event_sink: Callable[[TrainingEvent], None] | None = None,
        artifacts=None,
        control: TrainingControl | None = None,
    ):
        if epochs <= 0 or accumulation_steps <= 0:
            raise ValueError("epochs 和 accumulation_steps 必须大于 0")
        self.model = model
        self.optimizer = optimizer
        self.scheduler = scheduler
        self.strategy = strategy
        self.dataloader = dataloader
        self.checkpoints = checkpoint_manager
        self.compatibility = compatibility
        self.epochs = epochs
        self.device = device
        self.context = context
        self.scaler = scaler
        self.accumulation_steps = accumulation_steps
        self.grad_clip = grad_clip
        self.checkpoint_every_updates = max(1, checkpoint_every_updates)
        # 恢复点写入节流（秒）。0 = 每次更新都写（旧行为）。
        # 恢复点是「尽力而为」的快照：跳过的更新在恢复时会被重放，
        # 语义无损，只是多算一遍——用时间换吞吐值得。关键路径
        # （开始/暂停/中断/结束）永远强制写入。
        self.checkpoint_min_interval_seconds = max(0.0, checkpoint_min_interval_seconds)
        self._last_recovery_saved_at = float("-inf")
        self._last_recovery_path: Path | None = None
        self.max_oom_retries = max_oom_retries
        self.autocast_factory = autocast_factory
        self.event_sink = event_sink or (lambda event: None)
        self.artifacts = artifacts
        self.control = control or ContinueTrainingControl()
        self.state = TrainerState()
        self.last_metrics: dict[str, float] = {}
        self.adaptive_chunk_size: int | None = None
        self._active_chunk_size: int | None = None
        # 进度输出：默认把整轮训练切成约 20 条日志，长训练也能在终端
        # 看到进展，短训练（<20 次更新）则每次更新都打印一行。
        self._log_every_updates = 1
        self._train_started_at = 0.0

    def fit(
        self,
        resume_from=None,
        max_updates: int | None = None,
    ) -> TrainingSummary:
        self._log_training_start()
        if self.artifacts is None:
            summary = self._fit_impl(resume_from, max_updates)
            self._log_training_end(summary)
            return summary
        self.artifacts.finish("running")
        try:
            summary = self._fit_impl(resume_from, max_updates)
        except TrainingPaused as exc:
            self.artifacts.finish("paused", exc, checkpoint=str(exc.checkpoint))
            raise
        except TrainingTerminated as exc:
            self.artifacts.finish("interrupted", exc, checkpoint=str(exc.checkpoint))
            raise
        except KeyboardInterrupt as exc:
            self.artifacts.finish("interrupted", exc)
            raise
        except Exception as exc:
            self.artifacts.finish("failed", exc)
            raise
        self.artifacts.finish(
            summary.state.status,
            update_step=summary.state.update_step,
            epoch=summary.state.epoch,
            metrics=summary.metrics,
        )
        self._log_training_end(summary)
        return summary

    def _log_training_start(self) -> None:
        self._train_started_at = time.perf_counter()
        try:
            batches_per_epoch = len(self.dataloader)
        except TypeError:
            batches_per_epoch = 0
        if batches_per_epoch:
            total_updates = max(
                1,
                math.ceil(batches_per_epoch / max(1, self.accumulation_steps)) * self.epochs,
            )
            self._log_every_updates = max(1, total_updates // 20)
        else:
            self._log_every_updates = 1
        print(f"\n{'=' * 60}")
        stage_name = getattr(self.strategy, "name", type(self.strategy).__name__)
        print(f"  开始训练: {stage_name}")
        print(
            f"  {self.epochs} epochs × {batches_per_epoch or '?'} micro-batch"
            f" | 梯度累积 {self.accumulation_steps} | 设备 {self.device}"
        )
        print(f"{'=' * 60}", flush=True)

    def _log_progress(self) -> None:
        lr = None
        get_last_lr = getattr(self.scheduler, "get_last_lr", None)
        if callable(get_last_lr):
            learning_rates = get_last_lr()
            if learning_rates:
                lr = float(learning_rates[0])
        parts = [
            f"  step {self.state.update_step}",
            f"epoch {self.state.epoch + 1}/{self.epochs}",
        ]
        loss = self.last_metrics.get("loss")
        if loss is not None:
            parts.append(f"loss {float(loss):.4f}")
        padding_ratio = self.last_metrics.get("padding_ratio")
        if padding_ratio is not None:
            parts.append(f"padding {float(padding_ratio) * 100:.1f}%")
        if lr is not None:
            parts.append(f"lr {lr:.3g}")
        print(" | ".join(parts), flush=True)

    def _log_training_end(self, summary: TrainingSummary) -> None:
        elapsed = max(0.0, time.perf_counter() - self._train_started_at)
        print(f"\n  训练结束: {summary.state.status}")
        print(f"  参数更新 {summary.state.update_step} 次 | 用时 {elapsed:.1f}s")
        if summary.metrics:
            rendered = ", ".join(
                f"{name}={float(value):.6g}" for name, value in summary.metrics.items()
            )
            print(f"  最终指标: {rendered}")
        print(f"{'=' * 60}", flush=True)

    def _fit_impl(
        self,
        resume_from=None,
        max_updates: int | None = None,
    ) -> TrainingSummary:
        if resume_from is not None:
            loaded = self.checkpoints.load(
                resume_from,
                self.model,
                self.optimizer,
                self.scheduler,
                self.scaler,
                self.compatibility,
            )
            self.state = loaded.state
            self.state.status = "running"
        else:
            self.state = TrainerState()
            self._save_recovery(force=True)

        while self.state.epoch < self.epochs:
            try:
                completed = self._run_from_state(max_updates)
                if not completed:
                    self.state.status = "interrupted"
                    self._save_recovery(force=True)
                    return TrainingSummary(self.state, dict(self.last_metrics))
            except Exception as exc:
                if not is_cuda_oom(exc):
                    raise
                retry = self.state.oom_retries + 1
                if retry > self.max_oom_retries:
                    self.state.status = "failed"
                    raise TrainingOOMError(f"OOM 重试耗尽: {self.max_oom_retries}") from exc
                failed_chunk = self._active_chunk_size or 1
                self.adaptive_chunk_size = max(1, failed_chunk // 2)
                loaded = self.checkpoints.load(
                    self.checkpoints.latest_path(),
                    self.model,
                    self.optimizer,
                    self.scheduler,
                    self.scaler,
                    self.compatibility,
                )
                self.state = loaded.state
                self.state.oom_retries = retry
                self.optimizer.zero_grad(set_to_none=True)
                if torch.cuda.is_available():
                    torch.cuda.empty_cache()
                self.event_sink(
                    TrainingEvent(
                        "oom_retry",
                        {
                            "retry": retry,
                            "compute_chunk_size": self.adaptive_chunk_size,
                        },
                    )
                )

        self.state.status = "completed"
        self._save_recovery(force=True)
        return TrainingSummary(self.state, dict(self.last_metrics))

    def _run_from_state(self, max_updates: int | None) -> bool:
        total_batches = len(self.dataloader)
        batch_sampler = getattr(self.dataloader, "batch_sampler", None)
        set_epoch = getattr(batch_sampler, "set_epoch", None)
        if callable(set_epoch):
            set_epoch(self.state.epoch)
        self.model.train()
        self.optimizer.zero_grad(set_to_none=True)
        start_batch = self.state.batch_index

        for micro_idx, raw_batch in enumerate(self.dataloader):
            if micro_idx < start_batch:
                continue
            # padding_ratio 保持「裁剪前」的口径：它是一项教学指标，
            # 讲的是「分桶采样把 padding 压到多低」——裁剪后永远≈0 就失去意义了
            padding_ratio = self._padding_ratio(raw_batch)
            batch = move_batch_to_device(crop_to_content(raw_batch), self.device)
            group_size = accumulation_group_size(micro_idx, total_batches, self.accumulation_steps)
            self.last_metrics = self._compute_and_backward(batch, group_size)
            if padding_ratio is not None:
                self.last_metrics["padding_ratio"] = padding_ratio

            boundary = (micro_idx + 1) % self.accumulation_steps == 0
            is_last = micro_idx + 1 == total_batches
            if not (boundary or is_last):
                continue

            if self.scaler is not None:
                self.scaler.unscale_(self.optimizer)
            if self.grad_clip > 0:
                torch.nn.utils.clip_grad_norm_(self.model.parameters(), self.grad_clip)
            # fp16 的 GradScaler 在梯度含 inf/nan 时会整步跳过 optimizer.step。
            # 此时绝不能推进 scheduler 和 update_step——LR 曲线的
            # 「步」的定义是真实发生的参数更新，跳过的更新不是一步。
            #
            # 注意：不能用 ``parameter._version`` 判断是否真的更新了。
            # CUDA 上的 fused AdamW 直接改 storage，不经过 autograd 的版本计数，
            # `_version` 不会变化——在 GPU 上会把每一次真实更新都误判成「跳过」，
            # 导致 update_step 永远为 0、学习率调度器不前进。
            parameters = [
                parameter for group in self.optimizer.param_groups for parameter in group["params"]
            ]
            has_grad = any(parameter.grad is not None for parameter in parameters)
            versions = [parameter._version for parameter in parameters]
            if self.scaler is not None:
                get_scale = getattr(self.scaler, "get_scale", None)
                scale_before = get_scale() if callable(get_scale) else None
                self.scaler.step(self.optimizer)
                self.scaler.update()
                if scale_before is not None and callable(get_scale):
                    # 真实 GradScaler：scale 变小说明这一步检测到 inf/nan 被跳过
                    stepped = has_grad and get_scale() >= scale_before
                else:
                    # 读不到 scale 的自定义 scaler：退回版本计数判断
                    stepped = has_grad and any(
                        parameter._version != version
                        for parameter, version in zip(parameters, versions, strict=True)
                    )
            else:
                self.optimizer.step()
                stepped = has_grad
            if stepped:
                if self.scheduler is not None:
                    self.scheduler.step()
            self.optimizer.zero_grad(set_to_none=True)
            self.state.batch_index = micro_idx + 1

            if stepped:
                self.state.micro_step = 0
                self.state.update_step += 1
                loss = self.last_metrics.get("loss")
                if loss is not None and math.isfinite(float(loss)):
                    best = self.state.best_metric
                    if best is None or float(loss) < float(best):
                        self.state.best_metric = float(loss)
                self.event_sink(
                    TrainingEvent(
                        "train.progress",
                        {
                            "update_step": self.state.update_step,
                            "micro_step": self.state.micro_step,
                            "epoch": self.state.epoch,
                            "best_metric": self.state.best_metric,
                            **self.last_metrics,
                        },
                    )
                )
                if (
                    self.state.update_step % self._log_every_updates == 0
                    or micro_idx + 1 == total_batches
                ):
                    self._log_progress()
                if self.state.update_step % self.checkpoint_every_updates == 0:
                    self._save_recovery()

            # 控制轮询不能只在「真实更新」分支里：梯度持续 inf/nan 导致
            # 整步被跳时，若直接 continue，暂停/取消会长时间不生效，
            # 只能等 30s 看门狗强杀（落成 INTERRUPTED 而非 PAUSED）。
            decision = self.control.poll(self.state)
            if decision is not ControlDecision.CONTINUE:
                self.state.status = "paused" if decision is ControlDecision.PAUSE else "interrupted"
                checkpoint = self._save_recovery(force=True)
                self.event_sink(
                    TrainingEvent(
                        "train.controlled_stop",
                        {
                            "decision": decision.value,
                            "checkpoint": str(checkpoint),
                            "update_step": self.state.update_step,
                        },
                    )
                )
                exception = (
                    TrainingPaused if decision is ControlDecision.PAUSE else TrainingTerminated
                )
                raise exception(checkpoint, self.state)
            if max_updates is not None and self.state.update_step >= max_updates:
                return False

        self.state.epoch += 1
        self.state.batch_index = 0
        return True

    def _compute_and_backward(self, batch, group_size: int) -> dict[str, float]:
        first_tensor = next(
            (value for value in batch if torch.is_tensor(value) and value.ndim > 0), None
        )
        logical_size = int(first_tensor.shape[0]) if first_tensor is not None else 1
        chunk_size = min(self.adaptive_chunk_size or logical_size, logical_size)
        self._active_chunk_size = chunk_size
        # 归一化权重按策略的 loss 归约单位选择：
        # - token 归约（Pretrain/SFT 的 CE 平均）：按「有效目标 token 数」加权。
        #   否则 padding 多的切片与满切片权重相同，pad 会稀释真实梯度比例。
        # - sample 归约（DPO 的 per-sample 平均）：按样本数加权（旧行为）。
        token_weighted = getattr(self.strategy, "reduction", "sample") == "token"
        if token_weighted:
            supervised = batch[1][:, 1:].ne(-100)  # 与模型内部 shift 后的有效目标一致
            total_weight = int(supervised.sum())
        else:
            total_weight = logical_size
        totals: dict[str, float] = {}
        for start in range(0, logical_size, chunk_size):
            end = min(start + chunk_size, logical_size)
            current_size = end - start
            chunk_weight = int(supervised[start:end].sum()) if token_weighted else current_size
            sub_batch = tuple(
                value[start:end]
                if torch.is_tensor(value) and value.ndim > 0 and value.shape[0] == logical_size
                else value
                for value in batch
            )
            with self.autocast_factory():
                output = self.strategy.compute(self.model, sub_batch, self.context)
                if chunk_weight == 0 or total_weight == 0:
                    loss = output.loss * 0.0  # 该切片没有有效目标：零贡献
                else:
                    loss = output.loss * (chunk_weight / total_weight) / group_size
            if self.scaler is not None:
                self.scaler.scale(loss).backward()
            else:
                loss.backward()
            for name, value in output.metrics.items():
                totals[name] = totals.get(name, 0.0) + float(value) * chunk_weight
        self._active_chunk_size = None
        if total_weight <= 0:
            return totals
        return {name: total / total_weight for name, total in totals.items()}

    def _padding_ratio(self, batch) -> float | None:
        """整批的 padding 占比（对裁剪前的原始 batch 计算）。"""
        if len(batch) < 2:
            return None
        labels = batch[1]
        if not torch.is_tensor(labels) or labels.ndim < 2:
            return None
        if len(batch) >= 4 and torch.is_tensor(batch[3]) and batch[3].ndim >= 2:
            valid = labels.ne(-100).sum() + batch[3].ne(-100).sum()
            total = labels.numel() + batch[3].numel()
        else:
            valid = labels.ne(-100).sum()
            total = labels.numel()
        return 1.0 - float(valid) / max(1, total)

    def _crop_to_content(self, batch):
        """把 batch 的行宽裁到「本批最长有效内容」（实现见 data.batching）。"""
        return crop_to_content(batch)

    def _save_recovery(self, force: bool = False):
        now = time.monotonic()
        if (
            not force
            and self.checkpoint_min_interval_seconds > 0
            and now - self._last_recovery_saved_at < self.checkpoint_min_interval_seconds
            and self._last_recovery_path is not None
        ):
            # 节流：沿用上一次快照。恢复时多算一段，语义无损。
            return self._last_recovery_path
        path = self.checkpoints.save(
            "latest",
            self.model,
            self.optimizer,
            self.scheduler,
            self.scaler,
            self.state,
            self.compatibility,
        )
        self._last_recovery_saved_at = now
        self._last_recovery_path = path
        return path
