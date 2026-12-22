"""V1 增量教程：构建、页面集合与站点一致性。"""

from __future__ import annotations

import importlib.util
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
BUILD_PATH = ROOT / "docs" / "v1" / "build.py"


def load_build():
    spec = importlib.util.spec_from_file_location("v1_build_tutorial", BUILD_PATH)
    module = importlib.util.module_from_spec(spec)
    assert spec.loader is not None
    spec.loader.exec_module(module)
    return module


def test_v1_chapter_count_and_order():
    build = load_build()
    chapters = build.load_sources(build.DEFAULT_CONTENT)
    assert len(chapters) == 49
    ids = [chapter["id"] for chapter in chapters]
    assert len(ids) == len(set(ids))
    assert [float(chapter["order"]) for chapter in chapters] == sorted(
        float(chapter["order"]) for chapter in chapters
    )
    assert {"ch17b", "ch18b"} <= set(ids)
    for chapter in chapters:
        for prereq in chapter.get("prereq") or []:
            assert prereq in ids, f"{chapter['id']} 引用了不存在的前置: {prereq}"
        for lab in chapter.get("labs") or []:
            assert (ROOT / lab).is_file(), f"{chapter['id']} 引用了不存在的 lab: {lab}"
        for experiment in chapter.get("experiments") or []:
            assert (ROOT / experiment).is_file(), (
                f"{chapter['id']} 引用了不存在的 experiment: {experiment}"
            )


def test_v1_chapter_numbers_are_sequential_digits():
    """V1 显示序号必须是 01–49 连续纯数字，不能出现 12B / 17B 这类字母后缀。"""
    build = load_build()
    chapters = build.load_sources(build.DEFAULT_CONTENT)
    assert [int(float(chapter["order"])) for chapter in chapters] == list(range(49))
    assert [str(chapter["number"]) for chapter in chapters] == [
        f"{index:02d}" for index in range(1, 50)
    ]
    assert chapters[-1]["id"] == "basics"
    assert chapters[-1]["number"] == "49"

    letter_ref = re.compile(r"第\s*\d+B\s*章|(?:图|表)\s*\d+B-")
    v1_docs = [*sorted((ROOT / "docs" / "v1" / "content").glob("*.md"))]
    v1_docs += sorted((ROOT / "docs" / "v1").glob("*.md"))
    for path in v1_docs:
        text = path.read_text(encoding="utf-8")
        match = letter_ref.search(text)
        assert not match, f"{path} 仍含字母章节序号: {match.group(0) if match else ''}"


def test_v1_build_pages_and_site_is_current(tmp_path):
    build = load_build()
    site = tmp_path / "site"
    written = build.build_site(out_dir=site)
    assert len(written) == 58
    for name in (
        "index.html",
        "exercises.html",
        "reference.html",
        "matrix.html",
        "checkpoints.html",
        "advanced.html",
        "search.html",
    ):
        assert (site / name).is_file(), f"缺少 {name}"
    index = (site / "index.html").read_text(encoding="utf-8")
    assert "从向量到语言模型" in index
    assert "授权协议" in index
    assert "BUSL-1.1" in index
    assert "授权协议：BUSL-1.1" in index
    assert "2030-12-02 起转 MIT" not in index
    footer_version = f"版本：{build.SITE_VERSION}"
    assert footer_version in index
    assert index.index("授权协议：BUSL-1.1") > index.index(footer_version)
    assert "data-theme" in index
    assert 'class="tut-theme-toggle"' in index
    assert "minillm-theme" in index

    committed = ROOT / "docs" / "v1" / "site"
    generated = {
        path.relative_to(site).as_posix(): path for path in site.rglob("*") if path.is_file()
    }
    existing = {
        path.relative_to(committed).as_posix(): path
        for path in committed.rglob("*")
        if path.is_file()
    }
    assert generated.keys() == existing.keys(), "v1 site 文件集合与构建结果不一致"
    for name, path in generated.items():
        assert path.read_bytes() == existing[name].read_bytes(), f"v1 site 过期: {name}"
    for page in site.glob("*.html"):
        text = page.read_text(encoding="utf-8")
        assert "minillm-theme" in text, f"{page.name} 缺少主题初始化"
        assert 'class="tut-theme-toggle"' in text, f"{page.name} 缺少主题切换按钮"
        assert 'class="tut-theme-toggle tut-theme-toggle-mobile"' in text, (
            f"{page.name} 缺少移动端主题切换按钮"
        )


def test_v1_has_reference_matrix_and_checkpoints(tmp_path):
    build = load_build()
    site = tmp_path / "site"
    build.build_site(out_dir=site)
    assert "速查手册" in (site / "reference.html").read_text(encoding="utf-8")
    assert "目标-练习矩阵" in (site / "matrix.html").read_text(encoding="utf-8")
    assert "学习关卡" in (site / "checkpoints.html").read_text(encoding="utf-8")


def _pager(text: str) -> str:
    match = re.search(r'<nav class="tut-pager">(.*?)</nav>', text, re.S)
    assert match, "页面缺少上一章/下一章分页"
    return match.group(1)


def test_basics_is_optional_appendix_outside_main_pager(tmp_path):
    """基础卷可达但不打断主线：它自己的分页不接第 48 章。"""
    build = load_build()
    site = tmp_path / "site"
    build.build_site(out_dir=site)
    basics = (site / "basics.html").read_text(encoding="utf-8")
    pager = _pager(basics)
    assert "可选附录" in pager
    assert "ch43.html" not in pager
    assert "index.html" in pager


def test_last_mainline_chapter_does_not_page_into_basics(tmp_path):
    """第 48 章「下一章」不能进入基础卷；基础卷只从侧栏进入。"""
    build = load_build()
    site = tmp_path / "site"
    build.build_site(out_dir=site)
    last = (site / "ch43.html").read_text(encoding="utf-8")
    pager = _pager(last)
    assert "basics.html" not in pager
    assert "exercises.html" in pager


def test_exercise_index_links_basics_to_its_exercise_anchor(tmp_path):
    build = load_build()
    site = tmp_path / "site"
    build.build_site(out_dir=site)
    exercises = (site / "exercises.html").read_text(encoding="utf-8")
    assert 'class="tut-card" href="basics.html#exercises-basics"' in exercises
    assert 'class="tut-card" href="basics.html#basic0"' not in exercises


def test_homepage_exposes_zero_base_paths_and_mobile_menu(tmp_path):
    """首页先回答“先读哪几章”，手机端目录不占满首屏。"""
    build = load_build()
    site = tmp_path / "site"
    build.build_site(out_dir=site)
    index = (site / "index.html").read_text(encoding="utf-8")
    assert "零基础先读哪几章" in index
    assert 'href="ch0.html"' in index
    assert 'href="ch18b.html"' in index
    assert 'href="ch34.html"' in index
    assert "31 章" in index and "6 章" in index and "10 章" in index
    assert 'class="tut-menu-btn"' in index
    assert 'id="tut-sidebar"' in index
    css = (ROOT / "docs" / "v1" / "tutorial.css").read_text(encoding="utf-8")
    assert ".tut-sidebar.is-open" in css
    assert "还没有项目代码" in (site / "ch1.html").read_text(encoding="utf-8")


def test_v1_theme_switch_covers_site_demos_and_charts():
    """白天/夜晚主题：站点、交互演示、图表运行时都必须共用同一套切换入口。"""
    theme_css = (ROOT / "docs" / "v1" / "theme.css").read_text(encoding="utf-8")
    tutorial_css = (ROOT / "docs" / "v1" / "tutorial.css").read_text(encoding="utf-8")
    chart_css = (ROOT / "docs" / "v1" / "charts" / "runtime.css").read_text(encoding="utf-8")
    build_py = BUILD_PATH.read_text(encoding="utf-8")
    for token in (
        'html[data-theme="dark"]',
        "--surface:",
        "--chart-bg:",
        "--diagram-filter:",
        "color-scheme: dark",
    ):
        assert token in theme_css, f"theme.css 缺少主题契约: {token}"
    assert ".tut-theme-toggle" in tutorial_css
    assert "var(--chart-bg)" in chart_css
    assert "llmlab:themechange" in build_py

    demo_css = (ROOT / "docs" / "v1" / "demos" / "demo.css").read_text(encoding="utf-8")
    assert 'html[data-theme="dark"]' in demo_css
    assert "color-scheme: dark" in demo_css
    for name in ("theme.css", "demos/demo.css"):
        text = (ROOT / "docs" / "v1" / name).read_text(encoding="utf-8")
        assert "::-webkit-scrollbar" in text, f"{name} 缺少统一滚动条样式"
        assert "scrollbar-width: thin" in text, f"{name} 缺少 Firefox 滚动条降级"
    for name in ("tutorial.css", "en/tutorial.css"):
        text = (ROOT / "docs" / "v1" / name).read_text(encoding="utf-8")
        sizes = [float(value) for value in re.findall(r"font-size:\s*([0-9.]+)px", text)]
        assert sizes and min(sizes) >= 11, f"{name} 存在小于 11px 的字号: {min(sizes)}"
    assert (ROOT / "docs" / "v1" / "demos" / "theme.js").is_file()
    for path in sorted((ROOT / "docs" / "v1" / "demos").glob("*.html")):
        text = path.read_text(encoding="utf-8")
        assert 'src="theme.js"' in text, f"{path.name} 未引入演示主题切换"


def test_v1_chapters_have_four_learning_levels():
    """每章必须声明数学/代码负担、视觉下限与练习下限。"""
    build = load_build()
    chapters = build.load_sources(build.DEFAULT_CONTENT)
    assert len(chapters) == 49
    for chapter in chapters:
        assert 0 <= chapter["math_level"] <= 3, chapter["id"]
        assert 0 <= chapter["code_level"] <= 3, chapter["id"]
        assert chapter["visual_min"] >= 3, chapter["id"]
        assert chapter["practice_min"] >= 1, chapter["id"]


def test_v1_chapter_pages_have_learning_scaffolds(tmp_path):
    """章节页要有前置提示、概念解释、本章地图与错题诊断。"""
    build = load_build()
    site = tmp_path / "site"
    build.build_site(out_dir=site)
    for chapter in build.load_sources(build.DEFAULT_CONTENT):
        text = (site / build.page_name(chapter)).read_text(encoding="utf-8")
        if chapter.get("prereq"):
            assert 'class="prereq-check"' in text, chapter["id"]
        else:
            assert 'class="prereq-check"' not in text, chapter["id"]
        assert 'class="math-translator"' in text, chapter["id"]
        translator = text.split('class="math-translator"', 1)[1].split("</section>", 1)[0]
        assert "<strong>概念解释</strong>" in translator, chapter["id"]
        for label in ("它在问", "先说人话", "举个例子", "严格说", "对应知识卡"):
            assert label in translator, (chapter["id"], label)
        assert translator.count("<details open>") == 3, chapter["id"]
        assert "<details>" not in translator, chapter["id"]
        assert 'class="chapter-map"' in text, chapter["id"]
        assert 'class="chapter-map-body"' in text, chapter["id"]
        assert f'id="card-{chapter["id"]}-1"' in text, chapter["id"]
        if chapter["_has_exercises"]:
            assert 'class="exercise-diagnosis"' in text, chapter["id"]

    for page in site.glob("*.html"):
        text = page.read_text(encoding="utf-8")
        assert "数学翻译器" not in text, f"{page.name} 仍含旧标签"
        if 'class="math-translator"' in text:
            assert "<strong>概念解释</strong>" in text, f"{page.name} 未使用概念解释标题"


def test_every_v1_page_has_repository_footer(tmp_path):
    """V1 中英文所有生成页面与交互演示都要有开源主页入口。"""
    build = load_build()
    site = tmp_path / "site"
    build.build_site(out_dir=site)
    pages = sorted(site.glob("*.html")) + sorted((site / "en").glob("*.html"))
    assert len(pages) == 112
    repo_url = "https://github.com/xwroks/MiniLLM-Lab"
    for page in pages:
        text = page.read_text(encoding="utf-8")
        assert '<footer class="footer">' in text, f"{page.name} 缺少页脚"
        assert repo_url in text, f"{page.name} 页脚缺少开源主页链接"
        assert 'rel="noopener noreferrer"' in text, f"{page.name} 外链缺少安全属性"
    for page in sorted(site.glob("demos/*.html")) + sorted((site / "en" / "demos").glob("*.html")):
        text = page.read_text(encoding="utf-8")
        assert '<footer class="demo-footer">' in text, f"{page.name} 缺少演示页页脚"
        assert repo_url in text, f"{page.name} 演示页页脚缺少开源主页链接"
    for name in ("demos/demo.css", "en/demos/demo.css"):
        css = (site / name).read_text(encoding="utf-8")
        assert ".demo-footer" in css, f"{name} 缺少演示页页脚样式"


def test_v1_css_js_are_cache_busted(tmp_path):
    """所有生成的 V1 页面与演示页的本地 CSS/JS 都必须带内容哈希，避免旧缓存。"""
    build = load_build()
    site = tmp_path / "site"
    build.build_site(out_dir=site)
    pages = (
        sorted(site.glob("*.html"))
        + sorted((site / "en").glob("*.html"))
        + sorted((site / "demos").glob("*.html"))
        + sorted((site / "en" / "demos").glob("*.html"))
    )
    for page in pages:
        text = page.read_text(encoding="utf-8")
        refs = re.findall(r'<link[^>]+href="([^"]+)"', text)
        refs += re.findall(r'<script[^>]+src="([^"]+)"', text)
        for ref in refs:
            base = ref.split("?", 1)[0]
            if base.startswith(("http://", "https://", "#")) or not base.endswith(
                (".css", ".js")
            ):
                continue
            assert "?v=" in ref, f"{page.name} 的 {ref} 缺少内容哈希"
            assert (page.parent / base).resolve().is_file(), f"{page.name} 引用不存在: {base}"


def test_ch1_has_25_minutes_and_eight_error_rows(tmp_path):
    build = load_build()
    site = tmp_path / "site"
    build.build_site(out_dir=site)
    text = (site / "ch1.html").read_text(encoding="utf-8")
    assert "第一次跑通全流程" in text
    assert "⏱ 25 分钟" in text
    assert "8 种失败" in text
    assert text.count("<tr>") >= 9  # 1 行表头 + 8 行诊断
    assert "can't open file 'quickstart.py'" in text
    assert "Permission denied" in text
