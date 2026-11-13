"""训练脚本层的公共入口。

`pipeline/train/{pretrain,sft,dpo}.py` 只负责“解析参数 + 调用统一训练核心”，
三份 argparse 样板曾经重复三遍，这里收敛成一处。

真正的训练实现在 ``llm_lab/training/runner.py`` 的 ``run_training_stage``；
本模块不包含任何训练逻辑，也不应被 ``llm_lab`` 反向导入。
"""

from __future__ import annotations

import argparse

from core.output import configure_console_output
from llm_lab.training.runner import run_training_stage


def run_entry(stage: str, label: str, argv: list[str] | None = None):
    """解析 ``--config`` / ``--resume`` 并跑完一个训练阶段。

    Args:
        stage: ``pretrain`` / ``sft`` / ``dpo``
        label: 打印用的阶段名（如 ``预训练``）
        argv: 参数列表，默认取 ``sys.argv[1:]``

    Returns:
        ``llm_lab.training.TrainingSummary``
    """
    configure_console_output()
    parser = argparse.ArgumentParser(description=f"MiniLLM-Lab {label}")
    parser.add_argument("--config")
    parser.add_argument("--resume", action=argparse.BooleanOptionalAction, default=True)
    args = parser.parse_args(argv)

    summary = run_training_stage(stage, config_path=args.config, resume=args.resume)
    print(f"{label}完成，参数更新步: {summary.state.update_step}")
    return summary
