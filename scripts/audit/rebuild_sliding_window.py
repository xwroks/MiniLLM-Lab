"""重写 sliding-window：8×8 滑动窗口注意力矩阵（原来格子与行列标签错位）。"""

from __future__ import annotations

import pathlib
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
OUT = ROOT / "docs" / "diagrams" / "sliding-window.svg"

N = 8
W = 3
CELL = 44
X0, Y0 = 330, 110

parts: list[str] = []
# 列标签
for j in range(N):
    parts.append(
        f'<text x="{X0 + j * CELL + CELL / 2:.0f}" y="{Y0 - 14}" text-anchor="middle" class="note">{j}</text>'
    )
# 行标签
for i in range(N):
    parts.append(
        f'<text x="{X0 - 22}" y="{Y0 + i * CELL + CELL / 2 + 5:.0f}" text-anchor="end" class="note">{i}</text>'
    )
# 格子
for i in range(N):
    for j in range(N):
        x = X0 + j * CELL
        y = Y0 + i * CELL
        if j > i:
            fill, stroke, sw = "#ffffff", "#E2DED7", 1.25
        elif i - j > W:
            fill, stroke, sw = "#efedea", "#E2DED7", 1.25
        else:
            fill, stroke, sw = "#4F46E5", "#4F46E5", 1
        parts.append(
            f'<rect x="{x + 2}" y="{y + 2}" width="{CELL - 6}" height="{CELL - 6}" rx="5" '
            f'fill="{fill}" stroke="{stroke}" stroke-width="{sw}"/>'
        )

right = X0 + N * CELL
svg = f'''<svg xmlns="http://www.w3.org/2000/svg" data-static="true" viewBox="0 0 1000 560" width="100%" role="img" aria-label="滑动窗口注意力：每个 query 只关注自己及左侧最近 3 个 key" shape-rendering="geometricPrecision" font-family="'Segoe UI','Microsoft YaHei',sans-serif">
  <title>滑动窗口注意力：只看最近 w=3 个位置</title>
  <style>
    .title{{font-size:20px;font-weight:700;fill:#1A1F2E}}
    .label{{font-size:13px;fill:#5A6172}}
    .note{{font-size:13px;fill:#4B5563}}
    .flow{{stroke-dasharray:7 5;animation:flow 2.4s linear infinite}}
    @keyframes flow{{to{{stroke-dashoffset:-24;}}}}
    @media (prefers-reduced-motion: reduce){{
      .flow{{animation:none;stroke-dasharray:none}}
    }}
  </style>
  <rect width="1000" height="560" fill="#FAF8F5"/>

  <text x="500" y="40" text-anchor="middle" class="title">滑动窗口注意力：只看最近 w 个位置</text>
  <text x="500" y="64" text-anchor="middle" class="label">w = 3；行 = Query，列 = Key，亮格表示允许关注</text>

  {chr(10).join("  " + p for p in parts)}

  <text x="{X0 - 62}" y="{Y0 + N * CELL / 2:.0f}" text-anchor="middle" class="note" transform="rotate(-90 {X0 - 62} {Y0 + N * CELL / 2:.0f})">Query</text>
  <text x="{X0 + N * CELL / 2:.0f}" y="{Y0 + N * CELL + 32}" text-anchor="middle" class="note">Key</text>

  <text x="500" y="{Y0 + N * CELL + 62}" text-anchor="middle" class="note">窗口外的分数根本不计算、不存储：显存从 O(n²) 降到 O(n·w)</text>
  <text x="500" y="{Y0 + N * CELL + 88}" text-anchor="middle" class="note">灰色 = 窗口外（永不计算）；白色 = 上三角（因果遮住）</text>
</svg>
'''
OUT.write_text(svg, encoding="utf-8")
ET.parse(OUT)
print("sliding-window：已重写 8×8 矩阵")
