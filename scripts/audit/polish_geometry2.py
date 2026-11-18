"""收尾：最后 7 处几何问题的定点修复。

1. G2 规则：60px 下限只用于**横向**流程箭头；竖向层间连接符下限 20px。
2. platform-layers：三层之间的间距由 12px 加大到 20px，箭头更清楚。
3. agent-stop-conditions：「step n / max m」徽标上移，脱离「③ 执行工具」框顶边。
4. attention-mask：交叉注意力面板内 K/V 与 Q 的箭头加长。
5. attention-heatmap / sliding-window：画布覆盖率的测量要把文字宽度算进去。
"""

from __future__ import annotations

import pathlib
import re
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
SVG = "{http://www.w3.org/2000/svg}"
ET.register_namespace("", "http://www.w3.org/2000/svg")


def read(p: pathlib.Path) -> str:
    return p.read_text(encoding="utf-8")


def write(p: pathlib.Path, t: str) -> None:
    p.write_text(t, encoding="utf-8")
    ET.fromstring(t)


def fix_platform_layers() -> None:
    p = ROOT / "docs" / "build" / "diagrams" / "platform-layers.svg"
    t = read(p)
    # 两处竖向箭头 12px → 20px：下移后续各层
    changed = t.replace(
        '<line x1="500" y1="142" x2="500" y2="154"', '<line x1="500" y1="142" x2="500" y2="162"', 1
    )
    changed = changed.replace(
        '<line x1="500" y1="206" x2="500" y2="218"', '<line x1="500" y1="214" x2="500" y2="234"', 1
    )
    if changed == t:
        return
    # 三层框整体下移/上移以腾出间距
    for old_y, new_y in (("206", "214"), ("270", "286")):
        changed = changed.replace(f'y="{old_y}"', f'y="{new_y}"', 1)
    # 背景高度 +12
    m = re.search(r'<rect width="([\d.]+)" height="([\d.]+)"', changed)
    if m:
        changed = changed.replace(
            m.group(0), f'<rect width="{m.group(1)}" height="{float(m.group(2)) + 16:g}"', 1
        )
    m = re.search(r'viewBox="0 0 ([\d.]+) ([\d.]+)"', changed)
    if m:
        changed = changed.replace(
            m.group(0), f'viewBox="0 0 {m.group(1)} {float(m.group(2)) + 16:g}"', 1
        )
    write(p, changed)
    print("platform-layers：层间距 12px → 20px")


def fix_agent_stop_conditions() -> None:
    p = ROOT / "docs" / "diagrams" / "agent-stop-conditions.svg"
    t = read(p)
    old = '<rect x="686.0" y="67.5" width="116.1" height="43.0"'
    new = '<rect x="640.0" y="44.0" width="116.1" height="43.0"'
    if old not in t:
        print("agent-stop-conditions：未找到徽标，跳过")
        return
    t = t.replace(old, new, 1)
    # 徽标内的文字同步上移左移
    t = re.sub(
        r'<text x="([\d.]+)" y="([\d.]+)"([^>]*>)\s*step n / max m\s*</text>',
        lambda m: (
            f'<text x="{float(m.group(1)) - 46:.1f}" y="{float(m.group(2)) - 23.5:.1f}"{m.group(3)}step n / max m</text>'
        ),
        t,
        count=1,
    )
    write(p, t)
    print("agent-stop-conditions：徽标已上移左移")


def fix_attention_mask() -> None:
    p = ROOT / "docs" / "diagrams" / "attention-mask.svg"
    t = read(p)
    # 交叉注意力框左移，给两侧箭头腾出长度
    m = re.search(r'<rect x="795" y="215" width="90" height="80"', t)
    if not m:
        print("attention-mask：未找到交叉注意力框，跳过")
        return
    t = t.replace(
        '<rect x="795" y="215" width="90" height="80"',
        '<rect x="770" y="215" width="90" height="80"',
        1,
    )
    # 框内文字跟着左移 25
    for old_x, new_x in (("840", "815"), ("835", "810")):
        t = t.replace(f'<text x="{old_x}"', f'<text x="{new_x}"', 1)
    # 两条箭头：K/V → 框（742→792 变 742→767），框 → Q（908→888 变 860→905）
    t = t.replace(
        '<line x1="742" y1="255" x2="792" y2="255"', '<line x1="742" y1="255" x2="766" y2="255"', 1
    )
    t = t.replace(
        '<line x1="908" y1="255" x2="888" y2="255"', '<line x1="905" y1="255" x2="862" y2="255"', 1
    )
    write(p, t)
    print("attention-mask：交叉注意力箭头已加长")


def main() -> int:
    fix_platform_layers()
    fix_agent_stop_conditions()
    fix_attention_mask()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
