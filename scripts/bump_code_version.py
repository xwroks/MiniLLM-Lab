"""递增（或直接指定）**共享代码版**版本号。

版本规则（与仓库 CHANGELOG 一致）：X.Y.Z
- X：架构与内核级变化
- Y：模块级代码变化
- Z：功能级修改与 BUG 修复

    uv run python scripts/bump_code_version.py patch
    uv run python scripts/bump_code_version.py minor
    uv run python scripts/bump_code_version.py major
    uv run python scripts/bump_code_version.py --set 1.26.5

代码版与 V1 教程版**独立**：本脚本只改共享代码版（`pyproject.toml` 等），
不会改 `docs/v1/VERSION`。V1 教程内容修订后按教程发布规则单独提升
`docs/v1/VERSION`（见 `docs/v1/README.md`）。

本脚本是代码版号的**唯一写入入口**，会同时同步以下位置，避免版本漂移：

- ``pyproject.toml``：Python 包版本
- ``llm_lab/__init__.py``：``__version__``
- ``console/package.json`` / ``console/package-lock.json``：前端包版本
- ``uv.lock``：锁定文件里的项目版本
- ``README.md`` / ``README.en.md``、``docs/v1/README.md`` / ``README.en.md``、
  ``docs/v1/COMPATIBILITY.md`` / ``COMPATIBILITY.en.md``：读者文档里的代码版徽标
  （"代码版 / 教程版" 双徽标测试会校验这些位置，统一由本脚本同步避免漂移）

传 ``--note "一句话说明"`` 时会额外登记两处：

- ``CHANGELOG.md``：版本小节已存在时插到该小节的「### 变更」第一条；
  新版本则新建 ``## [X.Y.Z] - YYYY-MM-DD`` 小节，不再挤进旧版本标题下
- ``docs/v1/history_notes.yaml``，随后自动重算 ``docs/v1/HISTORY.md``
  的版本锚点表与当前状态

递增后务必重新运行 `uv run python docs/v1/build.py` 生成站点。
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from datetime import date
from pathlib import Path

PROJECT_ROOT = Path(__file__).resolve().parents[1]
PYPROJECT = PROJECT_ROOT / "pyproject.toml"
PACKAGE_INIT = PROJECT_ROOT / "llm_lab" / "__init__.py"
CONSOLE_PACKAGE = PROJECT_ROOT / "console" / "package.json"
CONSOLE_LOCK = PROJECT_ROOT / "console" / "package-lock.json"
UV_LOCK = PROJECT_ROOT / "uv.lock"
README = PROJECT_ROOT / "README.md"
README_EN = PROJECT_ROOT / "README.en.md"
TUTORIAL_README = PROJECT_ROOT / "docs" / "v1" / "README.md"
TUTORIAL_README_EN = PROJECT_ROOT / "docs" / "v1" / "README.en.md"
COMPATIBILITY = PROJECT_ROOT / "docs" / "v1" / "COMPATIBILITY.md"
COMPATIBILITY_EN = PROJECT_ROOT / "docs" / "v1" / "COMPATIBILITY.en.md"
CHANGELOG = PROJECT_ROOT / "CHANGELOG.md"
HISTORY_NOTES = PROJECT_ROOT / "docs" / "v1" / "history_notes.yaml"
HISTORY_DIR = PROJECT_ROOT / "docs" / "v1"

PATTERN = re.compile(r"^(\d+)\.(\d+)\.(\d+)$")
PARTS = ("major", "minor", "patch")


def current_version() -> str:
    """从 pyproject.toml 读取当前共享代码版号。"""
    text = PYPROJECT.read_text(encoding="utf-8")
    match = re.search(r'(?m)^version = "([^"]+)"', text)
    if not match:
        raise ValueError("pyproject.toml 缺少 version 字段")
    return match.group(1)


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


def _replace_once(text: str, pattern: str, replacement: str, label: str) -> str:
    """按正则替换一处；命中 0 次或多次都视为错误，避免静默写坏文件。"""
    updated, count = re.subn(pattern, replacement, text, count=1)
    if count != 1:
        raise ValueError(f"{label}: 期望替换 1 处，实际 {count} 处")
    return updated


def sync_version_files(version: str) -> list[Path]:
    """把版本号写入所有需要同步的位置，返回实际改动的文件。"""
    if not PATTERN.fullmatch(version):
        raise ValueError(f"版本号必须是 X.Y.Z，实际为 {version!r}")

    changed: list[Path] = []

    text = PYPROJECT.read_text(encoding="utf-8")
    updated = _replace_once(
        text, r'(?m)^version = "[^"]+"', f'version = "{version}"', "pyproject.toml"
    )
    if updated != text:
        PYPROJECT.write_text(updated, encoding="utf-8")
        changed.append(PYPROJECT)

    text = PACKAGE_INIT.read_text(encoding="utf-8")
    updated = _replace_once(
        text, r'(?m)^__version__ = "[^"]+"', f'__version__ = "{version}"', "llm_lab/__init__.py"
    )
    if updated != text:
        PACKAGE_INIT.write_text(updated, encoding="utf-8")
        changed.append(PACKAGE_INIT)

    for path in (CONSOLE_PACKAGE, CONSOLE_LOCK):
        text = path.read_text(encoding="utf-8")
        # 用 JSON 解析再写回，只改根包版本；package-lock.json 里依赖树也有
        # 各自的 "version" 字段，正则替换会误伤，必须按结构改。
        data = json.loads(text)
        if path == CONSOLE_PACKAGE:
            data["version"] = version
        else:
            root = data.get("packages", {}).get("")
            if root is None:
                raise ValueError("console/package-lock.json: 缺少根包条目")
            root["version"] = version
            if data.get("version") != version:
                data["version"] = version
        updated = json.dumps(data, ensure_ascii=False, indent=2) + "\n"
        if updated != text:
            path.write_text(updated, encoding="utf-8")
            changed.append(path)

    text = UV_LOCK.read_text(encoding="utf-8")
    updated = _replace_once(
        text,
        r'(?ms)(^name = "minillm-lab"\r?\nversion = )"[^"]+"',
        rf'\g<1>"{version}"',
        "uv.lock",
    )
    if updated != text:
        UV_LOCK.write_text(updated, encoding="utf-8")
        changed.append(UV_LOCK)

    # 读者文档里的代码版徽标（中英四份文档）也必须同步，避免与 pyproject 漂移。
    badge_updates = (
        (README, r"(代码版 )\d+\.\d+\.\d+", rf"\g<1>{version}", "README.md 代码版徽标"),
        (README_EN, r"(Code v)\d+\.\d+\.\d+", rf"\g<1>{version}", "README.en.md 代码版徽标"),
        (
            TUTORIAL_README,
            r"(\*\*代码版\*\*[^\n]*?当前 `)\d+\.\d+\.\d+(`)",
            rf"\g<1>{version}\g<2>",
            "docs/v1/README.md 代码版徽标",
        ),
        (
            TUTORIAL_README_EN,
            r"(\*\*Code version\*\*[^\n]*?currently `)\d+\.\d+\.\d+(`)",
            rf"\g<1>{version}\g<2>",
            "docs/v1/README.en.md 代码版徽标",
        ),
        (
            COMPATIBILITY,
            r"(\*\*共享代码版\*\*：`)\d+\.\d+\.\d+(`)",
            rf"\g<1>{version}\g<2>",
            "docs/v1/COMPATIBILITY.md 代码版徽标",
        ),
        (
            COMPATIBILITY_EN,
            r"(\*\*Shared code version\*\*: `)\d+\.\d+\.\d+(`)",
            rf"\g<1>{version}\g<2>",
            "docs/v1/COMPATIBILITY.en.md 代码版徽标",
        ),
    )
    for path, pattern, replacement, label in badge_updates:
        text = path.read_text(encoding="utf-8")
        updated = _replace_once(text, pattern, replacement, label)
        if updated != text:
            path.write_text(updated, encoding="utf-8", newline="")
            changed.append(path)

    return changed


def record_history_note(version: str, note: str) -> bool:
    """把版本说明登记进 history_notes.yaml（已存在则跳过）。"""
    text = HISTORY_NOTES.read_text(encoding="utf-8")
    if re.search(rf'^- version: "{re.escape(version)}"$', text, re.M):
        return False
    # 日期在 bump 时就固定下来：无 tag 的版本不能靠同步当天兜底，
    # 否则每过一天 HISTORY 的历史日期就会整体漂移。
    entry = (
        f'\n- version: "{version}"\n'
        f"  date: {date.today().isoformat()}\n"
        f"  sha: null\n"
        f"  note: {note}\n"
    )
    HISTORY_NOTES.write_text(text.rstrip("\n") + "\n" + entry, encoding="utf-8", newline="")
    return True


def insert_changelog_entry(version: str, note: str) -> bool:
    """在 CHANGELOG 中登记本版说明，返回是否实际写入。"""
    text = CHANGELOG.read_text(encoding="utf-8")
    heading = f"## [{version}]"
    if heading in text:
        start = text.index(heading)
        end = text.find("\n## [", start + len(heading))
        if end == -1:
            end = len(text)
        section = text[start:end]
        if f"- {note}" in section:
            return False
        anchor = "### 变更\n\n"
        idx = section.find(anchor)
        if idx == -1:
            raise ValueError(f"CHANGELOG.md 的 {heading} 小节缺少「### 变更」")
        insert_at = start + idx + len(anchor)
        updated = text[:insert_at] + f"- {note}\n" + text[insert_at:]
    else:
        first = re.search(r"(?m)^## \[\d+\.\d+\.\d+\]", text)
        if first is None:
            raise ValueError("CHANGELOG.md 缺少版本小节")
        section = f"## [{version}] - {date.today().isoformat()}\n\n### 变更\n\n- {note}\n\n"
        insert_at = first.start()
        updated = text[:insert_at] + section + text[insert_at:]
    CHANGELOG.write_text(updated, encoding="utf-8", newline="")
    return True


def sync_history(version: str) -> None:
    """调用 docs/v1/sync_history.py 重算 HISTORY.md 的机械部分。"""
    sys.path.insert(0, str(HISTORY_DIR))
    try:
        import sync_history as history_module
    finally:
        sys.path.pop(0)

    anchors = history_module.load_anchors()
    current = history_module.HISTORY.read_text(encoding="utf-8")
    updated = history_module.render(current, anchors, version)
    if updated != current:
        history_module.HISTORY.write_text(updated, encoding="utf-8", newline="")
        print("  synced docs/v1/HISTORY.md")


def main() -> None:
    parser = argparse.ArgumentParser(description="递增或指定共享代码版号（X.Y.Z）")
    parser.add_argument(
        "part",
        nargs="?",
        default="patch",
        choices=PARTS,
        help="递增级别，默认 patch",
    )
    parser.add_argument(
        "--set",
        dest="explicit",
        metavar="X.Y.Z",
        help="直接指定目标版本号，替代递增",
    )
    parser.add_argument(
        "--note",
        metavar="说明",
        help="本版一句话说明：自动登记到 CHANGELOG 与 history_notes.yaml",
    )
    args = parser.parse_args()

    old = current_version()
    if args.explicit:
        new = args.explicit.strip()
        if not PATTERN.fullmatch(new):
            raise SystemExit(f"版本号必须是 X.Y.Z，实际为 {new!r}")
    else:
        new = next_version(old, args.part)

    changed = sync_version_files(new)
    print(f"{old} -> {new}")
    for path in changed:
        print(f"  synced {path.relative_to(PROJECT_ROOT).as_posix()}")
    if not changed:
        print("  (所有位置的版本号已经一致，无需修改)")

    if args.note:
        if record_history_note(new, args.note):
            print("  synced docs/v1/history_notes.yaml")
        if insert_changelog_entry(new, args.note):
            print("  synced CHANGELOG.md")
    else:
        print("  [提示] 未传 --note，CHANGELOG 与 HISTORY 的说明需手工补")

    sync_history(new)
    print("记得重新运行: uv run python docs/v1/build.py")


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError) as exc:
        print(f"错误: {exc}", file=sys.stderr)
        raise SystemExit(1) from exc
