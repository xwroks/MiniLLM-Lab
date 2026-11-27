"""
Lab 11: 词向量——语义的空间表示

实验目标：
- 理解 embedding 是把 token id 变成向量
- 看到随机初始化的向量长什么样
- 理解为什么需要 embedding

用法：
    uv run python labs/11_word_embedding.py
"""

import torch
from _common import banner, configure_console_output, display_values, expect, key_points


def main():
    configure_console_output()
    torch.manual_seed(42)
    banner("Lab 11: 词向量——语义的空间表示")
    print("Embedding 把每个 token id 变成一个向量。")
    print("模型处理的是向量，不是 id。")
    print()

    # 创建一个简单的 embedding 层
    print("[1] 创建一个 embedding 层...")

    vocab_size = 1000  # 词表大小
    hidden_size = 64  # 向量维度

    embedding = torch.nn.Embedding(vocab_size, hidden_size)
    print(f"  ✅ 创建了 embedding 层: {vocab_size} × {hidden_size}")
    print(f"  参数量: {vocab_size * hidden_size}")
    print()

    # 看看随机初始化的向量长什么样
    print("[2] 看看几个 token 的向量：")
    print()

    token_ids = torch.tensor([1, 100, 500])
    vectors = embedding(token_ids)

    # 随机初始化的向量只展示 3 位小数，避免长尾影响阅读；向量本身不截断。
    print(f"  Token 1 的向量前 10 维: {display_values(vectors[0][:10].tolist(), 3)}")
    print(f"  Token 100 的向量前 10 维: {display_values(vectors[1][:10].tolist(), 3)}")
    print()

    # 向量的性质
    print("[3] 向量的性质：")
    print()

    # 同一个 token，向量总是一样的
    vec1 = embedding(torch.tensor([1]))
    vec2 = embedding(torch.tensor([1]))
    print(f"  同一个 token 的向量总是一样的: {torch.allclose(vec1, vec2)}")
    print()

    # 不同 token，向量不同
    vec_a = embedding(torch.tensor([1]))
    vec_b = embedding(torch.tensor([2]))
    diff = (vec_a - vec_b).abs().sum().item()
    print(f"  不同 token 的向量差异: {diff:.2f}")
    print()

    # 训练前后的变化
    print("[4] 训练前后的变化：")
    print()

    # 保存初始向量
    initial_vec = embedding(torch.tensor([1])).clone()

    # 做一步训练（随机更新）
    optimizer = torch.optim.SGD(embedding.parameters(), lr=0.1)

    # 假装训练一步
    loss = embedding(torch.tensor([1])).sum()
    optimizer.zero_grad()
    loss.backward()
    optimizer.step()

    # 看看变化
    after_vec = embedding(torch.tensor([1]))
    change = (initial_vec - after_vec).abs().sum().item()

    print(f"  训练一步后，向量变化了 {change:.4f}")
    print("  (训练过程就是在不断调整这些向量)")
    print()

    # 自检
    expect(
        [
            "每个 token id 对应一个向量（比如 64 维）",
            "同一个 token 的向量总是一样的",
            "不同 token 的向量不同",
            "训练过程中向量会不断变化",
        ]
    )
    key_points(
        [
            "Embedding 是一个大查找表：vocab_size × hidden_size",
            "训练就是在调整这个查找表里的数值",
            "训练好的 embedding 里，语义相近的词向量也相近",
        ]
    )
    print()
    print("  👉 下一步：跑 labs/17_ffnn_lm.py——看看 FFNN LM 如何用词向量解决")
    print("     N-gram 的稀疏问题，并为 RNN 铺路")
    print()


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：随机初始化下几个 token 的 embedding 前三维。

    与正文 [1][2] 同口径：同一个 vocab_size/hidden_size、同一个 seed；
    随机初始化的向量还没有语义，这正是正文要讲的「训练前只是查找表」。
    """
    torch.manual_seed(42)
    vocab_size = 1000
    hidden_size = 64
    embedding = torch.nn.Embedding(vocab_size, hidden_size)
    token_ids = [1, 100, 500]
    with torch.no_grad():
        vectors = embedding(torch.tensor(token_ids))
    return {
        "id": chart_id or "embedding-space",
        "vocab_size": vocab_size,
        "hidden_size": hidden_size,
        "tokens": [
            {"id": token_id, "first3": [round(float(v), 6) for v in vector[:3]]}
            for token_id, vector in zip(token_ids, vectors)
        ],
        "params": vocab_size * hidden_size,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `hidden_size` 从 `64` 改成 `8`"""
EXPECT = """参数量从 64,000 降到 8,000，每个 token 能表达的信息变少"""
