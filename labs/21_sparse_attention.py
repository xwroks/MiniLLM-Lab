"""
Lab 21: 稀疏注意力与 FlashAttention

实验目标：
- 看到标准注意力的 O(n²) 显存账单：序列翻倍，分数矩阵变 4 倍
- 理解滑动窗口（局部）注意力如何把复杂度降到 O(n·w)
- 理解 KV Cache 的显存构成（层数、KV 头数、头维度、序列长度）
- 理解 FlashAttention 的核心：不把 n×n 矩阵写进显存，分块计算

用法：
    uv run python labs/21_sparse_attention.py
"""

import math
import time

import torch
import torch.nn.functional as F
from _common import banner, check, configure_console_output, expect, key_points, next_step


def sliding_window_weights(query: torch.Tensor, key: torch.Tensor, window: int) -> torch.Tensor:
    """每个位置只看前面 window 个位置（含自己）。"""
    n = query.size(0)
    scores = query @ key.transpose(-2, -1) / math.sqrt(query.size(-1))
    index = torch.arange(n)
    allowed = (index[None, :] <= index[:, None]) & (index[None, :] > index[:, None] - window)
    scores = scores.masked_fill(~allowed, float("-inf"))
    return F.softmax(scores, dim=-1)


def main():
    configure_console_output()
    banner("Lab 21: 稀疏注意力与 FlashAttention")
    print("注意力的账单是 O(n²)：序列越长，分数矩阵涨得越快。")
    print("工程师用三种手段压这笔账：稀疏化、KV Cache、FlashAttention。")
    print()

    # [1] O(n²) 显存账单
    print("[1] 标准注意力分数矩阵的显存（fp16，单个头）")
    print()
    print(f"  {'序列长度':<10}{'完整 n×n':>14}{'窗口 w=64':>14}{'节省':>10}")
    for n in (128, 512, 2048, 8192):
        full_mb = n * n * 2 / 1024**2
        window_mb = n * 64 * 2 / 1024**2
        saved = 1 - window_mb / full_mb
        print(f"  {n:<10}{full_mb:>12.2f} MB{window_mb:>12.2f} MB{saved:>9.1%}")
    print()
    print("  序列从 512 涨到 8192（16 倍），完整矩阵的显存涨了 256 倍。")
    print("  滑动窗口只保留最近 64 个位置，显存随 n 线性增长。")
    print()
    # 上面的结论直接在这里机器校验：平方增长 vs 线性增长
    full_small = 512 * 512 * 2 / 1024**2
    full_large = 8192 * 8192 * 2 / 1024**2
    window_small = 512 * 64 * 2 / 1024**2
    window_large = 8192 * 64 * 2 / 1024**2
    check(
        abs(full_large / full_small - 256) < 1,
        "完整注意力的显存随序列长度平方增长（16 倍长度 → 256 倍显存）",
    )
    check(
        abs(window_large / window_small - 16) < 0.1,
        "滑动窗口的显存随序列长度线性增长（16 倍长度 → 16 倍显存）",
    )

    # [2] 两种注意力的权重对比
    print("[2] 完整注意力 vs 滑动窗口注意力")
    print()
    torch.manual_seed(0)
    tokens = list("ABCDEFGH")
    q = torch.randn(len(tokens), 8)
    k = torch.randn(len(tokens), 8)
    full = F.softmax(q @ k.transpose(-2, -1) / math.sqrt(8), dim=-1)
    window = sliding_window_weights(q, k, window=3)

    def show(title, weights):
        print(f"  {title}")
        print("        " + "".join(f"{token:>7}" for token in tokens))
        for token, row in zip(tokens, weights.tolist()):
            cells = "".join(f"{value:>7.2f}" for value in row)
            print(f"  {token:<6}{cells}")
        print()

    show("完整注意力（每个位置看所有位置）", full)
    show("滑动窗口（只看最近 3 个位置）", window)
    print("  窗口外的权重为 0：不是「不重要」，而是根本不算、不存。")
    print()
    # 滑动窗口必须真的是带状的：窗口外严格为 0
    positions = window.shape[0]
    outside = sum(
        1
        for i in range(positions)
        for j in range(positions)
        if abs(i - j) > 3 and window[i, j] != 0
    )
    check(outside == 0, "滑动窗口权重是带状的，窗口外严格为 0")

    # [3] 实测完整注意力的耗时：固定 warmup 与重复次数，取中位数
    print("[3] 实测：完整注意力在长序列下的耗时")
    print("  （warmup=3, repeats=10, 取中位数；单次计时会被调度和缓存噪声带偏）")
    print()
    for n in (256, 1024, 4096):
        q = torch.randn(1, n, 32)
        k = torch.randn(1, n, 32)
        v = torch.randn(1, n, 32)
        with torch.inference_mode():
            for _ in range(3):
                F.scaled_dot_product_attention(q, k, v, is_causal=True)
            timings = []
            for _ in range(10):
                started = time.perf_counter()
                _ = F.scaled_dot_product_attention(q, k, v, is_causal=True)
                timings.append((time.perf_counter() - started) * 1000)
        timings.sort()
        elapsed = timings[len(timings) // 2]
        print(f"  n={n:<6} SDPA 中位耗时 {elapsed:8.1f} ms")
    print()
    print("  FlashAttention 就是在「不物化 n×n 矩阵」的前提下，")
    print("  分块把 Q/K/V 搬进高速缓存做注意力，显存从 O(n²) 降到 O(n)。")
    print()

    # [4] KV Cache 的显存构成
    print("[4] KV Cache：生成时缓存历史 K/V 的显存账单")
    print()
    batch, layers, kv_heads, head_dim, seq_len = 1, 12, 4, 64, 4096
    bytes_per_element = 2  # fp16
    cache_bytes = batch * 2 * layers * kv_heads * head_dim * seq_len * bytes_per_element
    print(
        f"  假设：batch={batch}、{layers} 层、{kv_heads} 个 KV 头、"
        f"每头 {head_dim} 维、序列 {seq_len}、fp16"
    )
    print("  KV Cache ≈ batch × 2 × 层数 × KV头数 × 头维度 × 序列长度 × 2 字节")
    print(f"           ≈ {cache_bytes / 1024**2:.1f} MiB（{batch} 个样本）")
    print()
    print("  这就是为什么长上下文很吃显存，也是 GQA（减少 KV 头数）的价值。")
    print()

    # [5] 自检
    expect(
        [
            "完整注意力的显存随序列长度平方增长",
            "滑动窗口的权重矩阵是「带状」的，窗口外为 0",
            "固定 warmup/重复后，SDPA 耗时随 n 增长（具体倍数依硬件，不是固定 16 倍）",
            "KV Cache 显存与序列长度、层数、KV 头数成正比",
        ]
    )
    key_points(
        [
            "稀疏注意力 = 少算/少存一部分位置对",
            "KV Cache = 用显存换生成速度（避免重复计算历史）",
            "FlashAttention = 用分块计算避免把大矩阵写进显存",
        ]
    )
    print()
    next_step("跑 labs/18_softmax.py 或 experiments/02_performance_optimization.py")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：滑动窗口的注意力掩码与 O(n²) 显存账单。

    与正文 [1] 同口径：同一组序列长度、同一个 window=64 的显存公式；
    掩码矩阵用同一个 sliding_window_weights（窗口在序列上滑动）。
    """
    seq_len = 8
    window = 3
    torch.manual_seed(0)
    query = torch.randn(seq_len, 4)
    key = torch.randn(seq_len, 4)
    weights = sliding_window_weights(query, key, window)
    costs = []
    for n in (128, 512, 2048, 8192):
        full_mb = n * n * 2 / 1024**2
        window_mb = n * 64 * 2 / 1024**2
        costs.append(
            {
                "n": n,
                "full_mb": round(full_mb, 6),
                "window_mb": round(window_mb, 6),
                "saved": round(1 - window_mb / full_mb, 6),
            }
        )
    return {
        "id": chart_id or "sliding-window",
        "seq_len": seq_len,
        "window": window,
        "matrix": [[round(float(v), 6) for v in row] for row in weights.tolist()],
        "costs": costs,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把窗口从 `3` 改成 `6`"""
EXPECT = """带状区域变宽，显存/计算增加"""
