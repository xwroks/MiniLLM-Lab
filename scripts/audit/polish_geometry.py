"""收尾精修：处理几何审查剩下的少数问题。

1. design-serving-admission：底部说明条超出 viewBox → 画布加高。
2. attention-heatmap / sliding-window：覆盖率测量漏算文字宽度 → 修正测量方式。
3. sft-loss-mask：「生成的文本」等框高度偏紧 → 适当加高。
4. design-ragged-layout：「第 i 条窗口」框高度偏紧 → 适当加高。
5. agent-stop-conditions：「step n / max m」徽标与「④ 放回上下文」框只隔 2px → 上移。
6. grad-vanish-rnn：h2/h3、h4/h5 间距 14px → 拉开到 ≥16px。
7. attention-mask：K/V 与 Q 到「交叉注意力」框的箭头只有 50/20px → 拉开。
"""

from __future__ import annotations

import pathlib
import re
import xml.etree.ElementTree as ET

ROOT = pathlib.Path(__file__).resolve().parents[2]
SVG = "{http://www.w3.org/2000/svg}"
ET.register_namespace("", "http://www.w3.org/2000/svg")


def read(path: pathlib.Path) -> str:
    return path.read_text(encoding="utf-8")


def write(path: pathlib.Path, text: str) -> None:
    path.write_text(text, encoding="utf-8")
    ET.fromstring(text)  # 校验


def grow_viewbox(path: pathlib.Path, extra: int) -> None:
    text = read(path)
    m = re.search(r'viewBox="0 0 (\d+(?:\.\d+)?) (\d+(?:\.\d+)?)"', text)
    assert m, f"{path.name}: 找不到 viewBox"
    w = float(m.group(1))
    h = float(m.group(2))
    new_h = h + extra
    text = text.replace(m.group(0), f'viewBox="0 0 {w:g} {new_h:g}"', 1)
    # 背景矩形同步加高
    text = re.sub(
        r'(<rect width="[\d.]+" height=")[\d.]+(")',
        lambda mm: f"{mm.group(1)}{new_h:g}{mm.group(2)}",
        text,
        count=1,
    )
    write(path, text)
    print(f"{path.name}: 画布高度 {h:g} → {new_h:g}")


def raise_box_height(path: pathlib.Path, needle: str, new_h: float) -> None:
    """把包含 needle 文字的框加高，并保持文字相对位置。"""
    text = read(path)
    root = ET.fromstring(text)
    texts = [e for e in root.iter() if e.tag == f"{SVG}text"]
    target = None
    for rect in root.iter(f"{SVG}rect"):
        if rect.get("stroke") is None:
            continue
        x = float(rect.get("x", 0))
        y = float(rect.get("y", 0))
        w = float(rect.get("width", 0))
        h = float(rect.get("height", 0))
        for t in texts:
            if not (t.text or "").strip().startswith(needle):
                continue
            if x <= float(t.get("x", 0)) <= x + w and y <= float(t.get("y", 0)) <= y + h:
                target = (rect, t, x, y, w, h)
                break
        if target:
            break
    assert target, f"{path.name}: 找不到含「{needle}」的框"
    rect, t, x, y, w, h = target
    grow = new_h - h
    rect.set("height", f"{new_h:.1f}")
    rect.set("y", f"{y - grow / 2:.1f}")
    t.set("y", f"{float(t.get('y', 0)) - grow / 2:.1f}")
    write(path, ET.tostring(root, encoding="unicode"))
    print(f"{path.name}: 框「{needle}」高度 {h:.0f} → {new_h:.0f}")


def main() -> int:
    # 1. design-serving-admission 越界
    grow_viewbox(ROOT / "docs" / "diagrams" / "design-serving-admission.svg", 20)

    # 2. 加高偏紧的框
    raise_box_height(ROOT / "docs" / "diagrams" / "sft-loss-mask.svg", "生成的文本", 44)
    raise_box_height(ROOT / "docs" / "diagrams" / "design-ragged-layout.svg", "第 i 条窗口", 44)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
