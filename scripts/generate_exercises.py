"""从 labs/ 的 TASK / EXPECT 常量生成 `docs/exercises.md` 的「改一改」表。

单一来源：每个 lab 文件末尾的 ``TASK`` / ``EXPECT``。改实验任务时只改 lab，
再运行本脚本刷新文档，避免表格与代码各说各话。

用法::

    uv run python scripts\\generate_exercises.py
"""

from __future__ import annotations

import ast
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
LABS = ROOT / "labs"
DOC = ROOT / "docs" / "exercises.md"

BEGIN = "<!-- REWRITE-TASKS:BEGIN -->"
END = "<!-- REWRITE-TASKS:END -->"
HEADER = "| Lab | 改一改 | 预期现象 |\n|---|---|---|\n"
LAB_FILE = re.compile(r"^(\d{2})_[a-z0-9_]+\.py$")


def lab_title(tree: ast.Module) -> str:
    """从模块 docstring 第一行提取简短标题，例如 ``Lab 01: 向量——把世界…``。"""
    doc = ast.get_docstring(tree) or ""
    first = doc.splitlines()[0] if doc else ""
    match = re.match(r"Lab \d+:\s*(.+?)(?:——|$)", first)
    return match.group(1).strip() if match else first.strip()


def lab_rows() -> list[str]:
    rows: list[str] = []
    for path in sorted(LABS.glob("*.py")):
        match = LAB_FILE.match(path.name)
        if not match:
            continue
        tree = ast.parse(path.read_text(encoding="utf-8"), filename=str(path))
        constants = {
            node.targets[0].id: ast.literal_eval(node.value)
            for node in tree.body
            if isinstance(node, ast.Assign)
            and len(node.targets) == 1
            and isinstance(node.targets[0], ast.Name)
            and node.targets[0].id in {"TASK", "EXPECT"}
        }
        assert "TASK" in constants and "EXPECT" in constants, f"{path.name} 缺少 TASK / EXPECT"
        number = match.group(1)
        rows.append(
            f"| {number} {lab_title(tree)} | {constants['TASK'].strip()} | "
            f"{constants['EXPECT'].strip()} |"
        )
    return rows


def render(rows: list[str]) -> str:
    return f"{BEGIN}\n{HEADER}" + "\n".join(rows) + f"\n{END}"


def update_document(text: str, block: str) -> str:
    if BEGIN in text and END in text:
        start = text.index(BEGIN)
        stop = text.index(END) + len(END)
        return text[:start] + block + text[stop:]

    # 首次运行：替换掉原有的手写表格
    header = "| Lab | 改一改 | 预期现象 |"
    start = text.index(header)
    lines = text[start:].splitlines(keepends=True)
    end = start
    for line in lines:
        if not line.startswith("|"):
            break
        end += len(line)
    return text[:start] + block + "\n" + text[end:]


def main() -> None:
    rows = lab_rows()
    # lab 数量由文件系统决定：新增 lab 时不用再改这里的魔法数字
    expected = len(
        [path for path in LABS.glob("*.py") if path.name not in {"__init__.py", "_common.py"}]
    )
    assert len(rows) == expected, (
        f"有 {expected} 个 lab 文件，但只解析出 {len(rows)} 条 TASK/EXPECT；"
        "请检查缺失的 lab 是否写了 TASK / EXPECT"
    )
    block = render(rows)
    text = DOC.read_text(encoding="utf-8")
    updated = update_document(text, block)
    if updated != text:
        DOC.write_text(updated, encoding="utf-8", newline="")
        print(f"updated {DOC.relative_to(ROOT).as_posix()} ({len(rows)} rows)")
    else:
        print("already up to date")


if __name__ == "__main__":
    main()
