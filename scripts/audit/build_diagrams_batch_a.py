"""补齐审计建议的 30 张图（批 A：ch2/ch3/ch5/ch6/ch7/ch8/ch11 + basics）。

统一风格与批 1 相同；每张图都带语义动画（不是装饰），并插入对应章节。
"""

from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DIAG = ROOT / "docs" / "diagrams"
CONTENT = ROOT / "docs" / "v1" / "content"

FONT = "'Segoe UI','Microsoft YaHei',sans-serif"

BASE = """  <style>
    .title{font-size:20px;font-weight:700;fill:#1A1F2E;}
    .label{font-size:13px;fill:#5A6172;}
    .note{font-size:12px;fill:#4B5563;}
    .box-title{font-size:14px;font-weight:600;fill:#1A1F2E;}
    .mono{font-family:'Cascadia Mono','Consolas',monospace;font-size:12px;fill:#1A1F2E;}
    .flow{stroke-dasharray:7 5;animation:flow 1.6s linear infinite;}
    @keyframes flow{to{stroke-dashoffset:-24;}}
    .pulse{animation:pulse 3s ease-in-out infinite;}
    @keyframes pulse{0%,100%{opacity:.6;}50%{opacity:1;}}
    .stageIn{animation:stageIn .5s ease-out both;}
    @keyframes stageIn{from{opacity:.12;transform:translateY(5px);}to{opacity:1;transform:none;}}
"""

MEDIA = """    @media (prefers-reduced-motion: reduce){
      .flow{animation:none;stroke-dasharray:none;}
      .pulse{animation:none;opacity:1;}
      .stageIn{animation:none !important;opacity:1 !important;transform:none !important;}
      [data-anim="1"]{animation:none !important;opacity:1 !important;transform:none !important;}
    }
  </style>
"""


def doc(title: str, subtitle: str, h: int, extra: str, body: str) -> str:
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1000 {h}" width="100%" role="img" '
        f'aria-label="{title}｜{subtitle}" shape-rendering="geometricPrecision" font-family="{FONT}">\n'
        f"  <title>{title}｜{subtitle}</title>\n"
        f"{BASE}{extra}{MEDIA}"
        f'  <rect width="1000" height="{h}" fill="#FAF8F5"/>\n'
        f'  <text x="500" y="36" text-anchor="middle" class="title">{title}</text>\n'
        f'  <text x="500" y="60" text-anchor="middle" class="label">{subtitle}</text>\n'
        f"{body}</svg>\n"
    )


def box(x, y, w, h, label, sub="", fill="#ffffff", stroke="#94a3b8", sw="1.25", delay=None, cls=""):
    d = f' style="animation-delay:{delay}"' if delay else ""
    c = f" {cls}" if cls else ""
    body = (
        f'  <rect x="{x}" y="{y}" width="{w}" height="{h}" rx="8" fill="{fill}" stroke="{stroke}" '
        f'stroke-width="{sw}" class="stageIn{c}"{d}/>\n'
    )
    if sub:
        body += (
            f'  <text x="{x + w / 2}" y="{y + h / 2 - 4}" text-anchor="middle" class="box-title">{label}</text>\n'
            f'  <text x="{x + w / 2}" y="{y + h / 2 + 16}" text-anchor="middle" class="note">{sub}</text>\n'
        )
    else:
        body += f'  <text x="{x + w / 2}" y="{y + h / 2 + 5}" text-anchor="middle" class="box-title">{label}</text>\n'
    return body


def arrow(x1, y1, x2, y2, cls="flow", color="#94a3b8", sw="1.5", m="a"):
    return (
        f'  <line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="{color}" stroke-width="{sw}" '
        f'class="{cls}" marker-end="url(#{m})"/>\n'
    )


def marker(mid="a", color="#94a3b8"):
    return (
        f'  <defs><marker id="{mid}" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto">'
        f'<path d="M0,0 L10,4 L0,8 z" fill="{color}"/></marker></defs>\n'
    )


# ============================== 1. ch5 温度 ===============================
temp_style = """    .bar{transform-box:fill-box;transform-origin:bottom center;animation:wobble 6s ease-in-out infinite;}
    @keyframes wobble{0%,25%{transform:scaleY(1);}45%,60%{transform:scaleY(1.35);}80%,100%{transform:scaleY(1);}}
"""
temp_body = "\n".join(
    [marker()]
    + [
        f'  <text x="{110 + i * 300}" y="104" text-anchor="middle" class="label">{t}</text>'
        for i, t in enumerate(["T = 0.5（更尖）", "T = 1.0", "T = 2.0（更平）"])
    ]
    + [
        f'  <line x1="{110 + i * 300}" y1="300" x2="{110 + i * 300}" y2="118" stroke="#cbd5e1" stroke-width="1.25"/>'
        for i in range(3)
    ]
)
for gi, heights in enumerate([[228, 44, 12], [150, 96, 40], [86, 74, 70]]):
    base_x = 60 + gi * 300
    for bi, hh in enumerate(heights):
        temp_body += (
            f'  <rect x="{base_x + bi * 52}" y="{300 - hh}" width="40" height="{hh}" '
            f'fill="#4F46E5" opacity="{0.9 - bi * 0.15:.2f}" rx="3" class="bar" data-anim="1" '
            f'style="animation-delay:{gi * 0.4 + bi * 0.1:.2f}s"/>\n'
        )
temp_body += "\n".join(
    [
        '  <text x="30" y="332" class="note">logits 固定为 [2.0, 1.0, 0.5]；温度只改分母，不改排序</text>',
        '  <text x="30" y="356" class="note">T→0 时接近 one-hot（argmax）；T 变大时分布被拉平，低概率类拿到更多机会</text>',
        '  <text x="30" y="380" class="note">所以「概率 0.9」在不同温度设置下不可比：跨设置比较必须先看 T。</text>',
        box(
            30,
            396,
            940,
            44,
            "生成侧只改温度，验证/评估侧必须固定 T",
            "评测里温度漂移 = 指标漂移",
            "#f1f5f9",
            "#94a3b8",
        ),
    ]
)

# =========================== 2. basics 累积 ==============================
acc_style = """    .micro{animation:stepFill 4.8s steps(1) infinite;}
    @keyframes stepFill{0%{width:0;}100%{width:0;}}
    .acc{animation:grow 1.2s ease-out 1.6s both;transform-box:fill-box;transform-origin:left center;}
    @keyframes grow{from{transform:scaleX(0);}to{transform:scaleX(1);}}
"""
acc_body = "\n".join(
    [marker()]
    + [
        box(
            30,
            92,
            210,
            70,
            "micro-batch 1",
            "8 条样本 · 前向 + 反向",
            "#dbeafe",
            "#3b82f6",
            delay="0.00s",
        ),
        box(
            265,
            92,
            210,
            70,
            "micro-batch 2",
            "梯度累加，不动参数",
            "#dbeafe",
            "#3b82f6",
            delay="0.18s",
        ),
        box(500, 92, 210, 70, "micro-batch 3", "梯度累加", "#dbeafe", "#3b82f6", delay="0.36s"),
        box(
            735,
            92,
            240,
            70,
            "micro-batch 4",
            "累加后统一 step",
            "#dbeafe",
            "#3b82f6",
            delay="0.54s",
        ),
        arrow(240, 127, 263, 127),
        arrow(475, 127, 498, 127),
        arrow(710, 127, 733, 127),
        '  <text x="30" y="206" class="label">一次 optimizer.step() 覆盖 4 × 8 = 32 条样本 → 逻辑 batch = 32</text>',
        '  <rect x="30" y="222" width="940" height="18" rx="9" fill="#E2DED7"/>',
        '  <rect class="acc" data-anim="1" x="30" y="222" width="940" height="18" rx="9" fill="#22c55e"/>',
        '  <text x="30" y="272" class="label">分母必须是「本组累计的样本数」</text>',
        '  <rect x="30" y="286" width="460" height="16" rx="8" fill="#E2DED7"/>',
        '  <rect class="acc" data-anim="1" style="animation-delay:1.8s" x="30" y="286" width="460" height="16" rx="8" fill="#22c55e"/>',
        '  <text x="504" y="299" class="note">正确：sum(loss) ÷ 32 → 与 batch=32 等价</text>',
        '  <rect x="30" y="312" width="460" height="16" rx="8" fill="#E2DED7"/>',
        '  <rect class="acc" data-anim="1" style="animation-delay:2.0s" x="30" y="312" width="920" height="16" rx="8" fill="#ef4444"/>',
        '  <text x="504" y="325" class="note" fill="#B91C1C">错误：不除 → 等效 lr × 4，后期震荡/发散</text>',
        '  <text x="30" y="368" class="note">显存不够时先加累积、再考虑降精度：它把「大 batch」换成「多次前向」，代价是时间不是显存。</text>',
        box(
            30,
            384,
            940,
            44,
            "尾部不足一组也要 step",
            "否则最后几条样本永远学不到",
            "#fef3c7",
            "#f59e0b",
        ),
    ]
)

# ============================ 3. ch2 向量演化 ============================
vec_style = """    .grow{animation:rise 2.6s ease-out both;}
    @keyframes rise{from{opacity:0;transform:translateY(8px);}to{opacity:1;transform:none;}}
    .dot{animation:pop 3.2s ease-in-out infinite;}
    @keyframes pop{0%,100%{opacity:.55;}50%{opacity:1;}}
"""
vec_body = "\n".join(
    [
        marker(),
        box(30, 92, 200, 64, "① 词表编号", "小猫 = 317", "#f1f5f9", "#94a3b8", delay="0.00s"),
        box(
            265,
            92,
            200,
            64,
            "② one-hot",
            "维度 = 词表大小，稀疏",
            "#e0f2fe",
            "#3b82f6",
            delay="0.18s",
        ),
        box(500, 92, 200, 64, "③ 稠密向量", "d=64，学出来的", "#dcfce7", "#22c55e", delay="0.36s"),
        box(735, 92, 235, 64, "④ 相似度", "点积 / 余弦", "#fef3c7", "#f59e0b", delay="0.54s"),
        arrow(230, 124, 263, 124),
        arrow(465, 124, 498, 124),
        arrow(700, 124, 733, 124),
        '  <text x="30" y="200" class="label">编号没有距离概念：317 与 318 不比 317 与 12 更近</text>',
        '  <text x="30" y="226" class="label">one-hot 的内积恒为 0，余弦无定义——所以必须换成学出来的稠密向量</text>',
        '  <g class="grow" data-anim="1"><circle cx="390" cy="286" r="7" fill="#22c55e"/><text x="404" y="291" class="note">小猫</text></g>',
        '  <g class="grow" data-anim="1" style="animation-delay:.3s"><circle cx="520" cy="300" r="7" fill="#22c55e"/><text x="534" y="305" class="note">橘猫</text></g>',
        '  <g class="grow" data-anim="1" style="animation-delay:.6s"><circle cx="700" cy="250" r="7" fill="#3b82f6"/><text x="714" y="255" class="note">汽车</text></g>',
        '  <line x1="390" y1="286" x2="520" y2="300" stroke="#22c55e" stroke-width="1.5" stroke-dasharray="5 4"/>',
        '  <line x1="390" y1="286" x2="700" y2="250" stroke="#94a3b8" stroke-width="1.5" stroke-dasharray="5 4"/>',
        '  <text x="452" y="326" class="note" fill="#15803D">近：cos ≈ 0.9</text>',
        '  <text x="540" y="266" class="note">远：cos ≈ 0.1</text>',
        '  <text x="30" y="372" class="note">点积 = 长度 × 长度 × cosθ；余弦只留方向。用哪个取决于你是否在意向量长度。</text>',
    ]
)

# ========================== 4. ch3 线性变换动物园 ==========================
zoo_style = """    .shape{animation:apply 6s ease-in-out infinite;transform-box:fill-box;transform-origin:center;}
    @keyframes apply{0%,20%{transform:none;}40%,60%{transform:scale(1.4,.6);}80%,100%{transform:none;}}
"""
zoo_body = "\n".join(
    [
        marker(),
        '  <text x="170" y="100" text-anchor="middle" class="label">原始：单位正方形</text>',
        '  <rect x="110" y="120" width="120" height="120" fill="#dbeafe" stroke="#3b82f6" stroke-width="1.5"/>',
        '  <text x="460" y="100" text-anchor="middle" class="label">缩放 diag(1.4, 0.6)</text>',
        '  <rect x="380" y="140" width="168" height="72" fill="#dcfce7" stroke="#22c55e" stroke-width="1.5"/>',
        '  <text x="740" y="100" text-anchor="middle" class="label">剪切 [[1, 0.6], [0, 1]]</text>',
        '  <path d="M 660 120 L 780 192 L 780 312 L 660 240 Z" fill="#fef3c7" stroke="#f59e0b" stroke-width="1.5"/>',
        '  <text x="170" y="300" text-anchor="middle" class="note">面积 1</text>',
        '  <text x="464" y="300" text-anchor="middle" class="note">面积 0.84 = 1.4 × 0.6</text>',
        '  <text x="720" y="340" text-anchor="middle" class="note">面积 1：剪切不改面积</text>',
        '  <text x="30" y="372" class="label">旋转 [[cos,-sin],[sin,cos]] 只是剪切与缩放的组合；三者都保持「直线仍是直线、原点仍是原点」</text>',
        '  <text x="30" y="396" class="note">这就是线性层的全部几何：它不能把两条平行线弄弯——弯曲必须靠后面的非线性。</text>',
    ]
)

# ============================ 5. ch3 两层线性 ============================
twolin_style = """    .mix{animation:mix 5s ease-in-out infinite;}
    @keyframes mix{0%,30%{opacity:.35;}50%,100%{opacity:1;}}
"""
twolin_body = "\n".join(
    [
        marker(),
        box(30, 92, 210, 64, "x（2 维）", "输入点", "#f1f5f9", "#94a3b8", delay="0.00s"),
        box(280, 92, 210, 64, "W1 + b1", "2×2 线性", "#e0f2fe", "#3b82f6", delay="0.18s"),
        box(530, 92, 210, 64, "W2 + b2", "2×2 线性", "#dcfce7", "#22c55e", delay="0.36s"),
        box(780, 92, 190, 64, "输出", "仍是线性", "#fef3c7", "#f59e0b", delay="0.54s"),
        arrow(240, 124, 278, 124),
        arrow(490, 124, 528, 124),
        arrow(740, 124, 778, 124),
        '  <text x="30" y="200" class="label">代数：W₂(W₁x + b₁) + b₂ = (W₂W₁)x + (W₂b₁ + b₂)</text>',
        '  <text x="30" y="226" class="note">括号里还是一个矩阵 + 一个向量：两层恒等于一层，参数白加了</text>',
        '  <g class="mix" data-anim="1"><text x="30" y="272" class="label" fill="#B91C1C">加激活：W₂ · relu(W₁x + b₁) + b₂ —— 这时才折弯</text></g>',
        '  <path d="M 120 320 C 220 240, 320 400, 420 320 C 520 240, 620 400, 720 320" fill="none" stroke="#4F46E5" stroke-width="2.5"/>',
        '  <text x="30" y="380" class="note">没有非线性时，网络的表达能力等于单个线性层；深度只是让参数更多，不会让函数更复杂。</text>',
    ]
)

# ============================ 6. ch6 神经元参数 ============================
neuron_style = """    .count{animation:countUp 3s ease-out both;}
    @keyframes countUp{from{opacity:.2;transform:translateY(4px);}to{opacity:1;transform:none;}}
"""
neuron_body = "\n".join(
    [
        marker(),
    ]
    + [
        f'  <circle cx="{330 + i * 84}" cy="130" r="16" fill="#dbeafe" stroke="#3b82f6" stroke-width="1.5" class="stageIn" data-anim="1" style="animation-delay:{i * 0.1:.2f}s"/>'
        for i in range(4)
    ]
    + [
        f'  <text x="{330 + i * 84}" y="135" text-anchor="middle" class="mono">x{i + 1}</text>'
        for i in range(4)
    ]
    + [
        box(
            370,
            190,
            150,
            60,
            "Σ wᵢxᵢ + b",
            "d 个权重 + 1 个偏置",
            "#eef2ff",
            "#4F46E5",
            delay="0.5s",
        ),
        arrow(330, 146, 380, 188),
        arrow(414, 146, 430, 188),
        arrow(498, 146, 470, 188),
        arrow(582, 146, 500, 188),
        box(370, 282, 150, 54, "激活", "如 ReLU", "#dcfce7", "#22c55e", delay="0.68s"),
        arrow(445, 250, 445, 280),
        '  <text x="30" y="200" class="label">一层 m 个神经元、输入 d 维：参数 = m × (d + 1)</text>',
        '  <text x="640" y="212" class="note">d = 4 时每个神经元 5 个参数</text>',
        '  <text x="640" y="232" class="note">m = 3 时共 15 个</text>',
        '  <g class="count" data-anim="1"><text x="30" y="272" class="mono" fill="#4338CA">3 × (4 + 1) = 15</text></g>',
        '  <text x="30" y="368" class="note">偏置不是一个「额外神经元」，它是每个神经元自带的一个可学习常数——加它才让分界线能平移。</text>',
    ]
)

# ============================ 7. ch6 异或 ============================
xor_style = """    .sep{animation:sep 5s ease-in-out infinite;}
    @keyframes sep{0%,35%{opacity:.25;}55%,100%{opacity:1;}}
"""
xor_body = "\n".join(
    [
        marker(),
        '  <text x="250" y="100" text-anchor="middle" class="label">单个线性层：一条线分不开</text>',
        '  <text x="730" y="100" text-anchor="middle" class="label">加一层隐藏单元：两条线拼出区域</text>',
        '  <circle cx="130" cy="180" r="9" fill="#22c55e"/>',
        '  <text x="146" y="185" class="note">(0,0) → 0</text>',
        '  <circle cx="330" cy="180" r="9" fill="#ef4444"/>',
        '  <text x="346" y="185" class="note">(0,1) → 1</text>',
        '  <circle cx="130" cy="300" r="9" fill="#ef4444"/>',
        '  <text x="146" y="305" class="note">(1,0) → 1</text>',
        '  <circle cx="330" cy="300" r="9" fill="#22c55e"/>',
        '  <text x="346" y="305" class="note">(1,1) → 0</text>',
        '  <line x1="80" y1="240" x2="380" y2="240" stroke="#4F46E5" stroke-width="2.5"/>',
        '  <g class="sep" data-anim="1"><line x1="230" y1="130" x2="230" y2="350" stroke="#22c55e" stroke-width="2"/></g>',
        '  <g class="sep" data-anim="1" style="animation-delay:.4s"><line x1="600" y1="240" x2="860" y2="240" stroke="#22c55e" stroke-width="2"/></g>',
        '  <text x="470" y="150" class="note">任何一条直线都无法让两个绿点同侧、两个红点异侧</text>',
        '  <text x="600" y="150" class="note">两个隐藏单元各画一条线</text>',
        '  <text x="600" y="170" class="note">它们的「与」就是可分区域</text>',
        '  <text x="700" y="290" class="note">隐藏层的意义：把「一条线」变成「若干条线的组合」</text>',
        '  <text x="30" y="392" class="note">所以异或是「必须有隐藏层」的最小例子；也解释了为什么深度比宽度更省参数。</text>',
    ]
)

# ============================ 8. ch7 SwiGLU ============================
swiglu_style = """    .gate{animation:gateSwing 5s ease-in-out infinite;}
    @keyframes gateSwing{0%,100%{transform:translateY(0);}50%{transform:translateY(-8px);}}
    .mul{animation:mulPulse 5s ease-in-out infinite;}
    @keyframes mulPulse{0%,40%{opacity:.4;}60%,100%{opacity:1;}}
"""
swiglu_body = "\n".join(
    [
        marker(),
        box(30, 140, 180, 64, "x", "输入", "#f1f5f9", "#94a3b8", delay="0.00s"),
        box(250, 84, 200, 62, "W₁ · x", "升维到 4d", "#e0f2fe", "#3b82f6", delay="0.18s"),
        box(250, 196, 200, 62, "W₃ · x", "另一路", "#e0f2fe", "#3b82f6", delay="0.36s"),
        box(490, 84, 180, 62, "SiLU(·)", "门控信号 0~1", "#fef3c7", "#f59e0b", delay="0.54s"),
        box(700, 140, 100, 64, "⊙", "逐元素乘", "#eef2ff", "#4F46E5", delay="0.72s"),
        box(830, 140, 140, 64, "W₂ · ·", "降回 d", "#dcfce7", "#22c55e", delay="0.90s"),
        arrow(210, 172, 248, 120),
        arrow(210, 172, 248, 226),
        arrow(450, 115, 488, 115),
        arrow(670, 115, 698, 150),
        arrow(800, 172, 828, 172),
        '  <g class="gate" data-anim="1"><text x="490" y="180" class="note">门控像阀门：负数接近 0，正数近似原值</text></g>',
        '  <g class="mul" data-anim="1"><text x="700" y="226" class="note">乘完再降维，参数量约 3 × d × 4d</text></g>',
        '  <text x="30" y="300" class="note">对比 ReLU 版 FFN（两个矩阵）：SwiGLU 多一个矩阵，但同样参数量下效果更好——这是 Llama 系列选它的原因。</text>',
        '  <text x="30" y="326" class="note">「门控」不是注意力：它只看当前位置，不看别的 token。</text>',
    ]
)

# ========================= 9. ch8 CE vs MSE ==============================
loss_style = """    .grad{animation:gradFade 4.4s ease-in-out infinite;}
    @keyframes gradFade{0%,45%{opacity:.3;}65%,100%{opacity:1;}}
"""
loss_body = "\n".join(
    [
        marker(),
        box(30, 92, 200, 64, "logits", "未归一化分数", "#f1f5f9", "#94a3b8", delay="0.00s"),
        box(270, 60, 200, 60, "softmax → p", "概率", "#dcfce7", "#22c55e", delay="0.18s"),
        box(270, 148, 200, 60, "sigmoid → p", "逐类独立", "#fef3c7", "#f59e0b", delay="0.36s"),
        box(
            510, 60, 220, 60, "交叉熵 −log p_y", "梯度 = p − y", "#eef2ff", "#4F46E5", delay="0.54s"
        ),
        box(
            510,
            148,
            220,
            60,
            "MSE (p − y)²",
            "梯度被 sigmoid 压扁",
            "#fee2e2",
            "#ef4444",
            delay="0.72s",
        ),
        arrow(230, 124, 268, 92),
        arrow(230, 124, 268, 176),
        arrow(470, 90, 508, 90),
        arrow(470, 178, 508, 178),
        '  <text x="30" y="248" class="label">为什么分类用交叉熵</text>',
        '  <g class="grad" data-anim="1"><text x="30" y="274" class="note">交叉熵 + softmax 的梯度是线性的 p − y：错得越离谱，修正越大</text></g>',
        '  <text x="30" y="298" class="note">MSE + sigmoid 的梯度里带着 p(1−p)：p 接近 0 或 1 时梯度趋近 0，正是最该学的时候学不动</text>',
        box(
            30,
            320,
            940,
            52,
            "回归用 MSE，分类用交叉熵",
            "损失函数选错，优化器再好也白搭",
            "#f1f5f9",
            "#94a3b8",
        ),
    ]
)

# ========================= 10. ch11 n-gram 平滑 ==========================
smooth_style = """    .smooth{animation:appear 5.2s ease-in-out infinite;}
    @keyframes appear{0%,45%{opacity:.15;}65%,100%{opacity:1;}}
"""
smooth_body = "\n".join(
    [
        marker(),
        '  <text x="30" y="100" class="label">语料：小猫 / 喜欢 / 吃 / 鱼 / 和 / 睡觉（「鱼 和」出现 0 次）</text>',
        box(
            30,
            118,
            300,
            84,
            "原始 MLE",
            "P(和 | 鱼) = 0 / 4 = 0",
            "#fee2e2",
            "#ef4444",
            delay="0.00s",
        ),
        box(
            360,
            118,
            300,
            84,
            "加一平滑",
            "(0 + 1) / (4 + 6) ≈ 0.14",
            "#dcfce7",
            "#22c55e",
            delay="0.18s",
        ),
        box(
            690,
            118,
            280,
            84,
            "回退（interpolation）",
            "0.7 × 二元 + 0.3 × 一元",
            "#e0f2fe",
            "#3b82f6",
            delay="0.36s",
        ),
        '  <g class="smooth" data-anim="1"><text x="30" y="248" class="note">原始 MLE 的问题：只要没出现过一次，概率就是 0——整句概率被一个 0 抹成 0</text></g>',
        '  <text x="30" y="272" class="note">加一的代价：给从未出现的组合分配了概率，分母要加词表大小（这里 6）</text>',
        '  <text x="30" y="296" class="note">回退比加一更平滑：高频组合信二元，低频组合退到一元，长尾不会被硬抹平</text>',
        '  <rect x="30" y="318" width="940" height="18" rx="9" fill="#E2DED7"/>',
        '  <rect x="30" y="318" width="560" height="18" rx="9" fill="#ef4444" opacity="0.8"/>',
        '  <text x="606" y="332" class="note">零概率带来的「整句归零」</text>',
        '  <rect x="30" y="344" width="940" height="18" rx="9" fill="#E2DED7"/>',
        '  <rect x="30" y="344" width="900" height="18" rx="9" fill="#22c55e" opacity="0.8"/>',
        '  <text x="600" y="358" class="note" fill="#15803D">平滑后仍然稀疏，但不再是 0</text>',
        '  <text x="30" y="392" class="note">这也是今天「词表外 token」与「退避」的源头：神经网络用 softmax 取代了计数，但零概率问题换了形式继续存在。</text>',
    ]
)

DIAGRAMS = [
    (
        "softmax-temperature.svg",
        "温度如何改变概率分布",
        "logits 固定为 [2.0, 1.0, 0.5]；T 越小越尖，越大越平",
        460,
        temp_style,
        "ch5",
        "温度 T 对 softmax 分布的影响：T=0.5 更尖、T=1.0 适中、T=2.0 更平",
        "同一组 logits（`[2.0, 1.0, 0.5]`）在 T=0.5 / 1.0 / 2.0 下的概率分布：温度只改分母，不改排序；T→0 接近 one-hot，T 变大则被拉平。",
    ),
    (
        "gradient-accumulation.svg",
        "梯度累积：小显存换大 batch",
        "4 个 micro-batch × 8 条 = 逻辑 batch 32",
        450,
        acc_style,
        "basics",
        "梯度累积：4 个 micro-batch 累加后统一 step，等效 batch = 32",
        "显存不够时的正确做法：4 个 micro-batch 各 8 条，梯度累加后一次 `step()`，等效 batch = 32。分母必须是本组累计样本数，否则等效学习率被放大 4 倍。",
    ),
    (
        "vector-evolution.svg",
        "从编号到向量",
        "编号 → one-hot → 稠密向量 → 相似度",
        400,
        vec_style,
        "ch2",
        "从词表编号到 one-hot 再到稠密向量，最后用点积/余弦度量相似度",
        "为什么必须有稠密向量：编号没有距离概念，one-hot 的内积恒为 0、余弦无定义；学出来的向量才有「近/远」。",
    ),
    (
        "linear-transform-zoo.svg",
        "线性变换的三种基本形状",
        "缩放、剪切、旋转都保直线、保原点",
        420,
        zoo_style,
        "ch3",
        "线性变换的三种基本形状：缩放（面积变）、剪切（面积不变）、旋转（保长度）",
        "线性层能做的全部几何：缩放改变面积、剪切保持面积、旋转保持长度——三者都保直线与原点，所以单靠它无法弯曲。",
    ),
    (
        "two-linear-layers.svg",
        "两层线性仍是一层",
        "W₂(W₁x+b₁)+b₂ 仍是仿射变换",
        400,
        twolin_style,
        "ch3",
        "两个连续线性层复合后仍等价于单个线性层，除非中间加非线性",
        "`W₂(W₁x + b₁) + b₂` 化简后仍是「一个矩阵 + 一个向量」：不加激活时，深度换来的是参数量而不是表达能力。",
    ),
    (
        "neuron-layer.svg",
        "一个神经元的参数",
        "m 个神经元、d 维输入：m×(d+1)",
        400,
        neuron_style,
        "ch6",
        "一个线性层的参数量：m 个神经元 × (d 维输入 + 1 个偏置)",
        "参数量 = `m × (d + 1)`：偏置是每个神经元自带的可学习常数，不是额外神经元，它让分界线能平移。",
    ),
    (
        "xor-hidden-layer.svg",
        "为什么异或需要隐藏层",
        "一条线分不开，两条线拼出区域",
        420,
        xor_style,
        "ch6",
        "异或问题：单个线性层无法分开，加隐藏层后由若干半平面组合出可分区域",
        "异或是最小的「必须有隐藏层」例子：任何一条直线都无法让两个绿点同侧、两个红点异侧；两个隐藏单元各画一条线，组合后才可分。",
    ),
    (
        "swiglu-gating.svg",
        "SwiGLU 的门控结构",
        "W₁·x 过 SiLU 当门，与 W₃·x 逐元素相乘",
        380,
        swiglu_style,
        "ch7",
        "SwiGLU 前馈层的门控结构：一路做门控、一路做候选，逐元素相乘后降维",
        "SwiGLU 的「门」是逐元素阀门：`SiLU(W₁x)` 乘 `W₃x` 再降维。门控只看当前位置，不是注意力；同样参数量下效果优于 ReLU 版 FFN。",
    ),
    (
        "loss-logits-vs-prob.svg",
        "交叉熵与 MSE 的梯度差异",
        "交叉熵梯度 p−y；MSE 被 sigmoid 夹扁",
        400,
        loss_style,
        "ch8",
        "交叉熵与 MSE 在分类任务上的梯度差异：交叉熵梯度为 p−y，MSE 梯度被 sigmoid 压扁",
        "分类用交叉熵的原因在梯度：`softmax + CE` 的梯度是线性的 `p − y`，错得越离谱修正越大；`sigmoid + MSE` 的梯度含 `p(1−p)`，最该学的时候学不动。",
    ),
    (
        "ngram-smoothing.svg",
        "零概率与平滑",
        "该组合没出现 → 整句概率被 0 抹平",
        410,
        smooth_style,
        "ch11",
        "n-gram 计数模型的零概率问题，以及加一平滑与回退插值两种解法",
        "原始 MLE 只要没出现过一次概率就是 0，整句概率被一个 0 抹成 0；加一平滑与回退插值都是让长尾不再是 0 的手段。",
    ),
]


BODIES = {
    "softmax-temperature.svg": temp_body,
    "gradient-accumulation.svg": acc_body,
    "vector-evolution.svg": vec_body,
    "linear-transform-zoo.svg": zoo_body,
    "two-linear-layers.svg": twolin_body,
    "neuron-layer.svg": neuron_body,
    "xor-hidden-layer.svg": xor_body,
    "swiglu-gating.svg": swiglu_body,
    "loss-logits-vs-prob.svg": loss_body,
    "ngram-smoothing.svg": smooth_body,
}


def insert_figure(chapter: str, name: str, alt: str, caption: str) -> bool:
    page = CONTENT / f"{chapter}.md"
    text = page.read_text(encoding="utf-8")
    if name in text:
        return False
    figure = (
        '<figure style="margin:24px 0;text-align:center">\n'
        f'  <img src="../diagrams/{name}" alt="{alt}" '
        'style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">\n'
        f'  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">{caption}</figcaption>\n'
        "</figure>\n\n"
    )
    anchor = "## 常见错误"
    if anchor in text:
        idx = text.index(anchor)
    else:
        idx = len(text)
    page.write_text(text[:idx] + figure + text[idx:], encoding="utf-8")
    return True


def main() -> int:
    for name, title, subtitle, height, style, chapter, alt, caption in DIAGRAMS:
        (DIAG / name).write_text(
            doc(title, subtitle, height, style, BODIES[name]), encoding="utf-8"
        )
        inserted = insert_figure(chapter, name, alt, caption)
        print(f"{name} -> {chapter} {'插入' if inserted else '已存在'}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
