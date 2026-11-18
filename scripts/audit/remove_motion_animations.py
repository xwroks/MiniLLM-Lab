"""去掉会让图内元素「滑动 / 缩放 / 生长」的动画，只保留描边流动与描边绘制。

保留的通道：
  - stroke-dashoffset：虚线流动、曲线描边（只改变描边，不移动任何元素）
  - fill / stroke：颜色强调

删除的通道：
  - transform：translate（方框滑动入场）、scale（柱状生长、节点呼吸）
  - opacity：透明度渐变（上一轮已清）

同时清理：
  - 引用了被删关键帧的 animation 声明
  - 由此变空的 CSS 规则
  - 上一轮为缩放注入的 transform-box / transform-origin
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DIAG_DIRS = [ROOT / "docs" / "diagrams", ROOT / "docs" / "build" / "diagrams"]

KF_RE = re.compile(r"@keyframes\s+([\w-]+)\s*\{((?:[^{}]|\{[^{}]*\})*)\}", re.S)
RULE_RE = re.compile(r"\.([A-Za-z_][\w-]*)\s*\{([^}]*)\}")
TRANSFORM_RE = re.compile(r"transform\s*:[^;}]*;?")
BOX_RE = re.compile(r"transform-box\s*:[^;}]*;?")
ORIGIN_RE = re.compile(r"transform-origin\s*:[^;}]*;?")
ANIM_DECL_RE = re.compile(r"animation\s*:[^;}]*;?")


def clean_keyframes(style: str) -> tuple[str, set[str], int]:
    """删掉 transform 通道；返回 (新 style, 被删关键帧名, 改写数量)。"""
    removed: set[str] = set()
    changed = 0

    def kf_sub(match: re.Match) -> str:
        nonlocal changed
        name, body = match.group(1), match.group(2)
        new_body = TRANSFORM_RE.sub("", body)
        # 清理可能留下的空选择器
        new_body = re.sub(r"([^{}]*)\{\s*\}", "", new_body)
        new_body = re.sub(r"\s+", " ", new_body).strip()
        if new_body in ("", "{"):
            removed.add(name)
            changed += 1
            return ""
        if new_body != body:
            changed += 1
        return f"@keyframes {name} {{{new_body}}}"

    new_style = KF_RE.sub(kf_sub, style)
    return new_style, removed, changed


def clean_rules(style: str, removed: set[str]) -> str:
    """移除引用了被删关键帧的 animation 声明，以及变空的规则。"""

    def rule_sub(match: re.Match) -> str:
        selector, body = match.group(1), match.group(2)
        new_body = body

        def anim_sub(m: re.Match) -> str:
            decl = m.group(0)
            names = re.findall(r"[A-Za-z_][\w-]*", decl.split(":", 1)[1])
            if any(n in removed for n in names):
                return ""
            return decl

        new_body = ANIM_DECL_RE.sub(anim_sub, new_body)
        # 清理 transform-box / transform-origin（缩放没了就不需要）
        new_body = BOX_RE.sub("", new_body)
        new_body = ORIGIN_RE.sub("", new_body)
        new_body = re.sub(r";\s*;", ";", new_body).strip().rstrip(";").strip()
        if not new_body:
            return ""
        return f".{selector}{{{new_body}}}"

    return RULE_RE.sub(rule_sub, style)


def process_svg(path: Path) -> tuple[int, int]:
    text = path.read_text(encoding="utf-8")
    m = re.search(r"<style>(.*?)</style>", text, re.S)
    if not m:
        return 0, 0
    style = m.group(1)
    new_style, removed, changed = clean_keyframes(style)
    new_style = clean_rules(new_style, removed)
    # 删掉空行
    new_style = re.sub(r"\n{3,}", "\n\n", new_style)
    text = text[: m.start(1)] + new_style + text[m.end(1) :]
    path.write_text(text, encoding="utf-8")
    return changed, len(removed)


def main() -> int:
    total_kf = 0
    total_rm = 0
    for directory in DIAG_DIRS:
        if not directory.is_dir():
            continue
        for path in sorted(directory.glob("*.svg")):
            changed, removed = process_svg(path)
            if changed or removed:
                print(f"{path.name}: 改写 {changed} 个关键帧，删除 {removed} 个")
            total_kf += changed
            total_rm += removed
    print(f"\n共改写 {total_kf} 个关键帧，删除 {total_rm} 个空关键帧")
    return 0


if __name__ == "__main__":
    sys.exit(main())
