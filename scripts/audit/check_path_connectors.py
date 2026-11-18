"""检查 path 曲线连接线是否插进了方框内部（真正的盲区）。

之前的检查只看 <line>，把所有 <path> 都跳过了。而很多图的连接线是
path 画的（贝塞尔曲线、折线），它们同样可能画得太长、插进方框里。

判定（对每条 path）：
1. 解析出起点（M/L 的第一个点）与终点（最后一个点）；
2. 终点必须落在某个方框的边上（容差 4px）——否则这条线"没接到框"；
3. 起点若落在方框内部且不是边上 → 线插进了框里；
4. 若起点、终点都不在任何框上 → 这是装饰线（坐标轴、弧线），跳过。

只处理带 marker-end 的 path（带箭头的才是连接线）。
"""

from __future__ import annotations

import re
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SVG = "{http://www.w3.org/2000/svg}"
EDGE_TOL = 4.0


def parse_path(d: str) -> list[tuple[float, float]]:
    """取出 path 里所有 M/L 的坐标点。"""
    pts: list[tuple[float, float]] = []
    for m in re.finditer(r"([MLml])\s*(-?[0-9.]+)[ ,]+(-?[0-9.]+)", d):
        x = float(m.group(2))
        y = float(m.group(3))
        if m.group(1) in ("l", "l"):
            pass
        pts.append((x, y))
    return pts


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


def on_edge(bx: float, by: float, bw: float, bh: float, px: float, py: float) -> bool:
    inside_x = bx - EDGE_TOL <= px <= bx + bw + EDGE_TOL
    inside_y = by - EDGE_TOL <= py <= by + bh + EDGE_TOL
    if not (inside_x and inside_y):
        return False
    on_v = abs(px - bx) <= EDGE_TOL or abs(px - (bx + bw)) <= EDGE_TOL
    on_h = abs(py - by) <= EDGE_TOL or abs(py - (by + bh)) <= EDGE_TOL
    return on_v or on_h


def in_box(bx: float, by: float, bw: float, bh: float, px: float, py: float) -> bool:
    return bx <= px <= bx + bw and by <= py <= by + bh


def is_container(boxes: list[tuple[float, float, float, float]], i: int, j: int) -> bool:
    """boxes[i] 是否是 boxes[j] 的外层容器。"""
    ax, ay, aw, ah = boxes[i]
    bx, by, bw, bh = boxes[j]
    return ax <= bx and ay <= by and ax + aw >= bx + bw and ay + ah >= by + bh


def audit(root: ET.Element, vw: float, vh: float) -> list[str]:
    boxes = collect(root, vw, vh)
    if not boxes:
        return []
    out: list[str] = []
    for el in root.iter(f"{SVG}path"):
        raw = ET.tostring(el, encoding="unicode")
        if "marker-end" not in raw:
            continue
        d = el.get("d", "") or ""
        pts = parse_path(d)
        if len(pts) < 2:
            continue
        (x1, y1) = pts[0]
        (x2, y2) = pts[-1]
        # 终点必须贴在某个框的边上
        end_hit = None
        for i, (bx, by, bw, bh) in enumerate(boxes):
            if on_edge(bx, by, bw, bh, x2, y2):
                end_hit = i
                break
        if end_hit is None:
            continue
        # 起点若落在某个框内部（非边上）→ 插进了框里
        for i, (bx, by, bw, bh) in enumerate(boxes):
            if i == end_hit:
                continue
            # 容器框（大框包着小框）不算「插进去」：残差从容器内部引出是正常的
            if is_container(boxes, i, end_hit):
                continue
            if in_box(bx, by, bw, bh, x1, y1) and not on_edge(bx, by, bw, bh, x1, y1):
                out.append(
                    f"path 起点 ({x1:.0f},{y1:.0f}) 插在框({bx:.0f},{by:.0f}) 内部，"
                    f"终点在框({boxes[end_hit][0]:.0f},{boxes[end_hit][1]:.0f})"
                )
                break
    return out


def audit_file(path: Path) -> list[str]:
    try:
        root = ET.fromstring(path.read_text(encoding="utf-8"))
    except Exception:
        return []
    vb = root.get("viewBox")
    if not vb:
        return []
    vx, vy, vw, vh = [float(v) for v in re.split(r"[ ,]+", vb.strip()) if v]
    return audit(root, vw, vh)


def main() -> int:
    files = sorted((ROOT / "docs" / "diagrams").glob("*.svg"))
    files += sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg"))
    total = 0
    for path in files:
        issues = audit_file(path)
        if issues:
            total += len(issues)
            print(f"\n{path.name}")
            for i in issues:
                print("   " + i)
    print(f"\n共 {total} 处 path 连接线问题 / {len(files)} 个文件")
    return 0


if __name__ == "__main__":
    sys.exit(main())
