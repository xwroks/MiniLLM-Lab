"""术语一致性审计：术语卡只能使用术语表或补充表中的规范词。

同一概念换名字，读者就会以为是两个东西。本脚本检查：
1. 术语表没有重复词条；
2. 每章 5 张术语卡的词都能在术语表/补充表中找到；
3. 术语卡没有重复。
"""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v1" / "content"
GLOSSARY = ROOT / "docs" / "v1" / "GLOSSARY.md"
EXTRAS = ROOT / "docs" / "v1" / "plans" / "2026-12-03-v1-term-extras.json"


def glossary_terms() -> list[str]:
    terms = []
    for line in GLOSSARY.read_text(encoding="utf-8").splitlines():
        match = re.match(r"\| ([^|]+) \| ([^|]+) \| ([^|]+) \| ([^|]+) \|", line)
        if not match:
            continue
        term = match.group(1).strip()
        if term not in {"术语", "---"}:
            terms.append(term)
    return terms


def main() -> int:
    canonical = glossary_terms()
    problems: list[str] = []
    if len(canonical) != len(set(canonical)):
        problems.append("GLOSSARY.md 有重复术语")
    extras = json.loads(EXTRAS.read_text(encoding="utf-8"))
    allowed = set(canonical)
    for items in extras.values():
        for term, _definition, _why in items:
            allowed.add(term)
    total = 0
    for path in sorted(CONTENT.glob("*.md")):
        text = path.read_text(encoding="utf-8")
        section = re.search(r"^## 本章术语卡\n(.*?)(?=^## |\Z)", text, flags=re.S | re.M)
        if not section:
            problems.append(f"{path.name}: 缺术语卡小节")
            continue
        terms = [
            term.replace("（复习）", "").replace("（延伸）", "").strip()
            for term in re.findall(r"^- \*\*(.+?)\*\*", section.group(1), flags=re.M)
        ]
        total += len(terms)
        if len(terms) != len(set(terms)):
            problems.append(f"{path.name}: 术语卡重复")
        for term in terms:
            if term not in allowed:
                problems.append(f"{path.name}: 术语卡用了未登记词「{term}」")
    if problems:
        for problem in problems:
            print(f"[TERM] {problem}")
        return 1
    print(f"OK: 术语一致性检查通过（{len(canonical)} 个规范词，{total} 张术语卡）")
    return 0


if __name__ == "__main__":
    sys.exit(main())
