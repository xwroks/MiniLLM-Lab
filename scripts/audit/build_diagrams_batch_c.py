"""补齐审计建议的 30 张图（批 C：ch23/ch26/ch27/ch36，共 7 张）。"""

from __future__ import annotations

import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "scripts" / "audit"))
from build_diagrams_batch_a import arrow, box, doc, insert_figure, marker  # noqa: E402

DIAG = ROOT / "docs" / "diagrams"

# ---------------------- ch23 蒸馏软标签 ----------------------
dist_style = """    .teach{animation:teachPulse 5s ease-in-out infinite;}
    @keyframes teachPulse{0%,100%{opacity:.4;}50%{opacity:1;}}
"""
dist_body = "\n".join(
    [
        marker(),
        box(
            30,
            92,
            240,
            80,
            "教师 logits",
            "z_t / T（T 常用 2~4）",
            "#e0f2fe",
            "#3b82f6",
            delay="0.00s",
        ),
        box(300, 92, 240, 80, "学生 logits", "z_s / T", "#fef3c7", "#f59e0b", delay="0.18s"),
        box(
            570,
            92,
            400,
            80,
            "损失 = KL(软分布) × T² + 硬标签 CE",
            "两个目标加权求和",
            "#eef2ff",
            "#4F46E5",
            delay="0.36s",
        ),
        arrow(270, 132, 298, 132),
        arrow(540, 132, 568, 132),
        '  <g class="teach" data-anim="1"><text x="30" y="216" class="note">为什么软标签比 one-hot 有用：它携带「次优类差多少」的信息</text></g>',
        '  <text x="30" y="242" class="note">0.8 / 0.15 / 0.05 比「1 / 0 / 0」多说了两类之间的关系——这就是暗知识</text>',
        '  <text x="30" y="266" class="note">T² 的作用：温度拉平后梯度变小，乘回去才与硬标签的尺度相当</text>',
        box(
            30,
            288,
            940,
            48,
            "蒸馏不提高上限，只压缩成本",
            "学生不会超过教师；它买的是同等质量下更小的模型",
            "#f1f5f9",
            "#94a3b8",
        ),
        '  <text x="30" y="372" class="note">常见误用：只蒸馏最终层。更有效的做法是中间层特征/注意力对齐，但代价是工程复杂度。</text>',
    ]
)

# ---------------------- ch23 MoE 激活比 ----------------------
moe_ar_style = """    .route{animation:routeMove 5.4s ease-in-out infinite;}
    @keyframes routeMove{0%,100%{transform:translateX(0);}50%{transform:translateX(120px);}}
"""
moe_ar_body = "\n".join(
    [
        marker(),
        box(30, 92, 220, 76, "总参数 47B", "8 个专家全算上", "#f1f5f9", "#94a3b8", delay="0.00s"),
        box(
            280,
            92,
            220,
            76,
            "每 token 激活 2 个",
            "实际计算 13B",
            "#dcfce7",
            "#22c55e",
            delay="0.18s",
        ),
        box(
            530,
            92,
            440,
            76,
            "显存按total 47B 算，速度按激活 13B 算",
            "两者不是一个数",
            "#fee2e2",
            "#ef4444",
            delay="0.36s",
        ),
        arrow(250, 130, 278, 130),
        arrow(500, 130, 528, 130),
        '  <text x="30" y="212" class="label">同一张卡上的两个预算</text>',
        '  <rect x="30" y="228" width="440" height="18" rx="9" fill="#E2DED7"/>',
        '  <rect x="30" y="228" width="440" height="18" rx="9" fill="#ef4444" opacity="0.8"/>',
        '  <text x="484" y="242" class="note">显存 ≈ 47B × 每参数字节</text>',
        '  <rect x="30" y="254" width="440" height="18" rx="9" fill="#E2DED7"/>',
        '  <rect x="30" y="254" width="122" height="18" rx="9" fill="#22c55e" opacity="0.8"/>',
        '  <text x="168" y="268" class="note" fill="#15803D">激活 ≈ 13B × 每参数字节</text>',
        '  <text x="30" y="306" class="note">所以 MoE 省的是算力，不是显存：想省显存得靠量化、卸载或减少专家数。</text>',
        '  <text x="30" y="330" class="note">负载均衡损失、专家并行通信、训练不稳定（路由塌缩）是它的三个额外代价。</text>',
        box(
            30,
            350,
            940,
            44,
            "路由塌缩：所有 token 挤向少数专家",
            "需要 aux loss 与容量因子兜底",
            "#fef3c7",
            "#f59e0b",
        ),
    ]
)

# ---------------------- ch26 混淆矩阵 ----------------------
cm_style = """    .cell{animation:cellHi 6s ease-in-out infinite;}
    @keyframes cellHi{0%,20%{opacity:1;}40%,100%{opacity:.45;}}
"""
cm_cells = []
labels = [
    ("TP", "#dcfce7", "#15803D"),
    ("FN", "#fee2e2", "#B91C1C"),
    ("FP", "#fee2e2", "#B91C1C"),
    ("TN", "#dcfce7", "#15803D"),
]
for i in range(2):
    for j in range(2):
        lab, fill, fg = labels[i * 2 + j]
        cm_cells.append(
            f'  <rect class="cell" data-anim="1" style="animation-delay:{(i * 2 + j) * 0.25:.2f}s" '
            f'x="{300 + j * 220}" y="{120 + i * 100}" width="200" height="86" rx="8" fill="{fill}" stroke="#cbd5e1" stroke-width="1.25"/>'
            f'<text x="{400 + j * 220}" y="{158 + i * 100}" text-anchor="middle" class="box-title" fill="{fg}">{lab}</text>'
            f'<text x="{400 + j * 220}" y="{182 + i * 100}" text-anchor="middle" class="note">{["预测正", "预测负"][j]}</text>'
        )
cm_body = "\n".join(
    [
        marker(),
        '  <text x="220" y="160" text-anchor="end" class="label">真实正</text>',
        '  <text x="220" y="260" text-anchor="end" class="label">真实负</text>',
        '  <text x="400" y="104" text-anchor="middle" class="label">预测正</text>',
        '  <text x="620" y="104" text-anchor="middle" class="label">预测负</text>',
    ]
    + cm_cells
    + [
        '  <text x="30" y="330" class="note">precision = TP / (TP + FP)：我说「正」时有多可信</text>',
        '  <text x="30" y="354" class="note">recall = TP / (TP + FN)：本该抓到多少，实际抓到多少</text>',
        '  <text x="30" y="378" class="note">两个指标的分母不同：一个看预测侧，一个看真实侧——这就是它们会此消彼长的原因</text>',
    ]
)

# ---------------------- ch26 阈值成本 ----------------------
cost_style = """    .move{animation:thrMove 5.6s ease-in-out infinite;}
    @keyframes thrMove{0%,100%{transform:translateX(0);}50%{transform:translateX(200px);}}
"""
cost_body = "\n".join(
    [
        marker(),
        '  <line x1="70" y1="280" x2="940" y2="280" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <line x1="70" y1="280" x2="70" y2="110" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <text x="930" y="302" text-anchor="end" class="note">阈值 →</text>',
        '  <text x="76" y="106" class="note">指标值</text>',
        '  <path d="M 70 250 C 300 240, 600 130, 930 118" fill="none" stroke="#3b82f6" stroke-width="2.5"/>',
        '  <text x="836" y="112" class="note" fill="#1D4ED8">precision↑</text>',
        '  <path d="M 70 130 C 300 140, 600 250, 930 262" fill="none" stroke="#ef4444" stroke-width="2.5"/>',
        '  <text x="836" y="256" class="note" fill="#B91C1C">recall↓</text>',
        '  <g class="move" data-anim="1"><line x1="300" y1="100" x2="300" y2="290" stroke="#B45309" stroke-width="2.5" stroke-dasharray="6 4"/>'
        '<text x="306" y="94" class="note" fill="#B45309">阈值</text></g>',
        '  <text x="30" y="332" class="label">成本不对称时，阈值就是「两类错误谁更贵」的换算</text>',
        '  <text x="30" y="356" class="note">漏放（FN）代价高 → 阈值调低，宁可多拦截；误拦（FP）代价高 → 阈值调高</text>',
        '  <text x="30" y="380" class="note">所以「0.5 最好」是错的：0.5 只是概率中位点，不是成本最优点。</text>',
    ]
)

# ---------------------- ch27 QLoRA ----------------------
qlora_style = """    .deq{animation:deqPulse 5s ease-in-out infinite;}
    @keyframes deqPulse{0%,100%{opacity:.35;}50%{opacity:1;}}
"""
qlora_body = "\n".join(
    [
        marker(),
        box(
            30, 92, 240, 84, "基座权重 4bit", "NF4 量化，冻结", "#f1f5f9", "#94a3b8", delay="0.00s"
        ),
        box(300, 92, 240, 84, "反量化到 bf16", "仅在计算时", "#fef3c7", "#f59e0b", delay="0.18s"),
        box(570, 92, 200, 84, "前向 + 反向", "梯度算到 LoRA", "#e0f2fe", "#3b82f6", delay="0.36s"),
        box(800, 92, 170, 84, "只更新 LoRA", "A/B 是 bf16", "#dcfce7", "#22c55e", delay="0.54s"),
        arrow(270, 134, 298, 134),
        arrow(540, 134, 568, 134),
        arrow(770, 134, 798, 134),
        '  <g class="deq" data-anim="1"><text x="30" y="216" class="note">反量化逐块发生：不做量化的话显存按 bf16 算，QLoRA 的意义就没了</text></g>',
        '  <text x="30" y="242" class="note">LoRA 适配器保持 bf16 且可训练：量化只针对冻结的基座</text>',
        '  <text x="30" y="266" class="note">代价：反量化带来额外计算，通常比 QLoRA 慢 10%~30%，换来显存减半</text>',
        box(
            30,
            288,
            940,
            48,
            "QLoRA = 4bit 基座 + bf16 适配器",
            "显存省一半，速度慢一些，质量接近全参微调",
            "#f1f5f9",
            "#94a3b8",
        ),
        '  <text x="30" y="372" class="note">不是所有层都适合量化：embedding 与输出头通常保持高精度，量化误差在这里最敏感。</text>',
    ]
)

# ---------------------- ch27 rank 阶梯 ----------------------
rank_style = """    .bar{transform-box:fill-box;transform-origin:bottom center;animation:growY 1s ease-out both;}
    @keyframes growY{from{transform:scaleY(0);}to{transform:scaleY(1);}}
"""
rank_body = "\n".join(
    [
        marker(),
        '  <line x1="70" y1="320" x2="940" y2="320" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <line x1="70" y1="320" x2="70" y2="110" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <text x="930" y="342" text-anchor="end" class="note">rank r →</text>',
        '  <text x="76" y="106" class="note">可训练参数占比</text>',
    ]
    + [
        f'  <rect class="bar" data-anim="1" style="animation-delay:{i * 0.15:.2f}s" x="{120 + i * 150}" y="{320 - h}" width="100" height="{h}" fill="{fill}" rx="4"/>'
        f'<text x="{170 + i * 150}" y="{312 - h}" text-anchor="middle" class="note">{lab}</text>'
        for i, (h, lab, fill) in enumerate(
            [
                (40, "r=4 · 0.2%", "#93c5fd"),
                (80, "r=8 · 0.4%", "#60a5fa"),
                (140, "r=16 · 0.8%", "#3b82f6"),
                (210, "r=32 · 1.6%", "#1d4ed8"),
                (270, "r=64 · 3.2%", "#ef4444"),
            ]
        )
    ]
    + [
        '  <text x="30" y="368" class="label">正文口径：「0.1%–1%」只覆盖 r ≤ 16</text>',
        '  <text x="30" y="392" class="note">r 再大就不是「少量参数」了：r=64 时已超过 3%，接近全参微调的显存收益边界</text>',
        '  <text x="30" y="416" class="note">选 r 的顺序：先看任务改动幅度，再看数据量，最后看显存；不要从 r 开始调。</text>',
    ]
)

# ---------------------- ch36 运行时档位 ----------------------
tier_style = """    .tier{animation:tierGlow 5s ease-in-out infinite;}
    @keyframes tierGlow{0%,100%{opacity:.45;}50%{opacity:1;}}
"""
tier_body = "\n".join(
    [
        marker(),
        box(30, 92, 300, 96, "minimal", "seq 256 · batch 4", "#dcfce7", "#22c55e", delay="0.00s"),
        box(
            350, 92, 300, 96, "balanced", "seq 512 · batch 32", "#e0f2fe", "#3b82f6", delay="0.18s"
        ),
        box(
            670,
            92,
            300,
            96,
            "throughput",
            "seq 1024 · batch 128",
            "#fef3c7",
            "#f59e0b",
            delay="0.36s",
        ),
        '  <rect class="tier pulse" x="26" y="88" width="308" height="104" rx="10" fill="none" stroke="#3b82f6" stroke-width="2"/>',
        '  <text x="30" y="230" class="label">档位是「默认值 + 上限」，不是硬编码常量</text>',
        '  <text x="30" y="256" class="note">auto_tune 在档位上限内自动尝试更大的 batch：显存够就往上探，不够就回退</text>',
        '  <text x="30" y="280" class="note">所以同一个档位在不同卡上跑出的 batch 可以不同——这不叫不一致，这叫自适应</text>',
        '  <text x="30" y="304" class="note">三档的差别只在「默认值」与「允许的上限」，代码路径是同一套</text>',
        box(
            30,
            326,
            940,
            48,
            "档位选择影响 OOM 概率，不影响结果正确性",
            "换档位不该改变 loss 曲线形状",
            "#f1f5f9",
            "#94a3b8",
        ),
        '  <text x="30" y="410" class="note">判据：同一 seed、同一数据，换档位后 loss 逐步一致（允许因 batch 不同带来的微小差异，但要在容差内）。</text>',
    ]
)

DIAGRAMS = [
    (
        "distillation-soft-labels.svg",
        "蒸馏为什么用软标签",
        "软分布携带「次优类差多少」的暗知识",
        410,
        dist_style,
        "ch23",
        "知识蒸馏：教师软标签 + 学生 logits，损失由软分布 KL 与硬标签交叉熵加权",
        "软标签（0.8/0.15/0.05）比 one-hot 多说两类之间的关系，这是「暗知识」；`T²` 让拉平后的梯度回到与硬标签相当的尺度。蒸馏不提高上限，只压缩成本。",
    ),
    (
        "moe-activation-ratio.svg",
        "MoE 省的是算力不是显存",
        "显存按 47B 算，速度按 13B 算",
        410,
        moe_ar_style,
        "ch23",
        "MoE 的总参数与激活参数是两个预算：显存按总参数、算力按激活专家",
        "MoE 里显存按总参数（47B）算、速度按激活参数（13B）算：它省算力不省显存。代价是负载均衡损失、专家并行通信与路由塌缩。",
    ),
    (
        "confusion-matrix.svg",
        "混淆矩阵与两个指标",
        "precision 看预测侧，recall 看真实侧",
        400,
        cm_style,
        "ch26",
        "混淆矩阵 TP/FN/FP/TN 与 precision、recall 的分母差异",
        "precision = TP/(TP+FP) 看预测侧，recall = TP/(TP+FN) 看真实侧：分母不同，所以它们会此消彼长。",
    ),
    (
        "threshold-cost.svg",
        "阈值是成本换算",
        "两类错误谁更贵，阈值就往哪边挪",
        410,
        cost_style,
        "ch26",
        "阈值移动对 precision 与 recall 的影响，以及按错误成本选择阈值的理由",
        "阈值不是「0.5 最好」：漏放代价高就调低阈值、误拦代价高就调高。0.5 只是概率中位点，不是成本最优点。",
    ),
    (
        "lora-qlora.svg",
        "QLoRA 的链路",
        "4bit 基座 + bf16 适配器 + 逐块反量化",
        400,
        qlora_style,
        "ch27",
        "QLoRA：4bit 量化基座冻结，计算时逐块反量化，只训练 bf16 的 LoRA 适配器",
        "QLoRA = 4bit 基座 + bf16 适配器：量化只针对冻结基座，反量化逐块发生；显存省一半、速度慢 10%~30%。embedding 与输出头通常保持高精度。",
    ),
    (
        "rank-ladder.svg",
        "rank 阶梯与参数占比",
        "r≤16 才是「约 0.1%~1%」",
        430,
        rank_style,
        "ch27",
        "LoRA 的 rank 阶梯：r=4/8/16 对应 0.2%/0.4%/0.8%，r=32/64 已超过 1%",
        "正文说的「约 0.1%~1%」只覆盖 `r ≤ 16`；`r=32` 约 1.6%、`r=64` 约 3.2%，已接近全参微调的显存收益边界。选 r 先看任务改动幅度，再看数据量。",
    ),
    (
        "design-runtime-tiers.svg",
        "运行时三档",
        "档位给默认值与上限，auto_tune 在上限内自适应",
        430,
        tier_style,
        "ch36",
        "运行时三档（minimal / balanced / throughput）的默认值与上限，以及 auto_tune 的自适应",
        "三档只在「默认值」与「上限」上不同，代码路径同一套：`auto_tune` 在档位上限内向上探测 batch。换档位影响 OOM 概率，不应改变结果正确性。",
    ),
]


def main() -> int:
    for name, title, subtitle, height, style, chapter, alt, caption in DIAGRAMS:
        (DIAG / name).write_text(
            doc(title, subtitle, height, style, BODIES[name]), encoding="utf-8"
        )
        print(
            f"{name} -> {chapter} {'插入' if insert_figure(chapter, name, alt, caption) else '已存在'}"
        )

    bad = []
    for name, *_rest in DIAGRAMS:
        try:
            ET.parse(DIAG / name)
        except Exception as exc:  # noqa: BLE001
            bad.append((name, str(exc)[:80]))
    print("parse failures:", bad if bad else "none")
    return 1 if bad else 0


BODIES = {
    "distillation-soft-labels.svg": dist_body,
    "moe-activation-ratio.svg": moe_ar_body,
    "confusion-matrix.svg": cm_body,
    "threshold-cost.svg": cost_body,
    "lora-qlora.svg": qlora_body,
    "rank-ladder.svg": rank_body,
    "design-runtime-tiers.svg": tier_body,
}

if __name__ == "__main__":
    sys.exit(main())
