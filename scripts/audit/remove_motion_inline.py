"""清理内联 SVG 与「用 width/height 生长」的柱状动画。

1. 内联 SVG（章节 markdown 里的 `<svg>`）：删掉关键帧里的 transform / opacity，
   只保留 stroke-dashoffset（曲线描边）。
2. 图集 SVG：删掉关键帧里的 width / height 动画（柱子用宽度「长出来」同样是运动）。
3. 同步移除因此变空的 animation 声明与关键帧。
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v1" / "content"
DIAG_DIRS = [ROOT / "docs" / "diagrams", ROOT / "docs" / "build" / "diagrams"]

KF_RE = re.compile(r"@keyframes\s+([\w-]+)\s*\{((?:[^{}]|\{[^{}]*\})*)\}", re.S)
RULE_RE = re.compile(r"\.([A-Za-z_][\w-]*)\s*\{([^}]*)\}")
ANIM_DECL_RE = re.compile(r"animation\s*:[^;}]*;?")


def strip_props(body: str, props: tuple[str, ...]) -> str:
    for prop in props:
        body = re.sub(rf"\b{prop}\s*:[^;}}]*;?", "", body)
    body = re.sub(r"([^{}]*)\{\s*\}", "", body)
    body = re.sub(r";\s*;", ";", body)
    return re.sub(r"\s+", " ", body).strip()


def clean_style(style: str, props: tuple[str, ...]) -> tuple[str, set[str]]:
    removed: set[str] = set()

    def kf_sub(match: re.Match) -> str:
        name, body = match.group(1), match.group(2)
        new_body = strip_props(body, props)
        if not new_body or new_body == "{":
            removed.add(name)
            return ""
        return f"@keyframes {name} {{{new_body}}}"

    new_style = KF_RE.sub(kf_sub, style)

    def rule_sub(match: re.Match) -> str:
        selector, body = match.group(1), match.group(2)

        def anim_sub(m: re.Match) -> str:
            decl = m.group(0)
            names = re.findall(r"[A-Za-z_][\w-]*", decl.split(":", 1)[1])
            return "" if any(n in removed for n in names) else decl

        new_body = ANIM_DECL_RE.sub(anim_sub, body)
        new_body = re.sub(r";\s*;", ";", new_body).strip().rstrip(";").strip()
        if not new_body:
            return ""
        return f".{selector}{{{new_body}}}"

    # 只处理 @media 之外的规则
    media = re.search(r"@media[^{]*\{(?:[^{}]|\{[^{}]*\})*\}", new_style, re.S)
    head = new_style[: media.start()] if media else new_style
    tail = new_style[media.start() :] if media else ""
    head = RULE_RE.sub(rule_sub, head)
    return head + tail, removed


def process_inline_svg(svg: str) -> tuple[str, int]:
    def style_sub(match: re.Match) -> str:
        style = match.group(1)
        new_style, removed = clean_style(style, ("transform", "opacity"))
        # 同步删掉 media 块里对已删类的复位声明
        for name in removed:
            new_style = re.sub(rf"\s*{re.escape(name)}\s*,?", "", new_style)
        new_style = re.sub(r"\{\s*\}", "{}", new_style)
        return f"<style>{new_style}</style>"

    new_svg = re.sub(r"<style>(.*?)</style>", style_sub, svg, flags=re.S)
    count = sum(1 for n, b in KF_RE.findall(svg) if "transform" in b or "opacity" in b)
    return new_svg, count


def process_diamagrams() -> tuple[int, int]:
    changed = removed = 0
    for directory in DIAG_DIRS:
        if not directory.is_dir():
            continue
        for path in sorted(directory.glob("*.svg")):
            text = path.read_text(encoding="utf-8")
            m = re.search(r"<style>(.*?)</style>", text, re.S)
            if not m:
                continue
            new_style, drop = clean_style(m.group(1), ("width", "height"))
            if new_style == m.group(1) and not drop:
                continue
            text = text[: m.start(1)] + new_style + text[m.end(1) :]
            path.write_text(text, encoding="utf-8")
            changed += len(drop)
            removed += len(drop)
    return changed, removed


def main() -> int:
    total = 0
    touched = 0
    for page in sorted(CONTENT.glob("*.md")):
        text = page.read_text(encoding="utf-8")

        def svg_sub(match: re.Match) -> str:
            nonlocal total
            new_svg, count = process_inline_svg(match.group(0))
            total += count
            return new_svg

        new_text = re.sub(r"<svg[^>]*>.*?</svg>", svg_sub, text, flags=re.S)
        if new_text != text:
            page.write_text(new_text, encoding="utf-8")
            touched += 1
            print(f"{page.name}: 内联 SVG 清理 {total} 个关键帧")
    print(f"\n内联 SVG 共清理 {total} 个关键帧，涉及 {touched} 个章节")

    c, r = process_diamagrams()
    print(f"图集 SVG 删除 width/height 生长动画：{r} 个关键帧")
    return 0


if __name__ == "__main__":
    sys.exit(main())
