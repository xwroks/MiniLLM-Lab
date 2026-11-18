"""检查方框尺寸是否与其文字内容相称（先方框，后箭头）。

一个框如果文字只占中间一小条、四周空很大，那它在视觉上就"撑得太开"，
读者会觉得这个框被拉长了；如果框比文字还小，文字就挤。

判定（对每个带文字的 rect）：
- 文字实际占用的宽 × 高，与框的宽 × 高比较；
- 框的空白占比过高（> 45%）→ 框撑得太大；
- 框比文字还窄（文字宽 > 框宽 - 8）→ 框太小。

这里用的是与几何审查器一致的字号估算。
"""

from __future__ import annotations

import re
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SVG = "{http://www.w3.org/2000/svg}"
MAX_WASTE = 0.45
TIGHT = 8.0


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


def element_size(el: ET.Element, sizes: dict[str, float]) -> float:
    m = re.search(r"font-size\s*:\s*([0-9.]+)", el.get("style") or "")
    if m:
        return float(m.group(1))
    m = re.search(r'font-size="([0-9.]+)"', ET.tostring(el, encoding="unicode"))
    if m:
        return float(m.group(1))
    for c in (el.get("class") or "").split():
        if c in sizes:
            return sizes[c]
    return 13.0


def audit(root: ET.Element, vw: float, vh: float) -> list[str]:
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
    if not rects:
        return []

    # 收集每个 text 的外接框
    texts: list[tuple[float, float, float, float, str]] = []
    for el in root.iter(f"{SVG}text"):
        content = (el.text or "").strip()
        if not content:
            continue
        try:
            x = float(el.get("x", 0))
            y = float(el.get("y", 0))
        except ValueError:
            continue
        size = element_size(el, sizes)
        width = text_extent(content, size)
        anchor = el.get("text-anchor", "start")
        if anchor == "middle":
            left = x - width / 2
        elif anchor == "end":
            left = x - width
        else:
            left = x
        texts.append((left, y - size, width, size, content))

    out: list[str] = []
    for rx, ry, rw, rh in rects:
        inside = [
            t
            for t in texts
            if rx - 1 <= t[0]
            and t[0] + t[2] <= rx + rw + 1
            and ry - 1 <= t[1]
            and t[1] + t[3] <= ry + rh + 1
        ]
        if not inside:
            continue
        tw = max(t[0] + t[2] for t in inside) - min(t[0] for t in inside)
        th = max(t[1] + t[3] for t in inside) - min(t[1] for t in inside)
        if tw <= 0 or th <= 0:
            continue
        # 框的空白占比（按面积）
        waste = 1 - (tw * th) / (rw * rh)
        label = inside[0][4][:14]
        if waste > MAX_WASTE and rw > 120 and th < rh * 0.6:
            out.append(
                f"框({rx:.0f},{ry:.0f}) {rw:.0f}×{rh:.0f} 文字仅 {tw:.0f}×{th:.0f}，"
                f"空白 {waste * 100:.0f}%（文字「{label}」）"
            )
        if tw > rw - TIGHT:
            out.append(f"框({rx:.0f},{ry:.0f}) 宽 {rw:.0f} < 文字宽 {tw:.0f}（文字「{label}」）")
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
            for i in issues[:8]:
                print("   " + i)
    print(f"\n共 {total} 处框尺寸问题 / {len(files)} 个文件")
    return 0


if __name__ == "__main__":
    sys.exit(main())
