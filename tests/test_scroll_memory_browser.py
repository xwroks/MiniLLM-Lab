"""浏览器级回归：滚动到 600 → 刷新 → 仍在 600。没有浏览器时跳过。"""

from __future__ import annotations

import re
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
SITE = ROOT / "docs" / "v1" / "site"

CHROME_CANDIDATES = (
    "google-chrome",
    "chromium",
    "chromium-browser",
    "chrome",
    "msedge",
)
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


def test_refresh_restores_scroll_position(tmp_path: Path):
    if sys.platform != "win32":
        pytest.skip("浏览器滚动测试目前只在 Windows 本地运行")
    browser = _find_browser()
    if browser is None:
        pytest.skip("未找到 Chrome / Edge，跳过浏览器级滚动测试")

    source = SITE / "ch40.html"
    assert source.is_file(), "请先构建 docs/v1/site"
    base = f'<base href="{SITE.as_uri()}/">'
    probe = """<script>
(function () {
  var marker = 'llm-lab-scroll-browser-test';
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
    page = tmp_path / "scroll-probe.html"
    html = source.read_text(encoding="utf-8")
    html = html.replace("<head>", f"<head>\n{base}", 1).replace("</body>", probe + "\n</body>", 1)
    page.write_text(html, encoding="utf-8")

    command = [
        browser,
        "--headless=new",
        "--disable-gpu",
        "--hide-scrollbars",
        "--window-size=1280,900",
        "--virtual-time-budget=8000",
        f"--user-data-dir={tmp_path / 'profile'}",
        "--dump-dom",
        page.as_uri(),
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
    match = re.search(r"<title>Y=(\d+)</title>", completed.stdout)
    assert match, f"刷新后没有读到滚动位置；stderr={completed.stderr[-500:]}"
    assert int(match.group(1)) == 600, f"刷新后滚动位置为 {match.group(1)}，期望 600"


if __name__ == "__main__":
    sys.exit(pytest.main([__file__, "-q"]))
