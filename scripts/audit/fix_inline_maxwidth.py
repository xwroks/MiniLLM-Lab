"""修正内联图的 max-width 位置：只加在 <svg> 开标签上，并清掉内部误加。

上一版脚本用 `svg.replace('style="', ...)` 改到了 SVG 内部第一个带 style 的
元素（`<rect style="animation-delay…">`），max-width 对 rect 无效但属于脏数据。
这里重做：
1. 开标签 → 写入统一的 max-width（viewBox 宽 × 1.35）；
2. SVG 内部 → 删掉所有 `max-width:…px` 片段。
"""

from __future__ import annotations

import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v1" / "content"
SCALE = 1.35
MIN_VB = 200


def fix_svg(svg: str) -> str:
    m = re.match(r"<svg\b[^>]*>", svg)
    if not m:
        return svg
    open_tag = m.group(0)
    body = svg[m.end() :]

    vb = re.search(r'viewBox="0 0 ([\d.]+)', open_tag)
    if not vb or float(vb.group(1)) < MIN_VB:
        # 图标：内部若有误加也要清掉
        body = re.sub(r";?\s*max-width:\s*[\d.]+px", "", body)
        return open_tag + body

    target = round(float(vb.group(1)) * SCALE)

    # 1) 开标签：去掉旧 max-width，再写新的（合并进已有 style）
    new_tag = re.sub(r";?\s*max-width:\s*[\d.]+px", "", open_tag)
    new_tag = re.sub(r'style="\s*;"?', "", new_tag)
    new_tag = re.sub(r'style="\s*"', "", new_tag)
    if 'style="' in new_tag:
        new_tag = new_tag.replace('style="', f'style="max-width:{target}px;', 1)
    else:
        new_tag = new_tag.replace("<svg", f'<svg style="max-width:{target}px"', 1)
    new_tag = re.sub(r"\s{2,}", " ", new_tag)

    # 2) 内部：清掉误加的 max-width
    body = re.sub(r";?\s*max-width:\s*[\d.]+px", "", body)
    body = re.sub(r'style="\s*"', "", body)
    return new_tag + body


def main() -> int:
    changed = 0
    for page in sorted(CONTENT.glob("*.md")):
        text = page.read_text(encoding="utf-8")
        original = text
        text = re.sub(r"<svg\b[^>]*>.*?</svg>", lambda m: fix_svg(m.group(0)), text, flags=re.S)
        if text != original:
            page.write_text(text, encoding="utf-8")
            changed += 1
    print(f"修正 {changed} 个章节文件")
    return 0


if __name__ == "__main__":
    sys.exit(main())
