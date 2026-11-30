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


def next_step(hint: str) -> None:
    """打印"下一步"指引。"""
    print(f"  👉 下一步：{hint}")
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
