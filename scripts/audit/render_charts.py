"""用无头 Chrome 把教程图表渲染成 PNG，供目视核查。

为什么需要它：图表门禁（F16–F21）只能检查「声明得对不对」，
看不出「画出来好不好看」——坐标轴压住曲线、标签糊成一团、画布全白，
这些只有真渲染一遍才看得见。

用法::

    uv run python scripts/audit/render_charts.py              # 全部图表
    uv run python scripts/audit/render_charts.py loss-curves  # 指定图表

Chrome 缺失时跳过并返回 0（不阻断构建），与 measure_text_overflow.py 的做法一致。
"""

from __future__ import annotations

import argparse
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SITE = ROOT / "docs" / "v1" / "site"
CONTENT = ROOT / "docs" / "v1" / "content"
OUT_DIR = ROOT / "build" / "chart-screenshots"

CHROME_CANDIDATES = [
    Path(r"C:\Program Files\Google\Chrome\Application\chrome.exe"),
    Path(r"C:\Program Files (x86)\Google\Chrome\Application\chrome.exe"),
    Path("/usr/bin/google-chrome"),
    Path("/usr/bin/chromium"),
    Path("/usr/bin/chromium-browser"),
]


def find_chrome() -> Path | None:
    """找一个可用的 Chrome；找不到返回 None。"""
    for candidate in CHROME_CANDIDATES:
        if candidate.is_file():
            return candidate
    found = shutil.which("google-chrome") or shutil.which("chromium")
    return Path(found) if found else None


def chart_pages() -> dict[str, str]:
    """找出每个图表出现在哪个章节页。"""
    pages: dict[str, str] = {}
    for path in sorted(CONTENT.glob("*.md")):
        text = path.read_text(encoding="utf-8")
        for chart_id in set(re.findall(r'data-chart="([^"]+)"', text)):
            pages.setdefault(chart_id, path.stem)
    return pages


PREVIEW_TEMPLATE = """<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{title}</title>
<link rel="stylesheet" href="charts/runtime.css">
<style>
  body {{ margin: 0; padding: 16px; background: #FAF8F5; }}
  .chart-stage {{ height: 460px; }}
</style>
</head>
<body>
<figure class="chart-figure" data-chart="{chart_id}" data-fallback="diagrams/{chart_id}.svg">
  <div class="chart-stage" role="img" aria-label="{title}"></div>
</figure>
<script src="vendor/three.min.js"></script>
<script src="charts/runtime.js"></script>
</body>
</html>
"""


def write_preview(chart_id: str, title: str) -> Path:
    """为每张图写一个独立的预览页。

    直接截整章页面只会截到页首，图在下面几千像素处；单独预览页截出来的才是图本身。
    预览页必须放在站点根目录：运行时要按 currentScript 推出 charts/ 与站点根的基址。
    """
    path = SITE / f"_chart_preview_{chart_id}.html"
    path.write_text(
        PREVIEW_TEMPLATE.format(chart_id=chart_id, title=title),
        encoding="utf-8",
    )
    return path


def render(chrome: Path, page: Path, target: Path) -> bool:
    """渲染一个页面并截图，返回是否成功。"""
    url = page.resolve().as_uri()
    target.parent.mkdir(parents=True, exist_ok=True)
    command = [
        str(chrome),
        "--headless=new",
        "--disable-gpu",
        "--hide-scrollbars",
        # 强制「减少动态效果」：截图要的是动画播完的终态，而不是中途某一帧。
        # 顺带也验证了 reduced-motion 这条降级路径确实能直接渲染终态。
        "--force-prefers-reduced-motion",
        "--window-size=1100,900",
        "--virtual-time-budget=8000",
        f"--screenshot={target}",
        url,
    ]
    result = subprocess.run(
        command,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        timeout=120,
    )
    return result.returncode == 0 and target.is_file() and target.stat().st_size > 1024


def main() -> int:
    parser = argparse.ArgumentParser(description="渲染教程图表供目视核查")
    parser.add_argument("charts", nargs="*", help="只渲染指定图表（默认全部）")
    args = parser.parse_args()

    if not SITE.is_dir():
        print("站点不存在，先跑 uv run python docs/v1/build.py")
        return 1

    chrome = find_chrome()
    if chrome is None:
        print("跳过：找不到 Chrome")
        return 0

    pages = chart_pages()
    targets = [name for name in pages if not args.charts or name in args.charts]
    if not targets:
        print("没有匹配的图表")
        return 0

    failures = []
    for chart_id in sorted(targets):
        target = OUT_DIR / f"{chart_id}.png"
        preview = write_preview(chart_id, chart_id)
        try:
            ok = render(chrome, preview, target)
        finally:
            preview.unlink(missing_ok=True)
        status = "ok" if ok else "失败"
        print(f"{chart_id}: {status} -> {target.relative_to(ROOT).as_posix()}")
        if not ok:
            failures.append(chart_id)

    if failures:
        print(f"\nFAILED: {len(failures)} 张图渲染失败：{', '.join(failures)}")
        return 1
    print(f"\nOK: {len(targets)} 张图已渲染到 {OUT_DIR}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
