"""P0 第二批：几何/结构修正（vector-similarity 夹角、attention-weights 权重和、frontier 三筛子、training-loop 口径）。"""

from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

EDITS: list[tuple[str, str, str, str]] = [
    # ---- vector-similarity：让夹角与 cos 标注真的对应 ----
    # 猫 17.24°；老虎 25.35°（差 8.11° → cos 0.99）；金鱼 98.61°（差 81.37° → cos 0.15）
    (
        "docs/diagrams/vector-similarity.svg",
        '<line x1="140" y1="340" x2="470" y2="215" stroke="#4F46E5" stroke-width="1.25" marker-end="url(#arrowIndigo)"/>',
        '<line x1="140" y1="340" x2="456" y2="190" stroke="#4F46E5" stroke-width="1.25" marker-end="url(#arrowIndigo)"/>',
        "老虎向量角度改为与 cos ≈ 0.99 对应（与猫差 8.1°）",
    ),
    (
        "docs/diagrams/vector-similarity.svg",
        '<line x1="140" y1="340" x2="230" y2="120" stroke="#94a3b8" stroke-width="1.25" stroke-dasharray="7 5" marker-end="url(#arrowGray)"/>',
        '<line x1="140" y1="340" x2="112" y2="152" stroke="#6B7280" stroke-width="1.25" stroke-dasharray="7 5" marker-end="url(#arrowGray)"/>',
        "金鱼向量角度改为与 cos ≈ 0.15 对应（与猫差 81.4°），并提高对比度",
    ),
    (
        "docs/diagrams/vector-similarity.svg",
        '<path d="M 240 340 A 100 100 0 0 0 232 309" fill="none" stroke="#22c55e" stroke-width="1.25" class="arc"/>',
        '<path d="M 249.8 305.9 A 70 70 0 0 0 203.3 310.0" fill="none" stroke="#22c55e" stroke-width="1.25" class="arc"/>',
        "绿弧改成连接「猫—老虎」两个方向的真实夹角弧",
    ),
    (
        "docs/diagrams/vector-similarity.svg",
        '<path d="M 190 340 A 50 50 0 0 0 175 300" fill="none" stroke="#ef4444" stroke-width="1" class="arc"/>',
        '<path d="M 249.8 305.9 A 115 115 0 0 0 122.8 226.3" fill="none" stroke="#ef4444" stroke-width="1" class="arc"/>',
        "红弧改成连接「猫—金鱼」两个方向的 81° 夹角弧",
    ),
    (
        "docs/diagrams/vector-similarity.svg",
        '<marker id="arrowGray" markerWidth="9" markerHeight="7" refX="8" refY="3.5" orient="auto"><path d="M0,0 L8,3 L0,6 z" fill="#94a3b8"/></marker>',
        '<marker id="arrowGray" markerWidth="9" markerHeight="7" refX="8" refY="3.5" orient="auto"><path d="M0,0 L8,3 L0,6 z" fill="#6B7280"/></marker>',
        "箭头与线同色（对比度 3:1 以上）",
    ),
    # ---- attention-weights：权重和从 1.03 修正为 1.00 ----
    (
        "docs/diagrams/attention-weights.svg",
        '<rect x="130" y="296" width="16" height="18" rx="9" fill="#94a3b8" class="bar" style="animation-delay:.7s"/>',
        '<rect x="130" y="296" width="0" height="18" rx="0" fill="#94a3b8" class="bar" style="animation-delay:.7s"/>',
        "第三根条压到 0，使 0.67+0.33+0.00 = 1.00（原先 0.03 让权重和变成 1.03）",
    ),
    # ---- training-loop：口径改成本章实验 ----
    (
        "docs/diagrams/training-loop.svg",
        "1000 条样本、batch=32 → 每 epoch 32 步；10 epoch = 320 次参数更新",
        "本章实验：5 个训练点、全批量、100 步更新（代码见正文）；有 batch 时才需要「样本数 ÷ batch 大小」",
        "原文案与 ch10 实验（5 点、100 步、全批量）冲突",
    ),
    # ---- frontier-map：三个筛子改成正文的三问 ----
    (
        "docs/diagrams/frontier-map.svg",
        ">效果<",
        ">① 它解决的是能力还是成本<",
        "筛子口径以正文 ch25:90-92 为准",
    ),
    (
        "docs/diagrams/frontier-map.svg",
        ">成本<",
        ">② 它有没有可复现的基线<",
        "正文第 2 问原先整条缺失",
    ),
    (
        "docs/diagrams/frontier-map.svg",
        ">延迟<",
        ">③ 它的代价落在哪里<",
        "筛子口径以正文为准",
    ),
    (
        "docs/diagrams/frontier-map.svg",
        "用自己的真实任务盲测，记录正确率、",
        "解决能力问题才值得投入；只降成本就按成本算，",
        "第 1 问的回答",
    ),
    (
        "docs/diagrams/frontier-map.svg",
        "失败案例；benchmark 只做粗筛",
        "别把「更便宜」当成「更强」",
        "第 1 问的回答",
    ),
    (
        "docs/diagrams/frontier-map.svg",
        "看单位请求的成本、吞吐与延迟",
        "有没有同口径基线？没有基线就没有结论",
        "第 2 问的回答",
    ),
    (
        "docs/diagrams/frontier-map.svg",
        "量化换来的是精度损失",
        "盲测 + 同 prompt 对比，才谈得上「更好」",
        "第 2 问的回答",
    ),
    (
        "docs/diagrams/frontier-map.svg",
        "长上下文换来首 token 延迟",
        "代价落在显存、延迟、数据，还是维护人力",
        "第 3 问的回答",
    ),
    (
        "docs/diagrams/frontier-map.svg",
        "Agent 换来多步调用的延迟与错误累积",
        "账要算到整体 TCO，不是单次 token 单价",
        "第 3 问的回答",
    ),
    (
        "docs/diagrams/frontier-map.svg",
        "与效果、成本、延迟三个筛子",
        "与「能力还是成本 / 有没有可复现的基线 / 代价落在哪里」三个筛子",
        "SVG 内 aria-label 同步正文口径",
    ),
    (
        "docs/diagrams/frontier-map.svg",
        "过一遍三个筛子",
        "过一遍三个筛子（能力还是成本 / 有无基线 / 代价在哪）",
        "副标题点明三问",
    ),
]


def main() -> int:
    failures = []
    applied = 0
    for path, old, new, why in EDITS:
        target = ROOT / path
        if not target.is_file():
            failures.append(f"[缺失文件] {path}")
            continue
        raw = target.read_bytes()
        text = raw.decode("utf-8")
        count = text.count(old)
        if count != 1:
            failures.append(f"[命中 {count} 次] {path} :: {old[:60]!r}")
            continue
        newline = "\r\n" if b"\r\n" in raw else "\n"
        body = text.replace(old, new, 1).replace("\r\n", "\n")
        target.write_bytes(body.replace("\n", newline).encode("utf-8"))
        applied += 1
        print(f"OK  {path}  ({why})")

    print(f"\napplied {applied}/{len(EDITS)}")
    for item in failures:
        print("  FAIL " + item)
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
