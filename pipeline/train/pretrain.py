"""预训练脚本入口；实现位于统一训练核心。"""

from __future__ import annotations

from ._entry import run_entry


def main(argv=None):
    """脚本入口：解析参数并调用统一训练核心（预训练）。"""
    return run_entry("pretrain", "预训练", argv)


if __name__ == "__main__":
    main()
