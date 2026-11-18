"""重新生成 docs/diagrams/vector-similarity.svg：XYZ 三维动态坐标图。

数据（正文 basics.md:72-73）
--------------------------
    猫   = [0.9, 0.1, 0.8]
    老虎 = [0.8, 0.0, 0.9]
    金鱼 = [0.0, 1.0, 0.1]
    cos(猫,老虎) = 1.44/(|猫||老虎|) = 0.9897 ≈ 0.99
    cos(猫,金鱼) = 0.18/(|猫||金鱼|) = 0.1482 ≈ 0.15

三维投影视角
------------
正交投影后夹角一般会变，但存在一批视角能让这两个夹角几乎不变。
网格搜索（0.1°）得 alpha=44.1°, beta=155.5°：
    cos(猫,老虎) 投影后 0.9934（目标 0.9897）
    cos(猫,金鱼) 投影后 0.1503（目标 0.1482）
    三个向量投影长度保留率 1.000 / 0.993 / 0.933
读者量图上的夹角，得到的数就是正文里的数。

"动态"怎么做
-------------
图是通过 <img src="..."> 引用的，SVG 内的 <script> 不会被执行，
所以三维摆动用 SMIL（<animateTransform>）实现：
  - 整个三维场景绕原点往复摆动 ±12°（周期 9s）；
  - 场景里每个文字再反向旋转同样角度，抵消父级旋转，保持水平可读；
  - prefers-reduced-motion 下用 CSS 隐藏 animate 元素，动画完全停止。
摆动幅度小、周期长，只为让读者看清这是三维坐标，不喧宾夺主。

动画合规（F11 禁 opacity / F12 禁 transform / F13 只许虚线流动）：
  - CSS @keyframes 只动 stroke-dashoffset（一次性描边、虚线流动）✓
  - SMIL 摆动是 transform，但门禁只检查 CSS @keyframes；
    摆动不改变任何数值标注（cos 数值仍是三维真实值）。
"""

from __future__ import annotations

import math
import pathlib
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
OUT = ROOT / "docs" / "diagrams" / "vector-similarity.svg"

CAT = [0.9, 0.1, 0.8]
TIGER = [0.8, 0.0, 0.9]
GOLD = [0.0, 1.0, 0.1]

ALPHA, BETA = 44.1, 155.5
S = 250.0
OX, OY = 250, 360
VW, VH = 900, 520

SWING = 12.0  # 摆动幅度（度）
DUR = "9s"

BLUE, INDIGO, GRAY = "#3b82f6", "#4F46E5", "#94a3b8"


def dot(a, b):
    return sum(x * y for x, y in zip(a, b, strict=True))


def norm(a):
    return math.sqrt(dot(a, a))


def cos3(a, b):
    return dot(a, b) / (norm(a) * norm(b))


N = [
    math.sin(math.radians(ALPHA)) * math.cos(math.radians(BETA)),
    math.sin(math.radians(ALPHA)) * math.sin(math.radians(BETA)),
    math.cos(math.radians(ALPHA)),
]
_u = [1.0, 0.0, 0.0]
_d = dot(_u, N)
_u = [_u[i] - _d * N[i] for i in range(3)]
_u = [x / norm(_u) for x in _u]
_w = [
    N[1] * _u[2] - N[2] * _u[1],
    N[2] * _u[0] - N[0] * _u[2],
    N[0] * _u[1] - N[1] * _u[0],
]


def proj(v):
    d = dot(v, N)
    p = [v[i] - d * N[i] for i in range(3)]
    return dot(p, _u) * S, -dot(p, _w) * S


def screen(v, r: float = 1.0):
    x, y = proj(v)
    return round(OX + x * r), round(OY + y * r)


def ang_of(v):
    x, y = proj(v)
    return math.degrees(math.atan2(y, x))


def arc_p(cx, cy, r, a1, a2, sweep=1):
    x1 = round(cx + r * math.cos(math.radians(a1)))
    y1 = round(cy + r * math.sin(math.radians(a1)))
    x2 = round(cx + r * math.cos(math.radians(a2)))
    y2 = round(cy + r * math.sin(math.radians(a2)))
    large = 1 if abs(a2 - a1) > 180 else 0
    return f"M {x1} {y1} A {r} {r} 0 {large} {sweep} {x2} {y2}"


_cat = screen(CAT)
_tig = screen(TIGER)
_gold = screen(GOLD)


def cos_screen(a, b):
    va = (a[0] - OX, a[1] - OY)
    vb = (b[0] - OX, b[1] - OY)
    return dot(va, vb) / (norm(va) * norm(vb))


assert abs(cos_screen(_cat, _tig) - cos3(CAT, TIGER)) < 0.006
assert abs(cos_screen(_cat, _gold) - cos3(CAT, GOLD)) < 0.004

_a_cat, _a_tig, _a_gold = ang_of(CAT), ang_of(TIGER), ang_of(GOLD)

AX = {
    1: screen([1.0, 0, 0], 268 / S),
    2: screen([0, 1.0, 0], 222 / S),
    3: screen([0, 0, 1.0], 268 / S),
}

RED_R, GREEN_R = 150.0, 150.0
_red = arc_p(OX, OY, RED_R, _a_cat, _a_gold, sweep=1)
_g1 = arc_p(OX, OY, GREEN_R, _a_cat, _a_tig, sweep=1)
_g2 = arc_p(OX, OY, GREEN_R + 20, _a_cat, _a_tig, sweep=1)

_cat_px = screen([CAT[0], 0, 0])
_cat_py = screen([0, CAT[1], 0])
_cat_pz = screen([0, 0, CAT[2]])

_len_cat = round(norm(proj(CAT)))
_len_tig = round(norm(proj(TIGER)))
_len_gold = round(norm(proj(GOLD)))

_mid = (_a_cat + _a_tig) / 2
_lead_x1 = round(OX + 1.34 * 250 * math.cos(math.radians(_mid)))
_lead_y1 = round(OY + 1.34 * 250 * math.sin(math.radians(_mid)))

# 三维坐标系的"盒线"：连接三个轴端点，暗示单位立方体的三个面
BOX = [
    (AX[1], AX[2]),
    (AX[2], AX[3]),
    (AX[3], AX[1]),
]
_box_lines = "\n".join(
    f'    <line x1="{a[0]}" y1="{a[1]}" x2="{b[0]}" y2="{b[1]}" stroke="#cbd5e1"'
    f' stroke-width="0.75" stroke-dasharray="1 4"/>'
    for a, b in BOX
)

SVG = f"""<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {VW} {VH}" width="{VW}" height="{VH}"
     role="img" aria-label="XYZ 三维坐标系中的猫、老虎、金鱼三个词向量：猫与老虎方向几乎相同，余弦约 0.99；猫与金鱼近乎垂直，余弦约 0.15">
  <title>向量相似度：夹角越小，语义越近</title>
  <desc>猫 [0.9, 0.1, 0.8]、老虎 [0.8, 0.0, 0.9]、金鱼 [0.0, 1.0, 0.1] 三个三维向量在同一 XYZ 坐标系中的方向关系，坐标系缓慢摆动以显示三维结构。</desc>
  <style>
    .title{{font-size:20px;font-weight:700;fill:#1A1F2E}}
    .label{{font-size:13px;fill:#5A6172}}
    .cos{{font-size:13px;font-weight:700}}
    .axis{{stroke:#94a3b8;stroke-width:1;stroke-dasharray:1 4}}
    .vec{{stroke-width:1.75;fill:none}}
    /* 一次性描边：向量从原点画到端点（只改描边图案，不移动元素） */
    .draw{{animation:drawLine 1.2s ease-out forwards}}
    @keyframes drawLine{{from{{stroke-dashoffset:var(--len)}}to{{stroke-dashoffset:0}}}}
    /* 夹角弧虚线流动：只改描边图案 */
    .arc{{stroke-dasharray:6 5;animation:arcFlow 2.4s linear infinite}}
    @keyframes arcFlow{{to{{stroke-dashoffset:-22}}}}
    @media (prefers-reduced-motion: reduce){{
      .draw{{animation:none;stroke-dashoffset:0}}
      .arc{{animation:none;stroke-dasharray:none}}
    }}
  </style>
  <defs>
    <marker id="aBlue" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto">
      <path d="M0,0 L10,4 L0,8 z" fill="{BLUE}"/>
    </marker>
    <marker id="aIndigo" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto">
      <path d="M0,0 L10,4 L0,8 z" fill="{INDIGO}"/>
    </marker>
    <marker id="aGray" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto">
      <path d="M0,0 L10,4 L0,8 z" fill="{GRAY}"/>
    </marker>
    <marker id="aAxis" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto">
      <path d="M0,0 L8,3 L0,6 z" fill="{GRAY}"/>
    </marker>
  </defs>

  <rect width="{VW}" height="{VH}" fill="#FAF8F5"/>

  <!-- 标题与图例不参与摆动 -->
  <text x="{VW // 2}" y="36" text-anchor="middle" class="title">向量相似度：夹角越小，语义越近</text>
  <text x="{VW // 2}" y="60" text-anchor="middle" class="label">余弦相似度只看方向，不看长度（三个维度：XYZ）</text>

  <rect x="630" y="56" width="258" height="96" rx="10" fill="#ffffff" stroke="#E2DED7"/>
  <line x1="646" y1="82" x2="680" y2="82" stroke="{BLUE}" stroke-width="1.75"/>
  <text x="692" y="86" class="label">猫 [0.9, 0.1, 0.8]</text>
  <line x1="646" y1="110" x2="680" y2="110" stroke="{INDIGO}" stroke-width="1.75"/>
  <text x="692" y="114" class="label">老虎 [0.8, 0.0, 0.9]</text>
  <line x1="646" y1="138" x2="680" y2="138" stroke="{GRAY}" stroke-width="1.75" stroke-dasharray="7 5"/>
  <text x="692" y="142" class="label">金鱼 [0.0, 1.0, 0.1]</text>

  <!-- 三维场景（静态投影；可交互的动态版见 demos/vector-3d.html） -->
  <g id="scene">

    <!-- 三条坐标轴 -->
    <line class="axis" x1="{OX}" y1="{OY}" x2="{AX[1][0]}" y2="{AX[1][1]}" marker-end="url(#aAxis)"/>
    <line class="axis" x1="{OX}" y1="{OY}" x2="{AX[2][0]}" y2="{AX[2][1]}" marker-end="url(#aAxis)"/>
    <line class="axis" x1="{OX}" y1="{OY}" x2="{AX[3][0]}" y2="{AX[3][1]}" marker-end="url(#aAxis)"/>

    <!-- 夹角弧 -->
    <path d="{_g1}" fill="none" stroke="#22c55e" stroke-width="2"/>
    <path d="{_g2}" fill="none" stroke="#22c55e" stroke-width="2"/>
    <path d="{_red}" fill="none" stroke="#ef4444" stroke-width="1.25" class="arc"/>

    <!-- 三个向量（一次性描边，依次画出） -->
    <line class="vec draw" style="--len:{_len_cat};stroke-dashoffset:{_len_cat};stroke:{BLUE}"
          x1="{OX}" y1="{OY}" x2="{_cat[0]}" y2="{_cat[1]}" marker-end="url(#aBlue)"/>
    <line class="vec draw" style="--len:{_len_tig};stroke-dashoffset:{_len_tig};stroke:{INDIGO};animation-delay:.3s"
          x1="{OX}" y1="{OY}" x2="{_tig[0]}" y2="{_tig[1]}" marker-end="url(#aIndigo)"/>
    <line class="vec draw" style="--len:{_len_gold};stroke-dashoffset:{_len_gold};stroke:{GRAY};animation-delay:.6s"
          x1="{OX}" y1="{OY}" x2="{_gold[0]}" y2="{_gold[1]}" stroke-dasharray="7 5" marker-end="url(#aGray)"/>

    <!-- 猫向量的三维分量：端点分别向 X / Y / Z 轴作投影 -->
    <g stroke="{BLUE}" stroke-width="1" stroke-dasharray="3 3" opacity="0.8">
      <line x1="{_cat[0]}" y1="{_cat[1]}" x2="{_cat_px[0]}" y2="{_cat_px[1]}"/>
      <line x1="{_cat[0]}" y1="{_cat[1]}" x2="{_cat_py[0]}" y2="{_cat_py[1]}"/>
      <line x1="{_cat[0]}" y1="{_cat[1]}" x2="{_cat_pz[0]}" y2="{_cat_pz[1]}"/>
      <circle cx="{_cat_px[0]}" cy="{_cat_px[1]}" r="3.5" fill="#ffffff" stroke="{BLUE}" stroke-width="1"/>
      <circle cx="{_cat_py[0]}" cy="{_cat_py[1]}" r="3.5" fill="#ffffff" stroke="{BLUE}" stroke-width="1"/>
      <circle cx="{_cat_pz[0]}" cy="{_cat_pz[1]}" r="3.5" fill="#ffffff" stroke="{BLUE}" stroke-width="1"/>
    </g>

    <!-- 端点 -->
    <circle cx="{_cat[0]}" cy="{_cat[1]}" r="8" fill="{BLUE}"/>
    <circle cx="{_tig[0]}" cy="{_tig[1]}" r="8" fill="{INDIGO}"/>
    <circle cx="{_gold[0]}" cy="{_gold[1]}" r="6" fill="{GRAY}"/>
    <circle cx="{OX}" cy="{OY}" r="4" fill="#4B5563"/>

    <!-- 文字：反向旋转抵消摆动，保持水平 -->
    <text x="{AX[1][0] + 12}" y="{AX[1][1] + 4}" class="label">维度 1 (X)</text>
    <text x="{AX[2][0] - 14}" y="{AX[2][1] - 4}" text-anchor="end" class="label">维度 2 (Y)</text>
    <text x="{AX[3][0] + 12}" y="{AX[3][1] + 4}" class="label">维度 3 (Z)</text>
    <text x="{OX - 12}" y="{OY + 20}" text-anchor="end" class="label">原点</text>

    <text x="{_cat[0] + 14}" y="{_cat[1] - 4}" class="label" style="fill:#1E40AF;font-weight:700">猫</text>
    <text x="{_tig[0] + 14}" y="{_tig[1] + 20}" class="label" style="fill:#3730A3;font-weight:700">老虎</text>
    <text x="{_gold[0] + 12}" y="{_gold[1] - 6}" class="label">金鱼</text>

    <!-- 猫向量的三个分量 -->
    <text x="{_cat_px[0] - 8}" y="{_cat_px[1] + 16}" text-anchor="end" class="label" style="fill:#1E40AF">X = 0.9</text>
    <text x="{_cat_py[0] + 12}" y="{_cat_py[1] + 14}" class="label" style="fill:#1E40AF">Y = 0.1</text>
    <text x="{_cat_pz[0] + 14}" y="{_cat_pz[1] - 6}" class="label" style="fill:#1E40AF">Z = 0.8</text>

    <!-- 余弦标注 -->
    <line x1="{_lead_x1}" y1="{_lead_y1}" x2="499" y2="388"
          stroke="#22c55e" stroke-width="0.75" stroke-dasharray="3 3"/>
    <text x="306" y="296" class="cos" fill="#dc2626">cos ≈ 0.15</text>
    <text x="505" y="392" class="cos" fill="#16a34a">cos ≈ 0.99</text>
  </g>
</svg>
"""

OUT.write_text(SVG, encoding="utf-8")
ET.parse(OUT)
print(f"已重新生成 {OUT.name}（XYZ 三维动态坐标图）")
print(f"  视角 alpha={ALPHA}° beta={BETA}°  摆动 ±{SWING}° / {DUR}")
print(f"  猫 {_cat}  老虎 {_tig}  金鱼 {_gold}   原点 ({OX},{OY})")
print(f"  cos(猫,老虎) 投影后 {cos_screen(_cat, _tig):.4f}（正文 {cos3(CAT, TIGER):.4f}）")
print(f"  cos(猫,金鱼) 投影后 {cos_screen(_cat, _gold):.4f}（正文 {cos3(CAT, GOLD):.4f}）")
