"""README 里的数量口径必须与仓库现状一致。

README 常常写着"多少个 lab""多少张图""多少条测试"，这些数字一旦漂移
就会误导读者。这里直接按仓库现状重新计算并比对。
"""

from __future__ import annotations

import os
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
README = ROOT / "README.md"
GUIDE = ROOT / "docs" / "guide.md"
V1_README = ROOT / "docs" / "v1" / "README.md"
CONTENT = ROOT / "docs" / "v1" / "content"


def readme_text() -> str:
    return README.read_text(encoding="utf-8")


def lab_count() -> int:
    return len(
        [
            path
            for path in (ROOT / "labs").glob("*.py")
            if path.name not in {"__init__.py", "_common.py"}
        ]
    )


def experiment_counts() -> tuple[int, int]:
    """(对比实验数, 选修 toy 数)。"""
    main = len([path for path in (ROOT / "experiments").glob("*.py") if path.name != "__init__.py"])
    electives = len(list((ROOT / "experiments" / "electives").glob("*.py")))
    return main, electives


def svg_parts() -> tuple[int, int, int]:
    """返回（教程内联、站点资源、共享图集）三部分 SVG 数量。"""
    inline = sum(
        len(re.findall(r"<svg", path.read_text(encoding="utf-8"))) for path in CONTENT.glob("*.md")
    )
    # favicon 是站点图标，不算教学内容里的图表
    assets = len(
        [
            path
            for path in (ROOT / "docs" / "v1" / "assets").glob("*.svg")
            if path.name != "favicon.svg"
        ]
    )
    diagrams = len(list((ROOT / "docs" / "diagrams").glob("*.svg")))
    return inline, assets, diagrams


def svg_count() -> int:
    inline, assets, diagrams = svg_parts()
    return inline + assets + diagrams


def demo_count() -> int:
    return len(list((ROOT / "docs" / "v1" / "demos").glob("*.html")))


def chapter_count() -> int:
    return len(list(CONTENT.glob("*.md")))


def collected_test_count() -> int:
    """用一次只收集不执行的 pytest 拿到真实用例数。

    子进程必须隔离 xdist 环境变量：外层若以 ``-n`` 并行运行，子进程会继承
    ``PYTEST_XDIST_WORKER``，被 pytest-xdist 当成 worker 而收不到用例。
    """
    env = {key: value for key, value in os.environ.items() if not key.startswith("PYTEST_")}
    completed = subprocess.run(
        [sys.executable, "-m", "pytest", "--collect-only", "-q", "-p", "no:xdist"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        timeout=600,
        env=env,
    )
    match = re.search(r"(\d+) tests? collected", completed.stdout)
    assert match, f"无法解析 pytest 收集结果:\n{completed.stdout[-2000:]}"
    return int(match.group(1))


def test_readme_claims_matching_repository_counts():
    text = readme_text()

    labs = lab_count()
    assert f"{labs} 个可运行实验" in text, f"README 的实验数量与 labs/（{labs} 个）不一致"
    assert "30 个 lab 的「改一改」任务" in text or f"{labs} 个 lab 的「改一改」任务" in text

    svgs = svg_count()
    assert f"{svgs} 张 SVG" in text, f"README 的 SVG 数量与实际（{svgs} 张）不一致"

    demos = demo_count()
    assert f"{demos} 个交互演示" in text, f"README 的交互演示数与实际（{demos} 个）不一致"

    chapters = chapter_count()
    assert re.search(rf"{chapters} 章", text), f"README 的章节数与实际（{chapters} 个章节源）不一致"


def test_readme_experiment_counts_match_repository():
    text = readme_text()
    main, electives = experiment_counts()
    assert f"{main} 个对比实验" in text, f"README 的对比实验数应为 {main}"
    assert f"{electives} 个 CPU toy" in text, f"README 的选修 toy 数应为 {electives}"


def test_readme_svg_split_matches_repository():
    """SVG 总数对了还不够，拆分（内联/资源/图集）也要对得上。"""
    inline, assets, diagrams = svg_parts()
    text = readme_text()
    for label, count in (("内联", inline), ("资源", assets), ("图集", diagrams)):
        assert f"{label} {count}" in text, f"README 的 SVG 拆分「{label} {count}」与实际不符"


def test_documented_test_counts_are_not_stale():
    """README / guide.md 写的用例数不能低于真实收集数，也不能虚高太多。"""
    actual = collected_test_count()
    for path in (README, GUIDE):
        text = path.read_text(encoding="utf-8")
        match = re.search(r"(\d+)\+ 用例", text)
        assert match, f"{path.name} 没有写明测试用例数"
        claimed = int(match.group(1))
        assert claimed <= actual, (
            f"{path.name} 写的 {claimed}+ 用例低于实际收集的 {actual} 个，请更新"
        )
        assert actual - claimed <= 50, (
            f"{path.name} 写的 {claimed}+ 用例与实际收集的 {actual} 个差距过大，请更新"
        )


def test_v1_readme_chapter_counts_match_repository():
    """docs/v1/README.md 里的章节口径也要与内容源一致。"""
    text = V1_README.read_text(encoding="utf-8")
    chapters = chapter_count()
    non_basics = chapters - 1  # 除基础卷外的章节
    assert f"{chapters} 个章节源" in text, f"docs/v1/README.md 的章节源数应为 {chapters}"
    assert f"{non_basics} 个非基础卷章节" in text, (
        f"docs/v1/README.md 的非基础章节数应为 {non_basics}"
    )


def test_readmes_link_live_tutorial():
    """项目与教程相关的 README（中英）都要给出在线教程展示主页。"""
    for rel in (
        "README.md",
        "README.en.md",
        "docs/v1/README.md",
        "docs/v1/README.en.md",
        "docs/build/README.md",
        "docs/build/README.en.md",
    ):
        text = (ROOT / rel).read_text(encoding="utf-8")
        assert "https://minillm.playdemo.cn" in text, f"{rel} 缺少在线教程展示主页"


def test_every_chapter_has_exercises():
    """49 个章节源都必须带练习（含基础卷），避免出现"没有自检的内容"。"""
    missing = [
        path.stem
        for path in sorted(CONTENT.glob("*.md"))
        if "exercises-" not in path.read_text(encoding="utf-8")
    ]
    assert missing == [], f"以下章节没有练习块: {missing}"
