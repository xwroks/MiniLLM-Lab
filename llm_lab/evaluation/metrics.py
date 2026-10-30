"""评估指标的数值安全实现。"""

from __future__ import annotations

import math
from collections.abc import Sequence

PERPLEXITY_LIMIT = 20.0


def safe_perplexity(loss: float, limit: float = PERPLEXITY_LIMIT) -> float:
    """限制指数输入，避免异常模型使报告溢出；非有限 loss 直接拒绝。"""
    value = float(loss)
    if not math.isfinite(value):
        raise ValueError("loss 非有限（NaN/Inf），无法计算 perplexity")
    return math.exp(min(value, float(limit)))


def preference_accuracy(
    chosen_rewards: Sequence[float], rejected_rewards: Sequence[float]
) -> float:
    """偏好准确率：chosen 分数严格高于 rejected 的样本占比。"""
    if len(chosen_rewards) != len(rejected_rewards) or not chosen_rewards:
        raise ValueError("奖励序列必须等长且非空")
    return sum(
        float(chosen > rejected)
        for chosen, rejected in zip(chosen_rewards, rejected_rewards, strict=True)
    ) / len(chosen_rewards)


class WeightedMetrics:
    """按有效 token 或有效样本聚合指标。"""

    def __init__(self) -> None:
        self._totals: dict[str, float] = {}
        self._weights: dict[str, int] = {}

    def update(self, metrics: dict[str, float], weight: int) -> None:
        if weight <= 0:
            raise ValueError("指标权重必须大于 0")
        for name, value in metrics.items():
            self._totals[name] = self._totals.get(name, 0.0) + float(value) * weight
            self._weights[name] = self._weights.get(name, 0) + weight

    def result(self) -> dict[str, float]:
        return {name: total / self._weights[name] for name, total in self._totals.items()}
