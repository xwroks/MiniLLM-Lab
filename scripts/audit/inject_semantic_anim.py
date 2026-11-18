"""给「只有装饰动画」的 SVG 注入语义动画层。

统一规则（可复核）：
1. 每个主要内容框按文档顺序获得 `stageIn` 级联（依次点亮 = 流程推进）；
2. 语义色元素各自获得语义动画：
   - 红色系（#ef4444 / #fee2e2 / #B91C1C / #b42318）→ `reject`（失败/阻断点闪烁）
   - 绿色系（#22c55e / #dcfce7 / #15803D）→ `verify`（通过/正常点呼吸）
3. 已在 `@media (prefers-reduced-motion: reduce)` 中关闭并复位；
4. 不改变任何文本、数值与几何，只加动画与 class。
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DIAG = ROOT / "docs" / "diagrams"

STYLE_BLOCK = """    .stageIn{animation:stageIn .5s ease-out both;}
    @keyframes stageIn{from{opacity:.15;transform:translateY(5px);}to{opacity:1;transform:none;}}
    .reject{animation:reject 2.6s ease-in-out infinite;}
    @keyframes reject{0%,100%{opacity:1;}45%,55%{opacity:.35;}}
    .verify{animation:verify 3s ease-in-out infinite;}
    @keyframes verify{0%,100%{opacity:.68;}50%{opacity:1;}}
"""

REDS = ("#ef4444", "#fee2e2", "#b91c1c", "#b42318")
GREENS = ("#22c55e", "#dcfce7", "#15803d")


def merge_class(attrs: str, name: str) -> str:
    match = re.search(r'class="([^"]*)"', attrs)
    if match:
        names = match.group(1).split()
        if name in names:
            return attrs
        return attrs.replace(match.group(0), f'class="{" ".join(names + [name])}"')
    return attrs + f' class="{name}"'


def set_delay(attrs: str, delay: str) -> str:
    if "animation-delay" in attrs:
        return attrs
    style = re.search(r'style="([^"]*)"', attrs)
    if style:
        body = style.group(1).rstrip(";") + f";animation-delay:{delay}"
        return attrs.replace(style.group(0), f'style="{body}"')
    return attrs + f' style="animation-delay:{delay}"'


def upgrade(path: Path) -> tuple[int, int]:
    text = path.read_text(encoding="utf-8")
    if ".stageIn" in text:
        return 0, 0

    # 1) 注入样式（放在 </style> 前）
    style_end = text.find("</style>")
    if style_end < 0:
        return 0, 0
    text = text[:style_end] + STYLE_BLOCK + text[style_end:]

    # 2) 在已有 reduced-motion 块里登记新动画
    media = re.search(r"@media \(prefers-reduced-motion: reduce\)\s*\{", text)
    if media:
        insert_at = media.end()
        text = (
            text[:insert_at]
            + "\n      .stageIn,.reject,.verify{animation:none !important;opacity:1 !important;"
            "transform:none !important;}\n    " + text[insert_at:]
        )

    # 3) 主要内容框 stageIn 级联（跳过全幅背景 rect 与 <150px 的小装饰）
    staged = 0
    counter = {"i": 0}

    def rect_handler(match: re.Match) -> str:
        whole = match.group(0)
        attrs = whole[4:-1]  # 去掉 "<rect" 与 ">"
        width = re.search(r'width="(\d+(?:\.\d+)?)"', attrs)
        height = re.search(r'height="(\d+(?:\.\d+)?)"', attrs)
        if not width or not height:
            return whole
        w, h = float(width.group(1)), float(height.group(1))
        if w >= 900 and h >= 200:  # 背景
            return whole
        if w < 90 or h < 20:  # 细线/刻度/小点
            return whole
        delay = f"{min(counter['i'] * 0.18, 2.6):.2f}s"
        counter["i"] += 1
        new_attrs = set_delay(merge_class(attrs, "stageIn"), delay)
        return f"<rect{new_attrs}>"

    body_start = text.find("</style>")
    head, body = text[:body_start], text[body_start:]
    body = re.sub(r"<rect[^>]*>", rect_handler, body)
    staged = counter["i"]

    # 4) 语义色元素：红 → reject，绿 → verify
    body = re.sub(
        r"<(rect|path|line|circle)([^>]*)>",
        lambda m: "<" + m.group(1) + add_semantic(m.group(2), REDS, GREENS) + ">",
        body,
    )
    reject_hits = len(re.findall(r'class="[^"]*reject', body))
    verify_hits = len(re.findall(r'class="[^"]*verify', body))

    path.write_text(head + body, encoding="utf-8")
    return staged, reject_hits + verify_hits


def add_semantic(attrs: str, reds: tuple[str, ...], greens: tuple[str, ...]) -> str:
    low = attrs.lower()
    target = None
    if any(c in low for c in reds):
        target = "reject"
    elif any(c in low for c in greens):
        target = "verify"
    if target is None:
        return attrs
    return merge_class(attrs, target)


TARGETS = [
    "transformer-overview.svg",
    "attention-mask.svg",
    "attention-weights.svg",
    "multihead-split.svg",
    "residual-layernorm.svg",
    "lstm-gates.svg",
    "moe-routing.svg",
    "model-evolution.svg",
    "generation-loop.svg",
    "kv-cache.svg",
    "training-memory.svg",
    "lora-adapter.svg",
    "sliding-window.svg",
    "frontier-map.svg",
    "sft-loss-mask.svg",
    "dpo-flow.svg",
    "pretrain-pipeline.svg",
    "tokenizer-split.svg",
    "embedding-space.svg",
    "ffnn-lm-dataflow.svg",
    "ngram-window.svg",
    "loss-curves.svg",
    "backprop-flow.svg",
    "activation-gradients.svg",
    "vector-similarity.svg",
    "matrix-transform.svg",
    "neuron-flow.svg",
    "softmax-crossentropy.svg",
    "pipeline-overview.svg",
    "training-stages.svg",
    "learning-map.svg",
    "optimizer-comparison.svg",
    "gradient-descent.svg",
    "training-loop.svg",
    "design-requirements.svg",
    "design-layers.svg",
    "design-runnable.svg",
    "design-data.svg",
    "design-training.svg",
    "design-recovery.svg",
    "design-evaluation.svg",
    "design-serving.svg",
    "design-control.svg",
    "design-release.svg",
    "rag-flow.svg",
    "agent-loop.svg",
    "safety-layers.svg",
    "quantization-flow.svg",
    "long-context.svg",
    "capstone-loop.svg",
    "eval-threshold.svg",
]


def main() -> int:
    if len(sys.argv) > 1:
        targets = [DIAG / name for name in sys.argv[1:]]
    else:
        targets = [DIAG / name for name in TARGETS]

    total_stage = total_sem = 0
    for path in targets:
        if not path.is_file():
            print("MISSING", path.name)
            continue
        staged, semantic = upgrade(path)
        total_stage += staged
        total_sem += semantic
        print(f"{path.name}: stageIn {staged}, 语义 {semantic}")
    print(f"\n合计 stageIn {total_stage}，语义动画元素 {total_sem}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
