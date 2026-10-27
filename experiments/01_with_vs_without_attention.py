"""
对比实验 01：有 Attention vs 没 Attention（真实对照版）

实验目标：
- 直观看到注意力机制对模型效果的影响
- 理解为什么 Transformer 需要注意力

核心设计——一个「复制任务」（诱导头 induction head 的简化版）：
每条序列是 [SPLIT, k1..kL, SPLIT, k1..kL]，模型做标准的下一词预测。
要点：k1..kL 是随机抽的、每条样本只出现一次，第二段必须「照抄」第一段。
- 有注意力的模型可以「回头看第一段 k_i 的下一个是谁」→ 理论上 loss 可以接近 0；
- 没有注意力的模型孤立处理每个位置（当前位置 + 绝对位置），而第二段的下个 key
  在信息上均匀随机（31 选 1）：单看 key 位置，均匀猜测的交叉熵参考值是 ln(31) ≈ 3.43；
  整条序列的平均 loss 还会被 BOS/SPLIT 等确定位置拉低一些。
随机数据做不出这个结论——任务里必须有「可以回头看的结构」，这是本实验的灵魂。

对照的公平性（每个控制变量都要保持）：
1. 等参数量：无注意力臂的 FFN 自动加宽到与注意力臂参数量一致；
2. 同位置编码：两臂共享同一套正弦位置编码（没位置编码的臂连词序都区分不了）；
3. 因果掩码：注意力臂严格不许看未来（否则下一词预测就是作弊）；
4. 同权重起点与同 batch 顺序：每次训练前 manual_seed(TRAIN_SEED_BASE + repeat)；
5. 多次重复取中位数 ± 标准差，单次结果不作为结论。

用法：
    uv run python experiments/01_with_vs_without_attention.py
"""

import math
import os
import statistics
import sys
from dataclasses import dataclass
from pathlib import Path

import torch
import torch.nn as nn
import torch.nn.functional as F

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.output import configure_console_output

# ---------------------------------------------------------------
# 可调超参数（学生实验时改这里就能看到不同效果）
# ---------------------------------------------------------------
_SMOKE = os.environ.get("LLM_LAB_SMOKE") == "1"
# 冒烟模式（LLM_LAB_SMOKE=1，供自动化测试）：只验证端到端能跑完，
# 训练规模大幅缩小，输出数字不能当教学结论读。
TASKS_SEED = 1234  # 数据生成的总种子
TRAIN_SEED_BASE = 20240  # 每臂每次训练的初始化种子（第 r 次 = base + r）
REPEATS = 1 if _SMOKE else 3  # 训练重复次数（结论 = 中位数 ± 标准差）
EPOCHS = 3 if _SMOKE else 8  # 每次训练的轮数
BATCH_SIZE = 64
LEARNING_RATE = 1e-3

NUM_SAMPLES = 300 if _SMOKE else 800  # 合成任务样本数
KEY_VOCAB = 31  # 可被复制的内容 token（id 1..31）
SPLIT_ID = 32  # 分隔符 token（id 32）
VOCAB_SIZE = KEY_VOCAB + 2  # id 0 留作 padding/不用
HALF = 16  # 每段 key 长度 → 序列长 2*HALF+2
SEQ_LEN = 2 * HALF + 2

HIDDEN = 128  # 两臂共享的 embedding/head 宽度
ATTN_HEADS = 4
NUM_LAYERS = 2


@dataclass
class TaskResult:
    label: str
    loss_history: list[list[float]]
    copy_accuracy: float


# ---------------------------------------------------------------
# 数据：随机 key 序列 + 复制段（注意力优势会被放大的结构）
# ---------------------------------------------------------------


def build_dataset(
    num_samples: int, seed: int
) -> tuple[torch.Tensor, torch.Tensor, torch.Generator]:
    """生成复制任务数据。

    序列 = [SPLIT, k1..kL, SPLIT, k1..kL]，全部为因果语言模型标签（labels=input_ids）。
    对因果模型：第二段中第 i 个 token 的「下一个」= k_{i+1}，
    而 k_{i+1} 的唯一信息来源是第一段——必须能跨段「回看」。
    """
    generator = torch.Generator().manual_seed(seed)
    first = torch.randint(1, KEY_VOCAB + 1, (num_samples, HALF), generator=generator)
    split = torch.full((num_samples, 1), SPLIT_ID, dtype=first.dtype)
    input_ids = torch.cat(
        (split, first, split, first),
        dim=1,  # [SPLIT, k1..kL, SPLIT, k1..kL]
    )
    labels = input_ids.clone()
    return input_ids, labels, generator


# ---------------------------------------------------------------
# 位置编码：两臂共享（保证「有无注意力」是唯一变量）
# ---------------------------------------------------------------


def sinusoidal_encoding(seq_len: int, hidden: int) -> torch.Tensor:
    position = torch.arange(seq_len).unsqueeze(1)
    # 标准公式：1/10000^(2i/d)= (-log(10000)/d)*i，与 labs/14_transformer.py 教材一致
    div_term = torch.exp(torch.arange(0, hidden, 2) * (-math.log(10000.0) / hidden))
    angle = position * div_term
    encoding = torch.zeros(seq_len, hidden)
    encoding[:, 0::2] = torch.sin(angle)
    encoding[:, 1::2] = torch.cos(angle)
    return encoding


def causal_mask(seq_len: int) -> torch.Tensor:
    """下三角 float 掩码：query i 只能看 key ≤ i（真实 GPT 的做法，不允许偷看未来）。"""
    return torch.triu(torch.full((seq_len, seq_len), float("-inf")), diagonal=1)


# ---------------------------------------------------------------
# 模型 A：没有注意力（等参数量的逐位置 FFN）
# ---------------------------------------------------------------


class ModelWithoutAttention(nn.Module):
    """逐位置 MLP：每个 token 独立看「自己的 embedding + 绝对位置」。

    要点：它有位置编码（能知道自己在序列哪一格），但看不到其他位置的 token ——
    这正是「没有注意力可以做什么」的上界。
    """

    def __init__(
        self, vocab_size: int, hidden: int, num_layers: int, seq_len: int, target_layer_params: int
    ):
        super().__init__()
        self.embedding = nn.Embedding(vocab_size, hidden)
        encoding = sinusoidal_encoding(seq_len, hidden)
        self.register_buffer("encoding", encoding)
        # 解方程：A 层(Linear h→w + Linear w→h，带偏置) 的参数量 = B 层的参数量。
        # A 层参数 = 2hw + h + w = (2h+1)w + h → w = (target - h) / (2h+1)，
        # 让对比只在「有无注意力」这一个变量上（等参数量对照）
        width = max(hidden, int((target_layer_params - hidden) / (2 * hidden + 1)))
        self.layers = nn.ModuleList(
            [
                nn.Sequential(
                    nn.Linear(hidden, width),
                    nn.ReLU(),
                    nn.Linear(width, hidden),
                )
                for _ in range(num_layers)
            ]
        )
        self.norm = nn.LayerNorm(hidden)
        self.head = nn.Linear(hidden, vocab_size)

    def forward(self, input_ids, labels=None):
        x = self.embedding(input_ids) + self.encoding
        for layer in self.layers:
            x = x + layer(x)  # 残差连接
        x = self.norm(x)
        logits = self.head(x)
        return self._loss(logits, labels)

    @staticmethod
    def _loss(logits, labels):
        if labels is None:
            return {"logits": logits, "loss": None}
        loss = F.cross_entropy(
            logits[:, :-1, :].reshape(-1, logits.size(-1)),
            labels[:, 1:].reshape(-1),
        )
        return {"logits": logits, "loss": loss}


# ---------------------------------------------------------------
# 模型 B：有注意力（pre-LN Transformer，因果掩码）
# ---------------------------------------------------------------


class ModelWithAttention(nn.Module):
    def __init__(self, vocab_size: int, hidden: int, heads: int, num_layers: int, seq_len: int):
        super().__init__()
        self.embedding = nn.Embedding(vocab_size, hidden)
        encoding = sinusoidal_encoding(seq_len, hidden)
        self.register_buffer("encoding", encoding)
        self.layers = nn.ModuleList(
            [
                nn.ModuleDict(
                    {
                        "attn_norm": nn.LayerNorm(hidden),
                        "attn": nn.MultiheadAttention(hidden, heads, batch_first=True),
                        "ffn_norm": nn.LayerNorm(hidden),
                        "ffn": nn.Sequential(
                            nn.Linear(hidden, hidden * 2),
                            nn.ReLU(),
                            nn.Linear(hidden * 2, hidden),
                        ),
                    }
                )
                for _ in range(num_layers)
            ]
        )
        self.norm = nn.LayerNorm(hidden)
        self.head = nn.Linear(hidden, vocab_size)
        # 注册为 buffer：跟随 .to(device) 一起搬移，避免 CUDA/CPU 张量混用
        self.register_buffer("attn_mask", causal_mask(seq_len))

    def forward(self, input_ids, labels=None):
        x = self.embedding(input_ids) + self.encoding
        for layer in self.layers:
            residual = x
            x_norm = layer["attn_norm"](x)
            attn_out, _ = layer["attn"](
                x_norm,
                x_norm,
                x_norm,
                attn_mask=self.attn_mask,  # 因果掩码：不许偷看未来
                need_weights=False,
            )
            x = residual + attn_out
            residual = x
            x_norm = layer["ffn_norm"](x)
            x = residual + layer["ffn"](x_norm)
        x = self.norm(x)
        logits = self.head(x)
        return ModelWithoutAttention._loss(logits, labels)


# ---------------------------------------------------------------
# 训练与评估
# ---------------------------------------------------------------


def train_model(model, input_ids, labels, epochs, lr, device, batch_generator) -> list[float]:
    model = model.to(device)
    optimizer = torch.optim.AdamW(model.parameters(), lr=lr)
    model.train()
    num_samples = input_ids.size(0)
    history = []
    for _ in range(epochs):
        permutation = torch.randperm(num_samples, generator=batch_generator)
        total_count = total_loss = 0
        for start in range(0, num_samples, BATCH_SIZE):
            index = permutation[start : start + BATCH_SIZE]
            output = model(input_ids[index].to(device), labels[index].to(device))
            optimizer.zero_grad()
            output["loss"].backward()
            optimizer.step()
            total_loss += output["loss"].item() * index.size(0)
            total_count += index.size(0)
        history.append(total_loss / total_count)
    return history


def copy_success_rate(model, input_ids, labels, device) -> float:
    """第二段的「下一个 key」预测命中率：这是任务的核心能力指标。

    只有当模型确实在「回头看第一段」时，这个数才可能远高于 1/KEY_VOCAB。
    """
    model = model.to(device).eval()
    with torch.no_grad():
        logits = model(input_ids.to(device))["logits"]
    predictions = logits.argmax(dim=-1).cpu()
    # 序列布局: idx 0 = SPLIT; 1..HALF = 第一段 keys; HALF+1 = SPLIT;
    #          HALF+2..2*HALF+1 = 第二段 keys
    # 只统计「预测第二段内的 key」的查询位置（HALF+1 .. 2*HALF）：
    #   查询位置 HALF+1 在预测第二段 k1（要抄第一段 k1），……
    #   查询位置 2*HALF 在预测第二段 kL（要抄第一段 kL）。
    # 注意查询位置 HALF 预测的是 SPLIT——不抄也会对，统计进去会稀释指标。
    key_positions = torch.arange(HALF + 1, 2 * HALF + 1)
    hit = 0
    total = 0
    for sample in range(input_ids.size(0)):
        for position in key_positions.tolist():
            target = int(labels[sample, position + 1])
            hit += int(int(predictions[sample, position]) == target)
            total += 1
    return hit / max(1, total)


def count_params(model: nn.Module) -> int:
    return sum(parameter.numel() for parameter in model.parameters())


def run_arm(model_factory, name, input_ids, labels, device) -> TaskResult:
    histories = []
    accuracy = 0.0
    for repeat in range(REPEATS):
        # critical：每臂每次训练重置同一序列的种子 → 初始权重与 batch 顺序完全一致
        torch.manual_seed(TRAIN_SEED_BASE + repeat)
        model = model_factory()
        batch_generator = torch.Generator().manual_seed(TRAIN_SEED_BASE + repeat)
        history = train_model(
            model,
            input_ids,
            labels,
            epochs=EPOCHS,
            lr=LEARNING_RATE,
            device=device,
            batch_generator=batch_generator,
        )
        histories.append(history)
        accuracy += copy_success_rate(model, input_ids, labels, device)
        model_cpu = model.to("cpu")
        del model, model_cpu
    return TaskResult(name, histories, accuracy / REPEATS)


def show_summary(results: list[TaskResult]) -> None:
    print(f"  {'Epoch':<8}" + "".join(f"{result.label:<24}" for result in results))
    print(f"  {'-' * 56}")
    for epoch in range(EPOCHS):
        row = f"  {epoch + 1:<8}"
        for result in results:
            row += f"{statistics.mean(h[epoch] for h in result.loss_history):<24.4f}"
        print(row)
    finals = {result.label: [h[-1] for h in result.loss_history] for result in results}
    print()
    for label, values in finals.items():
        mean = statistics.mean(values)
        print(
            f"  {label:<16} final loss = {statistics.median(values):.4f} "
            f"(mean {mean:.4f}, std {statistics.stdev(values) if len(values) > 1 else 0:.4f})"
        )
    return finals


def main():
    configure_console_output()
    if _SMOKE:
        print("⚠️ 冒烟模式（LLM_LAB_SMOKE=1）：训练规模大幅缩小，输出数字不可作为教学结论")
        print()
    print("=" * 60)
    print("  对比实验 01：有 Attention vs 没 Attention（复制任务）")
    print("=" * 60)
    print()
    print("任务：序列 [SPLIT, k1..kL, SPLIT, k1..kL] 每条随机 keys 只出现一次，")
    print("       第二段必须照抄第一段 —— 「能回头看」是唯一信息来源。")
    print()
    print("这个实验会训练两个等参数量、同位置编码的模型：")
    print("  - 模型 A：没有注意力（逐位置 FFN）")
    print("  - 模型 B：有加因果掩码的注意力（pre-LN Transformer）")
    print(f"  每臂训练 {REPEATS} 次（不同人工种子），结论取中位数。")
    print()
    from core.hardware import detect_hardware, resolve_device

    device = resolve_device(detect_hardware(), "auto")
    print(f"设备: {device}")
    print()

    print("[1] 生成复制任务数据...")
    input_ids, labels, _ = build_dataset(NUM_SAMPLES, TASKS_SEED)
    print(f"  ✅ 生成了 {NUM_SAMPLES} 条（序列长 {SEQ_LEN}，内容词表 {KEY_VOCAB}）")
    print(
        f"  理论参考：key 位置均匀猜测的交叉熵 ≈ ln({KEY_VOCAB}) = {math.log(KEY_VOCAB):.3f}"
        f"（{KEY_VOCAB} 个等可能 token 的不确定性；整条序列均值会因确定位置略低）"
    )
    print()

    model_with = ModelWithAttention(VOCAB_SIZE, HIDDEN, ATTN_HEADS, NUM_LAYERS, SEQ_LEN)
    print("[2] 让无注意力臂自动匹配注意力臂的参数量（公平对照）...")
    target_layer = count_params(model_with.layers[0])
    model_without = ModelWithoutAttention(
        VOCAB_SIZE,
        HIDDEN,
        NUM_LAYERS,
        SEQ_LEN,
        target_layer_params=target_layer,
    )
    params_with = count_params(model_with)
    params_without = count_params(model_without)
    print(f"  注意力臂总参数: {params_with:,}")
    print(
        f"  无注意力臂总参数: {params_without:,} "
        f"(差距 {abs(params_with - params_without) / params_with * 100:.1f}%)"
    )
    print()

    print(f"[3] 训练对比（每臂 {REPEATS} 次重复，各 {EPOCHS} epochs）...")
    results = [
        run_arm(
            lambda: ModelWithoutAttention(
                VOCAB_SIZE, HIDDEN, NUM_LAYERS, SEQ_LEN, target_layer_params=target_layer
            ),
            "无 Attention",
            input_ids,
            labels,
            device,
        ),
        run_arm(
            lambda: ModelWithAttention(VOCAB_SIZE, HIDDEN, ATTN_HEADS, NUM_LAYERS, SEQ_LEN),
            "有 Attention",
            input_ids,
            labels,
            device,
        ),
    ]
    print()

    print("[4] 结果汇总（每次重复的 loss 曲线已平均重复数）")
    print()
    finals = show_summary(results)
    print()
    for result in results:
        print(
            f"  {result.label}: 第二段复制成功率 {result.copy_accuracy * 100:.1f}% "
            f"(随机基线 {1 / KEY_VOCAB * 100:.1f}%)"
        )
    print()

    loss_without = statistics.median(finals["无 Attention"])
    loss_with = statistics.median(finals["有 Attention"])
    print("=" * 60)
    print("  📊 结论")
    print("=" * 60)
    print()
    if loss_with < loss_without - 0.05:
        improvement = (loss_without - loss_with) / loss_without * 100
        print(f"  有 attention 的模型 loss 更低：{loss_with:.4f} vs {loss_without:.4f}")
        print(
            f"  无注意力臂停在 ln({KEY_VOCAB})≈{math.log(KEY_VOCAB):.2f} 附近"
            "（略低来自 BOS/SPLIT 等确定位置），它对下个 key 基本一无所知"
        )
        print("  注意力臂的 loss 明显低于该参考值 → 它真的在「回头看并照抄」")
        print(f"  差距 {improvement:.1f}%")
    else:
        print(f"  ⚠ 本机运行下注意力优势不明显（{loss_with:.4f} vs {loss_without:.4f}）。")
        print("  排查顺序：1) 数据是否仍有可复制的结构  2) 两臂参数量是否对齐")
        print("            3) 重复次数是否足够（增大 REPEATS）4) 训练轮数是否足够")
    print()
    print("  💡 关键理解：")
    print("     - 注意力 = 「按内容寻址的软指针」，能把第一段的信息搬运到第二段")
    print("     - 没有注意力，模型只能靠「当前位置 token + 绝对位置」做判断")
    gqa_reference = (
        "本实验的注意力臂每层都有 Q/K/V 投影,启发自 labs/14 与 llm_lab/model/architecture.py"
    )
    print(f"     - {gqa_reference}")
    print()
    print("  👉 下一步：跑 labs/13_attention.py，深入理解注意力怎么计算")
    print()


if __name__ == "__main__":
    main()
