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
