"""实验脚本的可复现性守卫。

教学仓库里"你应该看到"列出的数字必须稳定：同一个脚本跑两次，
除了耗时（ms）之外的输出应当完全一致。这里做两层检查：

1. 用到随机数的 lab 必须显式固定种子；
2. 所有 lab 连续跑两次，数值输出必须一致（耗时行除外）。
"""

from __future__ import annotations

import os
import re
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
LABS = ROOT / "labs"

# 只比较数值输出；耗时、显存等机器相关行会被忽略
TIMING_LINE = re.compile(r"(耗时|ms\b|it/s|tokens/s|秒|内存|显存)")


def lab_files() -> list[Path]:
    return sorted(
        path for path in LABS.glob("*.py") if path.name not in {"__init__.py", "_common.py"}
    )


def run_lab(path: Path) -> str:
    env = dict(os.environ)
    env.update(
        {
            "PYTHONIOENCODING": "utf-8",
            "PYTHONUNBUFFERED": "1",
            "CUDA_VISIBLE_DEVICES": "-1",
        }
    )
    completed = subprocess.run(
        [sys.executable, str(path)],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=env,
        timeout=120,
    )
    assert completed.returncode == 0, (
        f"{path.name} 运行失败:\n{completed.stdout}\n{completed.stderr}"
    )
    return completed.stdout


def value_lines(output: str) -> list[str]:
    return [
        line.rstrip()
        for line in output.splitlines()
        if line.strip() and not TIMING_LINE.search(line)
    ]


@pytest.mark.parametrize("path", lab_files(), ids=lambda path: path.name)
def test_lab_fixes_random_seed_when_it_uses_randomness(path: Path):
    text = path.read_text(encoding="utf-8")
    uses_randomness = any(
        token in text
        for token in (
            "torch.randn",
            "torch.rand(",
            "torch.randperm",
            "torch.randint",
            "torch.nn.Linear",
            "nn.Linear",
            "torch.nn.Embedding",
            "nn.Embedding",
        )
    )
    if not uses_randomness:
        pytest.skip("该 lab 不使用随机数")
    assert "manual_seed" in text, f"{path.name} 使用随机数但未固定种子，读者每次看到的数字都不同"


@pytest.mark.parametrize("path", lab_files(), ids=lambda path: path.name)
def test_lab_output_is_reproducible(path: Path):
    first = value_lines(run_lab(path))
    second = value_lines(run_lab(path))
    assert first == second, (
        f"{path.name} 两次运行输出不一致（耗时行已忽略）；请固定随机种子或去除不稳定来源"
    )
