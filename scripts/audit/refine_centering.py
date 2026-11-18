"""二次校正：按「当前渲染后的实际偏移」把每张图调到居中。

第一轮是靠平移前的测量决定 dx，但个别图的内容被画布边缘裁切（比如等值线椭圆
压在左边框上），测出的中心本身就不准，于是平移量偏了。

这里不再依赖第一次的算术，而是**直接测当前状态偏多少，就补多少**，迭代到收敛。
对没有 transform 的图，如果偏了，就补一层。
"""

from __future__ import annotations

import importlib.util
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
DIAGRAMS = ROOT / "docs" / "diagrams"
MARK = "data-center-fix"

_spec = importlib.util.spec_from_file_location(
    "_cbp", ROOT / "scripts" / "audit" / "center_by_pixels.py"
)
_mod = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(_mod)
measure = _mod.measure
is_bg = _mod.is_bg

TOL = 2.0
ROUNDS = 3


def current_dx(text: str) -> float | None:
    m = re.search(r'transform="translate\((-?[\d.]+),0\)"\s+' + MARK, text)
    return float(m.group(1)) if m else None


def set_dx(text: str, new_dx: float, vw: float, vh: float) -> str:
    """把平移量设为 new_dx；没有平移层就新建一层。"""
    m = re.search(r'<g transform="translate\((-?[\d.]+),0\)"\s+' + MARK + r'">', text)
    if m:
        return text.replace(m.group(0), f'<g transform="translate({new_dx:.0f},0)" {MARK}>', 1)
    open_m = re.search(r"<svg\b[^>]*>", text)
    body = text[open_m.end() :]
    end = body.rfind("</svg>")
    inner = body[:end]
    insert_at = 0
    for rm in re.finditer(r"<rect\b[^>]*>", inner):
        if is_bg(rm.group(0), vw, vh):
            insert_at = rm.end()
            break
    new_inner = (
        inner[:insert_at]
        + f'\n  <g transform="translate({new_dx:.0f},0)" {MARK}>'
        + inner[insert_at:]
        + "\n  </g>\n"
    )
    new_tag = open_m.group(0)
    if MARK not in new_tag:
        new_tag = new_tag.replace("<svg", f'<svg {MARK}="1"', 1)
    return new_tag + new_inner + "</svg>" + body[end + len("</svg>") :]


def main() -> int:
    total_fixed = 0
    for rnd in range(1, ROUNDS + 1):
        fixed = 0
        for path in sorted(DIAGRAMS.glob("*.svg")):
            if path.name.startswith("_"):
                continue
            text = path.read_text(encoding="utf-8")
            try:
                m = measure(path)
            except Exception:  # noqa: BLE001
                continue
            if not m:
                continue
            lo, hi, vw, vh = m
            vb = re.search(r'viewBox="(-?[\d.]+) (-?[\d.]+) ([\d.]+) ([\d.]+)"', text)
            if not vb:
                continue
            vx = float(vb.group(1))
            off = vx + vw / 2 - (lo + hi) / 2
            if abs(off) <= TOL:
                continue
            old = current_dx(text)
            base = old if old is not None else 0.0
            new_dx = base + off
            # 不能把内容推出画布
            if lo + off < vx + 1 or hi + off > vx + vw - 1:
                print(f"  - {path.name}: 需 {off:+.1f} 但会出界（{lo:.0f}..{hi:.0f}）")
                continue
            path.write_text(set_dx(text, new_dx, vw, vh), encoding="utf-8")
            fixed += 1
            print(f"  ✓ 第{rnd}轮 {path.name:32} {off:+6.1f} → dx={new_dx:+.0f}")
        total_fixed += fixed
        print(f"  第 {rnd} 轮修了 {fixed} 张")
        if not fixed:
            break
    print(f"\n累计校正 {total_fixed} 次")
    return 0


if __name__ == "__main__":
    sys.exit(main())
