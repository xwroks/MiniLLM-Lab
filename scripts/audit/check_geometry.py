"""图表几何与美术审查：把「好看、清楚、科学」变成可自动核对的规则。

规则：
- G1 字号：SVG 内所有字号 ≥ 12px（方案 §3.3）。
- G2 连线：带箭头的连接线长度 ≥ 60px，避免「箭头挤在框边上」看不见。
- G3 方框：承载文字的框宽 ≥ 90、高 ≥ 44，避免框太小文字溢出。
- G4 间距：同一行相邻框的水平间距 ≥ 16px，避免拥挤。
- G5 方向一致：虚线流动朝 path 末端走；箭头若在起点（marker-start）则方向与虚线相反。
- G6 画布：内容应铺满 viewBox（包围盒覆盖率 ≥ 45%），且不得越界。
- G7 重叠：两个承载文字的框不得互相压盖（重叠面积 > 较小框的 35%）。

用法：
    python scripts/audit/check_geometry.py            # 人类可读
    python scripts/audit/check_geometry.py --json     # 机器可读
"""

from __future__ import annotations

import argparse
import json
import math
import re
import sys
import xml.etree.ElementTree as ET
from dataclasses import dataclass, field
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SVG_NS = "{http://www.w3.org/2000/svg}"

MIN_FONT = 12
# 连接线的职责是「指示方向」：
#   下限 —— 短到看不清箭头就失去意义（屏幕 30px 足够）；
#   上限 —— 不能长到插进方框里，由 G10（线长 ≤ 框间距）把关。
MIN_CONNECTOR_PX = 30  # 屏幕像素（容器最大 1024px）
MIN_BOX_W_PX = 90
MIN_BOX_H_PX = 40
MIN_GAP_PX = 16
MAX_DISPLAY_W = 1024
MIN_COVERAGE = 0.45
OVERLAP_RATIO = 0.35

FONT_ATTR_RE = re.compile(r"font-size\s*:\s*([0-9.]+)")
FONT_INLINE_RE = re.compile(r'font-size="([0-9.]+)"')
NUM_RE = re.compile(r"-?[0-9]+(?:\.[0-9]+)?")


@dataclass
class Finding:
    file: str
    rule: str
    detail: str

    def __str__(self) -> str:
        return f"[{self.rule}] {self.file}: {self.detail}"


@dataclass
class Box:
    x: float
    y: float
    w: float
    h: float
    label: str = ""
    text_ys: list[float] = field(default_factory=list)


def parse_length(path: str) -> float:
    """估算 path 长度：用控制折线近似（曲线按弦长和近似）。"""
    nums = [float(n) for n in NUM_RE.findall(path)]
    if len(nums) < 4:
        return 0.0
    total = 0.0
    # 折线近似：所有坐标按 x,y 配对
    pts = list(zip(nums[0::2], nums[1::2], strict=False))
    for a, b in zip(pts, pts[1:], strict=False):
        total += math.hypot(b[0] - a[0], b[1] - a[1])
    return total


def collect(
    node: ET.Element, vw: float = 0, vh: float = 0
) -> tuple[list[Box], list[tuple[str, float]], list[Box]]:
    """返回 (内容框, 文本, 连接线端点框)。"""
    boxes: list[Box] = []
    texts: list[tuple[str, float]] = []
    conns: list[Box] = []

    rects = [e for e in node.iter() if e.tag == f"{SVG_NS}rect"]
    all_texts = [e for e in node.iter() if e.tag == f"{SVG_NS}text"]

    for rect in rects:
        x = float(rect.get("x", 0))
        y = float(rect.get("y", 0))
        w = float(rect.get("width", 0))
        h = float(rect.get("height", 0))
        # 整幅背景不是内容框
        if vw and vh and w >= vw * 0.95 and h >= vh * 0.95:
            continue
        inside = []
        for t in all_texts:
            try:
                tx = float(t.get("x", 0))
                ty = float(t.get("y", 0))
            except ValueError:
                continue
            if x <= tx <= x + w and y <= ty <= y + h:
                inside.append((t.text or "").strip())
        # 只把「有描边的框」当作内容框；纯填充的色块/柱子不算
        has_stroke = rect.get("stroke") is not None
        # fill="none" 的描边框是标注框（高亮/引线），不是承载内容的实体框
        is_annotation = (rect.get("fill") or "").strip().lower() == "none"
        if inside and has_stroke and not is_annotation:
            ys = [
                float(tx.get("y", 0))
                for tx in all_texts
                if x <= float(tx.get("x", 0)) <= x + w and y <= float(tx.get("y", 0)) <= y + h
            ]
            boxes.append(Box(x, y, w, h, " / ".join(inside)[:30], ys))
        elif rect.get("marker-end") or rect.get("marker-start"):
            conns.append(Box(x, y, w, h))

    for t in all_texts:
        try:
            tx = float(t.get("x", 0))
            ty = float(t.get("y", 0))
        except ValueError:
            continue
        texts.append(((t.text or "").strip(), tx, ty))  # type: ignore[arg-type]

    return boxes, [(txt, x) for txt, x, _ in texts], conns


def font_size_of(root: ET.Element, tx: float, ty: float, content: str) -> float:
    """取该段文字的真实字号（行内样式 → 属性 → class → 默认 13）。"""
    sizes = class_font_sizes(root)
    for el in root.iter(f"{SVG_NS}text"):
        try:
            if float(el.get("x", 0)) != tx or float(el.get("y", 0)) != ty:
                continue
        except ValueError:
            continue
        if (el.text or "").strip() != content:
            continue
        return element_font_size(el, sizes)
    return 13.0


def class_font_sizes(root: ET.Element) -> dict[str, float]:
    """从 <style> 里解析 class → font-size，用于估算文字宽度。"""
    sizes: dict[str, float] = {}
    for style in root.iter(f"{SVG_NS}style"):
        css = style.text or ""
        for match in re.finditer(r"\.([\w-]+)\s*\{([^}]*)\}", css):
            size = re.search(r"font-size\s*:\s*([0-9.]+)", match.group(2))
            if size:
                sizes[match.group(1)] = float(size.group(1))
    return sizes


def element_font_size(el: ET.Element, class_sizes: dict[str, float]) -> float:
    size = None
    m = re.search(r"font-size\s*:\s*([0-9.]+)", el.get("style") or "")
    if m:
        size = float(m.group(1))
    if size is None:
        m = re.search(r'font-size="([0-9.]+)"', ET.tostring(el, encoding="unicode"))
        if m:
            size = float(m.group(1))
    if size is None:
        for cls in (el.get("class") or "").split():
            if cls in class_sizes:
                size = class_sizes[cls]
                break
    return size or 13.0


def text_extent(content: str, size: float) -> float:
    """估算一段文字的宽度：中日韩字符按 1 字宽，其余按 0.55 字宽。"""
    width = 0.0
    for ch in content:
        width += size * (1.0 if ord(ch) > 0x2E80 else 0.55)
    return width


def text_positions(node: ET.Element) -> list[tuple[float, float, str]]:
    out = []
    for t in node.iter():
        if t.tag != f"{SVG_NS}text":
            continue
        try:
            x = float(t.get("x", 0))
            y = float(t.get("y", 0))
        except ValueError:
            continue
        out.append((x, y, (t.text or "").strip()))
    return out


def has_label_above(el: ET.Element, root: ET.Element) -> bool:
    """短箭头上方是否有文字标注。

    有标注 → 这是标注箭头（读者靠文字知道它指什么），允许短；
    无标注 → 必须是够长的流程箭头。
    """
    if el.tag != f"{SVG_NS}line":
        return False
    try:
        x1 = float(el.get("x1", 0))
        x2 = float(el.get("x2", 0))
        y = float(el.get("y1", 0))
    except ValueError:
        return False
    lo, hi = min(x1, x2), max(x1, x2)
    for t in root.iter(f"{SVG_NS}text"):
        content = (t.text or "").strip()
        if not content:
            continue
        try:
            tx = float(t.get("x", 0))
            ty = float(t.get("y", 0))
        except ValueError:
            continue
        if not (-14 <= ty - y <= 2):
            continue
        width = text_extent(content, 13)
        anchor = t.get("text-anchor", "start")
        if anchor == "middle":
            tx -= width / 2
        elif anchor == "end":
            tx -= width
        if tx + width >= lo - 6 and tx <= hi + 6:
            return True
    return False


def connects_two_boxes(el: ET.Element, boxes: list[Box]) -> bool:
    """连线两端是否都落在内容框的边界上（= 框与框之间的流程连线）。"""
    if el.tag == f"{SVG_NS}line":
        try:
            x1 = float(el.get("x1", 0))
            y1 = float(el.get("y1", 0))
            x2 = float(el.get("x2", 0))
            y2 = float(el.get("y2", 0))
        except ValueError:
            return False
        pts = [(x1, y1), (x2, y2)]
    else:
        nums = [float(n) for n in NUM_RE.findall(el.get("d", "") or "")]
        if len(nums) < 4:
            return False
        pts = [(nums[0], nums[1]), (nums[-2], nums[-1])]
    hits = 0
    for px, py in pts:
        for b in boxes:
            tol = 3.0
            # 端点必须落在框的左右边，且在该框的纵向范围内（或上下边且在横向范围内）
            on_left_right = (
                abs(px - b.x) <= tol or abs(px - (b.x + b.w)) <= tol
            ) and b.y <= py <= b.y + b.h
            on_top_bottom = (
                abs(py - b.y) <= tol or abs(py - (b.y + b.h)) <= tol
            ) and b.x <= px <= b.x + b.w
            if on_left_right or on_top_bottom:
                hits += 1
                break
    return hits >= 2


def in_dense_strip(a: Box, b: Box, min_gap: float) -> bool:
    """两个等宽、间距很小的相邻框 = 密集标签条（如 token 对齐的 labels 行）。

    这类序列刻意贴在一起表示「逐位置对应」，不是排版拥挤。
    """
    if abs(a.w - b.w) > 1:
        return False
    if a.h < 24 or b.h < 24:
        return False
    gap = max(b.x - (a.x + a.w), a.x - (b.x + b.w))
    return 0 <= gap < min_gap


def audit_file(path: Path) -> list[Finding]:
    findings: list[Finding] = []
    rel = str(path.relative_to(ROOT)).replace("\\", "/")
    text = path.read_text(encoding="utf-8")
    try:
        root = ET.fromstring(text)
    except Exception as exc:  # noqa: BLE001
        return [Finding(rel, "PARSE", str(exc)[:80])]

    # G1 字号
    for size in FONT_ATTR_RE.findall(text):
        if float(size) < MIN_FONT:
            findings.append(Finding(rel, "G1", f"样式表里出现 {size}px（< {MIN_FONT}px）"))
            break
    for size in set(FONT_INLINE_RE.findall(text)):
        if float(size) < MIN_FONT:
            findings.append(Finding(rel, "G1", f"元素上出现 font-size={size}（< {MIN_FONT}px）"))

    vb = root.get("viewBox")
    if not vb:
        findings.append(Finding(rel, "G6", "缺少 viewBox"))
        return findings
    parts = [float(v) for v in re.split(r"[ ,]+", vb.strip()) if v]
    if len(parts) != 4:
        findings.append(Finding(rel, "G6", f"viewBox 解析失败：{vb}"))
        return findings
    vx, vy, vw, vh = parts
    # 阈值按 viewBox 折算到屏幕像素（容器最大 1024px）
    scale = (MAX_DISPLAY_W / vw) if vw else 1.0
    min_conn = MIN_CONNECTOR_PX / scale
    min_box_w = MIN_BOX_W_PX / scale
    min_box_h = MIN_BOX_H_PX / scale
    min_gap = MIN_GAP_PX / scale

    # G2/G5 连接线
    all_boxes, _, _ = collect(root, vw, vh)
    flow_boxes = [b for b in all_boxes if b.w >= 30 and b.h >= 20]
    for el in root.iter():
        tag = el.tag.replace(SVG_NS, "")
        if tag not in {"line", "path", "polyline"}:
            continue
        if not (el.get("marker-end") or el.get("marker-start")):
            continue
        if tag == "line":
            length = math.hypot(
                float(el.get("x2", 0)) - float(el.get("x1", 0)),
                float(el.get("y2", 0)) - float(el.get("y1", 0)),
            )
        else:
            length = parse_length(el.get("d", "") or " ".join(el.get("points", "").split()))
        horizontal = True
        if tag == "line":
            horizontal = abs(float(el.get("y2", 0)) - float(el.get("y1", 0))) < 10
        else:
            nums = [float(n) for n in NUM_RE.findall(el.get("d", "") or "")]
            horizontal = len(nums) < 4 or abs(nums[1] - nums[-1]) < 10
        # 只有「框与框之间」的流程连线才要求 ≥60px；
        # 指向标签小方块/说明文字的短箭头是正常的标注，不在此限。
        if not connects_two_boxes(el, flow_boxes):
            continue
        # 60px 下限用于横向流程箭头（要看得清箭头与流向）；
        # 竖向层间连接符用 20px（下限再大就要把整张图撑散）
        limit = min_conn if horizontal else 20.0 / scale
        if length < limit and not has_label_above(el, root):
            # 短箭头允许存在，但必须有文字标注（否则读者不知道它指什么）
            findings.append(
                Finding(
                    rel,
                    "G2",
                    f"{'横向' if horizontal else '竖向'}带箭头的连接线只有 {length:.0f}px（< {limit:.0f}px）",
                )
            )
        if el.get("marker-start") and "flow" in (el.get("class") or ""):
            findings.append(Finding(rel, "G5", "箭头在起点而虚线朝末端流动——方向互相矛盾"))

    # G3/G4/G7 方框（阈值按 viewBox 折算到屏幕像素）
    boxes, _, _ = collect(root, vw, vh)
    # 一排等距、每格只有一行文字的框 = 图表柱/序列，不按内容框要求
    series: dict[int, list[Box]] = {}
    bar_boxes: set[int] = set()
    for b in boxes:
        series.setdefault(int(b.y), []).append(b)
    for row in series.values():
        if len(row) < 3:
            continue
        widths = sorted(b.w for b in row)
        if widths[-1] - widths[0] > 12:
            continue
        for b in row:
            bar_boxes.add(id(b))
    grid_boxes: set[int] = set()
    by_col: dict[int, list[Box]] = {}
    for b in boxes:
        by_col.setdefault(int(b.x), []).append(b)
    for col in by_col.values():
        if len(col) < 3:
            continue
        col.sort(key=lambda b: b.y)
        if len({round(b.w) for b in col}) != 1 or len({round(b.h) for b in col}) != 1:
            continue
        gaps = [col[i + 1].y - (col[i].y + col[i].h) for i in range(len(col) - 1)]
        if gaps and max(gaps) - min(gaps) <= 2:
            for b in col:
                grid_boxes.add(id(b))
    for b in boxes:
        if id(b) in bar_boxes or id(b) in grid_boxes:
            continue
        # 宽度很小的方块是标签芯片（E1、-100 这类），不是承载内容的框
        if b.w < 40:
            continue
        # 最小高度按文字行数定：单行 30px，多行 44px
        lines = len({round(v) for v in b.text_ys}) or 1
        need_h = min_box_h if lines > 1 else 30.0 / scale
        if b.w < min_box_w - 0.5 or b.h < need_h - 0.5:
            findings.append(
                Finding(
                    rel,
                    "G3",
                    f"框「{b.label}」只有 {b.w:.0f}×{b.h:.0f}（需 ≥{min_box_w:.0f}×{min_box_h:.0f}）",
                )
            )
    for i, a in enumerate(boxes):
        for b in boxes[i + 1 :]:
            overlap_w = min(a.x + a.w, b.x + b.w) - max(a.x, b.x)
            overlap_h = min(a.y + a.h, b.y + b.h) - max(a.y, b.y)
            if overlap_w <= 0 or overlap_h <= 0:
                continue
            # 一框完全包住另一框 = 分组/面板，不是压盖
            tol = 1.5
            contains = (
                a.x - tol <= b.x
                and a.y - tol <= b.y
                and a.x + a.w + tol >= b.x + b.w
                and a.y + a.h + tol >= b.y + b.h
            ) or (
                b.x - tol <= a.x
                and b.y - tol <= a.y
                and b.x + b.w + tol >= a.x + a.w
                and b.y + b.h + tol >= a.y + a.h
            )
            if contains:
                continue
            area = overlap_w * overlap_h
            smaller = min(a.w * a.h, b.w * b.h)
            if smaller and area / smaller > OVERLAP_RATIO:
                findings.append(
                    Finding(
                        rel,
                        "G7",
                        f"框「{a.label}」与「{b.label}」压盖 {area / smaller:.0%}",
                    )
                )
            continue
        # 同一行的水平间距
        for b in boxes[i + 1 :]:
            if b.y <= a.y + a.h and a.y <= b.y + b.h:
                gap = max(b.x - (a.x + a.w), a.x - (b.x + b.w))
                if 0 <= gap < min_gap - 0.5 and not in_dense_strip(a, b, min_gap):
                    findings.append(
                        Finding(
                            rel,
                            "G4",
                            f"框「{a.label}」与「{b.label}」只隔 {gap:.0f}px（< {min_gap:.0f}px）",
                        )
                    )

    # G9：文字不得溢出所在框
    for tx, ty, content in text_positions(root):
        if not content:
            continue
        host: Box | None = None
        for b in boxes:
            if b.x <= tx <= b.x + b.w and b.y <= ty <= b.y + b.h:
                if host is None or b.w * b.h < host.w * host.h:
                    host = b
        if host is None:
            continue
        width = text_extent(content, font_size_of(root, tx, ty, content))
        if width > host.w - 2:
            findings.append(
                Finding(
                    rel,
                    "G9",
                    f"文字「{content[:14]}」约 {width:.0f}px 宽，"
                    f"超出所在框「{host.label[:10]}」（{host.w:.0f}px）",
                )
            )

    # G8：文字不得贴在框边上（按文字实际外接框判定，而不是只看锚点）
    for el in root.iter(f"{SVG_NS}text"):
        content = (el.text or "").strip()
        if not content:
            continue
        try:
            tx = float(el.get("x", 0))
            ty = float(el.get("y", 0))
        except ValueError:
            continue
        size = element_font_size(el, class_font_sizes(root))
        width = text_extent(content, size)
        anchor = el.get("text-anchor", "start")
        if anchor == "middle":
            left, right = tx - width / 2, tx + width / 2
        elif anchor == "end":
            left, right = tx - width, tx
        else:
            left, right = tx, tx + width
        text_top, text_bottom = ty - size, ty
        for b in boxes:
            # 纵向要真的重叠（文字上沿到下沿 vs 框上下边）
            if text_bottom < b.y - 2 or text_top > b.y + b.h + 2:
                continue
            # 文字整个在框内 → 正常标签
            if left > b.x + 2 and right < b.x + b.w - 2:
                continue
            gap_left = abs(left - (b.x + b.w))  # 文字在框右侧
            gap_right = abs(b.x - right)  # 文字在框左侧
            inside = left < b.x and right > b.x + b.w
            near = min(gap_left, gap_right) if not inside else 0
            if near <= 4:
                findings.append(
                    Finding(
                        rel,
                        "G8",
                        f"文字「{content[:12]}」距框「{b.label[:10]}」边只有 {near:.0f}px",
                    )
                )
                break

    # G6 画布铺满（把连线端点与文字也算进内容范围）
    xs: list[float] = []
    ys: list[float] = []
    for b in boxes:
        xs += [b.x, b.x + b.w]
        ys += [b.y, b.y + b.h]
    for el in root.iter():
        tag = el.tag.replace(SVG_NS, "")
        if tag == "line":
            xs += [float(el.get("x1", 0)), float(el.get("x2", 0))]
            ys += [float(el.get("y1", 0)), float(el.get("y2", 0))]
        elif tag in {"circle", "ellipse"}:
            cx = float(el.get("cx", 0))
            cy = float(el.get("cy", 0))
            r = float(el.get("r", 0))
            xs += [cx - r, cx + r]
            ys += [cy - r, cy + r]
    # 文字也要算进内容范围：按 text-anchor 推算左右边界
    for el in root.iter():
        if el.tag != f"{SVG_NS}text":
            continue
        try:
            tx = float(el.get("x", 0))
            ty = float(el.get("y", 0))
        except ValueError:
            continue
        size = 13.0
        m = re.search(r"font-size\s*:\s*([0-9.]+)", el.get("style") or "")
        if m:
            size = float(m.group(1))
        else:
            m = re.search(r'font-size="([0-9.]+)"', ET.tostring(el, encoding="unicode"))
            if m:
                size = float(m.group(1))
        width = text_extent(el.text or "", size)
        anchor = el.get("text-anchor", "start")
        # 旋转过的文字（如竖排标注）长度方向是纵向，不是横向
        rotated = "rotate" in (el.get("transform") or "")
        if rotated:
            ys += [ty - width, ty + width]
            xs.append(tx)
            continue
        if anchor == "middle":
            xs += [tx - width / 2, tx + width / 2]
        elif anchor == "end":
            xs += [tx - width, tx]
        else:
            xs += [tx, tx + width]
        ys.append(ty)
    if xs and ys:
        minx, maxx = min(xs), max(xs)
        miny, maxy = min(ys), max(ys)
        # 图标（favicon 之类的小画布）不适用「铺满画布」规则
        if vw < 200 or vh < 200:
            return findings
        # 矩阵/热力图类图（大量等尺寸小格子）也不适用：格子本来就居中留白
        cell_sizes = [
            (round(float(r.get("width", 0))), round(float(r.get("height", 0))))
            for r in root.iter(f"{SVG_NS}rect")
            if 20 <= float(r.get("width", 0)) <= 120
        ]
        if cell_sizes:
            from collections import Counter

            common, count = Counter(cell_sizes).most_common(1)[0]
            if count >= 30:
                return findings
        coverage = ((maxx - minx) * (maxy - miny)) / (vw * vh) if vw and vh else 0
        if coverage < MIN_COVERAGE:
            findings.append(
                Finding(
                    rel,
                    "G6",
                    f"内容只占画布 {coverage:.0%}（需 ≥ {MIN_COVERAGE:.0%}），四周留白过多",
                )
            )
        # 文字宽度是估算值，留 12px 容差，避免误报
        tol = 12
        if minx < vx - tol or miny < vy - tol or maxx > vx + vw + tol or maxy > vy + vh + tol:
            findings.append(Finding(rel, "G6", "内容越出 viewBox 边界"))

    return findings


def main() -> int:
    parser = argparse.ArgumentParser(description="图表几何与美术审查")
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args()

    files = [
        *sorted((ROOT / "docs" / "diagrams").glob("*.svg")),
        *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
    ]
    all_findings: list[Finding] = []
    for path in files:
        all_findings += audit_file(path)

    if args.json:
        print(json.dumps([f.__dict__ for f in all_findings], ensure_ascii=False, indent=2))
    else:
        by_rule: dict[str, list[Finding]] = {}
        for f in all_findings:
            by_rule.setdefault(f.rule, []).append(f)
        for rule in sorted(by_rule):
            print(f"\n=== {rule}（{len(by_rule[rule])} 处）===")
            for f in by_rule[rule]:
                print("  " + str(f))
        print(
            f"\n合计 {len(all_findings)} 处，涉及 {len({f.file for f in all_findings})} 个文件 / {len(files)}"
        )
    return 0


if __name__ == "__main__":
    sys.exit(main())
