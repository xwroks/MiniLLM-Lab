"""V2 选修 toy 实验：CPU、合成数据、可运行且可观察。"""

from __future__ import annotations

import os
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = (
    "experiments/electives/06_distributed_toy.py",
    "experiments/electives/07_multimodal_toy.py",
    "experiments/electives/08_reasoning_toy.py",
)


def run(script: str) -> str:
    env = dict(os.environ)
    env["PYTHONIOENCODING"] = "utf-8"
    completed = subprocess.run(
        [sys.executable, script],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=env,
        timeout=300,
    )
    assert completed.returncode == 0, completed.stderr[-2000:]
    return completed.stdout


def test_distributed_toy_equivalence():
    out = run(SCRIPTS[0])
    assert "梯度平均与全 batch 等价: True" in out
    assert "world_size=2" in out
    assert "CPU simulation" in out


def test_multimodal_toy_alignment():
    out = run(SCRIPTS[1])
    assert "训练前检索准确率" in out and "训练后检索准确率" in out
    assert "合成图像特征" in out
    assert "CPU simulation" in out


def test_reasoning_toy_test_time_compute():
    out = run(SCRIPTS[2])
    assert "best-of-k" in out
    assert "majority" in out
    assert "simulation" in out
