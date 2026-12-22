"""V1 目标-练习矩阵：每条章节目标都要映射到人工审定的练习。"""

from __future__ import annotations

import importlib.util
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
BUILD_PATH = ROOT / "docs" / "v1" / "build.py"


def load_build():
    spec = importlib.util.spec_from_file_location("v1_build_matrix", BUILD_PATH)
    module = importlib.util.module_from_spec(spec)
    assert spec.loader is not None
    spec.loader.exec_module(module)
    return module


def test_v1_matrix_uses_explicit_objective_exercises():
    build = load_build()
    chapters = build.load_sources(build.DEFAULT_CONTENT)
    build.validate_objective_exercises(chapters)

    for chapter in chapters:
        objectives = chapter.get("objectives") or []
        questions = build.exercise_questions(chapter)
        mapping = build.objective_exercises(chapter)
        assert len(mapping) == len(objectives), f"{chapter['id']} 映射长度与目标数不一致"
        for refs in mapping:
            assert refs, f"{chapter['id']} 有目标没有映射练习"
            for number in refs:
                assert 1 <= number <= len(questions), f"{chapter['id']} 映射了不存在的练习 {number}"


def test_v1_matrix_maps_objectives_and_exercises():
    build = load_build()
    chapters = build.load_sources(build.DEFAULT_CONTENT)
    html = build.matrix_page(chapters)

    assert "目标-练习矩阵" in html
    assert f"{len(chapters)} 章" in html
    assert '<table class="matrix-table">' in html
    objective_total = sum(len(chapter.get("objectives") or []) for chapter in chapters)
    assert html.count("<tr>") == objective_total + 1
    assert "按章节顺序把第 i 条目标与第 i 道练习配对" not in html

    for chapter in chapters:
        anchor = f"exercises-{chapter['id']}"
        assert f"{build.page_name(chapter)}#{anchor}" in html, (
            f"{chapter['id']} 的练习链接没有进入矩阵"
        )
        for objective in chapter.get("objectives") or []:
            assert str(objective) in html, f"{chapter['id']} 的目标未进入矩阵: {objective}"
        assert build.exercise_questions(chapter), f"{chapter['id']} 没有可链接的练习"
        mapping = build.objective_exercises(chapter)
        for refs in mapping:
            for number in refs:
                assert f"练习 {number}</a>" in html, f"{chapter['id']} 的练习 {number} 没有进入矩阵"


def test_matrix_chapter_column_uses_adaptive_width():
    css = (ROOT / "docs" / "v1" / "tutorial.css").read_text(encoding="utf-8")
    assert ".matrix-table th:first-child" in css
    assert ".matrix-table td:first-child" in css
    assert "white-space: nowrap" in css


# (chapter, objective index, exercise number, keyword) —— 0-based objective index。
# 关键词必须真实出现在映射到的练习题干或答案里，证明的是语义对应，而不是数组形状。
SEMANTIC_CASES = (
    ("ch3", 0, 3, "形状"),
    ("ch3", 2, 3, "等价"),
    ("ch7", 2, 3, "SwiGLU"),
    ("ch8", 2, 3, "标签平滑"),
    ("ch10", 2, 2, "Overfitting"),
    ("ch1", 2, 3, "small"),
    ("ch11", 0, 3, "bigram"),
    ("ch24", 2, 3, "激活参数"),
    ("ch26", 2, 3, "benchmark"),
    ("ch32", 1, 3, "KV"),
    ("ch35", 0, 3, "三层"),
    ("ch38", 0, 3, "七个步骤"),
    ("ch38", 2, 3, "warmup"),
    ("ch39", 1, 3, "指纹"),
    ("ch40", 2, 3, "偏好准确率"),
    ("ch42", 1, 3, "MAX_ACTIVE"),
    ("ch42", 2, 2, "pid"),
    ("ch43", 1, 3, "Exit Code"),
    ("ch43", 2, 2, "标签"),
)


def _exercise_answers(build, chapter: dict) -> list[str]:
    import re

    match = re.search(r"<details>.*?<ol>(.*?)</ol>", chapter["_body"], re.S)
    if not match:
        return []
    return [
        build.plain_text(item).strip()
        for item in re.findall("<li>(.*?)</li>", match.group(1), re.S)
    ]


def test_v1_objective_exercises_are_semantically_matched():
    """目标-练习映射必须语义匹配，而不只是编号存在。"""
    build = load_build()
    chapters = {chapter["id"]: chapter for chapter in build.load_sources(build.DEFAULT_CONTENT)}
    for chapter_id, objective_index, exercise_number, keyword in SEMANTIC_CASES:
        chapter = chapters[chapter_id]
        mapping = build.objective_exercises(chapter)
        assert exercise_number in mapping[objective_index], (
            f"{chapter_id} 第 {objective_index + 1} 条目标没有映射到练习 {exercise_number}"
        )
        questions = build.exercise_questions(chapter)
        answers = _exercise_answers(build, chapter)
        text = questions[exercise_number - 1]
        if exercise_number - 1 < len(answers):
            text += " " + answers[exercise_number - 1]
        assert keyword in text, (
            f"{chapter_id} 第 {objective_index + 1} 条目标映射的练习 {exercise_number} "
            f"没有出现关键词「{keyword}」，语义可能再次错配"
        )
