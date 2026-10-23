"""
Lab 14: Transformer 拆解——大模型的骨架

实验目标：
- 理解 Transformer 的每个组件
- 看到位置编码、多头注意力、FFN、残差连接如何配合
- 理解一个 Transformer 层的完整计算流程
- 知道 GPT 是解码器-only 的 Transformer

用法：
    uv run python labs/14_transformer.py
"""

import sys
from pathlib import Path

import torch
import torch.nn as nn

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.output import configure_console_output


def main():
    configure_console_output()
    print("=" * 60)
    print("  Lab 14: Transformer 拆解")
    print("=" * 60)
    print()
    print("GPT、Claude、LLaMA 都是 Transformer。")
    print("把 Transformer 拆开，你会发现它就是几个组件的堆叠。")
    print()

    # [1] Transformer 的整体结构
    print("[1] Transformer 的整体结构")
    print()
    print("  输入文本 → Token化 → 词向量 + 位置编码")
    print("    → ×N 个 Transformer 层（每层：注意力 + FFN）")
    print("    → 输出层（LM Head）→ 预测下一个词")
    print()
    print("  关键：每个 Transformer 层结构完全相同，参数不同。")
    print("  12层小模型 / 32层中等模型 / 96层大模型")
    print()

    # [2] 位置编码
    print("[2] 位置编码——让模型知道词的顺序")
    print()
    print("  注意力机制本身不关心顺序（打乱词序结果一样）。")
    print("  所以要给每个位置加一个位置编码向量。")
    print()
    batch, seq_len, d_model = 1, 6, 32
    # 简单的正弦位置编码
    pe = torch.zeros(seq_len, d_model)
    position = torch.arange(0, seq_len).unsqueeze(1).float()
    div_term = torch.exp(torch.arange(0, d_model, 2).float() * (-3.5 / d_model))
    pe[:, 0::2] = torch.sin(position * div_term)
    pe[:, 1::2] = torch.cos(position * div_term)
    print(f"  序列长度: {seq_len}, 向量维度: {d_model}")
    print(f"  位置编码形状: {pe.shape}")
    print(f"  第0个位置前5维: {pe[0, :5].tolist()}")
    print(f"  第3个位置前5维: {pe[3, :5].tolist()}")
    print()
    print("  每个位置有独特的编码，模型能区分第1个词和第5个词。")
    print("  （实际大模型用 RoPE 旋转位置编码，效果更好）")
    print()

    # [3] 多头自注意力
    print("[3] 多头自注意力——每个头关注不同的关系")
    print()
    n_heads = 4
    head_dim = d_model // n_heads
    print(f"  向量维度 {d_model} = {n_heads}头 × {head_dim}维/头")
    print()
    print("  每个头独立做注意力：")
    print("  - 头1可能关注主谓关系")
    print("  - 头2可能关注指代关系")
    print("  - 头3可能关注位置邻近")
    print("  - 头4可能关注其他模式")
    print()
    print("  多头 = 从多个角度同时理解句子，然后拼接起来。")
    print()

    # [4] 前馈网络 FFN
    print("[4] 前馈网络（FFN）——每个位置独立的非线性变换")
    print()
    print("  注意力负责词与词之间的信息交换。")
    print("  FFN 负责对每个词的向量做非线性变换。")
    print()
    print("  FFN 结构：线性 → 激活 → 线性")
    print("  通常中间维度是输入的4倍：32 → 128 → 32")
    print()
    ffn = nn.Sequential(
        nn.Linear(d_model, d_model * 4),
        nn.GELU(),
        nn.Linear(d_model * 4, d_model),
    )
    x = torch.randn(batch, seq_len, d_model)
    out = ffn(x)
    print(f"  输入形状: {x.shape}")
    print(f"  FFN输出形状: {out.shape}（形状不变，内容变了）")
    print()
    print("  FFN 是 Transformer 中参数量最大的部分（约占2/3）。")
    print()

    # [5] 残差连接和 LayerNorm
    print("[5] 残差连接 + LayerNorm——让深层网络能训练")
    print()
    print("  残差连接：输出 = 输入 + 子层输出")
    print("  梯度可以直接通过残差连接回传，不会消失。")
    print()
    print("  LayerNorm：对每个样本的特征维度做归一化")
    print("  让数值稳定，训练更快。")
    print()
    print("  Pre-LN 结构（GPT用）：")
    print("    x = x + Attention(LayerNorm(x))")
    print("    x = x + FFN(LayerNorm(x))")
    print()

    # [6] 一个完整的 Transformer 层
    print("[6] 一个完整的 Transformer 层")
    print()
    print("  输入 x")
    print("    → LayerNorm → 多头注意力 → 残差加回")
    print("    → LayerNorm → FFN → 残差加回")
    print("    → 输出（形状和输入完全一样）")
    print()
    print("  因为输入输出形状相同，所以可以堆叠很多层！")
    print()

    # [7] 输出层 LM Head
    print("[7] 输出层——预测下一个词")
    print()
    vocab_size = 1000
    lm_head = nn.Linear(d_model, vocab_size, bias=False)
    hidden = torch.randn(batch, seq_len, d_model)
    logits = lm_head(hidden)
    print(f"  隐藏层形状: {hidden.shape}")
    print(f"  LM Head: {d_model} → {vocab_size}（词表大小）")
    print(f"  输出 logits 形状: {logits.shape}")
    print(f"  每个位置输出 {vocab_size} 个分数，Softmax后就是每个词的概率")
    print()

    # [8] GPT 是解码器-only
    print("[8] GPT 是解码器-only 的 Transformer")
    print()
    print("  原始 Transformer 有编码器和解码器两部分。")
    print("  GPT 只用了解码器部分，加了因果掩码：")
    print("  - 每个位置只能看到自己和前面的词")
    print("  - 不能看到后面的词（否则就是作弊）")
    print()
    print("  因果掩码示例（6个词）：")
    mask = torch.triu(torch.ones(seq_len, seq_len), diagonal=1).bool()
    for i in range(seq_len):
        row = "".join("●" if not mask[i, j] else "○" for j in range(seq_len))
        print(f"    位置{i}: {row}  (●=可见, ○=被掩码)")
    print()
    print("  这就是为什么 GPT 是从左到右一个词一个词生成的。")
    print()

    # 自检
    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print("  1. Transformer = 词向量+位置编码 → N层 → LM Head")
    print("  2. 每层 = 多头注意力 + FFN，都有残差和LayerNorm")
    print("  3. 多头注意力从多个角度理解词之间的关系")
    print("  4. FFN 是参数量最大的部分，做非线性变换")
    print("  5. GPT 用因果掩码，只能看到前面的词")
    print()
    print("  💡 关键理解：")
    print("     - Transformer 的设计非常简洁优雅")
    print("     - 每层结构相同，可以任意堆叠")
    print("     - 本项目的模型就是这样的结构")
    print()
    print("  👉 下一步：跑 labs/15_tokenizer.py，看看文本怎么变成数字")
    print()


if __name__ == "__main__":
    main()
