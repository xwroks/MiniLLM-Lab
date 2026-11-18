"""恢复连接线上的「虚线流动」动画——它是阅读辅助，不移动任何元素。

规则：
- 只加在 `.flow`（连接线）上，动画通道只用 `stroke-dashoffset`；
- 位移量取虚线周期的整数倍（-2 × (dash + gap)），循环时图案无缝衔接、不跳动；
- 速度放慢到 2.4s 一圈，避免抢注意力；
- 不恢复任何几何、透明度、颜色的循环动画。
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DIAG_DIRS = [ROOT / "docs" / "diagrams", ROOT / "docs" / "build" / "diagrams"]

DURATION = "2.4s"
FLOW_RE = re.compile(r"(\.flow\s*\{)([^}]*)(\})")
DASH_RE = re.compile(r"stroke-dasharray\s*:\s*([0-9.]+)\s+([0-9.]+)")
KF_FLOW_RE = re.compile(r"@keyframes\s+flow\s*\{[^}]*\}")


def process(path: Path) -> tuple[bool, int]:
    text = path.read_text(encoding="utf-8")
    if not FLOW_RE.search(text):
        return False, 0
    if "animation:flow" in text:
        return False, 0

    m = FLOW_RE.search(text)
    body = m.group(2)
    dash = DASH_RE.search(body)
    if not dash:
        return False, 0
    period = float(dash.group(1)) + float(dash.group(2))
    step = -2 * period  # 整数倍周期 → 循环时虚线图案无缝

    new_body = body.rstrip()
    if not new_body.endswith(";"):
        new_body += ";"
    new_body += f"animation:flow {DURATION} linear infinite;"
    text = text[: m.start(2)] + new_body + text[m.end(2) :]

    if not KF_FLOW_RE.search(text):
        kf = f"@keyframes flow{{to{{stroke-dashoffset:{step:g};}}}}"
        # 放进 <style> 的开头，紧跟其他关键帧
        style_end = text.find("</style>")
        if style_end < 0:
            return False, 0
        text = text[:style_end] + "    " + kf + "\n" + text[style_end:]

    path.write_text(text, encoding="utf-8")
    return True, int(period)


def main() -> int:
    done = 0
    for directory in DIAG_DIRS:
        if not directory.is_dir():
            continue
        for path in sorted(directory.glob("*.svg")):
            ok, period = process(path)
            if ok:
                done += 1
                if done <= 5:
                    print(f"{path.name}: 恢复流动（周期 {period:g}px，位移 {-2 * period:g}px）")
    print(f"\n共恢复 {done} 张图的虚线流动")
    return 0


if __name__ == "__main__":
    sys.exit(main())
