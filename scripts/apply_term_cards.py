from __future__ import annotations

import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v1" / "content"
GLOSSARY = ROOT / "docs" / "v1" / "GLOSSARY.md"
EXTRAS = ROOT / "docs" / "v1" / "plans" / "2026-12-03-v1-term-extras.json"
START = "## 本章术语卡"


def glossary_rows() -> list[dict[str, object]]:
    rows = []
    for line in GLOSSARY.read_text(encoding="utf-8").splitlines():
        match = re.match(r"\| ([^|]+) \| ([^|]+) \| ([^|]+) \| ([^|]+) \|", line)
        if not match:
            continue
        term = match.group(1).strip()
        if term in {"术语", "---"}:
            continue
        numbers = [int(value) for value in re.findall(r"\d+", match.group(4))]
        rows.append(
            {
                "term": term,
                "def": match.group(2).strip(),
                "why": match.group(3).strip(),
                "numbers": numbers,
            }
        )
    return rows


def display_number(path: Path) -> int:
    text = path.read_text(encoding="utf-8")
    match = re.search(r"^number:\s*'?(\d+)'?$", text, re.M)
    assert match, path
    return int(match.group(1))


def pick_terms(
    current: int,
    extras: list[list[str]],
    rows: list[dict[str, object]],
) -> list[tuple[str, str, str, str]]:
    selected: list[tuple[str, str, str, str]] = []
    seen: set[str] = set()

    def add(term: str, definition: str, why: str, label: str) -> None:
        if term in seen or len(selected) >= 5:
            return
        seen.add(term)
        selected.append((term, definition, why, label))

    for term, definition, why in extras:
        add(term, definition, why, "")

    ordered = sorted(rows, key=lambda row: min(row["numbers"]) if row["numbers"] else 999)
    for row in ordered:
        if current in row["numbers"]:
            add(row["term"], row["def"], row["why"], "")
    for row in ordered:
        if row["numbers"] and min(row["numbers"]) > current:
            add(row["term"], row["def"], row["why"], "（延伸）")
    for row in reversed(ordered):
        if row["numbers"] and max(row["numbers"]) < current:
            add(row["term"], row["def"], row["why"], "（复习）")
    assert len(selected) == 5, (current, selected)
    return selected


def main() -> None:
    rows = glossary_rows()
    extras = json.loads(EXTRAS.read_text(encoding="utf-8"))
    for path in sorted(CONTENT.glob("*.md")):
        chapter_id = path.stem
        current = display_number(path)
        selected = pick_terms(current, extras.get(chapter_id, []), rows)
        text = path.read_text(encoding="utf-8")
        text = re.sub(rf"{re.escape(START)}.*?(?=^## )", "", text, flags=re.S | re.M)
        block = [START, ""]
        for term, definition, why, label in selected:
            block.append(f"- **{term}**{label}：{definition}；解决：{why}。")
        block_text = "\n".join(block).rstrip() + "\n\n"
        marker = "## 总结"
        assert marker in text, chapter_id
        text = text.replace(marker, block_text + marker, 1)
        path.write_text(text, encoding="utf-8", newline="\n")
        print(f"{chapter_id}: {len(selected)} terms")


if __name__ == "__main__":
    main()
