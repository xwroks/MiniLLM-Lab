"""文档一致性测试：防止教程里的命令、链接、实验索引随代码演进漂移。"""

from __future__ import annotations

import json
import re
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"
TUTORIAL = DOCS / "v1"
SITE = TUTORIAL / "site"


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8")


def user_docs() -> list[Path]:
    files = [ROOT / "README.md", ROOT / "README.en.md"]
    for path in DOCS.rglob("*.md"):
        if "dev" in path.parts:
            continue
        files.append(path)
    return files


def test_tutorial_python_commands_exist():
    text = "\n".join(
        [read(path) for path in sorted((TUTORIAL / "content").glob("*.md"))]
        + [read(TUTORIAL / "README.md"), read(ROOT / "README.md")]
    )
    references = re.findall(r"uv run python ((?:labs|experiments)/[A-Za-z0-9_]+\.py)", text)
    assert references, "教程里应至少引用一个可运行实验"
    missing = sorted({ref for ref in references if not (ROOT / ref).is_file()})
    assert missing == [], f"教程引用了不存在的脚本: {missing}"


def test_every_lab_is_covered_by_smoke_test():
    labs = {path.name for path in (ROOT / "labs").glob("*.py")} - {"__init__.py", "_common.py"}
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
        "MiniLLM-Lab train --stage",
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


def test_no_legacy_tutorial_paths():
    stale = ("docs/tutorial", "ai-tutorial")
    hits: list[str] = []
    targets = [path for path in user_docs() if path.name != "CHANGELOG.md"]
    targets += list(SITE.glob("*.html")) + [DOCS / "index.html"]
    for path in targets:
        text = read(path)
        for pattern in stale:
            if pattern in text:
                hits.append(f"{path.relative_to(ROOT)}: {pattern}")
    assert hits == [], "仍有旧教程路径:\n" + "\n".join(hits)


def test_docs_entry_redirects_to_v1():
    redirect = read(DOCS / "index.html")
    assert "url=v1/site/index.html" in redirect
    assert "v1/site/index.html" in redirect
    assert "minillm-theme" in redirect
    assert 'html[data-theme="dark"]' in redirect
    assert "::-webkit-scrollbar" in redirect


def test_animated_svgs_are_well_formed_and_animated():
    import xml.etree.ElementTree as ET

    diagrams = sorted((DOCS / "diagrams").glob("*.svg"))
    assert len(diagrams) >= 20, "至少应有 20 张动画 SVG"
    for path in diagrams:
        ET.parse(path)  # 必须能作为 XML 解析
        text = read(path)
        assert "<animate" in text or "@keyframes" in text or 'data-static="true"' in text, (
            f'{path.name} 缺少动画定义（纯静态图请标 data-static="true"）'
        )
        assert "prefers-reduced-motion" in text, f"{path.name} 缺少减少动态效果适配"


def test_tutorial_has_no_mermaid_left():
    text = "\n".join(read(path) for path in (TUTORIAL / "content").glob("*.md"))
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


def test_inline_svgs_are_well_formed():
    import xml.etree.ElementTree as ET

    pages = sorted(SITE.glob("*.html"))
    assert pages, "v1 站点页面缺失，请先运行 docs/v1/build.py"
    for page in pages:
        text = read(page)
        ids = re.findall(r'id="([^"]+)"', text)
        assert len(ids) == len(set(ids)), f"{page.name} 有重复 id"
        for svg in re.findall(r"<svg\b.*?</svg>", text, re.S):
            ET.fromstring(svg)


def test_no_active_powershell_script_dependency():
    ignored = {
        ".venv",
        "node_modules",
        ".git",
        "dist",
        "build",
        "runs",
        "data",
        ".pytest_cache",
        ".ruff_cache",
        "__pycache__",
        "htmlcov",
    }
    forbidden_suffixes = {".ps1", ".psm1", ".psd1", ".cmd", ".vbs"}
    non_bat_scripts = [
        path
        for path in ROOT.rglob("*")
        if path.is_file()
        and path.suffix.lower() in forbidden_suffixes
        and not ignored.intersection(path.parts)
    ]
    assert non_bat_scripts == [], f"项目中仍有非 BAT 的 Windows 脚本: {non_bat_scripts}"

    bat_files = [path for path in ROOT.rglob("*.bat") if not ignored.intersection(path.parts)]
    assert bat_files
    for path in bat_files:
        text = read(path).lower()
        assert "powershell" not in text, f"{path.name} 仍在调用 PowerShell"
        assert "pwsh" not in text, f"{path.name} 仍在调用 pwsh"
        assert "executionpolicy" not in text, f"{path.name} 仍提到执行策略"

    for name in ["README.md", "docs/faq.md", "docs/guide.md", "docs/training-console.md"]:
        assert "```powershell" not in read(ROOT / name).lower(), (
            f"{name} 仍以 PowerShell 标注代码块"
        )

    for page in SITE.glob("*.html"):
        text = read(page).lower()
        assert "powershell" not in text, f"{page.name} 仍有 PowerShell 说明"
        assert "executionpolicy" not in text, f"{page.name} 仍提到执行策略"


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
    # 官方数据镜像仓库名必须保留原标识，允许这两个完整 slug，其余旧品牌字样一律禁止
    allowed = ("gongjy/minimind_dataset", "jingyaogong/minimind_dataset")
    filtered = completed.stdout.lower()
    for slug in allowed:
        filtered = filtered.replace(slug, "")
    assert term not in filtered, completed.stdout


def test_data_guide_is_linked_and_actionable():
    guide = read(DOCS / "data-guide.md")
    assert "data/raw/pretrain.jsonl" in guide
    assert "data/raw/sft.jsonl" in guide
    assert "scripts/convert_dataset.py" in guide
    assert "MiniLLM-Lab prepare --stages" in guide
    assert "data-guide.md" in read(ROOT / "README.md")
    assert "data-guide.md" in read(DOCS / "faq.md")
    assert (ROOT / "scripts" / "convert_dataset.py").is_file()
    assert (ROOT / "llm_lab" / "data" / "convert.py").is_file()


def test_html_pages_include_diagram_animation_layer():
    pages = sorted(SITE.glob("*.html"))
    assert pages, "v1 站点页面缺失，请先运行 docs/v1/build.py"
    for page in pages:
        assert re.search(r'href="diagram-anim\.css\?v=[0-9a-f]{10}"', read(page)), (
            f"{page.name} 未引入图表动画层（带内容哈希）"
        )
    css = read(TUTORIAL / "diagram-anim.css")
    # 动画只能辅助阅读：只允许连接线虚线流动，不得动画几何、透明度或颜色
    assert "@keyframes diagramFlow" in css, "共享层应保留连接线虚线流动"
    for keyframe in re.findall(r"@keyframes\s+[\w-]+\s*\{[^@]*", css):
        assert "transform" not in keyframe, "共享动画层不得动画 transform"
        assert "opacity" not in keyframe, "共享动画层不得动画 opacity"
        assert "fill" not in keyframe, "共享动画层不得动画 fill"
    # 虚线位移必须是虚线周期的整数倍，否则循环时图案会跳动
    dash = re.search(r"stroke-dasharray:\s*([0-9.]+)\s+([0-9.]+)", css)
    offset = re.search(r"stroke-dashoffset:\s*(-?[0-9.]+)", css)
    if dash and offset:
        period = float(dash.group(1)) + float(dash.group(2))
        assert abs(float(offset.group(1))) % period == 0, "虚线位移必须是周期的整数倍"
    # 共享动画层不得再引入位移 / 缩放 / 透明度渐变（会干扰阅读）
    for keyframe in re.findall(r"@keyframes\s+[\w-]+\s*\{[^@]*", css):
        assert "transform" not in keyframe, "共享动画层不得动画 transform"
        assert "opacity" not in keyframe, "共享动画层不得动画 opacity"
    # 入场动画已移除（方框滑动会干扰阅读）：只保留连接线的虚线流动
    assert "@keyframes diagramIn" not in css
    assert "prefers-reduced-motion" in css
    assert '[stroke-width="1"]' in css
    assert "stroke-linecap: round" in css


def test_interactive_demos_exist_with_mount_points():
    expected = {
        "attention.html": "heatmap",
        "multihead.html": "heads",
        "residual.html": "chart",
        "softmax.html": "bars",
        "tokenizer.html": "tokens",
        "gradient.html": "chart",
    }
    for filename, mount in expected.items():
        text = read(TUTORIAL / "demos" / filename)
        assert "<script" in text, f"{filename} 缺少脚本"
        assert mount in text, f"{filename} 缺少挂载点 {mount}"
        assert (SITE / "demos" / filename).is_file(), f"站点缺少演示 {filename}"


def test_demos_use_shared_theme():
    demo_dir = TUTORIAL / "demos"
    css = read(demo_dir / "demo.css")
    for token in (
        "--bg: #FAF8F5",
        "--accent: #4F46E5",
        "--border: #E2DED7",
        "--font-serif:",
        "color-scheme: light",
        'html[data-theme="dark"]',
        "--accent: #A5B4FC",
        "color-scheme: dark",
    ):
        assert token in css, f"demo.css 缺少统一主题 token: {token}"
    for name in ("softmax", "attention", "multihead", "residual", "tokenizer", "gradient"):
        text = read(demo_dir / f"{name}.html")
        assert 'href="demo.css"' in text, f"{name}.html 未引入共享主题"
        assert 'src="theme.js"' in text, f"{name}.html 未引入主题切换"
        assert "<style>" not in text, f"{name}.html 仍有独立样式"
        assert "#0f172a" not in text, f"{name}.html 仍有深色背景"
        assert "#111c33" not in text, f"{name}.html 仍有深色面板"


def test_every_lab_is_referenced_in_tutorial():
    text = "\n".join(read(path) for path in (TUTORIAL / "content").glob("*.md"))
    labs = sorted(
        path.name
        for path in (ROOT / "labs").glob("*.py")
        if path.name not in {"__init__.py", "_common.py"}
    )
    missing = [name for name in labs if f"labs/{name}" not in text]
    assert missing == [], f"教程未引用以下实验: {missing}"


def test_basics_page_covers_ten_lessons():
    text = read(SITE / "basics.html")
    for index in range(1, 11):
        assert f'id="basic{index}"' in text, f"缺少基础 {index}"


def test_site_pages_show_consistent_version():
    pattern = re.compile(
        r'class="tut-version-line">教程版：(\d+\.\d+\.\d+) · 代码版：(\d+\.\d+\.\d+)<'
    )
    version_file = (TUTORIAL / "VERSION").read_text(encoding="utf-8").strip()
    assert re.fullmatch(r"\d+\.\d+\.\d+", version_file), f"VERSION 不是 X.Y.Z: {version_file}"
    pyproject = read(ROOT / "pyproject.toml")
    code_match = re.search(r'(?m)^version = "([^"]+)"', pyproject)
    assert code_match, "pyproject.toml 缺少 project.version"
    code_version = code_match.group(1)
    pages = sorted(SITE.glob("*.html"))
    assert pages, "v1 站点页面缺失，请先运行 docs/v1/build.py"
    tutorial_versions: set[str] = set()
    code_versions: set[str] = set()
    for page in pages:
        matches = pattern.findall(read(page))
        assert matches, f"{page.name} 缺少「教程版 / 代码版」版本行"
        for tutorial, code in matches:
            tutorial_versions.add(tutorial)
            code_versions.add(code)
    assert tutorial_versions == {version_file}, (
        f"页面教程版与 VERSION 不一致: {sorted(tutorial_versions)}"
    )
    assert code_versions == {code_version}, (
        f"页面代码版与 pyproject 不一致: {sorted(code_versions)}"
    )
    # 侧栏版本在每页都有；首页作者行下方再显示一次，两处位置相同。
    assert len(pattern.findall(read(SITE / "index.html"))) >= 2, "首页作者行下方应有版本"


def test_version_bump_script_calculates_next_semver():
    import importlib.util

    module_path = ROOT / "scripts" / "bump_code_version.py"
    spec = importlib.util.spec_from_file_location("code_bump_version", module_path)
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    assert module.next_version("1.2.3", "patch") == "1.2.4"
    assert module.next_version("1.2.3", "minor") == "1.3.0"
    assert module.next_version("1.2.3", "major") == "2.0.0"


def test_bump_version_syncs_every_version_location(tmp_path, monkeypatch):
    """bump_version.py 必须能一次同步所有版本位置，避免手工漏改。

    测试必须在临时副本上跑：直接在真实仓库上改 6 个版本文件再恢复，
    并行执行时其他测试会读到中间的 ``9.8.7``，进程被中断还会把仓库写坏。
    """
    import importlib.util

    module_path = ROOT / "scripts" / "bump_code_version.py"
    spec = importlib.util.spec_from_file_location("code_bump_version_sync", module_path)
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)

    attributes = (
        "PYPROJECT",
        "PACKAGE_INIT",
        "CONSOLE_PACKAGE",
        "CONSOLE_LOCK",
        "UV_LOCK",
        "README",
        "README_EN",
        "TUTORIAL_README",
        "TUTORIAL_README_EN",
        "COMPATIBILITY",
        "COMPATIBILITY_EN",
    )
    copies: list[Path] = []
    for attribute in attributes:
        original = getattr(module, attribute)
        # 所有目标文件都必须真实存在，否则"同步"只是空转
        assert original.is_file(), f"版本同步目标缺失: {original}"
        copy = tmp_path / f"{attribute}-{original.name}"
        copy.write_text(original.read_text(encoding="utf-8"), encoding="utf-8")
        monkeypatch.setattr(module, attribute, copy)
        copies.append(copy)

    module.sync_version_files("9.8.7")
    for path in copies:
        assert "9.8.7" in path.read_text(encoding="utf-8"), f"{path.name} 未同步版本号"
    # 同步到非法版本号必须报错而不是写坏文件
    try:
        module.sync_version_files("not-a-version")
    except ValueError:
        pass
    else:
        raise AssertionError("非法版本号应当被拒绝")


def test_bump_version_creates_missing_changelog_section(tmp_path, monkeypatch):
    """insert_changelog_entry 必须给不存在的版本新建小节，而不是挤进旧版本标题下。"""
    import importlib.util

    module_path = ROOT / "scripts" / "bump_code_version.py"
    spec = importlib.util.spec_from_file_location("code_bump_new_section", module_path)
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)

    changelog = tmp_path / "CHANGELOG.md"
    changelog.write_text(
        "# 更新日志\n\n## [1.2.3] - 2020-01-01\n\n### 变更\n\n- 旧条目\n",
        encoding="utf-8",
    )
    monkeypatch.setattr(module, "CHANGELOG", changelog)

    assert module.insert_changelog_entry("1.2.4", "新功能") is True
    text = changelog.read_text(encoding="utf-8")
    assert "## [1.2.4] - " in text
    assert "### 变更" in text
    assert "- 新功能" in text
    assert text.index("## [1.2.4]") < text.index("## [1.2.3]"), "新版本须排在旧版本之前"

    # 重复登记同一条说明应跳过，不产生两条
    assert module.insert_changelog_entry("1.2.4", "新功能") is False
    assert changelog.read_text(encoding="utf-8").count("- 新功能") == 1


def test_git_tag_matches_code_version_when_present():
    """HEAD 上有代码版 vX.Y.Z 标签时必须与 pyproject 一致；教程版 tutorial-* 不计。"""
    pyproject = read(ROOT / "pyproject.toml")
    match = re.search(r'(?m)^version = "([^"]+)"', pyproject)
    assert match, "pyproject.toml 缺少 project.version"
    version = match.group(1)
    result = subprocess.run(
        ["git", "tag", "--points-at", "HEAD"],
        cwd=ROOT,
        capture_output=True,
        text=True,
    )
    if result.returncode != 0:
        # 普通开发提交不一定打标签；只有打了标签的发布提交才强制对齐。
        return
    code_tags = sorted(tag for tag in result.stdout.split() if re.fullmatch(r"v\d+\.\d+\.\d+", tag))
    if not code_tags:
        # 教程版标签（tutorial-v1.0.19）与代码版号是两条线。
        return
    assert code_tags == [f"v{version}"], f"Git 代码标签 {code_tags} 与代码版号 {version} 不一致"


def test_project_versions_match_code_version():
    """共享代码版号在所有工程位置一致；V1 教程版号独立演进。"""
    pyproject = read(ROOT / "pyproject.toml")
    match = re.search(r'(?m)^version = "([^"]+)"', pyproject)
    assert match, "pyproject.toml 缺少 project.version"
    version = match.group(1)

    from llm_lab import __version__

    assert __version__ == version, "llm_lab.__version__ 与 pyproject.toml 不一致"

    uv_lock = read(ROOT / "uv.lock")
    lock_match = re.search(r'(?ms)^name = "minillm-lab"\r?\nversion = "([^"]+)"', uv_lock)
    assert lock_match, "uv.lock 缺少 minillm-lab 版本"
    assert lock_match.group(1) == version, "uv.lock 版本与 pyproject.toml 不一致"

    console = json.loads(read(ROOT / "console" / "package.json"))
    assert console["version"] == version, "console/package.json 版本不一致"

    console_lock = json.loads(read(ROOT / "console" / "package-lock.json"))
    assert console_lock["version"] == version, "console/package-lock.json 根版本不一致"
    assert console_lock["packages"][""]["version"] == version, (
        "console/package-lock.json 包版本不一致"
    )

    tutorial_version = read(TUTORIAL / "VERSION").strip()
    assert re.fullmatch(r"\d+\.\d+\.\d+", tutorial_version), (
        f"V1 教程版号不是 X.Y.Z: {tutorial_version}"
    )


def test_doc_version_badges_match_code_version():
    """README 与 V1 兼容性文档里的代码版徽标不能停在旧版本。"""
    pyproject = read(ROOT / "pyproject.toml")
    match = re.search(r'(?m)^version = "([^"]+)"', pyproject)
    assert match, "pyproject.toml 缺少 project.version"
    version = match.group(1)

    assert f"代码版 {version}" in read(ROOT / "README.md"), (
        "README.md 的教程版本徽标没有同步代码版号"
    )
    assert f"当前 `{version}`" in read(TUTORIAL / "README.md"), (
        "docs/v1/README.md 的代码版号没有同步"
    )
    assert f"**共享代码版**：`{version}`" in read(TUTORIAL / "COMPATIBILITY.md"), (
        "docs/v1/COMPATIBILITY.md 的共享代码版号没有同步"
    )


def test_guide_lists_every_comparison_experiment():
    """guide 的对比实验表不能漏掉 experiments/ 下的主实验。"""
    guide = read(ROOT / "docs" / "guide.md")
    experiments = sorted(
        path.name for path in (ROOT / "experiments").glob("*.py") if path.name != "__init__.py"
    )
    missing = [name for name in experiments if name not in guide]
    assert missing == [], f"docs/guide.md 缺少对比实验: {missing}"


def test_doc_version_badges_match_tutorial_version():
    """教程正文或站点变更后，VERSION 与三处教程版徽标必须一起更新。"""
    version = read(TUTORIAL / "VERSION").strip()

    assert f"教程版 {version}" in read(ROOT / "README.md"), (
        "README.md 的教程版本徽标没有同步教程版号"
    )
    assert f"当前 `{version}`" in read(TUTORIAL / "README.md"), (
        "docs/v1/README.md 的教程版号没有同步"
    )
    assert f"**教程版**：`{version}`" in read(TUTORIAL / "COMPATIBILITY.md"), (
        "docs/v1/COMPATIBILITY.md 的教程版号没有同步"
    )
