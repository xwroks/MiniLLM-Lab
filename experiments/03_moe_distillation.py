"""
Experiment 03: MoE 与模型蒸馏——大模型的高效化之路（真实闭环版）

实验目标：
- 理解 MoE（混合专家）：总参数多，但每个 token 只激活一小部分
- 理解模型蒸馏：大模型（教师）用软标签教小模型（学生），并亲手跑一个真闭环
- 对比参数量、激活参数量和效果
- 看到大模型高效化的两种主流思路的差别

本实验的两条线都是「真的」：
- MoEFFN 做真正的 top-2 路由：每个 token 由 2 个专家分别计算，
  再按门控权重加权求和（不是简化成只进 top-1 专家）；
- 蒸馏段真的训练一个教师、冻结它、再让两个同预算学生对照：
    学生 A：只看硬标签（真实答案的 one-hot 交叉熵）
    学生 B：α × 软标签 KL(教师, T=1.0) + (1-α) × 硬标签 CE
  两个学生锁定同一份权重初始化与同一份数据顺序——差别只有「有没有教师教」。
  语料特意设计了三个「按真实概率抽签的槽位」：教师的软标签里携带着
  这些槽位池的真实概率分布，这是 one-hot 硬标签里不可能有的信息；
  另附温度对照表（T=1.0/1.5/2.0），亲手看看「蒸馏温度是双刃剑」。

用法：
    uv run python experiments/03_moe_distillation.py
"""

import math
import os
import sys
from pathlib import Path
from time import perf_counter

import torch
import torch.nn as nn
import torch.nn.functional as F

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.output import configure_console_output

# ---------------------------------------------------------------
# 可调超参数
# ---------------------------------------------------------------
_SMOKE = os.environ.get("LLM_LAB_SMOKE") == "1"
# 冒烟模式（LLM_LAB_SMOKE=1，供自动化测试）：只验证端到端能跑完，
# 训练规模大幅缩小，输出数字不能当教学结论读。
CORPUS_SEED = 77  # 语料生成的种子
TRAIN_SEED = 2024  # 教师/学生训练的种子
TEACHER_EPOCHS = 2 if _SMOKE else 30  # 教师充分训练，直到 loss 很低
STUDENT_EPOCHS = 2 if _SMOKE else 6  # 故意让学生的训练预算很少——教师的价值才看得见
CORPUS_SIZE = 80 if _SMOKE else 200
LEARNING_RATE = 3e-3
TEMPERATURE = 1.0  # 蒸馏温度：主设置；最佳值由 [6] 的温度对照实测决定，不预先写死
ALPHA = 0.5  # 总损失 = α×KL软标签 + (1-α)×硬标签CE


class DenseFFN(nn.Module):
    """普通 FFN：所有参数都参与计算。"""

    def __init__(self, d_model: int, d_ff: int):
        super().__init__()
        self.fc1 = nn.Linear(d_model, d_ff)
        self.fc2 = nn.Linear(d_ff, d_model)

    def forward(self, x):
        return self.fc2(F.gelu(self.fc1(x)))


class MoEFFN(nn.Module):
    """MoE FFN：真正的 top-k 稀疏激活。

    每个 token：
    1. 路由器给 n_experts 个专家打分；
    2. 取分数最高的 top_k=2 个专家；
    3. 两个专家各自完整计算一遍这个 token；
    4. 输出 = w1 × E1(x) + w2 × E2(x)，w 来自 softmax(只在这 2 个分数上)。
    Mixtral 等真实 MoE 就是这个计算方式（再加一个负载均衡辅助损失）。
    """

    def __init__(self, d_model: int, d_ff: int, n_experts: int = 8, top_k: int = 2):
        super().__init__()
        self.n_experts = n_experts
        self.top_k = top_k
        self.experts = nn.ModuleList(
            [
                nn.Sequential(nn.Linear(d_model, d_ff), nn.GELU(), nn.Linear(d_ff, d_model))
                for _ in range(n_experts)
            ]
        )
        self.gate = nn.Linear(d_model, n_experts)
        # 最近一次 forward 的 top-1 专家分配计数（教学展示负载分布用）
        self.last_top1_counts: torch.Tensor | None = None

    def forward(self, x):
        # x: (batch, seq, d_model)
        batch, seq, d = x.shape
        x_flat = x.reshape(-1, d)  # (batch*seq, d)
        gate_logits = self.gate(x_flat)  # (batch*seq, n_experts)
        top_k_weights, top_k_indices = torch.topk(gate_logits, self.top_k, dim=-1)
        top_k_weights = F.softmax(top_k_weights, dim=-1)  # 只在选中的 2 个分数上归一化

        # 记录 top-1 分配（负载分布直方图的数据来源）
        top1 = top_k_indices[:, 0]
        self.last_top1_counts = torch.bincount(top1, minlength=self.n_experts).to(x.device)

        # 真 top-2：两个专家分别算，再按权重累加
        output = torch.zeros_like(x_flat)
        for i in range(self.n_experts):
            expert_mask = top_k_indices == i  # (batch*seq, top_k) 布尔
            token_is_routed, slot = expert_mask.max(dim=-1)  # 该 token 是否路由到专家 i
            if token_is_routed.any():
                expert_input = x_flat[token_is_routed]
                expert_out = self.experts[i](expert_input)
                weight = top_k_weights[token_is_routed, slot[token_is_routed]]
                output[token_is_routed] += expert_out * weight.unsqueeze(-1)
        return output.view(batch, seq, d)


class TinyLM(nn.Module):
    """下一词预测的小语言模型（教师与学生同构，只差宽度）。

    embedding + 正弦位置编码 + 1 层因果自注意力 + FFN → 词表 logits。
    结构刻意保持简单：本实验的主角是「蒸馏信号」，不是模型架构。
    """

    def __init__(self, vocab_size: int, hidden: int, seq_len: int, heads: int = 4):
        super().__init__()
        self.embedding = nn.Embedding(vocab_size, hidden)
        position = torch.arange(seq_len).unsqueeze(1)
        div_term = torch.exp(torch.arange(0, hidden, 2) * (-math.log(10000.0) / hidden))
        encoding = torch.zeros(seq_len, hidden)
        encoding[:, 0::2] = torch.sin(position * div_term)
        encoding[:, 1::2] = torch.cos(position * div_term)
        self.register_buffer("encoding", encoding)
        self.register_buffer(
            "attn_mask",
            torch.triu(torch.full((seq_len, seq_len), float("-inf")), diagonal=1),
        )
        self.attn_norm = nn.LayerNorm(hidden)
        self.attn = nn.MultiheadAttention(hidden, heads, batch_first=True)
        self.ffn_norm = nn.LayerNorm(hidden)
        self.ffn = nn.Sequential(
            nn.Linear(hidden, hidden * 2),
            nn.GELU(),
            nn.Linear(hidden * 2, hidden),
        )
        self.norm = nn.LayerNorm(hidden)
        self.head = nn.Linear(hidden, vocab_size)

    def forward(self, input_ids, labels=None):
        x = self.embedding(input_ids) + self.encoding
        residual = x
        x_norm = self.attn_norm(x)
        attn_out, _ = self.attn(
            x_norm, x_norm, x_norm, attn_mask=self.attn_mask, need_weights=False
        )
        x = residual + attn_out
        x = x + self.ffn(self.ffn_norm(x))
        logits = self.head(self.norm(x))
        if labels is None:
            return {"logits": logits, "loss": None}
        loss = F.cross_entropy(
            logits[:, :-1, :].reshape(-1, logits.size(-1)),
            labels[:, 1:].reshape(-1),
        )
        return {"logits": logits, "loss": loss}


def count_params(model: nn.Module) -> int:
    return sum(p.numel() for p in model.parameters())


def benchmark_forward(
    module: nn.Module,
    x: torch.Tensor,
    device: torch.device | str,
    warmup: int = 5,
    repeats: int = 20,
) -> float:
    """固定 warmup / 重复次数，返回单次前向的中位耗时（毫秒）。

    只测这一个模块的 forward，不代表端到端推理；CUDA 上每次计时前后同步。
    """
    module.eval()
    is_cuda = torch.device(device).type == "cuda"

    def synchronize() -> None:
        if is_cuda:
            torch.cuda.synchronize()

    with torch.inference_mode():
        for _ in range(warmup):
            module(x)
        synchronize()
        timings = []
        for _ in range(repeats):
            started = perf_counter()
            module(x)
            synchronize()
            timings.append((perf_counter() - started) * 1000)
    timings.sort()
    return timings[len(timings) // 2]


# ---------------------------------------------------------------
# [语料] 带「角色框架 + 随机槽位」的小型语料
#
# 语料本质：[BOS, 动物, 动作, 地点, 方位, 动作2, 物件, 收尾, EOS]。
# - 动物/动作/动作2/收尾 是每条「角色模板」专属的确定性部分；
# - 地点/方位/物件 三个槽位按真实概率从共享池抽取（含内在不确定性）。
# 为什么要有随机槽位？——这不是故意加噪音，而是为了让教师学到的
# 「校准概率」（比如皮球 50%、蝴蝶 30%、毛线 20%）成为软标签里
# 硬标签拿不到的信息：短短预算内的学生如果只看 one-hot 标签，
# 只能凭 160 条样本自己重新猜一遍这个分布。
# ---------------------------------------------------------------

ANIMAL_ROWS = [
    ("小猫", "坐在", "晒着", "打盹"),
    ("小狗", "跑到", "追着", "打滚"),
    ("小鸟", "飞到", "唱着", "跳舞"),
    ("小鱼", "游进", "吐着", "摆尾"),
    ("小马", "奔过", "驮着", "嘶鸣"),
    ("小鹿", "跳进", "衔着", "张望"),
]

PLACE_POOL = [("垫子", 0.25), ("公园", 0.25), ("树梢", 0.20), ("池塘", 0.30)]
SIDE_POOL = [("上面", 0.40), ("里面", 0.35), ("旁边", 0.25)]
TOY_POOL = [("皮球", 0.50), ("毛线", 0.20), ("蝴蝶", 0.30)]

BOS, EOS, PAD = 0, 1, 2
VOCAB_OFFSET = 3
word_index = {
    word: index
    for index, word in enumerate(
        sorted(
            {word for row in ANIMAL_ROWS for word in row}
            | {word for pool in (PLACE_POOL, SIDE_POOL, TOY_POOL) for word, _ in pool}
        )
    )
}
VOCAB_SIZE = VOCAB_OFFSET + len(word_index)


def _draw_slot(pool, generator) -> int:
    words = torch.tensor([probability for _, probability in pool])
    pick = int(torch.multinomial(words, 1, generator=generator))
    return VOCAB_OFFSET + word_index[pool[pick][0]]


def build_corpus(num_samples: int, seed: int):
    """生成 [BOS, 7 个槽位, EOS] 的定长序列；随机槽位带内在不确定性。"""
    generator = torch.Generator().manual_seed(seed)
    rows = []
    for _ in range(num_samples):
        animal, action_in, action2, tail = ANIMAL_ROWS[
            int(torch.randint(0, len(ANIMAL_ROWS), (1,), generator=generator))
        ]
        place = _draw_slot(PLACE_POOL, generator)
        side = _draw_slot(SIDE_POOL, generator)
        toy = _draw_slot(TOY_POOL, generator)
        word_ids = [
            VOCAB_OFFSET + word_index[animal],
            VOCAB_OFFSET + word_index[action_in],
            place,
            side,
            VOCAB_OFFSET + word_index[action2],
            toy,
            VOCAB_OFFSET + word_index[tail],
        ]
        rows.append([BOS] + word_ids + [EOS])
    return torch.tensor(rows, dtype=torch.long)


def train_epoch(model, data, optimizer, generator, teacher=None, temperature=TEMPERATURE):
    """标准的小模型训练循环；teacher 不为 None 时切换到蒸馏损失。

    返回 (优化目标, 训练 CE)：两个口径要分开——
    学生 B 的优化目标是 α×KL软标签 + (1-α)×CE，但表格里必须展示
    与学生 A 同一口径的训练 CE，否则两条曲线没有可比性。
    """
    model.train()
    criterion_device = next(model.parameters()).device
    permutation = torch.randperm(data.size(0), generator=generator)
    total_objective = total_ce = 0.0
    for start in range(0, data.size(0), 32):
        batch = data[permutation[start : start + 32]].to(criterion_device)
        output = model(batch, labels=batch)
        ce_loss = output["loss"]
        if teacher is None:
            objective = ce_loss
        else:
            with torch.no_grad():
                teacher_logits = teacher(batch)["logits"]
            soft_loss = F.kl_div(
                F.log_softmax(output["logits"] / temperature, dim=-1),
                F.softmax(teacher_logits / temperature, dim=-1),
                reduction="batchmean",
            ) * (temperature**2)
            objective = ALPHA * soft_loss + (1 - ALPHA) * ce_loss
        optimizer.zero_grad()
        objective.backward()
        optimizer.step()
        total_objective += objective.item() * batch.size(0)
        total_ce += ce_loss.item() * batch.size(0)
    count = data.size(0)
    return total_objective / count, total_ce / count


def evaluate(model, data, device) -> tuple[float, float]:
    """返回 (验证 loss, 下一词位置预测位置准确率)。"""
    model.eval()
    with torch.no_grad():
        logits = model(data.to(device), labels=data.to(device))
        predictions = logits["logits"].argmax(dim=-1)
    # 序列布局 = [BOS, 7 个槽位, EOS]，长度 9。统计「查询位置 1..7」：
    #   位置 0 预测动物——六种角色等概率，谁都学不会，统计会稀释指标；
    #   其余查询的目标（动物后继、随机槽位取值、EOS）都是可学的，统计进去。
    interior = list(range(1, data.size(1) - 1))
    hit = sum(
        int(int(predictions[i, position]) == int(data[i, position + 1]))
        for i in range(data.size(0))
        for position in interior
    )
    total = data.size(0) * len(interior)
    return logits["loss"].item(), hit / total


def show_histogram(counts: torch.Tensor) -> None:
    total = int(counts.sum())
    for expert_id, count in enumerate(counts.tolist()):
        share = count / total * 100
        block_count = int(share / 2)  # 一格 2%
        print(f"    专家{expert_id}  {'█' * block_count:<50} {share:5.1f}%  ({count} tokens)")


def main():
    configure_console_output()
    if _SMOKE:
        print("⚠️ 冒烟模式（LLM_LAB_SMOKE=1）：训练规模大幅缩小，输出数字不可作为教学结论")
        print()
    print("=" * 60)
    print("  Experiment 03: MoE 与模型蒸馏")
    print("=" * 60)
    print()
    print("  大模型越来越大，显存和计算量成了瓶颈。")
    print("  MoE 和蒸馏是两种主流的高效化思路。")
    print()
    from core.hardware import detect_hardware, resolve_device

    device = resolve_device(detect_hardware(), "auto")
    print(f"设备: {device}")
    print()

    # [1] 稠密模型 vs MoE 模型：参数账本
    print("[1] 稠密模型 vs MoE 模型")
    print()
    d_model, d_ff = 256, 1024

    dense = DenseFFN(d_model, d_ff).to(device)
    moe = MoEFFN(d_model, d_ff, n_experts=8, top_k=2).to(device)

    print(f"  配置: d_model={d_model}, d_ff={d_ff}")
    print()
    print("  稠密 FFN:")
    print(f"    参数量: {count_params(dense):,}")
    print("    每个 token 激活: 全部参数")
    print()
    print("  MoE FFN (8 专家, top-2):")
    print(
        f"    总参数量: {count_params(moe):,}"
        f"（是稠密的 {count_params(moe) / count_params(dense):.1f} 倍）"
    )
    print(f"    每个 token 激活: 2 个专家（约 {2 / 8 * 100:.0f}% 的专家参数）")
    print()
    print("  MoE 的核心思想：总参数多，但每个 token 只算一小部分。")
    print("  这样可以用更大的模型，而计算量只增加一点点。")
    print()

    # [2] 真 top-2 路由的样子：形状先对上
    print("[2] 真 top-2 路由的运行")
    print()
    x = torch.randn(1, 10, d_model, device=device)
    with torch.no_grad():
        out_dense = dense(x)
        out_moe = moe(x)
    print(f"  输入形状: {x.shape}")
    print(f"  稠密输出形状: {out_dense.shape}")
    print(f"  MoE输出形状: {out_moe.shape}（形状相同，可以直接替换）")
    print()
    bench_x = torch.randn(8, 16, d_model, device=device)
    dense_ms = benchmark_forward(dense, bench_x, device)
    moe_ms = benchmark_forward(moe, bench_x, device)
    print("  微基准（只测这个 FFN 模块；warmup=5, repeats=20, 取中位数）：")
    print(f"    batch=8, seq=16, device={device}")
    print(f"    稠密 {dense_ms:.3f} ms/次；MoE {moe_ms:.3f} ms/次")
    print("    教学版 MoE 用 Python 逐专家循环，GPU 上可能反而更慢；")
    print("    真实 MoE 要靠融合 kernel、专家并行和更大的 batch 才能兑现稀疏激活的收益。")
    print("    这个数字不能当成端到端推理速度结论。")
    print()

    # [3] 路由器与专家负载分布
    print("[3] 路由器与专家负载分布")
    print()
    print("  路由器（gate）给每个 token 打分，选 top-2 专家；top-1 分配如下：")
    torch.manual_seed(42)
    load_tokens = 32 * 8
    with torch.no_grad():
        moe(torch.randn(32, 8, d_model, device=device))
    counts = moe.last_top1_counts.cpu().tolist()
    show_histogram(moe.last_top1_counts.cpu())
    print("  （随机初始化的 gate 也可能倾斜；小样本尤其明显。真实训练要加负载均衡辅助损失，")
    print("    并用容量因子限制每个专家最多接收多少 token。）")
    print()
    print("  容量因子（capacity factor）按 top-1 负载近似：")
    for capacity_factor in (1.0, 1.25, 2.0):
        capacity = max(1, math.ceil(capacity_factor * load_tokens / moe.n_experts))
        overflow = sum(max(0, count - capacity) for count in counts)
        print(
            f"    cf={capacity_factor:<4.2f} → 每专家容量 {capacity:>3} 个 top-1 token，"
            f"超出 {overflow:>3} 个"
        )
    print("    cf 太小会把 token 丢掉（质量下降），太大则浪费显存和算力；")
    print("    真实实现按 top-k 槽位算容量，公式差一个 k，使用时以框架文档为准。")
    print()
    print("  代表模型：Mixtral 8x7B（Mistral AI, 2023）——8 个专家、每 token 激活 2 个，")
    print("  总参数约 47B，每 token 前向只用约 13B，多数基准上接近 Llama 2 70B。")
    print()

    # [4] 造语料：角色框架 + 三个随机槽位的小语料（自带可学结构与不确定性）
    print("[4] 构造一个带随机槽位的小语料")
    print(f"  词表大小: {VOCAB_SIZE}（含 BOS/EOS/PAD）")
    print("  句子骨架: [BOS, 动物, 动作, 地点, 方位, 动作2, 物件, 收尾, EOS]")
    print("  确定性部分（每条角色模板专属）：")
    for animal, action_in, action2, tail in ANIMAL_ROWS:
        print(f"    {animal} → {action_in} → ? → ? → {action2} → ? → {tail}")
    print("  随机槽位（共享池,按真实概率抽取）：")
    for name, pool in (("地点", PLACE_POOL), ("方位", SIDE_POOL), ("物件", TOY_POOL)):
        print(
            f"    {name}: " + "，".join(f"{word} {probability:.0%}" for word, probability in pool)
        )
    torch.manual_seed(CORPUS_SEED)
    corpus = build_corpus(CORPUS_SIZE, CORPUS_SEED)
    # 按真实项目的 80/20 比例切分(此前硬编码 160/40,冒烟档会切出空 val)
    val_count = max(1, CORPUS_SIZE // 5)
    train_data, val_data = corpus[:-val_count], corpus[-val_count:]
    print(f"  样本数: {len(train_data)} train + {len(val_data)} val（呼应主项目的 train/val 划分）")
    print("  这三个槽位的真实概率就是教师能学到、而 one-hot 标签里没有的信息。")
    print()

    # [5] 训练教师
    print("[5] 训练教师（同一架构、更大的宽度、充分训练）")
    torch.manual_seed(TRAIN_SEED)
    teacher = TinyLM(VOCAB_SIZE, hidden=128, seq_len=train_data.size(1)).to(device)
    generator = torch.Generator().manual_seed(TRAIN_SEED)
    optimizer = torch.optim.AdamW(teacher.parameters(), lr=LEARNING_RATE)
    for epoch in range(TEACHER_EPOCHS):
        teacher_objective, _ = train_epoch(teacher, train_data, optimizer, generator, teacher=None)
    val_loss, val_accuracy = evaluate(teacher, val_data, device)
    print(f"  教师 hidden=128, 参数 {count_params(teacher):,}")
    print(
        f"  训练 {TEACHER_EPOCHS} epochs → 最终 train loss {teacher_objective:.4f}, "
        f"val loss {val_loss:.4f}, val 下一词准确率 {val_accuracy * 100:.1f}%"
    )
    teacher.eval()
    for parameter in teacher.parameters():
        parameter.requires_grad_(False)  # 冻结教师：学生时代开始，教师不再更新
    print("  ✅ 教师已冻结（student 阶段全部参数 requires_grad_(False)）")
    print()

    # [6] 蒸馏闭环：学生 A 对照学生 B，同预算、同初始化、同数据顺序
    print("[6] 蒸馏闭环：两个学生对照")
    print()
    print("  学生 A：只看硬标签（CE）")
    print(f"  学生 B：{ALPHA} × KL(教师软标签, T) + {1 - ALPHA:.1f} × CE（主设置 T={TEMPERATURE}）")
    print("  两个学生同 hidden、同初始化种子、同数据顺序、同训练轮数——")
    print("  唯一差别：B 能看到教师的输出。")
    print()

    student_plans = [("学生A(仅硬标签)", False), ("学生B(软+硬标签)", True)]
    histories: dict[str, list[float]] = {name: [] for name, _ in student_plans}
    final_scores: dict[str, tuple[float, float]] = {}
    for name, use_teacher in student_plans:
        torch.manual_seed(TRAIN_SEED)  # 同权重起点
        student = TinyLM(VOCAB_SIZE, hidden=32, seq_len=train_data.size(1)).to(device)
        generator = torch.Generator().manual_seed(TRAIN_SEED)  # 同数据顺序
        optimizer = torch.optim.AdamW(student.parameters(), lr=LEARNING_RATE)
        print(f"  训练 {name}（hidden=32, 参数 {count_params(student):,}）...")
        for epoch in range(STUDENT_EPOCHS):
            _, epoch_ce = train_epoch(
                student,
                train_data,
                optimizer,
                generator,
                teacher=teacher if use_teacher else None,
            )
            histories[name].append(epoch_ce)
        final_scores[name] = evaluate(student, val_data, device)
        del student

    # 温度对照：温度是蒸馏的关键旋钮，过高会把确定性位置也拉平
    temperature_variants = [1.0, 1.5, 2.0]
    print("  统一口径：下表展示的是「训练 CE loss」（与学生 A 同口径可比）——")
    print(f"  学生 B 实际优化的目标是 {ALPHA}×KL(T) + {1 - ALPHA:.1f}×CE。")
    print()
    print(f"  {'Epoch':<8}{'学生A(仅硬标签)':<20}{'学生B(软+硬标签)':<20}")
    print(f"  {'-' * 48}")
    for epoch in range(STUDENT_EPOCHS):
        row = f"  {epoch + 1:<8}"
        for name, _ in student_plans:
            row += f"{histories[name][epoch]:<20.4f}"
        print(row)
    print()
    for name, (loss, accuracy) in final_scores.items():
        print(f"  {name:<16} val loss {loss:.4f}, val 下一词准确率 {accuracy * 100:.1f}%")
    print()

    print("  温度对照（同一学生配方，只改蒸馏温度 T）：")
    print(f"  {'T':<8}{'val loss':<12}{'val 准确率':<12}")
    variant_results = []
    for temperature_variant in temperature_variants:
        torch.manual_seed(TRAIN_SEED)
        student = TinyLM(VOCAB_SIZE, hidden=32, seq_len=train_data.size(1)).to(device)
        generator = torch.Generator().manual_seed(TRAIN_SEED)
        optimizer = torch.optim.AdamW(student.parameters(), lr=LEARNING_RATE)
        for epoch in range(STUDENT_EPOCHS):
            train_epoch(
                student,
                train_data,
                optimizer,
                generator,
                teacher=teacher,
                temperature=temperature_variant,
            )
        variant_loss, variant_accuracy = evaluate(student, val_data, device)
        variant_results.append((temperature_variant, variant_loss, variant_accuracy))
        print(f"  {temperature_variant:<8.1f}{variant_loss:<12.4f}{variant_accuracy * 100:<12.1f}")
        del student
    best_temperature, best_loss, best_accuracy = max(
        variant_results, key=lambda row: (row[2], -row[1])
    )
    print(
        f"  本机实测最佳 T={best_temperature:.1f}"
        f"（按 val 准确率优先，并列时比 loss；val loss {best_loss:.4f}, "
        f"准确率 {best_accuracy * 100:.1f}%）。"
    )
    print("  结论以这张表为准，不要背固定温度：T 太低时教师分布接近 one-hot，软标签退化；")
    print("  T 太高会把确定性位置的锋利判断也拉平，暗知识被噪声淹没。")
    print("  温度要和软标签权重 ALPHA 一起小范围扫，并换种子/数据复测。")
    print()

    loss_a = final_scores["学生A(仅硬标签)"][0]
    loss_b = final_scores["学生B(软+硬标签)"][0]
    print("  📊 蒸馏结论")
    print()
    if loss_b < loss_a - 0.01:
        print(f"  预算相同，有教师带的学生 val loss 更低：{loss_b:.4f} vs {loss_a:.4f}")
        print("  软标签不是「多一个答案」：教师的概率分布里带着")
        print("  「错误答案的真实可能性」（槽位池的真实概率）——这正是硬标签里没有的信息。")
    else:
        print(f"  ⚠ 本机运行下软标签优势不明显（{loss_b:.4f} vs {loss_a:.4f}）。")
        print("  排查顺序：1) 教师是否训练充分  2) 学生预算是否够少")
        print("            3) ALPHA 是否偏小    4) TEMPERATURE 是否合适")
    print()

    # [7] 两种方法对比
    print("[7] MoE vs 蒸馏对比")
    print()
    print(f"  {'维度':<10}{'MoE':<22}{'蒸馏':<22}")
    print(f"  {'-' * 54}")
    print(f"  {'思路':<10}{'训练时就用大模型':<22}{'大模型教小模型':<22}")
    print(f"  {'参数量':<10}{'总参数大，激活少':<22}{'学生模型参数少':<22}")
    print(f"  {'推理成本':<10}{'看实现与并行，见 [2] 微基准':<22}{'学生参数少，吞吐需实测':<22}")
    print(f"  {'训练成本':<10}{'高（需要路由器+均衡）':<22}{'中（先训大模型）':<22}")
    print(f"  {'代表':<10}{'Mixtral, GShard':<22}{'DistilBERT, Gemma':<22}")
    print()

    # 自检
    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print("  1. MoE：FFN 总参数是稠密的 ~8 倍，但每个 token 只激活 2 个专家")
    print("     专家负载有可见倾斜（小样本 + 随机 gate），真实训练要靠均衡损失和容量因子约束）")
    print(
        "  2. 教师：充分训练后 val 准确率贴着「随机槽位的不确定性上限」"
        "（本语料配置约 74%——7 个查询位里 4 个是确定位，3 个随机位"
        "按真实概率 0.3/0.4/0.5 取值，(4 + 0.3 + 0.4 + 0.5) / 7 ≈ 74%）"
    )
    print("  3. 蒸馏：同样训练预算，学生 B（软+硬标签）的学生 loss 低于学生 A")
    print("  4. Mixtral 8x7B 每 token 只激活约 13B 参数，效果接近 Llama 2 70B")
    print()
    print("  💡 关键理解：")
    print("     - MoE 是「训练时高效化」：参数买容量，稀疏激活省算力")
    print("     - 蒸馏是「推理时高效化」：小模型继承大模型的判断质量")
    print("     - 两者正交，真实系统（如某些 SLM）可以同时使用")
    print()
    print("  🎉 实验完成！你已经看到大模型高效化的两条主流路径的真实行为。")
    print()


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：这个实验供两张图使用。

    - ``moe-routing``（ch23）：路由器与专家负载分布。
    - ``moe-activation-ratio``（ch23）：总参数与激活参数的两个预算。

    口径与正文 [1][2][3] 一致：同一个 DenseFFN / MoEFFN、同一套参数账本。
    """
    d_model, d_ff = 256, 1024
    if chart_id == "moe-routing":
        torch.manual_seed(42)
        moe = MoEFFN(d_model, d_ff, n_experts=8, top_k=2)
        x = torch.randn(1, 10, d_model)
        with torch.no_grad():
            moe(x)
            flat = x.reshape(-1, d_model)
            logits = moe.gate(flat)
            weights, indices = torch.topk(logits, moe.top_k, dim=-1)
            weights = F.softmax(weights, dim=-1)
        counts = [int(value) for value in moe.last_top1_counts.tolist()]
        total = sum(counts)
        return {
            "id": "moe-routing",
            "n_experts": 8,
            "top_k": 2,
            "tokens": 10,
            "counts": counts,
            "shares": [round(value / total, 6) for value in counts] if total else [],
            "first_token_experts": [int(value) for value in indices[0].tolist()],
            "first_token_weights": [round(float(value), 6) for value in weights[0].tolist()],
            "expert_params": count_params(moe.experts[0]),
            "total_params": count_params(moe),
        }

    dense = DenseFFN(d_model, d_ff)
    moe = MoEFFN(d_model, d_ff, n_experts=8, top_k=2)
    dense_params = count_params(dense)
    moe_params = count_params(moe)
    expert_params = count_params(moe.experts[0])
    active_params = expert_params * moe.top_k
    return {
        "id": chart_id or "moe-activation-ratio",
        "dense_params": dense_params,
        "moe_params": moe_params,
        "expert_params": expert_params,
        "n_experts": moe.n_experts,
        "top_k": moe.top_k,
        "active_params": active_params,
        "active_ratio": round(active_params / moe_params, 6),
        "dense_ratio": round(dense_params / moe_params, 6),
    }
