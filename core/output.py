"""控制台输出兼容工具。"""

from __future__ import annotations

import sys
from typing import TextIO


def _is_terminal(stream: TextIO) -> bool:
    try:
        return bool(stream.isatty())
    except (AttributeError, ValueError, OSError):
        return False


def make_console_safe(stream: TextIO) -> TextIO:
    """让文本流在当前编码无法表示字符时安全替换，而不是终止程序。

    管道/重定向（非 tty）时统一改用 UTF-8 编码：Windows 上默认继承
    ANSI 代码页（GBK），中文写到管道后按 UTF-8 读取的一端必然乱码。
    终端直连时保持系统编码不动——GBK 终端按 UTF-8 解读反而会乱。
    """
    reconfigure = getattr(stream, "reconfigure", None)
    if callable(reconfigure):
        if _is_terminal(stream):
            reconfigure(errors="replace")
        else:
            reconfigure(encoding="utf-8", errors="replace")
    return stream


def configure_console_output() -> None:
    """配置进程的标准输出和错误流。"""
    make_console_safe(sys.stdout)
    make_console_safe(sys.stderr)
