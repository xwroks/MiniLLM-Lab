"""教程版面契约：左侧 270，正文 1024（窄屏容器 1072 含 24 padding），不显示右侧目录。"""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SITE = ROOT / "docs" / "v1" / "site"


def test_chapter_page_has_no_right_toc():
    page = (SITE / "ch40.html").read_text(encoding="utf-8")
    assert "tut-toc" not in page, "章节页不应出现右侧目录"
    assert "tut-main-inner" not in page, "章节页应保持原来的 main 结构"


def test_layout_widths_match_previous_design():
    css = (ROOT / "docs" / "v1" / "tutorial.css").read_text(encoding="utf-8")
    sidebar = re.search(r"\.tut-sidebar\s*\{([^}]*)\}", css)
    assert sidebar and "width: 270px" in sidebar.group(1), "左侧栏宽度应保持 270px"
    content = re.search(r"\.tut-content\s*\{([^}]*)\}", css)
    assert content, "缺少 .tut-content 样式"
    assert "max-width: 1024px" in content.group(1), "正文区应固定 1024px"
    assert "padding: 42px 0 90px" in content.group(1), "1920 下左右不再额外占宽"
    assert "max-width: 1072px" in css, "窄屏容器应为 1024 + 24×2 padding"
    assert "padding-left: 24px" in css and "padding-right: 24px" in css
    assert "tut-toc" not in css, "不应保留右侧目录样式"
    assert "max-width: 1439px" not in css, "不应保留目录断点"
