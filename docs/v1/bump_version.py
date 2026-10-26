"""递增教程站点版本号。

版本规则（与仓库 CHANGELOG 一致）：X.Y.Z
- X：架构与内核级变化
- Y：模块级代码变化
- Z：功能级修改与 BUG 修复

每次修改 `docs/v1/` 下的内容源、模板或样式后，先判断变化级别，
再运行对应命令；默认 `patch`：

    uv run python docs/v1/bump_version.py patch
    uv run python docs/v1/bump_version.py minor
    uv run python docs/v1/bump_version.py major

递增后务必重新运行 `uv run python docs/v1/build.py` 生成站点。
"""
from __future__ import annotations

import argparse
import re
from pathlib import Path

VERSION_FILE = Path(__file__).resolve().parent / "VERSION"
PATTERN = re.compile(r"^(\d+)\.(\d+)\.(\d+)$")
PARTS = ("major", "minor", "patch")


def next_version(version: str, part: str) -> str:
    """返回按 part 递增后的 X.Y.Z；低位归零。"""
    match = PATTERN.fullmatch(version.strip())
    if not match:
        raise ValueError(f"版本号必须是 X.Y.Z，实际为 {version!r}")
    if part not in PARTS:
        raise ValueError(f"递增级别必须是 {PARTS}，实际为 {part!r}")
    major, minor, patch = (int(value) for value in match.groups())
    if part == "major":
        return f"{major + 1}.0.0"
    if part == "minor":
        return f"{major}.{minor + 1}.0"
    return f"{major}.{minor}.{patch + 1}"


def main() -> None:
    parser = argparse.ArgumentParser(description="递增教程站点版本号（X.Y.Z）")
    parser.add_argument(
        "part",
        nargs="?",
        default="patch",
        choices=PARTS,
        help="递增级别，默认 patch",
    )
    args = parser.parse_args()

    old = VERSION_FILE.read_text(encoding="utf-8").strip()
    new = next_version(old, args.part)
    VERSION_FILE.write_text(new + "\n", encoding="utf-8")
    print(f"{old} -> {new} ({args.part})")
    print("记得重新运行: uv run python docs/v1/build.py")


if __name__ == "__main__":
    main()
