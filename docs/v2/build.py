"""MiniLLM-Lab v2 tutorial generator (incremental V2).

单一内容源：docs/v2/content/*.md
输出：
- docs/v2/site/*.html   分章 HTML（含侧栏、练习、图表）
- docs/v2/site/index.html
- docs/v2/site/exercises.html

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
REFERENCE = Path(__file__).resolve().parent / "reference.md"
CHECKPOINTS = Path(__file__).resolve().parent / "checkpoints.md"
ADVANCED = Path(__file__).resolve().parent / "advanced.md"
DEFAULT_OUT = Path(__file__).resolve().parent / "site"
THEME = Path(__file__).resolve().parent / "theme.css"
LAYOUT = Path(__file__).resolve().parent / "tutorial.css"
DIAGRAM_ANIM = Path(__file__).resolve().parent / "diagram-anim.css"
DEMOS = Path(__file__).resolve().parent / "demos"
ASSETS = Path(__file__).resolve().parent / "assets"
# 章节里引用的教学插图（`docs/diagrams/*.svg`）。构建时整目录复制进 site/，
# 让 `docs/v2/site/` 成为可以单独拷走/部署的完整站点。
DIAGRAMS = Path(__file__).resolve().parent / "diagrams"
# 共享的 three.js（交互演示页与图表运行时都用它），构建时复制到 site/vendor/。
VENDOR = Path(__file__).resolve().parent / "vendor"
# 图表运行时、图表模块与数据快照；构建时整目录复制进 site/charts/。
CHARTS = Path(__file__).resolve().parent / "charts"
# 站点版本保存在同目录 VERSION 文件；每次修改先计算并递增（见 bump_version.py）。
VERSION_FILE = Path(__file__).resolve().parent / "VERSION"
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
MD = MarkdownIt("commonmark", {"html": True}).enable("table")


def version_line() -> str:
    """侧栏与首页作者行下方的版本标识；教程版与共享代码版分开显示。"""
    return f'<span class="tut-version-line">教程版：{SITE_VERSION} · 代码版：{CODE_VERSION}</span>'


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
        "path",
        "duration",
        "prereq",
        "math_level",
        "code_level",
        "visual_min",
        "practice_min",
    ):
        if key not in meta:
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
            raise ValueError(f"{path}: {key} 必须是整数") from exc
        if not low <= value <= high:
            raise ValueError(f"{path}: {key}={value} 超出范围 {low}–{high}")
        meta[key] = value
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
    # 图表挂载点的静态回退路径：运行时按站点根拼，这里同样去掉 ../ 前缀。
    body = body.replace('data-fallback="../diagrams/', 'data-fallback="diagrams/')
    return body


def sidebar(
    chapters: list[dict], current: str | None = None, active_page: str | None = None
) -> str:
    parts = [
        '<aside class="tut-sidebar" id="tut-sidebar">',
        '<button class="tut-sidebar-close" type="button" aria-label="关闭目录">×</button>',
        f'<div class="tut-brand"><a href="index.html" title="返回教程首页"><strong>MiniLLM-Lab 系统</strong><span>零基础 AI 大模型开发学习教程</span><span>V2 教程版</span><span>作者：彭涛</span>{version_line()}</a></div>',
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
            f"{html.escape(str(chapter['title']))}</a>"
        )
    if last_section is not None:
        parts.append("</div>")
    parts.append('<div class="tut-group">练习与工具</div><div>')
    tools = (
        ("search.html", "⌕ 搜索教程"),
        ("exercises.html", "✎ 章节练习索引"),
        ("reference.html", "⌘ 速查手册"),
        ("matrix.html", "▦ 目标-练习矩阵"),
        ("checkpoints.html", "◇ 学习关卡"),
        ("advanced.html", "◇ 选修专题"),
    )
    for href, label in tools:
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
) -> str:
    current_attr = html.escape(current or "")
    # 只有含图的页面才加载图表运行时：three.js 约 600KB，不该拖慢没有图的章节。
    chart_head = '<link rel="stylesheet" href="charts/runtime.css">' if has_charts else ""
    chart_scripts = ""
    if has_charts:
        chart_scripts = (
            '\n<script src="vendor/three.min.js"></script>\n'
            '<script src="charts/runtime.js"></script>'
        )
    return f"""<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{html.escape(title)} · MiniLLM-Lab 教程</title>
<link rel="icon" href="assets/favicon.svg" type="image/svg+xml">
<link rel="stylesheet" href="theme.css">
<link rel="stylesheet" href="tutorial.css">
<link rel="stylesheet" href="diagram-anim.css">
{chart_head}
</head>
<body data-chapter="{current_attr}">
<div class="tut-layout">
{sidebar(chapters, current, active_page)}
<button class="tut-menu-btn" type="button" aria-controls="tut-sidebar" aria-expanded="false">☰ 目录</button>
<main class="tut-main">
<div class="tut-content">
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
    var box = document.querySelector('.tut-sidebar');
    var brand = box && box.querySelector('.tut-brand');
    var active = box && box.querySelector('a.active');
    if (!box || !brand || !active) return;
    var delta = active.getBoundingClientRect().top - brand.getBoundingClientRect().bottom;
    box.scrollTop = Math.max(0, box.scrollTop + delta);
  }}
  window.__llmLabAlignActive = alignActive;
  // 被吸顶品牌栏截断的分组标题只露出一半，直接隐藏，避免半截字。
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
  // 点击当前章节的侧栏项不会触发导航，这里显式回到章节开头。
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
      button.textContent = '已复制';
      setTimeout(function () {{ button.textContent = old; }}, 1200);
    }});
  }});
}});
(function () {{
  var key = 'llm-lab-v2-progress';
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
</script>
{interaction_js()}{chart_scripts}
</body>
</html>
"""


def plain_text(value: str) -> str:
    value = re.sub(r"<[^>]+>", " ", value)
    value = html.unescape(value)
    return re.sub(r"\s+", " ", value).strip()


def exercise_questions(chapter: dict) -> list[str]:
    """从章节 HTML 练习块中取出问题文本（不含答案）。"""
    body = chapter["_body"]
    match = re.search(r'id="exercises-[^"]+">(.*?)<details>', body, re.S)
    if not match:
        return []
    return [plain_text(item).strip() for item in re.findall("<li>(.*?)</li>", match.group(1), re.S)]


def objective_exercises(chapter: dict) -> list[list[int]]:
    """返回 front matter 里人工审定的「目标 → 练习编号」映射。"""
    raw = chapter.get("objective_exercises") or []
    mapping: list[list[int]] = []
    for entry in raw:
        if isinstance(entry, (int, str)):
            mapping.append([int(entry)])
            continue
        mapping.append([int(item) for item in entry])
    return mapping


def validate_objective_exercises(chapters: list[dict]) -> None:
    """校验目标-练习映射：长度相等、目标非空、编号指向真实练习。"""
    for chapter in chapters:
        objectives = list(chapter.get("objectives") or [])
        questions = exercise_questions(chapter)
        mapping = objective_exercises(chapter)
        if len(mapping) != len(objectives):
            raise ValueError(
                f"{chapter['id']} 的 objective_exercises 长度 {len(mapping)} "
                f"与 objectives 数量 {len(objectives)} 不一致"
            )
        for index, refs in enumerate(mapping):
            if not refs:
                raise ValueError(f"{chapter['id']} 第 {index + 1} 条目标没有映射练习")
            for number in refs:
                if number < 1 or number > len(questions):
                    raise ValueError(
                        f"{chapter['id']} 第 {index + 1} 条目标映射了不存在的练习 {number}"
                        f"（本章共 {len(questions)} 道）"
                    )


def matrix_page(chapters: list[dict]) -> str:
    """生成目标-练习矩阵：只展示 front matter 里人工审定的映射。"""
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
                    parts.append(
                        f'<a href="{page_name(chapter)}#{anchor}">练习 {number}</a> '
                        f"{html.escape(display)}"
                    )
                practice = "<br>".join(parts)
            else:
                practice = '<span class="tut-note">暂无单独对应练习（见本章其余练习）</span>'
            rows.append(
                f"<tr><td>{link}</td><td>{html.escape(objective)}</td><td>{practice}</td></tr>"
            )
    content = (
        '<div class="tut-hero">'
        '<div class="tut-kicker">OBJECTIVE MATRIX</div>'
        "<h1>目标-练习矩阵</h1>"
        f"<p>按每章 front matter 的人工审定映射展示；共 {len(chapters)} 章、"
        f"{objective_total} 条目标、{exercise_total} 道练习。最后一道练习通常是可运行任务。</p>"
        "</div>"
        '<div class="table-wrap"><table><thead><tr><th>章节</th><th>学习目标</th><th>对应练习</th></tr></thead><tbody>'
        + "".join(rows)
        + "</tbody></table></div>"
        '<p class="tut-note">映射引用的是人工审定关系，不替代正文审阅；语义覆盖仍由章节审读与 pytest 质量门槛共同检查。</p>'
    )
    return page_shell("目标-练习矩阵", chapters, None, content, active_page="matrix.html")


def chapter_meta(chapter: dict, lookup: dict[str, dict]) -> str:
    parts = [f'<span class="tut-badge">{html.escape(str(chapter["level"]))}</span>']
    path_label = chapter.get("path")
    if path_label:
        parts.append(f'<span class="tut-path">{html.escape(str(path_label))}</span>')
    if "math_level" in chapter:
        level = int(chapter["math_level"])
        parts.append(
            f'<span class="tut-level" title="数学：{MATH_LABELS[level]}">数学 L{level}</span>'
        )
    if "code_level" in chapter:
        level = int(chapter["code_level"])
        parts.append(
            f'<span class="tut-level" title="代码：{CODE_LABELS[level]}">代码 L{level}</span>'
        )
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


CARD_BLOCK = re.compile(r"^### 卡 (\d+)：(.+?)\n(.*?)(?=^### 卡 |^## |\Z)", re.S | re.M)
CARD_FIELD = re.compile(r"^- \*\*(.+?)\*\*：(.+?)$", re.M)
HEADING_IDS = {
    "本章知识卡": "knowledge-cards",
    "本章术语卡": "term-cards",
    "常见错误": "common-errors",
    "自检": "self-check",
    "总结": "summary",
}
MATH_LABELS = {0: "生活直觉", 1: "四则与百分比", 2: "坐标、向量、矩阵", 3: "梯度、概率、矩阵运算"}
CODE_LABELS = {0: "不写代码", 1: "复制命令", 2: "读改 Python", 3: "读多文件工程代码"}


def inline_md(value: str) -> str:
    """把知识卡里的一行说明渲染成行内 HTML，保留代码与强调。"""
    return MD.renderInline(value.strip()).strip()


def chapter_cards(chapter: dict) -> list[dict]:
    cards = []
    for match in CARD_BLOCK.finditer(chapter["_body"]):
        fields = {
            label.strip(): value.strip() for label, value in CARD_FIELD.findall(match.group(3))
        }
        cards.append(
            {"number": int(match.group(1)), "title": match.group(2).strip(), "fields": fields}
        )
    return cards


def card_anchor(chapter: dict, number: int) -> str:
    return f"card-{chapter['id']}-{number}"


def add_heading_anchors(rendered: str) -> str:
    for heading, slug in HEADING_IDS.items():
        rendered = rendered.replace(f"<h2>{heading}</h2>", f'<h2 id="{slug}">{heading}</h2>')
    return rendered


def add_card_anchors(rendered: str, chapter: dict) -> str:
    def replace(match: re.Match[str]) -> str:
        number = int(match.group(1))
        return f'<h3 id="{card_anchor(chapter, number)}">卡 {number}：{match.group(2)}</h3>'

    return re.sub(r"<h3>卡 (\d+)：(.*?)</h3>", replace, rendered, flags=re.S)


def chapter_map(chapter: dict) -> str:
    cards = chapter_cards(chapter)
    if not cards:
        return ""
    top = "basic0" if chapter["id"] == "basics" else chapter["id"]
    links = "".join(
        f'<li><a href="#{card_anchor(chapter, card["number"])}">'
        f"卡 {card['number']} · {html.escape(card['title'])}</a></li>"
        for card in cards
    )
    return (
        '<aside class="chapter-map is-open" data-chapter-map aria-label="本章地图">'
        '<button class="chapter-map-toggle" type="button" aria-expanded="true" '
        f'aria-label="本章地图，{len(cards)} 张知识卡">本章地图</button>'
        f'<div class="chapter-map-body"><strong>本章地图</strong>'
        f"<span>{len(cards)} 张知识卡，按顺序读</span>"
        f'<ol class="chapter-map-list">{links}</ol>'
        f'<a class="chapter-map-top" href="#{top}">回本章开头</a></div>'
        "</aside>"
    )


def basics_anchor(chapter: dict) -> str:
    """把章节映射到基础卷最相关的一节；没有精确匹配时回到总览。"""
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


def prereq_check(chapter: dict, lookup: dict[str, dict]) -> str:
    prereq = [lookup[item] for item in (chapter.get("prereq") or []) if item in lookup]
    anchor = basics_anchor(chapter)
    if prereq:
        first = prereq[0]
        before = (
            f'你能完成 <a href="{page_name(first)}">{html.escape(str(first["number"]))} · '
            f"{html.escape(str(first['title']))}</a> 的章末自检，并答对 2 题吗？"
        )
        before_help = (
            f'先回 <a href="{page_name(first)}">上一章</a> 复习，或看 '
            f'<a href="basics.html#{anchor}">基础卷对应小节</a>。'
        )
    else:
        before = f"你能用自己的话解释本章标题「{html.escape(str(chapter['title']))}」里的关键词吗？"
        before_help = f'先看 <a href="basics.html#{anchor}">基础卷对应小节</a>，再回来。'

    math_level = int(chapter.get("math_level", 0))
    code_level = int(chapter.get("code_level", 0))
    math_prompt = {
        0: "本章不要求公式；你能看懂一个生活例子并说出结论吗？",
        1: "你能做简单的加减乘除和百分比吗？",
        2: "你能看懂坐标、向量或矩阵的基本写法吗？",
        3: "你愿意跟着正文手算一步梯度、概率或矩阵乘法吗？",
    }[math_level]
    code_prompt = {
        0: "本章不要求写代码；你能读懂一张流程图吗？",
        1: "你能复制一条命令，并对照「你应该看到」检查输出吗？",
        2: "你能读懂 10 行左右的 Python，并改一个数字吗？",
        3: "你能打开项目文件，按路径找到并读一个函数吗？",
    }[code_level]

    def item(prompt: str, help_text: str) -> str:
        return (
            "<li data-check-item><p>" + prompt + "</p>"
            '<div class="prereq-actions">'
            '<button type="button" data-check="yes" aria-pressed="false">可以</button>'
            '<button type="button" data-check="no" aria-pressed="false">没把握</button>'
            "</div>"
            f'<p class="prereq-feedback" hidden>{help_text}</p></li>'
        )

    return (
        '<section class="prereq-check" data-prereq-check aria-label="先修自检">'
        '<div class="prereq-check-head"><strong>先修自检</strong><span>3 题 · 30 秒</span></div>'
        "<ol>"
        + item(before, before_help)
        + item(math_prompt, f'先补 <a href="basics.html#{anchor}">基础卷对应小节</a>，再回来。')
        + item(code_prompt, '先补 <a href="basics.html#basic12">基础卷 12：命令行与 Python</a>。')
        + "</ol>"
        '<p class="prereq-summary" hidden></p>'
        "</section>"
    )


def math_translator(chapter: dict) -> str:
    cards = chapter_cards(chapter)
    if not cards:
        return ""
    first = cards[0]
    intuition = first["fields"].get("30 秒直觉", "")
    enough = first["fields"].get("手算/演示", "")
    rigorous = first["fields"].get("一句话定义", "")
    if not (intuition and enough and rigorous):
        return ""
    return (
        '<section class="math-translator" aria-label="数学翻译器">'
        '<div class="math-translator-head"><strong>数学翻译器</strong>'
        f"<span>卡 {first['number']} · {html.escape(first['title'])}</span></div>"
        f"<details open><summary>直觉 · 像什么</summary><p>{inline_md(intuition)}</p></details>"
        f"<details open><summary>够用 · 怎么算</summary><p>{inline_md(enough)}</p></details>"
        f"<details><summary>严谨 · 定义</summary><p>{inline_md(rigorous)}</p></details>"
        "</section>"
    )


def add_exercise_diagnosis(rendered: str, chapter: dict) -> str:
    cards = chapter_cards(chapter)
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
        items.append(
            f"<li>第 {index} 题做错：回看 "
            f'<a href="#{card_anchor(chapter, card["number"])}">卡 {card["number"]} · '
            f'{html.escape(card["title"])}</a>，再把 <a href="#common-errors">常见错误</a> '
            f"第 {min(index, 5)} 条读一遍。</li>"
        )
    diagnosis = (
        '<div class="exercise-diagnosis"><strong>做错了？按题回看</strong>'
        f"<ol>{''.join(items)}</ol></div>"
    )
    return rendered[:end] + diagnosis + rendered[end:]


def interaction_js() -> str:
    """章节页的学习组件：先修自检与浮动的本章地图。"""
    return """
<script>
(function () {
  document.querySelectorAll('[data-chapter-map]').forEach(function (map) {
    var button = map.querySelector('.chapter-map-toggle');
    if (!button) return;
    function setOpen(open) {
      map.classList.toggle('is-open', open);
      button.setAttribute('aria-expanded', open ? 'true' : 'false');
    }
    button.addEventListener('click', function () {
      setOpen(!map.classList.contains('is-open'));
    });
    map.querySelectorAll('.chapter-map-list a, .chapter-map-top').forEach(function (link) {
      link.addEventListener('click', function () { setOpen(false); });
    });
    document.addEventListener('click', function (event) {
      if (map.classList.contains('is-open') && !map.contains(event.target)) setOpen(false);
    });
    document.addEventListener('keydown', function (event) {
      if (event.key === 'Escape') setOpen(false);
    });
  });
  document.querySelectorAll('[data-prereq-check]').forEach(function (box) {
    var summary = box.querySelector('.prereq-summary');
    function update() {
      var missing = box.querySelectorAll('[data-check="no"].is-selected').length;
      if (!summary) return;
      summary.hidden = missing === 0;
      summary.textContent = missing
        ? '还有 ' + missing + ' 项没把握：先补基础卷，再回来。'
        : '三项都准备好了，开始本章。';
    }
    box.querySelectorAll('button[data-check]').forEach(function (button) {
      button.addEventListener('click', function () {
        var item = button.closest('[data-check-item]');
        item.querySelectorAll('button[data-check]').forEach(function (peer) {
          peer.classList.remove('is-selected');
          peer.setAttribute('aria-pressed', 'false');
        });
        button.classList.add('is-selected');
        button.setAttribute('aria-pressed', 'true');
        var feedback = item.querySelector('.prereq-feedback');
        if (feedback) feedback.hidden = button.dataset.check !== 'no';
        update();
      });
    });
  });
})();
</script>
"""


def chapter_page(chapter: dict, chapters: list[dict], index: int) -> str:
    lookup = {item["id"]: item for item in chapters}
    body = inline_chart_tables(rewrite_for_site(chapter_body(chapter)))
    body = add_heading_anchors(body)
    body = add_card_anchors(body, chapter)
    body = add_exercise_diagnosis(body, chapter)
    lesson = (
        prereq_check(chapter, lookup) + objectives_block(chapter) + math_translator(chapter) + body
    )
    layout = (
        '<div class="chapter-layout">'
        f'<div class="chapter-main">{lesson}</div>'
        f"{chapter_map(chapter)}"
        "</div>"
    )
    if chapter["id"] == "basics":
        content = (
            '<div class="tut-back"><a href="index.html">← 教程首页</a></div>'
            + chapter_meta(chapter, lookup)
            + layout
        )
    else:
        content = (
            '<div class="tut-back"><a href="index.html">← 教程首页</a></div>'
            f'<section class="chapter" id="{html.escape(chapter["id"])}">'
            '<div class="chapter-header">'
            f'<span class="chapter-num">{html.escape(str(chapter["number"]))} · {html.escape(str(chapter["section"]))}</span>'
            f"<h1>{html.escape(str(chapter['title']))}</h1>"
            f'<p class="chapter-subtitle">{html.escape(str(chapter["subtitle"]))}</p>'
            "</div>" + chapter_meta(chapter, lookup) + layout + "</section>"
        )

    if chapter["id"] == "basics":
        # 基础卷是可选附录：不接入主线上一章/下一章分页。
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
    return page_shell(
        str(chapter["title"]),
        chapters,
        chapter["id"],
        content,
        has_charts="data-chart=" in body,
    )


def index_page(chapters: list[dict]) -> str:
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
    content = f"""
<div class="tut-hero">
  <div class="tut-kicker">MiniLLM-Lab 系统 · V2 教程版 · 零基础 AI 大模型开发学习教程<span class="tut-kicker-sub">作者：彭涛</span>{version_line()}</div>
  <h1>从向量到语言模型</h1>
  <p>全 {len(chapters)} 章共享单一内容源：正文用 Markdown，图表与折叠答案保留受控 HTML；
  代码块由生成器补语言标签和复制按钮。</p>
</div>
<h2>零基础先读哪几章</h2>
<div class="tut-grid tut-path-grid" style="margin-bottom:10px">
  <a class="tut-card" href="ch0.html"><strong>路径 A · 看懂大模型</strong><span>完全零基础，先弄懂大模型是什么、怎么训出来、怎么用、怎么评。</span><span class="tut-card-meta">00–21、23–25、28、30、32–34、37 · 31 章 · 约 945 分钟</span></a>
  <a class="tut-card" href="ch18b.html"><strong>路径 B · 原理进阶</strong><span>完成 A 或具备同等基础，深入规模定律、显存、MoE、LoRA、量化、长上下文。</span><span class="tut-card-meta">22、26、27、31、35、36 · 6 章 · 约 205 分钟</span></a>
  <a class="tut-card" href="ch34.html"><strong>路径 C · 工程实现</strong><span>完成基础卷 Python/命令行两节，把 demo 变成可部署、可恢复、可测试的服务。</span><span class="tut-card-meta">38–47 · 10 章 · 约 455 分钟</span></a>
</div>
<p class="tut-note">先选目标，再按路径走。A 是主线，B 是 A 的原理加餐，C 需要基础卷的 Python/命令行。29 前沿为选读，不占三条路径主干。卡住时回 <a href="basics.html">基础卷 48</a> 补当前小节。</p>
<div class="tut-grid" style="margin-bottom:22px">
  <a class="tut-card" href="search.html"><strong>⌕ 搜索教程</strong><span>按标题与正文关键词查找</span></a>
  <a class="tut-card" href="exercises.html"><strong>✎ 章节练习索引</strong><span>按章跳转到练习与折叠答案</span></a>
  <a class="tut-card" href="reference.html"><strong>⌘ 速查手册</strong><span>术语、公式、命令与排错索引</span></a>
  <a class="tut-card" href="matrix.html"><strong>▦ 目标-练习矩阵</strong><span>每条章节目标对应哪道练习</span></a>
  <a class="tut-card" href="checkpoints.html"><strong>◇ 学习关卡</strong><span>六道复习关：先合书回答，再跑任务</span></a>
  <a class="tut-card" href="advanced.html"><strong>◇ 选修专题</strong><span>分布式、多模态、推理模型、结构化输出、Agent 记忆与 SLO</span></a>
</div>
{"".join(cards)}
<p class="tut-note tut-note-banner">MiniLLM-Lab 系统 · V2 教程版 · 零基础 AI 大模型开发学习教程<span class="tut-note-meta">作者：彭涛</span><span class="tut-note-meta">版本：{SITE_VERSION}</span></p>
"""
    return page_shell("教程首页", chapters, None, content)


def exercises_page(chapters: list[dict]) -> str:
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


def search_entries(chapters: list[dict]) -> list[dict]:
    entries = []
    if REFERENCE.is_file():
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
                "text": plain_text(REFERENCE.read_text(encoding="utf-8"))[:6000],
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
    if CHECKPOINTS.is_file():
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
                "text": plain_text(CHECKPOINTS.read_text(encoding="utf-8"))[:6000],
            }
        )
    if ADVANCED.is_file():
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
                "text": plain_text(ADVANCED.read_text(encoding="utf-8"))[:6000],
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


def search_index_js(chapters: list[dict]) -> str:
    """搜索索引脚本。

    索引单独写成 ``.js`` 而不是 ``.json``：教程站点要能直接用 ``file://``
    打开，浏览器的跨源策略会拦截 ``fetch("search.json")``，但 ``<script src>``
    不受影响。拆开后 ``search.html`` 只保留检索逻辑，首屏不用再下载整份索引。
    """
    payload = json.dumps(search_entries(chapters), ensure_ascii=False)
    return f"const SEARCH_INDEX = {payload};\n"


def search_page(chapters: list[dict]) -> str:
    """搜索页：检索逻辑内联，索引由 ``search-index.js`` 提供。"""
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
    return page_shell("搜索教程", chapters, None, content, active_page="search.html")


def redirect_page() -> str:
    """``docs/v2/index.html``：把目录访问跳到 v2 站点。"""
    return """<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>MiniLLM-Lab 教程</title>
<meta http-equiv="refresh" content="0; url=site/index.html">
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
  <h1>MiniLLM-Lab 教程</h1>
  <p><a href="site/index.html">如果没有自动跳转，请点击这里</a></p>
  <p class="alt"><a href="../build/site/index.html">工程课：从零构建 MiniLLM-Lab</a></p>
</div>
</body>
</html>
"""


def write_chart_data_bundle(target: Path) -> None:
    """把 data/*.json 转成浏览器可用的 .js。

    为什么转成 .js 而不是直接读 .json：`file://` 下 fetch 会被 CORS 拦掉，
    站点必须能双击打开，所以数据以 classic script 分发。
    """
    source = CHARTS / "data"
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


def inline_chart_tables(body: str) -> str:
    """给每个图表挂载点内联数据表（无 JS 也能读到数）。

    数据快照的形状随图表而变，所以标量键渲染成一张两列表，
    「坐标点数组」渲染成带表头的小表（最多 200 行，避免页面过长）。
    """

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
            '<details class="chart-data"><summary>查看数据表</summary>'
            + "".join(blocks)
            + "</details>"
        )

    def replace(match: re.Match[str]) -> str:
        block = match.group(0)
        chart_id = re.search(r'data-chart="([^"]+)"', block)
        if not chart_id:
            return block
        path = CHARTS / "data" / f"{chart_id.group(1)}.json"
        if not path.is_file():
            return block
        table = table_for(json.loads(path.read_text(encoding="utf-8")))
        if not table:
            return block
        return block.replace("</figure>", table + "</figure>")

    return CHART_FIGURE_RE.sub(replace, body)


def check_chart_sources(chapters: list[dict]) -> None:
    """章节引用的每一张图都必须有数据快照，否则构建会静默退回旧 SVG。

    旧 SVG 回退是给「读者没有 WebGL」用的；「数据快照没生成」是构建期的错，
    必须在构建时当场报出来，否则站点看起来构建成功，图却全是旧的。
    """
    missing = []
    for chapter in chapters:
        body = chapter["_body"]
        for chart_id in sorted(set(re.findall(r'data-chart="([^"]+)"', body))):
            if not (CHARTS / "data" / f"{chart_id}.json").is_file():
                missing.append(f"{chapter['id']} → {chart_id}")
    if missing:
        raise ValueError(
            "章节引用的图表缺少数据快照："
            + "、".join(missing)
            + "\n先跑 uv run python scripts/export_chart_data.py 生成快照，再构建站点。"
        )


def reference_page(chapters: list[dict]) -> str:
    """生成速查手册页；源文件放在 content 之外，不占章节编号。"""
    source = REFERENCE.read_text(encoding="utf-8")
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


def checkpoints_page(chapters: list[dict]) -> str:
    """生成学习关卡页；源文件在 content 之外，不占章节编号。"""
    source = CHECKPOINTS.read_text(encoding="utf-8")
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


def advanced_page(chapters: list[dict]) -> str:
    """生成选修专题页；不占章节编号。"""
    source = ADVANCED.read_text(encoding="utf-8")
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


def build_site(
    content_dir: Path = DEFAULT_CONTENT,
    out_dir: Path = DEFAULT_OUT,
    redirect_path: Path | None = None,
) -> list[Path]:
    chapters = load_sources(content_dir)
    if not chapters:
        raise ValueError("没有找到 v2 内容源")
    validate_objective_exercises(chapters)
    check_chart_sources(chapters)
    out_dir.mkdir(parents=True, exist_ok=True)
    # 清理上一版遗留的产物，避免旧文件混进站点（例如已废弃的 search.json、
    # 已移除的整书 book.md）。
    for stale in (out_dir / "search.json", out_dir.parent / "book.md"):
        if stale.is_file():
            stale.unlink()
    # 素材目录整体重建：copytree 会合并，源里删掉的图会永远留在站点里。
    for name in ("diagrams", "demos", "assets", "vendor", "charts"):
        stale_dir = out_dir / name
        if stale_dir.is_dir():
            shutil.rmtree(stale_dir)
    shutil.copy2(THEME, out_dir / "theme.css")
    shutil.copy2(LAYOUT, out_dir / "tutorial.css")
    if DIAGRAM_ANIM.exists():
        shutil.copy2(DIAGRAM_ANIM, out_dir / "diagram-anim.css")
    if DEMOS.exists():
        shutil.copytree(DEMOS, out_dir / "demos", dirs_exist_ok=True)
    if DIAGRAMS.exists():
        shutil.copytree(DIAGRAMS, out_dir / "diagrams", dirs_exist_ok=True)
    if ASSETS.exists():
        shutil.copytree(ASSETS, out_dir / "assets", dirs_exist_ok=True)
    if VENDOR.exists():
        shutil.copytree(VENDOR, out_dir / "vendor", dirs_exist_ok=True)
    if CHARTS.exists():
        shutil.copytree(CHARTS, out_dir / "charts", dirs_exist_ok=True)
        # Node 单测不进站点：站点只跑浏览器里的东西。
        shutil.rmtree(out_dir / "charts" / "tests", ignore_errors=True)
    write_chart_data_bundle(out_dir / "charts" / "data")

    written = []
    for index, chapter in enumerate(chapters):
        path = out_dir / page_name(chapter)
        path.write_text(chapter_page(chapter, chapters, index), encoding="utf-8", newline="\n")
        written.append(path)
    (out_dir / "index.html").write_text(index_page(chapters), encoding="utf-8", newline="\n")
    (out_dir / "exercises.html").write_text(
        exercises_page(chapters), encoding="utf-8", newline="\n"
    )
    (out_dir / "reference.html").write_text(
        reference_page(chapters), encoding="utf-8", newline="\n"
    )
    (out_dir / "matrix.html").write_text(matrix_page(chapters), encoding="utf-8", newline="\n")
    (out_dir / "checkpoints.html").write_text(
        checkpoints_page(chapters), encoding="utf-8", newline="\n"
    )
    (out_dir / "advanced.html").write_text(advanced_page(chapters), encoding="utf-8", newline="\n")
    (out_dir / "search.html").write_text(search_page(chapters), encoding="utf-8", newline="\n")
    (out_dir / "search-index.js").write_text(
        search_index_js(chapters), encoding="utf-8", newline="\n"
    )
    # docs/index.html 只做一次跳转；由构建生成，避免手写副本漂移。
    # 默认写到 out_dir 的上一级（测试用临时目录），正式构建由 main() 指定 docs/index.html。
    redirect = redirect_path if redirect_path is not None else out_dir.parent / "index.html"
    redirect.write_text(redirect_page(), encoding="utf-8", newline="\n")
    written += [
        out_dir / "index.html",
        out_dir / "exercises.html",
        out_dir / "reference.html",
        out_dir / "matrix.html",
        out_dir / "checkpoints.html",
        out_dir / "advanced.html",
        out_dir / "search.html",
        out_dir / "search-index.js",
        redirect,
    ]
    return written


def main() -> None:
    parser = argparse.ArgumentParser(description="生成 MiniLLM-Lab v2 教程")
    parser.add_argument("--content", type=Path, default=DEFAULT_CONTENT)
    parser.add_argument("--out", type=Path, default=DEFAULT_OUT)
    args = parser.parse_args()
    written = build_site(
        args.content,
        args.out,
        redirect_path=Path(__file__).resolve().parent / "index.html",
    )
    print(f"generated {len(written)} files in {args.out} (v{SITE_VERSION})")


if __name__ == "__main__":
    main()
