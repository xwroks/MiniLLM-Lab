"""唯一、原子、可复现的运行产物目录。"""

from __future__ import annotations

import json
import os
import platform
import subprocess
import time
import uuid
from dataclasses import asdict, is_dataclass
from datetime import datetime, timezone
from pathlib import Path

import torch
import transformers


class RunArtifacts:
    """一次训练运行的产物目录：指标、样本、摘要与配置快照。"""

    def __init__(self, path: Path, run_id: str, stage: str):
        self.path, self.run_id, self.stage = path, run_id, stage
        self.started_at = time.time()

    @classmethod
    def create(cls, output_root: str | Path, stage: str) -> RunArtifacts:
        root = Path(output_root)
        root.mkdir(parents=True, exist_ok=True)
        while True:
            stamp = datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%S%fZ")
            run_id = f"{stage}-{stamp}-{uuid.uuid4().hex[:8]}"
            path = root / run_id
            try:
                path.mkdir()
                break
            except FileExistsError:
                continue
        (path / "checkpoints").mkdir()
        instance = cls(path, run_id, stage)
        instance.write_json("environment.json", instance._environment())
        instance.finish("running")
        return instance

    def write_json(self, name: str, value) -> Path:
        target = self.path / name
        target.parent.mkdir(parents=True, exist_ok=True)
        temporary = target.with_name(f".{target.name}.{uuid.uuid4().hex}.tmp")
        if is_dataclass(value):
            value = asdict(value)
        temporary.write_text(
            json.dumps(value, ensure_ascii=False, indent=2, default=str), encoding="utf-8"
        )
        os.replace(temporary, target)
        return target

    def finish(self, status: str, error: BaseException | None = None, **details) -> None:
        # metrics 是「最终指标」：summary.json 里保留一份（兼容既有读取方），
        # 同时单独落到 metrics.json，避免出现「一个为空、一个有值」的语义冲突。
        metrics = details.get("metrics")
        summary = {
            "run_id": self.run_id,
            "stage": self.stage,
            "status": status,
            "started_at": self.started_at,
            "updated_at": time.time(),
            "duration_seconds": max(0.0, time.time() - self.started_at),
            **details,
        }
        if error is not None:
            summary.update(error_type=type(error).__name__, error=str(error))
        self.write_json("summary.json", summary)
        if metrics is not None:
            self.write_json("metrics.json", metrics)

    def __enter__(self):
        self.finish("running")
        return self

    def __exit__(self, exc_type, exc, traceback):
        if exc_type is None:
            self.finish("completed")
        elif issubclass(exc_type, KeyboardInterrupt):
            self.finish("interrupted", exc)
        else:
            self.finish("failed", exc)
        return False

    def _environment(self) -> dict:
        project_root = Path(__file__).resolve().parents[2]
        git = {"available": False, "commit": None, "dirty": None}
        try:
            commit = subprocess.run(
                ["git", "-C", str(project_root), "rev-parse", "HEAD"],
                capture_output=True,
                text=True,
                timeout=3,
                check=True,
            ).stdout.strip()
            dirty = bool(
                subprocess.run(
                    ["git", "-C", str(project_root), "status", "--porcelain"],
                    capture_output=True,
                    text=True,
                    timeout=3,
                    check=True,
                ).stdout.strip()
            )
            git = {"available": True, "commit": commit, "dirty": dirty}
        except (OSError, subprocess.SubprocessError):
            pass
        gpu = None
        if torch.cuda.is_available():
            gpu = torch.cuda.get_device_name(0)
        return {
            "python": platform.python_version(),
            "platform": platform.platform(),
            "torch": torch.__version__,
            "transformers": transformers.__version__,
            "cuda": torch.version.cuda,
            "gpu": gpu,
            "git": git,
        }
