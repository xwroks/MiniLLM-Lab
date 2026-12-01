"""控制平面与 worker 之间的原子控制文件。"""

from __future__ import annotations

import json
import os
import threading
import time
import uuid
from dataclasses import dataclass
from pathlib import Path

# 读-检查-写必须串行：API 会把 request 放进线程池，两个并发动作
# 同时读到旧 revision 时，后写入的较小 revision 会覆盖新动作。
_CONTROL_LOCK = threading.Lock()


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
        with _CONTROL_LOCK:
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
        # Windows：writer 的 os.replace 与本次读取重叠时会短暂 PermissionError。
        # 读不到就当作本轮没有新请求，下一轮轮询继续读，不能让训练被判失败。
        payload = None
        for attempt in range(60):
            try:
                payload = json.loads(self.path.read_text(encoding="utf-8"))
                break
            except FileNotFoundError:
                return None
            except PermissionError:
                if attempt == 59:
                    return None
                time.sleep(0.02)
        if payload is None:
            return None
        request = ControlRequest(
            action=str(payload["action"]),
            revision=int(payload["revision"]),
        )
        return request if request.revision > last_revision else None


def _write_atomic_json(path: Path, payload: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_name(f".{path.name}.{uuid.uuid4().hex}.tmp")
    # Windows：worker 正在读取目标文件时 os.replace 可能短暂 PermissionError。
    try:
        temporary.write_text(
            json.dumps(payload, ensure_ascii=False, separators=(",", ":")),
            encoding="utf-8",
            newline="\n",
        )
        for attempt in range(60):
            try:
                os.replace(temporary, path)
                return
            except PermissionError:
                if attempt == 59:
                    raise
                time.sleep(0.05)
    finally:
        # 成功时 os.replace 已经移走临时文件；失败时不能留下 .tmp 垃圾。
        try:
            temporary.unlink(missing_ok=True)
        except OSError:
            pass
