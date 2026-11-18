"""修 pipeline-overview：方框加宽到能装下文字，并让所有框内文字对齐框中心。

问题：
1. 七个框各 112.5px 宽，但「Transformer」在 17px 粗体下约 103~110px，
   再叠加文字中心比框中心偏右 8.75px —— 最后一个字母被框边切掉；
2. 七个框的文字中心都不在框中心上（偏 1.25~8.75px 不等），整排看着是歪的；
3. 「↻ 重复」标注压在回环弧线上。

修法：
- 箭头间隔 83.3 → 55.5（缩短 1/3），释放的宽度全部给方框：120 → 143.8
  （浏览器实测最宽的标题「预测下一个字」在 17px 粗体下是 102px，
   框宽 120 留出每边 9px；显示缩放 1024/1380 = 0.742，字号仍剩 12.6px）；
- 所有框内文字重算到框中心；
- 回环弧线两端改到对应框的中心，纵向从框底引出；
- 「↻ 重复」标注移到弧线上方的空档。
"""

from __future__ import annotations

import pathlib
import re
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
P = ROOT / "docs" / "diagrams" / "pipeline-overview.svg"

VW, VH = 1380, 330
BOX_W, BOX_H = 143.8, 78
BOX_Y = 108
GAP = 55.5
X0 = 20

N = 7
centers = [round(X0 + i * (BOX_W + GAP) + BOX_W / 2, 1) for i in range(N)]
boxes = [(round(X0 + i * (BOX_W + GAP), 1), BOX_Y, BOX_W, BOX_H) for i in range(N)]

t = P.read_text(encoding="utf-8")

# 1) viewBox
t = re.sub(r'viewBox="0 0 [\d.]+ [\d.]+"', f'viewBox="0 0 {VW} {VH}"', t, count=1)


# 2) 框：按新坐标重写
def rewrite_rects(text: str) -> str:
    idx = [0]

    def repl(m: re.Match[str]) -> str:
        tag = m.group(0)
        if 'width="1000"' in tag or 'height="320"' in tag:
            return tag  # 背景
        i = idx[0]
        idx[0] += 1
        if i >= N:
            return tag
        x, y, w, h = boxes[i]
        tag = re.sub(r'x="[\d.]+"', f'x="{x:.1f}"', tag, count=1)
        tag = re.sub(r'(?<![-\w])y="[\d.]+"', f'y="{y}"', tag, count=1)
        tag = re.sub(r'(?<![-\w])width="[\d.]+"', f'width="{w}"', tag, count=1)
        tag = re.sub(r'(?<![-\w])height="[\d.]+"', f'height="{h}"', tag, count=1)
        return tag

    return re.sub(r"<rect\b[^>]*>", repl, text)


t = rewrite_rects(t)

# 3) 框内文字对齐框中心（按出现顺序：7 组标题 + 7 组副标题）
TITLES = ["文字", "Token", "Embedding", "Transformer", "预测下一个字", "损失", "反向更新"]
SUBS = ["今天天气", "切分 + ID", "向量化", "注意力 + FFN", "logits → 概率", "交叉熵", "梯度下降"]

for title, sub, cx in zip(TITLES, SUBS, centers, strict=True):
    old_t = re.search(rf'<text x="[\d.]+" y="129\.1"[^>]*>{re.escape(title)}</text>', t)
    if old_t:
        t = t.replace(
            old_t.group(0),
            old_t.group(0).replace(
                re.search(r'x="[\d.]+"', old_t.group(0)).group(0), f'x="{cx:.1f}"', 1
            ),
            1,
        )
    old_s = re.search(rf'<text x="[\d.]+" y="166\.9"[^>]*>{re.escape(sub)}</text>', t)
    if old_s:
        t = t.replace(
            old_s.group(0),
            old_s.group(0).replace(
                re.search(r'x="[\d.]+"', old_s.group(0)).group(0), f'x="{cx:.1f}"', 1
            ),
            1,
        )

# 4) 横向连接线：框边到下一框边（一次替换全部，repl 按出现顺序取值）
_line_vals = iter([(boxes[i][0] + BOX_W, boxes[i + 1][0]) for i in range(N - 1)])


def _line_repl(m: re.Match[str]) -> str:
    a, b = next(_line_vals)
    return f'<line x1="{a:.1f}" y1="147" x2="{b:.1f}" y2="147"{m.group(1)}/>'


t = re.sub(
    r'<line x1="[\d.]+" y1="143" x2="[\d.]+" y2="143"([^>]*)/>',
    _line_repl,
    t,
)

# 5) 回环弧线：两端对准首尾框中心，纵向从框底引出
c1, cN = centers[0], centers[-1]
t = re.sub(
    r'<path d="M [\d.]+ [\d.]+ C [\d.]+ [\d.]+, [\d.]+ [\d.]+, [\d.]+ [\d.]+"([^>]*)/>',
    f'<path d="M {cN:.1f} 188 C {cN:.1f} 254, {c1:.1f} 254, {c1:.1f} 188"\\1/>',
    t,
    count=1,
)

# 6) 标题 / 副标题 / 说明文字 / 重复标注：全部居中到新图心
mid = VW / 2
t = t.replace('<text x="640" y="54"', f'<text x="{mid:.1f}" y="54"', 1)
t = t.replace('<text x="640" y="222"', f'<text x="{mid:.1f}" y="216"', 1)
t = t.replace('<text x="640" y="278"', f'<text x="{mid:.1f}" y="296"', 1)

P.write_text(t, encoding="utf-8")
ET.fromstring(t)
print(f"pipeline-overview：viewBox {VW}，框宽 {BOX_W}，文字全部对齐框中心，标注移到弧线上方")
