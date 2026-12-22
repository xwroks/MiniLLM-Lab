"""「从零构建 MiniLLM-Lab」课程的质量门禁（与 docs/v1 的测试相互独立）。

检查四件事：

1. 每章 front matter 齐全，且有三条学习目标、一条可运行命令；
2. 每章都有「验收标准 / 常见错误 / 自检 / 练习」，练习带折叠答案；
3. 章内引用的示例脚本真实存在，并且能跑通（退出码 0）；
4. 已提交的 `docs/build/site/` 与内容源一致（防止忘了重建）。
"""

from __future__ import annotations

import re
import subprocess
import sys
from pathlib import Path

import pytest
import yaml

ROOT = Path(__file__).resolve().parents[1]
BUILD_DIR = ROOT / "docs" / "build"
CONTENT = BUILD_DIR / "content"
SITE = BUILD_DIR / "site"
EXAMPLES = BUILD_DIR / "examples"
MIN_PROSE = 1000

FENCED = re.compile(r"```.*?```", re.S)
HTML_TAG = re.compile(r"<[^>]+>")
WHITESPACE = re.compile(r"\s+")


def load_chapters() -> list[tuple[Path, dict, str]]:
    chapters = []
    for path in sorted(CONTENT.glob("*.md")):
        text = path.read_text(encoding="utf-8")
        assert text.startswith("---\n"), f"{path.name} 缺少 front matter"
        _, front, body = text.split("---", 2)
        chapters.append((path, yaml.safe_load(front) or {}, body))
    return chapters


def net_prose(body: str) -> str:
    text = FENCED.sub("", body)
    text = HTML_TAG.sub("", text)
    return WHITESPACE.sub("", text)


def section(body: str, heading: str) -> str:
    match = re.search(rf"(?m)^## {heading}\s*$(.*?)(?=^## |\Z)", body, re.S)
    return match.group(1) if match else ""


def test_course_has_chapters():
    assert len(load_chapters()) >= 4


@pytest.mark.parametrize("chapter", load_chapters(), ids=lambda item: item[0].stem)
def test_chapter_metadata(chapter):
    path, meta, body = chapter
    for field in ("id", "order", "title", "subtitle", "duration", "objectives", "commands"):
        assert field in meta, f"{path.name} 缺少 {field}"
    assert len(meta["objectives"]) >= 3, f"{path.name} 学习目标不足 3 条"
    assert meta["commands"], f"{path.name} 缺少可运行命令"
    assert int(meta["duration"]) > 0
    assert len(net_prose(body)) >= MIN_PROSE, (
        f"{path.name} 正文过薄：{len(net_prose(body))} < {MIN_PROSE}"
    )


@pytest.mark.parametrize("chapter", load_chapters(), ids=lambda item: item[0].stem)
def test_chapter_structure(chapter):
    path, _, body = chapter
    for heading in ("验收标准", "常见错误", "自检", "练习"):
        assert section(body, heading), f"{path.name} 缺少「{heading}」小节"

    errors = [line for line in section(body, "常见错误").splitlines() if line.startswith("- ")]
    assert len(errors) >= 3, f"{path.name} 常见错误不足 3 条"

    checks = [line for line in section(body, "自检").splitlines() if line.startswith("- [ ]")]
    assert len(checks) >= 3, f"{path.name} 自检项不足 3 条"

    exercises = section(body, "练习")
    questions = re.findall(r"(?m)^\d+\. ", exercises)
    assert len(questions) >= 3, f"{path.name} 练习不足 3 题"
    assert "<details>" in exercises, f"{path.name} 练习缺少折叠答案"


@pytest.mark.parametrize("chapter", load_chapters(), ids=lambda item: item[0].stem)
def test_example_exists(chapter):
    path, meta, _ = chapter
    example = meta.get("example")
    if not example:
        return
    assert (BUILD_DIR / example).is_file(), f"{path.name} 引用了不存在的示例: {example}"


def example_scripts() -> list[Path]:
    return sorted(EXAMPLES.glob("*.py"))


@pytest.mark.parametrize("script", example_scripts(), ids=lambda path: path.stem)
def test_example_runs(script: Path):
    completed = subprocess.run(
        [sys.executable, str(script)],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        timeout=120,
        env={**__import__("os").environ, "PYTHONIOENCODING": "utf-8"},
    )
    assert completed.returncode == 0, (
        f"{script.name} 运行失败:\n{completed.stdout}\n{completed.stderr}"
    )


def test_committed_site_is_current(tmp_path):
    import importlib.util

    spec = importlib.util.spec_from_file_location("build_course", BUILD_DIR / "build.py")
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)

    out = tmp_path / "site"
    module.build(out)

    expected = {path.name for path in out.iterdir() if path.is_file()}
    actual = {path.name for path in SITE.iterdir() if path.is_file()} if SITE.is_dir() else set()
    assert expected == actual, f"站点文件集合不一致：缺 {expected - actual}，多 {actual - expected}"
    assert "favicon.svg" in actual, "站点缺少 favicon"
    for name in sorted(expected):
        assert (out / name).read_text(encoding="utf-8") == (SITE / name).read_text(
            encoding="utf-8"
        ), f"{name} 与内容源不一致，请运行: uv run python docs/build/build.py"


def test_course_css_js_are_cache_busted():
    """课程站点每个页面的本地 CSS/JS 都带内容哈希，避免部署后残留旧缓存。"""
    pages = sorted((ROOT / "docs" / "build" / "site").glob("*.html"))
    pages += sorted((ROOT / "docs" / "build" / "site" / "en").glob("*.html"))
    assert pages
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


def test_course_is_independent_from_v1():
    """这门课的构建器不能 import v1 的构建器或内容源。"""
    source = (BUILD_DIR / "build.py").read_text(encoding="utf-8")
    imports = [
        line.strip()
        for line in source.splitlines()
        if line.strip().startswith(("import ", "from "))
    ]
    offenders = [line for line in imports if "docs.v1" in line or "v1/build" in line]
    assert offenders == [], f"构建器不应 import v1 教程构建器: {offenders}"
    for path in CONTENT.glob("*.md"):
        body = path.read_text(encoding="utf-8")
        assert "docs/v1/content" not in body, f"{path.name} 不应引用 v1 内容源"


def test_code_blocks_are_syntax_highlighted():
    """构建课程同样按围栏语言着色，text 保持纯文本。"""
    import importlib.util

    spec = importlib.util.spec_from_file_location("build_course_highlight", BUILD_DIR / "build.py")
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)

    python = module.highlight_fences(
        '<pre><code class="language-python">def add(a, b):\n    return a + b\n</code></pre>'
    )
    assert '<span class="k">def</span>' in python

    plain = module.highlight_fences(
        '<pre><code class="language-text">uv run python examples/x.py\n</code></pre>'
    )
    assert "<span" not in plain, "text 围栏不应被着色"

    css = (BUILD_DIR / "style.css").read_text(encoding="utf-8")
    for token in (".c1", ".k", ".s", ".nf", ".mi", ".o", ".nb"):
        assert f"article pre {token}" in css, f"缺少 token 配色: {token}"


def test_site_supports_day_night_theme():
    """工程课程站点的每一页都要有白天 / 夜晚主题初始化与切换按钮。"""
    css = (BUILD_DIR / "style.css").read_text(encoding="utf-8")
    for token in (
        'html[data-theme="dark"]',
        "--figure-bg:",
        "--diagram-filter:",
        "color-scheme: dark",
        ".theme-toggle",
        'article img[src$=".svg"]',
        "::-webkit-scrollbar",
        "scrollbar-width: thin",
    ):
        assert token in css, f"style.css 缺少主题契约: {token}"

    build_py = (BUILD_DIR / "build.py").read_text(encoding="utf-8")
    for token in ("minillm-theme", "theme-toggle", "llmlab:themechange"):
        assert token in build_py, f"build.py 缺少主题逻辑: {token}"

    pages = sorted(SITE.glob("*.html")) + sorted((SITE / "en").glob("*.html"))
    assert pages, "工程课程站点尚未生成"
    for page in pages:
        text = page.read_text(encoding="utf-8")
        assert "minillm-theme" in text, f"{page.name} 缺少主题初始化"
        assert 'class="theme-toggle"' in text, f"{page.name} 缺少主题切换按钮"
        assert "data-label-dark=" in text, f"{page.name} 缺少主题按钮文案"
        assert '<footer class="foot">' in text, f"{page.name} 缺少页脚"
        assert "https://github.com/xwroks/MiniLLM-Lab" in text, (
            f"{page.name} 页脚缺少开源主页链接"
        )


def test_english_course_mirrors_chapter_structure():
    """英文课程与中文课程章节一一对应，且每章的必备小节齐全。"""
    zh_chapters = {path.name: meta for path, meta, _ in load_chapters()}
    en_dir = BUILD_DIR / "content-en"
    en_files = sorted(en_dir.glob("*.md"))
    assert [path.name for path in en_files] == sorted(zh_chapters)
    for path in en_files:
        text = path.read_text(encoding="utf-8")
        assert text.startswith("---\n"), f"{path.name} 缺少 front matter"
        _, front, body = text.split("---", 2)
        meta = yaml.safe_load(front) or {}
        zh_meta = zh_chapters[path.name]
        for field in ("id", "order", "duration"):
            assert str(meta.get(field)) == str(zh_meta.get(field)), (
                f"{path.name} 的 {field} 与中文版不一致"
            )
        for field in ("title", "subtitle"):
            assert meta.get(field), f"{path.name} 缺少 {field}"
        assert len(meta.get("objectives") or []) >= 3, f"{path.name} 学习目标不足 3 条"
        assert meta.get("commands"), f"{path.name} 缺少可运行命令"
        assert len(net_prose(body)) >= MIN_PROSE, f"{path.name} 正文过薄"
        for heading in ("Acceptance criteria", "Common mistakes", "Self-check", "Exercises"):
            assert section(body, heading), f"{path.name} 缺少「{heading}」小节"
