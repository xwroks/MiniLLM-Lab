"""Scaling law 粗算：给定训练算力，估算稠密模型的参数量与 token 预算。

假设：
- 训练算力约 C ≈ 6 N D（前向 + 反向的常用近似）；
- Chinchilla 风格的 compute-optimal 配比约 D ≈ 20 N。

由 C ≈ 6N(20N) = 120N²，得到 N ≈ sqrt(C / 120)。这是数量级估算，
不替代真实的小规模消融实验；数据质量、架构和并行策略都会改变结果。
"""

from __future__ import annotations

import math


def estimate(compute_flops: float, tokens_per_param: float = 20.0) -> tuple[float, float]:
    params = math.sqrt(compute_flops / (6.0 * tokens_per_param))
    tokens = tokens_per_param * params
    return params, tokens


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用：三档算力下的参数/token 预算（相对 1e18 的倍数）。"""
    budgets = []
    base_params = None
    base_tokens = None
    for compute in (1e18, 1e20, 1e22):
        params, tokens = estimate(compute)
        if base_params is None:
            base_params, base_tokens = params, tokens
        budgets.append(
            {
                "compute_flops": compute,
                "params": round(params, 0),
                "tokens": round(tokens, 0),
                "param_multiple": round(params / base_params, 1),
                "token_multiple": round(tokens / base_tokens, 1),
            }
        )
    return {
        "id": chart_id or "scaling-budget",
        "tokens_per_param": 20.0,
        "budgets": budgets,
    }


def main() -> None:
    print("Scaling law 粗算（稠密 Transformer，C ≈ 6ND，D ≈ 20N）")
    print("=" * 68)
    print(f"{'训练算力':>12}  {'参数量':>12}  {'token 数':>14}  {'tokens/param':>12}")
    for compute in (1e18, 1e20, 1e22):
        params, tokens = estimate(compute)
        print(f"{compute:>12.0e}  {params:>12.3e}  {tokens:>14.3e}  {tokens / params:>12.1f}")
    print()
    print("换算：1e9 参数 ≈ 10 亿参数；1e9 token ≈ 10 亿 token。")
    print("结论：算力翻倍不会自动让参数量翻倍；它同时约束参数与 token。")
    print("注意：推理成本、数据质量和架构（如 MoE）会改变这个粗算。")


if __name__ == "__main__":
    main()
