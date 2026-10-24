"""文档一致性测试：防止教程里的命令、链接、实验索引随代码演进漂移。"""
from __future__ import annotations

import re
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8")


def user_docs() -> list[Path]:
    files = [ROOT / "README.md"]
    for path in DOCS.rglob("*.md"):
        if "dev" in path.parts:
            continue
        files.append(path)
    return files


def test_tutorial_python_commands_exist():
    text = read(DOCS / "ai-tutorial.md")
    references = re.findall(r"uv run python ((?:labs|experiments)/[A-Za-z0-9_]+\.py)", text)
    assert references, "教程里应至少引用一个可运行实验"
    missing = sorted({ref for ref in references if not (ROOT / ref).is_file()})
    assert missing == [], f"教程引用了不存在的脚本: {missing}"


def test_every_lab_is_covered_by_smoke_test():
    labs = {path.name for path in (ROOT / "labs").glob("*.py")} - {"__init__.py"}
    smoke = read(ROOT / "tests" / "test_tutorial_scripts.py")
    missing = sorted(name for name in labs if f"labs/{name}" not in smoke)
    assert missing == [], f"以下实验没有纳入 GBK 冒烟测试: {missing}"


def test_markdown_links_resolve():
    problems: list[str] = []
    for path in user_docs():
        text = read(path)
        for match in re.finditer(r"\]\(([^)\s]+\.(?:md|html))(?:#[^)]*)?\)", text):
            target = match.group(1)
            if target.startswith(("http://", "https://")):
                continue
            if not (path.parent / target).exists():
                problems.append(f"{path.relative_to(ROOT)} -> {target}")
    assert problems == [], "失效的 Markdown 链接:\n" + "\n".join(problems)


def test_no_stale_documentation_patterns():
    stale = [
        "setup.ps1",
        "LLM-Lab train --stage",
        "llm_lab/training/dpo",
        "175+ 用例",
    ]
    hits: list[str] = []
    for path in user_docs():
        if path.name == "CHANGELOG.md":
            continue  # 历史条目允许保留旧名称
        text = read(path)
        for pattern in stale:
            if pattern in text:
                hits.append(f"{path.relative_to(ROOT)}: {pattern}")
    assert hits == [], "文档中仍有旧口径:\n" + "\n".join(hits)


def test_tutorial_chapter_labels_are_number_first():
    pages = sorted((DOCS / "tutorial").glob("*.html"))
    assert pages, "v1 归档教程页面缺失"
    numeric = 0
    for page in pages:
        labels = re.findall(r'<span class="chapter-num">([^<]*)</span>', read(page))
        for label in labels:
            label = label.strip()
            assert "CHAPTER" not in label.upper(), f"{page.name} 的章节标签仍含 CHAPTER: {label}"
            if re.match(r"^\d+[A-Z]?(?:\s|$)", label):
                numeric += 1
    assert numeric >= 27, f"v1 数字章节标签数量异常: {numeric}"


def test_tutorial_code_fences_are_balanced():
    text = read(DOCS / "ai-tutorial.md")
    assert text.count("```") % 2 == 0


def test_tutorial_assets_exist():
    assert (DOCS / "exercises.md").is_file()
    assert (DOCS / "diagrams" / "transformer-overview.svg").is_file()
    assert (DOCS / "tutorial" / "demos" / "softmax.html").is_file()


def test_tutorial_image_references_exist():
    text = read(DOCS / "ai-tutorial.md")
    references = re.findall(r"!\[[^\]]*\]\(([^)\s]+\.svg)\)", text)
    assert references, "教程应至少嵌入一张 SVG 图"
    missing = sorted({ref for ref in references if not (DOCS / ref).is_file()})
    assert missing == [], f"教程引用了不存在的图片: {missing}"


def test_animated_svgs_are_well_formed_and_animated():
    import xml.etree.ElementTree as ET

    diagrams = sorted((DOCS / "diagrams").glob("*.svg"))
    assert len(diagrams) >= 20, "至少应有 20 张动画 SVG"
    for path in diagrams:
        ET.parse(path)  # 必须能作为 XML 解析
        text = read(path)
        assert "<animate" in text or "@keyframes" in text, f"{path.name} 缺少动画定义"
        assert "prefers-reduced-motion" in text, f"{path.name} 缺少减少动态效果适配"


def test_tutorial_has_no_mermaid_left():
    text = read(DOCS / "ai-tutorial.md")
    assert "```mermaid" not in text
    assert "Mermaid" not in text


def test_diagram_style_tokens_are_normalized():
    allowed_widths = {"0.75", "0.875", "1", "1.25", "1.5", "1.75", "2", "2.5"}
    for path in (DOCS / "diagrams").glob("*.svg"):
        text = read(path)
        widths = set(re.findall(r'stroke-width="([0-9.]+)"', text))
        assert widths <= allowed_widths, f"{path.name} 线宽不在规范内: {widths}"
        assert 'shape-rendering="geometricPrecision"' in text, f"{path.name} 缺少几何精度"
        assert "font-family" in text, f"{path.name} 缺少统一字体"
        assert 'rx="14"' not in text, f"{path.name} 仍有过大圆角"
        for legacy in ("#f8fafc", "#e2e8f0", "#6366f1", "#1e293b", "#475569", "#64748b"):
            assert legacy not in text.lower(), f"{path.name} 仍有旧配色 {legacy}"


def test_inline_svg_diagrams_use_light_palette():
    def luminance(color: str) -> float:
        color = color.lstrip("#")
        channels = [int(color[i:i + 2], 16) / 255 for i in (0, 2, 4)]
        r, g, b = channels
        return 0.2126 * r + 0.7152 * g + 0.0722 * b

    pages = sorted((DOCS / "tutorial").glob("*.html"))
    for page in pages:
        name = page.name
        text = read(page)
        assert "background: rgba(26, 31, 46, 0.92)" not in text, f"{name} 的图容器仍是深色"
        assert "color: #DCE2EE" not in text, f"{name} 的图注仍是浅色"
        for svg in re.findall(r"<svg\b.*?</svg>", text, re.S):
            for tag, attrs in re.findall(r"<([a-zA-Z]+)\b([^>]*)>", svg):
                match = re.search(r'fill="#([0-9a-fA-F]{6})"', attrs)
                if not match:
                    continue
                color = match.group(1)
                if tag.lower() == "text":
                    assert luminance(color) < 0.6, f"{name} 有浅色文字 fill=#{color}"
                elif tag.lower() == "rect":
                    assert luminance(color) > 0.55, f"{name} 有深色矩形 fill=#{color}"


def test_coordinate_charts_use_thin_lines_and_small_points():
    math = read(DOCS / "tutorial" / "01-math.html")
    scatter = next(
        svg for svg in re.findall(r"<svg\b.*?</svg>", math, re.S) if "凶猛度" in svg
    )
    assert 'stroke-width="0.75"' in scatter
    assert 'r="2.5"' in scatter
    assert 'stroke-width="1.5"' not in scatter

    nlp = read(DOCS / "tutorial" / "03-nlp.html")
    embedding = next(
        svg for svg in re.findall(r"<svg\b.*?</svg>", nlp, re.S)
        if 'cx="150" cy="180"' in svg
    )
    assert 'stroke-width="0.75"' in embedding
    assert 'r="2.5"' in embedding

    vector = read(DOCS / "diagrams" / "vector-similarity.svg")
    assert 'stroke-width="0.75"' in vector
    assert 'r="8"' in vector
    gradient = read(DOCS / "diagrams" / "gradient-descent.svg")
    assert 'stroke-width="1.25"' in gradient
    assert 'r="5"' in gradient


def test_inline_svgs_are_well_formed():
    import xml.etree.ElementTree as ET

    redirect = read(DOCS / "ai-tutorial.html")
    assert "#0f172a" not in redirect.lower(), "教程跳转页仍使用深色主题"
    assert "tutorial/v2/site/index.html" in redirect, "教程入口没有指向 v2"

    for page in (DOCS / "tutorial").glob("*.html"):
        text = read(page)
        ids = re.findall(r'id="([^"]+)"', text)
        assert len(ids) == len(set(ids)), f"{page.name} 有重复 id"
        for svg in re.findall(r"<svg\b.*?</svg>", text, re.S):
            ET.fromstring(svg)


def test_no_active_powershell_script_dependency():
    ignored = {".venv", "node_modules", ".git", "dist", "runs"}
    ps1 = [
        path for path in ROOT.rglob("*.ps1")
        if not ignored.intersection(path.parts)
    ]
    assert ps1 == [], f"项目中仍有 PowerShell 脚本: {ps1}"

    bat_files = [ROOT / "setup.bat", *(ROOT / "scripts").rglob("*.bat")]
    assert bat_files
    for path in bat_files:
        text = read(path).lower()
        assert "powershell.exe" not in text, f"{path.name} 仍在调用 PowerShell"
        assert "pwsh" not in text, f"{path.name} 仍在调用 pwsh"

    for name in ["README.md", "docs/faq.md", "docs/guide.md", "docs/training-console.md"]:
        assert "```powershell" not in read(ROOT / name).lower(), f"{name} 仍以 PowerShell 标注代码块"

    for page in (DOCS / "tutorial").glob("*.html"):
        text = read(page).lower()
        assert "powershell" not in text, f"{page.name} 仍有 PowerShell 说明"
        assert "executionpolicy" not in text, f"{page.name} 仍提到执行策略"


def test_every_chapter_has_exercises_with_answers():
    chapter_ids = [f"ch{i}" for i in range(26)] + ["ch12b"]
    all_html = "\n".join(
        read(page) for page in (DOCS / "tutorial").glob("*.html")
    )
    for chapter_id in chapter_ids:
        marker = f'id="exercises-{chapter_id}"'
        assert marker in all_html, f"缺少 {chapter_id} 的章节练习"
        start = all_html.index(marker)
        block = all_html[start: all_html.index("</section>", start)]
        assert "<details>" in block, f"{chapter_id} 练习缺少折叠答案"
        assert "参考答案" in block, f"{chapter_id} 练习缺少答案标题"

    index = read(DOCS / "tutorial" / "exercises.html")
    for chapter_id in chapter_ids:
        assert f"#exercises-{chapter_id}" in index, f"练习索引缺少 {chapter_id}"

    markdown = read(DOCS / "ai-tutorial.md")
    assert markdown.count("### 练习") >= 11
    assert markdown.count("<details>") >= 11


def test_no_legacy_brand_references_in_tracked_files():
    term = "mini" + "mind"
    completed = subprocess.run(
        ["git", "grep", "-i", term],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    assert completed.returncode == 1, completed.stdout
    assert term not in completed.stdout.lower()


def test_data_guide_is_linked_and_actionable():
    guide = read(DOCS / "data-guide.md")
    assert "data/raw/pretrain_t2t_mini.jsonl" in guide
    assert "scripts/convert_dataset.py" in guide
    assert "LLM-Lab prepare --stages" in guide
    assert "data-guide.md" in read(ROOT / "README.md")
    assert "data-guide.md" in read(DOCS / "faq.md")
    assert (ROOT / "scripts" / "convert_dataset.py").is_file()
    assert (ROOT / "llm_lab" / "data" / "convert.py").is_file()


def test_basics_is_an_optional_supplement_at_the_bottom():
    index = read(DOCS / "tutorial" / "index.html")
    assert "补给与附录（选读）" in index
    assert index.count("00-basics.html#basic") == 1
    assert index.index("00-basics.html#basic0") > index.index("06-advanced.html#ch25")

    basics = read(DOCS / "tutorial" / "00-basics.html")
    assert "基础卷 · 选读补课" in basics
    assert "不是习题集" in basics
    for i in range(1, 11):
        assert f'href="#basic{i}"' in basics, f"基础卷缺少第 {i} 节目录链接"

    markdown = read(DOCS / "ai-tutorial.md")
    assert "## 基础卷（选读 · 补课）" in markdown
    assert markdown.index("## 第 0 章") < markdown.index("## 基础卷（选读 · 补课）")
    assert "不是主线必经" in markdown


def test_html_pages_include_diagram_animation_layer():
    pages = [
        "01-math.html", "02-nn.html", "03-nlp.html",
        "04-transformer.html", "05-training.html", "06-advanced.html",
    ]
    for name in pages:
        text = read(DOCS / "tutorial" / name)
        assert 'href="diagram-anim.css"' in text, f"{name} 未引入图表动画层"
    css = read(DOCS / "tutorial" / "diagram-anim.css")
    assert "@keyframes diagramFlow" in css
    assert "@keyframes diagramPulse" in css
    assert "@keyframes diagramIn" in css
    assert "prefers-reduced-motion" in css
    assert '[stroke-width="1"]' in css
    assert "stroke-linecap: round" in css


def test_visual_gallery_and_demo_exist():
    gallery = read(DOCS / "tutorial" / "visuals.html")
    for path in (DOCS / "diagrams").glob("*.svg"):
        assert path.name in gallery, f"视觉图集缺少 {path.name}"
    for demo in ("softmax", "attention", "multihead", "residual", "tokenizer", "gradient"):
        assert (DOCS / "tutorial" / "demos" / f"{demo}.html").is_file()
        assert f"demos/{demo}.html" in gallery


def test_interactive_demos_have_expected_mount_points():
    expected = {
        "attention.html": "heatmap",
        "multihead.html": "heads",
        "residual.html": "chart",
        "softmax.html": "bars",
        "tokenizer.html": "tokens",
        "gradient.html": "chart",
    }
    for filename, mount in expected.items():
        text = read(DOCS / "tutorial" / "demos" / filename)
        assert "<script" in text, f"{filename} 缺少脚本"
        assert mount in text, f"{filename} 缺少挂载点 {mount}"


def test_no_duplicate_style_open_tags():
    for page in (DOCS / "tutorial").glob("*.html"):
        text = read(page)
        assert not re.search(r"<style>\s*<style>", text), f"{page.name} 有重复的 <style> 开标签"


def test_demos_use_shared_light_theme():
    demo_dir = DOCS / "tutorial" / "demos"
    css = read(demo_dir / "demo.css")
    for token in (
        "--bg: #FAF8F5",
        "--accent: #4F46E5",
        "--border: #E2DED7",
        "--font-serif:",
        "color-scheme: light",
    ):
        assert token in css, f"demo.css 缺少统一主题 token: {token}"
    for name in ("softmax", "attention", "multihead", "residual", "tokenizer", "gradient"):
        text = read(demo_dir / f"{name}.html")
        assert 'href="demo.css"' in text, f"{name}.html 未引入共享浅色主题"
        assert "<style>" not in text, f"{name}.html 仍有独立深色样式"
        assert "#0f172a" not in text, f"{name}.html 仍有深色背景"
        assert "#111c33" not in text, f"{name}.html 仍有深色面板"


def test_html_image_references_exist():
    problems: list[str] = []
    for page in (DOCS / "tutorial").glob("*.html"):
        for src in re.findall(r'<img[^>]+src="([^"]+)"', read(page)):
            if src.startswith(("data:", "http://", "https://")):
                continue
            if not (page.parent / src).exists():
                problems.append(f"{page.name} -> {src}")
    assert problems == [], "HTML 图片引用失效:\n" + "\n".join(problems)


def test_every_lab_is_referenced_in_tutorial():
    html = "\n".join(
        [read(page) for page in (DOCS / "tutorial").glob("*.html")]
        + [read(page) for page in (DOCS / "v2" / "content").glob("*.md")]
    )
    labs = sorted(
        path.name for path in (ROOT / "labs").glob("*.py")
        if path.name != "__init__.py"
    )
    missing = [name for name in labs if f"labs/{name}" not in html]
    assert missing == [], f"教程未引用以下实验: {missing}"


def test_html_basics_page_covers_ten_lessons():
    text = read(DOCS / "tutorial" / "00-basics.html")
    for index in range(1, 11):
        assert f'id="basic{index}"' in text, f"缺少基础 {index}"
    assert text.count('class="chapter"') >= 11
    assert text.count('class="code-block"') >= 10


def test_html_links_resolve():
    problems: list[str] = []
    for page in (DOCS / "tutorial").glob("*.html"):
        for href in re.findall(r'<a[^>]+href="([^"]+)"', read(page)):
            if href.startswith(("#", "http://", "https://", "mailto:", "javascript:")):
                continue
            target = href.split("#", 1)[0]
            if target and not (page.parent / target).exists():
                problems.append(f"{page.name} -> {href}")
    assert problems == [], "HTML 链接失效:\n" + "\n".join(problems)

