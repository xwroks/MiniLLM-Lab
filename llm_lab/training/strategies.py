"""Pretrain、SFT 与 DPO 的无状态训练策略。"""

from __future__ import annotations

from abc import ABC, abstractmethod
from dataclasses import dataclass
from typing import Any

import torch
import torch.nn.functional as F


@dataclass
class StageOutput:
    loss: torch.Tensor
    metrics: dict[str, float]


@dataclass
class DPOContext:
    reference_model: torch.nn.Module | None = None
    reference_cache: Any = None


class StageStrategy(ABC):
    name: str
    # loss 的归约单位："sample"（按样本对平均，如 DPO）或 "token"
    # （每个有效目标 token 的平均损失，如 Pretrain/SFT）。
    # Trainer 的分块累加用它决定加权方式：padding 多的切片不该
    # 因为样本数相同而获得与满切片一样的损失权重。
    reduction: str = "sample"

    @abstractmethod
    def compute(self, model, batch, context: Any) -> StageOutput:
        raise NotImplementedError


def _validate_labels(labels: torch.Tensor, stage: str) -> None:
    valid = labels[:, 1:].ne(-100).any(dim=1)
    if not bool(valid.all()):
        raise ValueError(f"{stage} batch 包含没有有效目标 token 的样本")


class _CausalLMStrategy(StageStrategy):
    reduction = "token"  # CE loss 按「有效目标 token 的均值」归约

    def compute(self, model, batch, context=None) -> StageOutput:
        input_ids, labels = batch
        _validate_labels(labels, self.name)
        output = model(input_ids=input_ids, labels=labels)
        loss = output["loss"]
        return StageOutput(loss=loss, metrics={"loss": float(loss.detach())})


class PretrainStrategy(_CausalLMStrategy):
    name = "Pretrain"


class SFTStrategy(_CausalLMStrategy):
    name = "SFT"


def sequence_log_probs(model, input_ids: torch.Tensor, labels: torch.Tensor) -> torch.Tensor:
    _validate_labels(labels, "DPO")
    logits = model(input_ids=input_ids)["logits"][:, :-1].float()
    shifted = labels[:, 1:]
    mask = shifted.ne(-100)
    safe_labels = shifted.clamp(min=0)
    token_log_probs = F.log_softmax(logits, dim=-1).gather(2, safe_labels.unsqueeze(-1)).squeeze(-1)
    return (token_log_probs * mask).sum(dim=-1)


def dpo_loss(
    policy_chosen_logps: torch.Tensor,
    policy_rejected_logps: torch.Tensor,
    ref_chosen_logps: torch.Tensor,
    ref_rejected_logps: torch.Tensor,
    beta: float = 0.1,
):
    chosen_rewards = beta * (policy_chosen_logps - ref_chosen_logps).detach()
    rejected_rewards = beta * (policy_rejected_logps - ref_rejected_logps).detach()
    logits = beta * (
        (policy_chosen_logps - ref_chosen_logps) - (policy_rejected_logps - ref_rejected_logps)
    )
    loss = -F.logsigmoid(logits).mean()
    return loss, chosen_rewards.mean(), rejected_rewards.mean()


class DPOStrategy(StageStrategy):
    name = "DPO"

    def __init__(self, beta: float = 0.1, reference_mode: str = "auto"):
        if beta <= 0:
            raise ValueError("DPO beta 必须大于 0")
        self.beta = beta
        if reference_mode not in ("online", "cache", "auto"):
            raise ValueError("reference_mode 必须是 online、cache 或 auto")
        self.reference_mode = reference_mode

    def compute(self, model, batch, context: DPOContext) -> StageOutput:
        if context is None:
            raise ValueError("DPO 需要参考模型或参考缓存")
        chosen_ids, chosen_labels, rejected_ids, rejected_labels = batch[:4]
        indices = batch[4] if len(batch) > 4 else None
        use_cache = (
            context.reference_cache is not None
            and indices is not None
            and self.reference_mode != "online"
        )
        if use_cache:
            ref_chosen, ref_rejected = context.reference_cache.get(indices)
            ref_chosen = ref_chosen.to(chosen_ids.device)
            ref_rejected = ref_rejected.to(chosen_ids.device)
        else:
            if self.reference_mode == "cache":
                raise ValueError("cache 模式需要参考缓存和样本索引")
            if context.reference_model is None:
                raise ValueError("DPO 在线模式需要 reference_model")
            with torch.no_grad():
                ref_chosen = sequence_log_probs(context.reference_model, chosen_ids, chosen_labels)
                ref_rejected = sequence_log_probs(
                    context.reference_model, rejected_ids, rejected_labels
                )
        policy_chosen = sequence_log_probs(model, chosen_ids, chosen_labels)
        policy_rejected = sequence_log_probs(model, rejected_ids, rejected_labels)
        loss, chosen_reward, rejected_reward = dpo_loss(
            policy_chosen, policy_rejected, ref_chosen, ref_rejected, self.beta
        )
        margin = chosen_reward - rejected_reward
        return StageOutput(
            loss=loss,
            metrics={
                "loss": float(loss.detach()),
                "chosen_reward": float(chosen_reward),
                "rejected_reward": float(rejected_reward),
                "reward_margin": float(margin),
                "preference_accuracy": float(
                    (policy_chosen - policy_rejected > ref_chosen - ref_rejected).float().mean()
                ),
            },
        )
