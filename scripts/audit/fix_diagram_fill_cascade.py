"""把 SVG 中会被样式表覆盖的 fill 表现属性改为内联 style。

SVG 表现属性（presentation attribute）的优先级低于任何 CSS 规则：
``class="note" fill="#B45309"`` 在 ``.note{fill:#4B5563}`` 存在时会渲染成灰色。
本脚本把冲突元素的 ``fill="..."`` 换成 ``style="fill:..."``（内联样式优先级最高），
其余类样式（字号、字重等）仍由 class 提供。

用法：
    python scripts/audit/fix_diagram_fill_cascade.py            # 只报告
    python scripts/audit/fix_diagram_fill_cascade.py --apply     # 就地修复
"""

from __future__ import annotations

import argparse
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SVG_ROOTS = (ROOT / "docs" / "diagrams", ROOT / "docs" / "v1" / "assets")
SVG_FILES = sorted(p for root in SVG_ROOTS for p in root.glob("*.svg"))

CLASS_RULE_RE = re.compile(r"\.([A-Za-z_][\w-]*)\s*\{([^}]*)\}")
ELEMENT_RE = re.compile(r"<(?!style|/)([a-zA-Z][\w:-]*)([^>]*?)fill=\"([^\"]+)\"([^>]*?)>")


def class_fills(css: str) -> dict[str, str]:
    fills: dict[str, str] = {}
    for match in CLASS_RULE_RE.finditer(css):
        prop = re.search(r"fill\s*:\s*([^;}]+)", match.group(2))
        if prop:
            fills[match.group(1)] = prop.group(1).strip()
    return fills


def scan(text: str) -> list[tuple[int, str, str, str]]:
    """返回 (起始位置, 类名, 样式表 fill, 属性 fill) 列表。"""
    css_match = re.search(r"<style>(.*?)</style>", text, re.S)
    if not css_match:
        return []
    fills = class_fills(css_match.group(1))
    conflicts: list[tuple[int, str, str, str]] = []
    for element in ELEMENT_RE.finditer(text):
        attrs = element.group(2) + element.group(4)
        class_match = re.search(r'class="([^"]+)"', attrs)
        if not class_match:
            continue
        attr_fill = element.group(3)
        for name in class_match.group(1).split():
            css_fill = fills.get(name)
            if css_fill and css_fill.lower() != attr_fill.lower():
                conflicts.append((element.start(), name, css_fill, attr_fill))
                break
    return conflicts


def fix(text: str) -> tuple[str, int]:
    css_match = re.search(r"<style>(.*?)</style>", text, re.S)
    if not css_match:
        return text, 0
    fills = class_fills(css_match.group(1))
    out: list[str] = []
    cursor = 0
    changed = 0
    for element in ELEMENT_RE.finditer(text):
        attrs = element.group(2) + element.group(4)
        class_match = re.search(r'class="([^"]+)"', attrs)
        if not class_match:
            continue
        attr_fill = element.group(3)
        names = class_match.group(1).split()
        conflicting = next(
            (
                name
                for name in names
                if fills.get(name) and fills[name].lower() != attr_fill.lower()
            ),
            None,
        )
        if conflicting is None:
            continue
        out.append(text[cursor : element.start()])
        whole = element.group(0)
        # 用内联 style 覆盖 fill，保留其余属性与 class
        existing = re.search(r'style="([^"]*)"', whole)
        if existing:
            merged = existing.group(1).rstrip(";") + f";fill:{attr_fill}"
            new_whole = whole.replace(existing.group(0), f'style="{merged}"', 1).replace(
                f'fill="{attr_fill}"', "", 1
            )
        else:
            new_whole = whole.replace(f'fill="{attr_fill}"', f'style="fill:{attr_fill}"', 1)
        out.append(new_whole)
        cursor = element.end()
        changed += 1
    out.append(text[cursor:])
    return "".join(out), changed


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--apply", action="store_true", help="就地改写文件")
    args = parser.parse_args()

    total = 0
    for path in SVG_FILES:
        raw = path.read_bytes()
        text = raw.decode("utf-8")
        conflicts = scan(text)
        if not conflicts:
            continue
        total += len(conflicts)
        print(f"{path.relative_to(ROOT)}: {len(conflicts)} 处")
        for _, name, css_fill, attr_fill in conflicts:
            print(f"    class={name} 样式表 fill={css_fill} → 属性 fill={attr_fill}")
        if args.apply:
            fixed, changed = fix(text)
            if changed != len(conflicts):
                print(f"    ! 修复数 {changed} 与冲突数 {len(conflicts)} 不一致，已跳过")
                continue
            # 保留原始换行符风格
            newline = "\r\n" if b"\r\n" in raw else "\n"
            body = fixed.replace("\r\n", "\n")
            path.write_bytes(body.replace("\n", newline).encode("utf-8"))
    print(f"合计 {total} 处" + ("（已修复）" if args.apply else "（仅报告）"))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
