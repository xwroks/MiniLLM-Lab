"""修复「fill 表现属性被 CSS 类覆盖」的系统性问题。

SVG 里 CSS 类规则的优先级高于 fill 表现属性，所以
    <text class="note" fill="#ef4444">
实际渲染出来是 .note 定义的灰色，作者想表达的强调色全部失效 ——
红/蓝/绿这些颜色承载的信息编码就丢了。

做法：把这类元素上的 fill="X" 改写成 style="fill:X"（inline style 优先级最高）。
"""

from __future__ import annotations

import pathlib
import re
import sys
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
TAG_RE = re.compile(r"<(text|rect|circle|tspan)\b[^>]*>")


def class_fills(text: str) -> dict[str, str]:
    fills: dict[str, str] = {}
    for m in re.finditer(r"\.([\w-]+)\s*\{([^}]*)\}", text):
        f = re.search(r"fill\s*:\s*([^;}\s]+)", m.group(2))
        if f:
            fills[m.group(1)] = f.group(1).lower()
    return fills


def fix(path: pathlib.Path) -> tuple[int, list[str]]:
    text = path.read_text(encoding="utf-8")
    fills = class_fills(text)
    if not fills:
        return 0, []

    notes: list[str] = []

    def repl(m: re.Match[str]) -> str:
        tag = m.group(0)
        fm = re.search(r'\sfill="([^"]+)"', tag)
        cm = re.search(r'\sclass="([^"]+)"', tag)
        if not fm or not cm:
            return tag
        wants = fm.group(1).strip().lower()
        # class 实际生效的颜色
        for c in cm.group(1).split():
            if c not in fills:
                continue
            if fills[c] == wants:
                return tag
            # 已有 inline fill 就不动
            sm = re.search(r'\sstyle="([^"]*)"', tag)
            if sm and re.search(r"fill\s*:", sm.group(1)):
                return tag
            if sm:
                new_tag = tag.replace(
                    f'style="{sm.group(1)}"', f'style="{sm.group(1)};fill:{fm.group(1)}"', 1
                )
            else:
                new_tag = tag.replace('fill="', 'style="fill:', 1)
                # style="fill:#xxx" 需要补分号与结尾引号位置正确
                new_tag = re.sub(r'style="fill:([^"]+)"', r'style="fill:\1"', new_tag)
            new_tag = re.sub(r'\sfill="[^"]+"', "", new_tag, count=1)
            notes.append(f"{path.name}: {tag[:60]} → {fm.group(1)}")
            return new_tag
        return tag

    new_text = TAG_RE.sub(repl, text)
    if new_text != text:
        path.write_text(new_text, encoding="utf-8")
        ET.fromstring(new_text)
    return len(notes), notes


def main() -> int:
    total = 0
    for path in sorted((ROOT / "docs" / "diagrams").glob("*.svg")) + sorted(
        (ROOT / "docs" / "build" / "diagrams").glob("*.svg")
    ):
        try:
            n, notes = fix(path)
        except Exception as exc:  # noqa: BLE001
            print(f"! {path.name}: {exc}", file=sys.stderr)
            continue
        total += n
    print(f"修复 {total} 处被类样式覆盖的 fill")
    return 0


if __name__ == "__main__":
    sys.exit(main())
