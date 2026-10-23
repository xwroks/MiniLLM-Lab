"""训练事件。"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any


@dataclass(frozen=True)
class TrainingEvent:
    name: str
    payload: dict[str, Any] = field(default_factory=dict)
