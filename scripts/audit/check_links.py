"""仓库内链接与锚点审计。

检查范围：

- ``docs/v1/content/*.md``、``docs/v1/content-en/*.md``：按站点视角解析
  （``rewrite_for_site``）；
- 其他 Markdown（``docs/**/*.md``、``README.md``）：按仓库视角解析；
- ``docs/v1/site/*.html`` 与 ``docs/v1/site/en/*.html``：生成后的中英文站点页面。

用法::

    uv run python scripts\\audit\\check_links.py
"""

from __future__ import annotations

import re
import sys
from pathlib import Path
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

from docs.v1.build import rewrite_for_site  # noqa: E402

SITE = ROOT / "docs" / "v1" / "site"
CONTENT = ROOT / "docs" / "v1" / "content"
CONTENT_EN = ROOT / "docs" / "v1" / "content-en"
EN_SITE = SITE / "en"
SKIP_SCHEMES = {"http", "https", "mailto", "tel", "javascript", "data", "ftp"}

HTML_LINK_RE = re.compile(r"""(?:href|src)\s*=\s*["']([^"']+)["']""", re.I)
MD_LINK_RE = re.compile(r"\[[^\]]*\]\(([^)\s]+)(?:\s+['\"][^'\"]*['\"])?\)")
ID_RE = re.compile(r"""\bid\s*=\s*["']([^"']+)["']|\bname\s*=\s*["']([^"']+)["']""", re.I)
FENCE_RE = re.compile(r"```.*?```", re.S)
INLINE_CODE_RE = re.compile(r"`[^`]*`")


def collect_ids(path: Path) -> set[str]:
    """收集 HTML 页面里所有可用作锚点的 id / name。"""
    text = path.read_text(encoding="utf-8", errors="replace")
    ids: set[str] = set()
    for first, second in ID_RE.findall(text):
        if first:
            ids.add(first)
        if second:
            ids.add(second)
    return ids


def check_file(source: Path, base: Path, links: list[str]) -> list[str]:
    """校验一组链接是否指向仓库内真实存在的文件与锚点。"""
    problems: list[str] = []
    try:
        rel_source = source.relative_to(ROOT)
    except ValueError:
        rel_source = source
    for raw in links:
        link = raw.strip().strip("<>")
        if not link or link.startswith("#"):
            continue
        parts = urlsplit(link)
        if parts.scheme.lower() in SKIP_SCHEMES or link.startswith("//"):
            continue
        target_text = unquote(parts.path)
        if not target_text:
            continue
        target = (base / target_text).resolve()
        try:
            target.relative_to(ROOT.resolve())
        except ValueError:
            problems.append(f"{rel_source}: escapes repo -> {link}")
            continue
        if not target.exists():
            problems.append(f"{rel_source}: missing -> {link}")
            continue
        if parts.fragment and target.suffix.lower() in {".html", ".htm"}:
            ids = collect_ids(target)
            if parts.fragment not in ids:
                problems.append(f"{rel_source}: missing anchor #{parts.fragment} -> {link}")
    return problems


def _links_of(text: str) -> list[str]:
    return MD_LINK_RE.findall(text) + HTML_LINK_RE.findall(text)


def find_problems() -> tuple[list[str], dict[str, int]]:
    """返回所有问题与统计信息。"""
    problems: list[str] = []
    stats = {"content": 0, "content_en": 0, "other": 0, "html": 0}

    content_files = sorted(CONTENT.glob("*.md"))
    stats["content"] = len(content_files)
    for path in content_files:
        text = path.read_text(encoding="utf-8", errors="replace")
        text = rewrite_for_site(text)
        text = FENCE_RE.sub("", text)
        text = INLINE_CODE_RE.sub("", text)
        problems.extend(check_file(path, SITE, _links_of(text)))

    content_en_files = sorted(CONTENT_EN.glob("*.md")) if CONTENT_EN.is_dir() else []
    stats["content_en"] = len(content_en_files)
    for path in content_en_files:
        text = path.read_text(encoding="utf-8", errors="replace")
        text = rewrite_for_site(text)
        text = FENCE_RE.sub("", text)
        text = INLINE_CODE_RE.sub("", text)
        # 英文源与中文源同深度；其站点内的 ../site/demos、../../data-guide.md
        # 以中文站点根为基址可解析到同一个磁盘位置，生成后的英文页面另按
        # 自身目录逐个检查（见下面的 html_files）。
        problems.extend(check_file(path, SITE, _links_of(text)))

    other = sorted(
        p
        for p in ROOT.glob("docs/**/*.md")
        if "v1/content" not in p.as_posix().replace("\\", "/")
        # docs/dev 是带「历史文档」横幅的归档，链接指向当时的目录结构；
        # 不参与现行链接审计，避免历史记录被迫改写。
        and "/dev/" not in p.as_posix().replace("\\", "/")
    ) + [ROOT / "README.md", ROOT / "README.en.md"]
    stats["other"] = len(other)
    for path in other:
        text = path.read_text(encoding="utf-8", errors="replace")
        text = FENCE_RE.sub("", text)
        text = INLINE_CODE_RE.sub("", text)
        problems.extend(check_file(path, path.parent, _links_of(text)))

    html_files: list[Path] = []
    if SITE.is_dir():
        html_files.extend(sorted(SITE.glob("*.html")))
    if EN_SITE.is_dir():
        html_files.extend(sorted(EN_SITE.glob("*.html")))
    stats["html"] = len(html_files)
    for path in html_files:
        text = path.read_text(encoding="utf-8", errors="replace")
        problems.extend(check_file(path, path.parent, HTML_LINK_RE.findall(text)))

    return problems, stats


def main() -> int:
    problems, stats = find_problems()
    print(f"content md: {stats['content']}")
    print(f"english content md: {stats['content_en']}")
    print(f"other md: {stats['other']}")
    print(f"html: {stats['html']}")
    print(f"problems: {len(problems)}")
    for problem in problems:
        print(" ", problem)
    return 1 if problems else 0


if __name__ == "__main__":
    raise SystemExit(main())
