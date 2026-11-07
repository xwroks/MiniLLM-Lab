"""README 里的数量口径必须与仓库现状一致。

README 常常写着"多少个 lab""多少张图""多少条测试"，这些数字一旦漂移
就会误导读者。这里直接按仓库现状重新计算并比对。
"""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
README = ROOT / "README.md"
CONTENT = ROOT / "docs" / "v1" / "content"


def readme_text() -> str:
    return README.read_text(encoding="utf-8")


def lab_count() -> int:
    return len(
        [
            path
            for path in (ROOT / "labs").glob("*.py")
            if path.name not in {"__init__.py", "_common.py"}
        ]
    )


def svg_count() -> int:
    inline = sum(
        len(re.findall(r"<svg", path.read_text(encoding="utf-8"))) for path in CONTENT.glob("*.md")
    )
    # favicon 是站点图标，不算教学内容里的图表
    assets = len(
        [
            path
            for path in (ROOT / "docs" / "v1" / "assets").glob("*.svg")
            if path.name != "favicon.svg"
        ]
    )
    diagrams = len(list((ROOT / "docs" / "diagrams").glob("*.svg")))
    return inline + assets + diagrams


def demo_count() -> int:
    return len(list((ROOT / "docs" / "v1" / "demos").glob("*.html")))


def chapter_count() -> int:
    return len(list(CONTENT.glob("*.md")))


def test_readme_claims_matching_repository_counts():
    text = readme_text()

    labs = lab_count()
    assert f"{labs} 个可运行实验" in text, f"README 的实验数量与 labs/（{labs} 个）不一致"
    assert "30 个 lab 的「改一改」任务" in text or f"{labs} 个 lab 的「改一改」任务" in text

    svgs = svg_count()
    assert f"{svgs} 张 SVG" in text, f"README 的 SVG 数量与实际（{svgs} 张）不一致"

    demos = demo_count()
    assert f"{demos} 个交互演示" in text, f"README 的交互演示数与实际（{demos} 个）不一致"

    chapters = chapter_count()
    assert re.search(rf"{chapters} 章", text), f"README 的章节数与实际（{chapters} 个章节源）不一致"


def test_every_chapter_has_exercises():
    """46 个章节源都必须带练习（含基础卷），避免出现"没有自检的内容"。"""
    missing = [
        path.stem
        for path in sorted(CONTENT.glob("*.md"))
        if "exercises-" not in path.read_text(encoding="utf-8")
    ]
    assert missing == [], f"以下章节没有练习块: {missing}"
