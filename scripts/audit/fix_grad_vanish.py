"""重排 grad-vanish-rnn：六个状态框改为同基线递减柱，消除"上升阶梯"的误读。"""

from __future__ import annotations

import pathlib
import re
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
p = ROOT / "docs" / "diagrams" / "grad-vanish-rnn.svg"
t = p.read_text(encoding="utf-8")

# 六个框：同一基线 y=250，高度依次 80→50，间距统一
BASE = 250.0
W = 87.9
heights = [80, 74, 68, 62, 56, 50]
xs = [90.0, 200.0, 310.0, 420.0, 530.0, 640.0]

old_rects = re.findall(
    r'<rect x="[\d.]+" y="\d+" width="87\.9" height="\d+" fill="#dbeafe"[^>]*/>', t
)
assert len(old_rects) == 6, f"预期 6 个框，实际 {len(old_rects)}"

for old, h, x in zip(old_rects, heights, xs, strict=False):
    delay = re.search(r"animation-delay:([\d.]+)s", old)
    style = f' style="animation-delay:{delay.group(1)}s"' if delay else ""
    new = (
        f'<rect x="{x:.1f}" y="{BASE - h:.1f}" width="{W}" height="{h}" '
        f'fill="#dbeafe" stroke="#3b82f6" stroke-width="1.25" class="fade" data-anim="1"{style}/>'
    )
    t = t.replace(old, new, 1)

# 六个标签：框内居中
old_labels = re.findall(r'<text x="[\d.]+" y="\d+" text-anchor="middle" class="note">h\d</text>', t)
assert len(old_labels) == 6, f"预期 6 个标签，实际 {len(old_labels)}"
for i, (old, h, x) in enumerate(zip(old_labels, heights, xs, strict=False), start=1):
    y = BASE - h + h / 2 + 5
    t = t.replace(
        old,
        f'<text x="{x + W / 2:.1f}" y="{y:.1f}" text-anchor="middle" class="note">h{i}</text>',
        1,
    )

# 基线贯穿六根柱子
t = t.replace(
    '<line x1="60" y1="230" x2="720" y2="230" stroke="#cbd5e1" stroke-width="1.25" />',
    f'<line x1="{xs[0]:.0f}" y1="{BASE:.0f}" x2="{xs[-1] + W + 30:.0f}" y2="{BASE:.0f}" '
    'stroke="#cbd5e1" stroke-width="1.25"/>'
    f'<text x="{xs[-1] + W + 34:.0f}" y="{BASE + 4:.0f}" class="note">层</text>',
    1,
)

# 说明文字下移到基线之下
t = t.replace(
    '<text x="30" y="270" class="label">梯度 = 每步的 Wᵀ · 激活导数连乘</text>',
    '<text x="30" y="278" class="label">梯度 = 每步的 Wᵀ · 激活导数连乘 —— 越往回传，连乘次数越多</text>'
    f'<text x="{xs[0]:.0f}" y="{BASE - 96:.0f}" class="note" fill="#1d4ed8">'
    "← 反向传播方向：越靠左（越早）梯度越大，越靠右衰减越狠</text>",
    1,
)

p.write_text(t, encoding="utf-8")
ET.parse(p)
print("grad-vanish-rnn：六框改为同基线递减柱")
