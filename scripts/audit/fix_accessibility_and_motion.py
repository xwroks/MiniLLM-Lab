"""补齐图集的无障碍名，并清掉两处遗留的循环动效。

1. F5：38 张图缺 role="img" / aria-label —— 从图内标题文字推导 aria-label。
2. F13：
   - matrix-transform.svg 的 SMIL 形变循环（repeatCount="indefinite"）→ 改静态；
   - transformer-overview.svg 的 diagramFlow / diagramPulse 循环 → 移除，
     连接线改为静态虚线（与其它图一致）。
"""

from __future__ import annotations

import pathlib
import re
import sys
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
SVG = "{http://www.w3.org/2000/svg}"
DIAGRAMS = ROOT / "docs" / "diagrams"

ET.register_namespace("", "http://www.w3.org/2000/svg")


def figure_title(root: ET.Element) -> str:
    """取图内最像标题的那段文字：字号最大、且居中或靠上。"""
    best: tuple[float, float, str] | None = None
    for t in root.iter(f"{SVG}text"):
        content = (t.text or "").strip()
        if not content:
            continue
        size = 13.0
        style = t.get("style") or ""
        cls = t.get("class") or ""
        m = re.search(r"font-size\s*:\s*([0-9.]+)", style)
        if m:
            size = float(m.group(1))
        elif cls == "title":
            size = 20.0
        try:
            y = float(t.get("y", 0))
        except ValueError:
            continue
        if size < 15:
            continue
        key = (size, -y)
        if best is None or key > (best[0], best[1]):
            best = (size, y, content)
    if best:
        return best[2]
    # 退而求其次：第一个非空文字
    for t in root.iter(f"{SVG}text"):
        content = (t.text or "").strip()
        if content:
            return content
    return ""


def add_accessible_name(path: pathlib.Path) -> str | None:
    text = path.read_text(encoding="utf-8")
    if 'role="img"' in text and "aria-label" in text:
        return None
    root = ET.fromstring(text)
    title = figure_title(root)
    if not title:
        return None
    label = title.replace("&", "&amp;").replace("<", "&lt;").replace('"', "&quot;")

    # 根元素补 role / aria-label
    m = re.search(r"<svg\b[^>]*>", text)
    assert m, f"{path.name}: 找不到 <svg> 开标签"
    tag = m.group(0)
    new_tag = tag
    if "role=" not in new_tag:
        new_tag = new_tag.replace("<svg", '<svg role="img"', 1)
    if "aria-label=" not in new_tag:
        new_tag = new_tag[:-1].rstrip() + f' aria-label="{label}">'
    text = text[: m.start()] + new_tag + text[m.end() :]

    # 补 <title>（与 aria-label 同文）
    if "<title>" not in text:
        text = text.replace(new_tag, new_tag + f"\n  <title>{label}</title>", 1)
    path.write_text(text, encoding="utf-8")
    return label


def fix_matrix_transform(path: pathlib.Path) -> bool:
    text = path.read_text(encoding="utf-8")
    if "repeatCount" not in text:
        return False
    # 删除 SMIL 形变动画元素
    text = re.sub(r"<animate\b[^>]*/>", "", text)
    # 多边形改为静态落位
    text = re.sub(
        r'<polygon([^>]*?)\s+points="([^"]*)"([^>]*?)/>',
        lambda m: (
            f'<polygon{m.group(1)} points="360,240 600,240 600,180 360,180"{m.group(3)}/>'
            if 'points="' in m.group(0)
            else m.group(0)
        ),
        text,
    )
    if "data-static" not in text:
        text = text.replace("<svg ", '<svg data-static="true" ', 1)
    path.write_text(text, encoding="utf-8")
    return True


def fix_transformer_overview(path: pathlib.Path) -> bool:
    text = path.read_text(encoding="utf-8")
    changed = False
    for name in ("diagramFlow", "diagramPulse"):
        pattern = re.compile(rf"[^{{}}]*\banimation\s*:\s*{name}[^;{{}}]*[;}}]?\s*")
        new_text, n = pattern.subn("", text)
        if n:
            text = new_text
            changed = True
    if changed:
        path.write_text(text, encoding="utf-8")
    return changed


def main() -> int:
    added = 0
    for path in sorted(DIAGRAMS.glob("*.svg")):
        label = add_accessible_name(path)
        if label:
            added += 1
    print(f"补齐无障碍名：{added} 张")

    if fix_matrix_transform(DIAGRAMS / "matrix-transform.svg"):
        print("matrix-transform：SMIL 形变已移除")
    if fix_transformer_overview(DIAGRAMS / "transformer-overview.svg"):
        print("transformer-overview：循环动效已移除")

    # 校验 XML
    bad = []
    for path in sorted(DIAGRAMS.glob("*.svg")):
        try:
            ET.parse(path)
        except Exception as exc:  # noqa: BLE001
            bad.append((path.name, str(exc)[:60]))
    if bad:
        for name, err in bad:
            print(f"XML 解析失败：{name} {err}", file=sys.stderr)
        return 1
    print("全部图 XML 合法")
    return 0


if __name__ == "__main__":
    sys.exit(main())
