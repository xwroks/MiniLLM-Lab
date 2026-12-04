"""lab 输出里的“下一步”必须跟随教程章节，而不是旧的 lab 编号链。"""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def _run(script: str) -> str:
    completed = subprocess.run(
        [sys.executable, str(ROOT / "labs" / script)],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        timeout=120,
    )
    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert "👉 下一步" in completed.stdout
    return completed.stdout


def test_tokenizer_prints_both_tutorial_contexts():
    output = _run("15_tokenizer.py")
    assert "第12章" in output and "第13章" in output
    assert "第19章" in output and "第20章" in output


def test_sparse_attention_after_inference_does_not_loop_back_to_softmax():
    output = _run("21_sparse_attention.py")
    assert "第27章" in output
    assert "labs/18_softmax.py" not in output


def test_data_pipeline_prints_both_tutorial_contexts():
    output = _run("34_data_pipeline.py")
    assert "第22章" in output
    assert "第43章" in output


def test_release_lab_ends_at_mainline_without_jumping_into_basics():
    output = _run("40_release.py")
    assert "基础卷可按需回看" in output
    assert "labs/01_vector.py" not in output
