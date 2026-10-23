"""控制台输出兼容工具。"""

from __future__ import annotations

import sys
from typing import TextIO


def make_console_safe(stream: TextIO) -> TextIO:
    """让文本流在当前编码无法表示字符时安全替换，而不是终止程序。"""
    reconfigure = getattr(stream, "reconfigure", None)
    if callable(reconfigure):
        reconfigure(errors="replace")
    return stream


def configure_console_output() -> None:
    """配置进程的标准输出和错误流。"""
    make_console_safe(sys.stdout)
    make_console_safe(sys.stderr)
