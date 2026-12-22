"""从单一双语术语源生成 GLOSSARY.md 与 GLOSSARY.en.md。"""

from __future__ import annotations

import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
V1 = ROOT / "docs" / "v1"
DATA = V1 / "data" / "glossary.json"
CJK = re.compile(r"[\u3400-\u4dbf\u4e00-\u9fff]")


def load_chapters(locale: str) -> dict[str, dict]:
    folder = V1 / ("content-en" if locale == "en" else "content")
    chapters: dict[str, dict] = {}
    for path in sorted(folder.glob("*.md")):
        text = path.read_text(encoding="utf-8")
        head = text.split("---", 2)[1] if text.startswith("---") else ""
        cid = re.search(r"^id:\s*(\S+)\s*$", head, flags=re.M)
        number = re.search(r"^number:\s*['\"]?([^'\"]+)['\"]?\s*$", head, flags=re.M)
        if cid and number:
            chapters[cid.group(1)] = {"number": number.group(1).strip()}
    return chapters


def cell(value: str) -> str:
    return str(value).replace("|", "\\|").replace("\n", " ").strip()


def render(locale: str, data: dict) -> str:
    entries = data["entries"]
    chapters = load_chapters(locale)
    categories: list[str] = []
    for entry in entries:
        if entry["category"] not in categories:
            categories.append(entry["category"])
    if locale == "en":
        lines = [
            "# V1 Glossary",
            "",
            "> 🌐 Language / 语言: [简体中文](GLOSSARY.md) · **English**",
            "",
            f"> Generated from `docs/v1/data/glossary.json`; same source as the site glossary "
            f"(`site/en/glossary.html`). {len(entries)} terms in {len(categories)} groups.",
            "",
        ]
    else:
        lines = [
            "# V1 术语词典",
            "",
            "> 🌐 语言 / Language: **简体中文** · [English](GLOSSARY.en.md)",
            "",
            f"> 本文件由 `docs/v1/data/glossary.json` 生成，与站点词典页"
            f"（`site/glossary.html`）同源。共 {len(entries)} 个术语、{len(categories)} 个分组。",
            "",
        ]
    for category in categories:
        labels = data.get("category_labels", {}).get(category, {})
        cat_label = labels.get(locale, category)
        lines.append(f"## {cat_label}")
        lines.append("")
        if locale == "en":
            lines.append("| Term | Level | Definition | Role | Common pitfall | Chapters |")
        else:
            lines.append("| 术语 | 级别 | 定义 | 作用 | 常见误解 | 章节 |")
        lines.append("|---|---|---|---|---|---|")
        for entry in entries:
            if entry["category"] != category:
                continue
            aliases = [
                alias
                for alias in entry.get("aliases", [])
                if locale != "en" or not CJK.search(alias)
            ]
            term = f"**{cell(entry['term'])}**"
            if aliases:
                term += f" ({cell(' / '.join(aliases))})"
            level = data.get("level_labels", {}).get(entry["level"], {}).get(locale, entry["level"])
            body = entry[locale]
            chapter_links = []
            for cid in entry.get("chapters", []):
                chapter = chapters.get(cid)
                if not chapter:
                    continue
                page = "basics.html" if cid == "basics" else f"{cid}.html"
                anchor = "basic0" if cid == "basics" else cid
                prefix = "site/en/" if locale == "en" else "site/"
                chapter_links.append(f"[{chapter['number']}]({prefix}{page}#{anchor})")
            chapter_text = ", ".join(chapter_links) if chapter_links else "-"
            lines.append(
                "| "
                + " | ".join(
                    [
                        term,
                        level,
                        cell(body.get("definition", "")),
                        cell(body.get("role", "")),
                        cell(body.get("pitfall", "") or "-"),
                        chapter_text,
                    ]
                )
                + " |"
            )
        lines.append("")
    return "\n".join(lines)


def main() -> None:
    data = json.loads(DATA.read_text(encoding="utf-8"))
    (V1 / "GLOSSARY.md").write_text(render("zh", data), encoding="utf-8", newline="\n")
    (V1 / "GLOSSARY.en.md").write_text(render("en", data), encoding="utf-8", newline="\n")
    print("generated GLOSSARY.md and GLOSSARY.en.md")


if __name__ == "__main__":
    main()
