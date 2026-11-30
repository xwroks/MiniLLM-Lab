"""「从零构建 MiniLLM-Lab」课程的独立站点生成器。

这门课程与 `docs/v2`（AI 教程）**完全独立**：

- 自己的内容目录 `docs/build/content/`
- 自己的构建脚本与输出 `docs/build/site/`
- 不 import `docs/v2/build.py`，不读取教程的内容或模板
- 只共用仓库根目录的共享代码版号（`pyproject.toml`），保证版本一致

用法::

    uv run python docs\\build\\build.py
"""

from __future__ import annotations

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
OUT = HERE / "site"
STYLE = HERE / "style.css"
FAVICON = HERE / "favicon.svg"
# 教学插图与 V2 教程共用同一份图集（docs/diagrams/），构建时复制进站点。
DIAGRAMS = ROOT / "docs" / "diagrams"
VERSION_FILE = ROOT / "pyproject.toml"

COURSE_TITLE = "从零构建 MiniLLM-Lab"
COURSE_SUBTITLE = "需求 · 设计 · 开发 · 测试 · 运行"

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


def load_chapters() -> list[dict]:
    chapters: list[dict] = []
    for path in sorted(CONTENT.glob("*.md")):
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


def shell(title: str, chapters: list[dict], current: str | None, content: str) -> str:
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
    return f"""<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{html.escape(title)} · {html.escape(COURSE_TITLE)}</title>
<link rel="icon" href="favicon.svg" type="image/svg+xml">
<link rel="stylesheet" href="style.css">
</head>
<body>
<div class="layout">
<aside class="sidebar">
  <a class="brand" href="index.html">
    <strong>{html.escape(COURSE_TITLE)}</strong>
    <span>{html.escape(COURSE_SUBTITLE)}</span>
    <em>v{html.escape(version())}</em>
  </a>
  <ol class="nav">
  {"".join(nav)}
  </ol>
  <div class="nav-extra">
    <a href="index.html">课程首页</a>
    <a href="01.html#chapter-01">从第 1 步开始</a>
    <span>共 {len(chapters)} 步 · 每步 {duration_span} 分钟</span>
  </div>
</aside>
<main class="content">
{content}
<footer class="foot">
  <span>{html.escape(COURSE_TITLE)} · 与 <a href="../../v2/site/index.html">AI 教程</a> 相互独立</span>
</footer>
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
  // 当前步骤对齐到吸顶品牌栏的下沿；滚到列表边界就停，不补空白。
  function alignActive() {{
    var box = document.querySelector('.sidebar');
    var brand = box && box.querySelector('.brand');
    var active = box && box.querySelector('li.active a');
    if (!box || !brand || !active) return;
    var delta = active.getBoundingClientRect().top - brand.getBoundingClientRect().bottom;
    box.scrollTop = Math.max(0, box.scrollTop + delta);
  }}
  window.__llmLabAlignActive = alignActive;
  var scrollKey = 'llm-lab-build-scroll:' + location.pathname;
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
  window.addEventListener('load', function () {{
    alignActive();
    if (isReload) restoreScroll();
  }});
  // 点击当前章节的侧栏项不会触发导航，这里显式回到章节开头。
  document.querySelectorAll('.nav a').forEach(function (link) {{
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
document.querySelectorAll('.content pre').forEach(function (block) {{
  var button = document.createElement('button');
  button.className = 'copy';
  button.textContent = '复制';
  button.onclick = function () {{
    navigator.clipboard.writeText(block.innerText).then(function () {{
      button.textContent = '已复制';
      setTimeout(function () {{ button.textContent = '复制'; }}, 1200);
    }});
  }};
  block.parentNode.insertBefore(button, block);
}});
</script>
</body>
</html>
"""


def chapter_page(chapter: dict, chapters: list[dict], index: int) -> str:
    body = rewrite_for_site(highlight_fences(MD.render(chapter["_body"])))
    objectives = "".join(
        f"<li>{html.escape(str(item))}</li>" for item in chapter.get("objectives") or []
    )
    summary = ""
    if objectives:
        summary = f'<div class="objectives"><strong>本章目标</strong><ul>{objectives}</ul></div>'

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

    content = (
        f'<div id="chapter-{html.escape(str(chapter["id"]))}">'
        f'<div class="kicker">第 {html.escape(str(chapter["id"]))} 步 · '
        f"{int(chapter.get('duration', 45))} 分钟</div>"
        f"<h1>{html.escape(str(chapter['title']))}</h1>"
        f'<p class="subtitle">{html.escape(str(chapter.get("subtitle", "")))}</p>'
        f"{summary}<article>{body}</article>{''.join(pager)}</div>"
    )
    return shell(str(chapter["title"]), chapters, chapter["id"], content)


def index_page(chapters: list[dict]) -> str:
    items = []
    for chapter in chapters:
        items.append(
            f'<li><a href="{page_name(chapter)}">'
            f'<span class="num">第 {html.escape(str(chapter["id"]))} 步</span>'
            f"<strong>{html.escape(str(chapter['title']))}</strong>"
            f'<span class="sub">{html.escape(str(chapter.get("subtitle", "")))}</span>'
            f"</a></li>"
        )
    content = f"""
<div class="hero">
  <div class="kicker">从零构建 · 项目式课程</div>
  <h1>{html.escape(COURSE_TITLE)}</h1>
  <p class="lead">不读一个现成的系统，而是从需求开始，一步一步把它写出来：
  需求 → 架构 → 最小可运行 → 数据 → 训练 → 恢复 → 评估 → 服务 → 控制面 → 发布。
  每一步都有可运行的增量与验收标准。</p>
  <p class="note">这门课与 <a href="../../v2/site/index.html">AI 教程</a> 相互独立：
  AI 教程讲「大模型怎么训练出来」，这门课讲「训练平台怎么造出来」。</p>
</div>
<ol class="toc">
{"".join(items)}
</ol>
"""
    return shell("课程首页", chapters, None, content)


def build(out_dir: Path) -> list[Path]:
    chapters = load_chapters()
    if not chapters:
        raise ValueError("没有找到课程内容")
    out_dir.mkdir(parents=True, exist_ok=True)

    shutil.copy2(STYLE, out_dir / "style.css")
    shutil.copy2(FAVICON, out_dir / "favicon.svg")
    if DIAGRAMS.is_dir():
        stale = out_dir / "diagrams"
        if stale.is_dir():
            shutil.rmtree(stale)
        shutil.copytree(DIAGRAMS, out_dir / "diagrams")
    written: list[Path] = []
    for index, chapter in enumerate(chapters):
        path = out_dir / page_name(chapter)
        path.write_text(chapter_page(chapter, chapters, index), encoding="utf-8", newline="\n")
        written.append(path)
    (out_dir / "index.html").write_text(index_page(chapters), encoding="utf-8", newline="\n")
    written.append(out_dir / "index.html")
    return written


def main() -> None:
    written = build(OUT)
    print(f"generated {len(written)} files in {OUT} (v{version()})")


if __name__ == "__main__":
    main()
