"""
Lab 17: 前馈神经网络语言模型——N-gram 之后的重要一步

学习顺序提示：文件编号是历史原因。建议在 labs/11(词向量)之后、
labs/12(RNN)之前学习——「下一步」链已按这个顺序接线(11 → 17 → 12)。

实验目标：
- 理解 N-gram 的稀疏灾难问题
- 理解前馈神经网络语言模型（FFNN LM）如何解决稀疏问题
- 看到词向量 + 前馈网络如何预测下一个词
- 理解 FFNN LM 的局限（固定窗口），为 RNN 做铺垫

用法：
    uv run python labs/17_ffnn_lm.py
"""

import torch
import torch.nn as nn
import torch.nn.functional as F
from _common import banner, configure_console_output, expect, key_points, next_step


class FeedForwardLM(nn.Module):
    """简单的前馈神经网络语言模型。
    输入：前 n-1 个词的词向量拼接
    输出：下一个词的概率分布
    """

    def __init__(self, vocab_size: int, embed_dim: int, hidden_dim: int, context_len: int):
        super().__init__()
        self.embedding = nn.Embedding(vocab_size, embed_dim)
        self.fc1 = nn.Linear(context_len * embed_dim, hidden_dim)
        self.fc2 = nn.Linear(hidden_dim, vocab_size)
        self.context_len = context_len

    def forward(self, x):
        # x: (batch, context_len) 词索引
        embeds = self.embedding(x)  # (batch, context_len, embed_dim)
        flat = embeds.view(embeds.size(0), -1)  # 拼接所有上下文词向量
        hidden = F.tanh(self.fc1(flat))
        logits = self.fc2(hidden)
        return logits


def main():
    configure_console_output()
    torch.manual_seed(42)
    banner("Lab 17: 前馈神经网络语言模型")
    print("N-gram 用统计表预测下一个词，但组合太多导致数据稀疏。")
    print("前馈神经网络语言模型（FFNN LM）用词向量+神经网络解决这个问题。")
    print()

    # [1] N-gram 的稀疏灾难
    print("[1] N-gram 的稀疏灾难")
    print()
    print("  假设词表有 10000 个词，Trigram（看前2个词）：")
    print("  可能的组合数: 10000³ = 1万亿种（2 个上下文词 + 1 个目标词）")
    print("  但训练语料可能只有几百万个三元组，绝大多数组合从没出现过！")
    print()
    print("  没出现过的组合，N-gram 只能给概率 0 或做平滑，效果很差。")
    print()

    # [2] FFNN LM 的思路
    print("[2] FFNN LM 的思路：用词向量替代统计表")
    print()
    print("  步骤：")
    print("  1. 把前 n-1 个词各自变成词向量（Embedding）")
    print("  2. 把这些词向量拼接起来")
    print("  3. 通过前馈神经网络（线性层 + 激活函数）")
    print("  4. 输出层给出词表中每个词的分数")
    print("  5. Softmax 变成概率，选概率最大的作为预测")
    print()
    print("  关键优势：词向量是连续的，「我吃苹果」和「我吃香蕉」")
    print("  在向量空间里很接近，模型更容易泛化到没见过的组合，")
    print("  而不是像计数表那样只能给未见组合 0 概率或平滑值。")
    print()

    # [3] 构建一个简单的 FFNN LM
    print("[3] 构建一个简单的 FFNN LM")
    print()
    vocab_size = 100  # 小词表，方便演示
    embed_dim = 16
    hidden_dim = 32
    context_len = 3  # 看前3个词预测第4个

    model = FeedForwardLM(vocab_size, embed_dim, hidden_dim, context_len)
    print(f"  词表大小: {vocab_size}")
    print(f"  词向量维度: {embed_dim}")
    print(f"  隐藏层维度: {hidden_dim}")
    print(f"  上下文长度: {context_len}（看前{context_len}个词）")
    print(f"  模型参数量: {sum(p.numel() for p in model.parameters()):,}")
    print()

    # [4] 前向传播演示
    print("[4] 前向传播演示")
    print()
    # 输入：前3个词的索引
    x = torch.tensor([[10, 20, 30]])  # batch=1, context_len=3
    logits = model(x)
    probs = F.softmax(logits, dim=-1)
    print(f"  输入词索引: {x[0].tolist()}（前3个词）")
    print(f"  输出 logits 形状: {logits.shape}（每个词一个分数）")
    print(f"  预测概率最高的词: 索引 {probs.argmax().item()}，概率 {probs.max().item():.4f}")
    print()

    # [5] 训练演示
    print("[5] 训练演示：让模型学会简单的模式")
    print()
    # 注意:每个上下文只对应一个目标词。如果同一个上下文映射到两个
    # 目标(如 [1,2,3] 同时给 10 和 11),确定性模型的 argmax 无法
    # 两全,「训练后的预测」必然有一个 ✗——那其实是概率建模该出场
    # 的场景,实验 03 的蒸馏教学里会再回来讲软标签。
    print("  训练数据：[我, 喜欢, 吃] → 苹果")
    print("            [他, 喜欢, 吃] → 苹果")
    print("            [你, 喜欢, 吃] → 香蕉")
    print("            [我, 喜欢, 玩] → 游戏")
    print()
    # 简单训练数据
    train_data = [
        ([1, 2, 3], 10),  # 我喜欢吃 → 苹果(10)
        ([4, 2, 3], 10),  # 他喜欢吃 → 苹果(10)
        ([7, 2, 3], 11),  # 你喜欢吃 → 香蕉(11)
        ([1, 2, 5], 20),  # 我喜欢玩 → 游戏(20)
    ]
    optimizer = torch.optim.Adam(model.parameters(), lr=0.01)

    print("  训练前的预测：")
    with torch.no_grad():
        for context, target in train_data[:2]:
            x = torch.tensor([context[-model.context_len :]])
            pred = model(x).argmax().item()
            print(f"    {context} → 预测词 {pred}（正确: {target}）")

    print()
    print("  训练 100 步...")
    for epoch in range(100):
        total_loss = 0
        for context, target in train_data:
            x = torch.tensor([context[-model.context_len :]])
            y = torch.tensor([target])
            logits = model(x)
            loss = F.cross_entropy(logits, y)
            optimizer.zero_grad()
            loss.backward()
            optimizer.step()
            total_loss += loss.item()
        if (epoch + 1) % 25 == 0:
            print(f"    Epoch {epoch + 1}: loss = {total_loss / len(train_data):.4f}")

    print()
    print("  训练后的预测：")
    with torch.no_grad():
        for context, target in train_data[:2]:
            x = torch.tensor([context[-model.context_len :]])
            pred = model(x).argmax().item()
            status = "✓" if pred == target else "✗"
            print(f"    {context} → 预测词 {pred}（正确: {target}）{status}")
    print()

    # 动手练习：亲手体验「硬标签冲突」——这正是概率建模的出场理由
    print("  动手试一试（改上面 train_data 再跑）：")
    print("    往里加一条 ([1, 2, 3], 11)：和第一条同上下文，却指向香蕉。")
    print("    训练后 [1,2,3] 的预测是什么？")
    print("    无论 loss 压得多低，argmax 都只能二选一——另一条必然 ✗。")
    print("    想「两个都愿意按概率猜」，模型必须输出分布而不是单个词：")
    print("    这正是 experiments/03 蒸馏实验里软标签/暗知识的登场理由。")
    print()

    # [6] FFNN LM 的局限
    print("[6] FFNN LM 的局限：固定窗口")
    print()
    print("  FFNN LM 只能看固定数量的前文（context_len）。")
    print("  如果重要信息在更早的位置，模型就看不到了。")
    print()
    print("  例如：「我昨天在学校遇到了很久没见的小学同学，他现在是一名___」")
    print("  如果 context_len=3，模型只能看到「是一名」，完全不知道前文。")
    print()
    print("  这就是 RNN（循环神经网络）要解决的问题：")
    print("  用隐藏状态记住任意长度的历史信息。")
    print()

    # [7] 历史地位
    print("[7] FFNN LM 的历史地位")
    print()
    print("  Bengio 等人 2003 年提出的神经概率语言模型（NPLM），")
    print("  是早期有影响力的神经语言模型工作之一。")
    print("  它让「用连续向量表示词」成为语言模型的核心组件，")
    print("  但并不是词向量概念的唯一源头，也不是第一个神经网络语言模型。")
    print()
    print("  它展示了：")
    print("  - 词向量可以捕捉语义相似性")
    print("  - 神经网络可以缓解 N-gram 的稀疏问题")
    print("  - 但固定窗口限制了长距离依赖")
    print()
    print("  之后 RNN/LSTM 解决了固定窗口问题，")
    print("  再之后 Transformer 用注意力彻底解决了长距离依赖。")
    print()

    # 自检
    expect(
        [
            "N-gram 的稀疏灾难：组合太多，语料不够",
            "FFNN LM 用词向量+神经网络替代统计表",
            "词向量让语义相近的词共享信息，缓解稀疏问题",
            "FFNN LM 的局限：固定窗口，看不到更早的信息",
            "训练后模型能学会简单的模式",
        ]
    )
    key_points(
        [
            "FFNN LM 是 N-gram 到 RNN 的过渡",
            "FFNN LM 让词向量成为语言模型的核心组件",
            "固定窗口缺陷催生了 RNN",
        ]
    )
    print()
    next_step("跑 labs/12_rnn_lstm.py，看看 RNN 怎么解决固定窗口问题")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：定长窗口模型的参数量随窗口长度增长。

    与正文 [3] 同口径：同一个 FeedForwardLM 结构；
    窗口越长，拼接后的输入越宽，fc1 的参数越多。
    """
    vocab_size = 100
    embed_dim = 16
    hidden_dim = 32
    counts = {}
    for context_len in (1, 2, 3, 4, 5):
        model = FeedForwardLM(vocab_size, embed_dim, hidden_dim, context_len)
        counts[str(context_len)] = sum(p.numel() for p in model.parameters())
    return {
        "id": chart_id or "window-vs-rnn",
        "vocab_size": vocab_size,
        "embed_dim": embed_dim,
        "hidden_dim": hidden_dim,
        "params_by_context": counts,
        "default_context": 3,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `context_len` 从 `3` 改成 `2` / `1`"""
EXPECT = """输入维度变小、参数量下降；`[2,3]` 的冲突让 loss 降不下去"""
