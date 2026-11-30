from __future__ import annotations

import os
import re
import subprocess
import sys
from pathlib import Path

import pytest
from lab_runner import run_lab

ROOT = Path(__file__).resolve().parents[1]

CASES = [
    ("labs/23_evaluation.py", ["precision", "recall", "类别不均衡"]),
    ("labs/24_lora.py", ["LoRA 参数量", "loss:"]),
    ("labs/25_rag.py", ["doc-2", "score=", "RAG"]),
    ("labs/26_tool_agent.py", ["action: calculate", "final:"]),
    ("labs/27_guardrails.py", ["block", "rewrite", "allow"]),
    ("labs/28_quantization.py", ["per-channel", "max_error"]),
    ("labs/29_long_context.py", ["window64", "distance="]),
    ("labs/30_capstone.py", ["简单命中率", "3/3"]),
]


LONG_FLOAT_TAIL = re.compile(r"\d+\.\d{8,}")


@pytest.mark.parametrize(
    "script",
    [
        "labs/02_matrix.py",
        "labs/08_backprop.py",
        "labs/14_transformer.py",
    ],
)
def test_lab_output_does_not_expose_raw_float32_tails(script):
    """打印层必须收敛 float32 长尾；计算仍用原始精度。"""
    output = run_lab(ROOT / script)[0]
    match = LONG_FLOAT_TAIL.search(output)
    assert match is None, f"{script} 仍打印 float32 长尾: {match.group(0) if match else ''}"


@pytest.mark.parametrize("script,expected", CASES)
def test_practical_lab_has_expected_output(script, expected):
    environment = dict(os.environ)
    environment.update({"PYTHONIOENCODING": "utf-8", "PYTHONUNBUFFERED": "1"})
    completed = subprocess.run(
        [sys.executable, str(ROOT / script)],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
        # 与 tests/lab_runner.py 的 120 秒一致：并行执行时导入 PyTorch
        # 与模型初始化会明显变慢，超时太紧会变成随机失败。
        timeout=120,
    )
    assert completed.returncode == 0, completed.stdout + completed.stderr
    for token in expected:
        assert token in completed.stdout, f"{script} 缺少输出: {token}"


def test_display_values_keeps_fixed_decimal_places():
    """显示层必须固定小数位，不能用 round 后的 list repr 丢掉尾零。"""
    sys.path.insert(0, str(ROOT / "labs"))
    from _common import display_values

    assert display_values([0.2, 0.3, 1.0, 0.0], 4) == "[0.2000, 0.3000, 1.0000, 0.0000]"
