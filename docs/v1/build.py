"""MiniLLM-Lab v1 tutorial generator (incremental V1, bilingual).

Single content source per locale:
- Chinese: docs/v1/content/*.md, plus docs/v1/{reference,checkpoints,advanced}.md
- English: docs/v1/content-en/*.md, plus docs/v1/{reference,checkpoints,advanced}.en.md

Outputs:
- docs/v1/site/*.html    Chinese tutorial at the site root (existing URLs)
- docs/v1/site/en/*.html English tutorial, self-contained under en/
- docs/v1/site/index.html
- docs/v1/site/exercises.html

Content sources use YAML front matter plus a body; bodies may contain controlled
HTML fragments (charts, collapsible answers). Code blocks use fenced syntax; the
generator adds language labels and copy buttons. Every generated page carries a
language switch that shares the ``llm-lab.lang`` preference contract implemented
by docs/lang-switch.js.
"""

from __future__ import annotations

import argparse
import hashlib
import html
import json
import re
import shutil
from pathlib import Path

import yaml
from markdown_it import MarkdownIt
from pygments import highlight
from pygments.formatters import HtmlFormatter
from pygments.lexers import get_lexer_by_name
from pygments.util import ClassNotFound

BASE_DIR = Path(__file__).resolve().parent
ROOT = BASE_DIR.parents[1]

# Chinese sources (the original single-language layout).
DEFAULT_CONTENT = BASE_DIR / "content"
REFERENCE = BASE_DIR / "reference.md"
GLOSSARY_DATA = BASE_DIR / "data" / "glossary.json"
CHECKPOINTS = BASE_DIR / "checkpoints.md"
ADVANCED = BASE_DIR / "advanced.md"
DEFAULT_OUT = BASE_DIR / "site"
THEME = BASE_DIR / "theme.css"
LAYOUT = BASE_DIR / "tutorial.css"
DIAGRAM_ANIM = BASE_DIR / "diagram-anim.css"
DEMOS = BASE_DIR / "demos"
ASSETS = BASE_DIR / "assets"
# Teaching diagrams referenced by chapters (`docs/diagrams/*.svg`). The whole
# directory is copied into site/ at build time so `docs/v1/site/` is a complete
# site that can be copied or deployed on its own.
DIAGRAMS = BASE_DIR / "diagrams"
# Shared three.js (used by interactive demos and the chart runtime); copied to
# site/vendor/ at build time.
VENDOR = BASE_DIR / "vendor"
# Chart runtime, chart modules, and data snapshots; copied into site/charts/.
CHARTS = BASE_DIR / "charts"

# English sources. Chapter sources sit next to the Chinese `content/` directory
# (same depth) so their relative links (`../site/demos/...`, `../../data-guide.md`)
# keep resolving; the remaining assets live under docs/v1/en/.
EN_CONTENT = BASE_DIR / "content-en"
EN_SOURCE = BASE_DIR / "en"
EN_REFERENCE = BASE_DIR / "reference.en.md"
EN_CHECKPOINTS = BASE_DIR / "checkpoints.en.md"
EN_ADVANCED = BASE_DIR / "advanced.en.md"
EN_THEME = EN_SOURCE / "theme.css"
EN_LAYOUT = EN_SOURCE / "tutorial.css"
EN_DIAGRAM_ANIM = EN_SOURCE / "diagram-anim.css"
EN_DEMOS = EN_SOURCE / "demos"
EN_ASSETS = EN_SOURCE / "assets"
# English teaching diagrams are the canonical English sibling of
# docs/diagrams/ (same 104 basenames); copied into site/en/diagrams/.
EN_DIAGRAMS = ROOT / "docs" / "diagrams-en"
EN_CHARTS = EN_SOURCE / "charts"
EN_OUT_NAME = "en"

# Shared language-switch helper (kept byte-identical in both generated roots).
LANG_SWITCH_SCRIPT = ROOT / "docs" / "lang-switch.js"

# The site version lives in the VERSION file in this directory; compute and bump
# it before every change (see bump_version.py).
VERSION_FILE = BASE_DIR / "VERSION"
SITE_VERSION = VERSION_FILE.read_text(encoding="utf-8").strip()
if not re.fullmatch(r"\d+\.\d+\.\d+", SITE_VERSION):
    raise ValueError(f"{VERSION_FILE}: 版本号必须是 X.Y.Z，实际为 {SITE_VERSION!r}")
CODE_VERSION_FILE = ROOT / "pyproject.toml"
CODE_VERSION_MATCH = re.search(
    r'(?m)^version = "([^"]+)"', CODE_VERSION_FILE.read_text(encoding="utf-8")
)
if not CODE_VERSION_MATCH:
    raise ValueError("pyproject.toml 缺少 project.version")
CODE_VERSION = CODE_VERSION_MATCH.group(1)
# 所有教程页面的统一页脚：开源项目主页（中英文与交互演示共用）。
REPO_URL = "https://github.com/xwroks/MiniLLM-Lab"
MD = MarkdownIt("commonmark", {"html": True}).enable("table")


def asset_digest(path: Path) -> str:
    """Return a short content hash used to bust browser caches per build."""
    return hashlib.md5(path.read_bytes()).hexdigest()[:10]


def versioned_asset(url: str, path: Path) -> str:
    """Append ``?v=<content-hash>`` so changed CSS/JS never hits stale cache."""
    return f"{url}?v={asset_digest(path)}"


def text_digest(text: str) -> str:
    return hashlib.md5(text.encode("utf-8")).hexdigest()[:10]


LOCALE_SOURCES: dict[str, dict[str, Path]] = {
    "zh": {
        "content": DEFAULT_CONTENT,
        "reference": REFERENCE,
        "checkpoints": CHECKPOINTS,
        "advanced": ADVANCED,
        "theme": THEME,
        "layout": LAYOUT,
        "diagram_anim": DIAGRAM_ANIM,
        "demos": DEMOS,
        "assets": ASSETS,
        "diagrams": DIAGRAMS,
        "vendor": VENDOR,
        "charts": CHARTS,
    },
    "en": {
        "content": EN_CONTENT,
        "reference": EN_REFERENCE,
        "checkpoints": EN_CHECKPOINTS,
        "advanced": EN_ADVANCED,
        "theme": EN_THEME,
        "layout": EN_LAYOUT,
        "diagram_anim": EN_DIAGRAM_ANIM,
        "demos": EN_DEMOS,
        "assets": EN_ASSETS,
        "diagrams": EN_DIAGRAMS,
        "vendor": VENDOR,  # Three.js is shared with the Chinese edition.
        "charts": EN_CHARTS,
    },
}

# Localized chrome shared by the page shell and sidebar. The English strings
# mirror MiniLLM-Lab-EN/docs/v1/build.py; the Chinese strings are the original
# V1 wording.
L10N = {
    "zh": {
        "html_lang": "zh-CN",
        "site_title": "MiniLLM-Lab 教程",
        "version_line": f'<span class="tut-version-line">教程版：{SITE_VERSION} · 代码版：{CODE_VERSION}</span>',
        "footer_html": (
            "<span>MiniLLM-Lab · V1 教程</span>"
            f'<span>开源主页：<a href="{REPO_URL}" target="_blank" rel="noopener noreferrer">{REPO_URL}</a></span>'
        ),
        "menu_label": "☰ 目录",
        "copy_done": "已复制",
        "label_when_dark": "浅色",
        "label_when_light": "深色",
        "aria_when_dark": "切换到浅色主题",
        "aria_when_light": "切换到深色主题",
        "title_initial": "切换白天 / 夜晚主题",
        "title_when_dark": "切换到白天主题",
        "title_when_light": "切换到夜晚主题",
        "comments": {
            "theme_init": "  // 在样式表之前定主题，避免首屏先闪一下浅色再切到深色。",
            "scroll_restore": "// 关闭浏览器的滚动位置恢复；加载与同页点击都显式跳到章节锚点。",
            "smooth_off": "    root.style.scrollBehavior = 'auto';  // 临时关掉 smooth，保证跳转立即到位",
            "align_active": "  // 当前章节对齐到吸顶品牌栏的下沿；滚到列表边界就停，不补空白。",
            "mark_clipped": "  // 被吸顶品牌栏截断的分组标题只露出一半，直接隐藏，避免半截字。",
            "click_current": "  // 点击当前章节的侧栏项不会触发导航，这里显式回到章节开头。",
        },
        "sidebar": {
            "close_aria": "关闭目录",
            "brand_title": "返回教程首页",
            "brand_strong": "MiniLLM-Lab 系统",
            "brand_tagline": "零基础 AI 大模型开发学习教程",
            "brand_edition": "V1 教程版",
            "brand_author": "作者：彭涛",
            "tools_group": "练习与工具",
            "tools": (
                ("search.html", "⌕ 搜索教程"),
                ("glossary.html", "❖ 术语词典"),
                ("exercises.html", "✎ 章节练习索引"),
                ("reference.html", "⌘ 速查手册"),
                ("matrix.html", "▦ 目标-练习矩阵"),
                ("checkpoints.html", "◇ 学习关卡"),
                ("advanced.html", "◇ 选修专题"),
            ),
        },
    },
    "en": {
        "html_lang": "en",
        "site_title": "MiniLLM-Lab",
        "version_line": f'<span class="tut-version-line">Tutorial v{SITE_VERSION} · Code v{CODE_VERSION}</span>',
        "footer_html": (
            "<span>MiniLLM-Lab · V1 Tutorial</span>"
            f'<span>Open-source home: <a href="{REPO_URL}" target="_blank" rel="noopener noreferrer">{REPO_URL}</a></span>'
        ),
        "menu_label": "☰ Contents",
        "copy_done": "Copied",
        "label_when_dark": "Light",
        "label_when_light": "Dark",
        "aria_when_dark": "Switch to light theme",
        "aria_when_light": "Switch to dark theme",
        "title_initial": "Switch between light and dark themes",
        "title_when_dark": "Switch to light theme",
        "title_when_light": "Switch to dark theme",
        "comments": {
            "theme_init": "  // Set the theme before the stylesheets load so the first paint does not flash\n  // light before switching to dark.",
            "scroll_restore": "// Disable the browser's scroll restoration; explicit jumps handle loading and\n// same-page clicks.",
            "smooth_off": "    root.style.scrollBehavior = 'auto';  // disable smooth scrolling briefly so the jump lands immediately",
            "align_active": "  // Align the active chapter with the bottom of the sticky brand bar; stop at\n  // the list bounds without adding blank space.",
            "mark_clipped": "  // Group headings clipped by the sticky brand bar show only half a line; hide\n  // them to avoid partial text.",
            "click_current": "  // Clicking the current chapter in the sidebar does not navigate; explicitly\n  // return to the chapter start.",
        },
        "sidebar": {
            "close_aria": "Close table of contents",
            "brand_title": "Back to tutorial home",
            "brand_strong": "MiniLLM-Lab",
            "brand_tagline": "AI large language model development tutorial for beginners",
            "brand_edition": "V1 Tutorial",
            "brand_author": "Author: Peng Tao",
            "tools_group": "Practice &amp; tools",
            "tools": (
                ("search.html", "⌕ Search tutorial"),
                ("glossary.html", "❖ Glossary"),
                ("exercises.html", "✎ Chapter exercise index"),
                ("reference.html", "⌘ Quick reference"),
                ("matrix.html", "▦ Objective–exercise matrix"),
                ("checkpoints.html", "◇ Checkpoints"),
                ("advanced.html", "◇ Elective topics"),
            ),
        },
    },
}

# Language switch contract (shared with docs/lang-switch.js and the console):
# Chinese pages live at the site root, English pages under en/, and each page
# links to its counterpart in the other locale.
LANG_SWITCH = {
    "zh": {
        "target": "en",
        "prefix": "en/",
        "label": "English",
        "aria": "切换到英文版",
        "title": "切换到英文版",
        "lang": "en",
    },
    "en": {
        "target": "zh",
        "prefix": "../",
        "label": "中文",
        "aria": "Switch to Chinese",
        "title": "Switch to Chinese",
        "lang": "zh-CN",
    },
}


def version_line(locale: str = "zh") -> str:
    """Sidebar/home version label; tutorial version and shared code version are separate."""
    return L10N[locale]["version_line"]


def _default_page(current: str | None, active_page: str | None) -> str:
    if active_page:
        return active_page
    if current:
        return "basics.html" if current == "basics" else f"{current}.html"
    return "index.html"


def lang_switch_anchor(page: str, locale: str, mobile: bool = False) -> str:
    """Visible, accessible switch link to the same page in the other locale."""
    cfg = LANG_SWITCH[locale]
    classes = "tut-lang-switch tut-lang-switch-mobile" if mobile else "tut-lang-switch"
    return (
        f'<a class="{classes}" href="{cfg["prefix"]}{page}" '
        f'data-lang-switch="{cfg["target"]}" aria-label="{cfg["aria"]}" '
        f'title="{cfg["title"]}" lang="{cfg["lang"]}">{cfg["label"]}</a>'
    )


def alternate_links_html(page: str, locale: str) -> str:
    """hreflang alternates for the same page in both locales."""
    if locale == "en":
        zh_href, en_href = f"../{page}", page
    else:
        zh_href, en_href = page, f"en/{page}"
    return (
        f'<link rel="alternate" hreflang="zh-CN" href="{zh_href}">\n'
        f'<link rel="alternate" hreflang="en" href="{en_href}">\n'
        f'<link rel="alternate" hreflang="x-default" href="{zh_href}">'
    )


def theme_toggle_html(locale: str, mobile: bool = False) -> str:
    t = L10N[locale]
    classes = "tut-theme-toggle tut-theme-toggle-mobile" if mobile else "tut-theme-toggle"
    return (
        f'<button class="{classes}" type="button" aria-label="{t["aria_when_light"]}" '
        f'aria-pressed="false" title="{t["title_initial"]}">'
        '<span class="tut-theme-toggle-icon" aria-hidden="true">☾</span>'
        f'<span class="tut-theme-toggle-label">{t["label_when_light"]}</span></button>'
    )


PLAIN_LANGUAGES = {"", "text", "plain", "output"}
HIGHLIGHTER = HtmlFormatter(nowrap=True)


def highlighted_code(language: str, code: str) -> str:
    """Syntax-highlight code according to the fenced language; plain text and unknown languages keep the escaped original text."""
    if language in PLAIN_LANGUAGES:
        return html.escape(code)
    try:
        lexer = get_lexer_by_name(language)
    except ClassNotFound:
        return html.escape(code)
    return highlight(code, lexer, HIGHLIGHTER).rstrip("\n")


def code_card(language: str, code: str, locale: str = "zh") -> str:
    # The original builder reuses the module-level name CODE_LABELS for the
    # code-level labels after defining the fence labels, so non-numeric fence
    # languages render uppercased in the shipped sites. Keep that output stable.
    label = language.upper() or ("Text" if locale == "en" else "文本")
    copy_label = "Copy" if locale == "en" else "复制"
    return (
        '<div class="code-block">\n'
        f'<div class="code-header"><span class="code-lang">{label}</span>'
        f'<button class="copy-btn">{copy_label}</button></div>\n'
        f'<pre><code class="language-{language}">{highlighted_code(language, code)}</code></pre>\n'
        "</div>"
    )


def render_fence(renderer, tokens, idx, options, env):
    """Render a fenced code block as a card with a language label and copy button."""
    token = tokens[idx]
    language = token.info.strip().split()[0] if token.info.strip() else "text"
    locale = "en" if isinstance(env, dict) and env.get("locale") == "en" else "zh"
    return code_card(language, token.content, locale)


MD.add_render_rule("fence", render_fence)

FENCE_IN_HTML = re.compile(
    r"^[ \t]*```([A-Za-z0-9_+-]*)[ \t]*\n(.*?)\n[ \t]*```[ \t]*$",
    re.S | re.M,
)
INLINE_CODE = re.compile(r"`([^`\n]+)`")
PRE_BLOCK = re.compile(r"<pre\b.*?</pre>", re.S | re.I)


def render_inline_code(block: str) -> str:
    """Convert inline backticks inside HTML blocks to <code>; code inside <pre> stays untouched."""
    parts: list[str] = []
    cursor = 0
    for match in PRE_BLOCK.finditer(block):
        parts.append(INLINE_CODE.sub(r"<code>\1</code>", block[cursor : match.start()]))
        parts.append(match.group(0))
        cursor = match.end()
    parts.append(INLINE_CODE.sub(r"<code>\1</code>", block[cursor:]))
    return "".join(parts)


def render_markdown(body: str, locale: str = "zh") -> str:
    """Render Markdown; also supports fences and inline code written inside HTML containers.

    Markdown HTML blocks pass through verbatim, so fences and backticks inside
    <div class="..."> or <details> are not parsed. Before rendering, replace
    fences with code cards and convert inline backticks to <code>.
    """
    tokens = MD.parse(body)
    for token in tokens:
        if token.type != "html_block":
            continue
        if "```" in token.content:
            token.content = FENCE_IN_HTML.sub(
                lambda match: code_card(match.group(1) or "text", match.group(2), locale),
                token.content,
            )
        if "`" in token.content:
            token.content = render_inline_code(token.content)
    return MD.renderer.render(tokens, MD.options, {"locale": locale})


def read_source(path: Path, locale: str = "zh") -> tuple[dict, str]:
    text = path.read_text(encoding="utf-8")
    if not text.startswith("---"):
        if locale == "en":
            raise ValueError(f"{path}: missing YAML front matter")
        raise ValueError(f"{path}: 缺少 YAML front matter")
    _, front, body = text.split("---", 2)
    meta = yaml.safe_load(front) or {}
    for key in (
        "id",
        "order",
        "number",
        "section",
        "title",
        "nav_title",
        "subtitle",
        "level",
        "path",
        "duration",
        "prereq",
        "math_level",
        "code_level",
        "visual_min",
        "practice_min",
    ):
        if key not in meta:
            if locale == "en":
                raise ValueError(f"{path}: front matter is missing {key}")
            raise ValueError(f"{path}: front matter 缺少 {key}")
    for key, low, high in (
        ("math_level", 0, 3),
        ("code_level", 0, 3),
        ("visual_min", 3, 12),
        ("practice_min", 1, 12),
    ):
        try:
            value = int(meta[key])
        except (TypeError, ValueError) as exc:
            if locale == "en":
                raise ValueError(f"{path}: {key} must be an integer") from exc
            raise ValueError(f"{path}: {key} 必须是整数") from exc
        if not low <= value <= high:
            if locale == "en":
                raise ValueError(f"{path}: {key}={value} is out of range {low}–{high}")
            raise ValueError(f"{path}: {key}={value} 超出范围 {low}–{high}")
        meta[key] = value
    return meta, body.lstrip("\n")


def load_sources(content_dir: Path, locale: str = "zh") -> list[dict]:
    chapters = []
    for path in sorted(content_dir.glob("*.md")):
        meta, body = read_source(path, locale=locale)
        meta = dict(meta)
        meta["_path"] = path
        meta["_body"] = body
        meta["_has_exercises"] = bool(re.search(r'id="exercises-', body)) or bool(
            re.search(r'id="basic\d+"', body)
        )
        chapters.append(meta)
    chapters.sort(key=lambda item: (float(item["order"]), item["id"]))
    return chapters


def page_name(chapter: dict) -> str:
    return "basics.html" if chapter["id"] == "basics" else f"{chapter['id']}.html"


def rewrite_for_site(body: str, locale: str = "zh") -> str:
    body = body.replace('src="site/assets/', 'src="assets/')
    body = body.replace('href="../site/demos/', 'href="demos/')
    body = body.replace('href="site/demos/', 'href="demos/')
    body = body.replace('href="../site/glossary.html', 'href="glossary.html')
    body = body.replace('href="site/glossary.html', 'href="glossary.html')
    body = body.replace('href="../site/en/glossary.html', 'href="glossary.html')
    body = body.replace('href="site/en/glossary.html', 'href="glossary.html')
    body = body.replace('src="../diagrams/', 'src="diagrams/')
    body = body.replace('href="../diagrams/', 'href="diagrams/')
    # Static fallback path for chart mount points: the runtime resolves them from
    # the site root, so strip the ../ prefix here too.
    body = body.replace('data-fallback="../diagrams/', 'data-fallback="diagrams/')
    if locale == "en":
        # English pages live one level deeper (site/en/), so links that escape
        # the site root need one more ../ (e.g. docs/data-guide.md).
        body = body.replace('href="../../', 'href="../../../')
        body = body.replace('src="../../', 'src="../../../')
    return body


def sidebar(
    chapters: list[dict],
    current: str | None = None,
    active_page: str | None = None,
    locale: str = "zh",
    page: str | None = None,
) -> str:
    t = L10N[locale]["sidebar"]
    page = page or _default_page(current, active_page)
    parts = [
        '<aside class="tut-sidebar" id="tut-sidebar">',
        f'<button class="tut-sidebar-close" type="button" aria-label="{t["close_aria"]}">×</button>',
        (
            f'<div class="tut-brand"><a href="index.html" title="{t["brand_title"]}">'
            f"<strong>{t['brand_strong']}</strong><span>{t['brand_tagline']}</span>"
            f"<span>{t['brand_edition']}</span><span>{t['brand_author']}</span>"
            f"{version_line(locale)}</a>{theme_toggle_html(locale)}"
            f"{lang_switch_anchor(page, locale)}</div>"
        ),
        '<nav class="tut-nav">',
    ]
    last_section = None
    for chapter in chapters:
        section = str(chapter["section"])
        if section != last_section:
            if last_section is not None:
                parts.append("</div>")
            parts.append(f'<div class="tut-group">{html.escape(section)}</div><div>')
            last_section = section
        active = ' class="active"' if chapter["id"] == current else ""
        anchor = "basic0" if chapter["id"] == "basics" else chapter["id"]
        parts.append(
            f'<a{active} data-chapter="{chapter["id"]}" href="{page_name(chapter)}#{anchor}">'
            f'<span class="tut-num">{html.escape(str(chapter["number"]))}</span>'
            f"{html.escape(str(chapter.get('nav_title') or chapter['title']))}</a>"
        )
    if last_section is not None:
        parts.append("</div>")
    parts.append(f'<div class="tut-group">{t["tools_group"]}</div><div>')
    for href, label in t["tools"]:
        active = ' class="active" aria-current="page"' if href == active_page else ""
        parts.append(f'<a{active} data-page="{href}" href="{href}">{label}</a>')
    parts += ["</div>", "</nav>", "</aside>"]
    return "\n".join(parts)


def page_shell(
    title: str,
    chapters: list[dict],
    current: str | None,
    content: str,
    has_charts: bool = False,
    active_page: str | None = None,
    locale: str = "zh",
    page: str | None = None,
) -> str:
    t = L10N[locale]
    c = t["comments"]
    sources = LOCALE_SOURCES[locale]
    current_attr = html.escape(current or "")
    page = page or _default_page(current, active_page)
    # Content-hashed asset URLs: a deployed CSS/JS change gets a new URL, so a
    # browser's heuristic cache can never keep an old stylesheet against new HTML.
    lang_switch_url = versioned_asset("lang-switch.js", LANG_SWITCH_SCRIPT)
    theme_url = versioned_asset("theme.css", sources["theme"])
    tutorial_url = versioned_asset("tutorial.css", sources["layout"])
    diagram_url = versioned_asset("diagram-anim.css", sources["diagram_anim"])
    chart_css_url = versioned_asset("charts/runtime.css", sources["charts"] / "runtime.css")
    three_url = versioned_asset("vendor/three.min.js", sources["vendor"] / "three.min.js")
    chart_js_url = versioned_asset("charts/runtime.js", sources["charts"] / "runtime.js")
    # Load the chart runtime only on pages that contain charts: three.js is about
    # 600 KB and should not slow down chapters without charts.
    chart_head = f'<link rel="stylesheet" href="{chart_css_url}">' if has_charts else ""
    chart_scripts = ""
    if has_charts:
        chart_scripts = (
            f'\n<script src="{three_url}"></script>\n<script src="{chart_js_url}"></script>'
        )
    return f"""<!DOCTYPE html>
<html lang="{t["html_lang"]}">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{html.escape(title)} · {t["site_title"]}</title>
{alternate_links_html(page, locale)}
<script src="{lang_switch_url}"></script>
<script>
(function () {{
{c["theme_init"]}
  var theme = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  try {{
    var saved = localStorage.getItem('minillm-theme');
    if (saved === 'dark' || saved === 'light') theme = saved;
  }} catch (e) {{}}
  var requested = new URLSearchParams(location.search).get('theme');
  if (requested === 'dark' || requested === 'light') theme = requested;
  document.documentElement.setAttribute('data-theme', theme);
}})();
</script>
<link rel="icon" href="assets/favicon.svg" type="image/svg+xml">
<link rel="stylesheet" href="{theme_url}">
<link rel="stylesheet" href="{tutorial_url}">
<link rel="stylesheet" href="{diagram_url}">
{chart_head}
</head>
<body data-chapter="{current_attr}">
<div class="tut-layout">
{sidebar(chapters, current, active_page, locale=locale, page=page)}
<button class="tut-menu-btn" type="button" aria-controls="tut-sidebar" aria-expanded="false">{t["menu_label"]}</button>
{theme_toggle_html(locale, mobile=True)}
{lang_switch_anchor(page, locale, mobile=True)}
<main class="tut-main">
<div class="tut-content">
{content}
<footer class="footer">{t["footer_html"]}</footer>
</div>
</main>
</div>
<script>
{c["scroll_restore"]}
(function () {{
  if ('scrollRestoration' in history) history.scrollRestoration = 'manual';
  function jump(hash) {{
    var node = hash ? document.getElementById(hash.slice(1)) : null;
    var root = document.documentElement;
    var previous = root.style.scrollBehavior;
{c["smooth_off"]}
    if (node) node.scrollIntoView(); else window.scrollTo(0, 0);
    root.style.scrollBehavior = previous;
  }}
  window.__llmLabJump = jump;
{c["align_active"]}
  function alignActive() {{
    var box = document.querySelector('.tut-sidebar');
    var brand = box && box.querySelector('.tut-brand');
    var active = box && box.querySelector('a.active');
    if (!box || !brand || !active) return;
    var delta = active.getBoundingClientRect().top - brand.getBoundingClientRect().bottom;
    box.scrollTop = Math.max(0, box.scrollTop + delta);
  }}
  window.__llmLabAlignActive = alignActive;
{c["mark_clipped"]}
  function markClippedGroups() {{
    var sidebarBox = document.querySelector('.tut-sidebar');
    var brand = sidebarBox && sidebarBox.querySelector('.tut-brand');
    if (!sidebarBox || !brand) return;
    var limit = brand.getBoundingClientRect().bottom;
    sidebarBox.querySelectorAll('.tut-group').forEach(function (group) {{
      var rect = group.getBoundingClientRect();
      group.classList.toggle('is-clipped', rect.top < limit && rect.bottom > limit);
    }});
  }}
  var scrollTicking = false;
  var sidebarBox = document.querySelector('.tut-sidebar');
  if (sidebarBox) {{
    sidebarBox.addEventListener('scroll', function () {{
      if (scrollTicking) return;
      scrollTicking = true;
      window.requestAnimationFrame(function () {{
        markClippedGroups();
        scrollTicking = false;
      }});
    }});
  }}
  var scrollKey = 'llm-lab-scroll:' + location.pathname;
  var menuBtn = document.querySelector('.tut-menu-btn');
  var closeBtn = document.querySelector('.tut-sidebar-close');
  function setMenu(open) {{
    if (!sidebarBox || !menuBtn) return;
    sidebarBox.classList.toggle('is-open', open);
    menuBtn.setAttribute('aria-expanded', open ? 'true' : 'false');
  }}
  if (menuBtn) {{
    menuBtn.addEventListener('click', function () {{
      setMenu(!sidebarBox.classList.contains('is-open'));
    }});
  }}
  if (closeBtn) closeBtn.addEventListener('click', function () {{ setMenu(false); }});
  document.querySelectorAll('.tut-nav a').forEach(function (link) {{
    link.addEventListener('click', function () {{ setMenu(false); }});
  }});
  document.addEventListener('keydown', function (event) {{
    if (event.key === 'Escape') setMenu(false);
  }});
  var navEntry = performance.getEntriesByType ? performance.getEntriesByType('navigation')[0] : null;
  var isReload = navEntry ? navEntry.type === 'reload' : (performance.navigation && performance.navigation.type === 1);
  function readScroll() {{
    try {{ return sessionStorage.getItem(scrollKey); }} catch (e) {{ return null; }}
  }}
  function writeScroll() {{
    try {{ sessionStorage.setItem(scrollKey, String(window.scrollY)); }} catch (e) {{}}
  }}
  function restoreScroll() {{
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
  }}
  var saveTicking = false;
  window.addEventListener('scroll', function () {{
    if (saveTicking) return;
    saveTicking = true;
    window.requestAnimationFrame(function () {{
      writeScroll();
      saveTicking = false;
    }});
  }}, {{ passive: true }});
  window.addEventListener('pagehide', writeScroll);
  if (isReload && readScroll() !== null) {{
    restoreScroll();
  }} else {{
    jump(window.location.hash);
  }}
  alignActive();
  markClippedGroups();
  window.addEventListener('load', function () {{
    alignActive();
    markClippedGroups();
    if (isReload) restoreScroll();
  }});
{c["click_current"]}
  document.querySelectorAll('.tut-nav a[data-chapter]').forEach(function (link) {{
    link.addEventListener('click', function (event) {{
      var target = new URL(link.href, location.href);
      if (target.pathname === location.pathname) {{
        event.preventDefault();
        jump(target.hash);
        alignActive();
        history.replaceState(null, '', target.hash);
      }}
    }});
  }});
}})();
document.querySelectorAll('.copy-btn').forEach(function (button) {{
  button.addEventListener('click', function () {{
    var pre = button.closest('.code-block')?.querySelector('pre');
    if (!pre) return;
    navigator.clipboard.writeText(pre.innerText).then(function () {{
      var old = button.textContent;
      button.textContent = '{t["copy_done"]}';
      setTimeout(function () {{ button.textContent = old; }}, 1200);
    }});
  }});
}});
(function () {{
  var key = 'llm-lab-v1-progress';
  var visited = [];
  try {{ visited = JSON.parse(localStorage.getItem(key) || '[]'); }} catch (e) {{ visited = []; }}
  var current = document.body.dataset.chapter;
  if (current && visited.indexOf(current) < 0) {{
    visited.push(current);
    try {{ localStorage.setItem(key, JSON.stringify(visited)); }} catch (e) {{}}
  }}
  document.querySelectorAll('.tut-nav a[data-chapter]').forEach(function (link) {{
    if (visited.indexOf(link.dataset.chapter) >= 0) link.classList.add('visited');
  }});
}})();
(function () {{
  var root = document.documentElement;
  var buttons = Array.prototype.slice.call(document.querySelectorAll('.tut-theme-toggle'));
  if (!buttons.length) return;
  function syncThemeButtons() {{
    var dark = root.getAttribute('data-theme') === 'dark';
    buttons.forEach(function (button) {{
      var icon = button.querySelector('.tut-theme-toggle-icon');
      var label = button.querySelector('.tut-theme-toggle-label');
      if (icon) icon.textContent = dark ? '☀' : '☾';
      if (label) label.textContent = dark ? '{t["label_when_dark"]}' : '{t["label_when_light"]}';
      button.setAttribute('aria-pressed', dark ? 'true' : 'false');
      button.setAttribute('aria-label', dark ? '{t["aria_when_dark"]}' : '{t["aria_when_light"]}');
      button.title = dark ? '{t["title_when_dark"]}' : '{t["title_when_light"]}';
    }});
  }}
  buttons.forEach(function (button) {{
    button.addEventListener('click', function () {{
      var next = root.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
      root.setAttribute('data-theme', next);
      try {{ localStorage.setItem('minillm-theme', next); }} catch (e) {{}}
      syncThemeButtons();
      window.dispatchEvent(new CustomEvent('llmlab:themechange', {{ detail: {{ theme: next }} }}));
    }});
  }});
  syncThemeButtons();
}})();
</script>
{chart_scripts}
</body>
</html>
"""


def plain_text(value: str) -> str:
    value = re.sub(r"<[^>]+>", " ", value)
    value = html.unescape(value)
    return re.sub(r"\s+", " ", value).strip()


def exercise_questions(chapter: dict) -> list[str]:
    """Extract question text (without answers) from the chapter's HTML exercise block."""
    body = chapter["_body"]
    match = re.search(r'id="exercises-[^"]+">(.*?)<details>', body, re.S)
    if not match:
        return []
    return [plain_text(item).strip() for item in re.findall("<li>(.*?)</li>", match.group(1), re.S)]


def objective_exercises(chapter: dict) -> list[list[int]]:
    """Return the manually reviewed objective → exercise number mapping from front matter."""
    raw = chapter.get("objective_exercises") or []
    mapping: list[list[int]] = []
    for entry in raw:
        if isinstance(entry, (int, str)):
            mapping.append([int(entry)])
            continue
        mapping.append([int(item) for item in entry])
    return mapping


def validate_objective_exercises(chapters: list[dict], locale: str = "zh") -> None:
    """Validate the objective–exercise mapping: equal lengths, non-empty objectives, and references that point to real exercises."""
    for chapter in chapters:
        objectives = list(chapter.get("objectives") or [])
        questions = exercise_questions(chapter)
        mapping = objective_exercises(chapter)
        if len(mapping) != len(objectives):
            if locale == "en":
                raise ValueError(
                    f"{chapter['id']} has {len(mapping)} objective_exercises entries "
                    f"but {len(objectives)} objectives"
                )
            raise ValueError(
                f"{chapter['id']} 的 objective_exercises 长度 {len(mapping)} "
                f"与 objectives 数量 {len(objectives)} 不一致"
            )
        for index, refs in enumerate(mapping):
            if not refs:
                if locale == "en":
                    raise ValueError(
                        f"{chapter['id']} objective {index + 1} has no mapped exercise"
                    )
                raise ValueError(f"{chapter['id']} 第 {index + 1} 条目标没有映射练习")
            for number in refs:
                if number < 1 or number > len(questions):
                    if locale == "en":
                        raise ValueError(
                            f"{chapter['id']} objective {index + 1} maps to exercise {number}, "
                            f"which does not exist (the chapter has {len(questions)} exercises)"
                        )
                    raise ValueError(
                        f"{chapter['id']} 第 {index + 1} 条目标映射了不存在的练习 {number}"
                        f"（本章共 {len(questions)} 道）"
                    )


def matrix_page(chapters: list[dict], locale: str = "zh") -> str:
    """Build the objective–exercise matrix using only manually reviewed front-matter mappings."""
    rows = []
    objective_total = 0
    exercise_total = 0
    for chapter in chapters:
        objectives = [str(item) for item in (chapter.get("objectives") or [])]
        questions = exercise_questions(chapter)
        mapping = objective_exercises(chapter)
        objective_total += len(objectives)
        exercise_total += len(questions)
        anchor = f"exercises-{chapter['id']}"
        link = f'<a href="{page_name(chapter)}#{anchor}">{html.escape(str(chapter["number"]))} · {html.escape(str(chapter["title"]))}</a>'
        for index, objective in enumerate(objectives):
            refs = mapping[index] if index < len(mapping) else []
            if refs:
                parts = []
                for number in refs:
                    question = questions[number - 1] if number - 1 < len(questions) else ""
                    display = question[:72] + ("…" if len(question) > 72 else "")
                    word = "Exercise" if locale == "en" else "练习"
                    parts.append(
                        f'<a href="{page_name(chapter)}#{anchor}">{word} {number}</a> '
                        f"{html.escape(display)}"
                    )
                practice = "<br>".join(parts)
            elif locale == "en":
                practice = (
                    '<span class="tut-note">No dedicated exercise yet '
                    "(see the other exercises in this chapter)</span>"
                )
            else:
                practice = '<span class="tut-note">暂无单独对应练习（见本章其余练习）</span>'
            rows.append(
                f"<tr><td>{link}</td><td>{html.escape(objective)}</td><td>{practice}</td></tr>"
            )
    if locale == "en":
        content = (
            '<div class="tut-hero">'
            '<div class="tut-kicker">OBJECTIVE MATRIX</div>'
            "<h1>Objective–exercise matrix</h1>"
            f"<p>Manually reviewed front-matter mappings for each chapter; {len(chapters)} chapters, "
            f"{objective_total} objectives, and {exercise_total} exercises in total. "
            "The last exercise is usually a runnable task.</p>"
            "</div>"
            '<div class="table-wrap"><table class="matrix-table"><thead><tr><th>Chapter</th>'
            "<th>Learning objective</th><th>Mapped exercise</th></tr></thead><tbody>"
            + "".join(rows)
            + "</tbody></table></div>"
            '<p class="tut-note">The mappings record manually reviewed relationships and do not '
            "replace reading the chapters; semantic coverage is still checked by chapter review "
            "and the pytest quality gate.</p>"
        )
        return page_shell(
            "Objective–exercise matrix",
            chapters,
            None,
            content,
            active_page="matrix.html",
            locale="en",
            page="matrix.html",
        )
    content = (
        '<div class="tut-hero">'
        '<div class="tut-kicker">OBJECTIVE MATRIX</div>'
        "<h1>目标-练习矩阵</h1>"
        f"<p>按每章 front matter 的人工审定映射展示；共 {len(chapters)} 章、"
        f"{objective_total} 条目标、{exercise_total} 道练习。最后一道练习通常是可运行任务。</p>"
        "</div>"
        '<div class="table-wrap"><table class="matrix-table"><thead><tr><th>章节</th><th>学习目标</th><th>对应练习</th></tr></thead><tbody>'
        + "".join(rows)
        + "</tbody></table></div>"
        '<p class="tut-note">映射引用的是人工审定关系，不替代正文审阅；语义覆盖仍由章节审读与 pytest 质量门槛共同检查。</p>'
    )
    return page_shell("目标-练习矩阵", chapters, None, content, active_page="matrix.html")


# Level labels shown in chapter metadata; the original Chinese wording stays
# untouched and the English wording matches the English edition.
MATH_LEVEL_LABELS = {
    "zh": {0: "生活直觉", 1: "四则与百分比", 2: "坐标、向量、矩阵", 3: "梯度、概率、矩阵运算"},
    "en": {
        0: "Life intuition",
        1: "Arithmetic & percentages",
        2: "Coordinates, vectors, matrices",
        3: "Gradients, probability, matrix math",
    },
}
CODE_LEVEL_LABELS = {
    "zh": {0: "不写代码", 1: "复制命令", 2: "读改 Python", 3: "读多文件工程代码"},
    "en": {
        0: "No code",
        1: "Copy commands",
        2: "Read/edit Python",
        3: "Read multi-file engineering code",
    },
}


def chapter_meta(chapter: dict, lookup: dict[str, dict], locale: str = "zh") -> str:
    parts = [f'<span class="tut-badge">{html.escape(str(chapter["level"]))}</span>']
    path_label = chapter.get("path")
    if path_label:
        parts.append(f'<span class="tut-path">{html.escape(str(path_label))}</span>')
    if "math_level" in chapter:
        level = int(chapter["math_level"])
        if locale == "en":
            parts.append(
                f'<span class="tut-level" title="Math: {MATH_LEVEL_LABELS["en"][level]}">'
                f"Math L{level}</span>"
            )
        else:
            parts.append(
                f'<span class="tut-level" title="数学：{MATH_LEVEL_LABELS["zh"][level]}">'
                f"数学 L{level}</span>"
            )
    if "code_level" in chapter:
        level = int(chapter["code_level"])
        if locale == "en":
            parts.append(
                f'<span class="tut-level" title="Code: {CODE_LEVEL_LABELS["en"][level]}">'
                f"Code L{level}</span>"
            )
        else:
            parts.append(
                f'<span class="tut-level" title="代码：{CODE_LEVEL_LABELS["zh"][level]}">'
                f"代码 L{level}</span>"
            )
    if locale == "en":
        parts.append(f"<span>⏱ {int(chapter['duration'])} min</span>")
    else:
        parts.append(f"<span>⏱ {int(chapter['duration'])} 分钟</span>")
    prereq = chapter.get("prereq") or []
    if prereq:
        separator = ", " if locale == "en" else "、"
        links = separator.join(
            f'<a href="{page_name(lookup[item])}">{html.escape(str(lookup[item]["title"]))}</a>'
            for item in prereq
            if item in lookup
        )
        if links:
            prefix = "Prerequisites: " if locale == "en" else "前置："
            parts.append(f"<span>{prefix}{links}</span>")
    return '<div class="chapter-meta">' + "".join(parts) + "</div>"


def objectives_block(chapter: dict, locale: str = "zh") -> str:
    objectives = chapter.get("objectives") or []
    if not objectives:
        return ""
    items = "".join(f"<li>{html.escape(str(item))}</li>" for item in objectives)
    title = "Chapter objectives" if locale == "en" else "本章目标"
    return f'<div class="chapter-objectives"><strong>{title}</strong><ul>{items}</ul></div>'


def chapter_body(chapter: dict, locale: str = "zh") -> str:
    body = chapter["_body"]
    if chapter.get("format") == "markdown":
        body = render_markdown(body, locale=locale)
    return body


CARD_PATTERNS = {
    "zh": (
        re.compile(r"^### 卡 (\d+)：(.+?)\n(.*?)(?=^### 卡 |^## |\Z)", re.S | re.M),
        re.compile(r"^- \*\*(.+?)\*\*：(.+?)$", re.M),
    ),
    "en": (
        re.compile(r"^### Card (\d+):[ \t]*(.+?)\n(.*?)(?=^### Card |^## |\Z)", re.S | re.M),
        re.compile(r"^- \*\*(.+?)\*\*:[ \t]*(.+?)$", re.M),
    ),
}
HEADING_IDS = {
    "zh": {
        "本章知识卡": "knowledge-cards",
        "本章术语卡": "term-cards",
        "常见错误": "common-errors",
        "自检": "self-check",
        "总结": "summary",
    },
    "en": {
        "Knowledge Cards": "knowledge-cards",
        "Terminology Cards": "term-cards",
        "Common Mistakes": "common-errors",
        "Self-Check": "self-check",
        "Summary": "summary",
    },
}


def inline_md(value: str) -> str:
    """Render one line of a card explanation as inline HTML, preserving code and emphasis."""
    return MD.renderInline(value.strip()).strip()


def chapter_cards(chapter: dict, locale: str = "zh") -> list[dict]:
    card_block, card_field = CARD_PATTERNS[locale]
    cards = []
    for match in card_block.finditer(chapter["_body"]):
        fields = {
            label.strip(): value.strip() for label, value in card_field.findall(match.group(3))
        }
        cards.append(
            {"number": int(match.group(1)), "title": match.group(2).strip(), "fields": fields}
        )
    return cards


def card_anchor(chapter: dict, number: int) -> str:
    return f"card-{chapter['id']}-{number}"


def add_heading_anchors(rendered: str, locale: str = "zh") -> str:
    for heading, slug in HEADING_IDS[locale].items():
        rendered = rendered.replace(f"<h2>{heading}</h2>", f'<h2 id="{slug}">{heading}</h2>')
        # A heading directly after a raw HTML block (no blank line in between)
        # is swallowed into that block by the Markdown parser and left as a
        # literal "## Heading" line. Promote it so its anchor exists (some
        # chapters link to #common-errors) and the heading renders properly.
        rendered = re.sub(
            rf"(?m)^## {re.escape(heading)}[ \t]*$",
            f'<h2 id="{slug}">{heading}</h2>',
            rendered,
        )
    return rendered


def add_card_anchors(rendered: str, chapter: dict, locale: str = "zh") -> str:
    def replace(match: re.Match[str]) -> str:
        number = int(match.group(1))
        if locale == "en":
            return f'<h3 id="{card_anchor(chapter, number)}">Card {number}: {match.group(2)}</h3>'
        return f'<h3 id="{card_anchor(chapter, number)}">卡 {number}：{match.group(2)}</h3>'

    if locale == "en":
        return re.sub(r"<h3>Card (\d+):[ \t]*(.*?)</h3>", replace, rendered, flags=re.S)
    return re.sub(r"<h3>卡 (\d+)：(.*?)</h3>", replace, rendered, flags=re.S)


def chapter_map(chapter: dict, locale: str = "zh") -> str:
    cards = chapter_cards(chapter, locale=locale)
    if not cards:
        return ""
    top = "basic0" if chapter["id"] == "basics" else chapter["id"]
    links = "".join(
        f'<li><a href="#{card_anchor(chapter, card["number"])}">'
        + ("Card " if locale == "en" else "卡 ")
        + f"{card['number']} · {html.escape(card['title'])}</a></li>"
        for card in cards
    )
    if locale == "en":
        return (
            '<aside class="chapter-map" aria-label="Chapter map">'
            '<div class="chapter-map-title">Chapter map</div>'
            f'<div class="chapter-map-body"><span>{len(cards)} knowledge cards, read in order</span>'
            f'<ol class="chapter-map-list">{links}</ol>'
            f'<a class="chapter-map-top" href="#{top}">Back to chapter start</a></div>'
            "</aside>"
        )
    return (
        '<aside class="chapter-map" aria-label="本章地图">'
        '<div class="chapter-map-title">本章地图</div>'
        f'<div class="chapter-map-body"><span>{len(cards)} 张知识卡，按顺序读</span>'
        f'<ol class="chapter-map-list">{links}</ol>'
        f'<a class="chapter-map-top" href="#{top}">回本章开头</a></div>'
        "</aside>"
    )


# Stable chapter-id → Basics-volume lesson anchors for the English edition
# (English titles cannot be matched by the Chinese keyword rules below).
BASICS_ANCHORS = {
    "ch0": "basic0",
    "ch1": "basic1",
    "ch2": "basic1",
    "ch3": "basic3",
    "ch4": "basic4",
    "ch5": "basic5",
    "ch6": "basic7",
    "ch7": "basic7",
    "ch8": "basic8",
    "ch9": "basic8",
    "ch10": "basic12",
    "ch10b": "basic12",
    "ch11": "basic10",
    "ch12": "basic1",
    "ch12b": "basic10",
    "ch13": "basic12",
    "ch14": "basic12",
    "ch15": "basic12",
    "ch16": "basic12",
    "ch17": "basic12",
    "ch17b": "basic12",
    "ch18": "basic9",
    "ch18b": "basic1",
    "ch19": "basic12",
    "ch20": "basic12",
    "ch21": "basic12",
    "ch22": "basic4",
    "ch23": "basic12",
    "ch24": "basic10",
    "ch25": "basic1",
    "ch26": "basic12",
    "ch27": "basic12",
    "ch28": "basic1",
    "ch29": "basic12",
    "ch30": "basic1",
    "ch31": "basic12",
    "ch32": "basic12",
    "ch33": "basic12",
    "ch34": "basic1",
    "ch35": "basic12",
    "ch36": "basic12",
    "ch37": "basic12",
    "ch38": "basic9",
    "ch39": "basic12",
    "ch40": "basic12",
    "ch41": "basic12",
    "ch42": "basic12",
    "ch43": "basic12",
    "basics": "basic0",
}


def basics_anchor(chapter: dict, locale: str = "zh") -> str:
    """Map a chapter to the most relevant Basics-volume lesson."""
    if locale == "en":
        anchor = BASICS_ANCHORS.get(str(chapter.get("id", "")))
        if anchor:
            return anchor
        return "basic12" if int(chapter.get("code_level", 0)) >= 2 else "basic1"
    title = str(chapter.get("title", ""))
    rules = (
        (("向量",), "basic1"),
        (("矩阵", "线性"), "basic3"),
        (("梯度", "优化"), "basic4"),
        (("概率", "熵"), "basic5"),
        (("softmax", "采样"), "basic6"),
        (("神经元", "激活"), "basic7"),
        (("损失", "反向"), "basic8"),
        (("训练",), "basic9"),
        (("语言模型",), "basic10"),
        (("对数", "指数"), "basic11"),
        (("Token", "分词", "命令行", "Python"), "basic12"),
    )
    lowered = title.lower()
    for words, anchor in rules:
        if any(word.lower() in lowered for word in words):
            return anchor
    if chapter["id"] == "ch0":
        return "basic0"
    if chapter["id"] == "basics":
        return "basic0"
    return "basic12" if int(chapter.get("code_level", 0)) >= 2 else "basic1"


def prereq_check(chapter: dict, lookup: dict[str, dict], locale: str = "zh") -> str:
    prereq = [lookup[item] for item in (chapter.get("prereq") or []) if item in lookup]
    if not prereq:
        return ""
    first = prereq[0]
    anchor = basics_anchor(chapter, locale=locale)
    if locale == "en":
        before = (
            f'Can you pass the end-of-chapter self-check for <a href="{page_name(first)}">'
            f"{html.escape(str(first['number']))} · {html.escape(str(first['title']))}</a> "
            "and answer 2 questions correctly?"
        )
        before_help = (
            f'Not sure? Go back to the <a href="{page_name(first)}">prerequisite chapter</a>, '
            f'or see the <a href="basics.html#{anchor}">matching lesson in the Basics volume</a>.'
        )
        return (
            '<section class="prereq-check" aria-label="Before you start">'
            "<strong>Before you start</strong>"
            f"<span>{before}</span>"
            f"<span>{before_help}</span>"
            "</section>"
        )
    before = (
        f'能完成 <a href="{page_name(first)}">{html.escape(str(first["number"]))} · '
        f"{html.escape(str(first['title']))}</a> 的章末自检，并答对 2 题吗？"
    )
    before_help = (
        f'没把握 → 先回 <a href="{page_name(first)}">前置章节</a>，'
        f'或看 <a href="basics.html#{anchor}">基础卷对应小节</a>。'
    )
    return (
        '<section class="prereq-check" aria-label="开始前">'
        "<strong>开始前</strong>"
        f"<span>{before}</span>"
        f"<span>{before_help}</span>"
        "</section>"
    )


def math_translator(chapter: dict, locale: str = "zh") -> str:
    cards = chapter_cards(chapter, locale=locale)
    if not cards:
        return ""
    first = cards[0]
    if locale == "en":
        intuition = first["fields"].get("30-second intuition", "")
        enough = first["fields"].get("By hand / demo", "")
        rigorous = first["fields"].get("One-sentence definition", "")
        question = first["fields"].get("Question", "") or first["title"]
    else:
        intuition = first["fields"].get("30 秒直觉", "")
        enough = first["fields"].get("手算/演示", "")
        rigorous = first["fields"].get("一句话定义", "")
        question = first["fields"].get("问题", "") or first["title"]
    if not (intuition and enough and rigorous):
        return ""
    is_math = int(chapter.get("math_level") or 0) >= 1
    card_link = f"card-{chapter['id']}-{first['number']}"
    if locale == "en":
        title = "Concept explained"
        subtitle = (
            "No memorizing formulas — first see what it does"
            if is_math
            else "Put the buzzwords into plain English first"
        )
        return (
            f'<section class="math-translator" aria-label="{title}">'
            f'<div class="math-translator-head"><strong>{title}</strong>'
            f"<span>{subtitle}</span></div>"
            f'<p class="math-translator-question"><span>It asks</span>{inline_md(question)}</p>'
            f'<details open><summary><span class="mt-step">1</span>In plain English</summary>'
            f"<p>{inline_md(intuition)}</p></details>"
            f'<details open><summary><span class="mt-step">2</span>A concrete example</summary>'
            f"<p>{inline_md(enough)}</p></details>"
            f'<details open><summary><span class="mt-step">3</span>The precise version</summary>'
            f"<p>{inline_md(rigorous)}</p></details>"
            f'<a class="math-translator-card" href="#{card_link}">'
            f"Corresponding card: Card {first['number']} · {html.escape(first['title'])}</a>"
            "</section>"
        )
    title = "概念解释"
    subtitle = "不背公式，先看懂它在干什么" if is_math else "先把关键词说成人话"
    return (
        f'<section class="math-translator" aria-label="{title}">'
        f'<div class="math-translator-head"><strong>{title}</strong>'
        f"<span>{subtitle}</span></div>"
        f'<p class="math-translator-question"><span>它在问</span>{inline_md(question)}</p>'
        f'<details open><summary><span class="mt-step">1</span>先说人话</summary>'
        f"<p>{inline_md(intuition)}</p></details>"
        f'<details open><summary><span class="mt-step">2</span>举个例子</summary>'
        f"<p>{inline_md(enough)}</p></details>"
        f'<details open><summary><span class="mt-step">3</span>严格说</summary>'
        f"<p>{inline_md(rigorous)}</p></details>"
        f'<a class="math-translator-card" href="#{card_link}">'
        f"对应知识卡：卡 {first['number']} · {html.escape(first['title'])}</a>"
        "</section>"
    )


def add_exercise_diagnosis(rendered: str, chapter: dict, locale: str = "zh") -> str:
    cards = chapter_cards(chapter, locale=locale)
    questions = exercise_questions(chapter)
    if not cards or not questions:
        return rendered
    marker = f'id="exercises-{chapter["id"]}"'
    start = rendered.find(marker)
    if start < 0:
        return rendered
    start = rendered.rfind("<div", 0, start)
    if start < 0:
        return rendered
    depth = 0
    cursor = start
    end = None
    while cursor < len(rendered):
        open_at = rendered.find("<div", cursor)
        close_at = rendered.find("</div>", cursor)
        if close_at < 0:
            break
        if 0 <= open_at < close_at:
            depth += 1
            cursor = open_at + 4
        else:
            depth -= 1
            cursor = close_at + 6
            if depth == 0:
                end = close_at
                break
    if end is None:
        return rendered
    items = []
    for index in range(1, len(questions) + 1):
        card = cards[min(index - 1, len(cards) - 1)]
        if locale == "en":
            items.append(
                f"<li>Question {index} wrong: revisit "
                f'<a href="#{card_anchor(chapter, card["number"])}">Card {card["number"]} · '
                f"{html.escape(card['title'])}</a>, then reread item {min(index, 5)} "
                f'under <a href="#common-errors">Common Mistakes</a>.</li>'
            )
        else:
            items.append(
                f"<li>第 {index} 题做错：回看 "
                f'<a href="#{card_anchor(chapter, card["number"])}">卡 {card["number"]} · '
                f'{html.escape(card["title"])}</a>，再把 <a href="#common-errors">常见错误</a> '
                f"第 {min(index, 5)} 条读一遍。</li>"
            )
    if locale == "en":
        diagnosis = (
            '<div class="exercise-diagnosis"><strong>Wrong? Review by question</strong>'
            f"<ol>{''.join(items)}</ol></div>"
        )
    else:
        diagnosis = (
            '<div class="exercise-diagnosis"><strong>做错了？按题回看</strong>'
            f"<ol>{''.join(items)}</ol></div>"
        )
    return rendered[:end] + diagnosis + rendered[end:]


def chapter_page(chapter: dict, chapters: list[dict], index: int, locale: str = "zh") -> str:
    lookup = {item["id"]: item for item in chapters}
    body = inline_chart_tables(
        rewrite_for_site(chapter_body(chapter, locale=locale), locale=locale),
        locale=locale,
    )
    body = add_heading_anchors(body, locale=locale)
    body = add_card_anchors(body, chapter, locale=locale)
    body = add_exercise_diagnosis(body, chapter, locale=locale)
    lesson = (
        prereq_check(chapter, lookup, locale=locale)
        + objectives_block(chapter, locale=locale)
        + math_translator(chapter, locale=locale)
        + body
    )
    layout = (
        '<div class="chapter-layout">'
        f'<div class="chapter-main">{lesson}</div>'
        f"{chapter_map(chapter, locale=locale)}"
        "</div>"
    )
    home_link = "← Tutorial home" if locale == "en" else "← 教程首页"
    if chapter["id"] == "basics":
        content = (
            f'<div class="tut-back"><a href="index.html">{home_link}</a></div>'
            + chapter_meta(chapter, lookup, locale=locale)
            + layout
        )
    else:
        content = (
            f'<div class="tut-back"><a href="index.html">{home_link}</a></div>'
            f'<section class="chapter" id="{html.escape(chapter["id"])}">'
            '<div class="chapter-header">'
            f'<span class="chapter-num">{html.escape(str(chapter["number"]))} · {html.escape(str(chapter["section"]))}</span>'
            f"<h1>{html.escape(str(chapter['title']))}</h1>"
            f'<p class="chapter-subtitle">{html.escape(str(chapter["subtitle"]))}</p>'
            "</div>" + chapter_meta(chapter, lookup, locale=locale) + layout + "</section>"
        )

    if chapter["id"] == "basics":
        # The Basics volume is an optional appendix: it does not join the
        # main-track previous/next pager.
        if locale == "en":
            pager = [
                '<nav class="tut-pager">',
                '<a href="index.html">← Tutorial home</a>',
                "<span>The Basics volume is an optional appendix and does not count toward "
                "main-track progress (you can open it from the sidebar at any time)</span>",
                "</nav>",
            ]
        else:
            pager = [
                '<nav class="tut-pager">',
                '<a href="index.html">← 教程首页</a>',
                "<span>基础卷是可选附录，不占主线进度（侧栏可随时进入）</span>",
                "</nav>",
            ]
        content += "\n" + "\n".join(pager)
        return page_shell(
            str(chapter["title"]),
            chapters,
            chapter["id"],
            content,
            has_charts="data-chart=" in body,
            locale=locale,
            page=page_name(chapter),
        )

    previous = chapters[index - 1] if index > 0 else None
    following = chapters[index + 1] if index + 1 < len(chapters) else None
    if following is not None and following["id"] == "basics":
        following = None
    pager = ['<nav class="tut-pager">']
    if previous:
        pager.append(
            f'<a href="{page_name(previous)}">← {html.escape(str(previous["number"]))} '
            f"{html.escape(str(previous['title']))}</a>"
        )
    else:
        pager.append(
            "<span>This is already the first chapter</span>"
            if locale == "en"
            else "<span>已经是第一章</span>"
        )
    if following:
        pager.append(
            f'<a href="{page_name(following)}">{html.escape(str(following["number"]))} '
            f"{html.escape(str(following['title']))} →</a>"
        )
    else:
        label = "Go to the exercise index →" if locale == "en" else "去练习索引 →"
        pager.append(f'<span><a href="exercises.html">{label}</a></span>')
    pager.append("</nav>")
    content += "\n" + "\n".join(pager)
    return page_shell(
        str(chapter["title"]),
        chapters,
        chapter["id"],
        content,
        has_charts="data-chart=" in body,
        locale=locale,
        page=page_name(chapter),
    )


def index_page(chapters: list[dict], locale: str = "zh") -> str:
    cards = []
    last_section = None
    for chapter in chapters:
        section = str(chapter["section"])
        if section != last_section:
            if last_section is not None:
                cards.append("</div>")
            cards.append(f'<h2>{html.escape(section)}</h2><div class="tut-grid">')
            last_section = section
        labs = chapter.get("labs") or []
        if locale == "en":
            detail = f"{chapter['number']} · {chapter['level']} · {int(chapter['duration'])} min"
            if labs:
                count = len(labs)
                detail += f" · {count} lab" + ("" if count == 1 else "s")
        else:
            detail = f"{chapter['number']} · {chapter['level']} · {int(chapter['duration'])} 分钟"
            if labs:
                detail += f" · {len(labs)} 个 lab"
        cards.append(
            f'<a class="tut-card" href="{page_name(chapter)}"><strong>{html.escape(str(chapter["title"]))}</strong>'
            f'<span class="tut-card-subtitle">{html.escape(str(chapter["subtitle"]))}</span>'
            f'<span class="tut-card-meta">{html.escape(detail)}</span></a>'
        )
    if last_section is not None:
        cards.append("</div>")
    if locale == "en":
        content = f"""
<div class="tut-hero">
  <div class="tut-kicker">MiniLLM-Lab · V1 Tutorial · All {len(chapters)} chapters · AI large language model development tutorial for beginners<span class="tut-kicker-sub">Author: Peng Tao</span>{version_line("en")}</div>
  <h1>From Vectors to Language Models</h1>
</div>
<h2>Where to start from zero</h2>
<div class="tut-grid tut-path-grid" style="margin-bottom:10px">
  <a class="tut-card" href="ch0.html"><strong>Path A · Understand LLMs</strong><span>Complete beginner: first learn what an LLM is, how it is trained, how to use it, and how to evaluate it.</span><span class="tut-card-meta">01–22, 24–26, 29, 31, 33–35, 38 · 31 chapters · about 955 min</span></a>
  <a class="tut-card" href="ch18b.html"><strong>Path B · Advanced principles</strong><span>Complete Path A or have equivalent background, then go deeper into scaling laws, GPU memory, MoE, LoRA, quantization, and long context.</span><span class="tut-card-meta">23, 27, 28, 32, 36, 37 · 6 chapters · about 205 min</span></a>
  <a class="tut-card" href="ch34.html"><strong>Path C · Engineering implementation</strong><span>Complete the Python and command-line lessons in the Basics volume, then turn a demo into a deployable, recoverable, testable service.</span><span class="tut-card-meta">39–48 · 10 chapters · about 455 min</span></a>
</div>
<p class="tut-note">Pick a goal first, then follow a path. A is the main track, B adds theory on top of A, and C requires the Python and command-line lessons in the Basics volume. Chapter 30 (Frontier) is optional reading and is not on the main path of any of the three routes. When you get stuck, return to <a href="basics.html">Basics volume 49</a> to review the relevant lesson.</p>
<div class="tut-grid" style="margin-bottom:22px">
  <a class="tut-card" href="search.html"><strong>⌕ Search tutorial</strong><span>Find chapters by title and body keywords</span></a>
  <a class="tut-card" href="glossary.html"><strong>❖ AI &amp; LLM glossary</strong><span>Definitions, roles, related terms, and chapter links for every core term</span></a>
  <a class="tut-card" href="exercises.html"><strong>✎ Chapter exercise index</strong><span>Jump to each chapter's exercises and collapsible answers</span></a>
  <a class="tut-card" href="reference.html"><strong>⌘ Quick reference</strong><span>Index of terms, formulas, commands, and troubleshooting</span></a>
  <a class="tut-card" href="matrix.html"><strong>▦ Objective–exercise matrix</strong><span>Which exercise maps to each chapter objective</span></a>
  <a class="tut-card" href="checkpoints.html"><strong>◇ Checkpoints</strong><span>Six review checkpoints: close the book and answer first, then run the tasks</span></a>
  <a class="tut-card" href="advanced.html"><strong>◇ Elective topics</strong><span>Distributed training, multimodality, reasoning models, structured output, agent memory, and SLOs</span></a>
</div>
{"".join(cards)}
<p class="tut-note tut-note-banner">MiniLLM-Lab · V1 Tutorial · AI large language model development tutorial for beginners<span class="tut-note-meta">Author: Peng Tao</span><span class="tut-note-meta">Version: {SITE_VERSION}</span><span class="tut-note-meta tut-license-meta" title="MITNC-1.0 (SPDX: LicenseRef-MITNC-1.0); source-available license">License: MITNC-1.0</span></p>
"""
        return page_shell("Tutorial home", chapters, None, content, locale="en", page="index.html")
    content = f"""
<div class="tut-hero">
  <div class="tut-kicker">MiniLLM-Lab 系统 · V1 教程版 · 全 {len(chapters)} 章 · 零基础 AI 大模型开发学习教程<span class="tut-kicker-sub">作者：彭涛</span>{version_line()}</div>
  <h1>从向量到语言模型</h1>
</div>
<h2>零基础先读哪几章</h2>
<div class="tut-grid tut-path-grid" style="margin-bottom:10px">
  <a class="tut-card" href="ch0.html"><strong>路径 A · 看懂大模型</strong><span>完全零基础，先弄懂大模型是什么、怎么训出来、怎么用、怎么评。</span><span class="tut-card-meta">01–22、24–26、29、31、33–35、38 · 31 章 · 约 955 分钟</span></a>
  <a class="tut-card" href="ch18b.html"><strong>路径 B · 原理进阶</strong><span>完成 A 或具备同等基础，深入规模定律、显存、MoE、LoRA、量化、长上下文。</span><span class="tut-card-meta">23、27、28、32、36、37 · 6 章 · 约 205 分钟</span></a>
  <a class="tut-card" href="ch34.html"><strong>路径 C · 工程实现</strong><span>完成基础卷 Python/命令行两节，把 demo 变成可部署、可恢复、可测试的服务。</span><span class="tut-card-meta">39–48 · 10 章 · 约 455 分钟</span></a>
</div>
<p class="tut-note">先选目标，再按路径走。A 是主线，B 是 A 的原理加餐，C 需要基础卷的 Python/命令行。30 前沿为选读，不占三条路径主干。卡住时回 <a href="basics.html">基础卷 49</a> 补当前小节。</p>
<div class="tut-grid" style="margin-bottom:22px">
  <a class="tut-card" href="search.html"><strong>⌕ 搜索教程</strong><span>按标题与正文关键词查找</span></a>
  <a class="tut-card" href="glossary.html"><strong>❖ AI 大模型术语词典</strong><span>核心术语的定义、作用、关联词与章节入口</span></a>
  <a class="tut-card" href="exercises.html"><strong>✎ 章节练习索引</strong><span>按章跳转到练习与折叠答案</span></a>
  <a class="tut-card" href="reference.html"><strong>⌘ 速查手册</strong><span>术语、公式、命令与排错索引</span></a>
  <a class="tut-card" href="matrix.html"><strong>▦ 目标-练习矩阵</strong><span>每条章节目标对应哪道练习</span></a>
  <a class="tut-card" href="checkpoints.html"><strong>◇ 学习关卡</strong><span>六道复习关：先合书回答，再跑任务</span></a>
  <a class="tut-card" href="advanced.html"><strong>◇ 选修专题</strong><span>分布式、多模态、推理模型、结构化输出、Agent 记忆与 SLO</span></a>
</div>
{"".join(cards)}
<p class="tut-note tut-note-banner">MiniLLM-Lab 系统 · V1 教程版 · 零基础 AI 大模型开发学习教程<span class="tut-note-meta">作者：彭涛</span><span class="tut-note-meta">版本：{SITE_VERSION}</span><span class="tut-note-meta tut-license-meta" title="MITNC-1.0（SPDX: LicenseRef-MITNC-1.0）；源码可用许可">授权协议：MITNC-1.0</span></p>
"""
    return page_shell("教程首页", chapters, None, content)


def exercises_page(chapters: list[dict], locale: str = "zh") -> str:
    cards = []
    for chapter in chapters:
        if not chapter["_has_exercises"]:
            continue
        anchor = f"exercises-{chapter['id']}"
        cards.append(
            f'<a class="tut-card" href="{page_name(chapter)}#{anchor}">'
            f"<strong>{html.escape(str(chapter['number']))} · {html.escape(str(chapter['title']))}</strong>"
            f'<span class="tut-card-subtitle">{html.escape(str(chapter["subtitle"]))}</span></a>'
        )
    if locale == "en":
        content = (
            """
<div class="tut-hero">
  <div class="tut-kicker">PRACTICE INDEX</div>
  <h1>Chapter exercise index</h1>
  <p>For answers to each chapter's exercises, see the "Reference answer" section at the end of that chapter.</p>
</div>
<div class="tut-grid">
"""
            + "".join(cards)
            + """
</div>
<p class="tut-note">Exercise text comes from each chapter's content source; no second copy of the questions is maintained.</p>
"""
        )
        return page_shell(
            "Chapter exercise index",
            chapters,
            None,
            content,
            active_page="exercises.html",
            locale="en",
            page="exercises.html",
        )
    content = (
        """
<div class="tut-hero">
  <div class="tut-kicker">PRACTICE INDEX</div>
  <h1>章节练习索引</h1>
  <p>各章节练习的答案，请在各章节末尾的「参考答案」里查看。</p>
</div>
<div class="tut-grid">
"""
        + "".join(cards)
        + """
</div>
<p class="tut-note">练习正文来自各章内容源，不单独维护第二份题目。</p>
"""
    )
    return page_shell("章节练习索引", chapters, None, content, active_page="exercises.html")


def _search_source_text(path: Path, locale: str) -> str:
    """Source text for a search entry.

    The English meta-doc links were relocated one directory deeper
    (``../site/en/...``) so the sources resolve from docs/v1/en/; the search
    corpus text keeps the English edition's original ``site/...`` spelling.
    """
    text = path.read_text(encoding="utf-8")
    if locale == "en":
        text = text.replace("](../site/en/", "](site/")
    return text


def search_entries(chapters: list[dict], locale: str = "zh") -> list[dict]:
    sources = LOCALE_SOURCES[locale]
    entries = []
    if locale == "en":
        entries.append(
            {
                "id": "glossary",
                "number": "T",
                "title": "AI & LLM Glossary",
                "subtitle": "Definitions, roles, related terms, and chapter links",
                "section": "Reference & tools",
                "level": "Optional",
                "duration": 20,
                "url": "glossary.html",
                "text": "AI LLM glossary terms definitions vocabulary reference",
            }
        )
        entries.extend(_glossary_term_search_entries("en"))
        if sources["reference"].is_file():
            entries.append(
                {
                    "id": "reference",
                    "number": "R",
                    "title": "Quick reference",
                    "subtitle": "Terms, formulas, commands, and troubleshooting",
                    "section": "Reference & tools",
                    "level": "Optional",
                    "duration": 15,
                    "url": "reference.html",
                    "text": plain_text(_search_source_text(sources["reference"], "en"))[:6000],
                }
            )
        entries.append(
            {
                "id": "matrix",
                "number": "M",
                "title": "Objective–exercise matrix",
                "subtitle": "Which exercise maps to each chapter objective",
                "section": "Reference & tools",
                "level": "Optional",
                "duration": 10,
                "url": "matrix.html",
                "text": "objectives exercises matrix coverage chapters",
            }
        )
        if sources["checkpoints"].is_file():
            entries.append(
                {
                    "id": "checkpoints",
                    "number": "G",
                    "title": "Checkpoints",
                    "subtitle": "Six review checkpoints: close the book and answer first, then run the tasks",
                    "section": "Reference & tools",
                    "level": "Optional",
                    "duration": 60,
                    "url": "checkpoints.html",
                    "text": plain_text(_search_source_text(sources["checkpoints"], "en"))[:6000],
                }
            )
        if sources["advanced"].is_file():
            entries.append(
                {
                    "id": "advanced",
                    "number": "A",
                    "title": "Elective topics",
                    "subtitle": "Distributed / multimodal / reasoning models / structured output / agent memory / SLO",
                    "section": "Reference & tools",
                    "level": "Optional",
                    "duration": 45,
                    "url": "advanced.html",
                    "text": plain_text(_search_source_text(sources["advanced"], "en"))[:6000],
                }
            )
        for chapter in chapters:
            entries.append(
                {
                    "id": chapter["id"],
                    "number": str(chapter["number"]),
                    "title": str(chapter["title"]),
                    "subtitle": str(chapter["subtitle"]),
                    "section": str(chapter["section"]),
                    "level": str(chapter["level"]),
                    "duration": int(chapter["duration"]),
                    "url": page_name(chapter),
                    "text": plain_text(chapter["_body"])[:6000],
                }
            )
        return entries
    entries.append(
        {
            "id": "glossary",
            "number": "T",
            "title": "AI 大模型与训练术语词典",
            "subtitle": "术语定义、作用、关联词与章节入口",
            "section": "速查与工具",
            "level": "选读",
            "duration": 20,
            "url": "glossary.html",
            "text": "AI 大模型与训练术语词典 术语词典 glossary 术语 词汇 名词 词典",
        }
    )
    entries.extend(_glossary_term_search_entries("zh"))
    if sources["reference"].is_file():
        entries.append(
            {
                "id": "reference",
                "number": "R",
                "title": "速查手册",
                "subtitle": "术语、公式、命令与排错",
                "section": "速查与工具",
                "level": "选读",
                "duration": 15,
                "url": "reference.html",
                "text": plain_text(sources["reference"].read_text(encoding="utf-8"))[:6000],
            }
        )
    entries.append(
        {
            "id": "matrix",
            "number": "M",
            "title": "目标-练习矩阵",
            "subtitle": "每条章节目标对应哪道练习",
            "section": "速查与工具",
            "level": "选读",
            "duration": 10,
            "url": "matrix.html",
            "text": "目标 练习 矩阵 覆盖 章节",
        }
    )
    if sources["checkpoints"].is_file():
        entries.append(
            {
                "id": "checkpoints",
                "number": "G",
                "title": "学习关卡",
                "subtitle": "六道复习关：先合书回答，再跑任务",
                "section": "速查与工具",
                "level": "选读",
                "duration": 60,
                "url": "checkpoints.html",
                "text": plain_text(sources["checkpoints"].read_text(encoding="utf-8"))[:6000],
            }
        )
    if sources["advanced"].is_file():
        entries.append(
            {
                "id": "advanced",
                "number": "A",
                "title": "选修专题",
                "subtitle": "分布式 / 多模态 / 推理模型 / 结构化输出 / Agent 记忆 / SLO",
                "section": "速查与工具",
                "level": "选读",
                "duration": 45,
                "url": "advanced.html",
                "text": plain_text(sources["advanced"].read_text(encoding="utf-8"))[:6000],
            }
        )
    for chapter in chapters:
        entries.append(
            {
                "id": chapter["id"],
                "number": str(chapter["number"]),
                "title": str(chapter["title"]),
                "subtitle": str(chapter["subtitle"]),
                "section": str(chapter["section"]),
                "level": str(chapter["level"]),
                "duration": int(chapter["duration"]),
                "url": page_name(chapter),
                "text": plain_text(chapter["_body"])[:6000],
            }
        )
    return entries


def search_index_js(chapters: list[dict], locale: str = "zh") -> str:
    """Search index script.

    The index is written as a separate ``.js`` file rather than ``.json``: the
    tutorial site must work when opened through ``file://``, where browser
    cross-origin rules block ``fetch("search.json")`` but not ``<script src>``.
    Splitting it out keeps ``search.html`` to just the search logic, so the
    first screen does not have to download the whole index.
    """
    payload = json.dumps(search_entries(chapters, locale=locale), ensure_ascii=False)
    return f"const SEARCH_INDEX = {payload};\n"


def search_page(
    chapters: list[dict], locale: str = "zh", search_index_src: str = "search-index.js"
) -> str:
    """Search page: search logic is inline, and the index comes from ``search-index.js``."""
    if locale == "en":
        content = """
<div class="tut-hero">
  <div class="tut-kicker">SEARCH</div>
  <h1>Search tutorial</h1>
  <p>Search by title, subtitle, section name, or body keywords; results are chapter-level entries.</p>
</div>
<div class="tut-search">
  <input id="searchInput" type="search" autocomplete="off" placeholder="e.g. attention, KV Cache, LoRA, SFT…">
  <div id="searchResults" class="tut-search-results"><p class="tut-note">Type keywords to start searching.</p></div>
</div>
<script src="search-index.js"></script>
<script>
const input = document.getElementById('searchInput');
const results = document.getElementById('searchResults');
function renderSearch() {
  const query = input.value.trim().toLowerCase();
  if (!query) {
    results.innerHTML = '<p class="tut-note">Type keywords to start searching.</p>';
    return;
  }
  const tokens = query.split(/\\s+/).filter(Boolean);
  const hits = SEARCH_INDEX.map(function (item) {
    const haystack = [item.number, item.title, item.subtitle, item.section, item.text].join(' ').toLowerCase();
    const score = tokens.reduce(function (sum, token) {
      return sum + (item.title.toLowerCase().includes(token) ? 5 : 0)
        + (item.subtitle.toLowerCase().includes(token) ? 3 : 0)
        + (haystack.includes(token) ? 1 : 0);
    }, 0);
    return { item: item, score: score };
  }).filter(function (hit) { return hit.score > 0; })
    .sort(function (a, b) { return b.score - a.score; })
    .slice(0, 20);
  if (!hits.length) {
    results.innerHTML = '<p class="tut-note">No matching chapters found.</p>';
    return;
  }
  results.innerHTML = hits.map(function (hit) {
    const item = hit.item;
    return '<a class="tut-card" href="' + item.url + '">'
      + '<strong>' + item.number + ' · ' + item.title + '</strong>'
      + '<span class="tut-card-subtitle">' + item.subtitle + '</span>'
      + '<span class="tut-card-meta">' + item.section + ' · ' + item.level + ' · ' + item.duration + ' min</span></a>';
  }).join('');
}
input.addEventListener('input', renderSearch);
input.focus();
</script>
"""
        content = content.replace('src="search-index.js"', f'src="{search_index_src}"')
        return page_shell(
            "Search tutorial",
            chapters,
            None,
            content,
            active_page="search.html",
            locale="en",
            page="search.html",
        )
    content = """
<div class="tut-hero">
  <div class="tut-kicker">SEARCH</div>
  <h1>搜索教程</h1>
  <p>按标题、副标题、章节名或正文关键词搜索；结果是章节级入口。</p>
</div>
<div class="tut-search">
  <input id="searchInput" type="search" autocomplete="off" placeholder="例如：注意力、KV Cache、LoRA、SFT…">
  <div id="searchResults" class="tut-search-results"><p class="tut-note">输入关键词开始搜索。</p></div>
</div>
<script src="search-index.js"></script>
<script>
const input = document.getElementById('searchInput');
const results = document.getElementById('searchResults');
function renderSearch() {
  const query = input.value.trim().toLowerCase();
  if (!query) {
    results.innerHTML = '<p class="tut-note">输入关键词开始搜索。</p>';
    return;
  }
  const tokens = query.split(/\\s+/).filter(Boolean);
  const hits = SEARCH_INDEX.map(function (item) {
    const haystack = [item.number, item.title, item.subtitle, item.section, item.text].join(' ').toLowerCase();
    const score = tokens.reduce(function (sum, token) {
      return sum + (item.title.toLowerCase().includes(token) ? 5 : 0)
        + (item.subtitle.toLowerCase().includes(token) ? 3 : 0)
        + (haystack.includes(token) ? 1 : 0);
    }, 0);
    return { item: item, score: score };
  }).filter(function (hit) { return hit.score > 0; })
    .sort(function (a, b) { return b.score - a.score; })
    .slice(0, 20);
  if (!hits.length) {
    results.innerHTML = '<p class="tut-note">没有找到匹配章节。</p>';
    return;
  }
  results.innerHTML = hits.map(function (hit) {
    const item = hit.item;
    return '<a class="tut-card" href="' + item.url + '">'
      + '<strong>' + item.number + ' · ' + item.title + '</strong>'
      + '<span class="tut-card-subtitle">' + item.subtitle + '</span>'
      + '<span class="tut-card-meta">' + item.section + ' · ' + item.level + ' · ' + item.duration + ' 分钟</span></a>';
  }).join('');
}
input.addEventListener('input', renderSearch);
input.focus();
</script>
"""
    content = content.replace('src="search-index.js"', f'src="{search_index_src}"')
    return page_shell("搜索教程", chapters, None, content, active_page="search.html")


def redirect_page() -> str:
    """``docs/v1/index.html``: redirect directory visits to the v1 site."""
    return """<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>MiniLLM-Lab 教程</title>
<meta http-equiv="refresh" content="0; url=site/index.html">
<script>
(function () {
  var theme = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  try {
    var saved = localStorage.getItem('minillm-theme');
    if (saved === 'dark' || saved === 'light') theme = saved;
  } catch (e) {}
  var requested = new URLSearchParams(location.search).get('theme');
  if (requested === 'dark' || requested === 'light') theme = requested;
  document.documentElement.setAttribute('data-theme', theme);
})();
</script>
<style>
:root { color-scheme: light; --bg: #FAF8F5; --text: #1A1F2E; --accent: #4F46E5; }
html[data-theme="dark"] { color-scheme: dark; --bg: #101318; --text: #E8ECF3; --accent: #A5B4FC; }
body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; display: flex; align-items: center; justify-content: center; height: 100vh; margin: 0; background: var(--bg); color: var(--text); }
.redirect-box { text-align: center; }
.redirect-box h1 { font-size: 24px; margin-bottom: 12px; }
.redirect-box a { color: var(--accent); text-decoration: none; font-weight: 600; }
.redirect-box .alt { margin-top: 10px; font-size: 14px; }
</style>
</head>
<body>
<div class="redirect-box">
  <h1>MiniLLM-Lab 教程</h1>
  <p><a href="site/index.html">如果没有自动跳转，请点击这里</a></p>
  <p class="alt"><a href="../build/site/index.html">工程课：从零构建 MiniLLM-Lab</a></p>
  <p class="alt"><a href="https://github.com/xwroks/MiniLLM-Lab" target="_blank" rel="noopener noreferrer">开源主页：https://github.com/xwroks/MiniLLM-Lab</a></p>
</div>
</body>
</html>
"""


def write_chart_data_bundle(target: Path, source: Path | None = None) -> None:
    """Convert data/*.json into browser-ready .js files.

    Why .js instead of reading .json directly: under ``file://``, fetch is
    blocked by CORS, and the site must work when opened by double-clicking, so
    the data is distributed as a classic script.
    """
    source = source or (CHARTS / "data")
    if not source.is_dir():
        return
    target.mkdir(parents=True, exist_ok=True)
    for path in sorted(source.glob("*.json")):
        payload = json.loads(path.read_text(encoding="utf-8"))
        text = (
            "window.LLMLabChartData = window.LLMLabChartData || {};\n"
            f"window.LLMLabChartData[{json.dumps(path.stem)}] = "
            f"{json.dumps(payload, ensure_ascii=False, sort_keys=True)};\n"
        )
        (target / f"{path.stem}.js").write_text(text, encoding="utf-8", newline="\n")


CHART_FIGURE_RE = re.compile(r'<figure class="chart-figure".*?</figure>', re.S)


def inline_chart_tables(body: str, locale: str = "zh", charts_dir: Path | None = None) -> str:
    """Inline a data table for each chart mount point so readers can see the numbers without JS.

    The shape of a data snapshot varies by chart, so scalar keys are rendered as
    a two-column table, and an array of coordinate points is rendered as a small
    table with headers (at most 200 rows to keep the page from getting too long).
    """
    charts_dir = charts_dir or LOCALE_SOURCES[locale]["charts"]
    summary = "View data table" if locale == "en" else "查看数据表"

    def fmt(value) -> str:
        if isinstance(value, float):
            return html.escape(f"{value:.6g}")
        if isinstance(value, bool) or value is None:
            return ""
        return html.escape(str(value))

    def table_for(payload: dict) -> str:
        blocks = []
        scalars = []
        for key, value in sorted(payload.items()):
            if isinstance(value, bool) or value is None:
                continue
            if isinstance(value, (int, float)):
                scalars.append(
                    f'<tr><th scope="row">{html.escape(str(key))}</th><td>{fmt(value)}</td></tr>'
                )
            elif isinstance(value, list) and value and isinstance(value[0], list):
                width = len(value[0])
                names = ("x", "y", "z")[:width]
                head = "".join(f'<th scope="col">{name}</th>' for name in names)
                rows = "".join(
                    "<tr>" + "".join(f"<td>{fmt(item)}</td>" for item in row) + "</tr>"
                    for row in value[:200]
                )
                blocks.append(
                    f"<table><caption>{html.escape(str(key))}</caption>"
                    f"<thead><tr>{head}</tr></thead><tbody>{rows}</tbody></table>"
                )
        if scalars:
            blocks.insert(0, "<table><tbody>" + "".join(scalars) + "</tbody></table>")
        if not blocks:
            return ""
        return (
            f'<details class="chart-data"><summary>{summary}</summary>'
            + "".join(blocks)
            + "</details>"
        )

    def replace(match: re.Match[str]) -> str:
        block = match.group(0)
        chart_id = re.search(r'data-chart="([^"]+)"', block)
        if not chart_id:
            return block
        path = charts_dir / "data" / f"{chart_id.group(1)}.json"
        if not path.is_file():
            return block
        table = table_for(json.loads(path.read_text(encoding="utf-8")))
        if not table:
            return block
        return block.replace("</figure>", table + "</figure>")

    return CHART_FIGURE_RE.sub(replace, body)


def check_chart_sources(
    chapters: list[dict], locale: str = "zh", charts_dir: Path | None = None
) -> None:
    """Every chart referenced by a chapter must have a data snapshot; otherwise the build silently falls back to the old SVG.

    The old SVG fallback is for readers without WebGL; a missing data snapshot
    is a build-time error and must be reported immediately, or the site looks
    built while every chart is stale.
    """
    charts_dir = charts_dir or LOCALE_SOURCES[locale]["charts"]
    missing = []
    for chapter in chapters:
        body = chapter["_body"]
        for chart_id in sorted(set(re.findall(r'data-chart="([^"]+)"', body))):
            if not (charts_dir / "data" / f"{chart_id}.json").is_file():
                missing.append(f"{chapter['id']} → {chart_id}")
    if missing:
        if locale == "en":
            raise ValueError(
                "Chapters reference charts without a data snapshot: "
                + ", ".join(missing)
                + "\nRun uv run python scripts/export_chart_data.py to generate snapshots, "
                "then build the site."
            )
        raise ValueError(
            "章节引用的图表缺少数据快照："
            + "、".join(missing)
            + "\n先跑 uv run python scripts/export_chart_data.py 生成快照，再构建站点。"
        )


LANG_SWITCH_LINE = re.compile(r"^> 🌐 [^\n]*\n\n?", re.M)


def strip_lang_switch(source: str) -> str:
    """Remove the top repository-doc language switch line before rendering a
    standalone page that already carries the site's own language switch."""
    return LANG_SWITCH_LINE.sub("", source, count=1)


def load_glossary() -> dict:
    """Load the bilingual glossary source shared by the site page and audits."""
    data = json.loads(GLOSSARY_DATA.read_text(encoding="utf-8"))
    if not isinstance(data, dict) or not isinstance(data.get("entries"), list):
        raise ValueError("data/glossary.json 结构错误：缺少 entries 列表")
    return data


def _glossary_category_label(data: dict, category: str, locale: str) -> str:
    labels = data.get("category_labels", {}).get(category, {})
    return labels.get(locale, category)


def _glossary_level_info(data: dict, level: str) -> dict:
    return data.get("level_labels", {}).get(level, {"code": level, "zh": level, "en": level})


def _glossary_aliases(entry: dict, locale: str) -> list[str]:
    aliases = entry.get("aliases", [])
    if locale == "en":
        return [alias for alias in aliases if not re.search(r"[\u4e00-\u9fff]", alias)]
    return aliases


def _glossary_search_text(locale: str = "zh") -> str:
    data = load_glossary()
    parts: list[str] = []
    for entry in data["entries"]:
        text = entry[locale]
        parts.extend(
            [
                entry["term"],
                " ".join(_glossary_aliases(entry, locale)),
                _glossary_category_label(data, entry["category"], locale),
                text.get("definition", ""),
                text.get("role", ""),
                text.get("pitfall", ""),
            ]
        )
    return " ".join(parts)


def _glossary_term_search_entries(locale: str) -> list[dict]:
    """每个术语单独成为搜索入口，直接跳到 glossary.html#term-<id>。"""
    data = load_glossary()
    entries = []
    for entry in data["entries"]:
        text = entry[locale]
        aliases = _glossary_aliases(entry, locale)
        category = _glossary_category_label(data, entry["category"], locale)
        term_title = entry["term"]
        if locale == "en":
            section = "Reference & tools"
            subtitle = f"Glossary · {category}"
            level = "Optional"
            search_text = " ".join(
                [
                    term_title,
                    " ".join(aliases),
                    category,
                    text.get("definition", ""),
                    text.get("role", ""),
                    text.get("pitfall", ""),
                ]
            )
        else:
            section = "速查与工具"
            subtitle = f"术语词典 · {category}"
            level = "选读"
            search_text = " ".join(
                [
                    term_title,
                    " ".join(aliases),
                    category,
                    text.get("definition", ""),
                    text.get("role", ""),
                    text.get("pitfall", ""),
                ]
            )
        entries.append(
            {
                "id": f"glossary-{entry['id']}",
                "number": "T",
                "title": term_title,
                "subtitle": subtitle,
                "section": section,
                "level": level,
                "duration": 3,
                "url": f"glossary.html#term-{entry['id']}",
                "text": search_text,
            }
        )
    return entries


def _glossary_chapter_link(chapter: dict, locale: str = "zh") -> tuple[str, str]:
    anchor = "basic0" if chapter["id"] == "basics" else chapter["id"]
    href = f"{page_name(chapter)}#{anchor}"
    if locale == "en":
        label = f"Ch. {chapter['number']} · {chapter['title']}"
    else:
        label = f"第 {chapter['number']} 章 · {chapter['title']}"
    return href, label


def glossary_page(chapters: list[dict], locale: str = "zh") -> str:
    """Build the dedicated glossary page from the single bilingual JSON source."""
    data = load_glossary()
    entries = data["entries"]
    lookup = {chapter["id"]: chapter for chapter in chapters}
    term_index = {entry["id"]: entry for entry in entries}
    categories: list[str] = []
    for entry in entries:
        if entry["category"] not in categories:
            categories.append(entry["category"])
    cat_ids = {category: f"cat-{index}" for index, category in enumerate(categories)}
    category_labels = {
        category: _glossary_category_label(data, category, locale) for category in categories
    }
    level_labels = tuple(
        (
            _glossary_level_info(data, level)["code"],
            _glossary_level_info(data, level)[locale],
        )
        for level in ("入门", "核心", "进阶")
    )
    colon = ": " if locale == "en" else "："

    def term_link(entry_id: str) -> str:
        target = term_index.get(entry_id)
        if not target:
            return html.escape(entry_id)
        return f'<a href="#term-{html.escape(target["id"])}">{html.escape(target["term"])}</a>'

    if locale == "en":
        page_title = "AI & LLM Glossary"
        subtitle = (
            f"{len(entries)} canonical terms across {len(categories)} groups: "
            "definitions, roles, related terms, and chapter links"
        )
        kicker = "T · TERMINOLOGY"
        back = '<div class="tut-back"><a href="index.html">← Tutorial home</a></div>'
        search_label = "Search terms"
        placeholder = "e.g. Token, Loss, MoE, LoRA, QLoRA"
        count_template = "{shown} / {total} terms shown"
        def_label = "Definition"
        role_label = "Role"
        pitfall_label = "Common pitfall"
        chapter_label = "Chapters"
        related_label = "Related"
        aliases_label = "Search aliases"
        toc_label = "Jump to category"
        filter_label = "Level filter"
        note = (
            "The tutorial body uses the canonical English main term; "
            "short Latin aliases and abbreviations remain searchable."
        )
    else:
        page_title = "AI 大模型与训练术语词典"
        subtitle = (
            f"{len(entries)} 个规范术语 · {len(categories)} 大分组：定义、作用、关联术语与章节入口"
        )
        kicker = "T · 术语词典"
        back = '<div class="tut-back"><a href="index.html">← 教程首页</a></div>'
        search_label = "搜索术语"
        placeholder = "例如：Token、Loss、MoE、LoRA、QLoRA"
        count_template = "显示 {shown} / {total} 个术语"
        def_label = "一句话定义"
        role_label = "作用"
        pitfall_label = "常见误解"
        chapter_label = "章节"
        related_label = "关联术语"
        aliases_label = "检索别名"
        toc_label = "分类导航"
        filter_label = "级别筛选"
        note = (
            "教程正文统一使用规范英文主词；中文别名只用于检索和首次中文解释，不作为正文主词替代。"
        )

    toc_links = []
    for category in categories:
        count = sum(1 for entry in entries if entry["category"] == category)
        toc_links.append(
            f'<a href="#{cat_ids[category]}">{html.escape(category_labels[category])} '
            f'<span class="glossary-toc-count">{count}</span></a>'
        )
    controls = [
        '<div class="glossary-tools">',
        '<label class="glossary-search">'
        f"<span>{html.escape(search_label)}</span>"
        f'<input id="glossarySearch" type="search" autocomplete="off" '
        f'placeholder="{html.escape(placeholder)}" aria-label="{html.escape(search_label)}">'
        "</label>",
        f'<div class="glossary-filters" role="group" aria-label="{html.escape(filter_label)}">',
    ]
    all_label = "All" if locale == "en" else "全部"
    controls.append(
        f'<button type="button" class="glossary-filter is-active" '
        f'data-level="">{html.escape(all_label)}</button>'
    )
    for value, label in level_labels:
        controls.append(
            f'<button type="button" class="glossary-filter" '
            f'data-level="{html.escape(value)}">{html.escape(label)}</button>'
        )
    controls.append("</div>")
    controls.append(
        '<span id="glossaryCount" class="glossary-count" aria-live="polite">'
        + html.escape(count_template.format(shown=len(entries), total=len(entries)))
        + "</span>"
    )
    controls.append("</div>")

    sections = []
    for category in categories:
        cid = cat_ids[category]
        cat_entries = [entry for entry in entries if entry["category"] == category]
        cards = []
        for entry in cat_entries:
            text = entry[locale]
            chapter_links = []
            for chapter_id in entry.get("chapters", []):
                chapter = lookup.get(chapter_id)
                if not chapter:
                    continue
                href, label = _glossary_chapter_link(chapter, locale)
                chapter_links.append(f'<a href="{href}">{html.escape(label)}</a>')
            related_links = [term_link(rid) for rid in entry.get("related", [])]
            aliases = _glossary_aliases(entry, locale)
            level_info = _glossary_level_info(data, entry["level"])
            search_blob = " ".join(
                [
                    entry["term"],
                    " ".join(aliases),
                    category_labels[category],
                    text.get("definition", ""),
                    text.get("role", ""),
                    text.get("pitfall", ""),
                    " ".join(
                        str(lookup[cid]["title"])
                        for cid in entry.get("chapters", [])
                        if cid in lookup
                    ),
                ]
            ).lower()
            pitfall = ""
            if text.get("pitfall"):
                pitfall = (
                    f'<p class="glossary-pitfall"><strong>{html.escape(pitfall_label)}{colon}</strong>'
                    f"{html.escape(text['pitfall'])}</p>"
                )
            aliases_html = ""
            if aliases:
                aliases_html = (
                    f'<p class="glossary-aliases"><strong>{html.escape(aliases_label)}{colon}</strong>'
                    f"{html.escape(' / '.join(aliases))}</p>"
                )
            related_html = ""
            if related_links:
                related_html = (
                    f'<p class="glossary-related"><strong>{html.escape(related_label)}{colon}</strong>'
                    + " · ".join(related_links)
                    + "</p>"
                )
            chapter_html = ""
            if chapter_links:
                chapter_html = (
                    f'<p class="glossary-chapters"><strong>{html.escape(chapter_label)}{colon}</strong>'
                    + " · ".join(chapter_links)
                    + "</p>"
                )
            cards.append(
                f'<article class="glossary-entry" id="term-{html.escape(entry["id"])}" '
                f'data-level="{html.escape(level_info["code"])}" '
                f'data-search="{html.escape(search_blob, quote=True)}">'
                '<div class="glossary-entry-head">'
                f"<h3>{html.escape(entry['term'])}</h3>"
                f'<span class="glossary-level">{html.escape(level_info[locale])}</span>'
                "</div>"
                f'<p class="glossary-def"><strong>{html.escape(def_label)}{colon}</strong>'
                f"{html.escape(text.get('definition', ''))}</p>"
                f'<p class="glossary-role"><strong>{html.escape(role_label)}{colon}</strong>'
                f"{html.escape(text.get('role', ''))}</p>"
                f"{pitfall}{chapter_html}{related_html}{aliases_html}"
                "</article>"
            )
        sections.append(
            f'<section class="glossary-category" id="{cid}">'
            f'<h2>{html.escape(category_labels[category])} <span class="glossary-toc-count">{len(cat_entries)}</span></h2>'
            f'<div class="glossary-grid">{"".join(cards)}</div>'
            "</section>"
        )

    filter_hint = (
        "Type keywords to filter terms; clear the box to show all."
        if locale == "en"
        else "输入关键词筛选术语；清空搜索框恢复全部词条。"
    )
    content = (
        f"{back}"
        '<section class="chapter glossary-page" id="glossary">'
        '<div class="chapter-header">'
        f'<span class="chapter-num">{html.escape(kicker)}</span>'
        f"<h1>{html.escape(page_title)}</h1>"
        f'<p class="chapter-subtitle">{html.escape(subtitle)}</p>'
        "</div>"
        f'<p class="tut-note">{html.escape(note)}</p>'
        + "".join(controls)
        + f'<p class="tut-note glossary-filter-hint">{html.escape(filter_hint)}</p>'
        + f'<nav class="glossary-toc" aria-label="{html.escape(toc_label)}">'
        + "".join(toc_links)
        + "</nav>"
        + f'<div id="glossaryList">{"".join(sections)}</div>'
        + '<p class="tut-note glossary-empty" id="glossaryEmpty" hidden>'
        + ("No matching terms." if locale == "en" else "没有匹配的术语。")
        + "</p>"
        + """
<script>
(function () {
  var input = document.getElementById('glossarySearch');
  var count = document.getElementById('glossaryCount');
  var empty = document.getElementById('glossaryEmpty');
  var entries = Array.prototype.slice.call(document.querySelectorAll('.glossary-entry'));
  var cats = Array.prototype.slice.call(document.querySelectorAll('.glossary-category'));
  var buttons = Array.prototype.slice.call(document.querySelectorAll('.glossary-filter'));
  var activeLevel = '';
  if (!input || !count) return;
  var template = count.textContent;
  function update() {
    var q = input.value.trim().toLowerCase();
    var shown = 0;
    entries.forEach(function (el) {
      var levelOk = !activeLevel || el.getAttribute('data-level') === activeLevel;
      var textOk = !q || (el.getAttribute('data-search') || '').indexOf(q) !== -1;
      var show = levelOk && textOk;
      el.hidden = !show;
      if (show) shown++;
    });
    cats.forEach(function (cat) {
      var any = Array.prototype.slice.call(cat.querySelectorAll('.glossary-entry')).some(function (el) {
        return !el.hidden;
      });
      cat.hidden = !any;
    });
    var total = entries.length;
    count.textContent = template.replace(/\\d+\\s*\\/\\s*\\d+/, shown + ' / ' + total)
      .replace(/\\d+/, shown);
    if (empty) empty.hidden = shown !== 0;
  }
  input.addEventListener('input', update);
  buttons.forEach(function (btn) {
    btn.addEventListener('click', function () {
      activeLevel = btn.getAttribute('data-level') || '';
      buttons.forEach(function (b) { b.classList.toggle('is-active', b === btn); });
      update();
    });
  });
})();
</script>
"""
        "</section>"
    )
    return page_shell(
        page_title,
        chapters,
        None,
        content,
        active_page="glossary.html",
        locale=locale,
        page="glossary.html",
    )


def reference_page(chapters: list[dict], locale: str = "zh") -> str:
    """Build the quick reference page; its source lives outside content and has no chapter number."""
    sources = LOCALE_SOURCES[locale]
    source = strip_lang_switch(sources["reference"].read_text(encoding="utf-8"))
    if locale == "en":
        body = render_markdown(source, locale="en")
        body = body.replace('href="../site/en/', 'href="').replace('href="site/en/', 'href="')
        body = rewrite_for_site(body, locale="en")
        content = (
            '<div class="tut-back"><a href="index.html">← Tutorial home</a></div>'
            '<section class="chapter" id="reference">'
            '<div class="chapter-header">'
            '<span class="chapter-num">R · Reference &amp; tools</span>'
            "<h1>Quick reference</h1>"
            '<p class="chapter-subtitle">Terms, formulas, commands, and troubleshooting</p>'
            "</div>"
            f"{body}"
            "</section>"
        )
        return page_shell(
            "Quick reference",
            chapters,
            None,
            content,
            active_page="reference.html",
            locale="en",
            page="reference.html",
        )
    body = render_markdown(source)
    body = body.replace('href="site/', 'href="')
    body = rewrite_for_site(body)
    content = (
        '<div class="tut-back"><a href="index.html">← 教程首页</a></div>'
        '<section class="chapter" id="reference">'
        '<div class="chapter-header">'
        '<span class="chapter-num">R · 速查与工具</span>'
        "<h1>速查手册</h1>"
        '<p class="chapter-subtitle">术语、公式、命令与排错</p>'
        "</div>"
        f"{body}"
        "</section>"
    )
    return page_shell("速查手册", chapters, None, content, active_page="reference.html")


def checkpoints_page(chapters: list[dict], locale: str = "zh") -> str:
    """Build the checkpoints page; its source lives outside content and has no chapter number."""
    sources = LOCALE_SOURCES[locale]
    source = strip_lang_switch(sources["checkpoints"].read_text(encoding="utf-8"))
    if locale == "en":
        body = render_markdown(source, locale="en")
        body = body.replace('href="../site/en/', 'href="').replace('href="site/en/', 'href="')
        body = rewrite_for_site(body, locale="en")
        content = (
            '<div class="tut-back"><a href="index.html">← Tutorial home</a></div>'
            '<section class="chapter" id="checkpoints">'
            '<div class="chapter-header">'
            '<span class="chapter-num">G · Review &amp; mastery</span>'
            "<h1>Checkpoints</h1>"
            '<p class="chapter-subtitle">Six checkpoints: close the book and answer first, then run the tasks</p>'
            "</div>"
            f"{body}"
            "</section>"
        )
        return page_shell(
            "Checkpoints",
            chapters,
            None,
            content,
            active_page="checkpoints.html",
            locale="en",
            page="checkpoints.html",
        )
    body = render_markdown(source)
    body = body.replace('href="site/', 'href="')
    body = rewrite_for_site(body)
    content = (
        '<div class="tut-back"><a href="index.html">← 教程首页</a></div>'
        '<section class="chapter" id="checkpoints">'
        '<div class="chapter-header">'
        '<span class="chapter-num">G · 复习与掌握</span>'
        "<h1>学习关卡</h1>"
        '<p class="chapter-subtitle">六道关：先合书回答，再跑任务</p>'
        "</div>"
        f"{body}"
        "</section>"
    )
    return page_shell("学习关卡", chapters, None, content, active_page="checkpoints.html")


def advanced_page(chapters: list[dict], locale: str = "zh") -> str:
    """Build the elective topics page; it has no chapter number."""
    sources = LOCALE_SOURCES[locale]
    source = strip_lang_switch(sources["advanced"].read_text(encoding="utf-8"))
    if locale == "en":
        body = render_markdown(source, locale="en")
        body = body.replace('href="../site/en/', 'href="').replace('href="site/en/', 'href="')
        body = rewrite_for_site(body, locale="en")
        content = (
            '<div class="tut-back"><a href="index.html">← Tutorial home</a></div>'
            '<section class="chapter" id="advanced">'
            '<div class="chapter-header">'
            '<span class="chapter-num">A · Electives &amp; frontiers</span>'
            "<h1>Elective topics</h1>"
            '<p class="chapter-subtitle">Beyond the main track: first learn where the costs land</p>'
            "</div>"
            f"{body}"
            "</section>"
        )
        return page_shell(
            "Elective topics",
            chapters,
            None,
            content,
            active_page="advanced.html",
            locale="en",
            page="advanced.html",
        )
    body = render_markdown(source.replace("](site/", "](").replace('href="site/', 'href="'))
    body = rewrite_for_site(body)
    content = (
        '<div class="tut-back"><a href="index.html">← 教程首页</a></div>'
        '<section class="chapter" id="advanced">'
        '<div class="chapter-header">'
        '<span class="chapter-num">A · 选修与前沿</span>'
        "<h1>选修专题</h1>"
        '<p class="chapter-subtitle">主线之外，先知道代价落在哪</p>'
        "</div>"
        f"{body}"
        "</section>"
    )
    return page_shell("选修专题", chapters, None, content, active_page="advanced.html")


def version_demo_assets(
    demo_dir: Path, *, demo_css: Path, theme_js: Path, vendor_three: Path
) -> None:
    """Fingerprint shared demo CSS/JS references in the copied demo pages."""
    replacements = (
        ('href="demo.css"', f'href="{versioned_asset("demo.css", demo_css)}"'),
        ('src="theme.js"', f'src="{versioned_asset("theme.js", theme_js)}"'),
        (
            'src="../vendor/three.min.js"',
            f'src="{versioned_asset("../vendor/three.min.js", vendor_three)}"',
        ),
    )
    for page in sorted(demo_dir.glob("*.html")):
        text = page.read_text(encoding="utf-8")
        for old, new in replacements:
            text = text.replace(old, new)
        page.write_text(text, encoding="utf-8", newline="\n")


def _build_locale(
    locale: str,
    content_dir: Path,
    out_dir: Path,
    redirect_path: Path | None = None,
    write_redirect: bool = True,
) -> list[Path]:
    sources = LOCALE_SOURCES[locale]
    charts_dir = sources["charts"]
    chapters = load_sources(content_dir, locale=locale)
    if not chapters:
        raise ValueError("没有找到 v1 内容源" if locale == "zh" else "No v1 content sources found")
    validate_objective_exercises(chapters, locale=locale)
    check_chart_sources(chapters, locale=locale, charts_dir=charts_dir)
    out_dir.mkdir(parents=True, exist_ok=True)
    # Clean up artifacts left by the previous build so old files do not leak
    # into the site (for example, the removed search.json and book.md). The
    # Chinese build must never remove the English sub-site, and the English
    # build only touches its own output directory.
    for stale in (out_dir / "search.json",):
        if stale.is_file():
            stale.unlink()
    if locale == "zh":
        stale_book = out_dir.parent / "book.md"
        if stale_book.is_file():
            stale_book.unlink()
    # Rebuild asset directories from scratch: copytree merges, so diagrams
    # deleted from the source would otherwise stay in the site forever.
    for name in ("diagrams", "demos", "assets", "vendor", "charts"):
        stale_dir = out_dir / name
        if stale_dir.is_dir():
            shutil.rmtree(stale_dir)
    if not LANG_SWITCH_SCRIPT.is_file():
        raise FileNotFoundError(f"缺少语言切换脚本: {LANG_SWITCH_SCRIPT}")
    shutil.copy2(LANG_SWITCH_SCRIPT, out_dir / "lang-switch.js")
    shutil.copy2(sources["theme"], out_dir / "theme.css")
    shutil.copy2(sources["layout"], out_dir / "tutorial.css")
    if sources["diagram_anim"].exists():
        shutil.copy2(sources["diagram_anim"], out_dir / "diagram-anim.css")
    if sources["demos"].exists():
        shutil.copytree(sources["demos"], out_dir / "demos", dirs_exist_ok=True)
        version_demo_assets(
            out_dir / "demos",
            demo_css=sources["demos"] / "demo.css",
            theme_js=sources["demos"] / "theme.js",
            vendor_three=sources["vendor"] / "three.min.js",
        )
    if sources["diagrams"].exists():
        shutil.copytree(sources["diagrams"], out_dir / "diagrams", dirs_exist_ok=True)
    if sources["assets"].exists():
        shutil.copytree(sources["assets"], out_dir / "assets", dirs_exist_ok=True)
    if sources["vendor"].exists():
        shutil.copytree(sources["vendor"], out_dir / "vendor", dirs_exist_ok=True)
    if charts_dir.exists():
        shutil.copytree(charts_dir, out_dir / "charts", dirs_exist_ok=True)
        # Node unit tests do not ship with the site; the site only runs in the browser.
        shutil.rmtree(out_dir / "charts" / "tests", ignore_errors=True)
    write_chart_data_bundle(out_dir / "charts" / "data", charts_dir / "data")

    written = []
    for index, chapter in enumerate(chapters):
        path = out_dir / page_name(chapter)
        path.write_text(
            chapter_page(chapter, chapters, index, locale=locale),
            encoding="utf-8",
            newline="\n",
        )
        written.append(path)
    (out_dir / "index.html").write_text(
        index_page(chapters, locale=locale), encoding="utf-8", newline="\n"
    )
    (out_dir / "exercises.html").write_text(
        exercises_page(chapters, locale=locale), encoding="utf-8", newline="\n"
    )
    (out_dir / "reference.html").write_text(
        reference_page(chapters, locale=locale), encoding="utf-8", newline="\n"
    )
    (out_dir / "glossary.html").write_text(
        glossary_page(chapters, locale=locale), encoding="utf-8", newline="\n"
    )
    (out_dir / "matrix.html").write_text(
        matrix_page(chapters, locale=locale), encoding="utf-8", newline="\n"
    )
    (out_dir / "checkpoints.html").write_text(
        checkpoints_page(chapters, locale=locale), encoding="utf-8", newline="\n"
    )
    (out_dir / "advanced.html").write_text(
        advanced_page(chapters, locale=locale), encoding="utf-8", newline="\n"
    )
    search_index_text = search_index_js(chapters, locale=locale)
    search_index_src = f"search-index.js?v={text_digest(search_index_text)}"
    (out_dir / "search.html").write_text(
        search_page(chapters, locale=locale, search_index_src=search_index_src),
        encoding="utf-8",
        newline="\n",
    )
    (out_dir / "search-index.js").write_text(
        search_index_text,
        encoding="utf-8",
        newline="\n",
    )
    written += [
        out_dir / "index.html",
        out_dir / "exercises.html",
        out_dir / "reference.html",
        out_dir / "glossary.html",
        out_dir / "matrix.html",
        out_dir / "checkpoints.html",
        out_dir / "advanced.html",
        out_dir / "search.html",
        out_dir / "search-index.js",
    ]
    # docs/index.html is a single redirect and is generated by the build to avoid
    # a hand-written copy drifting. By default it is written one level above
    # out_dir (for test temp directories); main() passes the real path. The
    # English sub-build never writes it, so it cannot overwrite the Chinese one.
    if write_redirect:
        redirect = redirect_path if redirect_path is not None else out_dir.parent / "index.html"
        redirect.write_text(redirect_page(), encoding="utf-8", newline="\n")
        written.append(redirect)
    return written


def build_site(
    content_dir: Path = DEFAULT_CONTENT,
    out_dir: Path = DEFAULT_OUT,
    redirect_path: Path | None = None,
) -> list[Path]:
    """Build the Chinese site at ``out_dir`` and the English site at ``out_dir/en``.

    Returns the 59 Chinese output paths (chapters, tool pages, search index and
    redirect) just like the single-language builder did.
    """
    written = _build_locale(
        "zh", content_dir, out_dir, redirect_path=redirect_path, write_redirect=True
    )
    _build_locale("en", EN_CONTENT, out_dir / EN_OUT_NAME, write_redirect=False)
    return written


def main() -> None:
    parser = argparse.ArgumentParser(description="生成 MiniLLM-Lab v1 教程（中/英双语）")
    parser.add_argument("--content", type=Path, default=DEFAULT_CONTENT)
    parser.add_argument("--out", type=Path, default=DEFAULT_OUT)
    args = parser.parse_args()
    written = build_site(
        args.content,
        args.out,
        redirect_path=BASE_DIR / "index.html",
    )
    print(
        f"generated {len(written)} files in {args.out} (v{SITE_VERSION}); "
        f"English site in {args.out / EN_OUT_NAME}"
    )


if __name__ == "__main__":
    main()
