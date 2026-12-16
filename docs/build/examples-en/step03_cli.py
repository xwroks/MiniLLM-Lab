"""
Step 3 example: a minimal runnable system (command + config + fake training).

Usage:
    uv run python docs/build/examples-en/step03_cli.py check
    uv run python docs/build/examples-en/step03_cli.py train --steps 5
    uv run python docs/build/examples-en/step03_cli.py train --lr -1   # exit code 1

Exit-code convention: 0 success / 1 business failure (invalid config) / 2 argument error (argparse).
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
    """Deep merge: override only the keys the user set."""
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
    """Report all field errors at once."""
    errors = []
    if config["device"] not in ("auto", "cuda", "cpu"):
        errors.append("device must be auto/cuda/cpu")
    if config["train"]["lr"] <= 0:
        errors.append("train.lr must be greater than 0")
    if config["train"]["steps"] <= 0:
        errors.append("train.steps must be greater than 0")
    return errors


def fake_loss(step: int) -> float:
    """A monotonically decreasing fake loss curve."""
    return round(8.0 * (0.82**step), 4)


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="minilab", description="Minimal runnable system")
    sub = parser.add_subparsers(dest="command", required=True)

    sub.add_parser("check", help="Validate the config only")

    train = sub.add_parser("train", help="Run the fake training loop")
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
        # Run directly: give a minimal demo so readers see output before changing arguments
        argv = ["train", "--steps", "3"]
    args = build_parser().parse_args(argv)
    config = resolve_config(args)

    errors = validate(config)
    if errors:
        print("Configuration validation failed:")
        for error in errors:
            print(f"  ✗ {error}")
        return 1

    print("=" * 56)
    print("  Configuration")
    print("=" * 56)
    print(f"  device = {config['device']}")
    print(f"  lr     = {config['train']['lr']}")
    print(f"  steps  = {config['train']['steps']}")
    print()

    if args.command == "check":
        print("✅ Configuration is valid (no training run)")
        return 0

    print("=" * 56)
    print("  Fake training (loss is a constant function; no model)")
    print("=" * 56)
    losses = []
    for step in range(1, config["train"]["steps"] + 1):
        loss = fake_loss(step)
        losses.append(loss)
        print(f"  step {step:>2}/{config['train']['steps']}: loss = {loss:.4f}")
    print()
    print(f"  loss: {losses[0]:.4f} → {losses[-1]:.4f}")
    assert losses[-1] < losses[0], "The fake loss should decrease monotonically"
    print("✅ Training loop runs (the skeleton works; replace it with a real forward pass next)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
