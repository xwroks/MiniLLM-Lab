"""版本化、原子、可精确恢复的 checkpoint。"""

from __future__ import annotations

import json
import random
import time
from dataclasses import asdict, dataclass
from pathlib import Path
from typing import Callable

import numpy as np
import torch

from .state import TrainerState


def _replace_with_retry(source: Path, target: Path) -> None:
    """兼容 Windows：目标被短暂读取时等待文件句柄释放。"""
    for attempt in range(60):
        try:
            source.replace(target)
            return
        except PermissionError:
            if attempt == 59:
                raise
            time.sleep(0.05)


@dataclass(frozen=True)
class CheckpointCompatibility:
    config_fingerprint: str
    tokenizer_fingerprint: str
    data_fingerprint: str
    stage: str


@dataclass
class LoadedCheckpoint:
    state: TrainerState
    path: Path


def capture_rng_state() -> dict:
    numpy_state = np.random.get_state()
    state = {
        "python": random.getstate(),
        "numpy": {
            "algorithm": numpy_state[0],
            "keys": torch.from_numpy(numpy_state[1].copy()),
            "position": numpy_state[2],
            "has_gauss": numpy_state[3],
            "cached_gaussian": numpy_state[4],
        },
        "torch": torch.get_rng_state(),
        "cuda": None,
    }
    if torch.cuda.is_available():
        state["cuda"] = torch.cuda.get_rng_state_all()
    return state


def restore_rng_state(state: dict) -> None:
    random.setstate(state["python"])
    numpy_state = state["numpy"]
    np.random.set_state((
        numpy_state["algorithm"], numpy_state["keys"].cpu().numpy(),
        numpy_state["position"], numpy_state["has_gauss"],
        numpy_state["cached_gaussian"],
    ))
    torch.set_rng_state(state["torch"])
    if state.get("cuda") is not None and torch.cuda.is_available():
        torch.cuda.set_rng_state_all(state["cuda"])


class CheckpointManager:
    FORMAT_VERSION = 1

    def __init__(self, directory: str | Path, save_fn: Callable = torch.save):
        self.directory = Path(directory)
        self.directory.mkdir(parents=True, exist_ok=True)
        self.save_fn = save_fn

    def save(
        self,
        name: str,
        model,
        optimizer,
        scheduler,
        scaler,
        state: TrainerState,
        compatibility: CheckpointCompatibility,
    ) -> Path:
        target = self.directory / f"{name}.pth"
        temporary = self.directory / f".{name}.pth.tmp"
        payload = {
            "format_version": self.FORMAT_VERSION,
            "model": model.state_dict(),
            "optimizer": optimizer.state_dict() if optimizer is not None else None,
            "scheduler": scheduler.state_dict() if scheduler is not None else None,
            "scaler": scaler.state_dict() if scaler is not None else None,
            "trainer_state": asdict(state),
            "rng_state": capture_rng_state(),
            "compatibility": asdict(compatibility),
        }
        try:
            self.save_fn(payload, temporary)
            verified = torch.load(temporary, map_location="cpu", weights_only=True)
            if verified.get("format_version") != self.FORMAT_VERSION:
                raise ValueError("checkpoint 写入校验失败")
            _replace_with_retry(temporary, target)
            self._write_index(name, target, state)
            return target
        except Exception:
            temporary.unlink(missing_ok=True)
            raise

    def load(
        self,
        path: str | Path,
        model,
        optimizer,
        scheduler,
        scaler,
        expected: CheckpointCompatibility,
    ) -> LoadedCheckpoint:
        checkpoint_path = Path(path)
        try:
            payload = torch.load(checkpoint_path, map_location="cpu", weights_only=True)
        except Exception as exc:
            raise ValueError(f"checkpoint 损坏或无法读取: {checkpoint_path}: {exc}") from exc
        if payload.get("format_version") != self.FORMAT_VERSION:
            raise ValueError(
                f"checkpoint format_version 不兼容: {payload.get('format_version')}"
            )
        actual = payload.get("compatibility", {})
        expected_mapping = asdict(expected)
        differences = [
            f"{key}: {actual.get(key)!r} != {value!r}"
            for key, value in expected_mapping.items()
            if actual.get(key) != value
        ]
        if differences:
            raise ValueError("checkpoint 不兼容:\n- " + "\n- ".join(differences))

        model.load_state_dict(payload["model"])
        if optimizer is not None and payload.get("optimizer") is not None:
            optimizer.load_state_dict(payload["optimizer"])
        if scheduler is not None and payload.get("scheduler") is not None:
            scheduler.load_state_dict(payload["scheduler"])
        if scaler is not None and payload.get("scaler") is not None:
            scaler.load_state_dict(payload["scaler"])
        state = TrainerState(**payload["trainer_state"])
        restore_rng_state(payload["rng_state"])
        return LoadedCheckpoint(state=state, path=checkpoint_path)

    def latest_path(self) -> Path:
        index_path = self.directory / "index.json"
        if not index_path.exists():
            raise FileNotFoundError(f"没有 checkpoint 索引: {index_path}")
        data = json.loads(index_path.read_text(encoding="utf-8"))
        path = self.directory / data["latest"]
        if not path.exists():
            raise FileNotFoundError(f"索引指向的 checkpoint 不存在: {path}")
        return path

    def _write_index(self, name: str, target: Path, state: TrainerState) -> None:
        index_path = self.directory / "index.json"
        temporary = self.directory / ".index.json.tmp"
        temporary.write_text(
            json.dumps(
                {
                    "format_version": self.FORMAT_VERSION,
                    "latest": target.name,
                    "name": name,
                    "update_step": state.update_step,
                },
                ensure_ascii=False,
                indent=2,
            ),
            encoding="utf-8",
        )
        _replace_with_retry(temporary, index_path)
