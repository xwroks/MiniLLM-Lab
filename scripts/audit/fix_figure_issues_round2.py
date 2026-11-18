"""修复本轮目视核查发现的问题（外部图 7 处 + 内联 SVG 2 处）。"""

from __future__ import annotations

import pathlib
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
D = ROOT / "docs" / "diagrams"
C = ROOT / "docs" / "v1" / "content"


def patch(path: pathlib.Path, pairs: list[tuple[str, str]], label: str) -> None:
    t = path.read_text(encoding="utf-8")
    for old, new in pairs:
        n = t.count(old)
        assert n >= 1, f"{path.name}: 未找到 {old[:60]}"
        t = t.replace(old, new)
    path.write_text(t, encoding="utf-8")
    if path.suffix == ".svg":
        ET.fromstring(t)
    print(f"  ✓ {label}")


# 1) pipeline-overview：回环箭头指向最左框（原来指向 Transformer 自身）
patch(
    D / "pipeline-overview.svg",
    [
        (
            '<path d="M 1210 182 C 1210 240, 635 250, 635 182" marker-end="url(#a)" />',
            '<path d="M 1210 182 C 1210 246, 73 246, 73 182" marker-end="url(#a)" />',
        ),
        (
            '<text x="640" y="278" text-anchor="middle" class="small">',
            '<text x="640" y="232" text-anchor="middle" class="small">'
            "<tspan>↻ 重复：下一轮仍从「文字」重新前向</tspan></text>"
            '<text x="640" y="278" text-anchor="middle" class="small">',
        ),
    ],
    "pipeline-overview：回环指向起点 + 加「重复」标注",
)

# 2) attention-weights：删掉叠在「小猫」上的多余蓝圈
patch(
    D / "attention-weights.svg",
    [('<circle cx="113" cy="102" r="28" fill="none" stroke="#3b82f6" stroke-width="2" />', "")],
    "attention-weights：删除无意义的蓝圈",
)

# 3) swiglu-gating：⊙ 框右移，两个说明标签简化并拉开
patch(
    D / "swiglu-gating.svg",
    [
        (
            '<rect x="448.5" y="140" width="100" height="64"',
            '<rect x="462" y="140" width="100" height="64"',
        ),
        ('<text x="498.5" y="168.0"', '<text x="512" y="168.0"'),
        ('<text x="498.5" y="188.0"', '<text x="512" y="188.0"'),
        (
            '<line x1="548.5" y1="172" x2="608.6" y2="172"',
            '<line x1="562" y1="172" x2="608.6" y2="172"',
        ),
        (
            '<text x="470" y="226" class="note">门控像阀门：负数接近 0，正数近似原值</text>',
            '<text x="512" y="226" text-anchor="middle" class="note">门控像阀门：负数≈0，正数≈原值</text>',
        ),
        (
            '<text x="700" y="226" class="note">乘完再降维，参数量约 3 × d × 4d</text>',
            '<text x="678" y="226" text-anchor="middle" class="note">参数量约 3 × d × 4d</text>',
        ),
    ],
    "swiglu-gating：⊙ 框右移 + 两个标签拉开",
)

# 4) loss-curves：红色警示块改淡，不再压住曲线
patch(
    D / "loss-curves.svg",
    [
        (
            'fill="#ef4444"',
            'fill="#FEE2E2"',
        ),
    ],
    "loss-curves：红色警示块改为淡红",
)

# 5) loss-logits-vs-prob：副标题与框顶重叠 → 上移
patch(
    D / "loss-logits-vs-prob.svg",
    [('<text x="500" y="60" text-anchor="middle"', '<text x="500" y="52" text-anchor="middle"')],
    "loss-logits-vs-prob：副标题上移，不再压框",
)

# 6) ffnn-lm-dataflow：「① 固定窗口」压在括号横线上 → 上移
patch(
    D / "ffnn-lm-dataflow.svg",
    [
        (
            '<text x="60" y="92" class="label">① 固定窗口',
            '<text x="60" y="82" class="label">① 固定窗口',
        )
    ],
    "ffnn-lm-dataflow：小节标题上移，脱开括号线",
)

# 7) multihead-weights：删掉没有说明的双重边框
patch(
    D / "multihead-weights.svg",
    [
        (
            '<rect class="head" data-anim="1" x="26" y="88" width="218" height="128" rx="10" '
            'fill="none" stroke="#3b82f6" stroke-width="2" />',
            "",
        )
    ],
    "multihead-weights：删除无说明的外层高亮框",
)

# 8) ch14 内联：橙色箭头落进 Key 框内部 → 收到框顶边
patch(
    C / "ch14.md",
    [
        (
            '<path d="M 80 110 Q 100 60 140 90"',
            '<path d="M 80 110 Q 100 58 150 90"',
        )
    ],
    "ch14 内联：点积箭头落在 Key 框顶边",
)

# 9) ch15 内联：残差线只有 20px 短线 → 画成绕行旁路；并限制显示宽度
patch(
    C / "ch15.md",
    [
        (
            '<path d="M 60 130 L 80 130" stroke="#22c55e" stroke-width="2" stroke-dasharray="4,3"/>',
            '<path d="M 80 90 L 62 90 L 62 155 L 80 155" fill="none" stroke="#22c55e" '
            'stroke-width="2" stroke-dasharray="4,3"/>',
        ),
        (
            '<path d="M 60 250 L 80 250" stroke="#22c55e" stroke-width="2" stroke-dasharray="4,3"/>',
            '<path d="M 80 210 L 62 210 L 62 275 L 80 275" fill="none" stroke="#22c55e" '
            'stroke-width="2" stroke-dasharray="4,3"/>',
        ),
        (
            '<text x="30" y="135" fill="#15803D" font-size="10">残差+</text>',
            '<text x="4" y="126" fill="#15803D" font-size="12">残差+</text>',
        ),
        (
            '<text x="30" y="255" fill="#15803D" font-size="10">残差+</text>',
            '<text x="4" y="246" fill="#15803D" font-size="12">残差+</text>',
        ),
        ('<svg viewBox="0 0 450 380"', '<svg viewBox="0 0 450 380" style="max-width:640px"'),
    ],
    "ch15 内联：残差改绕行旁路 + 限制显示宽度",
)

print("\n全部修复完成")
