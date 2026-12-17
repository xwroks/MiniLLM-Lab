"""侧栏导航的静态回归：锚点、滚动恢复与选中项对齐不能被悄悄改掉。

行为层面（点击后是否真的滚到标题）需要浏览器；这里守住生成物里的关键结构，
至少保证“锚点 + scrollRestoration + 同页处理”三件事还在。
"""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SITE = ROOT / "docs" / "v1" / "site"
BUILD_SITE = ROOT / "docs" / "build" / "site"


def test_sidebar_has_anchor_and_scroll_guards():
    page = (SITE / "ch40.html").read_text(encoding="utf-8")
    assert 'href="ch40.html#ch40"' in page, "侧栏链接必须带章节锚点"
    assert 'id="ch40"' in page, "章节容器必须提供同名锚点"
    assert "scrollRestoration" in page, "必须关闭浏览器滚动位置恢复"
    assert "alignActive" in page, "必须把选中项对齐到品牌栏下沿"
    assert "markClippedGroups" in page, "必须隐藏被品牌栏截断的分组标题"
    assert "llm-lab-scroll" in page, "必须按页面保存正文滚动位置"
    assert "sessionStorage" in page, "滚动位置必须持久到刷新后"
    assert "isReload" in page, "只在刷新时恢复位置"
    assert "preventDefault" in page, "同页点击当前章节时必须显式处理"

    css = (ROOT / "docs" / "v1" / "tutorial.css").read_text(encoding="utf-8")
    brand_rule = re.search(r"\.tut-brand\s*\{([^}]*)\}", css)
    assert brand_rule, "缺少 .tut-brand 样式"
    assert "position: sticky" in brand_rule.group(1), "品牌栏必须吸顶"
    assert ".tut-group.is-clipped" in css, "缺少截断分组标题的隐藏样式"


def test_build_course_sidebar_has_anchor_and_scroll_guards():
    page = (BUILD_SITE / "03.html").read_text(encoding="utf-8")
    assert 'href="03.html#chapter-03"' in page, "工程课侧栏链接必须带步骤锚点"
    assert 'id="chapter-03"' in page, "工程课章节容器必须提供同名锚点"
    assert "scrollRestoration" in page, "必须关闭浏览器滚动位置恢复"
    assert "alignActive" in page, "必须把选中项对齐到品牌栏下沿"
    assert "llm-lab-build-scroll" in page, "工程课也必须保存滚动位置"
    assert "nav-extra" in page and "课程首页" in page, "工程课侧栏缺少课程资料区块"

    css = (ROOT / "docs" / "build" / "style.css").read_text(encoding="utf-8")
    brand_rule = re.search(r"\.brand\s*\{([^}]*)\}", css)
    assert brand_rule, "缺少 .brand 样式"
    assert "position: sticky" in brand_rule.group(1), "工程课品牌栏必须吸顶"
    assert ".nav-extra" in css, "缺少课程资料区块样式"
