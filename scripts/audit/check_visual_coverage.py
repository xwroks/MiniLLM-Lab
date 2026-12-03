"""Visual coverage audit for V2 chapters.

Counts interactive chart instances and inline SVGs. Default is report-only;
`--check` enforces the LEARNING.md minimum of 3 visuals per chapter.
"""

from __future__ import annotations

import argparse
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v2" / "content"


def body_of(text: str) -> str:
    parts = text.split("---", 2)
    return parts[2] if len(parts) == 3 else text


def count_visuals(text: str) -> tuple[int, int, int, int]:
    body = body_of(text)
    charts = len(re.findall(r'data-chart="', body))
    svgs = body.count("<svg")
    captions = body.count('class="figure-caption"')
    return charts + svgs, charts, svgs, captions


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()

    rows = []
    for path in sorted(CONTENT.glob("*.md")):
        total, charts, svgs, captions = count_visuals(path.read_text(encoding="utf-8"))
        rows.append((path.name, total, charts, svgs, captions))
    rows.sort(key=lambda r: (r[1], r[0]))
    print("chapter\tvisuals\tcharts\tsvg\tcaptions")
    for row in rows:
        print("\t".join(str(x) for x in row))
    zero = [r[0] for r in rows if r[1] == 0]
    under = [r[0] for r in rows if r[1] < 3]
    print(f"\ntotal_chapters={len(rows)} total_visuals={sum(r[1] for r in rows)}")
    print(f"zero_visual={len(zero)}: {', '.join(zero) if zero else 'none'}")
    print(f"under_3={len(under)}: {', '.join(under) if under else 'none'}")
    if args.check and under:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
