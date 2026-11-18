"""用「渲染后像素」测量内容边界，把外部图内容平移到画布中心。

为什么用像素：几何估算要猜文字宽度、text-anchor、path 曲线，误差很大
（试过两版，都算错了中心）。直接渲染再量非背景像素，得到的就是读者看到的边界。

流程：
1. Chrome 按 viewBox 比例截图；
2. 找非背景色的像素包围盒；
3. 换算成 viewBox 单位，算 dx；
4. 用一层 <g transform="translate(dx,0)"> 平移内容（背景矩形不动）。
"""

from __future__ import annotations

import pathlib
import re
import subprocess
import sys
import tempfile
import xml.etree.ElementTree as ET

from PIL import Image

ROOT = pathlib.Path(__file__).resolve().parents[2]
DIAGRAMS = ROOT / "docs" / "diagrams"
CHROME = r"C:\Program Files\Google\Chrome\Application\chrome.exe"
SVG = "{http://www.w3.org/2000/svg}"
THRESHOLD_PX = 3.0  # 偏移超过 3px 就动（要求绝对齐）
PAD = 8.0
MARK = 'data-center-fix="1"'
W = 1200  # 截图宽度


def bg_color(text: str) -> tuple[int, int, int]:
    for m in re.finditer(r'<rect[^>]*fill="(#[0-9A-Fa-f]{6})"[^>]*>', text):
        tag = m.group(0)
        wm = re.search(r'(?<![-\w])width="([\d.]+)"', tag)
        hm = re.search(r'(?<![-\w])height="([\d.]+)"', tag)
        if wm and hm and float(wm.group(1)) >= 500 and float(hm.group(1)) >= 200:
            h = m.group(1).lstrip("#")
            return int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16)
    return (250, 248, 245)


def measure(path: pathlib.Path) -> tuple[float, float, float, float] | None:
    text = path.read_text(encoding="utf-8")
    root = ET.fromstring(text)
    vb = root.get("viewBox")
    if not vb:
        return None
    vx, vy, vw, vh = [float(v) for v in re.split(r"[ ,]+", vb.strip()) if v]
    height = max(1, round(W * vh / vw))
    bg = bg_color(text)
    with tempfile.TemporaryDirectory() as td:
        out = pathlib.Path(td) / "s.png"
        cmd = [
            CHROME,
            "--headless",
            "--disable-gpu",
            "--hide-scrollbars",
            "--virtual-time-budget=3000",
            f"--screenshot={out}",
            f"--window-size={W},{height}",
            f"--default-background-color={bg[0]:02X}{bg[1]:02X}{bg[2]:02X}FF",
            path.as_uri(),
        ]
        subprocess.run(cmd, capture_output=True, timeout=90)
        if not out.exists():
            return None
        im = Image.open(out).convert("RGB")
    px = im.load()
    w, h = im.size
    # 逐列统计非背景像素占比：只有超过 0.5% 才算「这一列有内容」，
    # 否则截图边缘的抗锯齿噪点会把边界拉到 0。
    step = max(1, h // 400)
    ys = list(range(0, h, step))
    lo, hi = w, -1
    for x in range(w):
        hits = 0
        for y in ys:
            r, g, b = px[x, y]
            if abs(r - bg[0]) + abs(g - bg[1]) + abs(b - bg[2]) > 18:
                hits += 1
        if hits > len(ys) * 0.005:
            if x < lo:
                lo = x
            hi = x
    if hi < 0:
        return None
    # 像素 → viewBox 单位
    scale = vw / w
    return vx + lo * scale, vx + hi * scale, vw, vh


def is_bg(open_tag: str, vw: float, vh: float) -> bool:
    wm = re.search(r'(?<![-\w])width="([\d.]+)"', open_tag)
    hm = re.search(r'(?<![-\w])height="([\d.]+)"', open_tag)
    if not (wm and hm):
        return False
    return float(wm.group(1)) >= vw * 0.9 and float(hm.group(1)) >= vh * 0.9


def main() -> int:
    only = sys.argv[1:] or None
    done = 0
    for path in sorted(DIAGRAMS.glob("*.svg")):
        if only and path.stem not in only:
            continue
        text = path.read_text(encoding="utf-8")
        if MARK in text:
            continue
        try:
            m = measure(path)
        except Exception as exc:  # noqa: BLE001
            print(f"  ! {path.name}: {exc}")
            continue
        if not m:
            continue
        lo, hi, vw, vh = m
        vx = float(re.search(r'viewBox="(-?[\d.]+)', text).group(1))
        center = vx + vw / 2
        dx = center - (lo + hi) / 2
        if abs(dx) < THRESHOLD_PX:
            continue
        pad = PAD
        while pad > 0 and (lo + dx < vx + pad or hi + dx > vx + vw - pad):
            pad -= 2
        if pad <= 0:
            print(
                f"  - {path.name}: dx={dx:+.1f} 会出界（{lo:.1f}..{hi:.1f} / vb {vx:.1f}..{vx + vw:.1f}）"
            )
            continue

        open_m = re.search(r"<svg\b[^>]*>", text)
        if not open_m:
            continue
        body = text[open_m.end() :]
        end = body.rfind("</svg>")
        inner = body[:end]
        insert_at = 0
        for rm in re.finditer(r"<rect\b[^>]*>", inner):
            if is_bg(rm.group(0), vw, vh):
                insert_at = rm.end()
                break
        new_inner = (
            inner[:insert_at]
            + f'\n  <g transform="translate({dx:.0f},0)" {MARK}>'
            + inner[insert_at:]
            + "\n  </g>\n"
        )
        new_tag = open_m.group(0).replace("<svg", f"<svg {MARK}", 1)
        new_text = new_tag + new_inner + "</svg>" + body[end + len("</svg>") :]
        try:
            ET.fromstring(new_text)
        except Exception:
            print(f"  - {path.name}: XML 校验失败")
            continue
        path.write_text(new_text, encoding="utf-8")
        done += 1
        print(f"  ✓ {path.name:34} 内容 {lo:5.0f}..{hi:5.0f}  dx={dx:+.0f}")

    print(f"\n居中 {done} 张")
    return 0


if __name__ == "__main__":
    sys.exit(main())
