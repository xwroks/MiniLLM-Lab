from __future__ import annotations

import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v1" / "content"
CONTENT_EN = ROOT / "docs" / "v1" / "content-en"
GLOSSARY = ROOT / "docs" / "v1" / "data" / "glossary.json"
START_ZH = "## 本章术语卡"
START_EN = "## Terminology Cards"


def load_glossary() -> tuple[dict[str, dict], dict[str, list[str]]]:
    data = json.loads(GLOSSARY.read_text(encoding="utf-8"))
    entries = {entry["id"]: entry for entry in data["entries"]}
    chapter_terms = data["chapter_terms"]
    return entries, chapter_terms


def apply_locale(
    folder: Path,
    entries: dict[str, dict],
    chapter_terms: dict[str, list[str]],
    *,
    locale: str,
) -> int:
    start = START_ZH if locale == "zh" else START_EN
    marker = "## 总结" if locale == "zh" else "## Summary"
    count = 0
    for path in sorted(folder.glob("*.md")):
        chapter_id = path.stem
        term_ids = chapter_terms.get(chapter_id)
        assert term_ids and len(term_ids) == 5, f"{chapter_id}: 需要 5 个显式术语映射"
        assert len(set(term_ids)) == 5, f"{chapter_id}: 术语映射重复"
        text = path.read_text(encoding="utf-8")
        text = re.sub(rf"{re.escape(start)}.*?(?=^## )", "", text, flags=re.S | re.M)
        block = [start, ""]
        for term_id in term_ids:
            entry = entries[term_id]
            body = entry[locale]
            if locale == "zh":
                block.append(
                    f"- **{entry['term']}**：{body['definition']} 作用：{body['role']} "
                    f"[词典](../site/glossary.html#term-{entry['id']})"
                )
            else:
                block.append(
                    f"- **{entry['term']}**: {body['definition']} Role: {body['role']} "
                    f"[Glossary](../site/en/glossary.html#term-{entry['id']})"
                )
        block_text = "\n".join(block).rstrip() + "\n\n"
        assert marker in text, chapter_id
        text = text.replace(marker, block_text + marker, 1)
        path.write_text(text, encoding="utf-8", newline="\n")
        count += 1
    return count


def main() -> None:
    entries, chapter_terms = load_glossary()
    zh = apply_locale(CONTENT, entries, chapter_terms, locale="zh")
    en = apply_locale(CONTENT_EN, entries, chapter_terms, locale="en")
    print(f"updated terminology cards: zh={zh} chapters, en={en} chapters")


if __name__ == "__main__":
    main()
