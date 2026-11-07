"""记录并核对工作区状态，用来发现"测试过程把仓库改脏了"。

全量测试会读写仓库里的部分文件（版本同步测试、站点生成等）。正常情况下
它们都会自我恢复，但一旦异常中断、被并发杀掉或遇到竞态，就可能留下
被改写或被删除的文件——这种情况在提交或发布之前必须暴露出来。

用法::

    uv run python scripts/worktree_snapshot.py snapshot <file>
    uv run python scripts/worktree_snapshot.py verify <file>
"""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def status_lines() -> list[str]:
    completed = subprocess.run(
        ["git", "status", "--porcelain"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    if completed.returncode != 0:
        raise SystemExit(f"git status 失败: {completed.stderr.strip()}")
    return sorted(line for line in completed.stdout.splitlines() if line.strip())


def snapshot(target: Path) -> None:
    lines = status_lines()
    # 空工作区就写空文件：否则读回来会多出一个空行，核对时误判成"有变化"
    target.write_text("\n".join(lines) + ("\n" if lines else ""), encoding="utf-8")
    print(f"已记录工作区状态（{len(lines)} 项）-> {target}")


def verify(target: Path) -> int:
    if not target.is_file():
        print(f"[FAIL] 找不到快照文件: {target}", file=sys.stderr)
        return 1
    before = [line for line in target.read_text(encoding="utf-8").splitlines() if line.strip()]
    after = status_lines()
    if before == after:
        print("工作区状态未变化（测试没有污染仓库）")
        return 0
    print("[FAIL] 测试过程改动了工作区：", file=sys.stderr)
    for line in sorted(set(before) ^ set(after)):
        mark = "-" if line in before else "+"
        print(f"  {mark} {line}", file=sys.stderr)
    print("请检查是否有测试未恢复仓库文件（git checkout -- <文件> 可还原）", file=sys.stderr)
    return 1


def main() -> None:
    if len(sys.argv) < 3:
        print(__doc__, file=sys.stderr)
        raise SystemExit(2)
    action, target = sys.argv[1], Path(sys.argv[2])
    if action == "snapshot":
        snapshot(target)
        raise SystemExit(0)
    if action == "verify":
        raise SystemExit(verify(target))
    print(f"未知子命令: {action}", file=sys.stderr)
    raise SystemExit(2)


if __name__ == "__main__":
    main()
