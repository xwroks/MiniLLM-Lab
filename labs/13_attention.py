"""
Lab 13: 注意力机制（Self-Attention）

实验目标：
- 理解注意力机制是干什么的
- 看到注意力权重矩阵长什么样
- 理解为什么注意力能让模型"关注"相关的词

用法：
    uv run python labs/13_attention.py
"""

import torch
import torch.nn.functional as F
from _common import banner, check, configure_console_output, expect, key_points


def simple_attention(query, key, value):
    """
    简化版的注意力计算

    公式：softmax(Q @ K^T / sqrt(d_k)) @ V
    """
    d_k = query.size(-1)

    # 计算注意力分数
    scores = torch.matmul(query, key.transpose(-2, -1)) / torch.sqrt(
        torch.tensor(d_k, dtype=torch.float32)
    )

    # softmax 变成权重
    attn_weights = F.softmax(scores, dim=-1)

    # 加权求和
    output = torch.matmul(attn_weights, value)

    return output, attn_weights


def main():
    configure_console_output()
    banner("Lab 13: 注意力机制（Self-Attention）")
    print("注意力机制让模型在处理每个词的时候，")
    print("能'关注'句子里其他相关的词。")
    print()

    # 例子：处理句子 "猫 坐在 垫子 上 它 很 软"
    # 当模型处理 "它" 的时候，应该关注 "猫"
    print("[1] 一个例子：")
    print()
    print("  句子: 猫 坐在 垫子 上 它 很 软")
    print("  当模型处理 '它' 的时候，应该关注 '猫'")
    print()

    # 构造一个简单的例子
    # 假设每个词用一个 4 维向量表示
    torch.manual_seed(42)
    seq_len = 7
    base_len = 7
    d_model = 4

    # 固定的 7 个词输入（教学演示）。把 seq_len 调大时只追加确定性向量，
    # 前 7 个 token 的输入与投影保持不变，才能做受控的序列长度比较。
    x_base = torch.randn(base_len, d_model)

    # 投影出 Q, K, V（简化版）
    W_q = torch.randn(d_model, d_model)
    W_k = torch.randn(d_model, d_model)
    W_v = torch.randn(d_model, d_model)

    if seq_len <= base_len:
        x = x_base[:seq_len]
    else:
        extra = torch.tensor([-1.5, -1.5, -1.5, -1.5], dtype=x_base.dtype)
        extra = extra.unsqueeze(0).repeat(seq_len - base_len, 1)
        x = torch.cat([x_base, extra], dim=0)

    Q = x @ W_q  # (seq_len, d_model)
    K = x @ W_k
    V = x @ W_v

    print("[2] 计算注意力权重...")
    print()

    output, attn_weights = simple_attention(Q, K, V)

    print(f"  注意力权重矩阵 shape: {attn_weights.shape}")
    print(f"  ({seq_len} 个词，每个词对其他 {seq_len} 个词的关注度)")
    print("  (把 seq_len 改成 8 会在末尾追加固定的「啊」；前 7 个 token 的输入与投影不变)")
    print()

    # 打印 "它" 这个词（第 5 个，索引 4）对其他词的关注度
    words = ["猫", "坐", "在", "垫", "它", "很", "软", "啊"]
    its_index = 4  # "它" 的索引

    print("[3] 看看 '它' 这个词关注了哪些词：")
    print()

    its_weights = attn_weights[its_index]
    for i, word in enumerate(words[:seq_len]):
        bar = "█" * int(its_weights[i].item() * 20)
        print(f"  对 '{word}': {its_weights[i]:.3f} {bar}")

    print()
    print("  (注意：这是随机初始化的权重，没有经过训练)")
    print("  (训练好的模型，'它' 会更关注 '猫')")
    print()

    # 自检
    # 自校验：注意力权重是逐行归一化的概率分布
    check(
        torch.allclose(attn_weights.sum(dim=-1), torch.ones(seq_len), atol=1e-6),
        "每个词的注意力权重之和为 1",
    )
    check(
        attn_weights.shape == (seq_len, seq_len),
        "注意力矩阵是 序列长度 × 序列长度",
    )
    expect(
        [
            f"注意力权重矩阵是 {seq_len}×{seq_len} 的",
            "每个词对其他所有词都有一个关注度分数",
            "所有分数加起来等于 1（softmax 的性质）",
        ]
    )
    key_points(
        [
            "注意力 = '我该关注谁'",
            "训练过程就是在学这个权重",
            "训练好的模型，'它' 会更关注它指代的 '猫'",
        ]
    )
    print()
    print("  👉 下一步：跑 labs/14_transformer.py，看看完整的 Transformer 架构")
    print("     看看有注意力和没注意力的区别")
    print()


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：attention 权重矩阵与「它」那一行。

    与正文 [2][3] 同口径：同一个 seed、同一个 simple_attention；
    矩阵是随机初始化后的真实权重（正文也说明「没有经过训练」）。
    """
    torch.manual_seed(42)
    seq_len = 7
    d_model = 4
    x = torch.randn(seq_len, d_model)
    W_q = torch.randn(d_model, d_model)
    W_k = torch.randn(d_model, d_model)
    W_v = torch.randn(d_model, d_model)
    Q = x @ W_q
    K = x @ W_k
    V = x @ W_v
    _, weights = simple_attention(Q, K, V)
    words = ["猫", "坐", "在", "垫", "它", "很", "软"]
    its_index = 4
    return {
        "id": chart_id or "attention-heatmap",
        "words": words,
        "matrix": [[round(float(v), 6) for v in row] for row in weights.tolist()],
        "its_index": its_index,
        "its_weights": [round(float(v), 6) for v in weights[its_index].tolist()],
        "sums": [round(float(v), 6) for v in weights.sum(dim=-1).tolist()],
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """去掉 `√d` 缩放"""
EXPECT = """权重更尖，softmax 更饱和"""
