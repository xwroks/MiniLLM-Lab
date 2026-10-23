"""预训练兼容入口；实现位于统一训练核心。"""

from __future__ import annotations

import argparse

from core.output import configure_console_output
from llm_lab.training.runner import run_training_stage


def main(argv=None):
    configure_console_output()
    parser = argparse.ArgumentParser(description="LLM-Lab 预训练")
    parser.add_argument("--config")
    parser.add_argument("--resume", action=argparse.BooleanOptionalAction, default=True)
    args = parser.parse_args(argv)
    summary = run_training_stage("pretrain", config_path=args.config, resume=args.resume)
    print(f"预训练完成，参数更新步: {summary.state.update_step}")
    return summary


if __name__ == "__main__":
    main()
