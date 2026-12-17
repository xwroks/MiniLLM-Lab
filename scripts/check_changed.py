"""按本次改动挑选要跑的测试，避免改一行文案就全量跑 5 分钟。

规则刻意保守：**只有当改动全部落在文档上时**才走局部测试，
其余情况一律回落到全量。这样"加速"不会牺牲覆盖率——
文档改动不可能影响 lab 的数值结论，也不会影响训练/推理代码。

用法::

    uv run python scripts/check_changed.py            # 按当前工作区改动挑选
    uv run python scripts/check_changed.py --all      # 强制全量
    uv run python scripts/check_changed.py --dry-run  # 只打印要跑什么
"""

from __future__ import annotations

import argparse
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

# 纯文档改动时跑这一组：链接/锚点审计、命令审计、文档口径守卫。
DOC_TEST_PATHS = (
    "tests/test_repo_audit.py",
    "tests/test_docs_consistency.py",
    "tests/test_readme_claims.py",
    "tests/test_v1_quality.py",
    "tests/test_repo_conventions.py",
    "tests/test_build_tutorial.py",
)

# 文档改动也可能影响站点生成物，因此文档组之外还要校验生成物新鲜度并重建站点。
DOC_EXTRA_COMMANDS = (
    ["uv", "run", "python", "scripts/audit/check_links.py"],
    ["uv", "run", "python", "scripts/audit/check_commands.py"],
    ["uv", "run", "python", "docs/v1/sync_history.py", "--check"],
    ["uv", "run", "python", "scripts/generate_lab_route.py", "--check"],
    ["uv", "run", "python", "docs/v1/build.py"],
    ["uv", "run", "python", "docs/build/build.py"],
    ["uv", "run", "pytest", "-q", "tests/test_v1_tutorial.py"],
)

FULL_COMMAND = ["uv", "run", "pytest", "-q"]
if sys.platform == "darwin":
    # 与 check-macos 一致：float32 快照的逐字节一致性由 Linux/Windows 保证。
    FULL_COMMAND += [
        "--deselect",
        "tests/test_charts.py::test_chart_data_snapshots_are_fresh",
    ]


def git(*args: str) -> list[str]:
    completed = subprocess.run(
        ["git", *args],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    if completed.returncode != 0:
        return []
    return [line.strip() for line in completed.stdout.splitlines() if line.strip()]


def changed_files() -> list[str]:
    """工作区未提交的改动 + 最近一次提交的改动。"""
    files = set(git("diff", "--name-only", "HEAD"))
    files.update(git("diff", "--name-only", "--cached"))
    if not files:
        files.update(git("diff", "--name-only", "HEAD~1", "HEAD"))
    return sorted(files)


def is_doc_only(files: list[str]) -> bool:
    """改动是否全部是文档（.md）。代码、配置、脚本一律不算。"""
    if not files:
        return False
    return all(path.endswith(".md") for path in files)


def plan(files: list[str]) -> list[list[str]]:
    if is_doc_only(files):
        return [["uv", "run", "pytest", "-q", *DOC_TEST_PATHS], *DOC_EXTRA_COMMANDS]
    return [FULL_COMMAND]


def main() -> None:
    parser = argparse.ArgumentParser(description="按改动范围挑选要跑的测试")
    parser.add_argument("--all", action="store_true", help="强制跑全量")
    parser.add_argument("--dry-run", action="store_true", help="只打印要跑什么")
    args = parser.parse_args()

    files = changed_files()
    if args.all or not files:
        commands = [FULL_COMMAND]
        reason = "强制全量" if args.all else "没有检测到改动，回落到全量"
    elif is_doc_only(files):
        commands = plan(files)
        reason = f"改动仅涉及 {len(files)} 个文档文件，走文档局部测试"
    else:
        commands = [FULL_COMMAND]
        reason = f"改动涉及代码/配置（{len(files)} 个文件），跑全量"

    print(f"[check_changed] {reason}")
    for path in files[:20]:
        print(f"  - {path}")
    if len(files) > 20:
        print(f"  ... 另有 {len(files) - 20} 个文件")

    for command in commands:
        print("+", " ".join(command))
        if args.dry_run:
            continue
        completed = subprocess.run(command, cwd=ROOT)
        if completed.returncode != 0:
            raise SystemExit(completed.returncode)


if __name__ == "__main__":
    sys.exit(main())
