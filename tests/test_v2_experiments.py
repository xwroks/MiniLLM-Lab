"""V2 新增实验的冒烟测试：只验证可运行与关键口径。"""

from __future__ import annotations

import os
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def run(script: str) -> str:
    environment = dict(os.environ)
    environment["PYTHONIOENCODING"] = "utf-8"
    completed = subprocess.run(
        [sys.executable, script],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
        timeout=300,
    )
    assert completed.returncode == 0, completed.stderr[-2000:]
    return completed.stdout


def test_scaling_laws_experiment():
    out = run("experiments/04_scaling_laws.py")
    assert "tokens/param" in out
    assert "算力翻倍" in out


def test_data_quality_experiment():
    out = run("experiments/05_data_quality.py")
    assert "去重率" in out
    assert "手机号命中" in out
    assert "benchmark" in out
