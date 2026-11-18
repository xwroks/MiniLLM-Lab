"""批量渲染所有图，生成联系表（contact sheet）供目视核查。

用法：
    python scripts/audit/render_sheet.py            # 渲染并拼成联系表
    python scripts/audit/render_sheet.py --only 名称 # 只渲染指定图
"""

from __future__ import annotations

import argparse
import pathlib
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
OUT = ROOT / ".tmp-sheets"
CHROME = r"C:\Program Files\Google\Chrome\Application\chrome.exe"


def viewbox_ratio(svg: pathlib.Path) -> float:
    """读 viewBox 的 高/宽 比，截图窗口要按这个比例开，否则会看到假空白。"""
    import re

    text = svg.read_text(encoding="utf-8")
    m = re.search(r'viewBox="\s*([\d.]+)[ ,]+([\d.]+)[ ,]+([\d.]+)[ ,]+([\d.]+)', text)
    if not m:
        return 0.6
    _, _, w, h = (float(v) for v in m.groups())
    return h / w if w else 0.6


def render(svg: pathlib.Path) -> pathlib.Path | None:
    OUT.mkdir(exist_ok=True)
    png = OUT / f"{svg.stem}.png"
    width = 1000
    height = max(120, round(width * viewbox_ratio(svg)))
    subprocess.run(
        [
            CHROME,
            "--headless",
            "--disable-gpu",
            "--virtual-time-budget=6000",
            f"--screenshot={png}",
            f"--window-size={width},{height}",
            "--default-background-color=FFFFFFFF",
            f"file:///{svg.as_posix()}",
        ],
        capture_output=True,
        timeout=60,
    )
    return png if png.exists() else None


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--only", default="")
    args = parser.parse_args()

    files = sorted((ROOT / "docs" / "diagrams").glob("*.svg"))
    files += sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg"))
    if args.only:
        files = [f for f in files if args.only in f.stem]

    ok = 0
    for svg in files:
        if render(svg):
            ok += 1
        else:
            print(f"渲染失败：{svg.name}", file=sys.stderr)
    print(f"渲染 {ok}/{len(files)} 张 → {OUT}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
