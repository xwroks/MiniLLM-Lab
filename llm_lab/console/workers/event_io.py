"""worker 事件的 JSONL 读写。"""

from __future__ import annotations

import os
import threading
from dataclasses import dataclass
from pathlib import Path
from typing import Literal

from llm_lab.console.domain.events import ConsoleEvent


@dataclass(frozen=True)
class EventReadResult:
    events: list[ConsoleEvent]
    next_offset: int
    incomplete_tail: bool
    skipped: int = 0


class JsonlEventWriter:
    def __init__(self, path: str | Path, task_id: str, attempt: int):
        self.path = Path(path)
        self.task_id = task_id
        self.attempt = attempt
        self._sequence = 0
        self._lock = threading.Lock()

    def emit(
        self,
        event_type: str,
        level: Literal["info", "warning", "critical"],
        payload: dict,
    ) -> ConsoleEvent:
        with self._lock:
            self._sequence += 1
            event = ConsoleEvent.create(
                task_id=self.task_id,
                attempt=self.attempt,
                sequence=self._sequence,
                event_type=event_type,
                level=level,
                payload=payload,
            )
            self.path.parent.mkdir(parents=True, exist_ok=True)
            encoded = (event.model_dump_json(exclude_none=True) + "\n").encode("utf-8")
            with self.path.open("ab") as handle:
                handle.write(encoded)
                handle.flush()
                os.fsync(handle.fileno())
            return event


class JsonlEventReader:
    def __init__(self, path: str | Path):
        self.path = Path(path)

    def read_from(self, offset: int) -> EventReadResult:
        if offset < 0:
            raise ValueError("offset 不能为负数")
        if not self.path.exists():
            return EventReadResult([], offset, False)
        with self.path.open("rb") as handle:
            handle.seek(offset)
            data = handle.read()
        if not data:
            return EventReadResult([], offset, False)

        last_newline = data.rfind(b"\n")
        if last_newline < 0:
            return EventReadResult([], offset, True)

        complete = data[: last_newline + 1]
        events = []
        skipped = 0
        for line in complete.splitlines():
            if not line.strip():
                continue
            try:
                events.append(ConsoleEvent.model_validate_json(line))
            except (TypeError, ValueError):
                # 单行损坏不能让整条任务永久卡死：跳过并让调用方记录告警，
                # 后续完整事件仍然继续收集。
                skipped += 1
        return EventReadResult(
            events=events,
            next_offset=offset + len(complete),
            incomplete_tail=last_newline != len(data) - 1,
            skipped=skipped,
        )
