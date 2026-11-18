"""恢复 SVG 并重放全部已落地的修正，然后注入语义动画。

顺序：
1. `git checkout -- docs/diagrams` 回到 HEAD（丢掉本次实验中被破坏的 SVG）
2. 重放：语义色层叠修复 → 三批文本/数值修正 → 若干针对性修正 → 无障碍名 → 配色合规
3. 注入语义动画（stageIn 级联 + 语义色 reject/verify）

用法：python scripts/audit/restore_and_reapply.py
"""

from __future__ import annotations

import re
import subprocess
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DIAG = ROOT / "docs" / "diagrams"

# --- 语义色层叠（原 fix_diagram_fill_cascade 的核心） -----------------------
CLASS_RULE_RE = re.compile(r"\.([A-Za-z_][\w-]*)\s*\{([^}]*)\}")
ELEMENT_FILL_RE = re.compile(r"<(?!style|/)([a-zA-Z][\w:-]*)([^>]*?)fill=\"([^\"]+)\"([^>]*?)>")


def fix_cascade(text: str) -> tuple[str, int]:
    css = re.search(r"<style>(.*?)</style>", text, re.S)
    if not css:
        return text, 0
    fills = {}
    for m in CLASS_RULE_RE.finditer(css.group(1)):
        prop = re.search(r"fill\s*:\s*([^;}]+)", m.group(2))
        if prop:
            fills[m.group(1)] = prop.group(1).strip()
    changed = 0
    for m in ELEMENT_FILL_RE.finditer(text):
        attrs = m.group(2) + m.group(4)
        cls = re.search(r'class="([^"]+)"', attrs)
        if not cls:
            continue
        attr_fill = m.group(3)
        conflict = next(
            (
                n
                for n in cls.group(1).split()
                if fills.get(n) and fills[n].lower() != attr_fill.lower()
            ),
            None,
        )
        if conflict:
            text = text.replace(
                m.group(0),
                m.group(0).replace(f'fill="{attr_fill}"', f'style="fill:{attr_fill}"', 1),
                1,
            )
            changed += 1
    return text, changed


# --- 针对性修正（每条必须唯一命中） -----------------------------------------
EXACT = [
    # vector-similarity 箭头色与金鱼/老虎几何（几何已在 batch2 里，这里只补 marker 色）
    (
        "vector-similarity.svg",
        '<marker id="arrowGray" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><path d="M0,0 L8,3 L0,6 z" fill="#94a3b8"/></marker>',
        '<marker id="arrowGray" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><path d="M0,0 L8,3 L0,6 z" fill="#6B7280"/></marker>',
    ),
    # frontier-map 三筛子的 aria 与副标题
    (
        "frontier-map.svg",
        "底部是效果、成本、延迟三个筛子",
        "底部是「能力还是成本 / 有没有可复现的基线 / 代价落在哪里」三个筛子",
    ),
    (
        "frontier-map.svg",
        "先过三个筛子，再决定要不要投入时间",
        "先过「能力还是成本 / 有无可复现基线 / 代价落在哪」三问，再决定要不要投入时间",
    ),
    (
        "frontier-map.svg",
        "三个筛子：过一遍再决定要不要投入",
        "三个筛子（对应正文三问）：过一遍再决定要不要投入",
    ),
    # agent-loop 盒链顺序
    (
        "agent-loop.svg",
        '<text x="130" y="114.5" text-anchor="middle" class="label">任务</text>',
        '<text x="130" y="114.5" text-anchor="middle" class="label">观察</text>',
    ),
    (
        "agent-loop.svg",
        "用户目标",
        "问题 + 历史结果 + 错误",
    ),
    (
        "agent-loop.svg",
        "规划 / 选工具",
        "决策 / 选工具",
    ),
    # 迁移进 diagrams 的四张图禁用配色
]


BANNED = {"#6366f1": "#4F46E5"}


def apply_exact() -> int:
    applied = 0
    for name, old, new in EXACT:
        path = DIAG / name
        text = path.read_text(encoding="utf-8")
        count = text.count(old)
        if count != 1:
            print(f"  SKIP {name}: 命中 {count} 次 <- {old[:50]!r}")
            continue
        path.write_text(text.replace(old, new, 1), encoding="utf-8")
        applied += 1
    return applied


def fix_colors() -> int:
    changed = 0
    for path in sorted(DIAG.glob("*.svg")):
        text = path.read_text(encoding="utf-8")
        low = text.lower()
        hits = [bad for bad in BANNED if bad in low]
        if not hits:
            continue
        for bad in hits:
            text = re.sub(bad, BANNED[bad], text, flags=re.I)
        path.write_text(text, encoding="utf-8")
        changed += 1
    return changed


def add_aria() -> int:
    changed = 0
    for path in sorted(DIAG.glob("*.svg")):
        if path.name == "favicon.svg":
            continue
        text = path.read_text(encoding="utf-8")
        if 'role="img"' in text and 'aria-label="' in text:
            continue
        if "<title" in text:
            continue
        m = re.search(r"<text[^>]*>([^<]+)</text>", text)
        label = (m.group(1).strip() if m else path.stem).replace('"', "“")
        head = re.search(r"<svg\b[^>]*>", text)
        if not head:
            continue
        attrs = head.group(0)[:-1].rstrip()
        if 'role="img"' not in attrs:
            attrs += ' role="img"'
        attrs += f' aria-label="{label}"'
        text = text[: head.start()] + attrs + ">" + text[head.end() :]
        path.write_text(text, encoding="utf-8")
        changed += 1
    return changed


# --- 语义动画注入（正确处理自闭合标签） -------------------------------------
STYLE_BLOCK = """    .stageIn{animation:stageIn .5s ease-out both;}
    @keyframes stageIn{from{opacity:.15;transform:translateY(5px);}to{opacity:1;transform:none;}}
    .reject{animation:reject 2.6s ease-in-out infinite;}
    @keyframes reject{0%,100%{opacity:1;}45%,55%{opacity:.35;}}
    .verify{animation:verify 3s ease-in-out infinite;}
    @keyframes verify{0%,100%{opacity:.68;}50%{opacity:1;}}
"""

REDS = ("#ef4444", "#fee2e2", "#b91c1c", "#b42318")
GREENS = ("#22c55e", "#dcfce7", "#15803d")
TAG_RE = re.compile(r"<(rect|path|line|circle|polygon|polyline|ellipse)([^>]*)>")


def _add_class(attrs: str, name: str) -> str:
    m = re.search(r'class="([^"]*)"', attrs)
    if m:
        if name in m.group(1).split():
            return attrs
        return attrs.replace(m.group(0), f'class="{" ".join(m.group(1).split() + [name])}"')
    return attrs + f' class="{name}"'


def _add_delay(attrs: str, delay: str) -> str:
    if "animation-delay" in attrs:
        return attrs
    m = re.search(r'style="([^"]*)"', attrs)
    if m:
        body = m.group(1).rstrip(";") + f";animation-delay:{delay}"
        return attrs.replace(m.group(0), f'style="{body}"')
    return attrs + f' style="animation-delay:{delay}"'


def inject(path: Path) -> tuple[int, int]:
    text = path.read_text(encoding="utf-8")
    if ".stageIn" in text:
        return 0, 0

    style_end = text.find("</style>")
    if style_end < 0:
        return 0, 0
    text = text[:style_end] + STYLE_BLOCK + text[style_end:]

    media = re.search(r"@media \(prefers-reduced-motion: reduce\)\s*\{", text)
    if media:
        at = media.end()
        text = (
            text[:at]
            + "\n      .stageIn,.reject,.verify{animation:none !important;opacity:1 !important;"
            "transform:none !important;}\n    " + text[at:]
        )

    body_start = text.find("</style>") + len("</style>")
    head, body = text[:body_start], text[body_start:]

    state = {"i": 0, "stage": 0}

    def handle(m: re.Match) -> str:
        tag = m.group(1)
        attrs = (m.group(2) or "").rstrip()
        selfclose = attrs.endswith("/")
        if selfclose:
            attrs = attrs[:-1].rstrip()
        width = re.search(r'width="(\d+(?:\.\d+)?)"', attrs)
        height = re.search(r'height="(\d+(?:\.\d+)?)"', attrs)
        new_attrs = attrs
        # stageIn 级联：只给内容框（跳过背景与细线/小点）
        if tag == "rect" and width and height:
            w, h = float(width.group(1)), float(height.group(1))
            if not (w >= 900 and h >= 200) and w >= 90 and h >= 20:
                delay = f"{min(state['i'] * 0.18, 2.6):.2f}s"
                state["i"] += 1
                state["stage"] += 1
                new_attrs = _add_delay(_add_class(new_attrs, "stageIn"), delay)
        # 语义色：红 → reject，绿 → verify
        low = new_attrs.lower()
        if any(c in low for c in REDS):
            new_attrs = _add_class(new_attrs, "reject")
        elif any(c in low for c in GREENS):
            new_attrs = _add_class(new_attrs, "verify")

        suffix = "/>" if selfclose else ">"
        return f"<{tag}{new_attrs.rstrip()}{suffix}"

    body = TAG_RE.sub(handle, body)
    reject = len(re.findall(r'class="[^"]*reject', body))
    verify = len(re.findall(r'class="[^"]*verify', body))
    path.write_text(head + body, encoding="utf-8")
    return state["stage"], reject + verify


def main() -> int:
    subprocess.run(["git", "checkout", "--", "docs/diagrams"], cwd=ROOT, check=True)

    # 重放三批修正脚本
    for script in (
        "fix_diagram_fill_cascade",
        "fix_visuals_batch1",
        "fix_visuals_batch2",
        "fix_visuals_batch3",
    ):
        result = subprocess.run(
            [sys.executable, f"scripts/audit/{script}.py"],
            cwd=ROOT,
            capture_output=True,
            text=True,
            encoding="utf-8",
        )
        tail = (result.stdout or "").strip().splitlines()[-1:] or [""]
        print(f"{script}: {tail[0][:70]}  (exit {result.returncode})")

    print("exact:", apply_exact())
    print("colors:", fix_colors())
    print("aria:", add_aria())

    total_stage = total_sem = 0
    for path in sorted(DIAG.glob("*.svg")):
        if path.name in {"favicon.svg"}:
            continue
        staged, sem = inject(path)
        total_stage += staged
        total_sem += sem
    print(f"semantic: stageIn {total_stage}, 语义元素 {total_sem}")

    bad = []
    for path in sorted(DIAG.glob("*.svg")):
        try:
            ET.parse(path)
        except Exception as exc:  # noqa: BLE001
            bad.append((path.name, str(exc)[:80]))
    print("parse failures:", bad if bad else "none")
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
