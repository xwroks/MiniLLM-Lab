"""教程版面契约：左侧 270 不变，正文 840，右侧目录 240，窄屏隐藏目录。"""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SITE = ROOT / "docs" / "v1" / "site"


def test_chapter_page_has_toc_and_all_anchors_resolve():
    page = (SITE / "ch40.html").read_text(encoding="utf-8")
    assert 'class="v1-toc"' in page, "章节页缺少右侧目录"
    assert "本页目录" in page
    hrefs = re.findall(r'class="v1-toc-[^"]*" href="#([^"]+)"', page)
    assert len(hrefs) >= 5, f"目录条目太少: {hrefs}"
    ids = set(re.findall(r'id="([^"]+)"', page))
    assert set(hrefs) <= ids, f"目录锚点未落到 heading id: {sorted(set(hrefs) - ids)}"


def test_non_chapter_pages_have_no_toc():
    for name in ("index.html", "exercises.html", "search.html"):
        page = (SITE / name).read_text(encoding="utf-8")
        assert 'class="v1-toc"' not in page, f"{name} 不应出现章节目录"


def test_layout_widths_and_breakpoints():
    css = (ROOT / "docs" / "v1" / "v1.css").read_text(encoding="utf-8")
    sidebar = re.search(r"\.v1-sidebar\s*\{([^}]*)\}", css)
    assert sidebar and "width: 270px" in sidebar.group(1), "左侧栏宽度应保持 270px"
    assert ".v1-main-inner--toc { max-width: 1112px; }" in css
    assert ".v1-main-inner--toc .v1-content { max-width: 840px;" in css
    toc = re.search(r"\.v1-toc\s*\{([^}]*)\}", css)
    assert toc and "width: 240px" in toc.group(1), "右侧目录宽度应为 240px"
    assert "position: sticky" in toc.group(1)
    assert "@media (max-width: 1439px)" in css
