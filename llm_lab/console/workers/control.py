"""控制平面与 worker 之间的原子控制文件。"""

from __future__ import annotations

import json
import os
import time
import uuid
from dataclasses import dataclass
from pathlib import Path


@dataclass(frozen=True)
class ControlRequest:
    action: str
    revision: int


class ControlFile:
    def __init__(self, path: str | Path):
        self.path = Path(path)

    def request(self, action: str, revision: int) -> ControlRequest:
        if revision < 1:
            raise ValueError("revision 必须大于 0")
        current = ControlReader(self.path).read_if_new(0)
        if current is not None and revision <= current.revision:
            raise ValueError("revision 必须严格递增")
        request = ControlRequest(action=action, revision=revision)
        _write_atomic_json(
            self.path,
            {"action": request.action, "revision": request.revision},
        )
        return request


class ControlReader:
    def __init__(self, path: str | Path):
        self.path = Path(path)

    def read_if_new(self, last_revision: int) -> ControlRequest | None:
        if not self.path.exists():
            return None
        payload = json.loads(self.path.read_text(encoding="utf-8"))
        request = ControlRequest(
            action=str(payload["action"]),
            revision=int(payload["revision"]),
        )
        return request if request.revision > last_revision else None


def _write_atomic_json(path: Path, payload: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_name(f".{path.name}.{uuid.uuid4().hex}.tmp")
    temporary.write_text(
        json.dumps(payload, ensure_ascii=False, separators=(",", ":")),
        encoding="utf-8",
        newline="\n",
    )
    # Windows：worker 正在读取目标文件时 os.replace 可能短暂 PermissionError。
    for attempt in range(60):
        try:
            os.replace(temporary, path)
            return
        except PermissionError:
            if attempt == 59:
                raise
            time.sleep(0.05)
