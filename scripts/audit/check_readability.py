"""Readability audit for V2 chapters.

Report average sentence length and long-sentence ratio. Default is report-only;
`--check` enforces the LEARNING.md thresholds.
"""

from __future__ import annotations

import argparse
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v2" / "content"

FENCED = re.compile(r"```.*?```", re.S)
SVG = re.compile(r"<svg.*?</svg>", re.S)
INLINE = re.compile(r"`[^`\n]+`")
BLOCK = re.compile(r"</(?:p|li|div|h[1-6]|tr|td|th)>|<br\s*/?>", re.I)
TAG = re.compile(r"<[^>]+>")
SENT_SPLIT = re.compile(r"[。！？!?；;]")
CJK = re.compile(r"[\u4e00-\u9fff]")


def body_of(text: str) -> str:
    parts = text.split("---", 2)
    return parts[2] if len(parts) == 3 else text


def clean(text: str) -> str:
    text = FENCED.sub("\n", text)
    text = SVG.sub("\n", text)
    text = INLINE.sub("", text)
    text = BLOCK.sub("。", text)
    text = TAG.sub("", text)
    kept = []
    for line in text.splitlines():
        line = line.strip()
        if not line or line.startswith(("#", "|", ">", "- ", "* ", "1. ", "2. ", "3. ")):
            continue
        kept.append(line)
    return "\n".join(kept)


def sentences_of(text: str) -> list[str]:
    sentences = []
    for chunk in SENT_SPLIT.split(clean(text)):
        chunk = re.sub(r"\s+", "", chunk)
        if len(CJK.findall(chunk)) >= 4:
            sentences.append(chunk)
    return sentences


def stats(text: str) -> tuple[int, float, int, float]:
    sentences = sentences_of(text)
    lengths = [len(re.sub(r"\s+", "", s)) for s in sentences]
    if not lengths:
        return 0, 0.0, 0, 0.0
    long_count = sum(1 for n in lengths if n > 60)
    return (
        len(lengths),
        round(sum(lengths) / len(lengths), 1),
        long_count,
        round(long_count / len(lengths) * 100, 1),
    )


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--check", action="store_true")
    parser.add_argument("--details", action="store_true", help="列出所有超过 60 字的句子")
    args = parser.parse_args()

    rows = []
    for path in sorted(CONTENT.glob("*.md")):
        count, avg, long_count, long_pct = stats(body_of(path.read_text(encoding="utf-8")))
        rows.append((path.name, count, avg, long_count, long_pct))
    rows.sort(key=lambda r: r[2], reverse=True)
    print("chapter\tsentences\tavg_chars\tlong_>60\tlong_pct")
    for row in rows:
        print("\t".join(str(x) for x in row))
    overall = [r for r in rows if r[1]]
    avg_all = round(sum(r[2] for r in overall) / len(overall), 1)
    long_all = round(sum(r[3] for r in overall) / sum(r[1] for r in overall) * 100, 1)
    print(f"\nALL\tsentences={sum(r[1] for r in rows)}\tavg={avg_all}\tlong_pct={long_all}")
    bad = [r[0] for r in rows if r[1] and (r[2] > 40 or r[4] > 20)]
    print("over_threshold:", ", ".join(bad) if bad else "none")
    if args.details:
        print("\nLONG SENTENCES (>60 chars)")
        for path in sorted(CONTENT.glob("*.md")):
            for sentence in sentences_of(body_of(path.read_text(encoding="utf-8"))):
                if len(sentence) > 60:
                    print(f"{path.name}\t{len(sentence)}\t{sentence}")
    if args.check and bad:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
