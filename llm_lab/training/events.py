"""训练事件。"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any


@dataclass(frozen=True)
class TrainingEvent:
    """训练过程中的结构化事件（进度、指标、状态变化）。"""

    name: str
    payload: dict[str, Any] = field(default_factory=dict)
