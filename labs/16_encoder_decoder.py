"""
Lab 16: 编码器与解码器——GPT 为什么只用解码器

实验目标：
- 理解编码器和解码器的区别
- 理解双向注意力 vs 因果（单向）注意力
- 理解交叉注意力
- 知道不同模型用不同结构（GPT/BERT/T5）

用法：
    uv run python labs/16_encoder_decoder.py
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
    print("  Lab 16: 编码器与解码器")
    print("=" * 60)
    print()
    print("原始 Transformer 论文有编码器和解码器两部分。")
    print("但 GPT 只用解码器，BERT 只用编码器。为什么？")
    print()

    # [1] 编码器：双向注意力
    print("[1] 编码器——双向注意力，理解全文")
    print()
    print("  编码器中，每个位置可以看到所有位置（包括后面的词）。")
    print("  适合做理解类任务：分类、情感分析、命名实体识别。")
    print()
    seq_len = 6
    print("  编码器注意力模式（6个词，全部可见）：")
    for i in range(seq_len):
        row = "".join("●" for _ in range(seq_len))
        print(f"    位置{i}: {row}  (全部可见)")
    print()
    print("  代表模型：BERT、RoBERTa")
    print()

    # [2] 解码器：因果注意力
    print("[2] 解码器——因果（单向）注意力，逐词生成")
    print()
    print("  解码器中，每个位置只能看到自己和前面的词。")
    print("  适合做生成类任务：写文章、对话、代码生成。")
    print()
    print("  解码器注意力模式（因果掩码）：")
    mask = torch.triu(torch.ones(seq_len, seq_len), diagonal=1).bool()
    for i in range(seq_len):
        row = "".join("●" if not mask[i, j] else "○" for j in range(seq_len))
        print(f"    位置{i}: {row}  (●=可见, ○=被掩码)")
    print()
    print("  代表模型：GPT、LLaMA、Claude")
    print()

    # [3] 为什么 GPT 只用解码器
    print("[3] 为什么 GPT 只用解码器？")
    print()
    print("  GPT 的任务是「预测下一个词」，本质是生成任务。")
    print("  生成时必须从左到右，不能看到未来的词。")
    print("  所以只需要解码器的因果注意力。")
    print()
    print("  研究发现：解码器-only 在大规模预训练下效果最好。")
    print("  编码器-解码器结构（如T5）在某些翻译任务上有优势，")
    print("  但通用大模型领域，GPT 式的解码器-only 成为主流。")
    print()

    # [4] 交叉注意力
    print("[4] 交叉注意力——解码器如何关注编码器输出")
    print()
    print("  完整的编码器-解码器结构中：")
    print("  - 编码器处理输入（如源语言句子）")
    print("  - 解码器生成输出（如目标语言句子）")
    print("  - 解码器通过交叉注意力关注编码器的输出")
    print()
    print("  自注意力：Q、K、V 都来自同一个序列")
    print("  交叉注意力：Q 来自解码器，K、V 来自编码器")
    print()
    print("  翻译例子：")
    print("    编码器输入: 我喜欢苹果（中文）")
    print("    解码器生成: I like apples（英文）")
    print("    生成 like 时，交叉注意力关注「喜欢」")
    print()

    # [5] 三种结构对比
    print("[5] 三种结构对比")
    print()
    print(f"  {'模型':<12} {'结构':<16} {'注意力':<14} {'主要任务':<12}")
    print(f"  {'-'*12}-+-{'-'*16}-+-{'-'*14}-+-{'-'*12}")
    print(f"  {'BERT':<12} {'编码器-only':<16} {'双向':<14} {'理解/分类':<12}")
    print(f"  {'GPT':<12} {'解码器-only':<16} {'因果(单向)':<14} {'生成/对话':<12}")
    print(f"  {'T5':<12} {'编码器+解码器':<16} {'双向+因果+交叉':<14} {'翻译/摘要':<12}")
    print()

    # [6] 本项目的模型
    print("[6] 本项目的模型结构")
    print()
    print("  本项目实现的是 GPT 式的解码器-only Transformer：")
    print("  - 因果掩码（只能看到前面的词）")
    print("  - 多头自注意力")
    print("  - GELU 激活的 FFN")
    print("  - Pre-LayerNorm 结构")
    print("  - 旋转位置编码（RoPE）")
    print()
    print("  这和 GPT-2、GPT-3、LLaMA 的结构基本一致。")
    print()

    # [7] 从编码器-解码器到解码器-only
    print("[7] 历史演进")
    print()
    print("  2017: Transformer 论文（编码器+解码器，用于翻译）")
    print("  2018: BERT（编码器-only，理解任务）")
    print("  2018: GPT-1（解码器-only，生成任务）")
    print("  2019: GPT-2（更大的解码器-only）")
    print("  2020: GPT-3（175B参数，证明规模定律）")
    print("  2022: ChatGPT（GPT-3.5 + RLHF）")
    print("  2023: GPT-4、LLaMA、Claude（解码器-only 成为主流）")
    print()
    print("  趋势：解码器-only 在通用大模型领域胜出。")
    print()

    # 自检
    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print("  1. 编码器用双向注意力，适合理解任务")
    print("  2. 解码器用因果注意力，适合生成任务")
    print("  3. 交叉注意力让解码器关注编码器输出")
    print("  4. GPT 是解码器-only，因为生成任务需要因果掩码")
    print("  5. 本项目实现的是 GPT 式解码器-only Transformer")
    print()
    print("  💡 关键理解：")
    print("     - 结构选择取决于任务类型")
    print("     - 通用大模型 = 解码器-only + 大规模预训练")
    print("     - 理解了编码器/解码器，就理解了所有大模型的骨架")
    print()
    print("  🎉 恭喜！你已经学完了所有基础实验。")
    print("  👉 接下来可以跑 experiments/ 看性能对比，或者开始训练完整模型。")
    print()


if __name__ == "__main__":
    main()
