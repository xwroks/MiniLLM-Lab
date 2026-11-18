"""审计连接线与两端方框的配合关系（宽松匹配，输出全量报告）。

对每一条带箭头的横/竖线：
- 起点：找出离它最近的方框「边」，作为出发点 A；
- 终点：找出离它最近的方框「边」，作为到达点 B；
- 报告：A/B 的间距、线长、线是否插进框里（A 入口处 / B 入口处）。

判定阈值：
- 框间距 < 16px        → 方框太挤（要先改方框尺寸或位置）
- 线长 > 间距 + 24px   → 线太长，插进了方框
- 线长 < 间距 - 24px   → 线太短，两头没接到
"""

from __future__ import annotations

import re
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SVG = "{http://www.w3.org/2000/svg}"
EDGE_TOL = 8.0
SPACING_MIN = 16.0
LENGTH_TOL = 24.0


class Box:
    __slots__ = ("x", "y", "w", "h")

    def __init__(self, x: float, y: float, w: float, h: float) -> None:
        self.x, self.y, self.w, self.h = x, y, w, h

    @property
    def right(self) -> float:
        return self.x + self.w

    @property
    def bottom(self) -> float:
        return self.y + self.h

    def dist_to_edges(self, px: float, py: float, horiz: bool) -> tuple[float, float, float]:
        """返回 (到左/上边的距离, 到右/下边的距离, 到最近边的距离)。"""
        if horiz:
            if self.y - 2 <= py <= self.bottom + 2:
                return (px - self.x, self.right - px, min(abs(px - self.x), abs(self.right - px)))
            return (1e9, 1e9, 1e9)
        if self.x - 2 <= px <= self.right + 2:
            return (py - self.y, self.bottom - py, min(abs(py - self.y), abs(self.bottom - py)))
        return (1e9, 1e9, 1e9)


def collect(root: ET.Element, vw: float, vh: float) -> list[Box]:
    boxes: list[Box] = []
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
        boxes.append(Box(x, y, w, h))
    return boxes


def audit(path: Path) -> tuple[list[str], int]:
    text = path.read_text(encoding="utf-8")
    root = ET.fromstring(text)
    vb = root.get("viewBox")
    if not vb:
        return [], 0
    vx, vy, vw, vh = [float(v) for v in re.split(r"[ ,]+", vb.strip()) if v]
    boxes = collect(root, vw, vh)
    if len(boxes) < 2:
        return [], 0
    out: list[str] = []
    n = 0
    for el in root.iter(f"{SVG}line"):
        raw = ET.tostring(el, encoding="unicode")
        if "marker-end" not in raw and "flow" not in (el.get("class") or ""):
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
        n += 1
        # 起点最近的框边
        best_s = None
        for i, b in enumerate(boxes):
            _, _, d = b.dist_to_edges(x1, y1, horiz)
            if d <= EDGE_TOL and (best_s is None or d < best_s[2]):
                best_s = (i, b, d)
        best_e = None
        for i, b in enumerate(boxes):
            _, _, d = b.dist_to_edges(x2, y2, horiz)
            if d <= EDGE_TOL and (best_e is None or d < best_e[2]):
                best_e = (i, b, d)
        if best_s is None or best_e is None:
            continue
        si, sb, _ = best_s
        ei, eb, _ = best_e
        if si == ei:
            continue
        length = abs(x2 - x1) if horiz else abs(y2 - y1)
        if horiz:
            if x2 > x1:
                a_edge, b_edge = sb.right, eb.x
            else:
                a_edge, b_edge = sb.x, eb.right
        else:
            if y2 > y1:
                a_edge, b_edge = sb.bottom, eb.y
            else:
                a_edge, b_edge = sb.y, eb.bottom
        gap = abs(b_edge - a_edge)
        if gap < 2:
            continue
        tag = f"框({sb.x:.0f},{sb.y:.0f})→框({eb.x:.0f},{eb.y:.0f})"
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
    return out, n


def main() -> int:
    files = sorted((ROOT / "docs" / "diagrams").glob("*.svg"))
    files += sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg"))
    total = 0
    lines_total = 0
    for path in files:
        issues, n = audit(path)
        lines_total += n
        if issues:
            total += len(issues)
            print(f"\n{path.name}")
            for i in issues:
                print("   " + i)
    print(f"\n共 {total} 处问题 / {lines_total} 条连接线 / {len(files)} 个文件")
    return 0


if __name__ == "__main__":
    sys.exit(main())
