"""DPO 脚本入口；实现位于统一训练核心。"""

from __future__ import annotations

from ._entry import run_entry


def main(argv=None):
    return run_entry("dpo", "DPO", argv)


if __name__ == "__main__":
    main()
