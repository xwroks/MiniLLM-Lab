"""侧栏 11 组的结构守卫：合并后不再漂移回 15 组。"""

from __future__ import annotations

from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v2" / "content"

EXPECTED = [
    ("入门", ["ch0", "ch1"]),
    ("数学基础", ["ch2", "ch3", "ch4", "ch5"]),
    ("神经网络", ["ch6", "ch7", "ch8", "ch9", "ch10"]),
    ("语言模型演进", ["ch10b", "ch11", "ch12", "ch12b", "ch13"]),
    ("Transformer 与分词", ["ch14", "ch15", "ch16", "ch17"]),
    ("训练与推理", ["ch17b", "ch18", "ch18b", "ch19", "ch20", "ch21", "ch22", "ch23"]),
    ("全景与前沿", ["ch24", "ch25"]),
    ("评估与扩展", ["ch26", "ch27", "ch28", "ch29", "ch30"]),
    ("工程与项目", ["ch31", "ch32", "ch33"]),
    ("MiniLLM-Lab设计与实现", [f"ch{n}" for n in range(34, 44)]),
    ("基础补强", ["basics"]),
]


def _chapters() -> list[tuple[float, str, str]]:
    chapters = []
    for path in sorted(CONTENT.glob("*.md")):
        text = path.read_text(encoding="utf-8")
        front = text.split("---", 2)[1]
        meta = yaml.safe_load(front)
        chapters.append((float(meta["order"]), meta["id"], meta["section"]))
    return sorted(chapters)


def test_sidebar_has_eleven_sections_in_order():
    groups: list[list[str]] = []
    names: list[str] = []
    for _order, chapter_id, section in _chapters():
        if not names or names[-1] != section:
            names.append(section)
            groups.append([])
        groups[-1].append(chapter_id)

    assert names == [name for name, _chapters in EXPECTED]
    assert groups == [list(chapters) for _name, chapters in EXPECTED]
    assert sum(len(group) for group in groups) == 49


def test_old_section_names_are_gone():
    sections = {section for _order, _id, section in _chapters()}
    for legacy in (
        "训练全流程",
        "工程前沿",
        "全景串讲",
        "前沿展望",
        "评估与实战",
        "应用扩展",
        "高级工程",
        "毕业项目",
        "NLP 历史",
        "Transformer 核心",
        "训练与工程",
        "评估与应用",
        "工程与毕业",
        "补给",
    ):
        assert legacy not in sections, f"旧分组仍存在: {legacy}"
