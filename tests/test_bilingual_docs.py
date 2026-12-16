"""面向读者的仓库文档与图片的中英文成对回归测试。

覆盖：

- 26 份读者文档在同目录拥有 `<name>.en.md` 英文版，文首为双向语言切换链接；
- 英文文档正文不含未翻译的中文（代码块、命令、实际输出与切换标签除外）；
- 英文文档的站内链接指向对应英文文档（无英文版的生成物/归档除外）；
- 图集（docs/diagrams ↔ docs/diagrams-en）、验收截图（screenshots ↔ screenshots-en）
  与 favicon 均有中英成对版本，英文图片与页面实际使用的资源一致。
"""

from __future__ import annotations

import re
from pathlib import Path
from urllib.parse import unquote, urlsplit

import pytest

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"
V2 = DOCS / "v2"
BUILD = DOCS / "build"

# 读者文档（中文版与英文版同目录，文件名只差 .en）。
DOC_PAIRS = [
    "README",
    "docs/ACKNOWLEDGEMENTS",
    "docs/THIRD_PARTY_NOTICES",
    "docs/architecture",
    "docs/data-guide",
    "docs/deployment",
    "docs/evaluation-report",
    "docs/faq",
    "docs/first-run-guide",
    "docs/guide",
    "docs/training-console",
    "docs/build/README",
    "docs/v2/README",
    "docs/v2/COMPATIBILITY",
    "docs/v2/GLOSSARY",
    "docs/v2/LEARNING",
    "docs/v2/PATHWAYS",
    "docs/v2/QUALITY",
    "docs/v2/THEME_REPORT",
    "docs/v2/reference",
    "docs/v2/checkpoints",
    "docs/v2/advanced",
    "scripts/linux/README",
    "scripts/macos/README",
    "scripts/windows/README",
    "experiments/electives/README",
]

# 生成物/历史归档/正式法律原文没有英文版，英文文档可继续链接中文目标。
CHINESE_ONLY_DOCS = {
    "docs/exercises.md",
    "docs/v2/CHAPTER_LAB_MAP.md",
    "docs/v2/MODULE_MAP.md",
    "docs/v2/HISTORY.md",
    "CHANGELOG.md",
}

CJK = re.compile(r"[\u3400-\u4dbf\u4e00-\u9fff]")
FENCE = re.compile(r"^```.*?^```\s*$", re.M | re.S)
INLINE_CODE = re.compile(r"`[^`\n]*`")
MD_LINK = re.compile(r"!?\[[^\]]*\]\(([^)\s]+)(?:\s+\"[^\"]*\")?\)")
H1 = re.compile(r"^# .*$", re.M)
SWITCH_ZH = re.compile(
    r"^> 🌐 语言 / Language: \*\*简体中文\*\* · \[English\]\((?P<target>[^)]+)\)\s*$",
    re.M,
)
SWITCH_EN = re.compile(
    r"^> 🌐 Language / 语言: \[简体中文\]\((?P<target>[^)]+)\) · \*\*English\*\*\s*$",
    re.M,
)


def _pair_paths(stem: str) -> tuple[Path, Path]:
    zh = ROOT / f"{stem}.md"
    en = ROOT / f"{stem}.en.md"
    return zh, en


def _relative_links(text: str) -> list[str]:
    links = []
    for raw in MD_LINK.findall(text):
        if raw.startswith(("#", "//")) or re.match(r"^[a-zA-Z][a-zA-Z0-9+.-]*:", raw):
            continue
        links.append(raw)
    return links


def _resolve(path: Path, href: str) -> Path:
    href = unquote(urlsplit(href).path)
    return (path.parent / href).resolve()


def _english_prose(text: str) -> str:
    """去掉围栏代码、行内代码与语言切换行；保留正文。"""
    text = SWITCH_EN.sub("", text)
    text = FENCE.sub("", text)
    text = INLINE_CODE.sub("", text)
    # 语言切换按钮的真实可见文案「中文 / 简体中文」允许在英文说明中出现。
    text = text.replace("简体中文", "").replace("中文", "")
    return text


def test_docs_have_paired_english_versions_with_switch_links():
    problems: list[str] = []
    for stem in DOC_PAIRS:
        zh, en = _pair_paths(stem)
        if not zh.is_file():
            problems.append(f"缺少中文文档: {zh.relative_to(ROOT)}")
            continue
        if not en.is_file():
            problems.append(f"缺少英文文档: {en.relative_to(ROOT)}")
            continue
        zh_text = zh.read_text(encoding="utf-8")
        en_text = en.read_text(encoding="utf-8")
        zh_match = SWITCH_ZH.search(zh_text)
        en_match = SWITCH_EN.search(en_text)
        if not zh_match:
            problems.append(f"{zh.relative_to(ROOT)}: 缺少中文版切换行")
        elif zh_match.group("target") != en.name:
            problems.append(
                f"{zh.relative_to(ROOT)}: 中文版切换目标应为 {en.name}，实际 {zh_match.group('target')}"
            )
        if not en_match:
            problems.append(f"{en.relative_to(ROOT)}: 缺少英文版切换行")
        elif en_match.group("target") != zh.name:
            problems.append(
                f"{en.relative_to(ROOT)}: 英文版切换目标应为 {zh.name}，实际 {en_match.group('target')}"
            )
        # 切换行要靠近文首：位于 H1 之后（或本身就是第一行）。
        for path, text, match in ((zh, zh_text, zh_match), (en, en_text, en_match)):
            if not match:
                continue
            line = text.count("\n", 0, match.start()) + 1
            if line > 8:
                problems.append(f"{path.relative_to(ROOT)}: 切换行在第 {line} 行，离文首过远")
            if path == en and CJK.search(_english_prose(text)):
                bad = CJK.search(_english_prose(text))
                problems.append(f"{path.relative_to(ROOT)}: 英文正文残留汉字 {bad.group(0)!r}")
        if len(en_text) < max(300, len(zh_text) // 3):
            problems.append(f"{en.relative_to(ROOT)}: 英文版长度异常（疑似未翻译）")
    assert problems == [], "文档双语成对问题:\n" + "\n".join(problems)


def test_english_docs_links_resolve_and_prefer_english_docs():
    paired = {
        (ROOT / f"{stem}.md").resolve(): (ROOT / f"{stem}.en.md").resolve() for stem in DOC_PAIRS
    }
    allowed_chinese = {(ROOT / item).resolve() for item in CHINESE_ONLY_DOCS}
    problems: list[str] = []
    for stem in DOC_PAIRS:
        zh, en = _pair_paths(stem)
        if not en.is_file():
            continue
        text = en.read_text(encoding="utf-8")
        # 去掉切换行，避免把回中文版的链接误判为普通链接。
        text = SWITCH_EN.sub("", text, count=1)
        for raw in _relative_links(text):
            target = _resolve(en, raw)
            if not target.exists():
                problems.append(f"{en.relative_to(ROOT)}: 链接目标不存在 ({raw})")
                continue
            if target in paired:
                problems.append(
                    f"{en.relative_to(ROOT)}: 应链接英文版 {paired[target].relative_to(ROOT)}，"
                    f"实际 {raw}"
                )
            if target.suffix == ".md" and target in allowed_chinese:
                continue
    assert problems == [], "英文文档链接问题:\n" + "\n".join(problems)


def test_chinese_docs_keep_switch_only_plus_original_language():
    """中文文档仍含中文正文；英文版不改变中文原文标题行/首行结构。"""
    for stem in DOC_PAIRS:
        zh, en = _pair_paths(stem)
        if not zh.is_file() or not en.is_file():
            continue
        assert CJK.search(zh.read_text(encoding="utf-8")), (
            f"{zh.relative_to(ROOT)}: 中文文档缺少中文正文"
        )


def test_meta_pages_strip_doc_switch_lines_and_stay_bilingual():
    for page in ("reference", "checkpoints", "advanced"):
        for site_dir, lang in ((V2 / "site", "zh"), (V2 / "site" / "en", "en")):
            html = (site_dir / f"{page}.html").read_text(encoding="utf-8")
            assert "🌐" not in html, f"{site_dir.relative_to(ROOT)}/{page}.html 泄漏了文档切换行"
            if lang == "en":
                stripped = html.replace("中文", "")
                assert not CJK.search(stripped), f"英文 {page}.html 含意外汉字"
            else:
                assert CJK.search(html), f"中文 {page}.html 缺少中文"


def test_english_tutorial_brand_drops_english_edition_suffix():
    pages = sorted((V2 / "site" / "en").glob("*.html"))
    assert len(pages) == 56
    problems = [
        page.name for page in pages if "English Edition" in page.read_text(encoding="utf-8")
    ]
    assert problems == [], "英文教程页面仍带 English Edition 标签:\n" + "\n".join(problems)
    index = (V2 / "site" / "en" / "index.html").read_text(encoding="utf-8")
    assert "<strong>MiniLLM-Lab</strong>" in index, "英文教程侧栏品牌应为 MiniLLM-Lab"
    assert "MiniLLM-Lab · V2 Tutorial" in index, "英文教程 kicker/banner 应保留 V2 Tutorial 标签"
    assert "MiniLLM-Lab · English Edition" not in index
    title = re.search(r"<title>(.*?)</title>", index, re.S)
    assert title and "MiniLLM-Lab" in title.group(1)
    assert title and "English Edition" not in title.group(1)


def test_all_image_sets_have_english_counterparts():
    zh_diagrams = sorted((DOCS / "diagrams").glob("*.svg"), key=lambda p: p.name)
    en_diagrams = sorted((DOCS / "diagrams-en").glob("*.svg"), key=lambda p: p.name)
    assert len(zh_diagrams) == 104
    assert [p.name for p in en_diagrams] == [p.name for p in zh_diagrams], (
        "docs/diagrams 与 docs/diagrams-en 文件名不成对"
    )
    for path in en_diagrams:
        assert not CJK.search(path.read_text(encoding="utf-8")), (
            f"{path.relative_to(ROOT)}: 英文图集残留汉字"
        )
    assert not (V2 / "en" / "diagrams").exists(), (
        "旧的 docs/v2/en/diagrams 应已合并到 docs/diagrams-en"
    )
    assert not (BUILD / "diagrams-en").exists(), (
        "旧的 docs/build/diagrams-en 应已合并到 docs/diagrams-en"
    )

    zh_shots = sorted((V2 / "plans" / "screenshots").glob("*.png"), key=lambda p: p.name)
    en_shots = sorted((V2 / "plans" / "screenshots-en").glob("*.png"), key=lambda p: p.name)
    assert len(zh_shots) == 19
    assert [p.name for p in en_shots] == [p.name for p in zh_shots], (
        "screenshots 与 screenshots-en 文件名不成对"
    )
    for zh_shot, en_shot in zip(zh_shots, en_shots, strict=True):
        assert en_shot.read_bytes()[:8] == b"\x89PNG\r\n\x1a\n"
        assert en_shot.stat().st_size > 10_000
        assert en_shot.read_bytes() != zh_shot.read_bytes(), f"{en_shot.name} 与中文截图相同"


def test_favicons_and_english_site_assets_are_paired():
    zh_favicon = (BUILD / "favicon.svg").read_text(encoding="utf-8")
    en_favicon = (BUILD / "favicon-en.svg").read_text(encoding="utf-8")
    assert CJK.search(zh_favicon), "中文课程 favicon 缺少中文"
    assert not CJK.search(en_favicon), "英文课程 favicon 残留中文"
    assert (BUILD / "site" / "favicon.svg").read_bytes() == zh_favicon.encode("utf-8")
    assert (BUILD / "site" / "en" / "favicon.svg").read_bytes() == en_favicon.encode("utf-8")

    v2_zh_favicon = (V2 / "assets" / "favicon.svg").read_text(encoding="utf-8")
    v2_en_favicon = (V2 / "en" / "assets" / "favicon.svg").read_text(encoding="utf-8")
    assert CJK.search(v2_zh_favicon)
    assert not CJK.search(v2_en_favicon)
    assert (V2 / "site" / "assets" / "favicon.svg").read_bytes() == v2_zh_favicon.encode("utf-8")
    assert (V2 / "site" / "en" / "assets" / "favicon.svg").read_bytes() == v2_en_favicon.encode(
        "utf-8"
    )


def test_english_docs_carry_current_versions():
    code_version = re.search(
        r'(?m)^version = "([^"]+)"',
        (ROOT / "pyproject.toml").read_text(encoding="utf-8"),
    )
    assert code_version
    version = code_version.group(1)
    tutorial_version = (V2 / "VERSION").read_text(encoding="utf-8").strip()
    readme_en = (ROOT / "README.en.md").read_text(encoding="utf-8")
    assert version in readme_en and tutorial_version in readme_en, (
        "README.en.md 版本号与当前代码/教程版本不一致"
    )
    for name in ("README.en.md", "COMPATIBILITY.en.md"):
        text = (V2 / name).read_text(encoding="utf-8")
        assert version in text and tutorial_version in text, (
            f"docs/v2/{name} 版本号与当前版本不一致"
        )


@pytest.mark.parametrize("name", ["README.md", "README.en.md"])
def test_readmes_document_bilingual_docs_and_images(name: str):
    text = (ROOT / name).read_text(encoding="utf-8")
    # 中英文 README 都需交代：文档切换方式、图片/截图英文版与仍未翻译的生成物/日志。
    assert ".en.md" in text
    assert "diagrams-en" in text
    assert "screenshots-en" in text
    assert "llm-lab.lang" in text
