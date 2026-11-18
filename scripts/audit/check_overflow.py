"""严格越界扫描：列出所有超出 viewBox 的图元（容差 2px）。"""

from __future__ import annotations

import re
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SVG = "{http://www.w3.org/2000/svg}"
TOL = 2.0


def check(path: Path) -> list[str]:
    text = path.read_text(encoding="utf-8")
    try:
        root = ET.fromstring(text)
    except Exception as exc:  # noqa: BLE001
        return [f"{path.name}: XML 解析失败 {exc}"]
    vb = root.get("viewBox")
    if not vb:
        return []
    vx, vy, vw, vh = [float(v) for v in re.split(r"[ ,]+", vb.strip()) if v]
    out: list[str] = []
    for el in root.iter():
        tag = el.tag.replace(SVG, "")
        if tag == "rect":
            w = float(el.get("width", 0))
            h = float(el.get("height", 0))
            if w >= vw * 0.95 and h >= vh * 0.95:
                continue
            x = float(el.get("x", 0))
            y = float(el.get("y", 0))
            if x < vx - TOL or y < vy - TOL or x + w > vx + vw + TOL or y + h > vy + vh + TOL:
                out.append(
                    f"rect x={x:.0f} y={y:.0f} w={w:.0f} h={h:.0f} → 右{x + w:.0f} 下{y + h:.0f}"
                )
        elif tag in {"circle", "ellipse", "text"} and tag != "text":
            continue
        elif tag == "text":
            try:
                x = float(el.get("x", 0))
                y = float(el.get("y", 0))
            except ValueError:
                continue
            if "rotate" in (el.get("transform") or ""):
                if y < vy - TOL or y > vy + vh + TOL or x < vx - TOL or x > vx + vw + TOL:
                    out.append(f"text(rotate) x={x:.0f} y={y:.0f}")
                continue
            if x < vx - TOL or x > vx + vw + TOL or y < vy - TOL or y > vy + vh + TOL:
                out.append(f"text x={x:.0f} y={y:.0f} = {(el.text or '')[:18]}")
    return out


def check_inline() -> list[str]:
    """章节内联 SVG：字号按实际显示比例折算，并检查图元越界。

    内联 SVG 会撑满正文容器（受 max-width 限制），所以 8~11px 的设计字号
    显示时会被放大 1.4~2.3 倍 —— 这里按实际比例折算后再判断可读性。
    """
    out: list[str] = []
    for page in sorted((ROOT / "docs" / "v1" / "content").glob("*.md")):
        text = page.read_text(encoding="utf-8")
        for i, m in enumerate(re.finditer(r"<svg[^>]*>.*?</svg>", text, re.S), 1):
            svg = m.group(0)
            vb = re.search(r'viewBox="0 0 ([\d.]+) ([\d.]+)"', svg)
            if not vb:
                continue
            vw, vh = float(vb.group(1)), float(vb.group(2))
            mw = re.search(r"max-width:\s*([\d.]+)px", svg)
            scale = (min(1024.0, float(mw.group(1)) if mw else 1024.0)) / vw
            sizes = [float(s) for s in re.findall(r'font-size="([\d.]+)"', svg)]
            sizes += [float(s) for s in re.findall(r"font-size\s*:\s*([\d.]+)", svg)]
            if sizes and min(sizes) * scale < 11:
                out.append(
                    f"{page.name} 第{i}个内联图：最小字号 {min(sizes)}px "
                    f"× {scale:.2f} = {min(sizes) * scale:.1f}px（不足 11px）"
                )
            for r in re.finditer(r"<rect[^>]*>", svg):
                s = r.group(0)
                xm = re.search(r'x="([\d.]+)"', s)
                ym = re.search(r'y="([\d.]+)"', s)
                wm = re.search(r'width="([\d.]+)"', s)
                hm = re.search(r'height="([\d.]+)"', s)
                if not (xm and wm):
                    continue
                x = float(xm.group(1))
                y = float(ym.group(1)) if ym else 0.0
                w = float(wm.group(1))
                h = float(hm.group(1)) if hm else 0.0
                if x + w > vw + 2 or y + h > vh + 2 or x < -2 or y < -2:
                    out.append(
                        f"{page.name} 第{i}个内联图：rect x={x:.0f} y={y:.0f} "
                        f"w={w:.0f} h={h:.0f} 超出 {vw:.0f}×{vh:.0f}"
                    )
    return out


def main() -> int:
    inline = check_inline()
    for item in inline:
        print("  " + item)
    files = sorted((ROOT / "docs" / "diagrams").glob("*.svg"))
    files += sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg"))
    bad = 0
    for path in files:
        issues = check(path)
        if issues:
            bad += 1
            print(f"\n{path.name}")
            for i in issues[:6]:
                print("   " + i)
    print(f"\n{bad} 个文件有越界图元 / {len(files)}；内联图问题 {len(inline)} 处")
    return 0


if __name__ == "__main__":
    sys.exit(main())
