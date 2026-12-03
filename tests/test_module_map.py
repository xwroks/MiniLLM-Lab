"""模块地图必须与代码同步，并且真的覆盖每个模块。

`docs/v2/MODULE_MAP.md` 由 `scripts/generate_module_map.py` 从代码生成。
这里做三件事：

1. 重新生成一次，确认提交的文件就是最新版本（防止代码新增模块后地图过期）；
2. 确认每个模块都在地图里，且有非空的「职责」；
3. 确认地图可从教程 README 找到（不然生成得再好也没人看）。
"""

from __future__ import annotations

import importlib.util
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / "scripts" / "generate_module_map.py"
DOC = ROOT / "docs" / "v2" / "MODULE_MAP.md"
README = ROOT / "docs" / "v2" / "README.md"
CONTENT = ROOT / "docs" / "v2" / "content"


def load_generator():
    spec = importlib.util.spec_from_file_location("generate_module_map", SCRIPT)
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    # dataclass 需要模块登记在 sys.modules 里才能解析 __module__
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    return module


def test_module_map_is_up_to_date():
    generator = load_generator()
    rendered = generator.render(generator.collect(CONTENT))
    committed = DOC.read_text(encoding="utf-8")
    assert rendered == committed, (
        "MODULE_MAP.md 与代码不一致，请运行: uv run python scripts/generate_module_map.py"
    )
    labels = set(re.findall(r"\| (\d+) · ", committed))
    assert labels, "模块地图没有章节编号"
    assert all(int(label) <= 49 for label in labels), f"模块地图出现越界章号: {labels}"
    assert "12B" not in committed and "10B" not in committed and "17B" not in committed


def test_module_map_covers_every_module():
    generator = load_generator()
    modules = generator.collect(CONTENT)
    text = DOC.read_text(encoding="utf-8")
    missing = [item.path for item in modules if f"`{item.path}`" not in text]
    assert missing == [], f"以下模块没有出现在模块地图里: {missing}"


def test_every_module_has_a_duty_line():
    generator = load_generator()
    empty = [
        item.path
        for item in generator.collect(CONTENT)
        if item.duty.strip() in ("", "（无模块说明）")
    ]
    assert empty == [], f"以下模块缺少模块级说明: {empty}"


def test_module_map_is_linked_from_tutorial_readme():
    text = README.read_text(encoding="utf-8")
    assert "MODULE_MAP.md" in text, "docs/v2/README.md 没有链接到模块地图"


def test_module_map_rows_have_valid_columns():
    text = DOC.read_text(encoding="utf-8")
    rows = [line for line in text.splitlines() if line.startswith("| `")]
    assert rows, "模块地图里没有任何模块行"
    for row in rows:
        columns = [part.strip() for part in row.strip("|").split("|")]
        assert len(columns) == 4, f"模块地图行格式不对: {row}"
        assert re.fullmatch(r"`[\w./-]+\.py`", columns[0]), f"模块路径格式不对: {columns[0]}"
        assert columns[1].isdigit(), f"行数不是数字: {columns[1]}"
