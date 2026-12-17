"""一次可重复的发布：递增版本、生成产物、跑门禁、提交、打标签、同步 HISTORY。

用法：
    uv run python scripts/release.py patch --note "一句话变更"
    uv run python scripts/release.py minor --note "..."
    uv run python scripts/release.py --dry-run patch --note "..."

要求：工作区干净；脚本会自己完成 bump → 生成/构建 → ruff/pytest/审计 →
前端重建与静态资源同步 → commit → tag → sync_history → amend → 重新打标签 →
校验标签。``console/node_modules`` 不存在时跳过前端同步，不会因此卡住发布。
"""

from __future__ import annotations

import argparse
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PYPROJECT = ROOT / "pyproject.toml"
TAG_TEST = "tests/test_docs_consistency.py::test_git_tag_matches_code_version_when_present"


def current_version() -> str:
    """共享代码版号来自 pyproject.toml；V1 教程版号独立。"""
    match = re.search(r'(?m)^version = "([^"]+)"', PYPROJECT.read_text(encoding="utf-8"))
    if not match:
        raise SystemExit("pyproject.toml 缺少 version 字段")
    return match.group(1)


# 这两组测试要把 40 个 lab 真跑一遍（两次），是全量套件里最慢的部分。
SLOW_LAB_TESTS = (
    "tests/test_lab_numeric_contracts.py",
    "tests/test_lab_reproducibility.py",
)


def changed_files() -> list[str]:
    """本次要发布的改动：工作区有改动时用它，否则用最近一次提交。"""
    sys.path.insert(0, str(ROOT / "scripts"))
    import check_changed  # noqa: PLC0415

    return check_changed.changed_files()


def fast_is_safe(files: list[str]) -> bool:
    """只有纯文档改动才允许跳过 lab 测试。

    文档改动不可能改变 lab 的数值结论或可复现性，因此跳过是安全的；
    只要沾到代码、配置或脚本，就老老实实跑全量——加速不能牺牲覆盖率。
    """
    sys.path.insert(0, str(ROOT / "scripts"))
    import check_changed  # noqa: PLC0415

    return check_changed.is_doc_only(files)


def run(command: list[str], *, dry_run: bool = False, cwd: Path | None = None) -> None:
    print("+", " ".join(command))
    if dry_run:
        return
    subprocess.run(command, cwd=cwd or ROOT, check=True)


def capture(command: list[str]) -> str:
    completed = subprocess.run(
        command,
        cwd=ROOT,
        check=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        capture_output=True,
    )
    return completed.stdout.strip()


def next_version(current: str, level: str) -> str:
    major, minor, patch = (int(part) for part in current.split("."))
    if level == "major":
        return f"{major + 1}.0.0"
    if level == "minor":
        return f"{major}.{minor + 1}.0"
    return f"{major}.{minor}.{patch + 1}"


def ensure_clean_tree(dry_run: bool) -> None:
    if dry_run:
        return
    status = capture(["git", "status", "--porcelain"])
    # docs/v1/HISTORY.md 的机械部分由 sync_history.py 生成；打标签后锚点日期、
    # 提交号与覆盖范围会变化。它属于发布时会被重新生成的文件，不算“工作区不干净”。
    blocking = [
        line for line in status.splitlines() if line.strip() and "docs/v1/HISTORY.md" not in line
    ]
    if blocking:
        print("工作区不干净，先提交或撤销改动：\n" + "\n".join(blocking), file=sys.stderr)
        raise SystemExit(1)
    if status.strip():
        print("提示：docs/v1/HISTORY.md 有差异，发布时会按当前版本锚点重新生成")


def npm_command() -> str | None:
    """Windows 上 npm 是 npm.cmd，必须显式解析，不能直接交给 CreateProcess。"""
    return shutil.which("npm")


def sync_console_static(dry_run: bool) -> None:
    """发布前重建前端并同步 ``llm_lab/console/static``。

    没有安装前端依赖时跳过：仓库里已提交的静态资源就是上一版的产物，
    不应该因为本机没有 node 就把发布卡住。
    """
    console = ROOT / "console"
    if not (console / "node_modules").is_dir():
        print("跳过前端同步：console/node_modules 不存在（需要时先执行 cd console && npm ci）")
        return
    npm = npm_command()
    if npm is None:
        print("跳过前端同步：找不到 npm 可执行文件")
        return
    for script in ("test:run", "typecheck", "build"):
        run([npm, "run", script], dry_run=dry_run, cwd=console)
    run(["uv", "run", "python", "scripts/sync_console_static.py"], dry_run=dry_run)


def main() -> None:
    parser = argparse.ArgumentParser(description="MiniLLM-Lab 发布脚本")
    parser.add_argument("level", choices=("patch", "minor", "major"))
    parser.add_argument("--note", default="", help="写进提交信息与 CHANGELOG 的一句话说明")
    parser.add_argument("--dry-run", action="store_true", help="只打印步骤，不改文件")
    parser.add_argument(
        "--fast",
        action="store_true",
        help="仅当本次改动全是文档时，跳过最慢的 lab 数值契约与可复现性测试",
    )
    args = parser.parse_args()

    current = current_version()
    version = next_version(current, args.level)
    tag = f"v{version}"

    if not args.dry_run:
        ensure_clean_tree(False)
        if (
            subprocess.run(
                ["git", "rev-parse", "--verify", f"refs/tags/{tag}"],
                cwd=ROOT,
                capture_output=True,
            ).returncode
            == 0
        ):
            print(f"标签 {tag} 已存在，拒绝重复发布", file=sys.stderr)
            raise SystemExit(1)

    print(f"发布 {current} -> {version}（{tag}）")
    generate = [
        ["uv", "run", "python", "scripts/bump_code_version.py", args.level, "--note", args.note],
        ["uv", "run", "python", "scripts/generate_exercises.py"],
        ["uv", "run", "python", "scripts/generate_module_map.py"],
        ["uv", "run", "python", "docs/v1/build.py"],
        ["uv", "run", "python", "docs/build/build.py"],
    ]

    # 站点重建要先跑一次：改了 docs/v1 内容源后，已提交站点会与源不一致，
    # pytest 的"站点与源一致"守卫会先失败。站点重建不涉及版本号，可以提前做；
    # generate 里还会再重建一次，把新的版本号带进站点。
    pre_generate = [
        ["uv", "run", "python", "docs/v1/build.py"],
        ["uv", "run", "python", "docs/build/build.py"],
    ]

    pytest_command = ["uv", "run", "pytest", "-q", "--deselect", TAG_TEST]
    if sys.platform == "darwin":
        # arm64/Accelerate 的 float32 快照可能与 x86 相差最后几个 ULP；
        # 字节一致性由 Linux/Windows 门禁保证（与 check-macos 策略一致）。
        pytest_command += [
            "--deselect",
            "tests/test_charts.py::test_chart_data_snapshots_are_fresh",
        ]
    # 并行：worker 数由 scripts/pytest_workers.py 按 CPU 与内存算出，
    # 避免 -n auto 在大内存/小内存机器上忽快忽慢或直接打爆内存。
    try:
        parallel = capture(["uv", "run", "python", "scripts/pytest_workers.py"]).split()
    except subprocess.CalledProcessError:
        parallel = []
    if parallel:
        pytest_command += parallel
        print(f"[pytest] 并行参数: {' '.join(parallel)}")
    # 可选追加：LLM_LAB_PYTEST_ARGS="-p no:cacheprovider" 之类。
    extra = os.environ.get("LLM_LAB_PYTEST_ARGS", "").split()
    if extra:
        pytest_command += extra
        print(f"[pytest] 追加参数: {' '.join(extra)}")
    if args.fast:
        files = changed_files()
        if fast_is_safe(files):
            for slow in SLOW_LAB_TESTS:
                pytest_command += ["--ignore", slow]
            print(f"[--fast] 本次改动只有文档（{len(files)} 个文件），跳过 lab 契约与可复现性")
        else:
            print(f"[--fast] 本次改动涉及代码或配置（{len(files)} 个文件），照常跑全量")

    checks = [
        ["uv", "run", "ruff", "check", "."],
        ["uv", "run", "ruff", "format", "--check", "."],
        pytest_command,
        ["uv", "run", "python", "scripts/audit/check_links.py"],
        ["uv", "run", "python", "scripts/audit/check_commands.py"],
    ]
    node = shutil.which("node")
    if node:
        checks.append([node, "--test", "docs/v1/charts/tests/*.test.mjs"])
    else:
        print("跳过 chart runtime tests：找不到 node")

    for command in pre_generate:
        run(command, dry_run=args.dry_run)
    # 先跑检查：失败时不要留下"版本号已改、但没提交"的半成品工作区。
    for command in checks:
        run(command, dry_run=args.dry_run)
    for command in generate:
        run(command, dry_run=args.dry_run)

    sync_console_static(args.dry_run)

    run(["git", "add", "-A"], dry_run=args.dry_run)
    message = f"release: {tag}"
    commit = ["git", "commit", "-m", message]
    if args.note:
        commit += ["-m", args.note]
    run(commit, dry_run=args.dry_run)
    run(["git", "tag", "-a", tag, "-m", f"MiniLLM-Lab {tag}"], dry_run=args.dry_run)

    run(["uv", "run", "python", "docs/v1/sync_history.py"], dry_run=args.dry_run)
    run(["git", "add", "-A"], dry_run=args.dry_run)
    if args.dry_run or capture(["git", "status", "--porcelain"]):
        run(["git", "commit", "--amend", "--no-edit"], dry_run=args.dry_run)
    run(["git", "tag", "-f", "-a", tag, "-m", f"MiniLLM-Lab {tag}"], dry_run=args.dry_run)
    run(["uv", "run", "pytest", "-q", TAG_TEST], dry_run=args.dry_run)

    print(f"\n完成：{tag}（{message}）")


if __name__ == "__main__":
    main()
