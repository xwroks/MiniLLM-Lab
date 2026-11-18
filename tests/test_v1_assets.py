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
        # 工程课（docs/build）与 v1 共用 docs/diagrams/，它的章节也是合法的引用方。
        "docs/build/content/*.md",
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


def test_learning_map_mirrors_sidebar_groups():
    """路线图按侧栏 10 组主线重排，基础补强只作脚注。"""
    svg = (DIAGRAMS / "learning-map.svg").read_text(encoding="utf-8")
    # 画布尺寸会随行列间距调整，不钉死具体数值；只要求是一个合法的 viewBox。
    assert re.search(r'viewBox="0 0 \d+ \d+"', svg), "learning-map.svg 缺少 viewBox"
    groups = (
        ("入门", "00–01"),
        ("数学基础", "02–05"),
        ("神经网络", "06–10"),
        ("语言模型演进", "11–13"),
        ("Transformer 与分词", "14–17"),
        ("训练与推理", "18–23"),
        ("全景与前沿", "24–25"),
        ("评估与扩展", "26–30"),
        ("工程与项目", "31–33"),
        ("MiniLLM-Lab设计与实现", "34–43"),
    )
    for name, bounds in groups:
        assert f"{name} · {bounds}" in svg, f"缺少分组: {name} {bounds}"
    assert "基础补强 B" in svg
    for legacy in ("卷五 · 前沿", "卷六 · 工程实现", "五卷主线", "另有：入门 00–01"):
        assert legacy not in svg, f"旧路线图内容仍存在: {legacy}"
    assert 'markerWidth="5"' in svg and 'markerHeight="4"' in svg
    assert "prefers-reduced-motion" in svg
    page = (CONTENT / "ch0.md").read_text(encoding="utf-8")
    # 教程正文列宽是 1024px：图示按正文列宽满宽显示，宽度值随版面调整，只要求与列宽一致
    assert "max-width:1024px" in page, "图示显示宽度应与教程正文列宽（1024px）一致"
