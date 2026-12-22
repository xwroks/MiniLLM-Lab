"""中/英双语教程、工程课与语言切换的回归测试。

覆盖：

- 中英文页面成对存在，语言切换入口、脚本与 `llm-lab.lang` 约定一致；
- 两套站点（教程 / 工程课）的本地链接、锚点、资源与图表数据均可解析；
- 英文站点的生成结果完全来自英文素材源，且英文页面没有意外混入中文；
- 构建器能从源重新生成已提交的中英文站点；
- 真实无头浏览器中验证：中文→英文切换保留页面与锚点、记住偏好、返回中文；
  已保存英文偏好的情况下访问中文 URL 会先跳到对应英文页。
"""

from __future__ import annotations

import importlib.util
import json
import re
import shutil
import subprocess
import sys
import threading
from html.parser import HTMLParser
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import unquote, urlsplit

import pytest

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"
V1 = DOCS / "v1"
BUILD = DOCS / "build"
V1_SITE = V1 / "site"
V1_SITE_EN = V1_SITE / "en"
COURSE_SITE = BUILD / "site"
COURSE_SITE_EN = COURSE_SITE / "en"
SWITCH_JS = DOCS / "lang-switch.js"
SWITCH_COPIES = (
    V1_SITE / "lang-switch.js",
    V1_SITE_EN / "lang-switch.js",
    COURSE_SITE / "lang-switch.js",
    COURSE_SITE_EN / "lang-switch.js",
)
CJK = re.compile(r"[\u3400-\u4dbf\u4e00-\u9fff]")
SKIP_SCHEMES = {"http", "https", "mailto", "tel", "javascript", "data", "ftp"}

CHROME_CANDIDATES = ("google-chrome", "chromium", "chromium-browser", "chrome", "msedge")
WINDOWS_BROWSERS = (
    r"C:\Program Files\Google\Chrome\Application\chrome.exe",
    r"C:\Program Files (x86)\Google\Chrome\Application\chrome.exe",
    r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe",
    r"C:\Program Files\Microsoft\Edge\Application\msedge.exe",
)


class Page(HTMLParser):
    """收集页面语言、链接、锚点、脚本、切换入口与图表挂载点。"""

    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.lang: str | None = None
        self.ids: set[str] = set()
        self.links: list[tuple[str, str]] = []
        self.scripts: list[str] = []
        self.switches: list[dict[str, str]] = []
        self.fallbacks: list[str] = []
        self.charts: list[str] = []

    def handle_starttag(self, tag: str, attrs) -> None:
        values = {key: (value or "") for key, value in attrs}
        if tag == "html":
            self.lang = values.get("lang")
        if values.get("id"):
            self.ids.add(values["id"])
        if tag in {"a", "area"} and values.get("name"):
            self.ids.add(values["name"])
        for name in ("href", "src"):
            if values.get(name):
                self.links.append((f"{tag}[{name}]", values[name]))
        if tag == "script" and values.get("src"):
            self.scripts.append(values["src"].split("?", 1)[0])
        if tag == "a" and "data-lang-switch" in values:
            self.switches.append(values)
        if values.get("data-fallback"):
            self.fallbacks.append(values["data-fallback"])
        if values.get("data-chart"):
            self.charts.append(values["data-chart"])


def _parse(path: Path) -> Page:
    parser = Page()
    parser.feed(path.read_text(encoding="utf-8"))
    return parser


def _load_module(path: Path, name: str):
    spec = importlib.util.spec_from_file_location(name, path)
    assert spec and spec.loader, f"cannot load {path}"
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def _switch_anchor_texts(text: str, lang: str) -> list[str]:
    pattern = re.compile(
        rf'<a\b[^>]*\bdata-lang-switch="{re.escape(lang)}"[^>]*>(.*?)</a>', re.S | re.I
    )
    return [re.sub(r"<[^>]+>", "", item).strip() for item in pattern.findall(text)]


def _site_pages() -> list[tuple[str, Path, Path]]:
    """返回 (站点标签, 中文页, 对应英文页) 列表。"""
    pairs: list[tuple[str, Path, Path]] = []
    for label, zh_root, en_root in (
        ("tutorial", V1_SITE, V1_SITE_EN),
        ("course", COURSE_SITE, COURSE_SITE_EN),
    ):
        zh_names = sorted(path.name for path in zh_root.glob("*.html"))
        en_names = sorted(path.name for path in en_root.glob("*.html"))
        assert zh_names == en_names, f"{label}: 中英文页面集合不一致"
        for name in zh_names:
            pairs.append((label, zh_root / name, en_root / name))
    return pairs


def _all_html_pages(root: Path) -> list[Path]:
    return sorted(path for path in root.rglob("*.html") if path.is_file())


def _resolve_link(page: Path, raw: str) -> tuple[Path | None, str]:
    parts = urlsplit(raw.strip())
    scheme = parts.scheme.lower()
    if scheme in SKIP_SCHEMES or raw.startswith("//"):
        return None, ""
    target_text = unquote(parts.path)
    if not target_text:
        return page, unquote(parts.fragment)
    target = (page.parent / target_text).resolve()
    return target, unquote(parts.fragment)


def _ids_for(path: Path, cache: dict[Path, set[str]]) -> set[str]:
    if path not in cache:
        cache[path] = _parse(path).ids
    return cache[path]


def _check_local_links(page: Path, problems: list[str], cache: dict[Path, set[str]]) -> None:
    parser = _parse(page)
    rel = page.relative_to(ROOT).as_posix()
    for attr, raw in parser.links:
        if not raw.strip() or raw.startswith("#"):
            # 与仓库现有 check_links 审计保持一致：页内纯 #fragment 链接由
            # 页面脚本/模板自行管理，不在本链接审计中判定（跨页锚点仍检查）。
            continue
        target, fragment = _resolve_link(page, raw)
        if target is None:
            continue
        try:
            target.relative_to(ROOT.resolve())
        except ValueError:
            problems.append(f"{rel}: {attr} escapes repository -> {raw}")
            continue
        if target.is_dir():
            target = target / "index.html"
        if not target.is_file():
            problems.append(f"{rel}: {attr} missing -> {raw}")
            continue
        if fragment and target.suffix.lower() in {".html", ".htm"}:
            if fragment not in _ids_for(target, cache):
                problems.append(f"{rel}: {attr} missing anchor #{fragment} -> {raw}")

    # 图表回退图与图表模块/数据（内联在 HTML 属性里，不进 href/src）。
    locale_root = V1_SITE_EN if page.is_relative_to(V1_SITE_EN) else V1_SITE
    for fallback in parser.fallbacks:
        target = (locale_root / unquote(fallback)).resolve()
        if not target.is_file():
            problems.append(f"{rel}: missing data-fallback -> {fallback}")
    for chart_id in parser.charts:
        if not (locale_root / "charts" / "charts" / f"{chart_id}.js").is_file():
            problems.append(f"{rel}: missing chart module -> charts/charts/{chart_id}.js")
        data_js = locale_root / "charts" / "data" / f"{chart_id}.js"
        if not data_js.is_file():
            problems.append(f"{rel}: missing chart data bundle -> charts/data/{chart_id}.js")


def test_language_switch_script_copies_are_identical():
    assert SWITCH_JS.is_file(), "缺少 docs/lang-switch.js"
    source = SWITCH_JS.read_bytes()
    assert b"llm-lab.lang" in source
    for copy in SWITCH_COPIES:
        assert copy.is_file(), f"缺少语言切换脚本副本: {copy.relative_to(ROOT)}"
        assert copy.read_bytes() == source, f"语言切换脚本副本与源不一致: {copy.relative_to(ROOT)}"


def test_every_page_has_matching_language_switch():
    pages = _site_pages()
    # 教程站 56 个 HTML 页面（49 章 + 7 个导航/工具页）；搜索索引与跳转页不计入 HTML。
    assert sum(1 for label, _, _ in pages if label == "tutorial") == 56
    assert sum(1 for label, _, _ in pages if label == "course") == 11
    problems: list[str] = []
    for label, zh, en in pages:
        zh_text = zh.read_text(encoding="utf-8")
        en_text = en.read_text(encoding="utf-8")
        zh_parser = _parse(zh)
        en_parser = _parse(en)
        if zh_parser.lang != "zh-CN":
            problems.append(f"{zh.relative_to(ROOT)}: html lang={zh_parser.lang!r}")
        if en_parser.lang != "en":
            problems.append(f"{en.relative_to(ROOT)}: html lang={en_parser.lang!r}")

        for path, parser, counterpart, target_lang, label_text in (
            (zh, zh_parser, en, "en", "English"),
            (en, en_parser, zh, "zh", "中文"),
        ):
            rel = path.relative_to(ROOT).as_posix()
            if "lang-switch.js" not in parser.scripts:
                problems.append(f"{rel}: 缺少 lang-switch.js")
            head = re.search(
                r"<head\b[^>]*>(.*?)</head>", path.read_text(encoding="utf-8"), re.I | re.S
            )
            if not head or "lang-switch.js" not in head.group(1):
                problems.append(f"{rel}: lang-switch.js 必须在 <head> 中加载")
            switches = [s for s in parser.switches if s.get("data-lang-switch") == target_lang]
            if not switches:
                problems.append(f"{rel}: 缺少 data-lang-switch={target_lang}")
            for switch in switches:
                href = switch.get("href", "")
                resolved, _ = _resolve_link(path, href)
                if resolved != counterpart.resolve():
                    problems.append(
                        f"{rel}: 切换目标 {href!r} 不是 {counterpart.relative_to(ROOT)}"
                    )
            anchor_texts = _switch_anchor_texts(path.read_text(encoding="utf-8"), target_lang)
            if not anchor_texts or not any(label_text in text for text in anchor_texts):
                problems.append(f"{rel}: 切换入口缺少可见文案 {label_text!r}: {anchor_texts}")
        # 中英文标题应不同且不为空。
        zh_title = re.search(r"<title>(.*?)</title>", zh_text, re.S)
        en_title = re.search(r"<title>(.*?)</title>", en_text, re.S)
        if not zh_title or not en_title:
            problems.append(f"{label}: {zh.name} 缺少 <title>")
        elif zh_title.group(1).strip() == en_title.group(1).strip():
            problems.append(f"{label}: {zh.name} 中英文标题相同: {zh_title.group(1)!r}")
    assert problems == [], "语言切换入口/约定问题:\n" + "\n".join(problems)


def test_english_sites_contain_no_unexpected_chinese():
    problems: list[str] = []
    roots = (V1_SITE_EN, COURSE_SITE_EN)
    for root in roots:
        for page in _all_html_pages(root):
            text = page.read_text(encoding="utf-8")
            # 英文页上唯一允许的汉字是切换回中文的按钮文案「中文」。
            stripped = text.replace("中文", "")
            match = CJK.search(stripped)
            if match:
                line = stripped.count("\n", 0, match.start()) + 1
                problems.append(
                    f"{page.relative_to(ROOT)}:{line}: 英文页面出现汉字 {match.group(0)!r}"
                )
            if "中文" not in text and "data-lang-switch" in text:
                problems.append(f"{page.relative_to(ROOT)}: 切换入口缺少「中文」文案")
    # 英文源码目录也不应残留中文（教程章节、课程内容、示例与页面源码）。
    for directory in (
        V1 / "content-en",
        BUILD / "content-en",
        BUILD / "examples-en",
        DOCS / "diagrams-en",
        V1 / "en" / "demos",
    ):
        if not directory.is_dir():
            problems.append(f"缺少英文源码目录: {directory.relative_to(ROOT)}")
            continue
        for path in sorted(directory.rglob("*")):
            if not path.is_file() or path.suffix.lower() not in {
                ".md",
                ".py",
                ".html",
                ".svg",
                ".css",
                ".js",
            }:
                continue
            match = CJK.search(path.read_text(encoding="utf-8", errors="strict"))
            if match:
                problems.append(f"{path.relative_to(ROOT)}: 英文源码含汉字 {match.group(0)!r}")
    assert problems == [], "英文版混入中文:\n" + "\n".join(problems[:30])


def test_chinese_sites_still_present_chinese():
    for path in (
        V1_SITE / "index.html",
        V1_SITE / "ch3.html",
        COURSE_SITE / "index.html",
        COURSE_SITE / "01.html",
    ):
        assert path.is_file(), f"缺少中文页面: {path.relative_to(ROOT)}"
        text = path.read_text(encoding="utf-8")
        assert CJK.search(text), f"中文页面缺少中文内容: {path.relative_to(ROOT)}"
        assert _parse(path).lang == "zh-CN"


def test_links_anchors_and_assets_resolve_in_both_languages():
    problems: list[str] = []
    cache: dict[Path, set[str]] = {}
    pages = _all_html_pages(V1_SITE) + _all_html_pages(COURSE_SITE)
    assert len(pages) >= 2 * (56 + 11)
    for page in pages:
        _check_local_links(page, problems, cache)
    assert problems == [], "双语站点链接/锚点/资源问题:\n" + "\n".join(problems[:40])


def _assert_tree_matches(
    source: Path, target: Path, *, allow_asset_hash: bool = False
) -> None:
    expected = {p.relative_to(source).as_posix(): p for p in source.rglob("*") if p.is_file()}
    actual = {p.relative_to(target).as_posix(): p for p in target.rglob("*") if p.is_file()}
    missing = sorted(set(expected) - set(actual))
    extra = sorted(set(actual) - set(expected))
    assert not missing, f"{target.relative_to(ROOT)} 缺少文件: {missing[:10]}"
    assert not extra, f"{target.relative_to(ROOT)} 多出文件: {extra[:10]}"
    for name, source_file in expected.items():
        if allow_asset_hash and name.endswith(".html"):
            expected_text = source_file.read_text(encoding="utf-8")
            actual_text = re.sub(
                r"\?v=[0-9a-f]{10}(?=[\"'])", "", actual[name].read_text(encoding="utf-8")
            )
            assert actual_text == expected_text, (
                f"{target.relative_to(ROOT)}/{name} 与源不一致（仅允许 ?v= 内容哈希差异）"
            )
            continue
        assert source_file.read_bytes() == actual[name].read_bytes(), (
            f"{target.relative_to(ROOT)}/{name} 与源不一致"
        )


def test_english_generated_assets_match_sources():
    # 教程：英文图集、演示、图标、CSS 与英文源逐字节一致（演示 HTML 允许资源哈希参数）。
    _assert_tree_matches(DOCS / "diagrams-en", V1_SITE_EN / "diagrams")
    for subdir in ("demos", "assets"):
        _assert_tree_matches(
            V1 / "en" / subdir, V1_SITE_EN / subdir, allow_asset_hash=(subdir == "demos")
        )
    for name in ("theme.css", "tutorial.css", "diagram-anim.css"):
        assert (V1 / "en" / name).read_bytes() == (V1_SITE_EN / name).read_bytes(), (
            f"英文 {name} 过期"
        )
    # 教程：英文图表运行时/模块与数据 JSON 与英文源一致；站点另有生成的 data/*.js。
    charts_source = V1 / "en" / "charts"
    charts_target = V1_SITE_EN / "charts"
    for name in ("runtime.css", "runtime.js", "core.js", "backend-2d.js", "backend-3d.js"):
        assert (charts_source / name).read_bytes() == (charts_target / name).read_bytes(), (
            f"英文 {name} 过期"
        )
    _assert_tree_matches(charts_source / "charts", charts_target / "charts")
    for data_file in sorted((charts_source / "data").glob("*.json")):
        assert (charts_target / "data" / data_file.name).read_bytes() == data_file.read_bytes(), (
            f"英文图表数据过期: {data_file.name}"
        )
        assert (charts_target / "data" / f"{data_file.stem}.js").is_file(), (
            f"英文图表数据缺少浏览器 bundle: {data_file.stem}.js"
        )
    assert not (charts_target / "tests").exists(), "图表 Node 测试不应发布进站点"
    # 控制台/课程：英文工程课素材与源一致。
    _assert_tree_matches(DOCS / "diagrams-en", COURSE_SITE_EN / "diagrams")
    assert (COURSE_SITE_EN / "style.css").is_file()
    assert (COURSE_SITE_EN / "favicon.svg").is_file()
    assert (COURSE_SITE_EN / "favicon.svg").read_bytes() == (BUILD / "favicon-en.svg").read_bytes()
    assert (COURSE_SITE_EN / "lang-switch.js").read_bytes() == SWITCH_JS.read_bytes()
    # 英文课程示例文件引用真实存在。
    content_en = BUILD / "content-en"
    examples_en = sorted((BUILD / "examples-en").glob("*.py"))
    assert len(examples_en) == 10, f"英文工程课示例数量异常: {len(examples_en)}"
    chapters = sorted(content_en.glob("*.md"))
    assert len(chapters) == 10, f"英文工程课章节数量异常: {len(chapters)}"
    for chapter in chapters:
        text = chapter.read_text(encoding="utf-8")
        example = re.search(r"(?m)^example:\s*(\S+)\s*$", text)
        assert example, f"{chapter.name} 缺少 example 字段"
        assert (BUILD / example.group(1)).is_file(), (
            f"{chapter.name} 引用了不存在的示例: {example.group(1)}"
        )
        for command in re.findall(r"docs/build/(examples-en/[A-Za-z0-9_]+\.py)", text):
            assert (BUILD / command).is_file(), f"{chapter.name} 命令引用了不存在的示例: {command}"


def test_committed_bilingual_sites_match_builders(tmp_path):
    v1_build = _load_module(V1 / "build.py", "bilingual_v1_build")
    v1_out = tmp_path / "v1site"
    v1_build.build_site(out_dir=v1_out)
    _assert_tree_matches(v1_out / "en", V1_SITE_EN)
    assert (v1_out / "lang-switch.js").read_bytes() == SWITCH_JS.read_bytes()

    course_build = _load_module(BUILD / "build.py", "bilingual_course_build")
    course_out = tmp_path / "coursesite"
    course_build.build(course_out)
    _assert_tree_matches(course_out / "en", COURSE_SITE_EN)
    assert (course_out / "lang-switch.js").read_bytes() == SWITCH_JS.read_bytes()
    for name in ("style.css", "favicon.svg", "lang-switch.js", "index.html", "01.html", "10.html"):
        assert (course_out / name).is_file(), f"工程课中文站点缺少 {name}"


def _find_browser() -> str | None:
    for name in CHROME_CANDIDATES:
        found = shutil.which(name)
        if found:
            return found
    for raw in WINDOWS_BROWSERS:
        if Path(raw).is_file():
            return raw
    return None


def _run_dump_dom(browser: str, url: str, profile: Path, budget_ms: int = 20000) -> str:
    command = [
        browser,
        "--headless=new",
        "--disable-gpu",
        "--no-first-run",
        "--no-default-browser-check",
        "--disable-background-networking",
        "--disable-extensions",
        "--hide-scrollbars",
        "--window-size=1280,900",
        f"--virtual-time-budget={budget_ms}",
        f"--user-data-dir={profile}",
        "--dump-dom",
        url,
    ]
    completed = subprocess.run(
        command,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        timeout=90,
    )
    assert completed.returncode == 0, f"浏览器退出码异常: {completed.stderr[-1200:]}"
    return completed.stdout


def _browser_switch_probe(
    browser: str, tmp_path: Path, page: str, anchor: str, zh_marker: str, en_marker: str
) -> dict:
    zh_path = f"/docs/v1/site/{page}" if page.startswith("ch") else f"/docs/build/site/{page}"
    en_path = f"/docs/v1/site/en/{page}" if page.startswith("ch") else f"/docs/build/site/en/{page}"
    probe = f"""<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>probe</title></head><body>
<iframe id="frame" style="width:1280px;height:800px"></iframe>
<pre id="result"></pre>
<script>
(async function () {{
  const KEY = "llm-lab.lang";
  const ZH_PATH = {json.dumps(zh_path)};
  const EN_PATH = {json.dumps(en_path)};
  const ANCHOR = {json.dumps("#" + anchor)};
  const ZH_MARKER = {json.dumps(zh_marker)};
  const EN_MARKER = {json.dumps(en_marker)};
  const frame = document.getElementById("frame");
  const wait = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
  const result = {{ steps: [], errors: [] }};
  function snap(label) {{
    const w = frame.contentWindow;
    const d = w.document;
    const sw = d.querySelector("a[data-lang-switch]");
    result.steps.push({{
      label,
      path: w.location.pathname,
      hash: w.location.hash,
      lang: d.documentElement.lang,
      title: d.title,
      stored: localStorage.getItem(KEY),
      zhMarker: d.body ? d.body.innerText.includes(ZH_MARKER) : false,
      enMarker: d.body ? d.body.innerText.includes(EN_MARKER) : false,
      switchTarget: sw ? sw.getAttribute("data-lang-switch") : null,
      switchHref: sw ? sw.getAttribute("href") : null,
    }});
  }}
  async function waitFor(expectedPath, needHash) {{
    for (let i = 0; i < 100; i++) {{
      await wait(100);
      try {{
        const w = frame.contentWindow;
        const d = w.document;
        if (w.location.pathname === expectedPath && d.readyState === "complete" &&
            (!needHash || w.location.hash === ANCHOR)) {{
          await wait(150);
          return true;
        }}
      }} catch (e) {{ result.errors.push(String(e)); }}
    }}
    return false;
  }}
  async function load(url) {{
    const p = waitFor(new URL(url, location.href).pathname, true);
    frame.src = url;
    return await p;
  }}
  async function clickSwitch(lang) {{
    const link = frame.contentDocument.querySelector('a[data-lang-switch="' + lang + '"]');
    if (!link) {{ result.errors.push("missing switch " + lang); return false; }}
    link.click();
    return true;
  }}
  try {{
    localStorage.removeItem(KEY);
    await load(ZH_PATH + ANCHOR);
    snap("zh-initial");
    await clickSwitch("en");
    await waitFor(EN_PATH, true);
    snap("en-after-switch");
    await clickSwitch("zh");
    await waitFor(ZH_PATH, true);
    snap("zh-after-switch-back");
    // 已保存英文偏好时访问中文 URL，应自动跳到对应英文页并保留锚点。
    localStorage.setItem(KEY, "en");
    // 先离开当前中文页面，否则把 iframe.src 设为同一个 URL 不会触发导航。
    frame.src = "about:blank";
    await wait(150);
    const bootWait = waitFor(EN_PATH, true);
    frame.src = ZH_PATH + ANCHOR;
    await bootWait;
    snap("en-boot-redirect");
  }} catch (error) {{
    result.errors.push(String(error && error.stack ? error.stack : error));
  }}
  document.getElementById("result").textContent = JSON.stringify(result);
}})();
</script></body></html>"""
    probes: dict[str, bytes] = {"/__lang_probe.html": probe.encode("utf-8")}

    class Handler(SimpleHTTPRequestHandler):
        def __init__(self, *args, **kwargs):
            super().__init__(*args, directory=str(ROOT), **kwargs)

        def log_message(self, format, *args):  # noqa: A002
            return

        def do_GET(self):  # noqa: N802
            path = urlsplit(self.path).path
            if path in probes:
                body = probes[path]
                self.send_response(200)
                self.send_header("Content-Type", "text/html; charset=utf-8")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)
                return
            return super().do_GET()

    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        url = f"http://127.0.0.1:{server.server_address[1]}/__lang_probe.html"
        dom = _run_dump_dom(browser, url, tmp_path / "profile")
    finally:
        server.shutdown()
        server.server_close()
    match = re.search(r'<pre id="result">(.*?)</pre>', dom, re.S)
    assert match, f"浏览器探针未产出结果: {dom[-1500:]}"
    import html as html_module

    payload = html_module.unescape(match.group(1))
    assert payload, "探针结果为空"
    return json.loads(payload)


def test_language_switch_in_headless_browser(tmp_path):
    if sys.platform != "win32":
        pytest.skip("浏览器语言切换测试目前只在 Windows 本地运行")
    browser = _find_browser()
    if browser is None:
        pytest.skip("未找到 Chrome / Edge，跳过浏览器语言切换测试")

    # 教程：取现有章节锚点。
    ch3 = (V1_SITE / "ch3.html").read_text(encoding="utf-8")
    anchor = re.search(r'\bid="([^"]+)"', ch3)
    assert anchor, "教程 ch3 页面没有可测试的锚点"
    tut = _browser_switch_probe(
        browser,
        tmp_path / "tutorial",
        "ch3.html",
        anchor.group(1),
        "矩阵与线性变换",
        "Matrices and Linear Transformations",
    )
    assert tut["errors"] == [], tut["errors"]
    steps = {step["label"]: step for step in tut["steps"]}
    zh, en, back, boot = (
        steps["zh-initial"],
        steps["en-after-switch"],
        steps["zh-after-switch-back"],
        steps["en-boot-redirect"],
    )
    assert zh["path"] == "/docs/v1/site/ch3.html" and zh["hash"] == f"#{anchor.group(1)}"
    assert zh["lang"] == "zh-CN" and zh["zhMarker"] is True and zh["enMarker"] is False
    assert (
        zh["stored"] is None and zh["switchTarget"] == "en" and zh["switchHref"].startswith("en/")
    )
    assert en["path"] == "/docs/v1/site/en/ch3.html" and en["hash"] == f"#{anchor.group(1)}"
    assert en["lang"] == "en" and en["enMarker"] is True and en["zhMarker"] is False
    assert (
        en["stored"] == "en" and en["switchTarget"] == "zh" and en["switchHref"].startswith("../")
    )
    assert back["path"] == "/docs/v1/site/ch3.html" and back["hash"] == f"#{anchor.group(1)}"
    assert back["lang"] == "zh-CN" and back["zhMarker"] is True and back["stored"] == "zh"
    assert boot["path"] == "/docs/v1/site/en/ch3.html" and boot["hash"] == f"#{anchor.group(1)}"
    assert boot["lang"] == "en" and boot["enMarker"] is True and boot["stored"] == "en"

    # 工程课：同样验证切换、锚点、持久化与自动跳转。
    course = _browser_switch_probe(
        browser,
        tmp_path / "course",
        "01.html",
        "chapter-01",
        "需求与边界",
        "Requirements and boundaries",
    )
    assert course["errors"] == [], course["errors"]
    steps = {step["label"]: step for step in course["steps"]}
    zh, en, back, boot = (
        steps["zh-initial"],
        steps["en-after-switch"],
        steps["zh-after-switch-back"],
        steps["en-boot-redirect"],
    )
    assert zh["path"] == "/docs/build/site/01.html" and zh["hash"] == "#chapter-01"
    assert zh["lang"] == "zh-CN" and zh["zhMarker"] is True and zh["stored"] is None
    assert en["path"] == "/docs/build/site/en/01.html" and en["hash"] == "#chapter-01"
    assert en["lang"] == "en" and en["enMarker"] is True and en["stored"] == "en"
    assert back["path"] == "/docs/build/site/01.html" and back["hash"] == "#chapter-01"
    assert back["lang"] == "zh-CN" and back["stored"] == "zh"
    assert boot["path"] == "/docs/build/site/en/01.html" and boot["hash"] == "#chapter-01"
    assert boot["lang"] == "en" and boot["stored"] == "en"
