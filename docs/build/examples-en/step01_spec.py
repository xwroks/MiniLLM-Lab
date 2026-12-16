"""
Step 1 example: encode the requirements card as checkable data.

Usage:
    uv run python docs/build/examples-en/step01_spec.py

It checks three things:
1. None of the four boxes (users / scenarios / non-goals / acceptance) is empty;
2. Every acceptance criterion contains a decidable component (a number or comparison operator);
3. Non-goals are not empty words (each entry has at least 4 characters).
"""

from __future__ import annotations

import re
import sys

SPEC = {
    "users": [
        "Developers with Python basics and a little PyTorch, but no experience building a training platform",
        "Students who want to run the tutorial end to end and need reproducible experiment records",
    ],
    "scenarios": [
        "A single machine with one consumer GPU (8GB class), or a CPU fallback when no GPU is available",
        "Finish one three-stage pretraining → SFT → DPO training run within a few hours",
        "Load a training artifact as an inference service with one command",
    ],
    "non_goals": [
        "Multi-machine distributed training (no parameter servers or cross-node communication)",
        "Multi-tenancy and permission systems (serve a single local user only)",
        "Cloud-native deployment and autoscaling (no Kubernetes orchestration)",
        "Automatic hyperparameter search (hyperparameters are set explicitly by a human)",
    ],
    "acceptance": [
        "One command prepares the data; a missing file gives a non-zero exit code",
        "Resume after an interruption; loss matches an uninterrupted run step by step (difference < 1e-6)",
        "On OOM, halve the micro batch while keeping the logical batch unchanged; retry at most 3 times",
        "After training, start the service with one command and return 200",
    ],
}

MEASURABLE = re.compile(r"\d|[<>≥≤=]|exit code|non-zero")


def check_required_sections(spec: dict) -> list[str]:
    errors = []
    for key, label in (
        ("users", "Users"),
        ("scenarios", "Scenarios"),
        ("non_goals", "Non-goals"),
        ("acceptance", "Acceptance criteria"),
    ):
        if not spec.get(key):
            errors.append(f"Missing required section: {label}")
    return errors


def check_acceptance(spec: dict) -> list[str]:
    errors = []
    for index, item in enumerate(spec["acceptance"], 1):
        if not MEASURABLE.search(item):
            errors.append(
                f"Acceptance criterion {index} is not decidable "
                f"(no number, comparison, or exit code): {item}"
            )
    return errors


def check_non_goals(spec: dict) -> list[str]:
    return [f"Non-goal is too vague: {item}" for item in spec["non_goals"] if len(item.strip()) < 4]


def main() -> int:
    print("=" * 62)
    print("  Step 1: Requirements card")
    print("=" * 62)
    print()

    for label, key in (
        ("Users", "users"),
        ("Scenarios", "scenarios"),
        ("Non-goals", "non_goals"),
        ("Acceptance criteria", "acceptance"),
    ):
        print(f"[{label}]")
        for item in SPEC[key]:
            print(f"  - {item}")
        print()

    errors = check_required_sections(SPEC) + check_acceptance(SPEC) + check_non_goals(SPEC)
    if errors:
        print("Requirements card failed validation:")
        for error in errors:
            print(f"  ✗ {error}")
        return 1

    print(
        "✅ Requirements card passed: all four boxes are present, and acceptance criteria are decidable"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
