"""
教学版 Transformer 模型架构

这个文件把大语言模型的每一层都拆开了，每一行都有中文注释。
目标：让零基础的学生也能看懂"大模型内部到底长什么样"。

架构概览（从输入到输出）：
1. Token Embedding：把 token id 变成向量
2. 多层 Transformer Block：
   - RMSNorm：归一化
   - Self-Attention：注意力机制（GQA）
   - SwiGLU FeedForward：前馈神经网络
3. 最终 RMSNorm
4. LM Head：把向量变回 token 概率
"""

import math
from dataclasses import dataclass

import torch
import torch.nn.functional as F
from torch import nn


# ============================================
# 配置类
# ============================================
@dataclass
class LLMConfig:
    """模型配置——所有超参数都在这里"""

    hidden_size: int = 512  # 隐藏层维度（每个 token 用多少维向量表示）
    num_layers: int = 8  # Transformer Block 的层数
    num_heads: int = 8  # 注意力头的数量
    num_kv_heads: int = 4  # KV 头的数量（GQA 用，比 num_heads 少）
    vocab_size: int = 6400  # 词表大小（有多少个不同的 token）
    max_seq_len: int = 512  # 最大序列长度
    rms_norm_eps: float = 1e-6  # RMSNorm 的 epsilon
    rope_theta: float = 1e6  # RoPE 的 base 频率

    @property
    def head_dim(self) -> int:
        """每个注意力头的维度 = hidden_size / num_heads"""
        return self.hidden_size // self.num_heads

    @property
    def intermediate_size(self) -> int:
        """FFN 中间层维度（SwiGLU 用，约 hidden_size * 8/3）"""
        return int(self.hidden_size * 8 / 3)


# ============================================
# 第 1 层：RMSNorm（均方根归一化）
# ============================================
class RMSNorm(nn.Module):
    """
    RMSNorm —— 均方根归一化

    作用：把向量的"大小"归一化，让训练更稳定。
    原理：把每个向量除以它的均方根，再乘以一个可学习的缩放参数。

    为什么不用 LayerNorm？因为 RMSNorm 更简单更快，效果差不多。
    现代大模型（LLaMA、Qwen 等）都用 RMSNorm。
    """

    def __init__(self, dim: int, eps: float = 1e-6):
        super().__init__()
        self.eps = eps
        # 可学习的缩放参数（初始化为 1）
        self.weight = nn.Parameter(torch.ones(dim))

    def forward(self, x: torch.Tensor) -> torch.Tensor:
        # 先转成 float32 计算，提高精度
        # 计算均方根：sqrt(mean(x^2))
        rms = x.float().pow(2).mean(dim=-1, keepdim=True).sqrt()
        # 归一化：x / rms
        x_normed = x.float() / (rms + self.eps)
        # 乘以可学习的缩放参数，再转回原来的 dtype
        return self.weight * x_normed.to(x.dtype)


# ============================================
# 第 2 层：RoPE（旋转位置编码）
# ============================================
def precompute_rope_freqs(dim: int, max_seq_len: int, theta: float = 1e6):
    """
    预计算 RoPE（旋转位置编码）的频率表

    作用：让模型知道"每个词在第几个位置"。
    原理：把向量的每一对维度看成一个复数，根据位置旋转一个角度。
          位置越靠后，旋转角度越大。

    为什么用 RoPE 而不是直接加位置向量？
    - RoPE 可以让模型更好地理解相对位置关系
    - 可以外推到比训练时更长的序列长度
    """
    # 计算每个维度对的频率
    # 公式：freq_i = 1 / (theta^(2i/dim))
    freqs = 1.0 / (theta ** (torch.arange(0, dim, 2).float() / dim))

    # 生成所有位置（0, 1, 2, ..., max_seq_len-1）
    positions = torch.arange(max_seq_len).float()

    # 计算外积：positions × freqs
    # shape: (max_seq_len, dim/2)
    freqs = torch.outer(positions, freqs)

    # 转成 cos 和 sin（用于旋转）
    # shape: (max_seq_len, dim)
    freqs_cos = torch.cos(freqs)
    freqs_sin = torch.sin(freqs)

    return freqs_cos, freqs_sin


def apply_rope(x: torch.Tensor, cos: torch.Tensor, sin: torch.Tensor) -> torch.Tensor:
    """
    把 RoPE 应用到查询或键向量上

    原理：把向量的前一半和后一半看成复数的实部和虚部，然后旋转。

    参数：
        x: shape (batch, seq_len, num_heads, head_dim)
        cos: shape (seq_len, head_dim // 2)
        sin: shape (seq_len, head_dim // 2)
    """
    # 把 cos/sin 扩展维度，以便和 x 正确广播
    # cos: (seq_len, head_dim//2) -> (1, seq_len, 1, head_dim//2)
    cos = cos.unsqueeze(0).unsqueeze(2)
    sin = sin.unsqueeze(0).unsqueeze(2)

    # 把向量分成前一半和后一半
    x1 = x[..., : x.shape[-1] // 2]  # 前一半
    x2 = x[..., x.shape[-1] // 2 :]  # 后一半

    # 旋转：(x1 + i*x2) * (cos + i*sin)
    # 实部 = x1*cos - x2*sin
    # 虚部 = x1*sin + x2*cos
    rotated_x1 = x1 * cos - x2 * sin
    rotated_x2 = x1 * sin + x2 * cos

    # 拼回去
    return torch.cat([rotated_x1, rotated_x2], dim=-1)


# ============================================
# 第 3 层：Self-Attention（自注意力机制）
# ============================================
# 检测当前 PyTorch 的 SDPA 是否原生支持 GQA（enable_gqa，PyTorch 2.5+）。
# 原生支持时直接把较少的 KV 头交给算子，完全不复制 KV，最省显存；
# 不支持时用 expand 把 KV 头"广播"开（不真正复制数据）。
_SDPA_GQA_NATIVE: bool | None = None


def _sdpa_supports_gqa() -> bool:
    """惰性探测 F.scaled_dot_product_attention 是否支持 enable_gqa 参数"""
    global _SDPA_GQA_NATIVE
    if _SDPA_GQA_NATIVE is not None:
        return _SDPA_GQA_NATIVE
    try:
        q = torch.zeros(1, 4, 2, 8)
        k = torch.zeros(1, 2, 2, 8)
        v = torch.zeros(1, 2, 2, 8)
        F.scaled_dot_product_attention(q, k, v, is_causal=False, enable_gqa=True)
        _SDPA_GQA_NATIVE = True
    except TypeError:
        _SDPA_GQA_NATIVE = False
    except Exception:
        _SDPA_GQA_NATIVE = False
    return _SDPA_GQA_NATIVE


def manual_self_attention(q: torch.Tensor, k: torch.Tensor, v: torch.Tensor) -> torch.Tensor:
    """
    【教学版】手写的自注意力计算，一步步展示原理。

    输入 shape 均为 (batch, num_heads, seq_len, head_dim)。
    这是 labs/13_attention.py 所演示的过程，模型默认不用它（太慢、太费显存），
    模型用的是下面的 flash_self_attention，但两者数学上等价。

    步骤：Q@K^T / √d → 因果掩码 → softmax → 乘 V
    """
    batch, num_heads, seq_len, head_dim = q.shape

    # 注意力分数矩阵：(batch, heads, seq, seq)
    # —— 注意这个 seq×seq 矩阵正是最费显存的地方，Flash Attention 会避免物化它
    scores = torch.matmul(q, k.transpose(-2, -1)) / math.sqrt(head_dim)

    # 因果掩码：位置 i 不能看到位置 i 之后的词
    causal_mask = torch.triu(
        torch.ones(seq_len, seq_len, device=q.device, dtype=torch.bool), diagonal=1
    )
    scores = scores.masked_fill(causal_mask.unsqueeze(0).unsqueeze(0), float("-inf"))

    # softmax 归一化（转 fp32 算更稳，再转回原 dtype）
    attn_weights = F.softmax(scores.float(), dim=-1).to(q.dtype)

    # 加权求和 Value
    return torch.matmul(attn_weights, v)


def flash_self_attention(
    q: torch.Tensor,
    k: torch.Tensor,
    v: torch.Tensor,
    num_heads: int,
    num_kv_heads: int,
    is_causal: bool,
) -> torch.Tensor:
    """
    【高性能版】用 PyTorch 内置的 SDPA 计算注意力。

    SDPA（Scaled Dot Product Attention）会根据硬件自动选择最快的后端：
    - GPU 上优先 Flash Attention / Memory-Efficient Attention
    - 它们不会把 seq×seq 的注意力分数矩阵完整存到显存，从而又快又省显存

    GQA（KV 头比 Q 头少）的处理：
    - 若 PyTorch 支持 enable_gqa，直接交给算子，零拷贝
    - 否则退回到"展开 KV 头"：注意这一步会**真实复制**一份 K/V
      （expand 出来的是 stride=0 的视图，再 reshape 会物化），
      也就是说回退路径拿不到 GQA 省显存的好处，显存会翻倍。
      新版 PyTorch 都走原生 enable_gqa，这条回退只是兜底。
    """
    batch = q.shape[0]
    kv_len = k.shape[2]

    if num_kv_heads != num_heads:
        if _sdpa_supports_gqa():
            # 原生 GQA：k/v 保持 (batch, num_kv_heads, seq, head_dim)，算子内部处理
            return F.scaled_dot_product_attention(q, k, v, is_causal=is_causal, enable_gqa=True)
        # 回退：展开 KV 头。先插入一个复制维度再展开成 num_heads。
        # reshape 会把 stride=0 的 expand 视图物化成真实副本（不是零拷贝）。
        n_rep = num_heads // num_kv_heads
        k = (
            k[:, :, None, :, :]
            .expand(batch, num_kv_heads, n_rep, kv_len, k.shape[-1])
            .reshape(batch, num_heads, kv_len, k.shape[-1])
        )
        v = (
            v[:, :, None, :, :]
            .expand(batch, num_kv_heads, n_rep, kv_len, v.shape[-1])
            .reshape(batch, num_heads, kv_len, v.shape[-1])
        )

    return F.scaled_dot_product_attention(q, k, v, is_causal=is_causal)


class Attention(nn.Module):
    """
    自注意力机制（Self-Attention）

    作用：让模型在处理每个词的时候，能"关注"句子里其他相关的词。
    比如处理"它"的时候，模型知道"它"指的是前面的"猫"。

    这里用的是 GQA（Grouped Query Attention）：
    - Query 头的数量 = num_heads
    - Key/Value 头的数量 = num_kv_heads（比 query 少）
    - 这样可以减少 KV cache 的显存占用，是现代大模型的标配。

    性能优化：
    - 注意力计算用 SDPA/Flash Attention（见 flash_self_attention）
    - 支持 KV cache（推理生成时复用历史的 K/V，速度提升数倍）
    """

    def __init__(self, config: LLMConfig):
        super().__init__()
        self.num_heads = config.num_heads
        self.num_kv_heads = config.num_kv_heads
        self.head_dim = config.head_dim

        # Query 投影：把输入向量变成 Query
        self.q_proj = nn.Linear(config.hidden_size, self.num_heads * self.head_dim, bias=False)

        # Key 投影（注意：num_kv_heads 比 num_heads 少）
        self.k_proj = nn.Linear(config.hidden_size, self.num_kv_heads * self.head_dim, bias=False)

        # Value 投影
        self.v_proj = nn.Linear(config.hidden_size, self.num_kv_heads * self.head_dim, bias=False)

        # 输出投影
        self.o_proj = nn.Linear(self.num_heads * self.head_dim, config.hidden_size, bias=False)

    def forward(
        self,
        x: torch.Tensor,
        freqs_cos: torch.Tensor,
        freqs_sin: torch.Tensor,
        past_kv: tuple | None = None,
    ) -> tuple:
        """
        前向传播

        参数：
            x: 输入向量，shape (batch, q_len, hidden_size)
            freqs_cos/freqs_sin: 当前 token 位置对应的 RoPE 频率（q_len 长度）
            past_kv: 缓存的历史 (key, value)，推理生成时传入；训练时为 None

        返回：
            (output, new_kv)
            - output: shape (batch, q_len, hidden_size)
            - new_kv: 拼接历史后的 (key, value)，用于 KV cache；训练时不收集
        """
        batch_size, q_len, _ = x.shape

        # 第 1 步：投影出 Q, K, V
        q = self.q_proj(x).view(batch_size, q_len, self.num_heads, self.head_dim)
        k = self.k_proj(x).view(batch_size, q_len, self.num_kv_heads, self.head_dim)
        v = self.v_proj(x).view(batch_size, q_len, self.num_kv_heads, self.head_dim)

        # 第 2 步：应用 RoPE（位置编码）
        q = apply_rope(q, freqs_cos, freqs_sin)
        k = apply_rope(k, freqs_cos, freqs_sin)

        # 第 3 步：转成 (batch, heads, seq, head_dim)
        q = q.transpose(1, 2)
        k = k.transpose(1, 2)
        v = v.transpose(1, 2)

        # 第 4 步：拼接 KV cache（推理生成时，把历史的 K/V 接在前面）
        if past_kv is not None:
            past_k, past_v = past_kv
            k = torch.cat([past_k, k], dim=2)
            v = torch.cat([past_v, v], dim=2)
        new_kv = (k, v)

        # 第 5 步：注意力计算
        # - 一次处理多个 token（训练 / 首次预填充）：需要因果掩码 is_causal=True
        # - 只处理 1 个新 token（增量生成）：它本就该看到全部历史，无需掩码
        is_causal = q_len > 1
        attn_output = flash_self_attention(q, k, v, self.num_heads, self.num_kv_heads, is_causal)

        # 第 6 步：多头拼回 (batch, q_len, hidden)
        attn_output = attn_output.transpose(1, 2).contiguous().view(batch_size, q_len, -1)

        # 第 7 步：输出投影
        return self.o_proj(attn_output), new_kv


# ============================================
# 第 4 层：FeedForward（前馈神经网络）—— SwiGLU
# ============================================
class FeedForward(nn.Module):
    """
    前馈神经网络（FeedForward Network, FFN）

    作用：在注意力之后，对每个位置的向量做一次"加工"。
    注意力负责"看其他词"，FFN 负责"想自己的事"。

    这里用的是 SwiGLU 激活函数，是现代大模型的标配。
    公式：down_proj(silu(gate_proj(x)) * up_proj(x))
    """

    def __init__(self, config: LLMConfig):
        super().__init__()
        self.intermediate_size = config.intermediate_size

        # gate 投影
        self.gate_proj = nn.Linear(config.hidden_size, self.intermediate_size, bias=False)

        # up 投影
        self.up_proj = nn.Linear(config.hidden_size, self.intermediate_size, bias=False)

        # down 投影
        self.down_proj = nn.Linear(self.intermediate_size, config.hidden_size, bias=False)

    def forward(self, x: torch.Tensor) -> torch.Tensor:
        # SwiGLU: silu(gate) * up，然后 down
        # silu(x) = x * sigmoid(x)，是一个平滑的激活函数
        return self.down_proj(F.silu(self.gate_proj(x)) * self.up_proj(x))


# ============================================
# 第 5 层：Transformer Block
# ============================================
class TransformerBlock(nn.Module):
    """
    Transformer Block —— 一个完整的 Transformer 层

    结构：
    1. RMSNorm -> Self-Attention -> 残差连接
    2. RMSNorm -> FeedForward -> 残差连接

    残差连接（residual connection）：
    把输入直接加到输出上，即 output = x + sublayer(norm(x))
    这样可以让梯度更好地传播，训练更深的模型。
    """

    def __init__(self, config: LLMConfig):
        super().__init__()
        # 注意力前的 RMSNorm
        self.attn_norm = RMSNorm(config.hidden_size, config.rms_norm_eps)
        # 自注意力
        self.attn = Attention(config)

        # FFN 前的 RMSNorm
        self.ffn_norm = RMSNorm(config.hidden_size, config.rms_norm_eps)
        # 前馈网络
        self.ffn = FeedForward(config)

    def forward(
        self,
        x: torch.Tensor,
        freqs_cos: torch.Tensor,
        freqs_sin: torch.Tensor,
        past_kv: tuple | None = None,
    ) -> tuple:
        # 第 1 部分：注意力 + 残差
        # x = x + Attention(RMSNorm(x))
        attn_out, new_kv = self.attn(self.attn_norm(x), freqs_cos, freqs_sin, past_kv)
        x = x + attn_out

        # 第 2 部分：FFN + 残差
        # x = x + FFN(RMSNorm(x))
        x = x + self.ffn(self.ffn_norm(x))

        return x, new_kv


# ============================================
# 完整模型：LLMForCausalLM
# ============================================
class LLMForCausalLM(nn.Module):
    """
    完整的因果语言模型（Causal Language Model）

    从输入 token id 到输出下一个 token 的概率。

    流程：
    1. Token Embedding：把 token id 变成向量
    2. N 层 Transformer Block：每层做注意力 + FFN
    3. 最终 RMSNorm
    4. LM Head：把向量变成词表大小的 logits（概率）
    """

    def __init__(self, config: LLMConfig):
        super().__init__()
        self.config = config

        # Token Embedding：词表大小 × 隐藏维度
        # 每个 token id 对应一个向量
        self.embed_tokens = nn.Embedding(config.vocab_size, config.hidden_size)

        # N 层 Transformer Block
        self.layers = nn.ModuleList([TransformerBlock(config) for _ in range(config.num_layers)])

        # 最终的 RMSNorm
        self.norm = RMSNorm(config.hidden_size, config.rms_norm_eps)

        # LM Head：把隐藏向量变成词表大小的 logits
        # 注意：这里和 embed_tokens 共享权重（weight tying），减少参数量
        self.lm_head = nn.Linear(config.hidden_size, config.vocab_size, bias=False)
        self.lm_head.weight = self.embed_tokens.weight  # 共享权重

        # 预计算 RoPE 的频率表
        freqs_cos, freqs_sin = precompute_rope_freqs(
            dim=config.head_dim,
            max_seq_len=config.max_seq_len,
            theta=config.rope_theta,
        )
        # 注册为 buffer（不参与训练，但会随模型一起保存/移动）
        self.register_buffer("freqs_cos", freqs_cos, persistent=False)
        self.register_buffer("freqs_sin", freqs_sin, persistent=False)

        # 梯度检查点开关（默认关闭，由训练脚本按显存情况开启）
        self.gradient_checkpointing = False

        # 初始化权重
        self.apply(self._init_weights)

    def gradient_checkpointing_enable(self):
        """
        开启梯度检查点（Gradient Checkpointing）。

        原理：前向时不保存每层的中间激活，反向传播时重新前向计算它们。
        效果：激活值显存大幅下降（约 60-70%），代价是训练慢约 15-25%。
        适合显存紧张时使用；显存充裕时关闭以获得最快速度。
        """
        self.gradient_checkpointing = True

    def gradient_checkpointing_disable(self):
        """关闭梯度检查点"""
        self.gradient_checkpointing = False

    def _init_weights(self, module):
        """初始化模型权重"""
        if isinstance(module, nn.Linear):
            torch.nn.init.normal_(module.weight, mean=0.0, std=0.02)
            if module.bias is not None:
                torch.nn.init.zeros_(module.bias)
        elif isinstance(module, nn.Embedding):
            torch.nn.init.normal_(module.weight, mean=0.0, std=0.02)

    def forward(
        self,
        input_ids: torch.Tensor,
        labels: torch.Tensor | None = None,
        past_key_values: list | None = None,
        use_cache: bool = False,
    ) -> dict:
        """
        前向传播

        参数：
            input_ids: token id 序列，shape (batch, q_len)
            labels: 目标 token id（计算 loss 用），-100 表示忽略
            past_key_values: 推理 KV cache，每层一个 (k, v)；训练时为 None
            use_cache: 是否返回更新后的 KV cache（推理生成时为 True）

        返回：
            dict：logits、loss、past_key_values（use_cache=True 时）
        """
        # 第 1 步：Token Embedding
        x = self.embed_tokens(input_ids)

        batch_size, q_len, _ = x.shape

        # 计算当前输入在序列中的起始位置（增量生成时 = 已缓存的历史长度）
        if past_key_values is not None and len(past_key_values) > 0:
            past_len = past_key_values[0][0].shape[2]
        else:
            past_len = 0

        # 取当前 token 对应位置的 RoPE 频率（增量时从 past_len 开始，保证位置正确）
        freqs_cos = self.freqs_cos[past_len : past_len + q_len]
        freqs_sin = self.freqs_sin[past_len : past_len + q_len]

        # 第 2 步：通过 N 层 Transformer Block
        new_past = [] if use_cache else None

        for layer_idx, layer in enumerate(self.layers):
            past_kv = past_key_values[layer_idx] if past_key_values is not None else None

            # 训练 + 开启梯度检查点：不保存中间激活，反向时重算（省显存）
            # 注意：梯度检查点与 KV cache 互斥，推理生成时不走这里
            if self.gradient_checkpointing and self.training and not use_cache:
                # 【关键】用工厂函数为"每一层"创建独立闭包，立即绑定当前这层 current_layer。
                # 不能在 for 循环里直接 def 一个引用循环变量 layer 的函数：checkpoint 的
                # 反向重算发生在"整个循环跑完之后"，那时普通闭包里的 layer 已全部指向最后
                # 一层，会导致前面各层都用最后一层的权重重算、梯度静默出错（前向看不出来）。
                def _make_run_block(current_layer):
                    def _run_block(hidden, _fc, _fs):
                        out, _ = current_layer(hidden, _fc, _fs, None)
                        return out

                    return _run_block

                x = torch.utils.checkpoint.checkpoint(
                    _make_run_block(layer),
                    x,
                    freqs_cos,
                    freqs_sin,
                    use_reentrant=False,
                )
            else:
                x, new_kv = layer(x, freqs_cos, freqs_sin, past_kv)
                if use_cache:
                    new_past.append(new_kv)

        # 第 3 步：最终 RMSNorm
        x = self.norm(x)

        # 第 4 步：LM Head，得到 logits
        logits = self.lm_head(x)

        # 第 5 步：计算 loss（如果传了 labels）
        loss = None
        if labels is not None:
            shift_logits = logits[..., :-1, :].contiguous()
            shift_labels = labels[..., 1:].contiguous()
            loss = F.cross_entropy(
                shift_logits.view(-1, shift_logits.size(-1)),
                shift_labels.view(-1),
                ignore_index=-100,
            )

        result = {"logits": logits, "loss": loss}
        if use_cache:
            result["past_key_values"] = new_past
        return result


# ============================================
# 生成函数（文本生成）
# ============================================
def _sample_next_token(
    logits: torch.Tensor,
    temperature: float,
    top_p: float,
    generator: torch.Generator | None = None,
) -> torch.Tensor:
    """
    根据最后一个位置的 logits 采样下一个 token。

    temperature：温度。越高越随机、越有创造力；越低越确定。
    top_p：核采样，只从累积概率前 p 的 token 里挑，去掉长尾的离谱 token。

    generator：可选的局部随机源。传它就不会改动进程级 RNG 状态——
    否则一个带 seed 的请求会重置全局随机源，让并发请求的采样失去可复现性。

    返回 shape (batch, 1) 的下一个 token id。
    """
    if temperature <= 0:
        return torch.argmax(logits, dim=-1, keepdim=True)
    logits = logits / temperature

    # Top-p（核采样）
    sorted_logits, sorted_indices = torch.sort(logits, descending=True)
    cumulative_probs = torch.cumsum(F.softmax(sorted_logits, dim=-1), dim=-1)
    sorted_indices_to_remove = cumulative_probs > top_p
    # 至少保留一个 token：把"要删除"的标记整体后移一位
    sorted_indices_to_remove[..., 1:] = sorted_indices_to_remove[..., :-1].clone()
    sorted_indices_to_remove[..., 0] = False
    indices_to_remove = sorted_indices_to_remove.scatter(
        1, sorted_indices, sorted_indices_to_remove
    )
    logits = logits.masked_fill(indices_to_remove, float("-inf"))

    probs = F.softmax(logits, dim=-1)
    return torch.multinomial(probs, num_samples=1, generator=generator)


@torch.no_grad()
def generate(
    model: LLMForCausalLM,
    input_ids: torch.Tensor,
    max_new_tokens: int = 128,
    temperature: float = 0.7,
    top_p: float = 0.9,
    eos_token_id: int | None = 2,
    use_cache: bool = True,
    generator: torch.Generator | None = None,
) -> torch.Tensor:
    """
    自回归生成文本。

    原理：每次预测一个 token，再基于它预测下一个。

    性能优化（use_cache=True，默认）：
        使用 KV cache。第一次前向处理整个 prompt，并缓存每层算出的 K、V；
        之后每生成一个 token，只把"这一个新 token"喂给模型，历史 K/V 直接复用。
        这样避免了每步都把整个序列重算一遍，长文本生成可快数倍。
        教学上若想看"最朴素的全量重算"，可设 use_cache=False 对比速度。

    参数：
        model: 模型
        input_ids: 起始 token 序列，shape (batch, prompt_len)
        max_new_tokens: 最多生成多少个新 token
        temperature / top_p: 采样参数
        eos_token_id: 结束符 id，遇到即停
        use_cache: 是否启用 KV cache

    返回：
        完整 token 序列，shape (batch, prompt_len + 实际生成长度)
    """
    model.eval()
    device = next(model.parameters()).device
    input_ids = input_ids.to(device)
    max_seq_len = model.config.max_seq_len
    if input_ids.ndim != 2 or input_ids.shape[1] == 0:
        raise ValueError("input_ids 必须是形状为 (batch, seq_len) 的非空二维张量")
    if input_ids.shape[1] > max_seq_len:
        raise ValueError(f"输入长度 {input_ids.shape[1]} 超过模型上限 {max_seq_len}")
    if max_new_tokens <= 0 or input_ids.shape[1] == max_seq_len:
        return input_ids

    finished = torch.zeros(input_ids.shape[0], dtype=torch.bool, device=device)

    # ---------- 路径 A：KV cache 加速（默认） ----------
    if use_cache:
        # 首次"预填充"：一次前向整个 prompt，拿到 cache 和最后位置的 logits
        out = model(input_ids, past_key_values=None, use_cache=True)
        past_key_values = out["past_key_values"]
        logits = out["logits"][:, -1, :]

        for _ in range(max_new_tokens):
            next_token = _sample_next_token(logits, temperature, top_p, generator)
            if eos_token_id is not None:
                eos_fill = torch.full_like(next_token, eos_token_id)
                next_token = torch.where(finished.unsqueeze(1), eos_fill, next_token)
            input_ids = torch.cat([input_ids, next_token], dim=-1)

            if eos_token_id is not None:
                finished |= next_token.squeeze(1).eq(eos_token_id)
            if bool(finished.all()):
                break
            # 已达到模型支持的最大长度，停止（RoPE 只预计算到 max_seq_len）
            if input_ids.shape[1] >= max_seq_len:
                break

            # 增量前向：只输入新 token，历史 K/V 从 cache 取
            out = model(next_token, past_key_values=past_key_values, use_cache=True)
            past_key_values = out["past_key_values"]
            logits = out["logits"][:, -1, :]

        return input_ids

    # ---------- 路径 B：朴素全量重算（教学对照，不用 cache） ----------
    for _ in range(max_new_tokens):
        outputs = model(input_ids)
        logits = outputs["logits"][:, -1, :]
        next_token = _sample_next_token(logits, temperature, top_p, generator)
        if eos_token_id is not None:
            eos_fill = torch.full_like(next_token, eos_token_id)
            next_token = torch.where(finished.unsqueeze(1), eos_fill, next_token)
        input_ids = torch.cat([input_ids, next_token], dim=-1)
        if eos_token_id is not None:
            finished |= next_token.squeeze(1).eq(eos_token_id)
        if bool(finished.all()):
            break
        if input_ids.shape[1] >= max_seq_len:
            break

    return input_ids
