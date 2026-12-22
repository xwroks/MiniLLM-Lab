"""V1 练习与工具页：侧栏当前项高亮，并自动滚到可见位置。"""

from __future__ import annotations

import re
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
SITE = ROOT / "docs" / "v1" / "site"
TOOLS = (
    "search.html",
    "exercises.html",
    "reference.html",
    "glossary.html",
    "matrix.html",
    "checkpoints.html",
    "advanced.html",
)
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


def test_each_tool_page_marks_its_sidebar_entry_active():
    for tool in TOOLS:
        page = SITE / tool
        assert page.is_file(), f"缺少工具页: {tool}"
        text = page.read_text(encoding="utf-8")
        active = re.search(rf'<a class="active"[^>]*href="{re.escape(tool)}"', text)
        assert active, f"{tool} 侧栏没有 active 状态"
        assert f'data-page="{tool}"' in text, f"{tool} 侧栏缺少 data-page"
        assert text.count("data-page=") == 7, f"{tool} 工具链接数量不是 7"


def test_tool_page_sidebar_scrolls_active_entry_into_view(tmp_path: Path):
    if sys.platform != "win32":
        pytest.skip("浏览器滚动测试目前只在 Windows 本地运行")
    browser = _find_browser()
    if browser is None:
        pytest.skip("未找到 Chrome / Edge")
    source = SITE / "reference.html"
    base = f'<base href="{SITE.as_uri()}/">'
    probe = """<script>
window.addEventListener('load', function () {
  setTimeout(function () {
    var active = document.querySelector('.tut-nav a.active');
    var box = document.querySelector('.tut-sidebar');
    var brand = box && box.querySelector('.tut-brand');
    var boxRect = box ? box.getBoundingClientRect() : null;
    var activeRect = active ? active.getBoundingClientRect() : null;
    var brandRect = brand ? brand.getBoundingClientRect() : null;
    var visible = boxRect && activeRect && brandRect
      && activeRect.top >= brandRect.bottom - 1 && activeRect.bottom <= boxRect.bottom + 1;
    document.title = 'TOOL=' + (active ? active.getAttribute('data-page') : 'NONE')
      + ' SCROLL=' + (box ? Math.round(box.scrollTop) : -1)
      + ' VISIBLE=' + (visible ? '1' : '0');
  }, 1200);
});
</script>"""
    page = tmp_path / "v1-tools-probe.html"
    html = source.read_text(encoding="utf-8")
    html = html.replace("<head>", "<head>" + chr(10) + base, 1)
    html = html.replace("</body>", probe + chr(10) + "</body>", 1)
    page.write_text(html, encoding="utf-8")
    command = [
        browser,
        "--headless=new",
        "--disable-gpu",
        "--hide-scrollbars",
        "--window-size=1280,900",
        "--virtual-time-budget=5000",
        f"--user-data-dir={tmp_path / 'profile'}",
        "--dump-dom",
        page.as_uri(),
    ]
    completed = subprocess.run(
        command, capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=60
    )
    assert completed.returncode == 0, completed.stderr[-1000:]
    match = re.search(
        r"<title>TOOL=([^ ]+) SCROLL=(-?[0-9]+) VISIBLE=([01])</title>", completed.stdout
    )
    assert match, "没有读到工具页侧栏状态"
    tool, scroll, visible = match.group(1), int(match.group(2)), match.group(3) == "1"
    assert tool == "reference.html", f"工具页 active 项错误: {tool}"
    assert scroll > 0, f"侧栏没有滚动到工具区，scrollTop={scroll}"
    assert visible, "工具项滚到列表边界后仍不可见"
