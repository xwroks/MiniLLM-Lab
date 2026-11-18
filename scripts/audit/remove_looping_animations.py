"""按「动画只能辅助阅读」的原则，删掉所有无限循环动画。

判定：
- 无限循环（`infinite`）的动画 → 删除。它没有终点、反复播放，只会把视线从文字上拽走；
  连接方向由箭头、状态由颜色与文字标注表达，不需要靠动效补充。
- 有限一次的动画（如曲线 `draw` 描边绘制）→ 保留：它揭示曲线走向，随即静止，是阅读辅助。
- 被删动画对应的 keyframes 一并删除；引用它们的 animation 声明同步清理。
- 删完后若某张图不再有任何动画，按 F4 的约定标 `data-static="true"` 并写明静态理由。
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DIAG_DIRS = [ROOT / "docs" / "diagrams", ROOT / "docs" / "build" / "diagrams"]

KF_RE = re.compile(r"@keyframes\s+([\w-]+)\s*\{((?:[^{}]|\{[^{}]*\})*)\}", re.S)
RULE_RE = re.compile(r"\.([A-Za-z_][\w-]*)\s*\{([^}]*)\}")
ANIM_RE = re.compile(r"animation\s*:\s*([^;}]*)")
STATIC_REASON = "<!-- 静态图：连接方向由箭头表达，状态由颜色与标注表达；不做循环动效 -->"


def process(path: Path) -> tuple[int, int, bool]:
    text = path.read_text(encoding="utf-8")
    m = re.search(r"<style>(.*?)</style>", text, re.S)
    if not m:
        return 0, 0, False
    style = m.group(1)

    # 1) 找出被无限循环引用的 keyframes
    looping: set[str] = set()
    for am in ANIM_RE.finditer(style):
        decl = am.group(1)
        if "infinite" not in decl:
            continue
        name = re.match(r"([\w-]+)", decl.strip())
        if name:
            looping.add(name.group(1))

    removed_count = 0

    def kf_sub(match: re.Match) -> str:
        nonlocal removed_count
        name = match.group(1)
        if name in looping:
            removed_count += 1
            return ""
        return match.group(0)

    new_style = KF_RE.sub(kf_sub, style)

    # 2) 清理引用了被删 keyframes 的 animation 声明
    def rule_sub(match: re.Match) -> str:
        selector, body = match.group(1), match.group(2)

        def anim_sub(am: re.Match) -> str:
            decl = am.group(0)
            names = re.findall(r"[A-Za-z_][\w-]*", decl.split(":", 1)[1])
            if any(n in looping for n in names):
                return ""
            return decl

        new_body = ANIM_RE.sub(anim_sub, body)
        new_body = re.sub(r";\s*;", ";", new_body).strip().rstrip(";").strip()
        if not new_body:
            return ""
        return f".{selector}{{{new_body}}}"

    media = re.search(r"@media[^{]*\{(?:[^{}]|\{[^{}]*\})*\}", new_style, re.S)
    head = new_style[: media.start()] if media else new_style
    tail = new_style[media.start() :] if media else ""
    new_style = RULE_RE.sub(rule_sub, head) + tail
    new_style = re.sub(r"\n{3,}", "\n\n", new_style)

    text = text[: m.start(1)] + new_style + text[m.end(1) :]

    # 3) 若已无任何动画 → 标为静态图
    became_static = False
    if not KF_RE.search(new_style) and "<animate" not in text:
        if 'data-static="true"' not in text:
            text = text.replace("<svg ", '<svg data-static="true" ', 1)
            text = text.replace("  <title>", f"  {STATIC_REASON}\n  <title>", 1)
            became_static = True

    path.write_text(text, encoding="utf-8")
    return removed_count, len(looping), became_static


def main() -> int:
    total = 0
    static = 0
    for directory in DIAG_DIRS:
        if not directory.is_dir():
            continue
        for path in sorted(directory.glob("*.svg")):
            removed, looping, became = process(path)
            if removed or became:
                print(f"{path.name}: 删除 {removed} 个循环关键帧{'，标记静态图' if became else ''}")
            total += removed
            static += 1 if became else 0
    print(f"\n共删除 {total} 个循环关键帧，{static} 张图转为显式静态图")
    return 0


if __name__ == "__main__":
    sys.exit(main())
