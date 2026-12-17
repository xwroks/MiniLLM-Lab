"""学习卡审计：每章 3–6 张知识卡、每卡 7 行、章末 5 张术语卡。

零基础读者需要可复述的最小单元；卡片缺行或术语不够，说明这一章还没拆到可学。
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v1" / "content"
CARD_LABELS = ("问题", "30 秒直觉", "看图", "手算/演示", "一句话定义", "常见误会", "检查题")


def audit() -> list[str]:
    problems: list[str] = []
    for path in sorted(CONTENT.glob("*.md")):
        text = path.read_text(encoding="utf-8")
        cards = re.findall(r"^### 卡 .*?(?=^### 卡 |^## |\Z)", text, flags=re.S | re.M)
        if not 3 <= len(cards) <= 6:
            problems.append(f"{path.name}: 知识卡 {len(cards)} 张，要求 3–6 张")
            continue
        titles: set[str] = set()
        for index, block in enumerate(cards, 1):
            title = block.splitlines()[0].strip()
            if title in titles:
                problems.append(f"{path.name}: 知识卡标题重复「{title}」")
            titles.add(title)
            labels = re.findall(r"^- \*\*(.+?)\*\*：", block, flags=re.M)
            if tuple(labels) != CARD_LABELS:
                problems.append(f"{path.name}: 卡 {index} 的 7 行不完整，实际 {labels}")
        terms = re.search(r"^## 本章术语卡\n(.*?)(?=^## |\Z)", text, flags=re.S | re.M)
        if not terms:
            problems.append(f"{path.name}: 缺「## 本章术语卡」")
            continue
        term_lines = re.findall(r"^- \*\*(.+?)\*\*", terms.group(1), flags=re.M)
        if len(term_lines) != 5:
            problems.append(f"{path.name}: 术语卡 {len(term_lines)} 张，要求 5 张")
        if len(set(term_lines)) != len(term_lines):
            problems.append(f"{path.name}: 术语卡有重复")
    return problems


def main() -> int:
    problems = audit()
    if problems:
        for problem in problems:
            print(f"[CARD] {problem}")
        return 1
    print("OK: 学习卡检查通过（49 章 3–6 张知识卡、每卡 7 行、每章 5 张术语卡）")
    return 0


if __name__ == "__main__":
    sys.exit(main())
