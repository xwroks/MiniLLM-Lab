"""运行 lab 的共享缓存。

`tests/test_lab_reproducibility.py`（每个 lab 跑两次比对输出）与
`tests/test_lab_numeric_contracts.py`（每个 lab 跑一次核对数值）原本各跑一遍，
30 个 lab 合计要跑 90 次，占了整个测试套件的大头。

这里把「跑 lab」收敛成一个带缓存的函数：同一次 pytest 会话里，
每个 lab 的第 1 次输出只算一次，需要比对时再补跑第 2 次。
两个测试文件共享同一份结果：

- 只跑数值契约：30 次；
- 只跑可复现性：60 次；
- 两个都跑：60 次（而不是 90 次）。
"""

from __future__ import annotations

import os
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
LABS = ROOT / "labs"

_CACHE: dict[str, list[str]] = {}


def _run_once(path: Path, env: dict[str, str]):
    return subprocess.run(
        [sys.executable, str(path)],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=env,
        timeout=120,
    )


def _execute(path: Path) -> str:
    env = dict(os.environ)
    env.update(
        {
            "PYTHONIOENCODING": "utf-8",
            "PYTHONUNBUFFERED": "1",
            "CUDA_VISIBLE_DEVICES": "-1",
        }
    )
    completed = _run_once(path, env)
    if completed.returncode != 0 and not completed.stdout and not completed.stderr:
        # Windows 上极偶发：python.exe 在加载 torch DLL 时被系统静默中断，
        # 返回非零码却没有任何输出（不是脚本逻辑失败）。这种情况重试一次。
        completed = _run_once(path, env)
    assert completed.returncode == 0, (
        f"{path.name} 运行失败（returncode={completed.returncode}）:\n"
        f"{completed.stdout}\n{completed.stderr}"
    )
    return completed.stdout


def run_lab(path: Path, runs: int = 1) -> list[str]:
    """返回该 lab 前 `runs` 次运行的 stdout；结果按会话缓存。"""
    if runs not in (1, 2):
        raise ValueError(f"runs 只支持 1 或 2，实际为 {runs}")
    outputs = _CACHE.setdefault(path.name, [])
    while len(outputs) < runs:
        outputs.append(_execute(path))
    return outputs[:runs]


def clear_cache() -> None:
    """仅供测试自身验证缓存行为时使用。"""
    _CACHE.clear()
