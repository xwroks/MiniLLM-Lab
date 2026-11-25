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

import torch
from _common import banner, configure_console_output, expect, key_points


def main():
    configure_console_output()
    torch.manual_seed(42)
    banner("Lab 16: 编码器与解码器")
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
    print("  在通用生成式大模型的规模化预训练里，decoder-only 更常见；")
    print("  编码器-解码器结构（如 T5）在翻译、摘要等序列到序列任务上仍有优势。")
    print("  所以 decoder-only 是常见选择，但不是唯一结构。")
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
    print(f"  {'-' * 12}-+-{'-' * 16}-+-{'-' * 14}-+-{'-' * 12}")
    print(f"  {'BERT':<12} {'编码器-only':<16} {'双向':<14} {'理解/分类':<12}")
    print(f"  {'GPT':<12} {'解码器-only':<16} {'因果(单向)':<14} {'生成/对话':<12}")
    print(f"  {'T5':<12} {'编码器+解码器':<16} {'双向+因果+交叉':<14} {'翻译/摘要':<12}")
    print()

    # [6] 本项目的模型
    print("[6] 本项目的模型结构")
    print()
    print("  本项目实现的是 GPT 式的解码器-only Transformer：")
    print("  - 因果掩码（只能看到前面的词）")
    print("  - 多头自注意力（GQA，共享 K/V 头）")
    print("  - SwiGLU 激活的 FFN")
    print("  - Pre-Norm + RMSNorm")
    print("  - 旋转位置编码（RoPE）")
    print()
    print("  它和 LLaMA、Qwen 一类现代 decoder-only 模型同属一个家族；")
    print("  GPT-2 用的是 LayerNorm / GELU / 可学习位置编码，细节并不相同。")
    print()

    # [7] 从编码器-解码器到解码器-only
    print("[7] 历史演进")
    print()
    print("  2017: Transformer 论文（编码器+解码器，用于翻译）")
    print("  2018: BERT（编码器-only，理解任务）")
    print("  2018: GPT-1（解码器-only，生成任务）")
    print("  2019: GPT-2（更大的解码器-only）")
    print("  2020: GPT-3（175B 参数，展示规模扩展带来的能力提升）")
    print("  2022: ChatGPT（GPT-3.5 + RLHF）")
    print("  2023: GPT-4、LLaMA、Claude（decoder-only 在通用生成式模型中更常见）")
    print()
    print("  趋势：decoder-only 在通用生成式大模型里更常见，但不是唯一选择。")
    print()

    # 自检
    expect(
        [
            "编码器用双向注意力，适合理解任务",
            "解码器用因果注意力，适合生成任务",
            "交叉注意力让解码器关注编码器输出",
            "GPT 是解码器-only，因为生成任务需要因果掩码",
            "本项目实现的是 GPT 式解码器-only Transformer",
        ]
    )
    key_points(
        [
            "结构选择取决于任务类型",
            "通用生成式大模型常用 decoder-only + 大规模预训练",
            "大多数大模型都能归入编码器/解码器这三种骨架",
        ]
    )
    print()
    print("  🎉 恭喜！你已经学完了所有基础实验。")
    print("  👉 接下来可以跑 experiments/ 看性能对比，或者开始训练完整模型。")
    print()


if __name__ == "__main__":
    main()


def chart_data() -> dict:
    """给教程图表用的数据：解码器的因果掩码矩阵。

    口径与正文 [2] 一致：同一个 ``torch.triu(..., diagonal=1)``，
    图上浮起来的那一层就是正文里打印的 ○（被掩码的位置）。
    """
    seq_len = 6
    mask = torch.triu(torch.ones(seq_len, seq_len), diagonal=1).bool()
    visible = []
    masked = []
    for i in range(seq_len):
        for j in range(seq_len):
            target = masked if bool(mask[i][j]) else visible
            target.append([i, j])
    # 编码器自注意力与交叉注意力没有遮蔽：每个位置都看得见全部 6 个位置。
    full = [[i, j] for i in range(seq_len) for j in range(seq_len)]
    return {
        "id": "attention-mask",
        "seq_len": seq_len,
        "visible": visible,
        "masked": masked,
        "full": full,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `seq_len` 从 `6` 改成 `10`"""
EXPECT = """双向/因果两种掩码都变宽，因果掩码的三角形更明显"""
