"""重放三处图表语义修复（图集还原到 HEAD 后需要重新应用）。

1. backprop-flow：反向传播的梯度标注改成「箭头所载的量」，补 ∂L/∂b，
   三条反向弧不再悬空，说明「乘法发生在节点上」，batch 口径写清。
2. lstm-gates：「候选 g = tanh(...)」框原本压在 tanh(c_t) 框上，且连线引用了
   不存在的 marker #a；改为放在左下空白区、曲线接到 ⊕ 节点、标 c̃_t。
3. activation-gradients：「Sigmoid' 峰值 0.25」标签原本飘在 x=-5 的饱和区，
   移到真正的峰值（x=0）旁并加引线。
"""

from __future__ import annotations

import pathlib

ROOT = pathlib.Path(__file__).resolve().parents[2]

# ---------- 1. backprop-flow ----------
BACKPROP = """<svg xmlns="http://www.w3.org/2000/svg" shape-rendering="geometricPrecision" viewBox="0 0 860 400" font-family="'Segoe UI', 'Microsoft YaHei', sans-serif" role="img" aria-label="前向传播 vs 反向传播：信号向前，梯度沿计算图反向回传，链式法则在每个节点上做一次乘法">
  <title>前向传播 vs 反向传播：信号向前，梯度反向；链式法则在节点上做乘法</title>
  <style>
    .label{font-size: 13px; fill: #5A6172}
    .small{font-size: 12px; fill: #4B5563}
    .flow{stroke-dasharray: 7 5; animation: flow 2.4s linear infinite}
    @keyframes flow{to{stroke-dashoffset:-24;}}
    @media (prefers-reduced-motion: reduce) {
      .flow{animation:none;stroke-dasharray:none;}
    }
  </style>
  <rect width="860" height="400" fill="#FAF8F5"/>
  <text x="430" y="32" text-anchor="middle" font-size="20" font-weight="700" fill="#1A1F2E">前向传播 vs 反向传播</text>
  <text x="430" y="54" text-anchor="middle" class="label">前向算预测和 loss；反向把梯度沿计算图送回去</text>

  <rect x="50" y="110" width="120" height="60" rx="9" fill="#dbeafe" stroke="#3b82f6" stroke-width="2"/>
  <text x="110" y="129.5" text-anchor="middle" class="label" font-weight="700">输入 x</text>
  <text x="110" y="158.3" text-anchor="middle" class="small">(d,)</text>

  <rect x="240" y="110" width="140" height="60" rx="9" fill="#eef2ff" stroke="#4F46E5" stroke-width="2"/>
  <text x="310" y="129.5" text-anchor="middle" class="label" font-weight="700">z = w · x + b</text>
  <text x="310" y="158.3" text-anchor="middle" class="small">线性变换</text>

  <rect x="450" y="110" width="120" height="60" rx="9" fill="#dcfce7" stroke="#22c55e" stroke-width="2"/>
  <text x="510" y="129.5" text-anchor="middle" class="label" font-weight="700">预测 ŷ</text>
  <text x="510" y="158.3" text-anchor="middle" class="small">ŷ = σ(z)</text>

  <rect x="640" y="110" width="140" height="60" rx="9" fill="#fee2e2" stroke="#ef4444" stroke-width="2"/>
  <text x="710" y="129.5" text-anchor="middle" class="label" font-weight="700">损失 L</text>
  <text x="710" y="158.3" text-anchor="middle" class="small">标量</text>

  <g stroke="#3b82f6" stroke-width="2.5" fill="none">
    <line class="flow" x1="172" y1="140" x2="236" y2="140" marker-end="url(#af)"/>
    <line class="flow" x1="382" y1="140" x2="446" y2="140" marker-end="url(#af)"/>
    <line class="flow" x1="572" y1="140" x2="636" y2="140" marker-end="url(#af)"/>
  </g>
  <defs>
    <marker id="af" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto"><path d="M0,0 L10,4 L0,8 z" fill="#3b82f6"/></marker>
    <marker id="ab" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto"><path d="M0,0 L10,4 L0,8 z" fill="#ef4444"/></marker>
  </defs>

  <!-- backward：三条弧都从上一个方框的底边出发，落到下一个方框的底边，不再悬空 -->
  <g stroke="#ef4444" stroke-width="2.5" fill="none">
    <path class="flow" d="M 710 170 C 710 250, 560 250, 510 170" marker-end="url(#ab)"/>
    <path class="flow" d="M 510 170 C 470 250, 380 250, 310 170" marker-end="url(#ab)"/>
    <path class="flow" d="M 310 170 C 270 250, 180 250, 110 170" marker-end="url(#ab)"/>
  </g>

  <text x="612" y="264" class="small" style="fill:#dc2626">∂L/∂ŷ</text>
  <text x="410" y="264" class="small" style="fill:#dc2626">∂L/∂z = ∂L/∂ŷ · σ′(z)</text>
  <text x="205" y="264" class="small" style="fill:#dc2626">∂L/∂x = ∂L/∂z · w</text>

  <!-- 节点上算的参数梯度：放在 z 框正上方，一眼看出属于哪个节点 -->
  <text x="310" y="80" text-anchor="middle" class="small" style="fill:#dc2626">z 节点上的参数梯度</text>
  <text x="310" y="97" text-anchor="middle" class="small" style="fill:#dc2626">∂L/∂w = ∂L/∂z · x，∂L/∂b = ∂L/∂z</text>

  <text x="430" y="336" text-anchor="middle" class="small">乘法发生在节点上（箭头头部那个方框），不是发生在箭头上</text>
  <text x="430" y="358" text-anchor="middle" class="small">每多一层就多一次这样的连乘——残差 / LayerNorm 要解决的正是梯度连乘</text>
  <text x="430" y="380" text-anchor="middle" class="small">图按单条样本画；实际训练按 batch 取平均后再更新参数</text>
</svg>
"""

(ROOT / "docs" / "diagrams" / "backprop-flow.svg").write_text(BACKPROP, encoding="utf-8")
print("backprop-flow 已重写")

# ---------- 2. lstm-gates ----------
p = ROOT / "docs" / "diagrams" / "lstm-gates.svg"
t = p.read_text(encoding="utf-8")
lines = t.splitlines(keepends=True)
kept = [ln for ln in lines if "候选 g = tanh" not in ln]
removed = len(lines) - len(kept)
t = "".join(kept)
if removed:
    print(f"lstm-gates：移除旧的候选框 {removed} 行")
anchor = (
    '<line x1="565" y1="250" x2="565" y2="328" stroke="#4B5563" stroke-width="1.25" '
    'class="flow" marker-end="url(#mGray)"/>'
)
assert t.count(anchor) == 1, "锚点未找到"
block = """<!-- 候选 g：tanh(x_t·W_xg + h_{t-1}·U_xg)，与 i_t 相乘后写入传送带 -->
<rect x="250" y="306" width="210" height="54" rx="8" fill="#ffffff" stroke="#94a3b8" stroke-width="1.25"/>
<text x="355" y="328" text-anchor="middle" font-size="13" font-weight="600" fill="#1A1F2E">候选 g = tanh(...)</text>
<text x="355" y="347" text-anchor="middle" font-size="12" fill="#4B5563">由 x_t 与 h_{t-1} 算出</text>
<path d="M 460 333 C 486 333, 500 306, 500 269" fill="none" stroke="#6B7280" stroke-width="1.5" stroke-dasharray="5 4" marker-end="url(#mGray)"/>
<text x="470" y="303" text-anchor="middle" font-size="12" fill="#4B5563">c̃_t</text>
"""
t = t.replace(anchor, block + anchor, 1)
p.write_text(t, encoding="utf-8")
print("lstm-gates 候选框已重排")

# ---------- 3. activation-gradients ----------
p = ROOT / "docs" / "diagrams" / "activation-gradients.svg"
t = p.read_text(encoding="utf-8")
old = '<text x="140" y="265.5" class="note" style="fill:#06b6d4">Sigmoid\' 峰值 0.25</text>'
new = (
    '<text x="520" y="258" text-anchor="end" class="note" style="fill:#06b6d4">'
    "Sigmoid' 峰值 0.25</text>\n"
    '<line x1="523" y1="262" x2="530" y2="274" stroke="#06b6d4" stroke-width="1"/>'
)
if t.count(old) == 1:
    t = t.replace(old, new, 1)
    p.write_text(t, encoding="utf-8")
    print("activation-gradients 峰值标签已归位")
else:
    print("activation-gradients：峰值标签已是目标形态，跳过")
