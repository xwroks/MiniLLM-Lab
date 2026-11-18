"""重做 bpe-merge：把纯文字列表改成 token 色块序列的合并过程。

原图问题：
1. 左侧是纯文字（"u n h a p p y"），与其它图的色块风格不一致；
2. 右侧只有两个小块 + 三行说明，左重右空；
3. 第 2 次合并后的序列写成 "un h a p y"，漏了一个 p（应为 un h a p py）。
"""

from __future__ import annotations

import pathlib
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
OUT = ROOT / "docs" / "diagrams" / "bpe-merge.svg"

W, H, GAP = 60, 36, 10
STAGES = [
    ("初始：按字符", ["u", "n", "h", "a", "p", "p", "y"], set()),
    ("合并 (u, n) → un", ["un", "h", "a", "p", "p", "y"], {"un"}),
    ("合并 (p, y) → py", ["un", "h", "a", "p", "py"], {"un", "py"}),
    ("happy 在词表里", ["un", "happy"], {"un", "happy"}),
]

ROW_TOP = 96
ROW_STEP = 64
LEFT = 132

parts: list[str] = []
for i, (label, tokens, merged) in enumerate(STAGES):
    y = ROW_TOP + i * ROW_STEP
    parts.append(f'<text x="30" y="{y + H / 2 + 5:.0f}" class="label">{label}</text>')
    x = LEFT
    for tok in tokens:
        if tok in merged:
            fill, stroke, color = "#dcfce7", "#22c55e", "#15803D"
        else:
            fill, stroke, color = "#dbeafe", "#3b82f6", "#1e40af"
        w = W
        parts.append(
            f'<rect x="{x}" y="{y}" width="{w}" height="{H}" rx="7" '
            f'fill="{fill}" stroke="{stroke}" stroke-width="1.25"/>'
        )
        parts.append(
            f'<text x="{x + w / 2:.0f}" y="{y + H / 2 + 5:.0f}" text-anchor="middle" '
            f'class="mono" fill="{color}">{tok}</text>'
        )
        x += w + GAP

svg = f"""<svg xmlns="http://www.w3.org/2000/svg" data-static="true" viewBox="0 0 1000 400" width="100%" role="img" aria-label="BPE 合并过程：按高频组合逐次把字符片段合并成更大的 token" shape-rendering="geometricPrecision" font-family="'Segoe UI','Microsoft YaHei',sans-serif">
  <title>BPE 合并过程：按高频组合逐次合并字符片段</title>
  <style>
    .title{{font-size:20px;font-weight:700;fill:#1A1F2E}}
    .label{{font-size:13px;fill:#5A6172}}
    .note{{font-size:12px;fill:#4B5563}}
    .mono{{font-family:'Cascadia Mono','Consolas',monospace;font-size:13px}}
    .flow{{stroke-dasharray:7 5;animation:flow 2.4s linear infinite}}
    @keyframes flow{{to{{stroke-dashoffset:-24;}}}}
    @media (prefers-reduced-motion: reduce){{
      .flow{{animation:none;stroke-dasharray:none}}
    }}
  </style>
  <rect width="1000" height="400" fill="#FAF8F5"/>

  <text x="500" y="36" text-anchor="middle" class="title">BPE 合并过程</text>
  <text x="500" y="60" text-anchor="middle" class="label">高频组合合并、生僻词碎成多段</text>

  {chr(10).join("  " + p for p in parts)}

  <text x="700" y="120" class="note" fill="#15803D">绿色 = 本轮新合并出来的 token</text>
  <text x="700" y="146" class="label">词表大小是唯一旋钮</text>
  <text x="700" y="170" class="note">越大：常见词越完整、生僻词越碎</text>
  <text x="700" y="196" class="label">合并规则按频次贪心生成，与语言无关</text>
  <text x="700" y="220" class="note">中文同样被切成常见字组</text>
  <text x="700" y="246" class="label">代价：词表外的形态永远要多段拼</text>
  <text x="700" y="270" class="note">长度与信息密度要权衡</text>

  <text x="30" y="366" class="note">BPE 不解决「词义」问题：它只决定切分粒度。语义仍由后面的 embedding 与注意力学出来。</text>
</svg>
"""
OUT.write_text(svg, encoding="utf-8")
ET.parse(OUT)
print("bpe-merge：已重做为 token 色块序列")
