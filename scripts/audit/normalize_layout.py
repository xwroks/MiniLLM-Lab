"""版面规整器：把「一排小方框」统一成符合美术规范的样子。

规范（阈值按 viewBox 折算到屏幕像素，容器最大 1024px）：
- 内容框：高 ≥ 44px、宽 ≥ 90px
- 同排相邻框间距 ≥ 16px；两框之间若有箭头连线，间距 ≥ 60px（连线长度即间距）
- 框内文字跟随框一起移动；文字比框宽时优先加宽框（受所在面板宽度限制）
- **行不能超出所在面板**：面板是包含多个框的大框，行只在面板内排布
- **矩阵网格单元不加宽**：成排成列的小方块只整体平移/缩放，加宽会撑破画布
"""

from __future__ import annotations

import re
import sys
import xml.etree.ElementTree as ET
from dataclasses import dataclass
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SVG = "{http://www.w3.org/2000/svg}"
ET.register_namespace("", "http://www.w3.org/2000/svg")

MAX_DISPLAY_W = 1024
MIN_BOX_W_PX = 90
MIN_BOX_H_PX = 44
MIN_GAP_PX = 16
MIN_CONN_PX = 60
PANEL_PAD = 14


@dataclass
class Box:
    el: ET.Element
    x: float
    y: float
    w: float
    h: float
    texts: list[ET.Element]
    is_grid: bool = False
    is_panel: bool = False


def parse(text: str) -> ET.Element:
    parser = ET.XMLParser(target=ET.TreeBuilder(insert_comments=True))
    return ET.fromstring(text, parser=parser)


def find_boxes(root: ET.Element, vw: float, vh: float) -> list[Box]:
    """找出所有「有描边且含文字」的框，并标注：面板 / 网格单元 / 普通流程框。"""
    texts = [e for e in root.iter() if e.tag == f"{SVG}text"]
    boxes: list[Box] = []
    for rect in root.iter(f"{SVG}rect"):
        if rect.get("stroke") is None:
            continue
        try:
            x = float(rect.get("x", 0))
            y = float(rect.get("y", 0))
            w = float(rect.get("width", 0))
            h = float(rect.get("height", 0))
        except ValueError:
            continue
        if vw and vh and w >= vw * 0.95 and h >= vh * 0.95:
            continue
        inside = []
        for t in texts:
            try:
                tx = float(t.get("x", 0))
                ty = float(t.get("y", 0))
            except ValueError:
                continue
            if x <= tx <= x + w and y <= ty <= y + h:
                inside.append(t)
        # fill="none" 的描边框是标注框（高亮/引线），不参与排版
        if (rect.get("fill") or "").strip().lower() == "none":
            continue
        if inside:
            boxes.append(Box(rect, x, y, w, h, inside))

    # 面板：包含 ≥2 个其它框的大框
    for b in boxes:
        for o in boxes:
            if o is b:
                continue
            if (
                b.x <= o.x
                and b.y <= o.y
                and b.x + b.w >= o.x + o.w
                and b.y + b.h >= o.y + o.h
                and (o.x + o.w - o.x) * (o.y + o.h - o.y) < (b.x + b.w - b.x) * (b.y + b.h - b.y)
            ):
                b.is_panel = True
                break

    # 网格单元：同一列 ≥3 个等宽等高、间距一致的框
    grid_ids: set[int] = set()
    by_x: dict[int, list[Box]] = {}
    for b in boxes:
        if b.is_panel:
            continue
        by_x.setdefault(int(b.x), []).append(b)
    for col in by_x.values():
        if len(col) < 3:
            continue
        col.sort(key=lambda b: b.y)
        if len({round(b.w) for b in col}) != 1 or len({round(b.h) for b in col}) != 1:
            continue
        gaps = [col[i + 1].y - (col[i].y + col[i].h) for i in range(len(col) - 1)]
        if gaps and max(gaps) - min(gaps) <= 2:
            for b in col:
                grid_ids.add(id(b))
    for b in boxes:
        b.is_grid = id(b) in grid_ids
    return boxes


def same_row(a: Box, b: Box) -> bool:
    """两框是否属于同一「排」。

    判定用垂直中心对齐，而不是「有任何重叠」——否则一个高框（例如居中的
    「交叉注意力」说明块）会把左右两侧的小标签框拉进同一排，导致重排后错位。
    """
    if a.is_panel or b.is_panel:
        return False
    ca = a.y + a.h / 2
    cb = b.y + b.h / 2
    tol = 0.4 * min(a.h, b.h) + 2
    if abs(ca - cb) > tol:
        return False
    # 高度差异过大也不视为同一排
    if abs(a.h - b.h) > 0.5 * max(a.h, b.h):
        return False
    return True


def rows_of(boxes: list[Box], panels: list[Box] | None = None) -> list[list[Box]]:
    panels = panels or []
    rows: list[list[Box]] = []
    for box in sorted(boxes, key=lambda b: (b.y, b.x)):
        placed = False
        for row in rows:
            if any(not same_row(box, ref) for ref in row):
                continue
            # 不同面板的框不并成同一排
            if panels:
                bp = panel_of([box], panels)
                rp = panel_of(row, panels)
                if bp is not rp:
                    continue
            row.append(box)
            placed = True
            break
        if not placed:
            rows.append([box])
    for row in rows:
        row.sort(key=lambda b: b.x)
    return rows


def group_overlays(boxes: list[Box], ratio: float = 0.35) -> dict[int, int]:
    """把明显重叠的框归为一组（高亮覆盖层 + 底框），返回 id → 组号。

    覆盖层必须与底框一起移动，否则会与底框错位。
    """
    parent: dict[int, int] = dict(enumerate(range(len(boxes))))

    def find(i: int) -> int:
        while parent[i] != i:
            parent[i] = parent[parent[i]]
            i = parent[i]
        return i

    def union(i: int, j: int) -> None:
        ri, rj = find(i), find(j)
        if ri != rj:
            parent[rj] = ri

    for i, a in enumerate(boxes):
        for j, b in enumerate(boxes):
            if i == j:
                continue
            ow = min(a.x + a.w, b.x + b.w) - max(a.x, b.x)
            oh = min(a.y + a.h, b.y + b.h) - max(a.y, b.y)
            if ow <= 0 or oh <= 0:
                continue
            smaller = min(a.w * a.h, b.w * b.h)
            if smaller and (ow * oh) / smaller > ratio:
                union(i, j)
    groups: dict[int, int] = {}
    for i, b in enumerate(boxes):
        groups[id(b)] = find(i)
    return groups


def panel_of(row: list[Box], panels: list[Box]) -> Box | None:
    """返回包含这一行（且不与行内框重合）的最小面板。"""
    best: Box | None = None
    for p in panels:
        if all(p.x <= b.x and p.x + p.w >= b.x + b.w for b in row) and all(
            p.y <= b.y and p.y + p.h >= b.y + b.h for b in row
        ):
            if best is None or p.w * p.h < best.w * best.h:
                best = p
    return best


def connectors_between(root: ET.Element, a: Box, b: Box, tol: float = 6.0) -> list[ET.Element]:
    found = []
    for line in root.iter(f"{SVG}line"):
        if line.get("marker-end") is None:
            continue
        try:
            x1 = float(line.get("x1", 0))
            x2 = float(line.get("x2", 0))
            y1 = float(line.get("y1", 0))
            y2 = float(line.get("y2", 0))
        except ValueError:
            continue
        if abs(y1 - y2) > tol:
            continue
        if abs(x1 - (a.x + a.w)) <= tol and abs(x2 - b.x) <= tol:
            found.append(line)
    return found


def estimate_text_width(el: ET.Element, size_hint: float) -> float:
    text = el.text or ""
    if not text:
        return 0.0
    size = size_hint
    m = re.search(r'font-size="([0-9.]+)"', ET.tostring(el, encoding="unicode"))
    if m:
        size = float(m.group(1))
    width = 0.0
    for ch in text:
        width += size * (1.0 if ord(ch) > 0x2E80 else 0.55)
    return width


def shift_text(box: Box, dx: float, dy: float) -> None:
    for t in box.texts:
        t.set("x", f"{float(t.get('x', 0)) + dx:.1f}")
        t.set("y", f"{float(t.get('y', 0)) + dy:.1f}")


def normalize(path: Path, apply: bool = False) -> list[str]:
    text = path.read_text(encoding="utf-8")
    root = parse(text)
    vb = root.get("viewBox")
    if not vb:
        return []
    parts = [float(v) for v in re.split(r"[ ,]+", vb.strip()) if v]
    vx, vy, vw, vh = parts
    scale = MAX_DISPLAY_W / vw if vw else 1.0
    min_w = MIN_BOX_W_PX / scale
    min_h = MIN_BOX_H_PX / scale
    min_gap = MIN_GAP_PX / scale
    min_conn = MIN_CONN_PX / scale

    boxes = find_boxes(root, vw, vh)
    if not boxes:
        return []
    panels = [b for b in boxes if b.is_panel]
    cells = [b for b in boxes if not b.is_panel]
    log: list[str] = []

    for row in rows_of(cells, panels):
        panel = panel_of(row, panels)
        # 可用范围：面板内边距之内，否则画布之内
        if panel:
            limit_left = panel.x + PANEL_PAD
            limit_right = panel.x + panel.w - PANEL_PAD
        else:
            limit_left = max(16.0, vx + 16)
            limit_right = vx + vw - 16
        avail = limit_right - limit_left

        # ---- 网格行：尺寸不动，整体平移 / 等比缩放 ----
        if all(b.is_grid for b in row):
            left_x = row[0].x
            right_x = row[-1].x + row[-1].w
            if right_x > limit_right:
                factor = (avail) / (right_x - left_x)
                if factor < 1:
                    for b in row:
                        b.el.set("width", f"{b.w * factor:.1f}")
                        b.el.set("height", f"{b.h * factor:.1f}")
                        shift_text(b, (b.x - left_x) * (factor - 1), (b.y - b.y) * 0)
                        for t in b.texts:
                            t.set(
                                "x",
                                f"{left_x + (float(t.get('x', 0)) - left_x) * factor:.1f}",
                            )
                    log.append(f"网格行等比缩放 {factor:.2f}× 以回到可用范围内")
                    row = [
                        Box(
                            b.el,
                            left_x + (b.x - left_x) * factor,
                            b.y,
                            b.w * factor,
                            b.h * factor,
                            b.texts,
                            True,
                        )
                        for b in row
                    ]
                    left_x = row[0].x
                    right_x = row[-1].x + row[-1].w
                dx = limit_right - right_x
                if dx > 0.5:
                    for b in row:
                        b.el.set("x", f"{b.x + dx:.1f}")
                        shift_text(b, dx, 0)
                    log.append(f"网格行整体右移 {dx:.0f}px")
            continue

        # ---- 普通流程框行 ----
        conns = [connectors_between(root, row[i], row[i + 1]) for i in range(len(row) - 1)]
        gaps = [row[i + 1].x - (row[i].x + row[i].w) for i in range(len(row) - 1)]
        gap_targets = [
            max(gaps[i], min_conn + 1.5 if conns[i] else min_gap + 1.5) for i in range(len(row) - 1)
        ]

        needed = []
        for b in row:
            w_text = max((estimate_text_width(t, 13) for t in b.texts), default=0) + 16
            needed.append(max(b.w, min_w, w_text))

        total = sum(needed) + sum(gap_targets)
        if total > avail:
            gap_targets = [
                min(gap_targets[i], min_conn + 1.5 if conns[i] else min_gap + 1.5)
                for i in range(len(row) - 1)
            ]
            total = sum(needed) + sum(gap_targets)
            if total > avail:
                extra = total - avail
                shrinkable = sum(max(0.0, needed[i] - min_w) for i in range(len(row)))
                if shrinkable >= extra and shrinkable > 0:
                    factor = 1.0 - extra / shrinkable
                    needed = [max(min_w, needed[i] * factor) for i in range(len(row))]
                else:
                    log.append(
                        f"行放不下：需要 {total:.0f} > 可用 {avail:.0f}（已压到下限，仍超 "
                        f"{total - avail:.0f}px）"
                    )
                    needed = [min_w for _ in row]

        new_total = sum(needed) + sum(gap_targets)
        old_left = row[0].x
        old_span = row[-1].x + row[-1].w - old_left
        start = old_left + max(0.0, (old_span - new_total) / 2)
        if start < limit_left:
            start = limit_left
        if start + new_total > limit_right:
            start = max(limit_left, limit_right - new_total)

        # 重叠框（高亮覆盖层 + 底框）归为一组，联动移动；文字只平移一次
        groups = group_overlays(row)
        gid_to_dx: dict[int, float] = {}
        gid_to_w: dict[int, float] = {}
        gid_to_grow: dict[int, float] = {}

        x = start
        new_positions: list[float] = []
        for i, b in enumerate(row):
            new_positions.append(x)
            gid = groups[id(b)]
            gid_to_dx.setdefault(gid, x - b.x)
            gid_to_w.setdefault(gid, needed[i])
            gid_to_grow.setdefault(gid, max(0.0, (min_h - b.h) / 2))
            x += needed[i]
            if i < len(row) - 1:
                x += gap_targets[i]

        for b in row:
            gid = groups[id(b)]
            dx = gid_to_dx[gid]
            new_w = gid_to_w[gid]
            grow = gid_to_grow[gid]
            b.el.set("x", f"{b.x + dx:.1f}")
            if abs(new_w - b.w) > 0.5:
                b.el.set("width", f"{new_w:.1f}")
            if grow > 0:
                b.el.set("y", f"{b.y - grow:.1f}")
                b.el.set("height", f"{min_h:.1f}")
            if abs(dx) > 0.5 or abs(new_w - b.w) > 0.5 or grow > 0:
                log.append(
                    f"框「{(b.texts[0].text or '')[:10]}」x {b.x:.0f}→{b.x + dx:.0f} "
                    f"宽 {b.w:.0f}→{new_w:.0f}"
                )

        # 文字：每个 text 只按所属组平移一次
        done_texts: set[int] = set()
        for b in row:
            gid = groups[id(b)]
            dx = gid_to_dx[gid]
            grow = gid_to_grow[gid]
            for tt in b.texts:
                if id(tt) in done_texts:
                    continue
                done_texts.add(id(tt))
                tt.set("x", f"{float(tt.get('x', 0)) + dx:.1f}")
                if grow > 0:
                    tt.set("y", f"{float(tt.get('y', 0)) - grow:.1f}")

        for i, lines in enumerate(conns):
            for line in lines:
                line.set("x1", f"{new_positions[i] + needed[i]:.1f}")
                line.set("x2", f"{new_positions[i + 1]:.1f}")

    if apply and log:
        path.write_text(
            '<?xml version="1.0" encoding="UTF-8"?>\n' + ET.tostring(root, encoding="unicode"),
            encoding="utf-8",
        )
    return log


def damage_score_text(text: str) -> int:
    """粗略统计「越界 + 压盖」数量，用于改动前后对比。"""
    try:
        root = parse(text)
    except Exception:  # noqa: BLE001
        return 999
    vb = root.get("viewBox")
    if not vb:
        return 0
    parts = [float(v) for v in re.split(r"[ ,]+", vb.strip()) if v]
    vx, vy, vw, vh = parts
    boxes = find_boxes(root, vw, vh)
    cells = [b for b in boxes if not b.is_panel]
    score = 0
    for b in cells:
        if b.x < vx - 1 or b.y < vy - 1 or b.x + b.w > vx + vw + 1 or b.y + b.h > vy + vh + 1:
            score += 1
    for i, a in enumerate(cells):
        for b in cells[i + 1 :]:
            ow = min(a.x + a.w, b.x + b.w) - max(a.x, b.x)
            oh = min(a.y + a.h, b.y + b.h) - max(a.y, b.y)
            if ow <= 0 or oh <= 0:
                continue
            contains = (
                a.x <= b.x and a.y <= b.y and a.x + a.w >= b.x + b.w and a.y + a.h >= b.y + b.h
            ) or (b.x <= a.x and b.y <= a.y and b.x + b.w >= a.x + a.w and b.y + b.h >= a.y + a.h)
            if contains:
                continue
            smaller = min(a.w * a.h, b.w * b.h)
            if smaller and (ow * oh) / smaller > 0.35:
                score += 1
    return score


def damage_score(path: Path) -> int:
    return damage_score_text(path.read_text(encoding="utf-8"))


def main() -> int:
    apply = "--apply" in sys.argv
    targets = [a for a in sys.argv[1:] if not a.startswith("--")]
    files = (
        [ROOT / t for t in targets]
        if targets
        else [
            *sorted((ROOT / "docs" / "diagrams").glob("*.svg")),
            *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
        ]
    )
    total = 0
    rolled = 0
    for path in files:
        if not path.is_file():
            continue
        if not apply:
            log = normalize(path, apply=False)
            if log:
                total += len(log)
                print(f"\n{path.name}")
                for item in log:
                    print("   " + item)
            continue

        original = path.read_text(encoding="utf-8")
        log = normalize(path, apply=True)
        if not log:
            continue
        # 自检：改动后不应出现新的越界或压盖
        if damage_score(path) > damage_score_text(original):
            path.write_text(original, encoding="utf-8")
            rolled += 1
            print(f"\n{path.name}: 自检未通过（新增越界/压盖），已还原")
            continue
        total += len(log)
        print(f"\n{path.name}")
        for item in log:
            print("   " + item)
    print(f"\n合计 {total} 处调整" + ("（已写回）" if apply else "（仅报告，加 --apply 生效）"))
    if rolled:
        print(f"自检回滚 {rolled} 个文件")
    return 0


if __name__ == "__main__":
    sys.exit(main())
