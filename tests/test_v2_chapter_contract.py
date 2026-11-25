"""V2 章节页面契约：章节锚点、标题定位与滚动记忆。"""

from __future__ import annotations

from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SITE = ROOT / "docs" / "v2" / "site"

NEW_OR_MODIFIED = (
    "ch0",
    "ch10b",
    "ch11",
    "ch17b",
    "ch18",
    "ch18b",
    "ch20",
    "ch21",
    "ch26",
    "ch28",
    "ch29",
    "ch33",
    "ch34",
    "ch35",
    "ch40",
    "ch41",
)


def test_new_or_modified_pages_follow_scroll_contract():
    for chapter_id in NEW_OR_MODIFIED:
        page = SITE / f"{chapter_id}.html"
        assert page.is_file(), f"缺少 V2 页面: {page.name}"
        text = page.read_text(encoding="utf-8")
        assert f'<section class="chapter" id="{chapter_id}">' in text, (
            f"{chapter_id} 缺少章节锚点 section#{chapter_id}"
        )
        assert '<div class="chapter-header">' in text, f"{chapter_id} 缺少 chapter-header"
        assert f'href="{chapter_id}.html#{chapter_id}"' in text, (
            f"{chapter_id} 侧栏没有指向自己的章节锚点"
        )
        assert f'class="active" data-chapter="{chapter_id}"' in text, (
            f"{chapter_id} 侧栏没有高亮当前章节"
        )
        for token in (
            "history.scrollRestoration",
            "function jump(hash)",
            "scrollKey = 'llm-lab-scroll:'",
            "restoreScroll()",
            "jump(target.hash)",
        ):
            assert token in text, f"{chapter_id} 缺少滚动契约代码: {token}"
