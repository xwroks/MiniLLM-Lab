"""公共 API 必须有 docstring（`llm_lab.console` 是应用层，单独豁免）。

这个仓库是教学项目：读者会直接翻 `core/` 与 `llm_lab/` 的源码。
「函数名能看懂，但不知道边界条件」比没有代码更糟，所以把 docstring
作为公共 API 的硬性要求；控制台是 FastAPI/React 应用，模块级文档足够。
"""

from __future__ import annotations

import ast
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
PACKAGES = ("core", "llm_lab", "pipeline")
EXEMPT_PARTS = {"console"}


def public_definitions() -> list[tuple[Path, ast.AST]]:
    found: list[tuple[Path, ast.AST]] = []
    for base in PACKAGES:
        for path in (ROOT / base).rglob("*.py"):
            if "__pycache__" in path.parts or EXEMPT_PARTS.intersection(path.parts):
                continue
            tree = ast.parse(path.read_text(encoding="utf-8", errors="replace"))
            for node in tree.body:
                if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
                    if not node.name.startswith("_"):
                        found.append((path, node))
    return found


def test_public_definitions_exist():
    assert len(public_definitions()) > 100, "扫描没有覆盖到预期数量的公共定义"


def test_public_definitions_have_docstrings():
    missing = [
        f"{path.relative_to(ROOT).as_posix()}::{node.name}"
        for path, node in public_definitions()
        if ast.get_docstring(node) is None
    ]
    assert missing == [], f"以下公共定义缺少 docstring: {missing[:10]}"


@pytest.mark.parametrize("base", PACKAGES)
def test_all_modules_have_module_docstrings(base: str):
    missing = []
    for path in (ROOT / base).rglob("*.py"):
        if "__pycache__" in path.parts:
            continue
        tree = ast.parse(path.read_text(encoding="utf-8", errors="replace"))
        if ast.get_docstring(tree) is None:
            missing.append(path.relative_to(ROOT).as_posix())
    assert missing == [], f"{base}/ 下这些模块缺少模块级 docstring: {missing}"
