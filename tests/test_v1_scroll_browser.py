"""V1 浏览器级滚动契约：刷新恢复位置、锚点章节标题对齐顶部。"""

from __future__ import annotations

import re
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
SITE = ROOT / "docs" / "v1" / "site"
CHROME_CANDIDATES = ("google-chrome", "chromium", "chromium-browser", "chrome", "msedge")
WINDOWS_PATHS = (
    r"C:\Program Files\Google\Chrome\Application\chrome.exe",
    r"C:\Program Files (x86)\Google\Chrome\Application\chrome.exe",
    r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe",
    r"C:\Program Files\Microsoft\Edge\Application\msedge.exe",
)


def _find_browser() -> str | None:
    for name in CHROME_CANDIDATES:
        found = shutil.which(name)
        if found:
            return found
    for raw in WINDOWS_PATHS:
        path = Path(raw)
        if path.is_file():
            return str(path)
    return None


def _dump(browser: str, url: str, tmp_path: Path) -> str:
    command = [
        browser,
        "--headless=new",
        "--disable-gpu",
        "--hide-scrollbars",
        "--window-size=1280,900",
        "--virtual-time-budget=9000",
        f"--user-data-dir={tmp_path / 'profile'}",
        "--dump-dom",
        url,
    ]
    completed = subprocess.run(
        command,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        timeout=60,
    )
    assert completed.returncode == 0, completed.stderr[-1000:]
    return completed.stdout


def test_v1_refresh_restores_scroll_position(tmp_path: Path):
    if sys.platform != "win32":
        pytest.skip("浏览器滚动测试目前只在 Windows 本地运行")
    browser = _find_browser()
    if browser is None:
        pytest.skip("未找到 Chrome / Edge")
    source = SITE / "ch10b.html"
    assert source.is_file(), "请先构建 docs/v1/site"
    base = f'<base href="{SITE.as_uri()}/">'
    probe = """<script>
(function () {
  var marker = 'minillm-v1-scroll-test';
  if (!sessionStorage.getItem(marker)) {
    sessionStorage.setItem(marker, '1');
    var root = document.documentElement;
    var previous = root.style.scrollBehavior;
    root.style.scrollBehavior = 'auto';
    window.scrollTo(0, 600);
    root.style.scrollBehavior = previous;
    setTimeout(function () { location.reload(); }, 200);
  } else {
    setTimeout(function () { document.title = 'Y=' + window.scrollY; }, 1200);
  }
})();
</script>"""
    page = tmp_path / "v1-scroll-probe.html"
    html = source.read_text(encoding="utf-8")
    html = html.replace("<head>", f"<head>\n{base}", 1).replace("</body>", probe + "\n</body>", 1)
    page.write_text(html, encoding="utf-8")
    out = _dump(browser, page.as_uri(), tmp_path)
    match = re.search(r"<title>Y=(\d+)</title>", out)
    assert match, f"刷新后没有读到滚动位置；stderr={match}"
    assert int(match.group(1)) == 600, f"V1 刷新后滚动位置为 {match.group(1)}，期望 600"


def test_v1_hash_puts_chapter_at_top(tmp_path: Path):
    if sys.platform != "win32":
        pytest.skip("浏览器滚动测试目前只在 Windows 本地运行")
    browser = _find_browser()
    if browser is None:
        pytest.skip("未找到 Chrome / Edge")
    source = SITE / "ch10b.html"
    assert source.is_file(), "请先构建 docs/v1/site"
    base = f'<base href="{SITE.as_uri()}/">'
    probe = """<script>
window.addEventListener('load', function () {
  setTimeout(function () {
    var section = document.getElementById('ch10b');
    var top = section ? section.getBoundingClientRect().top : -1;
    document.title = 'TOP=' + Math.round(top);
  }, 1200);
});
</script>"""
    page = tmp_path / "v1-hash-probe.html"
    html = source.read_text(encoding="utf-8")
    html = html.replace("<head>", f"<head>\n{base}", 1).replace("</body>", probe + "\n</body>", 1)
    page.write_text(html, encoding="utf-8")
    out = _dump(browser, page.as_uri() + "#ch10b", tmp_path)
    match = re.search(r"<title>TOP=(-?\d+)</title>", out)
    assert match, "没有读到章节锚点的屏幕位置"
    top = int(match.group(1))
    # 教程浏览器基线也是 24px（tut-back 与内容区的固定偏移）；V1 必须保持同一模板。
    assert abs(top) <= 32, f"V1 章节标题没有对齐顶部，section top={top}"


def test_v1_sidebar_click_brings_chapter_to_top(tmp_path: Path):
    if sys.platform != "win32":
        pytest.skip("浏览器滚动测试目前只在 Windows 本地运行")
    browser = _find_browser()
    if browser is None:
        pytest.skip("未找到 Chrome / Edge")
    source = SITE / "ch10b.html"
    base = f'<base href="{SITE.as_uri()}/">'
    probe = """<script>
window.addEventListener('load', function () {
  setTimeout(function () {
    window.scrollTo(0, 600);
    var link = document.querySelector('a[data-chapter="ch10b"]');
    if (link) link.click();
    setTimeout(function () {
      var section = document.getElementById('ch10b');
      var top = section ? section.getBoundingClientRect().top : -1;
      document.title = 'CLICK_TOP=' + Math.round(top);
    }, 300);
  }, 200);
});
</script>"""
    page = tmp_path / "v1-click-probe.html"
    html = source.read_text(encoding="utf-8")
    html = html.replace('href="ch10b.html#ch10b"', f'href="{page.as_uri()}#ch10b"')
    html = html.replace("<head>", "<head>" + chr(10) + base, 1)
    html = html.replace("</body>", probe + chr(10) + "</body>", 1)
    page.write_text(html, encoding="utf-8")
    out = _dump(browser, page.as_uri(), tmp_path)
    match = re.search(r"<title>CLICK_TOP=(-?[0-9]+)</title>", out)
    assert match, "点击侧栏后没有读回章节位置"
    top = int(match.group(1))
    assert abs(top) <= 32, f"点击侧栏后章节标题未回到顶部，section top={top}"
