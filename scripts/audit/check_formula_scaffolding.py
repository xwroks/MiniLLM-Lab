"""公式脚手架审计：公式多的章节必须有手算/算一遍。

零基础读者遇到公式时，至少要有一个 3–5 个数字的手算例，否则公式只是符号墙。
本脚本不判断公式对错，只检查“公式数量 ≥5 的章节是否至少有一个手算锚点”。
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v2" / "content"
FORMULA_MARKS = ("=", "≈", "Σ", "∂", "√")
HANDCALC_MARKS = ("算一遍", "手算", "例：", "代入")


def audit() -> list[str]:
    problems: list[str] = []
    for path in sorted(CONTENT.glob("*.md")):
        text = path.read_text(encoding="utf-8")
        codes = re.findall(r"<code>(.*?)</code>", text, flags=re.S)
        formulas = sum(1 for code in codes if any(mark in code for mark in FORMULA_MARKS))
        if formulas >= 5 and not any(mark in text for mark in HANDCALC_MARKS):
            problems.append(
                f"{path.name}: {formulas} 个行内公式，但没有「算一遍 / 手算 / 例：」锚点"
            )
    return problems


def main() -> int:
    problems = audit()
    if problems:
        for problem in problems:
            print(f"[FORMULA] {problem}")
        return 1
    print("OK: 公式脚手架检查通过（公式 ≥5 的章节均有手算锚点）")
    return 0


if __name__ == "__main__":
    sys.exit(main())
