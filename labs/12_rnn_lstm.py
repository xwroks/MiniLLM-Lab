"""
Lab 12: RNN 与 LSTM——序列模型的演进

实验目标：
- 理解 RNN 如何处理序列数据
- 理解 RNN 的梯度消失问题
- 理解 LSTM 的门控机制如何缓解梯度消失、处理长距离依赖
- 知道为什么 Transformer 取代了 RNN

用法：
    uv run python labs/12_rnn_lstm.py
"""

import torch
import torch.nn as nn
from _common import banner, configure_console_output, expect, key_points, next_step


def main():
    configure_console_output()
    banner("Lab 12: RNN 与 LSTM")
    print("在 Transformer 之前，RNN 和 LSTM 是处理序列的主流。")
    print("理解它们的优缺点，才能理解 Transformer 为什么是革命。")
    print()

    # [1] RNN 是什么
    print("[1] RNN——循环神经网络")
    print()
    print("  RNN 的核心思想：逐个处理词，把之前的信息存在隐藏状态里。")
    print()
    print("  隐藏状态 h_t = f(W_hh × h_{t-1} + W_xh × x_t + b)")
    print("  每个时间步用相同的权重，参数共享。")
    print()
    # 简单 RNN 演示
    torch.manual_seed(42)
    rnn = nn.RNN(input_size=4, hidden_size=8, batch_first=True)
    x = torch.randn(1, 5, 4)  # 1个样本，5个时间步，每个4维
    output, h_n = rnn(x)
    print(f"  输入形状: {x.shape}（1样本，5个词，每词4维）")
    print(f"  输出形状: {output.shape}（每个时间步都有输出）")
    print(f"  最终隐藏状态: {h_n.shape}")
    print()

    # [2] RNN 怎么处理序列
    print("[2] RNN 逐个处理词")
    print()
    print("  处理第1个词: h1 = f(x1, h0)  （h0通常初始化为0）")
    print("  处理第2个词: h2 = f(x2, h1)  （h1包含了第1个词的信息）")
    print("  处理第3个词: h3 = f(x3, h2)  （h2包含了前2个词的信息）")
    print("  ...")
    print()
    print("  理论上，h_t 包含了前面所有词的信息。")
    print("  但实际上，早期的信息会逐渐被稀释。")
    print()

    # [3] RNN 的梯度消失
    print("[3] RNN 的致命问题：梯度消失")
    print()
    print("  反向传播时，梯度要从最后一个时间步传回第一个。")
    print("  每经过一个时间步，梯度都要乘上同一个权重矩阵的雅可比。")
    print()
    w = 0.9
    print(f"  如果每步的等效缩放小于 1，梯度会指数级衰减（以每步乘 {w} 为例）：")
    for steps, digits in ((10, 2), (50, 3), (100, 5)):
        value = w**steps
        print(f"    {steps}步后: {w}^{steps} = {value:.{digits}f}")
    print()
    print("  结果：前面的词几乎学不到东西，无法处理长距离依赖。")
    print()
    # 数值演示
    print(f"  数值演示：假设每步梯度乘以 {w}")
    for steps in [10, 50, 100, 200]:
        print(f"    {steps}步后梯度衰减为: {w**steps:.6f}")
    print()

    # [4] LSTM 的门控机制
    print("[4] LSTM——用门控缓解梯度消失")
    print()
    print("  LSTM（长短期记忆网络）引入了三个门：")
    print()
    print("  遗忘门: 决定从记忆中丢弃什么")
    print("  输入门: 决定把什么新信息存进记忆")
    print("  输出门: 决定输出什么")
    print()
    print("  关键：细胞状态（cell state）像一条传送带，")
    print("  信息更容易原样流过很多时间步，梯度也更容易保留。")
    print()
    # LSTM 演示
    lstm = nn.LSTM(input_size=4, hidden_size=8, batch_first=True)
    output, (h_n, c_n) = lstm(x)
    print(f"  LSTM 输入: {x.shape}")
    print(f"  LSTM 输出: {output.shape}")
    print(f"  隐藏状态 h: {h_n.shape}")
    print(f"  细胞状态 c: {c_n.shape}（LSTM比RNN多的关键状态）")
    print()

    # [5] LSTM 为什么能记住长期信息
    print("[5] LSTM 为什么能记住长期信息？")
    print()
    print("  细胞状态更新: c_t = f_t × c_{t-1} + i_t × 候选")
    print()
    print("  遗忘门 f_t 接近1时，旧记忆几乎原样保留")
    print("  遗忘门 f_t 接近0时，旧记忆被清空")
    print()
    print("  模型可以学会：重要信息 f_t=1 一直保留，")
    print("  不重要信息 f_t=0 及时忘掉。")
    print()
    print("  这缓解了 RNN 的梯度消失问题，")
    print("  能处理更长的序列（但仍有限制）。")
    print()

    # [6] RNN/LSTM 的局限和 Transformer 的优势
    print("[6] 为什么 Transformer 取代了 RNN/LSTM？")
    print()
    print("  RNN/LSTM 的问题：")
    print("  1. 必须串行处理：第t步依赖第t-1步，无法并行")
    print("     → 训练慢，GPU利用率低")
    print("  2. 长距离依赖仍有困难（LSTM比RNN好但不够）")
    print("  3. 隐藏状态是瓶颈，所有信息压缩成一个向量")
    print()
    print("  Transformer 的优势：")
    print("  1. 自注意力：一次看到所有词，直接计算任意两个词的关系")
    print("  2. 完全并行：所有词同时处理，GPU 利用率高")
    print("  3. 多头注意力：从多个角度关注不同关系")
    print()
    print("  这就是为什么 GPT 用 Transformer 而不是 RNN。")
    print()

    # 自检
    expect(
        [
            "RNN 逐个处理词，把信息存在隐藏状态里",
            "RNN 有梯度消失问题，无法处理长距离依赖",
            "LSTM 用门控机制和细胞状态缓解了部分问题",
            "Transformer 用自注意力实现了完全并行和长距离依赖",
        ]
    )
    key_points(
        [
            "序列模型的演进：N-gram → RNN → LSTM → Transformer",
            "每一代都在解决上一代的核心缺陷",
            "Transformer 的自注意力是革命性的",
        ]
    )
    print()
    next_step("跑 labs/13_attention.py，看看自注意力到底是什么")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：RNN 梯度随步数指数衰减。

    与正文 [3] 同口径：每步乘以 w，梯度 = w^steps。
    """
    steps = list(range(1, 201))
    decays = {}
    for w in (0.5, 0.9, 0.99):
        decays[f"w{w}"] = [[n, float(w**n)] for n in steps]
    return {
        "id": chart_id or "grad-vanish-rnn",
        "steps": steps,
        "decays": decays,
        "milestones": {str(n): {f"w{w}": float(w**n) for w in (0.9, 0.99)} for n in (10, 50, 100)},
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把衰减系数 `w` 从 `0.9` 改成 `0.99`"""
EXPECT = """200 步后剩余梯度从约 1e-9 变成约 0.13，梯度消失被显著缓解"""
