"""Lab 29: 长上下文——位置、窗口与注意力覆盖

实验目标：
- 观察绝对位置编码在长序列上的外推困难
- 用滑动窗口限制每个位置能看到的历史
- 对比全注意力与滑窗注意力的计算量

用法：
    uv run python labs/29_long_context.py
"""

import math
import sys
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.output import configure_console_output


def attention_pairs(seq_len: int, window: int | None = None) -> int:
    if window is None:
        return seq_len * (seq_len + 1) // 2
    return sum(min(window, position) for position in range(1, seq_len + 1))


def rope_relative_score(distance: int, dim: int = 16) -> float:
    """用不同频率的 cos 表示相对位置，距离越远，重叠越低。"""
    return sum(math.cos(distance / (10000 ** (2 * index / dim))) for index in range(dim)) / dim


def main():
    configure_console_output()
    print("=" * 62)
    print("  Lab 29: 长上下文与位置编码")
    print("=" * 62)
    print()

    for seq_len in (128, 1024, 4096):
        full = attention_pairs(seq_len)
        window = attention_pairs(seq_len, window=64)
        print(f"  seq={seq_len:5d}  full_pairs={full:10,d}  window64={window:10,d}  "
              f"ratio={window / full:.1%}")
    print()
    print("  相对位置分数（越接近 1 越相似）:")
    for distance in (1, 8, 32, 128):
        print(f"    distance={distance:3d}  score={rope_relative_score(distance):.3f}")
    print()
    print("结论：长上下文不是简单把窗口调大；")
    print("      位置外推、注意力计算量和有效信息密度都要一起设计。")


if __name__ == "__main__":
    main()
