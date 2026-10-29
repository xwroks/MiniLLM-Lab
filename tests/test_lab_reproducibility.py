"""实验脚本的可复现性守卫。

教学仓库里"你应该看到"列出的数字必须稳定：同一个脚本跑两次，
除了耗时（ms）之外的输出应当完全一致。这里做两层检查：

1. 用到随机数的 lab 必须显式固定种子；
2. 所有 lab 连续跑两次，数值输出必须一致（耗时行除外）。

lab 的输出由 `tests/lab_runner.py` 缓存，与数值契约测试共用同一份结果，
避免同一个 lab 在一次会话里被反复执行。
"""

from __future__ import annotations

import re
from pathlib import Path

import pytest
from lab_runner import LABS, run_lab

# 只比较数值输出；耗时、显存等机器相关行会被忽略
TIMING_LINE = re.compile(r"(耗时|ms\b|it/s|tokens/s|秒|内存|显存)")


def lab_files() -> list[Path]:
    return sorted(
        path for path in LABS.glob("*.py") if path.name not in {"__init__.py", "_common.py"}
    )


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
            "random.Random",
            "random.shuffle",
        )
    )
    if not uses_randomness:
        pytest.skip("该 lab 不使用随机数")
    fixed_seed = "manual_seed" in text or "random.Random(" in text
    assert fixed_seed, f"{path.name} 使用随机数但未固定种子，读者每次看到的数字都不同"


@pytest.mark.parametrize("path", lab_files(), ids=lambda path: path.name)
def test_lab_output_is_reproducible(path: Path):
    first, second = (value_lines(output) for output in run_lab(path, runs=2))
    assert first == second, (
        f"{path.name} 两次运行输出不一致（耗时行已忽略）；请固定随机种子或去除不稳定来源"
    )
