"""图注编号必须从 1 开始且连续，避免出现只有「图 X-2」的可见空档。"""

from __future__ import annotations

import re
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v2" / "content"
CAPTION = re.compile(
    r"<(?:figcaption|p class=\"figure-caption\")[^>]*>(.*?)</(?:figcaption|p)>", re.S
)
LABEL = re.compile(r"图\s*(\d+)-(\d+)")


def _chapters():
    for path in sorted(CONTENT.glob("*.md")):
        text = path.read_text(encoding="utf-8")
        if not text.startswith("---"):
            continue
        _, front, body = text.split("---", 2)
        meta = yaml.safe_load(front) or {}
        yield path, str(int(meta.get("number"))), body


def test_figure_numbers_start_at_one_and_have_no_gaps():
    failures = []
    for path, number, body in _chapters():
        seen = set()
        for match in CAPTION.finditer(body):
            for chapter_no, figure_no in LABEL.findall(match.group(1)):
                if chapter_no == number:
                    seen.add(int(figure_no))
        if not seen:
            continue
        expected = set(range(1, max(seen) + 1))
        if seen != expected:
            failures.append(
                f"{path.name}: 图 {number}-{sorted(seen)}，缺 {sorted(expected - seen)}"
            )
    assert failures == [], "\n".join(failures)
