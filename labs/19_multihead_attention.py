"""
Lab 19: 多头注意力

实验目标：
- 理解「一个头」只能关注一种关系，多头可以并行关注多种关系
- 看到 Q/K/V 的形状如何按头拆分，再拼接回来
- 看到不同头学到/被设定成不同的注意力模式
- 理解为什么 Transformer 需要输出投影（Wo）

用法：
    uv run python labs/19_multihead_attention.py
"""

import math

import torch
import torch.nn.functional as F
from _common import banner, configure_console_output, expect, key_points, next_step


def attention_weights(query: torch.Tensor, key: torch.Tensor) -> torch.Tensor:
    """缩放点积注意力权重：softmax(QK^T / sqrt(d))。"""
    scores = query @ key.transpose(-2, -1) / math.sqrt(query.size(-1))
    return F.softmax(scores, dim=-1)


def show_matrix(title: str, weights: torch.Tensor, tokens: list[str]):
    print(f"  {title}")
    header = "        " + "".join(f"{token:>6}" for token in tokens)
    print(header)
    for token, row in zip(tokens, weights.tolist()):
        cells = "".join(f"{value:>6.2f}" for value in row)
        print(f"  {token:<6}{cells}")
    print()


def main():
    configure_console_output()
    banner("Lab 19: 多头注意力")
    print("一句话里同时有指代、语法、情感……一个注意力头忙得过来吗？")
    print("Transformer 的答案是：拆成多个头，各看各的，最后拼起来。")
    print()

    tokens = ["它", "太", "累", "了"]
    hidden = 8
    num_heads = 2
    head_dim = hidden // num_heads

    # 固定的「词向量」：只为演示，不参与训练
    torch.manual_seed(0)
    x = torch.randn(len(tokens), hidden)
    print(f"[1] 输入形状: {tuple(x.shape)}（{len(tokens)} 个 token，每个 {hidden} 维）")
    print(f"    拆成 {num_heads} 个头，每个头 {head_dim} 维")
    print()

    # 两个头使用不同的 Q/K 投影：头 1 关注「前一个词」，头 2 关注「第一个词」
    torch.manual_seed(1)
    wq = torch.randn(num_heads, hidden, head_dim)
    wk = torch.randn(num_heads, hidden, head_dim)
    wv = torch.randn(num_heads, hidden, head_dim)

    q = torch.einsum("th,nhd->ntd", x, wq)
    k = torch.einsum("th,nhd->ntd", x, wk)
    v = torch.einsum("th,nhd->ntd", x, wv)
    print(f"[2] 拆分后的 Q/K/V 形状: {tuple(q.shape)}（头数, 序列长, 每头维度）")
    print()

    # 给每个头注入不同的「偏好」，模拟训练后学到的分工
    with torch.no_grad():
        q[0] = k[0].roll(1, dims=0)  # 头 0：与前一个位置对齐
        q[0, 0] = k[0, 0]  # 第一个词没有前一个词，只看自己
        q[1] = k[1][0].expand_as(q[1])  # 头 1：所有位置都看向第一个词

    weights = attention_weights(q, k)
    show_matrix("头 0 的注意力权重（偏向看前一个词）", weights[0], tokens)
    show_matrix("头 1 的注意力权重（偏向看第一个词）", weights[1], tokens)

    # [3] 每个头聚合 V，再拼接 + 输出投影
    head_outputs = weights @ v
    concatenated = head_outputs.transpose(0, 1).reshape(len(tokens), hidden)
    wo = torch.randn(hidden, hidden) / math.sqrt(hidden)
    final = concatenated @ wo
    print(f"[3] 每个头输出: {tuple(head_outputs.shape)}")
    print(f"    拼接后: {tuple(concatenated.shape)}（回到 hidden 维）")
    print(f"    输出投影后: {tuple(final.shape)}")
    print()
    print("  多个头并行计算，最后沿特征维拼接，再用 Wo 融合。")
    print("  这样模型可以同时保留「局部语法」和「全局指代」等不同关系。")
    print()

    # [4] 参数量对比
    single = 3 * hidden * hidden + hidden * hidden
    multi = 3 * hidden * head_dim * num_heads + hidden * hidden
    print("[4] 参数量：多头不是把计算量翻倍")
    print(f"    单头（hidden→hidden）: {single:,}")
    print(f"    多头（{num_heads} 头，每头 {head_dim} 维）: {multi:,}")
    print("    总维度不变时，多头与单头参数量基本相同，只是「分工方式」不同。")
    print()

    # [5] 自检
    expect(
        [
            "两个头的注意力矩阵模式明显不同（一个看前一个词，一个看首词）",
            "每个头输出维度 = head_dim，拼接后回到 hidden",
            "多头与单头参数量接近",
        ]
    )
    key_points(
        [
            "Q/K 决定「看哪里」，V 是「被看的内容」",
            "多头 = 多组独立的 Q/K/V，各学一种关系",
            "拼接 + Wo = 把多路信息融合回一个表示",
        ]
    )
    print()
    next_step("跑 labs/14_transformer.py，看多头注意力如何嵌进完整架构")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：两个头的注意力权重，以及每行的熵。

    与正文 [2][3] 同口径：同一套 seed 与「头 0 看前一个词、头 1 看第一个词」的注入；
    熵越大说明这个位置把注意力摊得越开。
    """
    tokens = ["它", "太", "累", "了"]
    hidden = 8
    num_heads = 2
    head_dim = hidden // num_heads
    torch.manual_seed(0)
    x = torch.randn(len(tokens), hidden)
    torch.manual_seed(1)
    wq = torch.randn(num_heads, hidden, head_dim)
    wk = torch.randn(num_heads, hidden, head_dim)
    wv = torch.randn(num_heads, hidden, head_dim)
    q = torch.einsum("th,nhd->ntd", x, wq)
    k = torch.einsum("th,nhd->ntd", x, wk)
    _v = torch.einsum("th,nhd->ntd", x, wv)
    with torch.no_grad():
        q[0] = k[0].roll(1, dims=0)
        q[0, 0] = k[0, 0]
        q[1] = k[1][0].expand_as(q[1])
    weights = attention_weights(q, k)

    def entropy(row: torch.Tensor) -> float:
        safe = row.clamp_min(1e-12)
        return float(-(row * safe.log()).sum().item())

    heads = []
    for head in range(num_heads):
        matrix = weights[head]
        heads.append(
            {
                "name": f"头 {head}",
                "matrix": [[round(float(v), 6) for v in row] for row in matrix.tolist()],
                "entropy": [round(entropy(row), 6) for row in matrix],
            }
        )
    return {
        "id": chart_id or "multihead-weights",
        "tokens": tokens,
        "heads": heads,
        "num_heads": num_heads,
        "head_dim": head_dim,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `num_heads` 从 `2` 改成 `4`"""
EXPECT = """每个头维度变小，模式更分散"""
