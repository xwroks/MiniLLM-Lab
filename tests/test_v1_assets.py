"""教学素材不能有孤儿。

`docs/diagrams/` 与 `docs/v1/assets/` 里的 SVG 都是为此前的章节准备的插图，
一旦某张图没有被任何章节（或文档）引用，就说明它变成了死素材：
读者看不到、维护者也说不清它属于哪一章。这里钉住"每张图都有归属"。
"""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v1" / "content"
DEMOS = ROOT / "docs" / "v1" / "demos"
DIAGRAMS = ROOT / "docs" / "diagrams"
ASSETS = ROOT / "docs" / "v1" / "assets"


def reference_corpus() -> str:
    """所有可能引用素材的文本：章节源、教程文档、根文档与构建脚本。"""
    parts: list[str] = []
    for pattern in (
        "docs/v1/content/*.md",
        "docs/v1/*.md",
        "docs/*.md",
        "docs/v1/site/*.html",
    ):
        for path in sorted(ROOT.glob(pattern)):
            parts.append(path.read_text(encoding="utf-8", errors="replace"))
    for path in (ROOT / "README.md", ROOT / "docs" / "v1" / "build.py"):
        if path.is_file():
            parts.append(path.read_text(encoding="utf-8", errors="replace"))
    return "\n".join(parts)


def test_every_diagram_is_referenced():
    corpus = reference_corpus()
    orphans = sorted(path.name for path in DIAGRAMS.glob("*.svg") if path.name not in corpus)
    assert orphans == [], f"以下图示没有任何章节引用: {orphans}"


def test_every_v1_asset_is_referenced():
    corpus = reference_corpus()
    orphans = sorted(
        path.name for path in ASSETS.iterdir() if path.is_file() and path.name not in corpus
    )
    assert orphans == [], f"以下素材没有任何章节引用: {orphans}"


def test_every_demo_is_referenced():
    corpus = reference_corpus()
    orphans = sorted(path.name for path in DEMOS.glob("*.html") if path.name not in corpus)
    assert orphans == [], f"以下交互演示没有任何章节引用: {orphans}"


def test_every_referenced_diagram_exists():
    """反向检查：章节里写了图，文件就必须在。"""
    corpus = reference_corpus()
    missing = []
    for name in set(re.findall(r"diagrams/([\w.-]+\.svg)", corpus)):
        if not (DIAGRAMS / name).is_file():
            missing.append(name)
    assert missing == [], f"章节引用了不存在的图示: {sorted(missing)}"


def test_learning_map_uses_wider_gaps_and_smaller_arrows():
    """五卷路线图：方框间距 30→60，箭头头部 10×8→5×4，箭头线 24→48。"""
    svg = (DIAGRAMS / "learning-map.svg").read_text(encoding="utf-8")
    assert 'viewBox="0 0 1020 440"' in svg
    for x in (30, 240, 450, 660, 870):
        assert f'<rect x="{x}" y="100"' in svg, f"方框 x={x} 缺失"
    assert "卷六 · LLM-Lab设计与实现" in svg, "缺少第六卷设计与实现"
    assert "卷一 · 数学基础" in svg
    assert "卷三 · 语言模型演进" in svg
    assert "卷四 · Transformer 与分词" in svg
    assert "卷五 · 评估与前沿" in svg
    assert "全景 / 评估 / 扩展" in svg, "卷五应覆盖全景/评估/扩展"
    assert "卷五 · 前沿" not in svg
    assert "另有：入门 00–01 · 基础卷 B" in svg
    assert "全景 24" not in svg
    assert 'x1="510" y1="208" x2="510" y2="246"' in svg
    assert 'markerWidth="5"' in svg and 'markerHeight="4"' in svg
    assert 'x1="186" y1="145" x2="234"' in svg
    page = (CONTENT / "ch0.md").read_text(encoding="utf-8")
    assert "max-width:930px" in page, "图示显示宽度应与新画布比例匹配"
