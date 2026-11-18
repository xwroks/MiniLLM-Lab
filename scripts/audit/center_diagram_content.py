"""把外部图表的内容水平平移，使内容框在画布内居中。

判定与安全：
- 偏移量按「内容框（rect + text）」算 —— path / line 是连接线，跟着框走，
  不拿它们定中心（否则装饰性弧线会把中心拉偏）。
- 平移后用**全部图元**（含 path 的 M/L 坐标）复核，一旦有元素出界就放弃，
  不留半成品。
- 偏移小于 8% 的不动：那种量级肉眼几乎看不出来，改动的风险大于收益。
"""

from __future__ import annotations

import pathlib
import re
import sys
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
DIAGRAMS = ROOT / "docs" / "diagrams"
SVG = "{http://www.w3.org/2000/svg}"
THRESHOLD = 0.08
PAD = 8.0
MARK = 'data-center-fix="1"'


def _nums(el: ET.Element, tag: str) -> list[float]:
    out: list[float] = []
    try:
        if tag == "rect":
            x = float(el.get("x", 0))
            out += [x, x + float(el.get("width", 0))]
        elif tag == "text":
            out.append(float(el.get("x", 0)))
        elif tag == "line":
            out += [float(el.get("x1", 0)), float(el.get("x2", 0))]
        elif tag in ("circle", "ellipse"):
            cx = float(el.get("cx", 0))
            r = float(el.get("r", 0))
            out += [cx - r, cx + r]
        elif tag == "path":
            for mm in re.finditer(r"[ML]\s*(-?[0-9.]+)[ ,]+(-?[0-9.]+)", el.get("d", "") or ""):
                out.append(float(mm.group(1)))
        elif tag in ("polyline", "polygon"):
            pts = el.get("points", "") or ""
            vs = [float(n) for n in re.findall(r"-?[0-9]+(?:\.[0-9]+)?", pts)]
            out += vs[0::2]
    except ValueError:
        return []
    return out


def box_bounds(root: ET.Element, vw: float, vh: float) -> tuple[float, float] | None:
    """内容框边界：只看 rect 与 text。"""
    xs: list[float] = []
    for el in root.iter():
        tag = el.tag.replace(SVG, "")
        if tag not in ("rect", "text"):
            continue
        if tag == "rect":
            try:
                w = float(el.get("width", 0))
                h = float(el.get("height", 0))
            except ValueError:
                continue
            if w >= vw * 0.9 and h >= vh * 0.9:
                continue  # 背景
        xs += [v for v in _nums(el, tag) if v is not None]
    if not xs:
        return None
    return min(xs), max(xs)


def all_bounds(root: ET.Element, vw: float, vh: float) -> tuple[float, float] | None:
    xs: list[float] = []
    for el in root.iter():
        tag = el.tag.replace(SVG, "")
        if tag not in ("rect", "text", "line", "circle", "ellipse", "path", "polyline", "polygon"):
            continue
        if tag == "rect":
            try:
                w = float(el.get("width", 0))
                h = float(el.get("height", 0))
            except ValueError:
                continue
            if w >= vw * 0.9 and h >= vh * 0.9:
                continue
        xs += _nums(el, tag)
    if not xs:
        return None
    return min(xs), max(xs)


def is_bg(open_tag: str, vw: float, vh: float) -> bool:
    wm = re.search(r'(?<![-\w])width="([\d.]+)"', open_tag)
    hm = re.search(r'(?<![-\w])height="([\d.]+)"', open_tag)
    if not (wm and hm):
        return False
    return float(wm.group(1)) >= vw * 0.9 and float(hm.group(1)) >= vh * 0.9


def main() -> int:
    done = 0
    for path in sorted(DIAGRAMS.glob("*.svg")):
        text = path.read_text(encoding="utf-8")
        if MARK in text:
            continue
        m = re.match(r"<svg\b[^>]*>", text)
        if not m:
            continue
        open_tag = m.group(0)
        vb = re.search(r'viewBox="([^"]+)"', open_tag)
        if not vb:
            continue
        parts = [float(v) for v in re.split(r"[ ,]+", vb.group(1).strip()) if v]
        if len(parts) != 4:
            continue
        vx, vy, vw, vh = parts

        try:
            root = ET.fromstring(text)
        except Exception:
            continue
        bb = box_bounds(root, vw, vh)
        ab = all_bounds(root, vw, vh)
        if not bb or not ab:
            continue

        dx = (vx + vw / 2) - (bb[0] + bb[1]) / 2
        if abs(dx) / vw < THRESHOLD:
            continue
        # 用全部图元复核：平移后不能出界
        lo, hi = ab
        if lo + dx < vx + PAD or hi + dx > vx + vw - PAD:
            print(f"  - {path.name}: 平移 {dx:+.0f} 会让图元出界（{lo:.0f}..{hi:.0f}），跳过")
            continue

        body = text[m.end() :]
        end = body.rfind("</svg>")
        if end < 0:
            continue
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
        new_tag = open_tag.replace("<svg", f"<svg {MARK}", 1)
        new_text = new_tag + new_inner + "</svg>" + body[end + len("</svg>") :]
        try:
            ET.fromstring(new_text)
        except Exception:
            print(f"  - {path.name}: XML 校验失败，跳过")
            continue
        path.write_text(new_text, encoding="utf-8")
        done += 1
        print(f"  ✓ {path.name:34} dx={dx:+.0f}")

    print(f"\n居中 {done} 张")
    return 0


if __name__ == "__main__":
    sys.exit(main())
