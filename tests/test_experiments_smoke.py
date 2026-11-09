"""experiments/01–03 冒烟测试。

此前三个对比实验没有任何运行级测试——结果就是「文案与实测不一致」
（自检数字、参数量口径）一路漏到学生眼前。这里用 LLM_LAB_SMOKE=1
的快速档跑通端到端：只断言脚本正常退出且关键结构存在，不对冒烟档
的数字做断言（正式档数字在人肉实验时验证）。
"""

from __future__ import annotations

import os
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

# 这三个实验会真的在 GPU 上训练/计时，是全套测试里最吃显存的几个。
# 并行度由 scripts/pytest_workers.py 在有显卡时收紧（有 GPU 时 ≤ 8 个
# worker），否则多个训练同时抢显存会直接 "CUDA error: out of memory"。


def run_experiment(script: str) -> str:
    environment = dict(os.environ)
    environment["LLM_LAB_SMOKE"] = "1"
    environment["PYTHONIOENCODING"] = "utf-8"
    completed = subprocess.run(
        [sys.executable, script],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
        timeout=900,
    )
    if completed.returncode != 0:
        raise AssertionError(
            f"{script} 退出码 {completed.returncode}\nstdout tail:\n"
            + "\n".join(completed.stdout.splitlines()[-25:])
            + f"\nstderr tail:\n{completed.stderr[-2000:]}"
        )
    return completed.stdout


def test_experiment_01_attention_vs_control_runs_smoke():
    output = run_experiment("experiments/01_with_vs_without_attention.py")
    assert "结果汇总" in output
    assert "复制成功率" in output
    # 冒烟档也要明示数字不可信
    assert "冒烟模式" in output


def test_experiment_02_performance_toggles_runs_in_full_scale():
    # 02 本身就足够快（都是推理/单步计时），直接跑正式档
    environment = dict(os.environ)
    environment["PYTHONIOENCODING"] = "utf-8"
    completed = subprocess.run(
        [sys.executable, "experiments/02_performance_optimization.py"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
        timeout=900,
    )
    assert completed.returncode == 0, completed.stderr[-2000:]
    output = completed.stdout
    assert "KV Cache" in output
    assert "输出一致" in output  # 贪心解码下两路径逐 token 一致
    assert "实验结论" in output


def test_experiment_03_moe_distillation_runs_smoke():
    output = run_experiment("experiments/03_moe_distillation.py")
    assert "你应该看到" in output
    assert "冒烟模式" in output
    assert "蒸馏" in output
