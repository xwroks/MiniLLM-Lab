"""补齐审计建议的 30 张图（批 B：ch12/ch12b/ch13/ch14/ch16/ch18/ch19/ch20/ch21，共 13 张）。"""

from __future__ import annotations

import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "scripts" / "audit"))
from build_diagrams_batch_a import box, doc, insert_figure, marker  # noqa: E402

DIAG = ROOT / "docs" / "diagrams"

# ------------------------- ch12 embedding 训练 ---------------------------
emb_style = """    .slide{animation:slide 6s ease-in-out infinite;}
    @keyframes slide{0%,100%{transform:translateX(0);}50%{transform:translateX(46px);}}
"""
emb_body = "\n".join(
    [
        marker(),
        box(
            30,
            92,
            300,
            96,
            "Skip-gram",
            "中心词 → 猜上下文：一个样本只更新 2w 个输出",
            "#e0f2fe",
            "#3b82f6",
            delay="0.00s",
        ),
        box(
            360,
            92,
            300,
            96,
            "CBOW",
            "上下文 → 猜中心词：把 2w 个向量先平均",
            "#dcfce7",
            "#22c55e",
            delay="0.18s",
        ),
        box(
            690,
            92,
            280,
            96,
            "负采样",
            "不 softmax 全词表，只做 1 正 + k 负",
            "#fef3c7",
            "#f59e0b",
            delay="0.36s",
        ),
        '  <g class="slide" data-anim="1"><rect x="60" y="220" width="60" height="34" rx="6" fill="#3b82f6" opacity="0.85"/>'
        '<text x="90" y="242" text-anchor="middle" class="note" fill="#ffffff">小猫</text></g>',
        '  <text x="30" y="276" class="label">滑动窗口：中心词固定，上下文在窗口内取值</text>',
        '  <text x="150" y="242" class="note">← 2w 个邻居</text>',
        '  <text x="30" y="330" class="note">两种方向算的是同一个矩阵的两侧：Skip-gram 用「中心」当输入，CBOW 用「邻居平均」当输入。</text>',
        '  <text x="30" y="356" class="note">不训练负采样时，每个样本都要对全词表做 softmax——那是 O(V) 的代价，也是 word2vec 能规模化训练的关键改动。</text>',
    ]
)

# ------------------------- ch12b 为什么需要 RNN --------------------------
wvr_style = """    .grow{animation:growW 5s ease-in-out infinite;}
    @keyframes growW{0%,100%{width:120px;}50%{width:420px;}}
"""
wvr_body = "\n".join(
    [
        marker(),
        box(
            30,
            92,
            300,
            90,
            "FFNN 定长窗口",
            "只看最近 k 个词：k 越大参数越多",
            "#fee2e2",
            "#ef4444",
            delay="0.00s",
        ),
        box(
            360,
            92,
            300,
            90,
            "RNN 隐藏状态",
            "把历史压进 h_t，参数与长度无关",
            "#dcfce7",
            "#22c55e",
            delay="0.18s",
        ),
        box(
            690,
            92,
            280,
            90,
            "注意力",
            "直接看全部历史，可并行",
            "#e0f2fe",
            "#3b82f6",
            delay="0.36s",
        ),
        '  <text x="30" y="214" class="label">同一个句子里「它」指谁：窗口越大越可能看到先行词</text>',
        '  <rect x="30" y="230" width="120" height="26" rx="6" fill="#ef4444" opacity="0.75" class="grow" data-anim="1"/>',
        '  <text x="160" y="248" class="note">k = 3 时看不到 20 个词之前的「小猫」</text>',
        '  <rect x="30" y="268" width="120" height="26" rx="6" fill="#22c55e" opacity="0.75" class="grow" data-anim="1" style="animation-delay:.4s"/>',
        '  <text x="160" y="286" class="note">h_t 理论上携带全部历史，但会衰减（见下一张图）</text>',
        '  <text x="30" y="330" class="note">三条路的共同点：都在解决「如何把变长历史用进当前预测」；差别是代价——窗口是参数、RNN 是串行、注意力是显存。</text>',
    ]
)

# ------------------------- ch13 梯度消失 ---------------------------
gv_style = """    .fade{animation:fadeSeq 5s ease-in-out infinite;}
    @keyframes fadeSeq{0%,100%{opacity:1;}50%{opacity:.25;}}
"""
gv_body = "\n".join(
    [marker()]
    + [
        f'  <rect x="{60 + i * 110}" y="{120 - i * 14}" width="80" height="{80 - i * 6}" fill="#dbeafe" stroke="#3b82f6" stroke-width="1.25" class="fade" data-anim="1" style="animation-delay:{i * 0.15:.2f}s"/>'
        for i in range(6)
    ]
    + [
        f'  <text x="{100 + i * 110}" y="{170 - i * 14}" text-anchor="middle" class="note">h{i + 1}</text>'
        for i in range(6)
    ]
    + [
        '  <line x1="60" y1="230" x2="720" y2="230" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <text x="30" y="270" class="label">梯度 = 每步的 Wᵀ · 激活导数连乘</text>',
        box(
            30, 286, 420, 70, "w = 0.9", "0.9^20 ≈ 0.12：还能学", "#fef3c7", "#f59e0b", delay="0.9s"
        ),
        box(
            470,
            286,
            420,
            70,
            "w = 0.99",
            "0.99^20 ≈ 0.82；0.99^100 ≈ 0.37 才开始疼",
            "#fee2e2",
            "#ef4444",
            delay="1.1s",
        ),
        '  <text x="30" y="392" class="note">连乘是根因：小于 1 的权重连乘会衰减，大于 1 会爆炸。截断梯度能防爆，但不能凭空恢复消失的信息。</text>',
        '  <text x="30" y="416" class="note">这就是 LSTM/GRU 用「加法」更新单元状态、以及残差连接存在的理由：给梯度一条不衰减的路径。</text>',
    ]
)

# ------------------------- ch13 GRU vs LSTM ---------------------------
gru_style = """    .gate{animation:gateBlink 4.4s ease-in-out infinite;}
    @keyframes gateBlink{0%,100%{opacity:.4;}50%{opacity:1;}}
"""
gru_body = "\n".join(
    [
        marker(),
        box(
            30,
            92,
            420,
            130,
            "GRU：2 个门",
            "更新门 z / 重置门 r；状态 C 就是 h",
            "#dcfce7",
            "#22c55e",
            delay="0.00s",
        ),
        box(
            480,
            92,
            480,
            130,
            "LSTM：3 个门 + 单元状态",
            "遗忘 f / 输入 i / 输出 o；h 与 C 分开",
            "#e0f2fe",
            "#3b82f6",
            delay="0.18s",
        ),
        '  <g class="gate" data-anim="1"><text x="240" y="150" text-anchor="middle" class="note">h_t = (1−z) ⊙ h_{t−1} + z ⊙ h̃</text></g>',
        '  <g class="gate" data-anim="1" style="animation-delay:.3s"><text x="720" y="150" text-anchor="middle" class="note">C_t = f ⊙ C_{t−1} + i ⊙ g</text></g>',
        '  <text x="240" y="176" text-anchor="middle" class="note">参数少约 25%，短序列常更快收敛</text>',
        '  <text x="720" y="176" text-anchor="middle" class="note">多一条「长期记忆」通道，长依赖更稳</text>',
        '  <text x="30" y="262" class="label">选型不是「谁更先进」，而是「你要多长的记忆」</text>',
        '  <text x="30" y="288" class="note">GRU 把 h 与 C 合并，省一个门：任务依赖跨度短、数据少时更划算</text>',
        '  <text x="30" y="312" class="note">LSTM 把 C 单独留着，遗忘门可以「几乎不清空」：跨度长、信噪比低时更稳</text>',
        box(
            30,
            332,
            930,
            52,
            "两者都靠「加法 + 门控」绕开连乘",
            "这才是它们比朴素 RNN 强的根本原因",
            "#f1f5f9",
            "#94a3b8",
        ),
    ]
)

# ------------------------- ch14 注意力矩阵 ---------------------------
attn_style = """    .row{animation:rowScan 6.4s ease-in-out infinite;}
    @keyframes rowScan{0%,14%{opacity:1;}16%,100%{opacity:.25;}}
"""
cells = []
toks = ["小猫", "很", "喜欢", "吃", "鱼"]
for i in range(5):
    for j in range(5):
        shade = 0.06 if j > i else 0.10 + 0.18 * (i - j + 1)
        cells.append(
            f'  <rect x="{220 + j * 54}" y="{110 + i * 40}" width="48" height="34" rx="4" fill="#4F46E5" opacity="{min(shade, 0.95):.2f}"/>'
        )
attn_body = "\n".join(
    [marker()]
    + [
        f'  <text x="{200}" y="{128 + i * 40}" text-anchor="end" class="note">{t}</text>'
        for i, t in enumerate(toks)
    ]
    + [
        f'  <text x="{244 + j * 54}" y="100" text-anchor="middle" class="note">{t}</text>'
        for j, t in enumerate(toks)
    ]
    + cells
    + [
        '  <rect class="row" data-anim="1" x="216" y="106" width="280" height="42" rx="5" fill="none" stroke="#B45309" stroke-width="2"/>',
        '  <text x="520" y="120" class="label">上三角为灰 = 被因果掩码挡住（权重 0）</text>',
        '  <text x="520" y="146" class="label">每行和为 1：这是 softmax 的结果，不是原始打分</text>',
        '  <text x="520" y="172" class="label">扫描框演示「逐行算 query」</text>',
        '  <text x="30" y="330" class="note">矩阵形状是「序列长度 × 序列长度」：这也是长上下文显存涨得快的直接原因之一。</text>',
        '  <text x="30" y="356" class="note">图里颜色的深浅只表示权重大小，不代表语义「更重要」——重要性要靠下游任务验证。</text>',
        '  <text x="30" y="382" class="note">同一句话在不同头里会得到不同矩阵，见下一张图。</text>',
    ]
)

# ------------------------- ch14 多头权重 ---------------------------
mh_style = """    .head{animation:headCycle 6s ease-in-out infinite;}
    @keyframes headCycle{0%,25%{opacity:1;}40%,100%{opacity:.3;}}
"""
mh_body = "\n".join(
    [
        marker(),
        box(30, 92, 210, 120, "头 1：位置", "看相邻词", "#e0f2fe", "#3b82f6", delay="0.00s"),
        box(260, 92, 210, 120, "头 2：句法", "看主谓 / 动宾", "#dcfce7", "#22c55e", delay="0.18s"),
        box(490, 92, 210, 120, "头 3：指代", "看「它」指向谁", "#fef3c7", "#f59e0b", delay="0.36s"),
        box(
            720,
            92,
            250,
            120,
            "拼接后线性投影",
            "W_O 把多头合回 d",
            "#f1f5f9",
            "#94a3b8",
            delay="0.54s",
        ),
        '  <rect class="head" data-anim="1" x="26" y="88" width="218" height="128" rx="10" fill="none" stroke="#3b82f6" stroke-width="2"/>',
        '  <text x="30" y="248" class="note">每个头的 Q/K/V 各有一组自己的投影：同一个 token 在不同头里被问不同的问题</text>',
        '  <text x="30" y="272" class="note">总计算量 = 头数 × 每头维度²，与单头 d² 相当——多头不是简单地把计算量翻倍</text>',
        '  <text x="30" y="296" class="note">图里三个头的分工是「常见观测」而非保证：实际分工要靠可视化验证</text>',
        box(
            30,
            316,
            940,
            44,
            "d = 512、8 头 → 每头 64 维",
            "头数是超参数，不是越多越好",
            "#f1f5f9",
            "#94a3b8",
        ),
    ]
)

# ------------------------- ch16 BPE ---------------------------
bpe_style = """    .merge{animation:mergeFlash 5.4s ease-in-out infinite;}
    @keyframes mergeFlash{0%,100%{opacity:.35;}50%{opacity:1;}}
"""
bpe_body = "\n".join(
    [
        marker(),
        '  <text x="30" y="100" class="label">初始：按字符切</text>',
        '  <text x="30" y="130" class="mono">u n h a p p y</text>',
        '  <text x="30" y="164" class="label">第 1 次合并：最高频对 (u, n) → un</text>',
        '  <text x="30" y="194" class="mono">un h a p p y</text>',
        '  <text x="30" y="228" class="label">第 2 次：最高频对 (p, y) → py</text>',
        '  <text x="30" y="258" class="mono">un h a p py</text>',
        '  <text x="30" y="292" class="label">继续：happy 合体（若它在语料里够常见）</text>',
        '  <text x="30" y="322" class="mono">un happy</text>',
        '  <g class="merge" data-anim="1"><rect x="520" y="106" width="180" height="30" rx="6" fill="#fee2e2" stroke="#ef4444" stroke-width="1.25"/>'
        '<text x="610" y="126" text-anchor="middle" class="note">unhappy = 生僻 → 碎成多段</text></g>',
        '  <g class="merge" data-anim="1" style="animation-delay:.4s"><rect x="520" y="150" width="180" height="30" rx="6" fill="#dcfce7" stroke="#22c55e" stroke-width="1.25"/>'
        '<text x="610" y="170" text-anchor="middle" class="note">happy = 高频 → 一段</text></g>',
        '  <text x="520" y="206" class="note">词表大小是唯一旋钮：越大，常见词越完整、生僻词越碎</text>',
        '  <text x="520" y="230" class="note">合并规则按频次贪心生成，与语言无关：中文同样被切成常见字组</text>',
        '  <text x="520" y="254" class="note">代价：词表外的形态永远需要多段拼，长度与信息密度要权衡</text>',
        '  <text x="30" y="368" class="note">BPE 不解决「词义」问题：它只决定切分粒度。语义仍由后面的 embedding 与注意力学出来。</text>',
    ]
)

# ------------------------- ch18 shift 一位 ---------------------------
shift_style = """    .shift{animation:shiftSlide 4.6s ease-in-out infinite;}
    @keyframes shiftSlide{0%,100%{transform:translateX(0);}50%{transform:translateX(56px);}}
"""
shift_body = "\n".join(
    [
        marker(),
        '  <text x="30" y="104" class="label">原始 token 序列</text>',
    ]
    + [
        f'  <rect x="{60 + i * 90}" y="120" width="80" height="36" rx="6" fill="#dbeafe" stroke="#3b82f6" stroke-width="1.25"/>'
        f'<text x="{100 + i * 90}" y="144" text-anchor="middle" class="note">{t}</text>'
        for i, t in enumerate(["小猫", "很", "喜欢", "吃", "鱼", "。"])
    ]
    + [
        '  <g class="shift" data-anim="1"><path d="M 60 176 L 520 176" stroke="#4F46E5" stroke-width="2" stroke-dasharray="6 4" marker-end="url(#a)"/></g>',
        '  <text x="540" y="182" class="note">整体左移一位</text>',
        '  <text x="30" y="222" class="label">输入（模型看到的）</text>',
    ]
    + [
        f'  <rect x="{60 + i * 90}" y="236" width="80" height="36" rx="6" fill="#dcfce7" stroke="#22c55e" stroke-width="1.25"/>'
        f'<text x="{100 + i * 90}" y="260" text-anchor="middle" class="note">{t}</text>'
        for i, t in enumerate(["小猫", "很", "喜欢", "吃", "鱼"])
    ]
    + [
        '  <text x="30" y="316" class="label">标签（要预测的）</text>',
    ]
    + [
        f'  <rect x="{60 + i * 90}" y="330" width="80" height="36" rx="6" fill="#fef3c7" stroke="#f59e0b" stroke-width="1.25"/>'
        f'<text x="{100 + i * 90}" y="354" text-anchor="middle" class="note">{t}</text>'
        for i, t in enumerate(["很", "喜欢", "吃", "鱼", "。"])
    ]
    + [
        '  <text x="30" y="404" class="note">同一个序列，一张卡上是「输入 = x[:-1]、标签 = x[1:]」：监督信号是白送的，不需要人工标注。</text>',
        '  <text x="30" y="428" class="note">所以「预测下一个词」是把整个语料变成训练数据的最省事办法——也是预训练能规模化的原因。</text>',
    ]
)

# ------------------------- ch18 打包分桶 ---------------------------
pack_style = """    .bucket{animation:bucketRise 4.4s ease-in-out infinite;}
    @keyframes bucketRise{0%,100%{transform:translateY(0);}50%{transform:translateY(-8px);}}
"""
pack_body = "\n".join(
    [
        marker(),
        '  <text x="30" y="100" class="label">不打包：每条单独 padding 到 max_len → 40% 是无效槽位</text>',
        '  <rect x="30" y="112" width="900" height="34" rx="6" fill="#E2DED7"/>',
        '  <rect x="30" y="112" width="360" height="34" rx="6" fill="#93c5fd"/>',
        '  <text x="210" y="134" text-anchor="middle" class="note">样本 A（120 token）</text>',
        '  <text x="600" y="134" text-anchor="middle" class="note">padding：算力与显存白烧</text>',
        '  <text x="30" y="182" class="label">打包：多条首尾相接，只在批次内对齐</text>',
        '  <rect x="30" y="194" width="900" height="34" rx="6" fill="#dcfce7"/>',
        '  <rect x="30" y="194" width="250" height="34" fill="#86efac"/>',
        '  <rect x="280" y="194" width="200" height="34" fill="#4ade80"/>',
        '  <rect x="480" y="194" width="180" height="34" fill="#22c55e"/>',
        '  <rect x="660" y="194" width="270" height="34" fill="#16a34a"/>',
        '  <text x="30" y="256" class="label">分桶：按长度排序后成组，桶内长度接近 → padding 只剩 5%</text>',
        '  <g class="bucket" data-anim="1"><rect x="30" y="270" width="290" height="46" rx="6" fill="#e0f2fe" stroke="#3b82f6" stroke-width="1.25"/>'
        '<text x="175" y="298" text-anchor="middle" class="note">短样本桶（≤64）</text></g>',
        '  <g class="bucket" data-anim="1" style="animation-delay:.2s"><rect x="350" y="270" width="290" height="46" rx="6" fill="#e0f2fe" stroke="#3b82f6" stroke-width="1.25"/>'
        '<text x="495" y="298" text-anchor="middle" class="note">中样本桶（≤256）</text></g>',
        '  <g class="bucket" data-anim="1" style="animation-delay:.4s"><rect x="670" y="270" width="270" height="46" rx="6" fill="#e0f2fe" stroke="#3b82f6" stroke-width="1.25"/>'
        '<text x="805" y="298" text-anchor="middle" class="note">长样本桶（≤1024）</text></g>',
        '  <text x="30" y="352" class="note">打包要注意「跨样本注意力」：需要块对角掩码或重置位置编码，否则第二条样本会「看到」第一条。</text>',
        '  <text x="30" y="376" class="note">这也是同一份数据在不同实现里速度差几倍、结果还略有差异的常见来源。</text>',
    ]
)

# ------------------------- ch19 模板差值法 ---------------------------
tmpl_style = """    .chip{font-size:12px;font-weight:700;fill:#4338CA}
    .bar{font-size:12px;font-weight:600;fill:#1A1F2E}
    .bar-inv{font-size:12px;font-weight:700;fill:#FFFFFF}
"""
tmpl_body = "\n".join(
    [
        marker(),
        '  <text x="30" y="96" class="label">同一套 ChatML 模板：角色名是普通文本，&lt;|im_start|&gt; / &lt;|im_end|&gt; 是特殊 token</text>',
        '  <rect x="30" y="106" width="940" height="120" rx="8" fill="#FFFFFF" stroke="#CBD5E1" stroke-width="1.25"/>',
        '  <text x="44" y="126" class="mono">&lt;|im_start|&gt;system  你是 MiniLLM-Lab 的助教。&lt;|im_end|&gt;</text>',
        '  <text x="44" y="148" class="mono">&lt;|im_start|&gt;user  什么是梯度下降？&lt;|im_end|&gt;</text>',
        '  <text x="44" y="170" class="mono">&lt;|im_start|&gt;assistant  &lt;think&gt;  &lt;/think&gt;  沿梯度反方向走一步。&lt;|im_end|&gt;</text>',
        '  <text x="44" y="196" class="note">system / user / assistant 会被切成普通子词；&lt;|im_end|&gt; 同时是本项目的 eos_token（id 2）。</text>',
        '  <text x="30" y="258" class="label">同一套模板渲染两次，逐 token 对齐</text>',
        '  <text x="30" y="284" class="note">prompt 渲染（到上一条为止）</text>',
        '  <rect x="30" y="292" width="762" height="28" rx="4" fill="#C7D2FE"/>',
        '  <text x="411" y="311" text-anchor="middle" class="bar">43 token</text>',
        '  <text x="808" y="311" class="note">作为公共前缀</text>',
        '  <text x="30" y="345" class="note">full 渲染（到这条 assistant 回复为止）</text>',
        '  <rect x="30" y="353" width="762" height="28" rx="4" fill="#C7D2FE"/>',
        '  <text x="411" y="372" text-anchor="middle" class="bar">43 token 公共前缀</text>',
        '  <rect x="792" y="353" width="178" height="28" fill="#4F46E5"/>',
        '  <text x="881" y="372" text-anchor="middle" class="bar-inv">10 token 差集</text>',
        '  <line x1="792" y1="286" x2="792" y2="353" stroke="#94A3B8" stroke-width="1.5" stroke-dasharray="5 4"/>',
        '  <text x="30" y="406" class="note">full 严格以 prompt 为前缀：逐 token 对齐后，多出的 10 个 token 就是本次 assistant 回复；前缀对不齐的样本直接跳过。</text>',
        '  <text x="30" y="428" class="note">训练时只做一次前向：整句 53 个 token，prompt 段 label = −100，只有差集 10 个 token 计入 loss。</text>',
    ]
)

# ------------------------- ch20 DPO margin ---------------------------
margin_style = """    .marg{animation:margSlide 4.8s ease-in-out infinite;}
    @keyframes margSlide{0%,100%{transform:translateX(0);}50%{transform:translateX(60px);}}
"""
margin_body = "\n".join(
    [
        marker(),
        '  <line x1="60" y1="240" x2="940" y2="240" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <text x="60" y="266" class="note">log π(chosen) − log π(rejected)</text>',
        '  <line x1="60" y1="240" x2="60" y2="110" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <text x="66" y="106" class="note">概率差</text>',
        '  <path d="M 60 236 C 260 210, 480 150, 940 128" fill="none" stroke="#4F46E5" stroke-width="2.5"/>',
        '  <g class="marg" data-anim="1"><circle cx="520" cy="168" r="6" fill="#ef4444"/>'
        '<text x="536" y="164" class="note" fill="#B91C1C">margin ≈ 0：模型还分不清好坏</text></g>',
        '  <text x="30" y="304" class="label">DPO 不训练奖励模型，直接用偏好对构造损失</text>',
        '  <text x="30" y="330" class="note">目标：让 chosen 的概率上升、rejected 下降，同时用参考模型 KL 约束防止跑偏</text>',
        '  <text x="30" y="354" class="note">margin 越接近 0，样本越「难」；全是简单样本时梯度很小，训练看起来停滞</text>',
        box(
            30,
            374,
            940,
            44,
            "β 控制「离参考模型多远」",
            "β 小 → 学得猛但易跑偏；β 大 → 稳但欠拟合",
            "#fef3c7",
            "#f59e0b",
        ),
    ]
)

# ------------------------- ch20 β 三档 ---------------------------
beta_style = """    .curve{stroke-dasharray:2000;stroke-dashoffset:2000;animation:draw 2.4s ease-out forwards;}
    @keyframes draw{to{stroke-dashoffset:0;}}
"""
beta_body = "\n".join(
    [
        marker(),
        '  <line x1="80" y1="300" x2="940" y2="300" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <line x1="80" y1="300" x2="80" y2="110" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <text x="930" y="322" text-anchor="end" class="note">训练步 →</text>',
        '  <text x="86" y="106" class="note">偏好准确率</text>',
        '  <path class="curve" data-anim="1" d="M 80 280 C 260 190, 520 150, 930 140" fill="none" stroke="#94a3b8" stroke-width="2"/>',
        '  <text x="836" y="132" class="note">β = 0.1：学得快，易偏离参考模型</text>',
        '  <path class="curve" data-anim="1" style="animation-delay:.2s" d="M 80 284 C 300 220, 560 186, 930 178" fill="none" stroke="#4F46E5" stroke-width="2.5"/>',
        '  <text x="836" y="172" class="note" fill="#4338CA">β = 0.3（常用起点）</text>',
        '  <path class="curve" data-anim="1" style="animation-delay:.4s" d="M 80 288 C 320 258, 600 236, 930 228" fill="none" stroke="#22c55e" stroke-width="2"/>',
        '  <text x="836" y="222" class="note" fill="#15803D">β = 0.7：稳，但可能欠拟合</text>',
        '  <text x="30" y="352" class="note">β 不是「越大越好」：它买的是稳定性，付的是收敛速度与最终拟合度。</text>',
        '  <text x="30" y="376" class="note">调 β 前先确认偏好数据质量：垃圾偏好对上调 β 只会把模型锁死在「平均答案」。</text>',
    ]
)

# ------------------------- ch21 KV 增长 ---------------------------
kvg_style = """    .grow{transform-box:fill-box;transform-origin:left center;animation:growX 5s ease-in-out infinite;}
    @keyframes growX{0%,100%{transform:scaleX(1);}50%{transform:scaleX(2.2);}}
"""
kvg_body = "\n".join(
    [
        marker(),
    ]
    + [
        f'  <rect x="30" y="{110 + i * 54}" width="{180 + i * 60}" height="40" rx="5" fill="#4F46E5" opacity="{0.35 + i * 0.12:.2f}"/>'
        f'<text x="40" y="{136 + i * 54}" class="note" fill="#ffffff">第 {i + 1} 步：KV 追加 {i + 1} 个位置</text>'
        for i in range(5)
    ]
    + [
        '  <text x="30" y="404" class="label">每生成一个 token，KV 增长一格；不增长的是权重</text>',
        '  <g class="grow" data-anim="1"><rect x="480" y="110" width="120" height="40" rx="5" fill="#22c55e"/>'
        '<text x="486" y="136" class="note" fill="#ffffff">KV 追加</text></g>',
        '  <text x="500" y="200" class="note">KV Cache 换时间：不做的话每步都要重算整段前缀</text>',
        '  <text x="500" y="224" class="note">代价是显存：长度线性增长，不是常数</text>',
        '  <text x="500" y="248" class="note">这也是「并发 × 长度」共同决定显存的主要原因</text>',
        box(
            30,
            420,
            940,
            44,
            "前缀复用 = KV Cache 的全部价值",
            "它是「用显存换时间」的最典型例子",
            "#f1f5f9",
            "#94a3b8",
        ),
    ]
)

DIAGRAMS = [
    (
        "embedding-training.svg",
        "词向量是怎么训出来的",
        "Skip-gram / CBOW / 负采样三条路线",
        410,
        emb_style,
        "ch12",
        "词向量训练的三条路线：Skip-gram、CBOW 与负采样",
        "两种方向算的是同一个矩阵的两侧：Skip-gram 用中心词当输入，CBOW 用邻居平均当输入；负采样把 O(V) 的 softmax 换成 1 正 k 负。",
    ),
    (
        "window-vs-rnn.svg",
        "定长窗口、RNN 与注意力",
        "三条路解决「用变长历史」的不同代价",
        390,
        wvr_style,
        "ch12b",
        "定长窗口、RNN 隐藏状态与注意力三种用历史方式的代价对比",
        "三条路都在解决「如何把变长历史用进当前预测」：窗口是参数、RNN 是串行、注意力是显存；窗口越大越可能看到先行词，但参数随 k 增长。",
    ),
    (
        "grad-vanish-rnn.svg",
        "梯度消失：连乘是根因",
        "w=0.9 与 w=0.99 的 20/100 步对比",
        450,
        gv_style,
        "ch13",
        "RNN 梯度消失：权重连乘导致远距离梯度衰减，w=0.9 与 w=0.99 的对比",
        "梯度 = 每步 `Wᵀ · 激活导数` 连乘：w=0.9 时 0.9^20≈0.12，w=0.99 要 100 步才开始疼。这就是 LSTM/GRU 用加法更新、残差给梯度开路的理由。",
    ),
    (
        "gru-vs-lstm.svg",
        "GRU 与 LSTM 该怎么选",
        "2 门 vs 3 门；h 合并 vs C 独立",
        410,
        gru_style,
        "ch13",
        "GRU 与 LSTM 的门结构对比：参数少约 25% vs 多一条长期记忆通道",
        "GRU 把 h 与 C 合并、省一个门：依赖跨度短、数据少时更划算；LSTM 的 C 可以「几乎不清空」：跨度长时更稳。两者都靠加法+门控绕开连乘。",
    ),
    (
        "attention-heatmap.svg",
        "注意力矩阵本体",
        "5×5 权重矩阵，上三角被因果掩码挡住",
        410,
        attn_style,
        "ch14",
        "5×5 注意力权重矩阵：行是 query、列是 key，上三角被因果掩码挡住",
        "矩阵每行和为 1（softmax 的结果），上三角为灰表示被因果掩码挡住。形状是「长度×长度」，也是长上下文显存涨得快的直接原因。",
    ),
    (
        "multihead-weights.svg",
        "多头各看什么",
        "三个头的不同权重模式与投影",
        390,
        mh_style,
        "ch14",
        "多头注意力：三个头关注不同关系，最后拼接并经 W_O 投影回 d 维",
        "每个头的 Q/K/V 各有一组自己的投影，同一个 token 在不同头里被问不同问题；总计算量与单头 d² 相当，头数是超参数。",
    ),
    (
        "bpe-merge.svg",
        "BPE 合并过程",
        "高频组合并、生僻词碎成多段",
        410,
        bpe_style,
        "ch16",
        "BPE 的贪心合并过程：高频字符对被合并，生僻形态保持多段",
        "BPE 按频次贪心合并：高频组合并成一段，生僻词碎成多段。词表大小是唯一旋钮——越大常见词越完整、生僻词越碎。",
    ),
    (
        "pretrain-shift.svg",
        "预训练的自监督从哪来",
        "输入 x[:-1]，标签 x[1:]",
        450,
        shift_style,
        "ch18",
        "预训练的自监督信号：同一个序列左移一位，输入是 x[:-1]、标签是 x[1:]",
        "监督信号是白送的：输入 = `x[:-1]`、标签 = `x[1:]`，不需要人工标注。这就是「预测下一个词」能把整个语料变成训练数据、并规模化预训练的原因。",
    ),
    (
        "packing-bucketing.svg",
        "打包与分桶",
        "不打包 40% padding → 打包+分桶 5%",
        410,
        pack_style,
        "ch18",
        "打包与分桶：不打包浪费约 40% 槽位，打包+分桶后降到约 5%",
        "不打包时每条单独 padding 到 `max_len`，约 40% 是无效槽位；打包把多条首尾相接，再按长度分桶，padding 降到约 5%。注意跨样本注意力要块对角掩码。",
    ),
    (
        "sft-template-diff.svg",
        "SFT 模板差值法",
        "用两次渲染的差集切出 assistant 段",
        450,
        tmpl_style,
        "ch19",
        "SFT 模板差值法：full 与 prompt 两次渲染的差集切出 assistant 段；训练一次前向，prompt 段 label 置 −100",
        "同一个样本用同一套模板渲染两次：prompt 渲染到上一条为止，full 渲染到这条回复为止；full 严格以 prompt 为前缀，多出的 token 就是 assistant 段。训练仍只做一次前向，其余 label 置 −100。",
    ),
    (
        "dpo-margin.svg",
        "DPO 的 margin 与 β",
        "偏好对的概率差决定梯度大小",
        440,
        margin_style,
        "ch20",
        "DPO 的 margin：chosen 与 rejected 的对数概率差，margin 接近 0 时样本最难",
        "DPO 不训奖励模型，直接用偏好对：目标是拉大 chosen 的概率、压低 rejected，同时用参考模型 KL 约束。margin 越接近 0 样本越难，全是简单样本时训练看起来停滞。",
    ),
    (
        "dpo-beta.svg",
        "β 三档的取舍",
        "学得快 / 常用起点 / 稳但欠拟合",
        400,
        beta_style,
        "ch20",
        "DPO 的 β 三个档位：0.1 学得快易跑偏、0.3 常用起点、0.7 稳但可能欠拟合",
        "β 买的是稳定性、付的是收敛速度与最终拟合度：β=0.1 学得快易偏离参考模型，0.3 是常用起点，0.7 稳但可能欠拟合。调 β 前先确认偏好数据质量。",
    ),
    (
        "kv-cache-growth.svg",
        "KV Cache 每步增长",
        "换时间不换权重，代价是显存线性增长",
        480,
        kvg_style,
        "ch21",
        "KV Cache 随生成步数逐步追加，权重不变、显存线性增长",
        "每生成一个 token，KV 追加一格；不增长的是权重。KV Cache 用显存换时间：不做的话每步都要重算整段前缀。并发 × 长度共同决定显存。",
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
    "embedding-training.svg": emb_body,
    "window-vs-rnn.svg": wvr_body,
    "grad-vanish-rnn.svg": gv_body,
    "gru-vs-lstm.svg": gru_body,
    "attention-heatmap.svg": attn_body,
    "multihead-weights.svg": mh_body,
    "bpe-merge.svg": bpe_body,
    "pretrain-shift.svg": shift_body,
    "packing-bucketing.svg": pack_body,
    "sft-template-diff.svg": tmpl_body,
    "dpo-margin.svg": margin_body,
    "dpo-beta.svg": beta_body,
    "kv-cache-growth.svg": kvg_body,
}

if __name__ == "__main__":
    sys.exit(main())
