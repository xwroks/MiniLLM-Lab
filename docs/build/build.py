"""「从零构建 MiniLLM-Lab」课程的独立站点生成器（中文 + English）。

这门课程与 `docs/v1`（AI 教程）**完全独立**：

- 自己的内容目录 `docs/build/content/`（英文：`docs/build/content-en/`）
- 自己的构建脚本与输出 `docs/build/site/`（中文）与 `docs/build/site/en/`（英文）
- 不 import `docs/v1/build.py`，不读取教程的内容或模板
- 只共用仓库根目录的共享代码版号（`pyproject.toml`），保证版本一致

用法::

    uv run python docs\\build\\build.py
"""

from __future__ import annotations

import hashlib
import html
import re
import shutil
from pathlib import Path

import yaml
from markdown_it import MarkdownIt
from pygments import highlight
from pygments.formatters import HtmlFormatter
from pygments.lexers import get_lexer_by_name
from pygments.util import ClassNotFound

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
CONTENT = HERE / "content"
CONTENT_EN = HERE / "content-en"
OUT = HERE / "site"
STYLE = HERE / "style.css"
FAVICON = HERE / "favicon.svg"
# 教学插图与 V1 教程共用同一份图集（docs/diagrams/），构建时复制进站点。
DIAGRAMS = ROOT / "docs" / "diagrams"
# 英文课程与 V1 教程共用英文图集（docs/diagrams-en/，104 张），构建时复制进
# site/en/diagrams/；与中文课程复制 docs/diagrams/ 的做法对称。
DIAGRAMS_EN = ROOT / "docs" / "diagrams-en"
# 英文课程的 favicon（英文 aria-label 与注释），中文课程仍用 favicon.svg。
FAVICON_EN = HERE / "favicon-en.svg"
# 中英页面共用的语言切换脚本，原样复制到中文站点根与英文站点根。
LANG_SWITCH = ROOT / "docs" / "lang-switch.js"
VERSION_FILE = ROOT / "pyproject.toml"


def asset_digest(path: Path) -> str:
    return hashlib.md5(path.read_bytes()).hexdigest()[:10]


def versioned_asset(url: str, path: Path) -> str:
    """给 CSS/JS 加内容哈希，构建内容变化后浏览器不会继续用旧缓存。"""
    return f"{url}?v={asset_digest(path)}"


COURSE_TITLE = "从零构建 MiniLLM-Lab"
COURSE_SUBTITLE = "需求 · 设计 · 开发 · 测试 · 运行"
COURSE_TITLE_EN = "Building MiniLLM-Lab from Scratch"
COURSE_SUBTITLE_EN = "Needs · Design · Implementation · Testing · Operations"

MD = MarkdownIt("commonmark", {"html": True}).enable("table")

CODE_BLOCK = re.compile(r'<pre><code class="language-([A-Za-z0-9_+-]+)">(.*?)</code></pre>', re.S)
PLAIN_LANGUAGES = {"text", "plain", "output"}
HIGHLIGHTER = HtmlFormatter(nowrap=True)


def highlighted_code(language: str, code: str) -> str:
    """按围栏语言做语法着色；纯文本与未知语言保持转义后的原文。"""
    if language in PLAIN_LANGUAGES:
        return html.escape(code)
    try:
        lexer = get_lexer_by_name(language)
    except ClassNotFound:
        return html.escape(code)
    return highlight(code, lexer, HIGHLIGHTER).rstrip("\n")


def highlight_fences(rendered: str) -> str:
    """把 Markdown 渲染出的代码块替换为带 Pygments token 的版本。"""

    def replace(match: re.Match[str]) -> str:
        language = match.group(1)
        code = html.unescape(match.group(2))
        return (
            f'<pre><code class="language-{language}">'
            f"{highlighted_code(language, code)}</code></pre>"
        )

    return CODE_BLOCK.sub(replace, rendered)


def read_source(path: Path) -> tuple[dict, str]:
    text = path.read_text(encoding="utf-8")
    if not text.startswith("---\n"):
        raise ValueError(f"{path.name} 缺少 front matter")
    _, front, body = text.split("---", 2)
    meta = yaml.safe_load(front) or {}
    return meta, body.strip() + "\n"


def load_chapters(content_dir: Path = CONTENT) -> list[dict]:
    chapters: list[dict] = []
    for path in sorted(content_dir.glob("*.md")):
        meta, body = read_source(path)
        meta = dict(meta)
        meta["_body"] = body
        meta["_path"] = path
        chapters.append(meta)
    chapters.sort(key=lambda item: float(item["order"]))
    return chapters


def version() -> str:
    text = VERSION_FILE.read_text(encoding="utf-8")
    match = re.search(r'(?m)^version = "([^"]+)"', text)
    if not match:
        raise SystemExit("pyproject.toml 缺少 version 字段")
    return match.group(1)


def page_name(chapter: dict) -> str:
    return f"{chapter['id']}.html"


def rewrite_for_site(body: str) -> str:
    """内容源用仓库视角的 ../../diagrams/（docs/diagrams 是共享图集），产物用站点视角的 diagrams/。"""
    return body.replace('src="../../diagrams/', 'src="diagrams/')


# 页面脚本：中文版保留原有注释与按钮文案，英文版使用英文文案。
PAGE_SCRIPT_ZH = """// 关闭浏览器的滚动位置恢复；加载与同页点击都显式跳到章节锚点。
(function () {
  if ('scrollRestoration' in history) history.scrollRestoration = 'manual';
  function jump(hash) {
    var node = hash ? document.getElementById(hash.slice(1)) : null;
    var root = document.documentElement;
    var previous = root.style.scrollBehavior;
    root.style.scrollBehavior = 'auto';  // 临时关掉 smooth，保证跳转立即到位
    if (node) node.scrollIntoView(); else window.scrollTo(0, 0);
    root.style.scrollBehavior = previous;
  }
  window.__llmLabJump = jump;
  // 当前步骤对齐到吸顶课程头的下沿；滚到列表边界就停，不补空白。
  function alignActive() {
    var box = document.querySelector('.sidebar');
    var head = box && (box.querySelector('.sidebar-head') || box.querySelector('.brand'));
    var active = box && box.querySelector('li.active a');
    if (!box || !head || !active) return;
    var delta = active.getBoundingClientRect().top - head.getBoundingClientRect().bottom;
    box.scrollTop = Math.max(0, box.scrollTop + delta);
  }
  window.__llmLabAlignActive = alignActive;
  var scrollKey = 'llm-lab-build-scroll:' + location.pathname;
  var navEntry = performance.getEntriesByType ? performance.getEntriesByType('navigation')[0] : null;
  var isReload = navEntry ? navEntry.type === 'reload' : (performance.navigation && performance.navigation.type === 1);
  function readScroll() {
    try { return sessionStorage.getItem(scrollKey); } catch (e) { return null; }
  }
  function writeScroll() {
    try { sessionStorage.setItem(scrollKey, String(window.scrollY)); } catch (e) {}
  }
  function restoreScroll() {
    var saved = readScroll();
    if (saved === null) return false;
    var y = parseInt(saved, 10);
    if (!isFinite(y)) return false;
    var root = document.documentElement;
    var previous = root.style.scrollBehavior;
    root.style.scrollBehavior = 'auto';
    window.scrollTo(0, Math.max(0, y));
    root.style.scrollBehavior = previous;
    return true;
  }
  var saveTicking = false;
  window.addEventListener('scroll', function () {
    if (saveTicking) return;
    saveTicking = true;
    window.requestAnimationFrame(function () {
      writeScroll();
      saveTicking = false;
    });
  }, { passive: true });
  window.addEventListener('pagehide', writeScroll);
  if (isReload && readScroll() !== null) {
    restoreScroll();
  } else {
    jump(window.location.hash);
  }
  alignActive();
  window.addEventListener('load', function () {
    alignActive();
    if (isReload) restoreScroll();
  });
  // 点击当前章节的侧栏项不会触发导航，这里显式回到章节开头。
  document.querySelectorAll('.nav a').forEach(function (link) {
    link.addEventListener('click', function (event) {
      var target = new URL(link.href, location.href);
      if (target.pathname === location.pathname) {
        event.preventDefault();
        jump(target.hash);
        alignActive();
        history.replaceState(null, '', target.hash);
      }
    });
  });
})();
document.querySelectorAll('.content pre').forEach(function (block) {
  var button = document.createElement('button');
  button.className = 'copy';
  button.textContent = '复制';
  button.onclick = function () {
    navigator.clipboard.writeText(block.innerText).then(function () {
      button.textContent = '已复制';
      setTimeout(function () { button.textContent = '复制'; }, 1200);
    });
  };
  block.parentNode.insertBefore(button, block);
});"""

PAGE_SCRIPT_EN = """// Disable the browser's scroll restoration; explicit jumps handle loading and
// same-page clicks.
(function () {
  if ('scrollRestoration' in history) history.scrollRestoration = 'manual';
  function jump(hash) {
    var node = hash ? document.getElementById(hash.slice(1)) : null;
    var root = document.documentElement;
    var previous = root.style.scrollBehavior;
    root.style.scrollBehavior = 'auto';  // disable smooth scrolling briefly so the jump lands immediately
    if (node) node.scrollIntoView(); else window.scrollTo(0, 0);
    root.style.scrollBehavior = previous;
  }
  window.__llmLabJump = jump;
  // Align the active step with the bottom of the sticky course header; stop at the
  // list bounds without adding blank space.
  function alignActive() {
    var box = document.querySelector('.sidebar');
    var head = box && (box.querySelector('.sidebar-head') || box.querySelector('.brand'));
    var active = box && box.querySelector('li.active a');
    if (!box || !head || !active) return;
    var delta = active.getBoundingClientRect().top - head.getBoundingClientRect().bottom;
    box.scrollTop = Math.max(0, box.scrollTop + delta);
  }
  window.__llmLabAlignActive = alignActive;
  var scrollKey = 'llm-lab-build-scroll:' + location.pathname;
  var navEntry = performance.getEntriesByType ? performance.getEntriesByType('navigation')[0] : null;
  var isReload = navEntry ? navEntry.type === 'reload' : (performance.navigation && performance.navigation.type === 1);
  function readScroll() {
    try { return sessionStorage.getItem(scrollKey); } catch (e) { return null; }
  }
  function writeScroll() {
    try { sessionStorage.setItem(scrollKey, String(window.scrollY)); } catch (e) {}
  }
  function restoreScroll() {
    var saved = readScroll();
    if (saved === null) return false;
    var y = parseInt(saved, 10);
    if (!isFinite(y)) return false;
    var root = document.documentElement;
    var previous = root.style.scrollBehavior;
    root.style.scrollBehavior = 'auto';
    window.scrollTo(0, Math.max(0, y));
    root.style.scrollBehavior = previous;
    return true;
  }
  var saveTicking = false;
  window.addEventListener('scroll', function () {
    if (saveTicking) return;
    saveTicking = true;
    window.requestAnimationFrame(function () {
      writeScroll();
      saveTicking = false;
    });
  }, { passive: true });
  window.addEventListener('pagehide', writeScroll);
  if (isReload && readScroll() !== null) {
    restoreScroll();
  } else {
    jump(window.location.hash);
  }
  alignActive();
  window.addEventListener('load', function () {
    alignActive();
    if (isReload) restoreScroll();
  });
  // Clicking the current chapter in the sidebar does not navigate; explicitly
  // return to the chapter start.
  document.querySelectorAll('.nav a').forEach(function (link) {
    link.addEventListener('click', function (event) {
      var target = new URL(link.href, location.href);
      if (target.pathname === location.pathname) {
        event.preventDefault();
        jump(target.hash);
        alignActive();
        history.replaceState(null, '', target.hash);
      }
    });
  });
})();
document.querySelectorAll('.content pre').forEach(function (block) {
  var button = document.createElement('button');
  button.className = 'copy';
  button.textContent = 'Copy';
  button.onclick = function () {
    navigator.clipboard.writeText(block.innerText).then(function () {
      button.textContent = 'Copied';
      setTimeout(function () { button.textContent = 'Copy'; }, 1200);
    });
  };
  block.parentNode.insertBefore(button, block);
});"""

# 白天 / 夜晚主题：与 V1 教程站共用 localStorage["minillm-theme"] 与 ?theme= 参数。
THEME_INIT_SCRIPT = """(function () {
  var theme = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  try {
    var saved = localStorage.getItem('minillm-theme');
    if (saved === 'dark' || saved === 'light') theme = saved;
  } catch (e) {}
  try {
    var requested = new URLSearchParams(location.search).get('theme');
    if (requested === 'dark' || requested === 'light') theme = requested;
  } catch (e) {}
  document.documentElement.setAttribute('data-theme', theme);
})();"""

THEME_TOGGLE_SCRIPT = """(function () {
  var root = document.documentElement;
  var button = document.querySelector('.theme-toggle');
  if (!button) return;
  function apply(theme, persist) {
    root.setAttribute('data-theme', theme);
    if (persist) {
      try { localStorage.setItem('minillm-theme', theme); } catch (e) {}
    }
    var dark = theme === 'dark';
    var icon = button.querySelector('.theme-toggle-icon');
    var label = button.querySelector('.theme-toggle-label');
    if (icon) icon.textContent = dark ? '☀' : '☾';
    if (label) label.textContent = dark ? button.dataset.labelDark : button.dataset.labelLight;
    button.setAttribute('aria-pressed', dark ? 'true' : 'false');
    button.setAttribute('aria-label', dark ? button.dataset.ariaDark : button.dataset.ariaLight);
    button.title = dark ? button.dataset.titleDark : button.dataset.titleLight;
  }
  apply(root.getAttribute('data-theme') === 'dark' ? 'dark' : 'light', false);
  button.addEventListener('click', function () {
    var next = root.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
    apply(next, true);
    try {
      window.dispatchEvent(new CustomEvent('llmlab:themechange', { detail: { theme: next } }));
    } catch (e) {}
  });
})();"""


class Locale:
    """一个语言版本的输出配置；两个版本共享模板与构建流程。"""

    def __init__(self, **values: object) -> None:
        for key, value in values.items():
            setattr(self, key, value)


LOCALES: dict[str, Locale] = {
    "zh": Locale(
        code="zh",
        content=CONTENT,
        diagrams=DIAGRAMS,
        html_lang="zh-CN",
        course_title=COURSE_TITLE,
        course_subtitle=COURSE_SUBTITLE,
        home_title="课程首页",
        nav_home="课程首页",
        nav_start="从第 1 步开始",
        steps_summary="共 {count} 步 · 每步 {span} 分钟",
        footer_html=(
            '从零构建 MiniLLM-Lab · 配套 <a href="../../v1/site/index.html">AI 教程</a> 与 '
            '<a href="../../v1/site/glossary.html">术语词典</a> · '
            '<a href="https://github.com/xwroks/MiniLLM-Lab" target="_blank" rel="noopener noreferrer">'
            "开源主页：https://github.com/xwroks/MiniLLM-Lab</a>"
        ),
        objectives_label="本章目标",
        kicker_format="第 {id} 步 · {duration} 分钟",
        toc_step_format="第 {id} 步",
        index_kicker="从零构建 · 项目式课程",
        index_lead=(
            "不读一个现成的系统，而是从需求开始，一步一步把它写出来：\n"
            "  需求 → 架构 → Minimum Runnable → 数据 → 训练 → 恢复 → 评估 → 服务 → 控制面 → 发布。\n"
            "  每一步都有可运行的增量与 Acceptance Criteria。"
        ),
        index_note_html=(
            '这门课与 <a href="../../v1/site/index.html">AI 教程</a> 相互独立：\n'
            "  AI 教程讲「大模型怎么训练出来」，这门课讲「训练平台怎么造出来」。"
        ),
        switch_target="en",
        switch_prefix="en/",
        switch_lang="en",
        switch_label="English",
        switch_aria="切换到英文版",
        theme_label_light="深色",
        theme_label_dark="浅色",
        theme_aria_light="切换到深色主题",
        theme_aria_dark="切换到浅色主题",
        theme_title_light="切换到夜晚主题",
        theme_title_dark="切换到白天主题",
        script=PAGE_SCRIPT_ZH,
    ),
    "en": Locale(
        code="en",
        content=CONTENT_EN,
        diagrams=DIAGRAMS_EN,
        html_lang="en",
        course_title=COURSE_TITLE_EN,
        course_subtitle=COURSE_SUBTITLE_EN,
        home_title="Course home",
        nav_home="Course home",
        nav_start="Start with step 1",
        steps_summary="{count} steps · {span} min each",
        footer_html=(
            "Building MiniLLM-Lab from Scratch · companion "
            '<a href="../../../v1/site/en/index.html">AI tutorial</a> and '
            '<a href="../../../v1/site/en/glossary.html">Glossary</a> · '
            '<a href="https://github.com/xwroks/MiniLLM-Lab" target="_blank" rel="noopener noreferrer">'
            "Open-source home: https://github.com/xwroks/MiniLLM-Lab</a>"
        ),
        objectives_label="Chapter objectives",
        kicker_format="Step {id} · {duration} min",
        toc_step_format="Step {id}",
        index_kicker="Build from scratch · Project-based course",
        index_lead=(
            "Instead of reading a finished system, start from requirements and build it step by step:\n"
            "  needs → architecture → minimal runnable → data → training → recovery → evaluation → serving → control plane → release.\n"
            "  Every step has a runnable increment and acceptance criteria."
        ),
        index_note_html=(
            'This course is independent from the <a href="../../../v1/site/en/index.html">AI tutorial</a>:\n'
            "  the AI tutorial covers how large language models are trained, while this course covers how a training platform is built."
        ),
        switch_target="zh",
        switch_prefix="../",
        switch_lang="zh-CN",
        switch_label="中文",
        switch_aria="Switch to Chinese",
        theme_label_light="Dark",
        theme_label_dark="Light",
        theme_aria_light="Switch to dark theme",
        theme_aria_dark="Switch to light theme",
        theme_title_light="Switch to dark theme",
        theme_title_dark="Switch to light theme",
        script=PAGE_SCRIPT_EN,
    ),
}


def theme_toggle_html(cfg: Locale) -> str:
    return (
        f'<button class="theme-toggle" type="button" aria-label="{html.escape(cfg.theme_aria_light)}" '
        f'aria-pressed="false" title="{html.escape(cfg.theme_title_light)}" '
        f'data-label-light="{html.escape(cfg.theme_label_light)}" '
        f'data-label-dark="{html.escape(cfg.theme_label_dark)}" '
        f'data-aria-light="{html.escape(cfg.theme_aria_light)}" '
        f'data-aria-dark="{html.escape(cfg.theme_aria_dark)}" '
        f'data-title-light="{html.escape(cfg.theme_title_light)}" '
        f'data-title-dark="{html.escape(cfg.theme_title_dark)}">'
        f'<span class="theme-toggle-icon" aria-hidden="true">☾</span>'
        f'<span class="theme-toggle-label">{html.escape(cfg.theme_label_light)}</span></button>'
    )


def shell(
    title: str,
    chapters: list[dict],
    current: str | None,
    content: str,
    locale: str = "zh",
    page: str | None = None,
) -> str:
    cfg = LOCALES[locale]
    nav = []
    for chapter in chapters:
        active = ' class="active"' if chapter["id"] == current else ""
        nav.append(
            f'<li{active}><a href="{page_name(chapter)}#chapter-{chapter["id"]}">'
            f'<span class="num">{html.escape(str(chapter["id"]))}</span>'
            f'<span class="name">{html.escape(str(chapter["title"]))}</span>'
            f"</a></li>"
        )
    durations = [int(chapter.get("duration", 45)) for chapter in chapters]
    duration_span = f"{min(durations)}–{max(durations)}" if durations else "35–55"
    current_page = page or (f"{current}.html" if current else "index.html")
    switch_href = html.escape(cfg.switch_prefix + current_page)
    switch_aria = html.escape(cfg.switch_aria)
    steps_summary = cfg.steps_summary.format(count=len(chapters), span=duration_span)
    style_url = versioned_asset("style.css", STYLE)
    lang_switch_url = versioned_asset("lang-switch.js", LANG_SWITCH)
    return f"""<!DOCTYPE html>
<html lang="{cfg.html_lang}">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<script src="{lang_switch_url}"></script>
<script>
{THEME_INIT_SCRIPT}
</script>
<title>{html.escape(title)} · {html.escape(cfg.course_title)}</title>
<link rel="icon" href="favicon.svg" type="image/svg+xml">
<link rel="stylesheet" href="{style_url}">
</head>
<body>
<div class="layout">
<aside class="sidebar">
  <div class="sidebar-head">
    <a class="brand" href="index.html">
      <strong>{html.escape(cfg.course_title)}</strong>
      <span>{html.escape(cfg.course_subtitle)}</span>
      <em>v{html.escape(version())}</em>
    </a>
    <div class="lang-switch">
      {theme_toggle_html(cfg)}
      <a href="{switch_href}" data-lang-switch="{cfg.switch_target}" lang="{cfg.switch_lang}" hreflang="{cfg.switch_lang}" aria-label="{switch_aria}" title="{switch_aria}">{cfg.switch_label}</a>
    </div>
  </div>
  <ol class="nav">
  {"".join(nav)}
  </ol>
  <div class="nav-extra">
    <a href="index.html">{cfg.nav_home}</a>
    <a href="01.html#chapter-01">{cfg.nav_start}</a>
    <span>{steps_summary}</span>
  </div>
</aside>
<main class="content">
{content}
<footer class="foot">
  <span>{cfg.footer_html}</span>
</footer>
</main>
</div>
<script>
{cfg.script}
</script>
<script>
{THEME_TOGGLE_SCRIPT}
</script>
</body>
</html>
"""


def chapter_page(chapter: dict, chapters: list[dict], index: int, locale: str = "zh") -> str:
    cfg = LOCALES[locale]
    body = rewrite_for_site(highlight_fences(MD.render(chapter["_body"])))
    objectives = "".join(
        f"<li>{html.escape(str(item))}</li>" for item in chapter.get("objectives") or []
    )
    summary = ""
    if objectives:
        summary = (
            f'<div class="objectives"><strong>{html.escape(cfg.objectives_label)}</strong>'
            f"<ul>{objectives}</ul></div>"
        )

    previous = chapters[index - 1] if index > 0 else None
    following = chapters[index + 1] if index + 1 < len(chapters) else None
    pager = ['<nav class="pager">']
    if previous:
        pager.append(
            f'<a class="prev" href="{page_name(previous)}">← {html.escape(str(previous["title"]))}</a>'
        )
    else:
        pager.append("<span></span>")
    if following:
        pager.append(
            f'<a class="next" href="{page_name(following)}">{html.escape(str(following["title"]))} →</a>'
        )
    pager.append("</nav>")

    chapter_id = html.escape(str(chapter["id"]))
    kicker = cfg.kicker_format.format(id=chapter_id, duration=int(chapter.get("duration", 45)))
    content = (
        f'<div id="chapter-{chapter_id}">'
        f'<div class="kicker">{kicker}</div>'
        f"<h1>{html.escape(str(chapter['title']))}</h1>"
        f'<p class="subtitle">{html.escape(str(chapter.get("subtitle", "")))}</p>'
        f"{summary}<article>{body}</article>{''.join(pager)}</div>"
    )
    return shell(
        str(chapter["title"]),
        chapters,
        chapter["id"],
        content,
        locale=locale,
        page=page_name(chapter),
    )


def index_page(chapters: list[dict], locale: str = "zh") -> str:
    cfg = LOCALES[locale]
    items = []
    for chapter in chapters:
        chapter_id = html.escape(str(chapter["id"]))
        items.append(
            f'<li><a href="{page_name(chapter)}">'
            f'<span class="num">{cfg.toc_step_format.format(id=chapter_id)}</span>'
            f"<strong>{html.escape(str(chapter['title']))}</strong>"
            f'<span class="sub">{html.escape(str(chapter.get("subtitle", "")))}</span>'
            f"</a></li>"
        )
    content = f"""
<div class="hero">
  <div class="kicker">{cfg.index_kicker}</div>
  <h1>{html.escape(cfg.course_title)}</h1>
  <p class="lead">{cfg.index_lead}</p>
  <p class="note">{cfg.index_note_html}</p>
</div>
<ol class="toc">
{"".join(items)}
</ol>
"""
    return shell(cfg.home_title, chapters, None, content, locale=locale, page="index.html")


def sync_diagrams(source: Path, target: Path, *, required: bool = False) -> None:
    """把一份图集同步到输出目录；先删旧目录，避免残留过期插图。"""
    if not source.is_dir():
        if required:
            raise FileNotFoundError(f"缺少插图目录: {source}")
        return
    if target.is_dir():
        shutil.rmtree(target)
    shutil.copytree(source, target)


def write_locale(chapters: list[dict], out_dir: Path, locale: str) -> list[Path]:
    """写一个语言版本的全部页面，并清理该版本目录里过期的旧页面。"""
    out_dir.mkdir(parents=True, exist_ok=True)
    written: list[Path] = []
    for index, chapter in enumerate(chapters):
        path = out_dir / page_name(chapter)
        path.write_text(
            chapter_page(chapter, chapters, index, locale=locale),
            encoding="utf-8",
            newline="\n",
        )
        written.append(path)
    index_path = out_dir / "index.html"
    index_path.write_text(index_page(chapters, locale=locale), encoding="utf-8", newline="\n")
    written.append(index_path)
    keep = {path.name for path in written}
    for stale in out_dir.glob("*.html"):
        if stale.name not in keep:
            stale.unlink()
    return written


def build(out_dir: Path) -> list[Path]:
    """生成中英两个站点：中文在 `out_dir` 根，英文在 `out_dir/en`。

    返回中文站点顶层写入的页面路径（与单语版本保持一致）；英文页面的校验由
    调用方/测试直接检查 `out_dir/en`。
    """
    out_dir = Path(out_dir)
    zh_chapters = load_chapters(CONTENT)
    if not zh_chapters:
        raise ValueError("没有找到课程内容")
    en_chapters = load_chapters(CONTENT_EN)
    if not en_chapters:
        raise ValueError("没有找到英文课程内容")

    en_dir = out_dir / "en"
    out_dir.mkdir(parents=True, exist_ok=True)
    en_dir.mkdir(parents=True, exist_ok=True)

    for target, favicon in ((out_dir, FAVICON), (en_dir, FAVICON_EN)):
        shutil.copy2(STYLE, target / "style.css")
        shutil.copy2(favicon, target / "favicon.svg")
        shutil.copy2(LANG_SWITCH, target / "lang-switch.js")

    sync_diagrams(DIAGRAMS, out_dir / "diagrams")
    sync_diagrams(DIAGRAMS_EN, en_dir / "diagrams", required=True)

    written = write_locale(zh_chapters, out_dir, "zh")
    write_locale(en_chapters, en_dir, "en")
    return written


def main() -> None:
    written = build(OUT)
    print(f"generated {len(written)} files in {OUT} (v{version()})")
    print(f"generated {len(written)} files in {OUT / 'en'} (v{version()})")


if __name__ == "__main__":
    main()
