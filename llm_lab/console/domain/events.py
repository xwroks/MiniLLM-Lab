"""控制台事件协议。"""

from __future__ import annotations

from datetime import datetime, timezone
from typing import Any, Literal

from pydantic import BaseModel, ConfigDict, Field


class ConsoleEvent(BaseModel):
    model_config = ConfigDict(extra="forbid", frozen=True)

    version: Literal[1] = 1
    task_id: str
    attempt: int = Field(ge=1)
    sequence: int = Field(ge=1)
    occurred_at: datetime
    event_type: str = Field(min_length=1)
    level: Literal["info", "warning", "critical"]
    payload: dict[str, Any] = Field(default_factory=dict)

    @classmethod
    def create(
        cls,
        *,
        task_id: str,
        attempt: int,
        sequence: int,
        event_type: str,
        level: Literal["info", "warning", "critical"],
        payload: dict[str, Any],
    ) -> "ConsoleEvent":
        return cls(
            task_id=task_id,
            attempt=attempt,
            sequence=sequence,
            occurred_at=datetime.now(timezone.utc),
            event_type=event_type,
            level=level,
            payload=payload,
        )

