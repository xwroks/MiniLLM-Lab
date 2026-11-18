"""把内联图表的 viewBox 收紧到内容实际边界，让图在页面里真正居中。

问题：这些图的 viewBox 宽度（650 / 750 / 450）普遍比内容实际占用的宽度大，
而且内容是从 x=0/x=30 开始写的。SVG 画布本身居中了，但画布里的内容偏左，
整张图看起来就是"歪的"。实测偏移 2%~18%。

做法：按内容真实边界（含文字宽度、text-anchor）重设 viewBox，
并把 max-width 按新宽度重算（保持统一 1.35 倍）。
"""

from __future__ import annotations

import pathlib
import re
import sys
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v1" / "content"
SVG = "{http://www.w3.org/2000/svg}"
SCALE = 1.35
PAD = 16
MIN_VB = 200


def text_extent(content: str, size: float) -> float:
    return sum(size * (1.0 if ord(c) > 0x2E80 else 0.55) for c in content)


def class_sizes(root: ET.Element) -> dict[str, float]:
    sizes: dict[str, float] = {}
    for st in root.iter(f"{SVG}style"):
        for m in re.finditer(r"\.([\w-]+)\s*\{([^}]*)\}", st.text or ""):
            f = re.search(r"font-size\s*:\s*([0-9.]+)", m.group(2))
            if f:
                sizes[m.group(1)] = float(f.group(1))
    return sizes


def content_bounds(root: ET.Element, vw: float, vh: float) -> tuple[float, float] | None:
    sizes = class_sizes(root)
    xs: list[float] = []
    for el in root.iter():
        tag = el.tag.replace(SVG, "")
        try:
            if tag == "rect":
                w = float(el.get("width", 0))
                h = float(el.get("height", 0))
                if w >= vw * 0.95 and h >= vh * 0.95:
                    continue  # 整幅背景
                x = float(el.get("x", 0))
                xs += [x, x + w]
            elif tag == "text":
                content = (el.text or "").strip()
                if not content:
                    continue
                x = float(el.get("x", 0))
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
                width = text_extent(content, size)
                anchor = el.get("text-anchor", "start")
                if anchor == "middle":
                    xs += [x - width / 2, x + width / 2]
                elif anchor == "end":
                    xs += [x - width, x]
                else:
                    xs += [x, x + width]
            elif tag == "line":
                xs += [float(el.get("x1", 0)), float(el.get("x2", 0))]
            elif tag in ("circle", "ellipse"):
                cx = float(el.get("cx", 0))
                r = float(el.get("r", 0))
                xs += [cx - r, cx + r]
            elif tag in ("path", "polyline", "polygon"):
                d = el.get("d", "") or el.get("points", "") or ""
                nums = [float(n) for n in re.findall(r"-?[0-9]+(?:\.[0-9]+)?", d)]
                if "rotate" in (el.get("transform") or ""):
                    continue
                xs += nums[0::2]
        except ValueError:
            continue
    if not xs:
        return None
    return min(xs), max(xs)


def fix_svg(svg: str) -> str:
    m = re.match(r"<svg\b[^>]*>", svg)
    if not m:
        return svg
    open_tag = m.group(0)
    body = svg[m.end() :]

    vb = re.search(r'viewBox="([^"]+)"', open_tag)
    if not vb:
        return svg
    parts = [float(v) for v in re.split(r"[ ,]+", vb.group(1).strip()) if v]
    if len(parts) != 4 or parts[2] < MIN_VB:
        return svg
    vx, vy, vw, vh = parts

    try:
        root = ET.fromstring(svg)
    except Exception:
        return svg
    b = content_bounds(root, vw, vh)
    if not b:
        return svg
    lo, hi = b

    new_x = float(int(lo) - PAD)
    new_w = float(int(hi) + PAD) - new_x
    if new_w < 120:
        return svg

    # 更新 viewBox
    new_tag = open_tag.replace(
        vb.group(0), f'viewBox="{new_x:.0f} {vy:.0f} {new_w:.0f} {vh:.0f}"', 1
    )
    # 更新 max-width
    target = round(new_w * SCALE)
    new_tag = re.sub(r"max-width:\s*[\d.]+px", f"max-width:{target}px", new_tag)

    # 背景矩形若是「按旧 viewBox 宽铺满」的那种，同步到新宽度。
    # 必须排除 stroke-width —— 之前用 [^>]*width=" 会误伤 stroke-width="1.5"。
    def fix_bg(mm: re.Match[str]) -> str:
        tag = mm.group(0)
        wm = re.search(r'(?<![-\w])width="([\d.]+)"', tag)
        hm = re.search(r'(?<![-\w])height="([\d.]+)"', tag)
        if not (wm and hm):
            return tag
        if float(wm.group(1)) < vw * 0.9 or float(hm.group(1)) < vh * 0.9:
            return tag  # 不是整幅背景
        return re.sub(r'(?<![-\w])width="[\d.]+"', f'width="{new_w:.0f}"', tag, count=1)

    body = re.sub(r"<rect\b[^>]*>", fix_bg, body)
    return new_tag + body


def main() -> int:
    changed = 0
    for page in sorted(CONTENT.glob("*.md")):
        text = page.read_text(encoding="utf-8")
        original = text
        text = re.sub(r"<svg\b[^>]*>.*?</svg>", lambda m: fix_svg(m.group(0)), text, flags=re.S)
        if text != original:
            page.write_text(text, encoding="utf-8")
            changed += 1
            print(f"  ✓ {page.name}")
    print(f"\n收紧 {changed} 个章节的内联图 viewBox")
    return 0


if __name__ == "__main__":
    sys.exit(main())
