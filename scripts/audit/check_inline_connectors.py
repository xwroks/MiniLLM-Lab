"""审计章节内联 SVG 的连接线与方框间距（外部图之外的部分）。

内联图此前完全没被连接线规则覆盖。这里复用与外部图相同的判定：
- 线两端应贴在两个不同方框的边上；
- 线长应等于两框之间的净间距（允许 8~10px 的箭头留白）；
- 框间距不得小于 16px。
"""

from __future__ import annotations

import re
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v1" / "content"
SVG = "{http://www.w3.org/2000/svg}"
EDGE_TOL = 8.0
SPACING_MIN = 16.0
LENGTH_TOL = 24.0


def collect(root: ET.Element, vw: float, vh: float) -> list[tuple[float, float, float, float]]:
    boxes = []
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
        boxes.append((x, y, w, h))
    return boxes


def near_edge(
    boxes: list[tuple[float, float, float, float]],
    px: float,
    py: float,
    horiz: bool,
) -> tuple[int, float] | None:
    best = None
    for i, (bx, by, bw, bh) in enumerate(boxes):
        if horiz:
            if not (by - 2 <= py <= by + bh + 2):
                continue
            d = min(abs(px - bx), abs(px - (bx + bw)))
        else:
            if not (bx - 2 <= px <= bx + bw + 2):
                continue
            d = min(abs(py - by), abs(py - (by + bh)))
        if d <= EDGE_TOL and (best is None or d < best[1]):
            best = (i, d)
    return best


def audit_svg(svg: str) -> list[str]:
    try:
        root = ET.fromstring(svg)
    except Exception:
        return []
    vb = root.get("viewBox")
    if not vb:
        return []
    vx, vy, vw, vh = [float(v) for v in re.split(r"[ ,]+", vb.strip()) if v]
    boxes = collect(root, vw, vh)
    if len(boxes) < 2:
        return []
    out: list[str] = []
    for el in root.iter(f"{SVG}line"):
        raw = ET.tostring(el, encoding="unicode")
        if "marker-end" not in raw and "marker-start" not in raw:
            continue
        try:
            x1 = float(el.get("x1", 0))
            y1 = float(el.get("y1", 0))
            x2 = float(el.get("x2", 0))
            y2 = float(el.get("y2", 0))
        except ValueError:
            continue
        horiz = abs(y1 - y2) < 1.5
        vert = abs(x1 - x2) < 1.5
        if not (horiz or vert):
            continue
        bs = near_edge(boxes, x1, y1, horiz)
        be = near_edge(boxes, x2, y2, horiz)
        if not bs or not be or bs[0] == be[0]:
            continue
        si = bs[0]
        ei = be[0]
        sx, sy, sw, sh = boxes[si]
        ex, ey, ew, eh = boxes[ei]
        length = abs(x2 - x1) if horiz else abs(y2 - y1)
        if horiz:
            a, b = (sx + sw, ex) if x2 > x1 else (sx, ex + ew)
        else:
            a, b = (sy + sh, ey) if y2 > y1 else (sy, ey + eh)
        gap = abs(b - a)
        if gap < 2:
            continue
        tag = f"框({sx:.0f},{sy:.0f})→框({ex:.0f},{ey:.0f})"
        if gap < SPACING_MIN:
            out.append(f"[挤] {tag} 间距 {gap:.0f}px（<{SPACING_MIN:.0f}），线长 {length:.0f}px")
        elif length > gap + LENGTH_TOL:
            out.append(
                f"[长] {tag} 线长 {length:.0f}px > 间距 {gap:.0f}px（超 {length - gap:.0f}px）"
            )
        elif length < gap - LENGTH_TOL:
            out.append(
                f"[短] {tag} 线长 {length:.0f}px < 间距 {gap:.0f}px（缺 {gap - length:.0f}px）"
            )
    return out


def main() -> int:
    total = 0
    for page in sorted(CONTENT.glob("*.md")):
        text = page.read_text(encoding="utf-8")
        for i, m in enumerate(re.finditer(r"<svg\b[^>]*>.*?</svg>", text, re.S), 1):
            issues = audit_svg(m.group(0))
            if issues:
                total += len(issues)
                print(f"\n{page.name} 第{i}个内联图")
                for s in issues:
                    print("   " + s)
    print(f"\n内联图共 {total} 处")
    return 0


if __name__ == "__main__":
    sys.exit(main())
