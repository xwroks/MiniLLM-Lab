"""
Lab 14: Transformer 拆解——大模型的骨架

实验目标：
- 理解 Transformer 的每个组件
- 看到位置编码、多头注意力、FFN、残差连接如何配合
- 理解一个 Transformer 层的完整计算流程
- 亲手核对每头维度、Q/K/V/Wo 投影参数量和单次前向耗时
- 知道 GPT 是解码器-only 的 Transformer

用法：
    uv run python labs/14_transformer.py
"""

import math
import time

import torch
import torch.nn as nn
import torch.nn.functional as F
from _common import (
    banner,
    check,
    configure_console_output,
    display_values,
    expect,
    key_points,
    next_step,
)


class MiniMHA(nn.Module):
    """最小多头自注意力：Q/K/V 投影 → 分头 → 因果注意力 → 拼接 → 输出投影。"""

    def __init__(self, d_model: int, n_heads: int):
        super().__init__()
        if d_model % n_heads != 0:
            raise ValueError(f"d_model={d_model} 必须能被 n_heads={n_heads} 整除")
        self.n_heads = n_heads
        self.head_dim = d_model // n_heads
        # 和 llm_lab/model/architecture.py 一致：投影层不带 bias
        self.q_proj = nn.Linear(d_model, d_model, bias=False)
        self.k_proj = nn.Linear(d_model, d_model, bias=False)
        self.v_proj = nn.Linear(d_model, d_model, bias=False)
        self.out_proj = nn.Linear(d_model, d_model, bias=False)

    def _split_heads(self, x: torch.Tensor) -> torch.Tensor:
        batch, seq_len, _ = x.shape
        return x.view(batch, seq_len, self.n_heads, self.head_dim).transpose(1, 2)

    def forward(self, x: torch.Tensor) -> torch.Tensor:
        q = self._split_heads(self.q_proj(x))
        k = self._split_heads(self.k_proj(x))
        v = self._split_heads(self.v_proj(x))
        attn = F.scaled_dot_product_attention(q, k, v, is_causal=True)
        batch, _, seq_len, _ = attn.shape
        merged = (
            attn.transpose(1, 2).contiguous().view(batch, seq_len, self.n_heads * self.head_dim)
        )
        return self.out_proj(merged)


class MiniTransformerLayer(nn.Module):
    """Pre-LN 结构：x = x + Attn(LN(x)); x = x + FFN(LN(x))。"""

    def __init__(self, d_model: int, n_heads: int, ffn_ratio: int = 4):
        super().__init__()
        self.norm1 = nn.LayerNorm(d_model)
        self.attn = MiniMHA(d_model, n_heads)
        self.norm2 = nn.LayerNorm(d_model)
        self.ffn = nn.Sequential(
            nn.Linear(d_model, d_model * ffn_ratio),
            nn.GELU(),
            nn.Linear(d_model * ffn_ratio, d_model),
        )

    def forward(self, x: torch.Tensor) -> torch.Tensor:
        x = x + self.attn(self.norm1(x))
        x = x + self.ffn(self.norm2(x))
        return x


def count_parameters(module: nn.Module) -> int:
    return sum(p.numel() for p in module.parameters())


def time_forward(module: nn.Module, x: torch.Tensor, repeats: int = 200) -> float:
    """返回单次前向的平均耗时（秒）；先 warmup 排除首次编译/分配开销。"""
    module.eval()
    with torch.no_grad():
        for _ in range(10):
            module(x)
        start = time.perf_counter()
        for _ in range(repeats):
            module(x)
    return (time.perf_counter() - start) / repeats


def main():
    configure_console_output()
    torch.manual_seed(0)
    banner("Lab 14: Transformer 拆解")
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
    # 标准正弦位置编码（原论文 base=10000）
    pe = torch.zeros(seq_len, d_model)
    position = torch.arange(0, seq_len).unsqueeze(1).float()
    div_term = torch.exp(torch.arange(0, d_model, 2).float() * (-math.log(10000.0) / d_model))
    pe[:, 0::2] = torch.sin(position * div_term)
    pe[:, 1::2] = torch.cos(position * div_term)
    print(f"  序列长度: {seq_len}, 向量维度: {d_model}")
    print(f"  位置编码形状: {pe.shape}")
    print(f"  第0个位置前5维: {display_values(pe[0, :5].tolist(), 4)}")
    print(f"  第3个位置前5维: {display_values(pe[3, :5].tolist(), 4)}")
    print()
    print("  每个位置有独特的编码，模型能区分第1个词和第5个词。")
    print("  （实际大模型用 RoPE 旋转位置编码，效果更好）")
    print()

    # [3] 多头自注意力
    print("[3] 多头自注意力——每个头关注不同的关系")
    print()
    n_heads = 4
    attn = MiniMHA(d_model, n_heads)
    head_dim = attn.head_dim
    print(f"  向量维度 {d_model} = {n_heads}头 × {head_dim}维/头")
    print()
    x = torch.randn(batch, seq_len, d_model)
    with torch.no_grad():
        attn_out = attn(x)
    print(f"  输入形状 (batch, seq, d_model): {tuple(x.shape)}")
    print(f"  输出形状: {tuple(attn_out.shape)}（和输入完全一致）")
    print()
    print("  四个投影矩阵（无 bias）的参数量：")
    print(f"    Q 投影  d_model×d_model = {d_model}×{d_model} = {count_parameters(attn.q_proj):,}")
    print(f"    K 投影  d_model×d_model = {d_model}×{d_model} = {count_parameters(attn.k_proj):,}")
    print(f"    V 投影  d_model×d_model = {d_model}×{d_model} = {count_parameters(attn.v_proj):,}")
    print(
        f"    Wo 投影 d_model×d_model = {d_model}×{d_model} = {count_parameters(attn.out_proj):,}"
    )
    print(f"    合计: {count_parameters(attn):,}")
    print()
    print("  注意：Q/K/V/Wo 的参数量只跟 d_model 有关，和 head 数无关。")
    print("  n_heads 改变的是「怎么切分维度」，不是总参数量：")
    print(
        "  把 n_heads 从 4 改成 8，head_dim 会从 8 降到 4，投影参数合计仍是",
        f"{count_parameters(attn):,}。",
    )
    print()
    print(
        f"  单次前向耗时: {time_forward(attn, x) * 1000:.3f} ms"
        f"（batch={batch}, seq={seq_len}, 重复200次取平均）"
    )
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
    layer = MiniTransformerLayer(d_model, n_heads)
    ffn = layer.ffn
    out = ffn(x)
    print(f"  输入形状: {x.shape}")
    print(f"  FFN输出形状: {out.shape}（形状不变，内容变了）")
    print(f"  FFN 参数量: {count_parameters(ffn):,}")
    print()
    print("  FFN 是 Transformer 中参数量最大的部分（约占2/3）。")
    print("  （真实模型常用 SwiGLU：gate/up/down 三个投影，本项目也是这样）")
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
    layer_out = layer(x)
    print(f"  完整层前向: {tuple(x.shape)} → {tuple(layer_out.shape)}")
    print()
    attn_params = count_parameters(layer.attn)
    ffn_params = count_parameters(layer.ffn)
    norm_params = count_parameters(layer.norm1) + count_parameters(layer.norm2)
    layer_params = count_parameters(layer)
    print(f"  多头注意力(Q/K/V/Wo): {attn_params:,}（{attn_params / layer_params:.1%}）")
    print(f"  FFN(升维+降维):       {ffn_params:,}（{ffn_params / layer_params:.1%}）")
    print(f"  LayerNorm ×2:        {norm_params:,}（{norm_params / layer_params:.1%}）")
    print(f"  单层合计:            {layer_params:,}（100.0%）")
    print()
    print(
        "  核对公式（权重部分；每个 Linear 还有 bias：4d_model² 是纯权重，实际多为 +5×d_model）："
    )
    print(f"    注意力 权重 4×d_model² = 4×{d_model}² = {4 * d_model * d_model:,}")
    print(f"    FFN    权重 2×d_model×4d_model = 8×{d_model}² = {8 * d_model * d_model:,}")
    print(
        f"    实际 FFN  {ffn_params:,}（= {8 * d_model * d_model:,} 权重 + {ffn_params - 8 * d_model * d_model:,} bias）"
    )
    print(
        f"    实际注意力 {attn_params:,}（本 lab 的 Q/K/V/Wo 用 bias=False，所以与权重公式完全相等）"
    )
    print()
    # 上面的公式直接与真实参数量核对：Q/K/V/Wo 无 bias，FFN 的两个 Linear 有 bias
    check(
        attn_params == 4 * d_model * d_model,
        "注意力参数量 = 4×d_model²（Q/K/V/Wo 各一个方阵，无 bias）",
    )
    check(
        ffn_params == 8 * d_model * d_model + 5 * d_model,
        "FFN 参数量 = 8×d_model²（权重） + 5×d_model（两个 Linear 的 bias）",
    )
    check(
        layer_params == attn_params + ffn_params + norm_params,
        "单层合计 = 注意力 + FFN + 两个 LayerNorm，没有漏项",
    )
    check(
        tuple(layer_out.shape) == tuple(x.shape), "Transformer 层输出形状与输入完全一致（可堆叠）"
    )
    print(
        f"  单层单次前向耗时: {time_forward(layer, x) * 1000:.3f} ms"
        f"（batch={batch}, seq={seq_len}）"
    )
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
    print(f"  LM Head: {d_model} → {vocab_size}（词表大小），参数量 {count_parameters(lm_head):,}")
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
    expect(
        [
            "Transformer = 词向量+位置编码 → N层 → LM Head",
            "每层 = 多头注意力 + FFN，都有残差和LayerNorm",
            "多头注意力从多个角度理解词之间的关系",
            "FFN 是参数量最大的部分，做非线性变换",
            "GPT 用因果掩码，只能看到前面的词",
            "n_heads 只改变每头维度，不改变投影总参数量",
        ]
    )
    key_points(
        [
            "Transformer 的设计非常简洁优雅",
            "每层结构相同，可以任意堆叠",
            "本项目的模型就是这样的结构",
        ]
    )
    print()
    next_step("跑 labs/15_tokenizer.py，看看文本怎么变成数字")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `n_heads` 从 `4` 改成 `8`"""
EXPECT = """head_dim 8→4，Q/K/V/Wo 投影总参数不变"""
