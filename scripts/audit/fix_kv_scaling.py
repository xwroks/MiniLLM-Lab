"""按线性比例重绘 kv-cache-scaling 的柱状图（原图柱子越出绘图区、标签压标题）。"""

from __future__ import annotations

import pathlib
import re
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
ET.register_namespace("", "http://www.w3.org/2000/svg")

p = ROOT / "docs" / "diagrams" / "kv-cache-scaling.svg"
text = p.read_text(encoding="utf-8")

# 线性比例：0 GiB → y=330（基线），64 GiB → y=110（轴顶）
BASE, TOP, MAX = 330.0, 110.0, 64.0
SCALE = (BASE - TOP) / MAX


def bar_y(value: float) -> tuple[float, float]:
    h = value * SCALE
    return BASE - h, h


bars = [
    ("2 GiB", 2.0, "#93c5fd", 110, 0.00),
    ("8 GiB", 8.0, "#60a5fa", 320, 0.15),
    ("32 GiB", 32.0, "#3b82f6", 530, 0.30),
    ("64 GiB", 64.0, "#1d4ed8", 740, 0.45),
]

new_bars: list[str] = []
for label, value, color, x, delay in bars:
    y, h = bar_y(value)
    new_bars.append(
        f'<rect class="bar" data-anim="1" style="animation-delay:{delay:.2f}s" '
        f'x="{x}" y="{y:.1f}" width="120" height="{h:.1f}" fill="{color}" rx="2"/>'
        f'<text x="{x + 60}" y="{y - 8:.1f}" text-anchor="middle" class="note">{label}</text>'
    )

# 权重虚线：15 GiB
weight_y = BASE - 15.0 * SCALE

# 红框挪到左侧空白区，不再压柱子
old_hot = re.search(r'<g class="hot"[^>]*>.*?</g>', text, re.S)
assert old_hot, "找不到 hot 组"
new_hot = (
    '<g class="hot" data-anim="1">'
    '<rect x="96" y="150" width="256" height="58" rx="8" fill="#fee2e2" stroke="#ef4444" stroke-width="1.75"/>'
    '<text x="224" y="174" text-anchor="middle" class="note" fill="#B91C1C">128K 时 KV ≈ 64 GiB</text>'
    '<text x="224" y="194" text-anchor="middle" class="note" fill="#B91C1C">≈ 权重的 4–5 倍</text>'
    "</g>"
)
text = text[: old_hot.start()] + new_hot + text[old_hot.end() :]

# 替换四根柱子（连同各自的数值标签）
for (label, _, _, x, _), new in zip(bars, new_bars, strict=False):
    pattern = re.compile(
        rf'<rect class="bar"[^>]*x="{x}"[^>]*/>\s*<text x="{x + 60}"[^>]*>{re.escape(label)}</text>',
        re.S,
    )
    text, n = pattern.subn(new, text, count=1)
    assert n == 1, f"{label} 未替换"

# 权重线位置与标注
text = re.sub(
    r'<line x1="80" y1="[\d.]+" x2="930" y2="[\d.]+" stroke="#22c55e"',
    f'<line x1="80" y1="{weight_y:.1f}" x2="930" y2="{weight_y:.1f}" stroke="#22c55e"',
    text,
    count=1,
)
text = re.sub(
    r'<text x="926" y="170" text-anchor="end" class="note" fill="#15803D">',
    f'<text x="926" y="{weight_y - 6:.1f}" text-anchor="end" class="note" fill="#15803D">',
    text,
    count=1,
)

p.write_text(text, encoding="utf-8")
ET.fromstring(text)
print("kv-cache-scaling：柱子改线性比例、标签回到柱顶、红框移到左侧空白")
print(f"  比例 {SCALE:.2f}px/GiB，权重线 y={weight_y:.0f}")
