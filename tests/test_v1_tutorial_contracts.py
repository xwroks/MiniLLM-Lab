from __future__ import annotations

import importlib.util
import re
import unicodedata
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
BUILD_PATH = ROOT / "docs" / "v1" / "build.py"


def load_build():
    spec = importlib.util.spec_from_file_location("v1_build_contracts", BUILD_PATH)
    module = importlib.util.module_from_spec(spec)
    assert spec.loader is not None
    spec.loader.exec_module(module)
    return module


def test_v1_sources_have_unique_metadata_and_existing_labs():
    build = load_build()
    chapters = build.load_sources(build.DEFAULT_CONTENT)
    assert len(chapters) == 49
    ids = [chapter["id"] for chapter in chapters]
    numbers = [str(chapter["number"]) for chapter in chapters]
    assert len(ids) == len(set(ids))
    assert len(numbers) == len(set(numbers))
    assert [float(chapter["order"]) for chapter in chapters] == sorted(
        float(chapter["order"]) for chapter in chapters
    )
    ids = {chapter["id"] for chapter in chapters}
    for chapter in chapters:
        assert chapter["title"], f"{chapter['id']} 缺少主标题"
        assert chapter.get("nav_title"), f"{chapter['id']} 缺少侧栏标题"
        assert chapter["subtitle"], f"{chapter['id']} 缺少副标题"
        assert chapter["level"] in {"入门", "核心", "进阶", "选读", "实战"}
        assert int(chapter["duration"]) > 0
        for prereq in chapter.get("prereq") or []:
            assert prereq in ids, f"{chapter['id']} 引用了不存在的前置章节: {prereq}"
        assert "——" not in chapter["title"], f"{chapter['id']} 主标题仍含破折号"
        assert "？" not in chapter["title"], f"{chapter['id']} 主标题仍含问号"
        assert len(chapter["title"]) <= 36, f"{chapter['id']} 主标题过长"
        nav_title = str(chapter["nav_title"])
        nav_width = sum(
            2 if unicodedata.east_asian_width(char) in "WF" else 1 for char in nav_title
        )
        assert nav_width <= 24, (
            f"{chapter['id']} 侧栏标题过宽：{nav_width} > 24（双字节按 2 计）：{nav_title}"
        )
        assert re.search(r"[\u4e00-\u9fff]", chapter["title"]), (
            f"{chapter['id']} 主标题需以中文为主"
        )
        assert "：" in chapter["title"], (
            f"{chapter['id']} 主标题需采用「主题：一句话说明」写法，避免单独名词"
        )
        assert len(chapter["subtitle"]) <= 28, f"{chapter['id']} 副标题过长"
        # 编号约定：order 是权威排序键，number 只用于显示。
        # 整数 order -> order + 1 的两位数字；插章用小数 order -> 数字 + 字母后缀。
        order = float(chapter["order"])
        number = str(chapter["number"])
        if chapter["id"] == "basics":
            assert number == "49", "基础卷在 V1 的显示编号为 49"
            continue
        assert order == int(order) or number[-1].isalpha(), (
            f"{chapter['id']} 的 order={order} 与编号 {number} 不匹配："
            "插章请用小数 order 配字母后缀（如 12.5 -> 12B）"
        )
        assert int(number[:2]) == int(order) + 1, (
            f"{chapter['id']} 的编号 {number} 与 order={order} 不一致"
        )
        if order == int(order):
            assert number == f"{int(order) + 1:02d}", (
                f"{chapter['id']} 的编号 {number} 应为 {int(order) + 1:02d}"
            )

        for lab in chapter.get("labs") or []:
            assert (ROOT / lab).is_file(), f"{chapter['id']} 引用了不存在的 lab: {lab}"
        for experiment in chapter.get("experiments") or []:
            assert (ROOT / experiment).is_file(), (
                f"{chapter['id']} 引用了不存在的 experiment: {experiment}"
            )


def test_v1_index_states_real_chapter_count(tmp_path):
    """首页「全 N 章」必须是实际章节数，不允许再出现写死的历史数字。"""
    build = load_build()
    chapters = build.load_sources(build.DEFAULT_CONTENT)
    site = tmp_path / "site"
    build.build_site(out_dir=site)
    index_html = (site / "index.html").read_text(encoding="utf-8")
    stated = re.findall(r"全 (\d+) 章", index_html)
    assert stated, "首页缺少「全 N 章」说明"
    assert all(count == str(len(chapters)) for count in stated), (
        f"首页章节数与内容源不一致：页面写 {stated}，实际 {len(chapters)} 章"
    )


def test_v1_build_contracts_pages_links_and_exercises(tmp_path):
    build = load_build()
    site = tmp_path / "site"
    written = build.build_site(out_dir=site)
    assert len(written) == 59
    assert (site / "index.html").is_file()
    assert (site / "exercises.html").is_file()
    assert (site / "search.html").is_file()
    assert not (site / "search.json").exists(), "搜索索引应写成 search-index.js，不再产出 JSON"
    assert not (tmp_path / "book.md").exists(), "整书 Markdown 章节已移除，不应再产出 book.md"
    # docs/index.html 由构建生成，只做跳转
    assert (tmp_path / "index.html").is_file()
    assert "site/index.html" in (tmp_path / "index.html").read_text(encoding="utf-8")
    # 索引拆到独立 .js：file:// 下 fetch 会被跨源策略拦截，<script src> 不受影响
    search_html = (site / "search.html").read_text(encoding="utf-8")
    assert re.search(r'<script src="search-index\.js\?v=[0-9a-f]{10}"></script>', search_html), (
        "search.html 应加载带内容哈希的 search-index.js"
    )
    assert "const SEARCH_INDEX = " not in search_html, "搜索索引不应再内联进 search.html"
    search_js = (site / "search-index.js").read_text(encoding="utf-8")
    assert search_js.startswith("const SEARCH_INDEX = ")
    assert '"title"' in search_js
    for name in ("theme.css", "tutorial.css", "diagram-anim.css"):
        assert (site / name).is_file()

    pages = sorted(site.glob("*.html"))

    # 每个页面都要有 favicon，且图标文件真实存在（否则浏览器控制台一直报 404）
    for page in pages:
        html = page.read_text(encoding="utf-8")
        match = re.search(r'<link rel="icon" href="([^"]+)"', html)
        assert match, f"{page.name} 缺少 favicon 声明"
        icon = site / match.group(1)
        assert icon.is_file(), f"{page.name} 的 favicon 不存在: {match.group(1)}"

    all_ids = {}
    for page in pages:
        text = page.read_text(encoding="utf-8")
        ids = re.findall(r'id="([^"]+)"', text)
        assert len(ids) == len(set(ids)), f"{page.name} 有重复 id"
        all_ids[page.name] = set(ids)

    exercises = (site / "exercises.html").read_text(encoding="utf-8")
    for page in pages:
        text = page.read_text(encoding="utf-8")
        assert "../book.md" not in text, f"{page.name} 仍在链接已移除的整书 Markdown"
        for href in re.findall(r'<(?:a|link)[^>]+href="([^"]+)"', text):
            if href.startswith(("http://", "https://", "mailto:", "#")):
                continue
            target, _, anchor = href.partition("#")
            if target.endswith(".html"):
                target_path = (site / target).resolve()
                assert target_path.is_file(), f"{page.name} -> missing {href}"
                if anchor:
                    assert anchor in all_ids.get(target_path.name, set()), (
                        f"{page.name} -> missing anchor {href}"
                    )
            elif target.endswith(".md"):
                if target.startswith("../"):
                    # 指向仓库 docs/ 的共享文档（如 data-guide.md）由 check_links 审计；
                    # 临时站点不在真实目录深度，无法用相对路径直接校验。
                    continue
                assert (tmp_path / target.replace("site/", "")).is_file() or (
                    tmp_path / target
                ).is_file()
            elif target.endswith(".css"):
                assert (site / target).is_file()
        for src in re.findall(r'<img[^>]+src="([^"]+)"', text):
            if src.startswith("../../diagrams/"):
                assert (ROOT / "docs" / "diagrams" / src.split("../../diagrams/", 1)[1]).is_file()
            elif src.startswith("data:"):
                continue
            else:
                assert (site / src).exists(), f"{page.name} -> missing image {src}"

    for chapter in build.load_sources(build.DEFAULT_CONTENT):
        if chapter["_has_exercises"]:
            anchor = "basic0" if chapter["id"] == "basics" else f"exercises-{chapter['id']}"
            assert f"{build.page_name(chapter)}#{anchor}" in exercises


def test_v1_chapter_headers_start_with_number(tmp_path):
    build = load_build()
    site = tmp_path / "site"
    build.build_site(out_dir=site)

    for chapter in build.load_sources(build.DEFAULT_CONTENT):
        text = (site / build.page_name(chapter)).read_text(encoding="utf-8")
        labels = re.findall(r'<span class="chapter-num">([^<]*)</span>', text)
        assert labels, f"{chapter['id']} 缺少章节标签"
        assert all("CHAPTER" not in label.upper() for label in labels), (
            f"{chapter['id']} 的标签仍含 CHAPTER: {labels}"
        )
        cleaned = [label.strip() for label in labels]
        if chapter["id"] == "basics":
            assert cleaned[0].startswith("基础卷"), f"{chapter['id']} 的标签格式异常: {cleaned[0]}"
        else:
            assert len(cleaned) == 1, f"{chapter['id']} 的章节标签数量异常: {cleaned}"
            number = str(chapter["number"])
            assert cleaned[0] == f"{number} · {chapter['section']}", (
                f"{chapter['id']} 的标签格式异常: {cleaned[0]}"
            )


def test_v1_committed_site_is_current(tmp_path):
    build = load_build()
    tmp_site = tmp_path / "site"
    build.build_site(out_dir=tmp_site)

    committed_site = ROOT / "docs" / "v1" / "site"
    generated = {
        path.relative_to(tmp_site).as_posix(): path
        for path in tmp_site.rglob("*")
        if path.is_file()
    }
    committed = {
        path.relative_to(committed_site).as_posix(): path
        for path in committed_site.rglob("*")
        if path.is_file()
    }
    assert generated.keys() == committed.keys(), "v1 site 文件集合与构建结果不一致"
    for name, path in generated.items():
        assert path.read_bytes() == committed[name].read_bytes(), f"v1 site 过期: {name}"


def test_v1_build_contracts_is_deterministic(tmp_path):
    build = load_build()
    first = tmp_path / "first"
    second = tmp_path / "second"
    build.build_site(out_dir=first)
    build.build_site(out_dir=second)
    for path in sorted(first.iterdir()):
        if path.is_file():
            assert path.read_bytes() == (second / path.name).read_bytes(), (
                f"{path.name} 构建结果不一致"
            )


def test_code_blocks_are_syntax_highlighted():
    """所有章节代码块按围栏语言着色：text 保持纯文本，语言 token 有 CSS 配色。"""
    build = load_build()

    def inner(card: str) -> str:
        match = re.search(r"<pre><code[^>]*>(.*?)</code></pre>", card, re.S)
        assert match, card
        return match.group(1)

    python_card = build.code_card("python", "def add(a, b):\n    return a + b\n")
    assert '<span class="k">def</span>' in python_card
    assert 'class="language-python"' in python_card

    json_card = build.code_card("json", '{"a": 1}\n')
    assert '<span class="nt">' in json_card
    assert '<span class="mi">1</span>' in json_card

    terminal = inner(build.code_card("text", "uv run python labs/10_ngram.py\n"))
    assert "<span" not in terminal, "text 围栏不应被着色"
    assert "uv run python labs/10_ngram.py" in terminal

    unknown = inner(build.code_card("not-a-language", "x = 1\n"))
    assert "<span" not in unknown, "未知语言应回退为纯文本"

    theme = (ROOT / "docs" / "v1" / "theme.css").read_text(encoding="utf-8")
    for token in (".c1", ".k", ".s", ".nf", ".mi", ".o", ".nb"):
        assert f".code-block pre {token}" in theme, f"缺少 token 配色: {token}"
