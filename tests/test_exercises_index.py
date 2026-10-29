"""`docs/exercises.md` 的「改一改」表由 labs/ 生成，必须与源保持一致。"""

from __future__ import annotations

import importlib.util
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
LABS = ROOT / "labs"
EXERCISES = ROOT / "docs" / "exercises.md"
SCRIPT = ROOT / "scripts" / "generate_exercises.py"


def load_generator():
    spec = importlib.util.spec_from_file_location("generate_exercises", SCRIPT)
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def test_exercises_table_matches_lab_sources():
    """表格内容必须等于从 labs/ 的 TASK/EXPECT 生成的结果（单一来源）。"""
    module = load_generator()
    expected = module.render(module.lab_rows())
    actual = EXERCISES.read_text(encoding="utf-8")
    assert module.BEGIN in actual and module.END in actual, (
        "docs/exercises.md 缺少生成标记，请运行 scripts/generate_exercises.py"
    )
    start = actual.index(module.BEGIN)
    stop = actual.index(module.END) + len(module.END)
    assert actual[start:stop] == expected, (
        "docs/exercises.md 的「改一改」表与 labs/ 不一致；"
        "运行 `uv run python scripts/generate_exercises.py` 重新生成"
    )


def test_every_lab_declares_task_and_expect():
    module = load_generator()
    rows = module.lab_rows()
    assert len(rows) == 32, f"应当有 30 个 lab 任务，实际 {len(rows)}"


def test_rewrite_task_rows_have_expected_columns():
    text = EXERCISES.read_text(encoding="utf-8")
    for line in text.splitlines():
        if not re.match(r"^\| \d{2} ", line):
            continue
        cells = [cell.strip() for cell in line.strip().strip("|").split("|")]
        assert len(cells) == 3, f"「改一改」表行不是 3 列: {line}"
        assert all(cells), f"「改一改」表存在空单元格: {line}"
