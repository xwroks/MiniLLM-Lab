"""
Step 10 example: three layers of tests → gate → release.

Usage:
    uv run python docs/build/examples-en/step10_release.py

This closes out the course: use the artifacts from the first three steps to decide whether "this can ship."
"""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
CURRENT = "1.24.3"
EXPECTED_NEXT = "1.24.4"


def bump_patch(version: str) -> str:
    major, minor, patch = (int(part) for part in version.split("."))
    return f"{major}.{minor}.{patch + 1}"


def changelog_entry(version: str, note: str) -> str:
    return f"## [{version}] - {note}"


def merge(defaults: dict, overrides: dict) -> dict:
    """Same deep-merge semantics as step 3, used here for unit tests."""
    import copy

    result = copy.deepcopy(defaults)
    for key, value in overrides.items():
        if isinstance(value, dict) and isinstance(result.get(key), dict):
            result[key] = merge(result[key], value)
        else:
            result[key] = value
    return result


# ---------------- Three layers of tests ----------------
def unit_deep_merge() -> None:
    merged = merge({"train": {"lr": 1.0, "steps": 10}}, {"train": {"lr": 2.0}})
    assert merged["train"]["lr"] == 2.0
    assert merged["train"]["steps"] == 10, "Keys that are not overridden must be preserved"


def contract_cli_exit_codes() -> None:
    """Contract: CLI success / config error / argument error map to 0/1/2."""
    script = HERE / "step03_cli.py"
    cases = [
        (["check"], 0),
        (["train", "--lr", "-1"], 1),
    ]
    for argv, expected in cases:
        completed = subprocess.run(
            [sys.executable, str(script), *argv],
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=120,
        )
        assert completed.returncode == expected, (
            f"{argv} expected exit code {expected}, got {completed.returncode}"
        )


def e2e_training_runs() -> None:
    """End-to-end: really start a subprocess to train, and check the output has loss lines."""
    script = HERE / "step03_cli.py"
    completed = subprocess.run(
        [sys.executable, str(script), "train", "--steps", "3"],
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        timeout=120,
    )
    assert completed.returncode == 0
    assert "loss" in completed.stdout
    assert completed.stdout.count("step ") >= 3


TESTS = [
    ("Unit: deep merge", unit_deep_merge),
    ("Contract: CLI exit codes", contract_cli_exit_codes),
    ("End-to-end: subprocess training", e2e_training_runs),
]


def run_gate(tests) -> tuple[int, list[tuple[str, bool, str]]]:
    results = []
    for name, test in tests:
        try:
            test()
            results.append((name, True, ""))
        except AssertionError as error:
            results.append((name, False, str(error) or "assertion failed"))
    return (0 if all(passed for _, passed, _ in results) else 1), results


def main() -> int:
    print("=" * 62)
    print("  Step 10: Testing, gates, and release")
    print("=" * 62)
    print()

    # [1] Gate
    exit_code, results = run_gate(TESTS)
    for name, passed, message in results:
        print(f"  {'PASS' if passed else 'FAIL'}  {name}" + (f" -- {message}" if message else ""))
    print(f"[1] Gate exit code: {exit_code}")
    assert exit_code == 0

    # [2] Counterexample: a test that conflicts with the contract
    def outdated_contract() -> None:
        """Old contract: argument errors also return 1 (the actual contract is 2)."""
        script = HERE / "step03_cli.py"
        completed = subprocess.run(
            [sys.executable, str(script), "train", "--unknown-flag"],
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=120,
        )
        assert completed.returncode == 1, "The old contract expects argument errors to return 1"

    broken_exit, broken = run_gate(
        [*TESTS, ("Old contract: argument errors return 1", outdated_contract)]
    )
    print(f"[2] Exit code after adding the old-contract test: {broken_exit}")
    assert broken_exit == 1, "A test that conflicts with the contract should be blocked by the gate"

    # [3] Release
    next_version = bump_patch(CURRENT)
    entry = changelog_entry(next_version, "Data pipeline and resumability")
    tag = f"v{next_version}"
    print(f"[3] Release: {CURRENT} → {next_version}")
    print(f"    Entry: {entry}")
    print(f"    Tag: {tag}")
    assert next_version == EXPECTED_NEXT
    assert tag == f"v{EXPECTED_NEXT}"

    # [4] Course wrap-up
    steps = [
        "Requirements and boundaries",
        "Architecture and layering",
        "Minimal runnable",
        "Data pipeline",
        "Training core",
        "Resumability",
        "Evaluation",
        "Serving",
        "Control plane",
        "Testing, gates, and release",
    ]
    print(f"[4] Course complete: {len(steps)} steps")
    print("    " + " → ".join(steps))

    print()
    print("✅ Wrap-up passed: three test layers, gate exit codes, repeatable release")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
