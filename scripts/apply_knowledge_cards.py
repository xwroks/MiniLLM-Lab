from __future__ import annotations

import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v2" / "content"
SOURCE = ROOT / "docs" / "v2" / "plans" / "2026-12-03-v2-knowledge-card-source.json"
CARDS = ROOT / "docs" / "v2" / "plans" / "2026-12-03-v2-knowledge-cards.json"
START = "## 本章知识卡"


def render_card(index: int, card: dict[str, str], source: dict[str, object]) -> str:
    figs = source.get("figs") or []
    errors = source.get("errors") or []
    checks = source.get("checks") or []
    fig = card.get("fig", figs[(index - 1) % len(figs)] if figs else "")
    if fig:
        figure = f"图 {fig}。先找输入、输出和结论，再读图注。"
    else:
        figure = "看本章对应小节的第一张图；若没有图，就看正文的手算表。"
    error = errors[(index - 1) % len(errors)] if errors else "把结论背下来，却说不清输入和输出。"
    check = checks[(index - 1) % len(checks)] if checks else "合上教程，用一句话复述这张卡。"
    title = card["title"].rstrip("？?")
    return "\n".join(
        [
            f"### 卡 {index}：{title}",
            "",
            f"- **问题**：{title}？",
            f"- **30 秒直觉**：{card['intuition']}",
            f"- **看图**：{figure}",
            f"- **手算/演示**：{card['demo']}",
            f"- **一句话定义**：{card['definition']}",
            f"- **常见误会**：{error.rstrip('。')}。",
            f"- **检查题**：{check.rstrip('；。')}。",
            "",
        ]
    )


def main() -> None:
    sources = {item["id"]: item for item in json.loads(SOURCE.read_text(encoding="utf-8"))}
    cards = json.loads(CARDS.read_text(encoding="utf-8"))
    assert set(cards) == set(sources), set(cards) ^ set(sources)
    for chapter_id, items in cards.items():
        assert 3 <= len(items) <= 6, chapter_id
        path = CONTENT / f"{chapter_id}.md"
        text = path.read_text(encoding="utf-8")
        text = re.sub(rf"{re.escape(START)}.*?(?=^## )", "", text, flags=re.S | re.M)
        block = [START, ""]
        for index, card in enumerate(items, 1):
            block.append(render_card(index, card, sources[chapter_id]))
        block_text = "\n".join(block).rstrip() + "\n\n"
        marker = "## 总结"
        assert marker in text, chapter_id
        text = text.replace(marker, block_text + marker, 1)
        path.write_text(text, encoding="utf-8", newline="\n")
        print(f"{chapter_id}: {len(items)} cards")


if __name__ == "__main__":
    main()
