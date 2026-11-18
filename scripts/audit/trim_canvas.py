"""裁掉图表下方多余的空白：viewBox 高度收紧到内容底部 + 边距。

很多图的内容只占画布上半部分，下面留 30%~50% 空白，图片插进正文后
整张图显得"缩在上边、下面空着"。这里按真实内容范围收紧画布高度。
"""

from __future__ import annotations

import re
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SVG = "{http://www.w3.org/2000/svg}"
ET.register_namespace("", "http://www.w3.org/2000/svg")

MARGIN = 28
MIN_SAVE = 40  # 底部空白超过这个值才裁


def text_extent(content: str, size: float) -> float:
    return sum(size * (1.0 if ord(c) > 0x2E80 else 0.55) for c in content)


def class_sizes(root: ET.Element) -> dict[str, float]:
    sizes: dict[str, float] = {}
    for style in root.iter(f"{SVG}style"):
        for m in re.finditer(r"\.([\w-]+)\s*\{([^}]*)\}", style.text or ""):
            s = re.search(r"font-size\s*:\s*([0-9.]+)", m.group(2))
            if s:
                sizes[m.group(1)] = float(s.group(1))
    return sizes


def bottom_of(root: ET.Element) -> float:
    sizes = class_sizes(root)
    ys: list[float] = []
    for el in root.iter():
        tag = el.tag.replace(SVG, "")
        if tag == "rect":
            w = float(el.get("width", 0))
            h = float(el.get("height", 0))
            # 整幅背景不参与
            vb = root.get("viewBox", "")
            if vb:
                parts = [float(v) for v in re.split(r"[ ,]+", vb.strip()) if v]
                if len(parts) == 4 and w >= parts[2] * 0.95 and h >= parts[3] * 0.95:
                    continue
            ys.append(float(el.get("y", 0)) + h)
        elif tag in {"line", "path", "polyline", "polygon"}:
            if tag == "line":
                ys.append(max(float(el.get("y1", 0)), float(el.get("y2", 0))))
                continue
            d = el.get("d", "") or el.get("points", "") or ""
            nums = [float(n) for n in re.findall(r"-?[0-9]+(?:\.[0-9]+)?", d)]
            if nums:
                ys.append(max(nums[1::2]) if len(nums) > 1 else 0)
        elif tag == "circle":
            ys.append(float(el.get("cy", 0)) + float(el.get("r", 0)))
        elif tag == "text":
            try:
                y = float(el.get("y", 0))
            except ValueError:
                continue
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
                    if cls in sizes:
                        size = sizes[cls]
                        break
            size = size or 13.0
            # 多行文字（tspan）另算
            ys.append(y + size * 0.35)
            for tspan in el:
                if tspan.tag == f"{SVG}tspan" and tspan.get("y"):
                    ys.append(float(tspan.get("y")) + size * 0.35)
    return max(ys) if ys else 0.0


def trim(path: Path, apply: bool) -> str | None:
    text = path.read_text(encoding="utf-8")
    root = ET.fromstring(text)
    vb = root.get("viewBox")
    if not vb:
        return None
    vx, vy, vw, vh = [float(v) for v in re.split(r"[ ,]+", vb.strip()) if v]
    if vw < 200 or vh < 200:
        return None
    bottom = bottom_of(root)
    if bottom <= 0:
        return None
    new_h = bottom + MARGIN
    if vh - new_h < MIN_SAVE:
        return None
    if new_h < vh:
        msg = f"{path.name}: 画布高 {vh:g} → {new_h:.0f}（省 {(vh - new_h) / vh:.0%} 空白）"
        if apply:
            text = text.replace(vb, f"0 0 {vw:g} {new_h:.0f}", 1)
            # 背景矩形同步
            text = re.sub(
                r'(<rect width="[\d.]+" height=")[\d.]+(")',
                lambda m: f"{m.group(1)}{new_h:.0f}{m.group(2)}",
                text,
                count=1,
            )
            path.write_text(text, encoding="utf-8")
            ET.fromstring(text)
        return msg
    return None


def main() -> int:
    apply = "--apply" in sys.argv
    files = sorted((ROOT / "docs" / "diagrams").glob("*.svg"))
    files += sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg"))
    n = 0
    for path in files:
        try:
            msg = trim(path, apply)
        except Exception as exc:  # noqa: BLE001
            print(f"! {path.name}: {exc}", file=sys.stderr)
            continue
        if msg:
            n += 1
            print(msg)
    print(f"\n合计 {n} 张" + ("（已写回）" if apply else "（仅报告，加 --apply 生效）"))
    return 0


if __name__ == "__main__":
    sys.exit(main())
