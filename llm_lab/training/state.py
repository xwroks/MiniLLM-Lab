"""可序列化训练状态。"""

from __future__ import annotations

from dataclasses import dataclass


@dataclass
class TrainerState:
    """可恢复的训练进度：epoch、batch、micro/update 步与最佳指标。"""

    epoch: int = 0
    batch_index: int = 0
    micro_step: int = 0
    update_step: int = 0
    best_metric: float | None = None
    oom_retries: int = 0
    status: str = "running"
