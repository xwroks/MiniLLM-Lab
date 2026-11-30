"""Lab 29: 长上下文——位置、窗口与注意力预算

实验目标：
- 对比全注意力与滑窗注意力的计算量，并观察窗口覆盖率
- 估算不同上下文长度下的 KV Cache 显存
- 用相对位置分数观察 RoPE 的远距离衰减
- 复现“中间信息更容易被忽略”的位置偏置

用法：
    uv run python labs/29_long_context.py
"""

import math

from _common import configure_console_output


def attention_pairs(seq_len: int, window: int | None = None) -> int:
    if window is None:
        return seq_len * (seq_len + 1) // 2
    return sum(min(window, position) for position in range(1, seq_len + 1))


def kv_cache_bytes(
    seq_len: int,
    layers: int = 32,
    kv_heads: int = 32,
    head_dim: int = 128,
    batch: int = 1,
    bytes_per_value: int = 2,
) -> int:
    """KV Cache = 2(K/V) × 层 × 头 × head_dim × 序列 × batch × 字节。"""
    return 2 * layers * kv_heads * head_dim * seq_len * batch * bytes_per_value


def rope_relative_score(distance: int, dim: int = 16) -> float:
    """用不同频率的 cos 表示相对位置，距离越远，重叠越低。"""
    return sum(math.cos(distance / (10000 ** (2 * index / dim))) for index in range(dim)) / dim


def position_bonus(position_ratio: float) -> float:
    """复现“首尾高、中间低”的位置偏置（lost in the middle）。"""
    return 0.6 + 0.4 * (2 * position_ratio - 1) ** 2


def needle_rank(position_ratio: float) -> float:
    """针的语义相关度为 1.0，干扰段落为 0.9；位置偏置决定谁胜出。"""
    needle = 1.0 * position_bonus(position_ratio)
    distractor = 0.9 * position_bonus(0.99)
    return needle - distractor


def main():
    configure_console_output()
    print("=" * 70)
    print("  Lab 29: 长上下文与位置外推")
    print("=" * 70)
    print()

    print("[1] 注意力对数：全注意力 vs 滑窗")
    for seq_len in (128, 1024, 4096, 16384):
        full = attention_pairs(seq_len)
        window = attention_pairs(seq_len, window=64)
        print(
            f"  seq={seq_len:6d}  full_pairs={full:12,d}  window64={window:10,d}  "
            f"ratio={window / full:6.1%}"
        )
    print("  → 全注意力随长度平方增长；窗口 64 后近似线性。")
    print()

    print("[2] KV Cache 显存（32 层 / 32 头 / head_dim=128 / batch=1 / fp16）")
    for seq_len in (4096, 16384, 65536, 131072):
        cache = kv_cache_bytes(seq_len)
        print(
            f"  seq={seq_len:6d}  kv_cache={cache / 1024**3:6.2f} GiB  "
            f"weight_fp16≈13.0 GiB  total≈{(cache / 1024**3) + 13.0:6.2f} GiB"
        )
    print("  → 上下文翻倍，KV Cache 也翻倍；长上下文下它可能超过权重本身。")
    print()

    print("[3] 相对位置分数（RoPE 多频率 cos 平均，越接近 1 越相似）")
    for distance in (1, 8, 32, 128, 1024):
        print(f"    distance={distance:5d}  score={rope_relative_score(distance):.3f}")
    print("  → 距离越远分数越低；超出训练分布后，模型没有学过这种衰减模式。")
    print()

    print("[4] 位置偏置：同样的“针”放在不同位置")
    for ratio in (0.0, 0.25, 0.5, 0.75, 0.99):
        margin = needle_rank(ratio)
        verdict = "命中" if margin > 0 else "被干扰段落挤掉"
        print(
            f"  position={ratio:4.2f}  bonus={position_bonus(ratio):.2f}  "
            f"margin={margin:+.2f}  {verdict}"
        )
    print("  → 中间位置最容易被忽略；窗口够大不等于信息能被用上。")
    print()

    print("结论：长上下文要同时解决三件事——位置外推、注意力/KV 成本、有效信息密度。")
    print("      只把 max_seq_len 调大，只会得到更贵、更不准的“长”。")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：KV Cache 随上下文长度的增长与权重的对比。

    与正文同口径：同一个 kv_cache_bytes、同一组序列长度。
    """
    lengths = [1024, 4096, 16384, 65536, 131072]
    rows = []
    weight_gb = 13.0  # 正文的模型：13 GB 权重
    for seq_len in lengths:
        kv_gib = kv_cache_bytes(seq_len) / 1024**3
        rows.append(
            {
                "seq_len": seq_len,
                "kv_gib": round(kv_gib, 4),
                "weight_gb": weight_gb,
                "ratio": round(kv_gib / weight_gb, 6),
            }
        )
    return {
        "id": chart_id or "kv-cache-scaling",
        "rows": rows,
        "model": "32 层 / 32 头 / head_dim 128，权重 13 GB",
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把窗口从 `64` 改成 `512`"""
EXPECT = """注意力对数上升，覆盖更接近全注意力"""
