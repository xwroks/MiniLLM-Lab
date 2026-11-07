"""
第 10 步示例：三层测试 → 门禁 → 发布。

运行：
    uv run python docs/build/examples/step10_release.py

这是整门课的收尾：用前三步的产物做一次"能不能发"的判断。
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
    """与第 3 步同一套深合并语义，这里用于单元测试。"""
    import copy

    result = copy.deepcopy(defaults)
    for key, value in overrides.items():
        if isinstance(value, dict) and isinstance(result.get(key), dict):
            result[key] = merge(result[key], value)
        else:
            result[key] = value
    return result


# ---------------- 三层测试 ----------------
def unit_deep_merge() -> None:
    merged = merge({"train": {"lr": 1.0, "steps": 10}}, {"train": {"lr": 2.0}})
    assert merged["train"]["lr"] == 2.0
    assert merged["train"]["steps"] == 10, "未覆盖的键必须保留"


def contract_cli_exit_codes() -> None:
    """契约：CLI 的成功/配置错误/参数错误分别对应 0/1/2。"""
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
            f"{argv} 期望退出码 {expected}，实际 {completed.returncode}"
        )


def e2e_training_runs() -> None:
    """端到端：真的起子进程跑训练，并检查输出里有 loss 行。"""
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
    ("单元：深合并", unit_deep_merge),
    ("契约：CLI 退出码", contract_cli_exit_codes),
    ("端到端：子进程训练", e2e_training_runs),
]


def run_gate(tests) -> tuple[int, list[tuple[str, bool, str]]]:
    results = []
    for name, test in tests:
        try:
            test()
            results.append((name, True, ""))
        except AssertionError as error:
            results.append((name, False, str(error) or "断言失败"))
    return (0 if all(passed for _, passed, _ in results) else 1), results


def main() -> int:
    print("=" * 62)
    print("  第 10 步：测试、门禁与发布")
    print("=" * 62)
    print()

    # [1] 门禁
    exit_code, results = run_gate(TESTS)
    for name, passed, message in results:
        print(f"  {'PASS' if passed else 'FAIL'}  {name}" + (f" —— {message}" if message else ""))
    print(f"[1] 门禁退出码：{exit_code}")
    assert exit_code == 0

    # [2] 反例：一条与约定冲突的测试
    def outdated_contract() -> None:
        """按旧约定：参数错误也返回 1（实际约定是 2）。"""
        script = HERE / "step03_cli.py"
        completed = subprocess.run(
            [sys.executable, str(script), "train", "--unknown-flag"],
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=120,
        )
        assert completed.returncode == 1, "旧约定认为参数错误返回 1"

    broken_exit, broken = run_gate([*TESTS, ("旧约定：参数错误返回 1", outdated_contract)])
    print(f"[2] 加入旧约定测试后退出码：{broken_exit}")
    assert broken_exit == 1, "与约定冲突的测试应被门禁拦截"

    # [3] 发布
    next_version = bump_patch(CURRENT)
    entry = changelog_entry(next_version, "数据管线与可恢复性")
    tag = f"v{next_version}"
    print(f"[3] 发布：{CURRENT} → {next_version}")
    print(f"    条目：{entry}")
    print(f"    标签：{tag}")
    assert next_version == EXPECTED_NEXT
    assert tag == f"v{EXPECTED_NEXT}"

    # [4] 课程收尾
    steps = [
        "需求与边界",
        "架构与分层",
        "最小可运行",
        "数据管线",
        "训练内核",
        "可恢复性",
        "评估",
        "服务化",
        "控制面",
        "测试、门禁与发布",
    ]
    print(f"[4] 课程完成：{len(steps)} 步")
    print("    " + " → ".join(steps))

    print()
    print("✅ 收尾通过：三层测试、门禁退出码、可重复发布")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
