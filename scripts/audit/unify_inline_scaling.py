"""统一章节内联图表的显示比例，并让所有图在页面中居中。

现状问题：
1. 内联 `<svg>` 的 viewBox 宽度有三种（450 / 650 / 750），而它们都会撑满
   正文容器（约 1024px），于是被放大 1.37× / 1.58× / 2.28× ——
   同一章里不同图的「框和字」大小差了一倍多，看起来不像一套图。
2. `.figure > svg` 没有 `display:block` / `margin:auto`，一旦限了宽度
   就靠左，不再居中。

做法：
- 给每个内容图设 `max-width = viewBox 宽 × 1.35`，让所有图的元素
  显示尺寸一致（统一放大 1.35 倍），宽度按内容需要自然不同；
- CSS 里补 `display:block; margin:0 auto`，让限宽后的图居中。
"""

from __future__ import annotations

import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v1" / "content"
CSS = ROOT / "docs" / "v1" / "diagram-anim.css"

SCALE = 1.35
MIN_VB = 200  # viewBox 宽 < 200 的是行内图标，不动


def main() -> int:
    changed = 0
    for page in sorted(CONTENT.glob("*.md")):
        text = page.read_text(encoding="utf-8")
        original = text

        def repl(m: re.Match[str]) -> str:
            svg = m.group(0)
            vb = re.search(r'viewBox="0 0 ([\d.]+) ([\d.]+)"', svg)
            if not vb:
                return svg
            vw = float(vb.group(1))
            if vw < MIN_VB:
                return svg  # 行内图标
            target = round(vw * SCALE)
            # 去掉已有的 max-width 样式，再写统一的
            svg = re.sub(r";?\s*max-width:\s*[\d.]+px", "", svg, count=1)
            svg = re.sub(r'style="\s*"', "", svg, count=1)
            if 'style="' in svg:
                svg = svg.replace('style="', f'style="max-width:{target}px;', 1)
            else:
                svg = svg.replace("<svg", f'<svg style="max-width:{target}px"', 1)
            return svg

        text = re.sub(r"<svg[^>]*>.*?</svg>", repl, text, flags=re.S)
        if text != original:
            page.write_text(text, encoding="utf-8")
            changed += 1
            print(f"  ✓ {page.name}")

    # CSS：限宽后居中
    css = CSS.read_text(encoding="utf-8")
    old = """.figure > svg {
  shape-rendering: geometricPrecision;
  max-width: 100%;
  height: auto;
}"""
    new = """.figure > svg {
  display: block;
  margin: 0 auto; /* 限宽后仍居中，不靠左 */
  shape-rendering: geometricPrecision;
  max-width: 100%;
  height: auto;
}"""
    assert css.count(old) == 1, "CSS 规则未命中"
    CSS.write_text(css.replace(old, new, 1), encoding="utf-8")

    print(f"\n改了 {changed} 个章节文件；CSS 已补 display/margin")
    return 0


if __name__ == "__main__":
    sys.exit(main())
