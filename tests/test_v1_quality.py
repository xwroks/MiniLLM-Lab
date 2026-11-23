from __future__ import annotations

import importlib.util
import re
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
BUILD_PATH = ROOT / "docs" / "v1" / "build.py"
QUALITY_DOC = ROOT / "docs" / "v1" / "QUALITY.md"

MIN_PROSE_CHARS = 1200
MIN_EXERCISES = 3
PUNCTUATION = "，。、；：？！“”‘’（）《》〈〉—…·「」【】,.;:?!\"'()<>[]"

FENCED_CODE = re.compile(r"```.*?```", re.S)
SVG_BLOCK = re.compile(r"<svg.*?</svg>", re.S)
INLINE_CODE = re.compile(r"`[^`\n]+`")
HTML_TAG = re.compile(r"<[^>]+>")
WHITESPACE = re.compile(r"\s+")
BOILERPLATE = (
    "只记结论，不看输入形状和数据流。",
    "跑通实验但不解释输出。",
    "忽略验证集、失败样本或边界条件。",
    "能用自己的话解释本章核心概念。",
    "能跑通 lab 并解释关键输出。",
    "能指出一个失败场景。",
)


def load_build():
    spec = importlib.util.spec_from_file_location("v1_build_quality", BUILD_PATH)
    module = importlib.util.module_from_spec(spec)
    assert spec.loader is not None
    spec.loader.exec_module(module)
    return module


def net_prose(body: str) -> str:
    """去掉代码、SVG、行内代码和 HTML 后的正文。"""
    text = FENCED_CODE.sub("", body)
    text = SVG_BLOCK.sub("", text)
    text = INLINE_CODE.sub("", text)
    text = HTML_TAG.sub("", text)
    return WHITESPACE.sub("", text)


def section(body: str, heading: str) -> str:
    match = re.search(rf"^#{{2,3}} {heading}\s*$(.*?)(?=^#{{2,3}} |\Z)", body, re.S | re.M)
    return match.group(1) if match else ""


def exercise_block(body: str) -> tuple[list[str], list[str]]:
    match = re.search(r'id="exercises-[^"]+">(.*?)</div>\s*$', body, re.S)
    if not match:
        return [], []
    before, _, after = match.group(1).partition("<details>")
    questions = re.findall(r"<li>(.*?)</li>", before, re.S)
    answers = re.findall(r"<li>(.*?)</li>", after, re.S)
    return questions, answers


def normalize(text: str) -> str:
    return "".join(ch for ch in text if ch not in PUNCTUATION and not ch.isspace())


def chapters():
    build = load_build()
    return {chapter["id"]: chapter for chapter in build.load_sources(build.DEFAULT_CONTENT)}


def test_v1_chapters_meet_content_quality_gate():
    for chapter_id, chapter in chapters().items():
        body = chapter["_body"]
        prose = net_prose(body)

        assert chapter["format"] == "markdown", f"{chapter_id} 不是 Markdown 内容源"
        assert len(chapter.get("objectives") or []) >= 3, f"{chapter_id} 学习目标不足"
        assert len(chapter.get("commands") or []) >= 1, f"{chapter_id} 缺少可运行命令"

        assert len(prose) >= MIN_PROSE_CHARS, (
            f"{chapter_id} 正文过薄：{len(prose)} < {MIN_PROSE_CHARS}（已去掉代码/图表）"
        )

        errors = section(body, "常见错误")
        error_points = [line for line in errors.splitlines() if line.strip().startswith("- ")]
        assert len(error_points) >= 3, f"{chapter_id} 常见错误不足 3 条"
        for phrase in BOILERPLATE:
            assert phrase not in body, f"{chapter_id} 仍含模板化句子：{phrase}"

        checks = section(body, "自检")
        check_points = [line for line in checks.splitlines() if line.strip().startswith("- [ ]")]
        assert len(check_points) >= 3, f"{chapter_id} 自检项不足 3 条"

        summary = section(body, "总结")
        assert len(net_prose(summary)) >= 50, f"{chapter_id} 缺少有效的「总结」"

        questions, answers = exercise_block(body)
        assert len(questions) >= MIN_EXERCISES, f"{chapter_id} 练习不足 {MIN_EXERCISES} 题"
        assert len(answers) == len(questions), (
            f"{chapter_id} 练习 {len(questions)} 题但答案 {len(answers)} 条"
        )
        assert len({normalize(question) for question in questions}) == len(questions), (
            f"{chapter_id} 存在重复练习"
        )


def test_v1_exercises_end_with_runnable_task():
    """每题最后一道练习必须是可运行、可观察的任务，而不是纯概念问答。"""
    for chapter_id, chapter in chapters().items():
        questions, answers = exercise_block(chapter["_body"])
        assert questions, f"{chapter_id} 缺少练习"
        last_question = questions[-1]
        assert INLINE_CODE.search(last_question), (
            f"{chapter_id} 最后一道练习缺少可执行命令或参数（行内代码）"
        )
        assert any(word in last_question for word in ("运行", "跑", "执行")), (
            f"{chapter_id} 最后一道练习缺少运行动作：{last_question[:40]}"
        )
        assert len(normalize(answers[-1])) >= 40, f"{chapter_id} 最后一道练习的答案过短"


def test_v1_chapter_tail_sections_are_uniform():
    """每章末尾小节结构统一：总结 → 常见错误 → 自检，且「总结」是二级标题。

    结构不统一会让生成的目录树层级错乱，也让读者找不到"这一章留了什么"。
    """
    for chapter_id, chapter in chapters().items():
        body = chapter["_body"]
        headings = re.findall(r"(?m)^(#{2,3}) (.+)$", body)
        names = [name.strip() for _, name in headings]

        for level, name in headings:
            if name.strip() == "总结":
                assert level == "##", f"{chapter_id} 的「总结」应为二级标题"

        for required in ("总结", "常见错误", "自检"):
            assert required in names, f"{chapter_id} 缺少「{required}」小节"

        assert names.index("总结") < names.index("常见错误"), (
            f"{chapter_id} 的「总结」应排在「常见错误」之前"
        )
        assert names.index("常见错误") < names.index("自检"), (
            f"{chapter_id} 的「常见错误」应排在「自检」之前"
        )


# 章节类型 → 必须出现的结构小节
ARCHETYPE_SECTIONS = {
    # 概念章：先给问题，再给最小方案
    "concept": ("开场问题", "最小方案"),
    # 实战章：先给问题，再跑起来
    "practice": ("开场问题", "跑起来"),
    # Capstone：问题 → 跑起来 → 验收/评估
    "capstone": ("开场问题", "跑起来", "验收标准"),
    # 入门引导章：只要求能跑通
    "onboarding": (),
    # 基础卷：补课性质，不套主线骨架
    "basics": (),
    # 综述章：不强制教学骨架
    "survey": (),
}
KNOWN_ARCHETYPES = set(ARCHETYPE_SECTIONS)


def test_v1_chapters_declare_valid_archetype():
    for chapter_id, chapter in chapters().items():
        archetype = chapter.get("archetype")
        assert archetype in KNOWN_ARCHETYPES, f"{chapter_id} 的 archetype 非法或缺失: {archetype!r}"


def test_v1_archetype_specific_sections_present():
    """按章节类型校验教学骨架，避免用同一套标准要求所有章节。"""
    for chapter_id, chapter in chapters().items():
        archetype = chapter["archetype"]
        body = chapter["_body"]
        # 骨架小节统一为三级标题（见 QUALITY.md § 末尾小节顺序）
        names = [name.strip() for name in re.findall(r"(?m)^### (.+)$", body)]
        for required in ARCHETYPE_SECTIONS[archetype]:
            assert any(required in name for name in names), (
                f"{chapter_id}（{archetype}）缺少「{required}」小节"
            )


def test_v1_loop_sections_are_paired():
    """含「发现不足」小节的章必须给出对应的「迭代」小节（概念章闭环）。"""
    for chapter_id, chapter in chapters().items():
        headings = re.findall(r"(?m)^### (.+)$", chapter["_body"])
        if any("发现不足" in h for h in headings):
            assert any("迭代" in h for h in headings), (
                f"{chapter_id} 有「发现不足」但缺「迭代」小节，闭环未合上"
            )


def test_v1_exercises_are_not_repeated_across_chapters():
    seen: dict[str, list[str]] = defaultdict(list)
    for chapter_id, chapter in chapters().items():
        questions, _ = exercise_block(chapter["_body"])
        for question in questions:
            seen[normalize(question)].append(chapter_id)

    duplicates = {question: ids for question, ids in seen.items() if len(set(ids)) > 1}
    assert not duplicates, f"跨章重复练习：{duplicates}"


def test_quality_doc_matches_gate():
    text = QUALITY_DOC.read_text(encoding="utf-8")
    assert f"{MIN_PROSE_CHARS:,}" in text, "QUALITY.md 未同步正文门槛"
    assert "总结" in text and "自检" in text, "QUALITY.md 未说明必备章节结构"


def test_quality_doc_reports_current_prose_ranges():
    """QUALITY.md「当前状态」写的净字符区间必须与实测一致，否则会悄悄过期。"""
    main = []
    practice = []
    engineering = []
    basics = []
    for chapter_id, chapter in chapters().items():
        size = len(net_prose(chapter["_body"]))
        order = float(chapter["order"])
        if chapter_id == "basics":
            basics.append(size)
        elif order < 26:
            main.append(size)
        elif order < 34:
            practice.append(size)
        else:
            engineering.append(size)

    text = QUALITY_DOC.read_text(encoding="utf-8")
    expected = [
        f"{min(main):,}–{max(main):,}",
        f"{min(practice):,}–{max(practice):,}",
    ]
    if engineering:
        expected.append(f"{min(engineering):,}–{max(engineering):,}")
    expected += [f"{basics[0]:,}", f"最低 {min(main + practice + engineering):,}"]
    for fragment in expected:
        assert fragment in text, (
            f"QUALITY.md 的当前状态与实际不符，应包含「{fragment}」；"
            f"请更新 docs/v1/QUALITY.md 第 3 节的区间"
        )


ASCII_QUOTED = re.compile(r'"[^"\n]*[\u4e00-\u9fff][^"\n]*"')


def test_prose_uses_chinese_quotes():
    """中文正文统一用「」/“”，不混用半角双引号（代码与 HTML 属性除外）。"""
    offenders = []
    for chapter_id, chapter in chapters().items():
        body = chapter["_body"]
        for match in ASCII_QUOTED.finditer(body):
            before = body[: match.start()]
            if before.rfind("<") > before.rfind(">"):
                continue  # 在 HTML 属性里
            if before.count("`") % 2 == 1:
                continue  # 在行内代码里
            line = body.count("\n", 0, match.start()) + 1
            offenders.append(f"{chapter_id}:{line} {match.group(0)[:40]}")
    assert offenders == [], f"中文正文里混用了半角双引号: {offenders[:5]}"


# 关键章的前置知识下限：防止编辑 frontmatter 时悄悄删掉必要依赖
PREREQ_FLOOR = {
    "ch16": {"ch14", "ch15"},  # 分词器需先有 Transformer 与序列建模基础
    "ch34": {"ch18"},  # 需求与边界承接评测口径
}


def test_v1_prereq_semantics():
    by_id = chapters()
    for chapter_id, required in PREREQ_FLOOR.items():
        actual = set(by_id[chapter_id].get("prereq") or [])
        missing = required - actual
        assert not missing, f"{chapter_id} 的 prereq 缺少必要前置：{sorted(missing)}"


def test_v1_capstone_levels_are_consistent():
    """同为 capstone 的章必须用同一个 level，避免难度语义漂移（ch33/ch43）。"""
    levels = {
        chapter["level"]
        for chapter in chapters().values()
        if chapter.get("archetype") == "capstone"
    }
    assert len(levels) <= 1, f"capstone 章的 level 不一致：{sorted(levels)}"
