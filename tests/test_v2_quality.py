from __future__ import annotations

import importlib.util
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
BUILD_PATH = ROOT / "docs" / "v2" / "build.py"


def load_build():
    spec = importlib.util.spec_from_file_location("v2_build_quality", BUILD_PATH)
    module = importlib.util.module_from_spec(spec)
    assert spec.loader is not None
    spec.loader.exec_module(module)
    return module


def question_count(body: str) -> int:
    match = re.search(r'id="exercises-[^"]+">(.*?)<details>', body, re.S)
    if not match:
        return 0
    return len(re.findall(r"<li>", match.group(1)))


def test_v2_pilot_and_new_chapters_meet_content_quality_gate():
    build = load_build()
    chapters = {chapter["id"]: chapter for chapter in build.load_sources(build.DEFAULT_CONTENT)}
    required = [
        "ch2", "ch14", "ch18",
        "ch26", "ch27", "ch28", "ch29", "ch30", "ch31", "ch32", "ch33",
    ]
    for chapter_id in required:
        chapter = chapters[chapter_id]
        body = chapter["_body"]
        assert chapter["format"] == "markdown", f"{chapter_id} 不是 Markdown 内容源"
        assert len(chapter.get("objectives") or []) >= 3, f"{chapter_id} 学习目标不足"
        assert len(chapter.get("commands") or []) >= 1, f"{chapter_id} 缺少可运行命令"
        assert question_count(body) >= 3, f"{chapter_id} 练习不足 3 题"
        plain = re.sub(r"<[^>]+>", "", body)
        assert len(plain) >= 700, f"{chapter_id} 正文过薄"
