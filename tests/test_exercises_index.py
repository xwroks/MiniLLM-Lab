"""`docs/exercises.md` 的「改一改」表与真实 lab 文件保持一致。"""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
LABS = ROOT / "labs"
EXERCISES = ROOT / "docs" / "exercises.md"


def lab_numbers() -> list[int]:
    numbers = []
    for path in LABS.glob("*.py"):
        match = re.match(r"(\d{2})_", path.name)
        if path.name in {"__init__.py", "_common.py"}:
            continue
        assert match, f"lab 文件名缺少两位编号前缀: {path.name}"
        numbers.append(int(match.group(1)))
    return sorted(numbers)


def table_numbers() -> list[int]:
    text = EXERCISES.read_text(encoding="utf-8")
    # 表格行形如：| 01 向量 | 改一改 | 预期现象 |
    return [int(m) for m in re.findall(r"(?m)^\| (\d{2}) ", text)]


def test_every_lab_has_a_rewrite_task_row():
    labs = lab_numbers()
    rows = table_numbers()
    assert rows == labs, (
        "docs/exercises.md 的「改一改」表与 labs/ 不一致："
        f"缺少 {sorted(set(labs) - set(rows))}，多出 {sorted(set(rows) - set(labs))}"
    )


def test_rewrite_task_rows_have_expected_columns():
    text = EXERCISES.read_text(encoding="utf-8")
    for line in text.splitlines():
        if not re.match(r"^\| \d{2} ", line):
            continue
        cells = [cell.strip() for cell in line.strip().strip("|").split("|")]
        assert len(cells) == 3, f"「改一改」表行不是 3 列: {line}"
        assert all(cells), f"「改一改」表存在空单元格: {line}"
