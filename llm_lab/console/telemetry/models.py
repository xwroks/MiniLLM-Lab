"""遥测数据结构：GPU/主机采样与事件负载。"""

from __future__ import annotations

from datetime import datetime, timezone
from typing import Literal

from pydantic import BaseModel, ConfigDict, Field


class TelemetrySample(BaseModel):
    model_config = ConfigDict(frozen=True)

    occurred_at: datetime = Field(default_factory=lambda: datetime.now(timezone.utc))
    scope: Literal["host", "gpu", "process", "service"]
    scope_id: str
    metrics: dict[str, float | int | None]
    capabilities: set[str] = Field(default_factory=set)
