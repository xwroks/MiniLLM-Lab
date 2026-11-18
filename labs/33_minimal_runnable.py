"""
Lab 33: 最小可运行

实验目标：
- 用「命令入口 + 配置对象 + 执行循环」跑通一条命令
- 用退出码表达结论：0 成功 / 1 业务失败 / 2 参数错误
- 看到"假训练"能验证骨架，却验证不了梯度

用法：
    uv run python labs/33_minimal_runnable.py
"""

import argparse
import copy
import io
import sys
from contextlib import redirect_stderr

from _common import banner, check, configure_console_output, expect, key_points, next_step

DEFAULTS = {"device": "cpu", "train": {"lr": 5e-4, "steps": 6}}


def merge(defaults: dict, overrides: dict) -> dict:
    result = copy.deepcopy(defaults)
    for key, value in overrides.items():
        if value is None:
            continue
        if isinstance(value, dict) and isinstance(result.get(key), dict):
            result[key] = merge(result[key], value)
        else:
            result[key] = value
    return result


def validate(config: dict) -> list[str]:
    errors = []
    if config["device"] not in ("auto", "cuda", "cpu"):
        errors.append("device 只能是 auto/cuda/cpu")
    if config["train"]["lr"] <= 0:
        errors.append("train.lr 必须大于 0")
    if config["train"]["steps"] <= 0:
        errors.append("train.steps 必须大于 0")
    return errors


def fake_loss(step: int) -> float:
    return round(8.0 * (0.82**step), 4)


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="minilab", add_help=False)
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("check", add_help=False)
    train = sub.add_parser("train", add_help=False)
    train.add_argument("--steps", type=int, default=None)
    train.add_argument("--lr", type=float, default=None)
    train.add_argument("--device", default=None)
    return parser


def run(argv: list[str]) -> int:
    args = build_parser().parse_args(argv)
    overrides = {"device": args.device} if args.command == "train" else {}
    if args.command == "train":
        overrides["train"] = {"lr": args.lr, "steps": args.steps}
    config = merge(DEFAULTS, overrides)

    errors = validate(config)
    if errors:
        print("配置校验失败：")
        for error in errors:
            print(f"  ✗ {error}")
        return 1

    if args.command == "check":
        print(f"  配置有效：device={config['device']}")
        return 0

    losses = [fake_loss(step) for step in range(1, config["train"]["steps"] + 1)]
    print(f"  假训练 {len(losses)} 步：{losses[0]:.4f} → {losses[-1]:.4f}")
    return 0


def main():
    configure_console_output()
    banner("Lab 33: 最小可运行")
    print("先让一条命令从头跑到尾，里面每一步都可以是假的。")
    print()

    code_ok = run(["train", "--steps", "3"])
    print(f"[1] train --steps 3 → 退出码 {code_ok}")
    check(code_ok == 0, "正常训练返回 0")

    code_bad = run(["train", "--lr", "-1"])
    print(f"[2] train --lr -1 → 退出码 {code_bad}")
    check(code_bad == 1, "配置非法返回 1")

    rejected = False
    try:
        with redirect_stderr(io.StringIO()):
            run(["train", "--nope"])
    except SystemExit as error:
        rejected = error.code == 2
    check(rejected, "参数错误返回 2")

    code_check = run(["check"])
    check(code_check == 0, "check 子命令返回 0")

    losses = [fake_loss(step) for step in range(1, 7)]
    check(losses[-1] < losses[0], "假 loss 单调下降（骨架可验证）")

    expect(
        [
            "train 正常返回 0，check 返回 0",
            "配置非法返回 1",
            "参数错误返回 2",
            "假 loss 单调下降，但验证不了梯度",
        ]
    )
    key_points(
        [
            "最小件只有三个：命令入口、配置对象、执行循环",
            "入口只做解析与分发，不实现业务",
            "退出码即结论：脚本与 CI 只看这个",
            "假训练验证骨架，真实前向才能验证数值",
        ]
    )
    print()
    next_step("跑 labs/34_data_pipeline.py，给骨架接上真实数据")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：运行时三档的默认值与上限。

    与正文同口径：同一份配置合并与校验逻辑（merge / validate）。
    """
    from llm_lab.runtime.profiles import PROFILE_DEFAULTS, ResourceProfile

    tiers = []
    for profile in ResourceProfile:
        defaults = PROFILE_DEFAULTS[profile]
        tiers.append(
            {
                "name": profile.value,
                "sequence_length_limit": defaults.sequence_length_limit,
                "auto_tune_max_batch": defaults.auto_tune_max_batch,
                "target_effective_batch_size": defaults.target_effective_batch_size,
                "checkpoint_preference": defaults.checkpoint_preference,
            }
        )
    return {
        "id": chart_id or "design-runtime-tiers",
        "tiers": tiers,
        "defaults": DEFAULTS,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `validate` 里的 `lr` 检查删掉"""
EXPECT = """`train --lr -1` 不再返回 1，非法配置会被放行"""
