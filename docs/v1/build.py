"""LLM-Lab v1 tutorial generator.

单一内容源：docs/v1/content/*.md
输出：
- docs/v1/site/*.html   分章 HTML（含侧栏、练习、图表）
- docs/v1/site/index.html
- docs/v1/site/exercises.html
- docs/v1/book.md       整书 Markdown

内容源采用 YAML front matter + 正文；正文允许保留受控 HTML 片段
（图表、折叠答案）。代码块统一用围栏语法，由生成器补上语言标签
和复制按钮。
"""

from __future__ import annotations

import argparse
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

ROOT = Path(__file__).resolve().parents[2]
DEFAULT_CONTENT = Path(__file__).resolve().parent / "content"
DEFAULT_OUT = Path(__file__).resolve().parent / "site"
THEME = Path(__file__).resolve().parent / "theme.css"
LAYOUT = Path(__file__).resolve().parent / "v1.css"
DIAGRAM_ANIM = ROOT / "docs" / "v1" / "diagram-anim.css"
DEMOS = ROOT / "docs" / "v1" / "demos"
ASSETS = Path(__file__).resolve().parent / "assets"
# 章节里引用的教学插图（`docs/diagrams/*.svg`）。构建时整目录复制进 site/，
# 让 `docs/v1/site/` 成为可以单独拷走/部署的完整站点。
DIAGRAMS = ROOT / "docs" / "diagrams"
# 站点版本保存在同目录 VERSION 文件；每次修改先计算并递增（见 bump_version.py）。
VERSION_FILE = Path(__file__).resolve().parent / "VERSION"
SITE_VERSION = VERSION_FILE.read_text(encoding="utf-8").strip()
if not re.fullmatch(r"\d+\.\d+\.\d+", SITE_VERSION):
    raise ValueError(f"{VERSION_FILE}: 版本号必须是 X.Y.Z，实际为 {SITE_VERSION!r}")
MD = MarkdownIt("commonmark", {"html": True}).enable("table")


def version_line() -> str:
    """侧栏与首页作者行下方的版本标识，保持两处文案和数字一致。"""
    return f'<span class="v1-version-line">版本：{SITE_VERSION}</span>'


CODE_LABELS = {
    "text": "终端",
    "bash": "终端",
    "shell": "终端",
    "console": "终端",
    "cmd": "终端",
    "python": "Python",
    "json": "JSON",
    "yaml": "YAML",
    "sql": "SQL",
}

PLAIN_LANGUAGES = {"", "text", "plain", "output"}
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


def code_card(language: str, code: str) -> str:
    label = CODE_LABELS.get(language, language.upper() or "文本")
    return (
        '<div class="code-block">\n'
        f'<div class="code-header"><span class="code-lang">{label}</span>'
        '<button class="copy-btn">复制</button></div>\n'
        f'<pre><code class="language-{language}">{highlighted_code(language, code)}</code></pre>\n'
        "</div>"
    )


def render_fence(renderer, tokens, idx, options, env):
    """把围栏代码块渲染成带语言标签和复制按钮的卡片。"""
    token = tokens[idx]
    language = token.info.strip().split()[0] if token.info.strip() else "text"
    return code_card(language, token.content)


MD.add_render_rule("fence", render_fence)

FENCE_IN_HTML = re.compile(
    r"^[ \t]*```([A-Za-z0-9_+-]*)[ \t]*\n(.*?)\n[ \t]*```[ \t]*$",
    re.S | re.M,
)
INLINE_CODE = re.compile(r"`([^`\n]+)`")
PRE_BLOCK = re.compile(r"<pre\b.*?</pre>", re.S | re.I)


def render_inline_code(block: str) -> str:
    """把 HTML 块里的行内反引号转成 <code>，<pre> 内的代码保持原样。"""
    parts: list[str] = []
    cursor = 0
    for match in PRE_BLOCK.finditer(block):
        parts.append(INLINE_CODE.sub(r"<code>\1</code>", block[cursor : match.start()]))
        parts.append(match.group(0))
        cursor = match.end()
    parts.append(INLINE_CODE.sub(r"<code>\1</code>", block[cursor:]))
    return "".join(parts)


def render_markdown(body: str) -> str:
    """渲染 Markdown；同时支持写在 HTML 容器里的围栏和行内代码。

    Markdown 的 HTML 块会原样透传，围栏与反引号写在
    <div class="...">、<details> 里时不会被解析。这里在渲染前
    先把围栏替换成代码卡片，再把行内反引号转成 <code>。
    """
    tokens = MD.parse(body)
    for token in tokens:
        if token.type != "html_block":
            continue
        if "```" in token.content:
            token.content = FENCE_IN_HTML.sub(
                lambda match: code_card(match.group(1) or "text", match.group(2)),
                token.content,
            )
        if "`" in token.content:
            token.content = render_inline_code(token.content)
    return MD.renderer.render(tokens, MD.options, {})


def read_source(path: Path) -> tuple[dict, str]:
    text = path.read_text(encoding="utf-8")
    if not text.startswith("---"):
        raise ValueError(f"{path}: 缺少 YAML front matter")
    _, front, body = text.split("---", 2)
    meta = yaml.safe_load(front) or {}
    for key in (
        "id",
        "order",
        "number",
        "section",
        "title",
        "subtitle",
        "level",
        "duration",
        "prereq",
    ):
        if key not in meta:
            raise ValueError(f"{path}: front matter 缺少 {key}")
    return meta, body.lstrip("\n")


def load_sources(content_dir: Path) -> list[dict]:
    chapters = []
    for path in sorted(content_dir.glob("*.md")):
        meta, body = read_source(path)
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


def rewrite_for_site(body: str) -> str:
    body = body.replace('src="site/assets/', 'src="assets/')
    body = body.replace('href="../site/demos/', 'href="demos/')
    body = body.replace('href="site/demos/', 'href="demos/')
    body = body.replace('src="../diagrams/', 'src="diagrams/')
    body = body.replace('href="../diagrams/', 'href="diagrams/')
    return body


def rewrite_for_book(body: str) -> str:
    body = body.replace("](../site/demos/", "](site/demos/")
    body = body.replace('href="../site/demos/', 'href="site/demos/')
    # book.md 位于 docs/v1/，章节页在 site/ 下，站内链接要补 site/ 前缀。
    return re.sub(
        r'href="((?:ch\d+b?|basics)\.html(?:#[^"]*)?)"',
        r'href="site/\1"',
        body,
    )


def sidebar(chapters: list[dict], current: str | None = None) -> str:
    parts = [
        '<aside class="v1-sidebar">',
        f'<div class="v1-brand"><a href="index.html" title="返回教程首页"><strong>LLM-Lab 系统</strong><span>零基础 AI 大模型开发学习教程</span><span>作者：彭涛</span>{version_line()}</a></div>',
        '<nav class="v1-nav">',
    ]
    last_section = None
    for chapter in chapters:
        section = str(chapter["section"])
        if section != last_section:
            if last_section is not None:
                parts.append("</div>")
            parts.append(f'<div class="v1-group">{html.escape(section)}</div><div>')
            last_section = section
        active = ' class="active"' if chapter["id"] == current else ""
        anchor = "basic0" if chapter["id"] == "basics" else chapter["id"]
        parts.append(
            f'<a{active} data-chapter="{chapter["id"]}" href="{page_name(chapter)}#{anchor}">'
            f'<span class="v1-num">{html.escape(str(chapter["number"]))}</span>'
            f"{html.escape(str(chapter['title']))}</a>"
        )
    if last_section is not None:
        parts.append("</div>")
    parts += [
        '<div class="v1-group">练习与工具</div>',
        '<div><a href="search.html">⌕ 搜索教程</a>',
        '<a href="exercises.html">✎ 章节练习索引</a>',
        '<a href="../book.md">▤ 整书 Markdown</a></div>',
        "</nav>",
        "</aside>",
    ]
    return "\n".join(parts)


def page_shell(title: str, chapters: list[dict], current: str | None, content: str) -> str:
    current_attr = html.escape(current or "")
    return f"""<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{html.escape(title)} · LLM-Lab v1</title>
<link rel="icon" href="assets/favicon.svg" type="image/svg+xml">
<link rel="stylesheet" href="theme.css">
<link rel="stylesheet" href="v1.css">
<link rel="stylesheet" href="diagram-anim.css">
</head>
<body data-chapter="{current_attr}">
<div class="v1-layout">
{sidebar(chapters, current)}
<main class="v1-main">
<div class="v1-content">
{content}
</div>
</main>
</div>
<script>
// 关闭浏览器的滚动位置恢复；加载与同页点击都显式跳到章节锚点。
(function () {{
  if ('scrollRestoration' in history) history.scrollRestoration = 'manual';
  function jump(hash) {{
    var node = hash ? document.getElementById(hash.slice(1)) : null;
    var root = document.documentElement;
    var previous = root.style.scrollBehavior;
    root.style.scrollBehavior = 'auto';  // 临时关掉 smooth，保证跳转立即到位
    if (node) node.scrollIntoView(); else window.scrollTo(0, 0);
    root.style.scrollBehavior = previous;
  }}
  window.__llmLabJump = jump;
  // 当前章节对齐到吸顶品牌栏的下沿；滚到列表边界就停，不补空白。
  function alignActive() {{
    var box = document.querySelector('.v1-sidebar');
    var brand = box && box.querySelector('.v1-brand');
    var active = box && box.querySelector('a.active');
    if (!box || !brand || !active) return;
    var delta = active.getBoundingClientRect().top - brand.getBoundingClientRect().bottom;
    box.scrollTop = Math.max(0, box.scrollTop + delta);
  }}
  window.__llmLabAlignActive = alignActive;
  // 被吸顶品牌栏截断的分组标题只露出一半，直接隐藏，避免半截字。
  function markClippedGroups() {{
    var sidebarBox = document.querySelector('.v1-sidebar');
    var brand = sidebarBox && sidebarBox.querySelector('.v1-brand');
    if (!sidebarBox || !brand) return;
    var limit = brand.getBoundingClientRect().bottom;
    sidebarBox.querySelectorAll('.v1-group').forEach(function (group) {{
      var rect = group.getBoundingClientRect();
      group.classList.toggle('is-clipped', rect.top < limit && rect.bottom > limit);
    }});
  }}
  var scrollTicking = false;
  var sidebarBox = document.querySelector('.v1-sidebar');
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
  // 点击当前章节的侧栏项不会触发导航，这里显式回到章节开头。
  document.querySelectorAll('.v1-nav a[data-chapter]').forEach(function (link) {{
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
      button.textContent = '已复制';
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
  document.querySelectorAll('.v1-nav a[data-chapter]').forEach(function (link) {{
    if (visited.indexOf(link.dataset.chapter) >= 0) link.classList.add('visited');
  }});
}})();
</script>
</body>
</html>
"""


def plain_text(value: str) -> str:
    value = re.sub(r"<[^>]+>", " ", value)
    value = html.unescape(value)
    return re.sub(r"\s+", " ", value).strip()


def chapter_meta(chapter: dict, lookup: dict[str, dict]) -> str:
    parts = [f'<span class="v1-badge">{html.escape(str(chapter["level"]))}</span>']
    parts.append(f"<span>⏱ {int(chapter['duration'])} 分钟</span>")
    prereq = chapter.get("prereq") or []
    if prereq:
        links = "、".join(
            f'<a href="{page_name(lookup[item])}">{html.escape(str(lookup[item]["title"]))}</a>'
            for item in prereq
            if item in lookup
        )
        if links:
            parts.append(f"<span>前置：{links}</span>")
    return '<div class="chapter-meta">' + "".join(parts) + "</div>"


def objectives_block(chapter: dict) -> str:
    objectives = chapter.get("objectives") or []
    if not objectives:
        return ""
    items = "".join(f"<li>{html.escape(str(item))}</li>" for item in objectives)
    return f'<div class="chapter-objectives"><strong>本章目标</strong><ul>{items}</ul></div>'


def chapter_body(chapter: dict) -> str:
    body = chapter["_body"]
    if chapter.get("format") == "markdown":
        body = render_markdown(body)
    return body


def chapter_page(chapter: dict, chapters: list[dict], index: int) -> str:
    lookup = {item["id"]: item for item in chapters}
    if chapter["id"] == "basics":
        body = rewrite_for_site(chapter_body(chapter))
        content = (
            '<div class="v1-back"><a href="index.html">← 教程首页</a></div>'
            + chapter_meta(chapter, lookup)
            + objectives_block(chapter)
            + body
        )
    else:
        body = rewrite_for_site(chapter_body(chapter))
        content = (
            '<div class="v1-back"><a href="index.html">← 教程首页</a></div>'
            f'<section class="chapter" id="{html.escape(chapter["id"])}">'
            '<div class="chapter-header">'
            f'<span class="chapter-num">{html.escape(str(chapter["number"]))} · {html.escape(str(chapter["section"]))}</span>'
            f"<h1>{html.escape(str(chapter['title']))}</h1>"
            f'<p class="chapter-subtitle">{html.escape(str(chapter["subtitle"]))}</p>'
            "</div>" + chapter_meta(chapter, lookup) + objectives_block(chapter) + f"{body}"
            "</section>"
        )

    previous = chapters[index - 1] if index > 0 else None
    following = chapters[index + 1] if index + 1 < len(chapters) else None
    pager = ['<nav class="v1-pager">']
    if previous:
        pager.append(
            f'<a href="{page_name(previous)}">← {html.escape(str(previous["number"]))} '
            f"{html.escape(str(previous['title']))}</a>"
        )
    else:
        pager.append("<span>已经是第一章</span>")
    if following:
        pager.append(
            f'<a href="{page_name(following)}">{html.escape(str(following["number"]))} '
            f"{html.escape(str(following['title']))} →</a>"
        )
    else:
        pager.append('<span><a href="exercises.html">去练习索引 →</a></span>')
    pager.append("</nav>")
    content += "\n" + "\n".join(pager)
    return page_shell(str(chapter["title"]), chapters, chapter["id"], content)


def index_page(chapters: list[dict]) -> str:
    cards = []
    last_section = None
    for chapter in chapters:
        section = str(chapter["section"])
        if section != last_section:
            if last_section is not None:
                cards.append("</div>")
            cards.append(f'<h2>{html.escape(section)}</h2><div class="v1-grid">')
            last_section = section
        labs = chapter.get("labs") or []
        detail = f"{chapter['number']} · {chapter['level']} · {int(chapter['duration'])} 分钟"
        if labs:
            detail += f" · {len(labs)} 个 lab"
        cards.append(
            f'<a class="v1-card" href="{page_name(chapter)}"><strong>{html.escape(str(chapter["title"]))}</strong>'
            f'<span class="v1-card-subtitle">{html.escape(str(chapter["subtitle"]))}</span>'
            f'<span class="v1-card-meta">{html.escape(detail)}</span></a>'
        )
    if last_section is not None:
        cards.append("</div>")
    content = f"""
<div class="v1-hero">
  <div class="v1-kicker">LLM-Lab 系统 · 零基础 AI 大模型开发学习教程<span class="v1-kicker-sub">作者：彭涛</span>{version_line()}</div>
  <h1>从向量到语言模型</h1>
</div>
<div class="v1-grid" style="margin-bottom:22px">
  <a class="v1-card" href="search.html"><strong>⌕ 搜索教程</strong><span>按标题与正文关键词查找</span></a>
  <a class="v1-card" href="exercises.html"><strong>✎ 章节练习索引</strong><span>按章跳转到练习与折叠答案</span></a>
  <a class="v1-card" href="../book.md"><strong>▤ 整书 Markdown</strong><span>由同一内容源生成</span></a>
</div>
{"".join(cards)}
<p class="v1-note">全 36 章共享单一内容源：正文用 Markdown，图表与折叠答案保留受控 HTML；
代码块由生成器补语言标签和复制按钮。改动内容源后运行
<code>uv run python docs/v1/build.py</code> 重新生成站点与整书。</p>
"""
    return page_shell("教程首页", chapters, None, content)


def exercises_page(chapters: list[dict]) -> str:
    cards = []
    for chapter in chapters:
        if not chapter["_has_exercises"]:
            continue
        anchor = "basic0" if chapter["id"] == "basics" else f"exercises-{chapter['id']}"
        cards.append(
            f'<a class="v1-card" href="{page_name(chapter)}#{anchor}">'
            f"<strong>{html.escape(str(chapter['number']))} · {html.escape(str(chapter['title']))}</strong>"
            f'<span class="v1-card-subtitle">{html.escape(str(chapter["subtitle"]))}</span></a>'
        )
    content = (
        """
<div class="v1-hero">
  <div class="v1-kicker">PRACTICE INDEX</div>
  <h1>章节练习索引</h1>
  <p>先合上答案写，再展开检查。答案就在各章末尾的「参考答案」里。</p>
</div>
<div class="v1-grid">
"""
        + "".join(cards)
        + """
</div>
<p class="v1-note">练习正文来自各章内容源，不单独维护第二份题目。</p>
"""
    )
    return page_shell("章节练习索引", chapters, None, content)


def search_entries(chapters: list[dict]) -> list[dict]:
    entries = []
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


def search_page(chapters: list[dict]) -> str:
    """搜索页。

    索引**内联在页面里**而不是单独一份 JSON：教程站点要能直接用
    ``file://`` 打开，浏览器的跨源策略会拦截 ``fetch("search.json")``。
    早先额外生成的 ``search.json`` 没有任何消费者，属于重复数据，已移除。
    """
    payload = json.dumps(search_entries(chapters), ensure_ascii=False)
    content = f"""
<div class="v1-hero">
  <div class="v1-kicker">SEARCH</div>
  <h1>搜索教程</h1>
  <p>按标题、副标题、章节名或正文关键词搜索；结果是章节级入口。</p>
</div>
<div class="v1-search">
  <input id="searchInput" type="search" autocomplete="off" placeholder="例如：注意力、KV Cache、LoRA、SFT…">
  <div id="searchResults" class="v1-search-results"><p class="v1-note">输入关键词开始搜索。</p></div>
</div>
<script>
const V1_INDEX = {payload};
const input = document.getElementById('searchInput');
const results = document.getElementById('searchResults');
function renderSearch() {{
  const query = input.value.trim().toLowerCase();
  if (!query) {{
    results.innerHTML = '<p class="v1-note">输入关键词开始搜索。</p>';
    return;
  }}
  const tokens = query.split(/\\s+/).filter(Boolean);
  const hits = V1_INDEX.map(function (item) {{
    const haystack = [item.number, item.title, item.subtitle, item.section, item.text].join(' ').toLowerCase();
    const score = tokens.reduce(function (sum, token) {{
      return sum + (item.title.toLowerCase().includes(token) ? 5 : 0)
        + (item.subtitle.toLowerCase().includes(token) ? 3 : 0)
        + (haystack.includes(token) ? 1 : 0);
    }}, 0);
    return {{ item: item, score: score }};
  }}).filter(function (hit) {{ return hit.score > 0; }})
    .sort(function (a, b) {{ return b.score - a.score; }})
    .slice(0, 20);
  if (!hits.length) {{
    results.innerHTML = '<p class="v1-note">没有找到匹配章节。</p>';
    return;
  }}
  results.innerHTML = hits.map(function (hit) {{
    const item = hit.item;
    return '<a class="v1-card" href="' + item.url + '">'
      + '<strong>' + item.number + ' · ' + item.title + '</strong>'
      + '<span class="v1-card-subtitle">' + item.subtitle + '</span>'
      + '<span class="v1-card-meta">' + item.section + ' · ' + item.level + ' · ' + item.duration + ' 分钟</span></a>';
  }}).join('');
}}
input.addEventListener('input', renderSearch);
input.focus();
</script>
"""
    return page_shell("搜索教程", chapters, None, content)


def book_markdown(chapters: list[dict]) -> str:
    lines = [
        "# LLM-Lab v1 教程",
        "",
        "> 由 `docs/v1/content/` 生成；正文中的 HTML 片段用于图表和折叠答案。",
        "",
        "## 目录",
        "",
    ]
    for chapter in chapters:
        lines.append(f"- {chapter['number']} {chapter['title']}（`{page_name(chapter)}`）")
    lines.append("")
    for chapter in chapters:
        lines += [
            f"# {chapter['number']} {chapter['title']}",
            "",
            f"> {chapter['subtitle']}",
            "",
            rewrite_for_book(chapter["_body"]).strip(),
            "",
        ]
    return "\n".join(lines)


def redirect_page() -> str:
    """``docs/index.html``：把仓库根下的访问跳到 v1 站点。"""
    return """<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>LLM-Lab 教程</title>
<meta http-equiv="refresh" content="0; url=v1/site/index.html">
<style>
body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; display: flex; align-items: center; justify-content: center; height: 100vh; margin: 0; background: #FAF8F5; color: #1A1F2E; }
.redirect-box { text-align: center; }
.redirect-box h1 { font-size: 24px; margin-bottom: 12px; }
.redirect-box a { color: #4F46E5; text-decoration: none; font-weight: 600; }
.redirect-box .alt { margin-top: 10px; font-size: 14px; }
</style>
</head>
<body>
<div class="redirect-box">
  <h1>LLM-Lab 教程</h1>
  <p><a href="v1/site/index.html">如果没有自动跳转，请点击这里</a></p>
  <p class="alt"><a href="build/site/index.html">工程课：从零构建 LLM-Lab</a></p>
</div>
</body>
</html>
"""


def build_site(
    content_dir: Path = DEFAULT_CONTENT,
    out_dir: Path = DEFAULT_OUT,
    redirect_path: Path | None = None,
) -> list[Path]:
    chapters = load_sources(content_dir)
    if not chapters:
        raise ValueError("没有找到 v1 内容源")
    out_dir.mkdir(parents=True, exist_ok=True)
    # 清理上一版遗留的产物，避免旧文件混进站点（例如已废弃的 search.json）
    for stale in out_dir.glob("search.json"):
        stale.unlink()
    shutil.copy2(THEME, out_dir / "theme.css")
    shutil.copy2(LAYOUT, out_dir / "v1.css")
    if DIAGRAM_ANIM.exists():
        shutil.copy2(DIAGRAM_ANIM, out_dir / "diagram-anim.css")
    if DEMOS.exists():
        shutil.copytree(DEMOS, out_dir / "demos", dirs_exist_ok=True)
    if DIAGRAMS.exists():
        shutil.copytree(DIAGRAMS, out_dir / "diagrams", dirs_exist_ok=True)
    if ASSETS.exists():
        shutil.copytree(ASSETS, out_dir / "assets", dirs_exist_ok=True)

    written = []
    for index, chapter in enumerate(chapters):
        path = out_dir / page_name(chapter)
        path.write_text(chapter_page(chapter, chapters, index), encoding="utf-8")
        written.append(path)
    (out_dir / "index.html").write_text(index_page(chapters), encoding="utf-8")
    (out_dir / "exercises.html").write_text(exercises_page(chapters), encoding="utf-8")
    (out_dir / "search.html").write_text(search_page(chapters), encoding="utf-8")
    (out_dir.parent / "book.md").write_text(book_markdown(chapters), encoding="utf-8")
    # docs/index.html 只做一次跳转；由构建生成，避免手写副本漂移。
    # 默认写到 out_dir 的上一级（测试用临时目录），正式构建由 main() 指定 docs/index.html。
    redirect = redirect_path if redirect_path is not None else out_dir.parent / "index.html"
    redirect.write_text(redirect_page(), encoding="utf-8")
    written += [
        out_dir / "index.html",
        out_dir / "exercises.html",
        out_dir / "search.html",
        out_dir.parent / "book.md",
        redirect,
    ]
    return written


def main() -> None:
    parser = argparse.ArgumentParser(description="生成 LLM-Lab v1 教程")
    parser.add_argument("--content", type=Path, default=DEFAULT_CONTENT)
    parser.add_argument("--out", type=Path, default=DEFAULT_OUT)
    args = parser.parse_args()
    written = build_site(
        args.content,
        args.out,
        redirect_path=Path(__file__).resolve().parents[2] / "docs" / "index.html",
    )
    print(f"generated {len(written)} files in {args.out} (v{SITE_VERSION})")


if __name__ == "__main__":
    main()
