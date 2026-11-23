"""生成 §5 计划的 12 张教学图（统一风格 + 语义动画），并插入对应章节。

每张图都自带：
  <style>（共享关键帧 + 语义关键帧）、@media (prefers-reduced-motion) 降级、
  role="img" + aria-label + <title>、shape-rendering / font-family、合规线宽与配色。
"""

from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DIAG = ROOT / "docs" / "diagrams"
CONTENT = ROOT / "docs" / "v1" / "content"

FONT = "'Segoe UI','Microsoft YaHei',sans-serif"

BASE_STYLE = """  <style>
    .title{font-size:20px;font-weight:700;fill:#1A1F2E;}
    .label{font-size:13px;fill:#5A6172;}
    .note{font-size:12px;fill:#4B5563;}
    .box-title{font-size:14px;font-weight:600;fill:#1A1F2E;}
    .flow{stroke-dasharray:7 5;animation:flow 1.6s linear infinite;}
    @keyframes flow{to{stroke-dashoffset:-24;}}
    .pulse{animation:pulse 3s ease-in-out infinite;}
    @keyframes pulse{0%,100%{opacity:.6;}50%{opacity:1;}}
"""

BASE_DOWN = """    @media (prefers-reduced-motion: reduce){
      .flow{animation:none;stroke-dasharray:none;}
      .pulse{animation:none;opacity:1;}
      [data-anim]{animation:none !important;opacity:1 !important;transform:none !important;}
    }
  </style>
"""


def doc(title: str, subtitle: str, height: int, style_extra: str, body: str) -> str:
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1000 {height}" width="100%" '
        f'role="img" aria-label="{title}｜{subtitle}" '
        f'shape-rendering="geometricPrecision" font-family="{FONT}">\n'
        f"  <title>{title}｜{subtitle}</title>\n"
        f"{BASE_STYLE}{style_extra}{BASE_DOWN}"
        f'  <rect width="1000" height="{height}" fill="#FAF8F5"/>\n'
        f'  <text x="500" y="36" text-anchor="middle" class="title">{title}</text>\n'
        f'  <text x="500" y="60" text-anchor="middle" class="label">{subtitle}</text>\n'
        f"{body}"
        "</svg>\n"
    )


def box(x, y, w, h, label, sub="", fill="#ffffff", stroke="#94a3b8", sw="1.25", cls="", extra=""):
    lines = [
        f'  <rect x="{x}" y="{y}" width="{w}" height="{h}" rx="8" fill="{fill}" stroke="{stroke}" stroke-width="{sw}"{extra}/>'
    ]
    cy = y + (h / 2 - 6 if sub else h / 2 + 5)
    lines.append(
        f'  <text x="{x + w / 2}" y="{cy}" text-anchor="middle" class="box-title">{label}</text>'
    )
    if sub:
        lines.append(
            f'  <text x="{x + w / 2}" y="{cy + 20}" text-anchor="middle" class="note">{sub}</text>'
        )
    return "\n".join(lines) + "\n"


def arrow(x1, y1, x2, y2, cls="flow", color="#94a3b8", sw="1.5", marker="a1"):
    return (
        f'  <line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="{color}" '
        f'stroke-width="{sw}" class="{cls}" marker-end="url(#{marker})"/>\n'
    )


def marker(mid="a1", color="#94a3b8"):
    return (
        f'  <defs><marker id="{mid}" markerWidth="10" markerHeight="8" refX="9" refY="4" '
        f'orient="auto"><path d="M0,0 L10,4 L0,8 z" fill="{color}"/></marker></defs>\n'
    )


# --------------------------------------------------------------------------
# 1. ch37 变长 memmap + offsets
# --------------------------------------------------------------------------
ragged_style = """    .step{animation:stepIn .5s ease-out both;}
    @keyframes stepIn{from{opacity:0;transform:translateY(4px);}to{opacity:1;transform:none;}}
    .win{fill:#1D4ED8;animation:winMove 5.6s ease-in-out infinite;}
    @keyframes winMove{0%,18%{transform:translateX(0);}30%,48%{transform:translateX(196px);}60%,78%{transform:translateX(392px);}90%,100%{transform:translateX(588px);}}
    .pad{animation:padBlink 2.4s ease-in-out infinite;}
    @keyframes padBlink{0%,100%{opacity:.85;}50%{opacity:.35;}}
"""
ragged_body = "\n".join(
    [
        box(
            30,
            84,
            250,
            64,
            "样本 0（7 个 token）",
            "第 0 条：offsets[0] = 0",
            "#dbeafe",
            "#3b82f6",
            "1.25",
            extra=' data-anim="1"',
        ),
        box(
            300,
            84,
            250,
            64,
            "样本 1（3 个 token）",
            "第 1 条：offsets[1] = 7",
            "#dcfce7",
            "#22c55e",
            "1.25",
        ),
        box(
            570,
            84,
            250,
            64,
            "样本 2（12 个 token）",
            "第 2 条：offsets[2] = 10",
            "#fef3c7",
            "#f59e0b",
            "1.25",
        ),
        '<text x="30" y="182" class="label">落盘：train_input_ids.bin（int32，token 首尾相接平铺，没有定宽槽位）</text>',
        '  <rect x="30" y="196" width="840" height="34" rx="6" fill="#E2DED7"/>',
        '  <rect x="30" y="196" width="392" height="34" rx="6" fill="#dbeafe" stroke="#3b82f6" stroke-width="1"/>',
        '  <rect x="422" y="196" width="168" height="34" fill="#dcfce7" stroke="#22c55e" stroke-width="1"/>',
        '  <rect x="590" y="196" width="672" height="34" rx="6" fill="#fef3c7" stroke="#f59e0b" stroke-width="1"/>',
        '  <rect class="win" data-anim="1" x="30" y="190" width="150" height="46" rx="6" fill="none" stroke="#1D4ED8" stroke-width="2.5" opacity="0.9"/>',
        '<text x="105" y="218" text-anchor="middle" class="note" fill="#1D4ED8">第 i 条窗口</text>',
        '<text x="30" y="262" class="label">索引：train_offsets.bin（uint32，长度 count + 1）</text>',
        '  <line x1="30" y1="276" x2="870" y2="276" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <text x="30" y="296" text-anchor="middle" class="note">0</text>',
        '  <text x="226" y="296" text-anchor="middle" class="note">7</text>',
        '  <text x="422" y="296" text-anchor="middle" class="note">10</text>',
        '  <text x="756" y="296" text-anchor="middle" class="note">22</text>',
        '  <text x="874" y="296" text-anchor="middle" class="note">表尾</text>',
        '<text x="30" y="330" class="note">第 i 条 = [offsets[i], offsets[i+1])；文件大小 = 4 × 有效 token 总数（padding 不占空间）</text>',
        box(
            300,
            348,
            400,
            62,
            "被否掉的定宽布局",
            "4 × count × seq_len —— 短样本的槽位被 padding 白占",
            "#fee2e2",
            "#ef4444",
            "1.25",
        ),
        '  <g class="pad" data-anim="1"><rect x="720" y="360" width="150" height="26" rx="4" fill="#E2DED7"/><text x="795" y="378" text-anchor="middle" class="note">padding 浪费</text></g>',
    ]
)

# --------------------------------------------------------------------------
# 2. ch43 十二步流水线 + 发布扇出
# --------------------------------------------------------------------------
release_style = """    .step{opacity:.35;animation:stepIn .45s ease-out both;}
    @keyframes stepIn{from{opacity:.35;transform:translateY(4px);}to{opacity:1;transform:none;}}
    .stop{animation:stopFlash 1.8s ease-in-out infinite;}
    @keyframes stopFlash{0%,100%{opacity:.45;}50%{opacity:1;}}
    .fan{animation:fanout .5s ease-out both;}
    @keyframes fanout{from{transform:scale(.6);opacity:0;}to{transform:none;opacity:1;}}
"""
STEPS = [
    "工作区快照",
    "ruff check",
    "ruff format",
    "pytest",
    "链接与锚点审计",
    "命令 + 名称 + 图表审计",
    "HISTORY 同步",
    "练习表 / 模块地图",
    "重建 v1 站点",
    "重建工程课站点",
    "站点与内容源一致",
    "工作区未被改脏",
]
release_body_parts = []
for i, name in enumerate(STEPS):
    row, col = divmod(i, 6)
    x = 30 + col * 162
    y = 92 + row * 54
    release_body_parts.append(
        f'  <g class="step" data-anim="1" style="animation-delay:{i * 0.12:.2f}s">'
        f'<rect x="{x}" y="{y}" width="150" height="40" rx="6" fill="#eef2ff" stroke="#4F46E5" stroke-width="1.25"/>'
        f'<text x="{x + 16}" y="{y + 18}" class="note" fill="#4338CA">{i + 1:02d}</text>'
        f'<text x="{x + 16}" y="{y + 33}" class="note">{name}</text></g>'
    )
release_body_parts += [
    '  <text x="30" y="214" class="note">任意一步非零 → 停在这里，不进入下一步；退出码就是结论</text>',
    '  <g class="stop" data-anim="1"><path d="M 30 232 L 70 272 M 70 232 L 30 272" stroke="#ef4444" stroke-width="2.5"/><text x="84" y="262" class="note" fill="#B91C1C">STOP：后续步骤不再执行</text></g>',
    '  <line x1="500" y1="252" x2="960" y2="252" stroke="#cbd5e1" stroke-width="1.25"/>',
    '  <text x="30" y="300" class="label">全部通过后，发布脚本一次扇出六个版本位置</text>',
]
FILES = ["VERSION", "pyproject.toml", "__version__", "package.json", "package-lock.json", "uv.lock"]
for i, name in enumerate(FILES):
    x = 30 + i * 162
    release_body_parts.append(
        f'  <g class="fan" data-anim="1" style="animation-delay:{1.6 + i * 0.15:.2f}s">'
        f'<rect x="{x}" y="320" width="150" height="40" rx="6" fill="#dcfce7" stroke="#22c55e" stroke-width="1.25"/>'
        f'<text x="{x + 75}" y="345" text-anchor="middle" class="note">{name}</text></g>'
    )
release_body_parts += [
    '  <text x="30" y="386" class="note">再由 release.py 递增版本 → 生成 → 构建 → 检查 → 提交 → 打标签 → 同步 HISTORY；不留任何「手工改某处」</text>',
]
release_body = "\n".join(release_body_parts) + "\n"

# --------------------------------------------------------------------------
# 3. ch40 三指标闸门
# --------------------------------------------------------------------------
metrics_style = """    .bar{transform-box:fill-box;transform-origin:left center;animation:grow .9s ease-out both;}
    @keyframes grow{from{transform:scaleX(0);}to{transform:scaleX(1);}}
    .flag{animation:flagIn .4s ease-out 1.6s both;}
    @keyframes flagIn{from{opacity:0;transform:translateY(-6px);}to{opacity:1;transform:none;}}
    .cross{animation:crossIn .4s ease-out 1.2s both;}
    @keyframes crossIn{from{opacity:0;transform:scale(.4);}to{opacity:1;transform:none;}}
"""
metrics_body = "\n".join(
    [
        box(30, 92, 300, 108, "loss", "按有效 token 加权；不按 batch 平均", "#eef2ff", "#4F46E5"),
        box(
            350,
            92,
            300,
            108,
            "perplexity",
            "exp(loss)，上限 20；非有限 loss 直接失败",
            "#fef3c7",
            "#f59e0b",
        ),
        box(
            670,
            92,
            300,
            108,
            "偏好准确率",
            "chosen 严格大于 rejected 才计分；相等不算",
            "#dcfce7",
            "#22c55e",
        ),
        '  <text x="30" y="232" class="label">同一份日志，三个指标的口径与陷阱</text>',
        '  <rect x="30" y="246" width="620" height="14" rx="7" fill="#E2DED7"/>',
        '  <rect class="bar" data-anim="1" x="30" y="246" width="380" height="14" rx="7" fill="#4F46E5"/>',
        '  <text x="424" y="257" class="note">loss 1.18（token 加权）</text>',
        '  <rect x="30" y="270" width="620" height="14" rx="7" fill="#E2DED7"/>',
        '  <rect class="bar" data-anim="1" style="animation-delay:.2s" x="30" y="270" width="200" height="14" rx="7" fill="#f59e0b"/>',
        '  <text x="244" y="281" class="note">perplexity = e^1.18 ≈ 3.25（上限 20）</text>',
        '  <rect x="30" y="294" width="620" height="14" rx="7" fill="#E2DED7"/>',
        '  <rect class="bar" data-anim="1" style="animation-delay:.4s" x="30" y="294" width="470" height="14" rx="7" fill="#22c55e"/>',
        '  <text x="514" y="305" class="note">偏好准确率 0.76</text>',
        '  <g class="cross" data-anim="1"><path d="M 686 250 L 716 280 M 716 250 L 686 280" stroke="#ef4444" stroke-width="2.5"/></g>',
        '  <g class="flag" data-anim="1"><rect x="726" y="244" width="244" height="44" rx="6" fill="#fee2e2" stroke="#ef4444" stroke-width="1.25"/>'
        '<text x="848" y="262" text-anchor="middle" class="note" fill="#B91C1C">loss 为 NaN / inf → 直接判失败</text>'
        '<text x="848" y="279" text-anchor="middle" class="note">不要把它当成「很大但有效」</text></g>',
        '  <text x="30" y="342" class="note">报告里写清口径：分母是谁、截断标记（perplexity_truncated）、偏好是否严格比较——消费方无法从数字反推口径</text>',
        box(
            30,
            360,
            940,
            52,
            "schema_version = 1",
            "新增字段可以，改语义不行；消费方应容忍未知键",
            "#f1f5f9",
            "#94a3b8",
        ),
    ]
)

# --------------------------------------------------------------------------
# 4. ch42 重启对账
# --------------------------------------------------------------------------
recon_style = """    .task{animation:taskIn .5s ease-out both;}
    @keyframes taskIn{from{opacity:0;transform:translateX(-6px);}to{opacity:1;transform:none;}}
    .verdict{animation:verdictIn .45s ease-out 1.4s both;}
    @keyframes verdictIn{from{opacity:0;transform:scale(.85);}to{opacity:1;transform:none;}}
    .mark{animation:markIn .5s ease-out 2.0s both;}
    @keyframes markIn{from{opacity:0;transform:translateY(6px);}to{opacity:1;transform:none;}}
"""
recon_body = "\n".join(
    [
        box(
            30,
            92,
            280,
            118,
            "重启前：3 个 running",
            "心跳表记录 pid / 进程身份 / 存活时间",
            "#eef2ff",
            "#4F46E5",
        ),
        box(
            340,
            92,
            300,
            118,
            "重启后：逐条对账",
            "三条证据同时成立才算「还是同一个进程」",
            "#fef3c7",
            "#f59e0b",
        ),
        box(670, 92, 300, 118, "判定", "接管为 running，或标记 interrupted", "#dcfce7", "#22c55e"),
        arrow(310, 151, 338, 151, marker="a2", color="#6B7280"),
        arrow(640, 151, 668, 151, marker="a2", color="#6B7280"),
        marker("a2", "#6B7280"),
        '  <text x="30" y="248" class="label">三条证据（缺一不可）</text>',
        '  <g class="task" data-anim="1"><rect x="30" y="262" width="300" height="34" rx="6" fill="#ffffff" stroke="#cbd5e1" stroke-width="1.25"/>'
        '<text x="44" y="284" class="note">① 心跳里的 pid 与记录的 pid 一致</text></g>',
        '  <g class="task" data-anim="1" style="animation-delay:.25s"><rect x="30" y="304" width="300" height="34" rx="6" fill="#ffffff" stroke="#cbd5e1" stroke-width="1.25"/>'
        '<text x="44" y="326" class="note">② 进程身份（启动时间 / 命令）一致</text></g>',
        '  <g class="task" data-anim="1" style="animation-delay:.5s"><rect x="30" y="346" width="300" height="34" rx="6" fill="#ffffff" stroke="#cbd5e1" stroke-width="1.25"/>'
        '<text x="44" y="368" class="note">③ 该进程此刻确实还活着</text></g>',
        '  <g class="verdict" data-anim="1"><rect x="360" y="262" width="270" height="52" rx="6" fill="#dcfce7" stroke="#22c55e" stroke-width="1.75"/>'
        '<text x="495" y="284" text-anchor="middle" class="box-title">三条全中 → 接管</text>'
        '<text x="495" y="303" text-anchor="middle" class="note">保持 running，继续调度</text></g>',
        '  <g class="mark" data-anim="1"><rect x="360" y="330" width="270" height="52" rx="6" fill="#fee2e2" stroke="#ef4444" stroke-width="1.75"/>'
        '<text x="495" y="352" text-anchor="middle" class="box-title">任一条不成立 → 标记</text>'
        '<text x="495" y="371" text-anchor="middle" class="note">interrupted 并释放名额（不猜）</text></g>',
        arrow(492, 214, 492, 258, marker="a3", color="#6B7280", sw="1.25"),
        marker("a3", "#6B7280"),
        '  <text x="660" y="292" class="note">为什么「宁可标记，不要猜」：</text>',
        '  <text x="660" y="312" class="note">猜错的代价是两个进程同时写同一个 checkpoint，</text>',
        '  <text x="660" y="332" class="note">比误杀一个活任务严重得多。</text>',
        '  <text x="660" y="362" class="note">误杀：损失一次进度，可重跑。</text>',
        '  <text x="660" y="382" class="note">误接管：损坏产物，且很难从日志里发现。</text>',
        '  <text x="30" y="410" class="note">幂等键在入口就把重复提交合并成一个任务；这份对账表只处理「进程重启后身份存疑」的情况</text>',
    ]
)

# --------------------------------------------------------------------------
# 5. ch41 准入分叉
# --------------------------------------------------------------------------
admit_style = """    .slot{animation:occupy 4.4s ease-in-out infinite;}
    @keyframes occupy{0%,20%{fill:#dbeafe;}25%,100%{fill:#94a3b8;}}
    .reject{animation:rejectFlash .25s steps(1) 3;}
    @keyframes rejectFlash{0%,100%{opacity:1;}50%{opacity:.3;}}
    .queue{animation:queueFlow 2.4s linear infinite;}
    @keyframes queueFlow{to{stroke-dashoffset:-24;}}
"""
admit_body = "\n".join(
    [
        box(30, 92, 190, 70, "请求", "JSON / 流式", "#dbeafe", "#3b82f6"),
        box(270, 92, 190, 70, "校验", "Pydantic 契约", "#ffffff", "#94a3b8"),
        box(510, 92, 190, 70, "准入", "semaphore：4 个槽位", "#eef2ff", "#4F46E5"),
        arrow(220, 127, 268, 127, marker="a1"),
        arrow(460, 127, 508, 127, marker="a1"),
        '  <text x="30" y="204" class="label">准入框里的 4 个槽位（占满即触发策略）</text>',
    ]
    + [
        f'  <rect class="slot" style="animation-delay:{i * 0.15:.2f}s" x="{510 + i * 48}" y="216" width="40" height="26" rx="4" stroke="#4F46E5" stroke-width="1.25"/>'
        for i in range(4)
    ]
    + [
        '  <text x="30" y="278" class="label">拿不到槽位时，两种策略二选一</text>',
        box(30, 292, 300, 74, "① 排队等待", "默认行为：--queue-timeout N 秒", "#fef3c7", "#f59e0b"),
        box(360, 292, 300, 74, "② 快速失败", "--reject-on-full：立刻 429", "#fee2e2", "#ef4444"),
        '  <path class="queue" data-anim="1" d="M 180 366 L 180 400 L 835 400 L 835 366" fill="none" stroke="#f59e0b" stroke-width="1.5" marker-end="url(#a4)"/>',
        '  <text x="500" y="428" text-anchor="middle" class="note" fill="#B45309">排队：槽位释放后继续，调用方要能等（超时同样返回 429）</text>',
        marker("a4", "#f59e0b"),
        box(
            700,
            292,
            270,
            74,
            "429 服务繁忙",
            "带上 Retry-After，让调用方退避",
            "#fee2e2",
            "#ef4444",
        ),
        '  <text x="30" y="470" class="label">第三件事：上下文预算不是 max_seq_len 一个数字</text>',
        '  <g data-anim="1" class="slot" style="animation:none"><rect x="30" y="484" width="940" height="42" rx="8" fill="#f1f5f9" stroke="#cbd5e1" stroke-width="1.25"/></g>',
        '  <rect x="42" y="494" width="360" height="22" rx="4" fill="#4F46E5" opacity="0.85"/>',
        '  <text x="222" y="509" text-anchor="middle" class="note" fill="#ffffff">prompt + 历史（可接受上限）</text>',
        '  <rect x="410" y="494" width="180" height="22" rx="4" fill="#f59e0b" opacity="0.85"/>',
        '  <text x="500" y="509" text-anchor="middle" class="note">生成预留</text>',
        '  <rect x="598" y="494" width="360" height="22" rx="4" fill="#E2DED7"/>',
        '  <text x="778" y="509" text-anchor="middle" class="note">KV Cache 挤不下 → 截断 or 拒绝，二选一，必须显式</text>',
    ]
)

# --------------------------------------------------------------------------
# 6. ch38 warmup + 累积放大
# --------------------------------------------------------------------------
warm_style = """    .lr{stroke-dasharray:900;stroke-dashoffset:900;animation:draw 2.2s ease-out forwards;}
    @keyframes draw{to{stroke-dashoffset:0;}}
    .acc{animation:grow .9s ease-out 1.6s both;}
    @keyframes grow{from{transform:scaleX(0);}to{transform:scaleX(1);}}
    .mk{animation:mkIn .4s ease-out 1.2s both;}
    @keyframes mkIn{from{opacity:0;}to{opacity:1;}}
"""
warm_body = "\n".join(
    [
        '  <line x1="70" y1="230" x2="930" y2="230" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <line x1="70" y1="230" x2="70" y2="100" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <text x="930" y="252" text-anchor="end" class="note">step →</text>',
        '  <text x="76" y="96" class="note">lr</text>',
        '  <path class="lr" data-anim="1" d="M 70 230 L 190 150 C 330 130, 560 180, 930 214" fill="none" stroke="#4F46E5" stroke-width="2.5"/>',
        '  <text x="196" y="142" class="note" fill="#4338CA">warmup：线性升到峰值</text>',
        '  <text x="560" y="196" class="note" fill="#4338CA">cosine 衰减</text>',
        '  <g class="mk" data-anim="1"><circle cx="70" cy="230" r="5" fill="#ef4444"/><text x="84" y="226" class="note" fill="#B91C1C">step=0 → lr=0：第一次更新白跑（传 step+1）</text></g>',
        '  <text x="70" y="300" class="label">第二个坑：把累积梯度当成平均梯度</text>',
        '  <rect x="70" y="316" width="420" height="16" rx="8" fill="#E2DED7"/>',
        '  <rect class="acc" data-anim="1" x="70" y="316" width="140" height="16" rx="8" fill="#22c55e"/>',
        '  <text x="500" y="330" class="note">正确：loss ÷ N 再 backward → 等效 lr 不变</text>',
        '  <rect x="70" y="342" width="420" height="16" rx="8" fill="#E2DED7"/>',
        '  <rect class="acc" data-anim="1" style="animation-delay:1.8s" x="70" y="342" width="420" height="16" rx="8" fill="#ef4444"/>',
        '  <text x="500" y="356" class="note" fill="#B91C1C">错误：不除以 N → 等效 lr 被放大 N 倍 → 后期发散</text>',
        '  <text x="70" y="400" class="note">最后不足一组的 micro-batch 也要更新（否则尾巴上的样本永远学不到）；顺序固定：unscale → clip → step → zero_grad</text>',
    ]
)

# --------------------------------------------------------------------------
# 7. ch31 量化格点
# --------------------------------------------------------------------------
grid_style = """    .dot{animation:snap 2.4s ease-in-out infinite;}
    @keyframes snap{0%{transform:translateX(-26px);opacity:.3;}30%,70%{transform:none;opacity:1;}100%{transform:translateX(26px);opacity:.3;}}
    .out{animation:squeeze 4s ease-in-out infinite;}
    @keyframes squeeze{0%,50%{transform:scaleX(1);}70%,100%{transform:scaleX(.55);}}
    .clip{animation:clipFade 2.4s ease-in-out infinite;}
    @keyframes clipFade{0%,60%{opacity:1;}80%,100%{opacity:.2;}}
"""
grid_body = "\n".join(
    [
        '  <text x="30" y="104" class="label">8bit：256 个格子，舍入误差小</text>',
        '  <g class="out" data-anim="1" style="transform-box:fill-box;transform-origin:left center">',
    ]
    + [
        f'  <line x1="{50 + i * 34}" y1="130" x2="{50 + i * 34}" y2="170" stroke="#cbd5e1" stroke-width="0.75"/>'
        for i in range(16)
    ]
    + [
        "  </g>",
        '  <path d="M 50 150 C 200 118, 380 182, 560 140" fill="none" stroke="#4F46E5" stroke-width="1.75"/>',
        '  <circle class="dot" data-anim="1" cx="200" cy="132" r="4" fill="#4F46E5"/>',
        '  <circle class="dot" data-anim="1" style="animation-delay:.3s" cx="330" cy="170" r="4" fill="#4F46E5"/>',
        '  <text x="600" y="144" class="note">连续值 → 最近的格子</text>',
        '  <text x="30" y="204" class="label">4bit：只有 16 个格子，误差放大</text>',
    ]
    + [
        f'  <line x1="{50 + i * 34}" y1="230" x2="{50 + i * 34}" y2="270" stroke="#cbd5e1" stroke-width="0.75"/>'
        for i in range(16)
    ]
    + [
        '  <path d="M 50 250 C 200 214, 380 286, 560 232" fill="none" stroke="#f59e0b" stroke-width="1.75"/>',
        '  <circle class="dot" data-anim="1" style="animation-delay:.15s" cx="240" cy="228" r="4" fill="#f59e0b"/>',
        '  <text x="600" y="240" class="note">同样的曲线，可用的格子少了 16 倍</text>',
        '  <text x="30" y="304" class="label">离群值撑大 scale：正常值被挤到格子边缘</text>',
        '  <circle class="clip" data-anim="1" cx="880" cy="340" r="6" fill="#ef4444"/>',
        '  <text x="700" y="318" text-anchor="end" class="note" fill="#B91C1C">离群值 |w| = 20 → scale = 20/127</text>',
        '  <text x="700" y="336" text-anchor="end" class="note">正常值 |w| ≈ 1 只剩 ~6 个格子可用</text>',
        '  <text x="700" y="354" text-anchor="end" class="note">解法：per-channel / group-wise，把离群值关进小房间</text>',
        '  <text x="30" y="396" class="note">超出 ±max 的值必须 clamp（直接丢弃）；反量化只在需要 fp16 的算子上局部做，推理主线是 W4A16</text>',
    ]
)

# --------------------------------------------------------------------------
# 8. ch32 KV 随上下文增长
# --------------------------------------------------------------------------
kvscale_style = """    .bar{transform-box:fill-box;transform-origin:bottom center;animation:growY 1.1s ease-out both;}
    @keyframes growY{from{transform:scaleY(0);}to{transform:scaleY(1);}}
    .hot{animation:hotPulse 2.8s ease-in-out infinite;}
    @keyframes hotPulse{0%,100%{opacity:.55;}50%{opacity:1;}}
"""
kvscale_body = "\n".join(
    [
        '  <line x1="80" y1="330" x2="930" y2="330" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <line x1="80" y1="330" x2="80" y2="110" stroke="#cbd5e1" stroke-width="1.25"/>',
        '  <text x="930" y="352" text-anchor="end" class="note">上下文长度 →</text>',
        '  <text x="86" y="106" class="note">显存（GiB）</text>',
        '  <line x1="80" y1="176" x2="930" y2="176" stroke="#22c55e" stroke-width="1.5" stroke-dasharray="6 4"/>',
        '  <text x="926" y="170" text-anchor="end" class="note" fill="#15803D">权重 ≈ 15 GiB（不随上下文变）</text>',
    ]
    + [
        f'  <rect class="bar" data-anim="1" style="animation-delay:{i * 0.15:.2f}s" x="{110 + i * 210}" y="{330 - h}" width="120" height="{h}" fill="{fill}" rx="4"/>'
        f'  <text x="{170 + i * 210}" y="{320 - h}" text-anchor="middle" class="note">{label}</text>'
        for i, (h, label, fill) in enumerate(
            [
                (40, "2 GiB", "#93c5fd"),
                (160, "8 GiB", "#60a5fa"),
                (300, "32 GiB", "#3b82f6"),
                (300, "64 GiB", "#1d4ed8"),
            ]
        )
    ]
    + [
        '  <text x="170" y="356" text-anchor="middle" class="note">4K</text>',
        '  <text x="380" y="356" text-anchor="middle" class="note">16K</text>',
        '  <text x="590" y="356" text-anchor="middle" class="note">64K</text>',
        '  <text x="800" y="356" text-anchor="middle" class="note">128K</text>',
        '  <g class="hot" data-anim="1"><rect x="700" y="100" width="240" height="58" rx="8" fill="#fee2e2" stroke="#ef4444" stroke-width="1.75"/>'
        '<text x="820" y="124" text-anchor="middle" class="note" fill="#B91C1C">128K 时 KV ≈ 64 GiB</text>'
        '<text x="820" y="144" text-anchor="middle" class="note" fill="#B91C1C">≈ 权重的 4–5 倍</text></g>',
        '  <text x="80" y="394" class="note">公式：2 × 层数 × KV 头数 × 头维度 × 序列长度 × 字节数；窗口翻倍，KV 就翻倍——它不遵守「平方」也不遵守「常数」</text>',
    ]
)

# --------------------------------------------------------------------------
# 9. ch28 切块与召回→重排
# --------------------------------------------------------------------------
chunk_style = """    .cand{animation:drop 2.6s ease-in-out infinite;}
    @keyframes drop{0%,35%{opacity:1;transform:none;}60%,100%{opacity:.15;transform:scale(.6);}}
    .kept{animation:keptPulse 2.6s ease-in-out infinite;}
    @keyframes keptPulse{0%,45%{opacity:.4;}65%,100%{opacity:1;}}
"""
chunk_body = "\n".join(
    [
        '  <text x="30" y="100" class="label">切块：太小丢上下文，太大稀释语义；起点 256–512 token，重叠 10%–15%</text>',
        '  <rect x="30" y="112" width="240" height="34" rx="5" fill="#dbeafe" stroke="#3b82f6" stroke-width="1.25"/>',
        '  <rect x="252" y="112" width="240" height="34" rx="5" fill="#dbeafe" stroke="#3b82f6" stroke-width="1.25"/>',
        '  <rect x="474" y="112" width="240" height="34" rx="5" fill="#dbeafe" stroke="#3b82f6" stroke-width="1.25"/>',
        '  <rect x="696" y="112" width="240" height="34" rx="5" fill="#dbeafe" stroke="#3b82f6" stroke-width="1.25"/>',
        '  <rect x="240" y="112" width="24" height="34" fill="#f59e0b" opacity="0.55"/>',
        '  <rect x="462" y="112" width="24" height="34" fill="#f59e0b" opacity="0.55"/>',
        '  <rect x="684" y="112" width="24" height="34" fill="#f59e0b" opacity="0.55"/>',
        '  <text x="360" y="134" text-anchor="middle" class="note">块 1</text>',
        '  <text x="582" y="134" text-anchor="middle" class="note">块 2</text>',
        '  <text x="804" y="134" text-anchor="middle" class="note">块 3</text>',
        '  <text x="252" y="168" class="note" fill="#B45309">重叠带（10%–15%）防止一句话被切断</text>',
        '  <text x="30" y="208" class="label">检索：先宽召回，再窄重排（两段都用得上）</text>',
    ]
    + [
        f'  <circle class="cand" data-anim="1" style="animation-delay:{i * 0.05:.2f}s" cx="{60 + (i % 10) * 42}" cy="{236 + (i // 10) * 22}" r="6" fill="#93c5fd"/>'
        for i in range(50)
    ]
    + [
        '  <text x="30" y="352" class="label">召回 Top-50（快、可能不准）</text>',
        box(500, 224, 150, 60, "rerank", "交叉编码器重打分", "#fef3c7", "#f59e0b"),
        arrow(480, 254, 496, 254, marker="a1"),
    ]
    + [
        f'  <circle class="kept" data-anim="1" style="animation-delay:{1.2 + i * 0.1:.2f}s" cx="{700 + i * 32}" cy="254" r="7" fill="#22c55e"/>'
        for i in range(5)
    ]
    + [
        '  <text x="700" y="300" class="note" fill="#15803D">只留 5 条进上下文</text>',
        '  <text x="30" y="392" class="note">候选里没有正确文档时，rerank 也救不回来——排查顺序永远是「先看检索命中，再看生成质量」</text>',
    ]
)

# --------------------------------------------------------------------------
# 10. ch29 三个终止出口
# --------------------------------------------------------------------------
stop_style = """    .cycle{animation:cycle 6.4s ease-in-out infinite;}
    @keyframes cycle{0%,20%{opacity:1;}22%,100%{opacity:.45;}}
    .stopx{animation:stopIn .5s ease-out 1.2s both;}
    @keyframes stopIn{from{opacity:0;transform:scale(.6);}to{opacity:1;transform:none;}}
"""
stop_body = "\n".join(
    [
        box(30, 96, 200, 70, "① 观察", "问题 + 历史结果 + 错误", "#dbeafe", "#3b82f6"),
        box(290, 96, 200, 70, "② 决策 / 选工具", "选工具和参数", "#eef2ff", "#4F46E5"),
        box(550, 96, 200, 70, "③ 执行工具", "schema + 权限校验", "#dcfce7", "#22c55e"),
        arrow(230, 131, 288, 131, marker="a1"),
        arrow(490, 131, 548, 131, marker="a1"),
        box(790, 96, 180, 70, "④ 放回上下文", "结果或错误写回", "#fef3c7", "#f59e0b"),
        arrow(750, 131, 788, 131, marker="a1"),
        '  <path class="flow" d="M 880 166 C 880 220, 130 220, 130 168" fill="none" stroke="#94a3b8" stroke-width="1.5" marker-end="url(#a5)"/>',
        marker("a5", "#94a3b8"),
        '  <text x="505" y="214" text-anchor="middle" class="note">未完成 → 带着观察结果回到「观察」（不是回到决策）</text>',
        '  <g class="cycle" data-anim="1"><rect x="686" y="76" width="96" height="26" rx="6" fill="#eef2ff" stroke="#4F46E5" stroke-width="1.25"/>'
        '<text x="734" y="94" text-anchor="middle" class="note" fill="#4338CA">step n / max m</text></g>',
        '  <text x="30" y="272" class="label">三个终止出口（任何一个成立就停，绝不无限循环）</text>',
        box(30, 288, 290, 64, "达到 max_steps", "计数到上限 → 强制停止", "#fee2e2", "#ef4444"),
        box(345, 288, 290, 64, "重复检测", "相同工具 + 相同参数第 2 次", "#fee2e2", "#ef4444"),
        box(660, 288, 290, 64, "超时", "单次调用 / 整轮时长上限", "#fee2e2", "#ef4444"),
        '  <g class="stopx" data-anim="1"><path d="M 30 384 L 62 416 M 62 384 L 30 416" stroke="#ef4444" stroke-width="2.5"/></g>',
        '  <text x="84" y="410" class="note" fill="#B91C1C">触发即停：返回已完成的步骤与错误，而不是继续猜</text>',
        '  <text x="30" y="452" class="note">「可停止」不是兜底，而是设计前提：没有上限的 Agent 循环 = 没有 SLA 的服务</text>',
    ]
)

# --------------------------------------------------------------------------
# 11. ch30 风险 × 防线矩阵
# --------------------------------------------------------------------------
guard_style = """    .cell{animation:cellIn .5s ease-out both;}
    @keyframes cellIn{from{opacity:0;transform:translateY(4px);}to{opacity:1;transform:none;}}
    .hit{animation:hitPulse 3.6s ease-in-out infinite;}
    @keyframes hitPulse{0%,100%{fill:#fee2e2;}50%{fill:#ef4444;}}
"""
guard_body = "\n".join(
    [
        '  <text x="250" y="104" text-anchor="middle" class="label">输入层</text>',
        '  <text x="510" y="104" text-anchor="middle" class="label">执行层（真正的边界）</text>',
        '  <text x="790" y="104" text-anchor="middle" class="label">输出层</text>',
        '  <text x="30" y="146" class="note">提示注入</text>',
        '  <text x="30" y="240" class="note">越权调用</text>',
        '  <text x="30" y="334" class="note">数据泄露</text>',
    ]
    + [
        f'  <g class="cell" data-anim="1" style="animation-delay:{i * 0.18:.2f}s">'
        f'<rect x="{x}" y="{y}" width="240" height="70" rx="6" fill="#ffffff" stroke="#cbd5e1" stroke-width="1.25"/>'
        f'<text x="{x + 120}" y="{y + 26}" text-anchor="middle" class="note">{a}</text>'
        f'<text x="{x + 120}" y="{y + 46}" text-anchor="middle" class="note">{b}</text></g>'
        for i, (x, y, a, b) in enumerate(
            [
                (140, 120, "降低攻击面", "不承诺挡住全部"),
                (380, 120, "工具白名单 + 参数校验", "危险操作转人工确认"),
                (620, 120, "不把原始注入当事实", "引用要可回溯"),
                (140, 214, "最小能力：不暴露多余工具", "按租户 / 会话隔离"),
                (380, 214, "沙箱 + 配额 + 密钥不进上下文", "越权在结构上不可能"),
                (620, 214, "拒绝执行并记录审计", "不静默跳过"),
                (140, 308, "不把全量数据进上下文", "PII 尽量不进 prompt"),
                (380, 308, "按需取数 + 行级权限", "最小必要原则"),
                (620, 308, "[PHONE] / 引用校验 / 拒答", "上线前最后一次否决权"),
            ]
        )
    ]
    + [
        '  <g class="hit" data-anim="1"><rect x="620" y="308" width="240" height="70" rx="6" fill="#fee2e2" stroke="#ef4444" stroke-width="1.75" opacity="0.85"/>'
        '<text x="740" y="334" text-anchor="middle" class="note" fill="#B91C1C">[PHONE] / 引用校验 / 拒答</text>'
        '<text x="740" y="354" text-anchor="middle" class="note" fill="#B91C1C">脱敏在这里，不在入口</text></g>',
        '  <text x="30" y="412" class="note">顺序不能反：先输入、再授权、最后输出。执行层的权限隔离与审计不可省——规则只能挡常见模式。</text>',
        '  <text x="30" y="440" class="note">度量要分层归属：拦截率、误报率、漏放率，并回答「这条是被哪一层拦下的」。</text>',
    ]
)

# --------------------------------------------------------------------------
# 12. ch34 口号 → 判据
# --------------------------------------------------------------------------
trans_style = """    .row{animation:rowIn .5s ease-out both;}
    @keyframes rowIn{from{opacity:0;transform:translateX(-8px);}to{opacity:1;transform:none;}}
    .x{animation:xIn .4s ease-out 2.2s both;}
    @keyframes xIn{from{opacity:0;transform:scale(.5);}to{opacity:1;transform:none;}}
"""
trans_body = "\n".join(
    [
        '  <text x="30" y="104" class="label">形容词（不可验收）</text>',
        '  <text x="560" y="104" class="label">可复现的判据（别人照着能跑出同样结论）</text>',
    ]
    + [
        f'  <g class="row" data-anim="1" style="animation-delay:{i * 0.25:.2f}s">'
        f'<rect x="30" y="{118 + i * 62}" width="420" height="46" rx="23" fill="#f1f5f9" stroke="#cbd5e1" stroke-width="1.25"/>'
        f'<text x="240" y="{146 + i * 62}" text-anchor="middle" class="note">{slogan}</text>'
        f'<line x1="470" y1="{141 + i * 62}" x2="540" y2="{141 + i * 62}" stroke="#4F46E5" stroke-width="1.5" marker-end="url(#a6)"/>'
        f'<rect x="556" y="{118 + i * 62}" width="414" height="46" rx="8" fill="#dcfce7" stroke="#22c55e" stroke-width="1.25"/>'
        f'<text x="763" y="{138 + i * 62}" text-anchor="middle" class="note">{c1}</text>'
        f'<text x="763" y="{155 + i * 62}" text-anchor="middle" class="note">{c2}</text></g>'
        for i, (slogan, c1, c2) in enumerate(
            [
                ("稳定", "中断恢复后 loss 与连续训练逐步一致", "差值 &lt; 1e-6"),
                ("快", "8GB 卡上 micro_batch ≥ 4，吞吐 ≥ 基线", "有可复现的压测脚本"),
                ("易用", "首次运行两条命令内跑通", "失败时给出可执行的下一步"),
                ("可维护", "新增一个配置项只改一处", "且有测试守护"),
            ]
        )
    ]
    + [
        marker("a6", "#4F46E5"),
        '  <g class="x" data-anim="1"><path d="M 700 470 L 740 510 M 740 470 L 700 510" stroke="#ef4444" stroke-width="2.5"/>'
        '<text x="760" y="500" class="note" fill="#B91C1C">写不出判据的需求 = 没写</text></g>',
        '  <text x="30" y="536" class="note">非目标同样要写死：多机 / 多租户 / 云原生 / 自动调参——它决定你省掉哪些复杂度。</text>',
    ]
)

DIAGRAMS = [
    (
        "design-ragged-layout.svg",
        "变长 memmap 与 offsets",
        "第 i 条 = [offsets[i], offsets[i+1])；文件只按有效 token 占空间",
        430,
        ragged_style,
        ragged_body,
        "ch37",
        "变长 memmap 与 offsets：token 首尾相接平铺，offsets 记录每条区间，文件只按有效 token 占空间",
        "第 i 条样本 = `[offsets[i], offsets[i+1])`；短样本不再被 padding 占槽位，文件大小 = 4 × 有效 token 总数。下方红线是被否掉的定宽布局。",
    ),
    (
        "design-release-pipeline.svg",
        "发布门禁：十二步与六处版本位",
        "任一步非零即停；release.py 扇出六个版本位置",
        400,
        release_style,
        release_body,
        "ch43",
        "发布门禁十二步流水线与六处版本位扇出",
        "`scripts/check.bat` 的十二步：任一步非零就停，退出码就是结论。全部通过后由 `release.py` 把版本号扇出到 `VERSION`、`pyproject.toml`、`__version__`、`package.json`、`package-lock.json`、`uv.lock`，不留手工修改。",
    ),
    (
        "design-metrics-gate.svg",
        "三个指标与一块闸门",
        "loss / perplexity / 偏好准确率各自有陷阱",
        430,
        metrics_style,
        metrics_body,
        "ch40",
        "评估的三指标（loss、perplexity、偏好准确率）与各自的陷阱、闸门",
        "同一份日志，三个指标三种口径：loss 按有效 token 加权、perplexity 有上限、偏好准确率必须严格大于。非有限 loss 直接判失败，不要当成「很大但有效」。",
    ),
    (
        "design-control-reconcile.svg",
        "重启对账：证据 → 判定",
        "三条证据全中才接管，否则标记 interrupted",
        430,
        recon_style,
        recon_body,
        "ch42",
        "重启对账：三条证据（pid、进程身份、存活）决定接管还是标记 interrupted",
        "三条证据全中才接管；任一条不成立就标记 `interrupted` 并释放名额。宁可误杀一个活任务，也不让两个进程同时写同一个 checkpoint。",
    ),
    (
        "design-serving-admission.svg",
        "准入分叉与上下文预算",
        "排队等待 or 立即 429；预算不是 max_seq_len 一个数字",
        520,
        admit_style,
        admit_body,
        "ch41",
        "推理服务的准入分叉（排队 / 快速失败）与上下文预算构成",
        "槽位占满时二选一：`--queue-timeout` 排队等（到期仍 429），或 `--reject-on-full` 立即 429。上下文预算由 prompt+历史、生成预留、KV Cache 三段构成，挤不下就截断或拒绝。",
    ),
    (
        "design-lr-warmup.svg",
        "warmup 与累积放大",
        "step=0 时 lr=0；不除以累积步数等于放大 N 倍",
        420,
        warm_style,
        warm_body,
        "ch38",
        "warmup 首步 lr=0 与梯度累积不除以 N 导致等效学习率放大",
        "warmup 线性上升后 cosine 衰减；若 `warmup` 从 step=0 起算，第一次更新 lr=0（传 step+1）。梯度累积必须 `loss ÷ N`，否则等效学习率被放大 N 倍，后期必然发散。",
    ),
    (
        "quantize-grid.svg",
        "量化格点与离群值",
        "8bit 256 格 / 4bit 16 格；离群值撑大 scale",
        410,
        grid_style,
        grid_body,
        "ch31",
        "8bit 与 4bit 的格点密度、离群值撑大 scale 导致的精度损失",
        "8bit 有 256 个格子、4bit 只有 16 个，同样的曲线误差差一个量级。离群值把 `scale` 撑大后，正常值被挤到格子边缘——解法是 per-channel / group-wise。超出 ±max 必须 clamp。",
    ),
    (
        "kv-cache-scaling.svg",
        "KV Cache 随上下文线性增长",
        "128K 时 KV ≈ 64 GiB，已是权重的 4–5 倍",
        400,
        kvscale_style,
        kvscale_body,
        "ch32",
        "KV Cache 显存随上下文长度线性增长，128K 时超过权重数倍",
        "权重是常数（约 15 GiB），KV Cache 随长度线性增长：4K≈2 GiB、16K≈8、64K≈32、128K≈64。《128K 时 KV 已经是权重的 4–5 倍》。",
    ),
    (
        "rag-chunk-recall.svg",
        "切块与召回→重排",
        "切块 256–512 token、重叠 10%–15%；召回 50 留 5",
        410,
        chunk_style,
        chunk_body,
        "ch28",
        "切块尺寸与重叠、以及召回 Top-50 经 rerank 只留 5 条",
        "切块太小丢上下文、太大稀释语义；起点 256–512 token、相邻块重叠 10%–15%。检索先宽召回（Top-50，快但可能不准），再 rerank 留 5 条进上下文。",
    ),
    (
        "agent-stop-conditions.svg",
        "Agent 循环的三个终止出口",
        "max_steps / 重复检测 / 超时——任一成立就停",
        460,
        stop_style,
        stop_body,
        "ch29",
        "Agent 循环的四个步骤与三个终止出口（max_steps、重复、超时）",
        "循环是「观察 → 决策 → 执行 → 放回上下文」，未完成时回到观察而不是回到决策。三个终止出口：达到 max_steps、相同工具相同参数第二次、超时——任一成立就停。",
    ),
    (
        "guardrail-decision.svg",
        "三类风险 × 三层防线",
        "执行层才是真正的边界；脱敏在输出层",
        460,
        guard_style,
        guard_body,
        "ch30",
        "三类风险（提示注入、越权、数据泄露）× 三层防线（输入、执行、输出）的处置矩阵",
        "提示注入靠输入层降低攻击面，越权靠执行层的白名单与人工确认，数据泄露的脱敏在输出层。顺序不能反：先输入、再授权、最后输出。",
    ),
    (
        "design-criteria-translation.svg",
        "把口号换成可复现的判据",
        "稳定 / 快 / 易用 / 可维护 → 四条能跑的判据",
        540,
        trans_style,
        trans_body,
        "ch34",
        "把「稳定 / 快 / 易用 / 可维护」四个口号翻译成四条可复现判据",
        "四个形容词都不可以验收；每个都要换成「给定同样输入能跑出同样结论」的判据。写不出判据的需求等于没写，非目标同样要写死。",
    ),
]


def main() -> int:
    for name, title, subtitle, height, style, body, chapter, alt, caption in DIAGRAMS:
        svg = doc(title, subtitle, height, style, body)
        (DIAG / name).write_text(svg, encoding="utf-8")
        print(f"wrote {name}")

        page = CONTENT / f"{chapter}.md"
        text = page.read_text(encoding="utf-8")
        if name in text:
            print(f"  {chapter} 已引用，跳过插入")
            continue
        figure = (
            '<figure style="margin:24px 0;text-align:center">\n'
            f'  <img src="../diagrams/{name}" alt="{alt}" '
            'style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">\n'
            f'  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">{caption}</figcaption>\n'
            "</figure>\n\n"
        )
        anchor = "## 常见错误"
        if anchor not in text:
            print(f"  !! {chapter} 缺少锚点 {anchor}")
            return 1
        idx = text.index(anchor)
        page.write_text(text[:idx] + figure + text[idx:], encoding="utf-8")
        print(f"  inserted into {chapter} before {anchor}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
