"""
第 3 步示例：最小可运行系统（命令 + 配置 + 假训练）。

运行：
    uv run python docs/build/examples/step03_cli.py check
    uv run python docs/build/examples/step03_cli.py train --steps 5
    uv run python docs/build/examples/step03_cli.py train --lr -1   # 退出码 1

退出码约定：0 成功 / 1 业务失败（配置非法）/ 2 参数错误（argparse）。
"""

from __future__ import annotations

import argparse
import copy
import sys

DEFAULTS = {
    "device": "cpu",
    "train": {"lr": 5e-4, "steps": 10},
}


def merge(defaults: dict, overrides: dict) -> dict:
    """深合并：只覆盖用户写了的键。"""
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
    """一次报全所有字段错误。"""
    errors = []
    if config["device"] not in ("auto", "cuda", "cpu"):
        errors.append("device 只能是 auto/cuda/cpu")
    if config["train"]["lr"] <= 0:
        errors.append("train.lr 必须大于 0")
    if config["train"]["steps"] <= 0:
        errors.append("train.steps 必须大于 0")
    return errors


def fake_loss(step: int) -> float:
    """一条单调下降的假 loss 曲线。"""
    return round(8.0 * (0.82**step), 4)


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="minilab", description="最小可运行系统")
    sub = parser.add_subparsers(dest="command", required=True)

    sub.add_parser("check", help="只校验配置")

    train = sub.add_parser("train", help="跑假训练循环")
    train.add_argument("--steps", type=int, default=None)
    train.add_argument("--lr", type=float, default=None)
    train.add_argument("--device", default=None)
    return parser


def resolve_config(args) -> dict:
    overrides = {"device": args.device} if args.command == "train" else {}
    if args.command == "train":
        overrides["train"] = {"lr": args.lr, "steps": args.steps}
    return merge(DEFAULTS, overrides)


def main(argv: list[str] | None = None) -> int:
    if argv is None and len(sys.argv) == 1:
        # 直接运行脚本时给一个最小演示，方便读者先看到输出再改参数
        argv = ["train", "--steps", "3"]
    args = build_parser().parse_args(argv)
    config = resolve_config(args)

    errors = validate(config)
    if errors:
        print("配置校验失败：")
        for error in errors:
            print(f"  ✗ {error}")
        return 1

    print("=" * 56)
    print("  配置")
    print("=" * 56)
    print(f"  device = {config['device']}")
    print(f"  lr     = {config['train']['lr']}")
    print(f"  steps  = {config['train']['steps']}")
    print()

    if args.command == "check":
        print("✅ 配置校验通过（未训练）")
        return 0

    print("=" * 56)
    print("  假训练（loss 是常量函数，不含模型）")
    print("=" * 56)
    losses = []
    for step in range(1, config["train"]["steps"] + 1):
        loss = fake_loss(step)
        losses.append(loss)
        print(f"  step {step:>2}/{config['train']['steps']}: loss = {loss:.4f}")
    print()
    print(f"  loss: {losses[0]:.4f} → {losses[-1]:.4f}")
    assert losses[-1] < losses[0], "假 loss 应当单调下降"
    print("✅ 训练循环跑通（骨架可用，下一步替换成真实前向）")
    return 0


if __name__ == "__main__":
    sys.exit(main())
