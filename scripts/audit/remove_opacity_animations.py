"""把图表动画里的「透明度渐变」换成不改变可读性的表现方式。

规则（按关键帧形态分类）：
1. 关键帧里已有 transform（入场/位移动画）→ 直接删掉 opacity 声明，
   位移保留，元素全程不透明。
2. 入场型（from/to 且无 transform）→ 用 transform:translateY 位移表达入场，
   不再从透明变实。
3. 持续强调型（0%,100%/50% 呼吸）→ 用 transform:scale 表达强弱，
   缩放中心固定在元素自身（注入 transform-box:fill-box / transform-origin:center）。

同时：
- 为所有带动画的 class 注入 transform-box / transform-origin；
- 检查动画元素是否带 transform 属性（CSS transform 会覆盖它），有则报告；
- 不改任何静态 opacity 属性（那是配色，不是动画）。
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DIAG_DIRS = [ROOT / "docs" / "diagrams", ROOT / "docs" / "build" / "diagrams"]

KF_RE = re.compile(r"@keyframes\s+([\w-]+)\s*\{((?:[^{}]|\{[^{}]*\})*)\}")
RULE_RE = re.compile(r"\.([A-Za-z_][\w-]*)\s*\{([^}]*)\}")
OPACITY_RE = re.compile(r"opacity\s*:\s*([0-9.]+)\s*;?")
TRANSFORM_RE = re.compile(r"transform\s*:")


def scale_for(opacity: float) -> str:
    """把透明度强弱映射成缩放比例（0.9 + 0.1 × v）。"""
    return f"{0.9 + 0.1 * opacity:.3f}".rstrip("0").rstrip(".")


def rewrite_keyframe(name: str, body: str) -> tuple[str, str]:
    """返回 (新 body, 分类)。"""
    if "opacity" not in body:
        return body, "keep"

    has_transform = bool(TRANSFORM_RE.search(body))
    is_entrance = bool(re.search(r"\bfrom\b[^}]*\{[^}]*\}\s*to\b", body))

    if has_transform:
        # 1) 已有 transform：只删 opacity
        new = OPACITY_RE.sub("", body)
        new = re.sub(r"\{\s*\}", "{}", new)
        return new, "drop-opacity"

    if is_entrance:
        # 2) 入场型：改用位移入场
        def from_to(match: re.Match) -> str:
            return match.group(0)

        new = re.sub(
            r"from\s*\{([^}]*)\}",
            lambda m: "from{" + _strip_opacity(m.group(1)) + "transform:translateY(4px);}",
            body,
        )
        new = re.sub(
            r"to\s*\{([^}]*)\}",
            lambda m: "to{" + _strip_opacity(m.group(1)) + "transform:none;}",
            new,
        )
        return new, "entrance-transform"

    # 3) 持续强调型：改用缩放
    def repl(match: re.Match) -> str:
        selector = match.group(1)
        inner = match.group(2)
        if TRANSFORM_RE.search(inner):
            inner = OPACITY_RE.sub("", inner)
            return f"{selector}{{{inner}}}"
        values = OPACITY_RE.findall(inner)
        if not values:
            return match.group(0)
        # 一个选择器里通常只有一个 opacity；取其值换算缩放
        value = float(values[0])
        inner = OPACITY_RE.sub("", inner)
        inner = inner.rstrip().rstrip(";")
        if inner:
            inner += ";"
        inner += f"transform:scale({scale_for(value)});"
        return f"{selector}{{{inner}}}"

    new = re.sub(r"([^{}]+)\{([^{}]*)\}", repl, body)
    return new, "emphasis-scale"


def _strip_opacity(inner: str) -> str:
    inner = OPACITY_RE.sub("", inner)
    inner = re.sub(r";\s*;", ";", inner)
    inner = inner.strip()
    if inner and not inner.endswith(";"):
        inner += ";"
    return inner


def rewrite_svg(path: Path) -> tuple[int, list[str]]:
    text = path.read_text(encoding="utf-8")
    style_match = re.search(r"<style>(.*?)</style>", text, re.S)
    if not style_match:
        return 0, []
    style = style_match.group(1)

    changed = 0

    def kf_sub(match: re.Match) -> str:
        nonlocal changed
        name, body = match.group(1), match.group(2)
        new, kind = rewrite_keyframe(name, body)
        if kind != "keep":
            changed += 1
        return f"@keyframes {name} {{{new}}}"

    new_style = KF_RE.sub(kf_sub, style)

    # 为所有带动画的 class 注入 transform-box / transform-origin（@media 块内不动）
    media_match = re.search(r"@media[^\{]*\{(?:[^{}]|\{[^{}]*\})*\}", new_style, re.S)
    head_style = new_style[: media_match.start()] if media_match else new_style
    tail_style = new_style[media_match.start() :] if media_match else ""

    def rule_sub(match: re.Match) -> str:
        selector, body = match.group(1), match.group(2)
        if "animation:" not in body:
            return match.group(0)
        if "transform-box" in body:
            return match.group(0)
        extra = "transform-box:fill-box;transform-origin:center;"
        return f".{selector}{{{body.rstrip().rstrip(';')};{extra}}}"

    head_style = RULE_RE.sub(rule_sub, head_style)
    new_style = head_style + tail_style

    # 语义补偿：「淡出」改成「缩小」后，幅度需要更大才看得出来
    new_style = new_style.replace(
        "@keyframes drop {0%,35%{transform:none;}60%,100%{transform:scale(0.6);}}",
        "@keyframes drop {0%,35%{transform:none;}60%,100%{transform:scale(0.22);}}",
    )
    new_style = re.sub(
        r"(@keyframes drop \{[^}]*\})",
        lambda m: (
            m.group(1).replace("scale(.6)", "scale(.22)").replace("scale(0.6)", "scale(0.22)")
        ),
        new_style,
    )

    # 检查动画元素是否带 transform 属性（CSS transform 会覆盖属性）
    conflicts = []
    animated_classes = set()
    for m in RULE_RE.finditer(new_style):
        if "animation:" in m.group(2):
            animated_classes.add(m.group(1))
    for m in re.finditer(r"<([a-zA-Z][\w:-]*)\b([^>]*)>", text):
        attrs = m.group(2)
        cls = re.search(r'class="([^"]*)"', attrs)
        if not cls or "transform=" not in attrs:
            continue
        if set(cls.group(1).split()) & animated_classes:
            conflicts.append(f"{m.group(1)} {attrs[:80]}")

    text = text[: style_match.start(1)] + new_style + text[style_match.end(1) :]
    path.write_text(text, encoding="utf-8")
    return changed, conflicts


def main() -> int:
    total = 0
    all_conflicts = []
    for directory in DIAG_DIRS:
        if not directory.is_dir():
            continue
        for path in sorted(directory.glob("*.svg")):
            changed, conflicts = rewrite_svg(path)
            if changed:
                total += changed
                print(f"{path.name}: 改写 {changed} 个关键帧")
            all_conflicts += [f"{path.name}: {c}" for c in conflicts]
    print(f"\n共改写 {total} 个关键帧")
    if all_conflicts:
        print("冲突（动画元素带 transform 属性，CSS transform 会覆盖它）：")
        for c in all_conflicts:
            print("  " + c)
    else:
        print("无 transform 属性冲突")
    return 0


if __name__ == "__main__":
    sys.exit(main())
