"""实验脚本的公共脚手架。

40 个 lab 都遵循同一套输出结构，抽到这里可以让每个 lab 只剩下
"这一步在讲什么"的逻辑本身：

- :func:`banner`  打印章节标题
- :func:`section` 打印小节标题
- :func:`expect` 打印"你应该看到"的验收清单
- :func:`key_points` 打印"关键理解"
- :func:`next_step` 打印"下一步"

设计原则：**只搬走纯输出代码，不动任何实验逻辑**。
每个 lab 仍然是独立可读的脚本，教学价值不打折。

使用方式（``labs`` 不是安装包，所以用同目录导入）::

    from _common import banner, expect
"""

from __future__ import annotations

import sys
from functools import lru_cache
from pathlib import Path

# 让 lab 脚本能直接 `uv run python labs/xx.py` 运行，无需先安装项目
_LABS_DIR = Path(__file__).resolve().parent
_PROJECT_ROOT = _LABS_DIR.parent
for _path in (_LABS_DIR, _PROJECT_ROOT):
    if str(_path) not in sys.path:
        sys.path.insert(0, str(_path))

from core.output import configure_console_output  # noqa: E402

ROOT_DIR = _PROJECT_ROOT

__all__ = [
    "ROOT_DIR",
    "banner",
    "check",
    "configure_console_output",
    "display_values",
    "expect",
    "key_points",
    "next_step",
    "section",
]


def banner(title: str) -> None:
    """打印 lab 标题横幅。"""
    configure_console_output()
    print("=" * 60)
    print(f"  {title}")
    print("=" * 60)
    print()


def section(title: str) -> None:
    """打印小节标题，例如 ``[1] 一个例子``。"""
    print(f"{title}")
    print()


def display_values(values: list[float], digits: int = 2) -> str:
    """只用于打印：把浮点数格式化成固定小数位的文本。

    例如 0.2 在 float32 里实际存为 0.2000000029…，直接打印会带一长串尾巴；
    而 `round` 后交给 list repr 又会丢掉尾零（0.30 变成 0.3）。这里直接
    生成固定位数的可打印字符串，计算仍使用原始张量。
    """
    rendered = []
    for value in values:
        text = f"{float(value):.{digits}f}"
        if text.startswith("-") and float(text) == 0.0:
            text = text[1:]
        rendered.append(text)
    return "[" + ", ".join(rendered) + "]"


def expect(items: list[str]) -> None:
    """打印"你应该看到"的验收清单。"""
    print("  ✅ 你应该看到：")
    print()
    for index, item in enumerate(items, 1):
        print(f"  {index}. {item}")
    print()


def key_points(items: list[str]) -> None:
    """打印"关键理解"要点。"""
    print("  💡 关键理解：")
    for item in items:
        print(f"     - {item}")
    print()


@lru_cache(maxsize=1)
def _route_data() -> dict:
    """读取章节-lab 路由；文件缺失时退回通用提示，不影响实验运行。"""
    route = _PROJECT_ROOT / "docs" / "v2" / "lab_route.yaml"
    try:
        import yaml

        return yaml.safe_load(route.read_text(encoding="utf-8")) or {}
    except (ImportError, OSError, ValueError):
        return {}


def _chapter_label(chapter: dict) -> str:
    return f"第{int(chapter['number'])}章「{chapter['title']}」"


def _labs_in_chapter(data: dict, chapter_id: str) -> list[dict]:
    labs = [
        lab
        for lab in data.get("labs", [])
        if chapter_id in (lab.get("chapters") or [])
    ]
    return sorted(labs, key=lambda lab: (lab.get("guide_order") or 999, lab.get("file", "")))


def _context_hint(data: dict, lab: dict, chapter: dict) -> str:
    """当前章节上下文下的下一步；同一 lab 被多章共用时会调用多次。"""
    same_chapter = [
        item
        for item in _labs_in_chapter(data, chapter["id"])
        if item.get("file") != lab.get("file")
        and (item.get("guide_order") or 999) > (lab.get("guide_order") or 999)
    ]
    if same_chapter:
        nxt = same_chapter[0]
        return (
            f"{_chapter_label(chapter)}后，同章继续跑 "
            f"{nxt['file']}（{nxt['title']}）"
        )

    chapters = data.get("chapters", [])
    index = next(
        (i for i, item in enumerate(chapters) if item.get("id") == chapter.get("id")),
        None,
    )
    if index is None or index + 1 >= len(chapters):
        return f"{_chapter_label(chapter)}已完成；完整顺序见 docs/guide.md"

    next_chapter = chapters[index + 1]
    if next_chapter.get("id") == "basics":
        return f"{_chapter_label(chapter)}已完成；基础卷可按需回看"
    next_labs = _labs_in_chapter(data, next_chapter["id"])
    if next_labs:
        nxt = next_labs[0]
        return (
            f"{_chapter_label(chapter)}后进入 {_chapter_label(next_chapter)}，"
            f"可跑 {nxt['file']}（{nxt['title']}）"
        )
    return f"{_chapter_label(chapter)}后进入 {_chapter_label(next_chapter)}（本章无独立 lab）"


def _route_hint() -> str:
    data = _route_data()
    script = Path(sys.argv[0]).name
    lab = next(
        (
            item
            for item in data.get("labs", [])
            if Path(item.get("file", "")).name == script
        ),
        None,
    )
    if lab is None:
        return "回到教程继续下一章；完整实验顺序见 docs/guide.md"

    chapter_ids = [cid for cid in (lab.get("chapters") or []) if cid != "basics"]
    if not chapter_ids:
        chapter_ids = list(lab.get("chapters") or [])
    chapters = {item.get("id"): item for item in data.get("chapters", [])}
    contexts = [
        _context_hint(data, lab, chapters[cid])
        for cid in chapter_ids
        if cid in chapters
    ]
    if not contexts:
        return "回到教程继续下一章；完整实验顺序见 docs/guide.md"
    if len(contexts) == 1:
        return contexts[0]
    return "本实验同时用于 " + "；".join(contexts)


def next_step(hint: str | None = None) -> None:
    """打印"下一步"指引。

    默认按 `docs/v2/lab_route.yaml` 的章节顺序生成；`hint` 仅保留给
    确实无法从路由推导的终章提示，避免再把 lab 编号写死成错误的下一步。
    """
    message = hint.strip() if hint else _route_hint()
    print(f"  👉 下一步：{message}")
    print()


def check(condition: bool, message: str) -> None:
    """验证一条数值/结构断言，失败时以非零码退出。

    目的：让"你应该看到"从人工目测变成机器可验证——
    读者跑完看到 ✅，CI 跑出 ❌ 就知道实验结论已经不成立了。
    """
    if condition:
        print(f"  ✅ 校验通过：{message}")
        return
    print(f"  ❌ 校验失败：{message}")
    raise SystemExit(1)
