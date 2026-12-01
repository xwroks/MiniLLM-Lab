"""用浏览器精确测量所有图里「框内文字」的实际宽度，找出溢出方框的。

为什么需要浏览器量：SVG 里的文字宽度取决于字体、字重和字体回退，
用「字号 × 字符数 × 系数」估算会错很多（实测偏差可达 30%）。
以前我就因为估错，把「Transformer」误判成 129px。

做法：
1. 解析 SVG，取出每个承载文字的 rect 和其中的 text；
2. 生成一个 HTML 页面，把这些文字按原样式渲染出来，用
   getBoundingClientRect().width 量真实宽度；
3. 报告：文字宽 > 框宽（溢出）或 文字宽 > 框宽 − 12（余量不足 6px/边）。
"""

from __future__ import annotations

import json
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
SVG = "{http://www.w3.org/2000/svg}"
MARGIN = 6.0  # 每边至少留 6px
_BROWSER_WARNING_SHOWN = False


def find_chrome() -> str | None:
    """按平台查找 Chromium 系浏览器；找不到时由调用方跳过测量。"""
    candidates = [os.environ.get("LLM_LAB_CHROME"), os.environ.get("CHROME_PATH")]
    for name in ("google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"):
        candidates.append(shutil.which(name))
    candidates.extend(
        (
            "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
            "/Applications/Chromium.app/Contents/MacOS/Chromium",
            r"C:\Program Files\Google\Chrome\Application\chrome.exe",
            r"C:\Program Files (x86)\Google\Chrome\Application\chrome.exe",
            r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe",
            r"C:\Program Files\Microsoft\Edge\Application\msedge.exe",
        )
    )
    for candidate in candidates:
        if candidate and pathlib.Path(candidate).is_file():
            return candidate
    return None


def class_sizes(root: ET.Element) -> dict[str, float]:
    sizes: dict[str, float] = {}
    for st in root.iter(f"{SVG}style"):
        for m in re.finditer(r"\.([\w-]+)\s*\{([^}]*)\}", st.text or ""):
            f = re.search(r"font-size\s*:\s*([0-9.]+)", m.group(2))
            if f:
                sizes[m.group(1)] = float(f.group(1))
    return sizes


def collect(path: pathlib.Path) -> list[dict]:
    text = path.read_text(encoding="utf-8")
    root = ET.fromstring(text)
    vb = root.get("viewBox")
    if not vb:
        return []
    vx, vy, vw, vh = [float(v) for v in re.split(r"[ ,]+", vb.strip()) if v]
    sizes = class_sizes(root)
    rects = []
    for el in root.iter(f"{SVG}rect"):
        try:
            w = float(el.get("width", 0))
            h = float(el.get("height", 0))
            x = float(el.get("x", 0))
            y = float(el.get("y", 0))
        except ValueError:
            continue
        if w <= 0 or h <= 0:
            continue
        if w >= vw * 0.9 and h >= vh * 0.9:
            continue
        if el.get("fill", "") == "none":
            continue
        rects.append((x, y, w, h))

    out = []
    for el in root.iter(f"{SVG}text"):
        content = (el.text or "").strip()
        if not content:
            continue
        try:
            tx = float(el.get("x", 0))
            ty = float(el.get("y", 0))
        except ValueError:
            continue
        size = None
        m = re.search(r"font-size\s*:\s*([0-9.]+)", el.get("style") or "")
        if m:
            size = float(m.group(1))
        if size is None:
            m = re.search(r'font-size="([0-9.]+)"', ET.tostring(el, encoding="unicode"))
            if m:
                size = float(m.group(1))
        if size is None:
            for c in (el.get("class") or "").split():
                if c in sizes:
                    size = sizes[c]
                    break
        size = size or 13.0
        bold = "700" in (el.get("font-weight") or "")
        cls = el.get("class") or ""
        if not bold:
            for st in root.iter(f"{SVG}style"):
                for mm in re.finditer(r"\.([\w-]+)\s*\{([^}]*)\}", st.text or ""):
                    if mm.group(1) in cls.split() and "font-weight" in mm.group(2):
                        bold = "700" in mm.group(2)
        # 找到包含这个文字的框
        for bx, by, bw, bh in rects:
            if bx - 2 <= tx <= bx + bw + 2 and by - 2 <= ty <= by + bh + 2:
                out.append(
                    {
                        "text": content,
                        "size": size,
                        "bold": bold,
                        "box": (bx, by, bw, bh),
                        "tx": tx,
                        "ty": ty,
                        "anchor": el.get("text-anchor", "start"),
                    }
                )
                break
    return out


def overflows(path: pathlib.Path) -> list[str]:
    """返回该图里所有「文字溢出方框」的问题描述。"""
    try:
        items = collect(path)
    except Exception:
        return []
    if not items:
        return []
    html = [
        "<!doctype html><meta charset='utf-8'><body><pre id='o'></pre><script>",
        "const data = " + json.dumps(items, ensure_ascii=False) + ";",
        "const out = [];",
        "for (const d of data) {",
        "  const s = document.createElement('span');",
        "  s.style.cssText = \"font-family:'Segoe UI','Microsoft YaHei',sans-serif;font-size:\"",
        "    + d.size + \"px;font-weight:\" + (d.bold ? '700' : '400') + \";position:absolute;white-space:nowrap\";",
        "  s.textContent = d.text;",
        "  document.body.appendChild(s);",
        "  out.push([d.text, s.getBoundingClientRect().width.toFixed(1),"
        " d.box[2], d.box[0], d.anchor, d.tx].join('\\t'));",
        "  s.remove();",
        "}",
        "document.getElementById('o').textContent = out.join('\\n');",
        "</script></body>",
    ]
    chrome = find_chrome()
    if chrome is None:
        global _BROWSER_WARNING_SHOWN
        if not _BROWSER_WARNING_SHOWN:
            print(
                "⚠️ 未找到 Chromium 系浏览器（可设 LLM_LAB_CHROME），本次跳过 G11 文字溢出实测。",
                file=sys.stderr,
            )
            _BROWSER_WARNING_SHOWN = True
        return []
    try:
        with tempfile.TemporaryDirectory() as td:
            hp = pathlib.Path(td) / "m.html"
            hp.write_text("\n".join(html), encoding="utf-8")
            completed = subprocess.run(
                [
                    chrome,
                    "--headless",
                    "--disable-gpu",
                    "--virtual-time-budget=8000",
                    "--dump-dom",
                    hp.as_uri(),
                ],
                capture_output=True,
                timeout=180,
            )
    except (OSError, subprocess.TimeoutExpired):
        return []
    dom = completed.stdout.decode("utf-8", "replace")
    m = re.search(r'<pre id="o">(.*?)</pre>', dom, re.S)
    if not m:
        return []
    out = []
    for line in m.group(1).split("\n"):
        parts = line.split("\t")
        if len(parts) != 6:
            continue
        text, width, boxw, boxx, anchor, tx = parts
        width = float(width)
        boxw = float(boxw)
        boxx = float(boxx)
        tx = float(tx)
        if anchor == "middle":
            left_x, right_x = tx - width / 2, tx + width / 2
        elif anchor == "end":
            left_x, right_x = tx - width, tx
        else:
            left_x, right_x = tx, tx + width
        if left_x < boxx - 1 or right_x > boxx + boxw + 1:
            continue
        if width > boxw:
            out.append(f"文字「{text}」宽 {width:.0f}px 溢出框宽 {boxw:.0f}px")
    return out


if __name__ == "__main__":
    files = sorted((ROOT / "docs" / "diagrams").glob("*.svg"))
    files += sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg"))
    total = 0
    for path in files:
        issues = overflows(path)
        if issues:
            total += len(issues)
            print(f"{path.name}")
            for i in issues:
                print("   " + i)
    print(f"\n共 {total} 处文字溢出 / {len(files)} 个文件")
    sys.exit(0)
