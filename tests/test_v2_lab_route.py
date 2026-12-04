"""章节-lab 路由的单一事实源必须与仓库一致。

`docs/v2/lab_route.yaml` 和 `docs/v2/CHAPTER_LAB_MAP.md` 由
`scripts/generate_lab_route.py` 生成；本测试防止源文件编号、显示章号、
lab 教学顺序再次各自漂移。
"""

from __future__ import annotations

from scripts import generate_lab_route as route


def test_route_files_are_current():
    chapters = route.chapters()
    labs = route.labs(chapters)
    assert route.ROUTE_YAML.read_text(encoding="utf-8") == route.render_yaml(chapters, labs)
    assert route.ROUTE_MD.read_text(encoding="utf-8") == route.render_markdown(chapters, labs)


def test_every_lab_has_a_unique_guide_order_and_a_chapter():
    chapters = route.chapters()
    labs = route.labs(chapters)
    assert len(labs) == 40
    orders = [lab.guide_order for lab in labs]
    assert None not in orders
    assert sorted(orders) == list(range(1, 41))
    assert all(lab.chapters for lab in labs)


def test_display_chapter_numbers_are_continuous():
    numbers = [int(chapter.number) for chapter in route.chapters()]
    assert numbers == list(range(1, 50))


def test_route_explains_known_historical_numbers():
    chapters = {chapter.id: chapter for chapter in route.chapters()}
    labs = {lab.id: lab for lab in route.labs(route.chapters())}
    # 源文件 id 与显示章号的历史偏移必须被显式记录。
    assert chapters["ch10"].number == "11"
    assert chapters["ch10b"].number == "12"
    assert chapters["ch11"].number == "13"
    assert labs["10"].first_chapter == "ch11"
    assert labs["17"].first_chapter == "ch12b"
