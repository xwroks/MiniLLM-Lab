"""
Experiment 03: MoE 与模型蒸馏——大模型的高效化之路

实验目标：
- 理解 MoE（混合专家）：用更多参数但只激活一部分
- 理解模型蒸馏：大模型教小模型
- 对比参数量、计算量和效果
- 看到大模型高效化的两种主流思路

用法：
    uv run python experiments/03_moe_distillation.py
"""

import sys
from pathlib import Path

import torch
import torch.nn as nn
import torch.nn.functional as F

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.output import configure_console_output


class DenseFFN(nn.Module):
    """普通 FFN：所有参数都参与计算。"""
    def __init__(self, d_model: int, d_ff: int):
        super().__init__()
        self.fc1 = nn.Linear(d_model, d_ff)
        self.fc2 = nn.Linear(d_ff, d_model)

    def forward(self, x):
        return self.fc2(F.gelu(self.fc1(x)))


class MoEFFN(nn.Module):
    """MoE FFN：多个专家，每个token只激活top-k个。"""
    def __init__(self, d_model: int, d_ff: int, n_experts: int = 8, top_k: int = 2):
        super().__init__()
        self.n_experts = n_experts
        self.top_k = top_k
        self.experts = nn.ModuleList([
            nn.Sequential(nn.Linear(d_model, d_ff), nn.GELU(), nn.Linear(d_ff, d_model))
            for _ in range(n_experts)
        ])
        self.gate = nn.Linear(d_model, n_experts)

    def forward(self, x):
        # x: (batch, seq, d_model)
        batch, seq, d = x.shape
        x_flat = x.view(-1, d)
        # 路由器：选 top-k 专家
        gate_logits = self.gate(x_flat)
        top_k_weights, top_k_indices = torch.topk(gate_logits, self.top_k, dim=-1)
        top_k_weights = F.softmax(top_k_weights, dim=-1)
        # 简化：只取第一个专家（完整MoE需要分散处理）
        expert_idx = top_k_indices[:, 0]
        output = torch.zeros_like(x_flat)
        for i in range(self.n_experts):
            mask = expert_idx == i
            if mask.any():
                output[mask] = self.experts[i](x_flat[mask]) * top_k_weights[mask, 0:1]
        return output.view(batch, seq, d)


def count_params(model: nn.Module) -> int:
    return sum(p.numel() for p in model.parameters())


def main():
    configure_console_output()
    print("=" * 60)
    print("  Experiment 03: MoE 与模型蒸馏")
    print("=" * 60)
    print()
    print("大模型越来越大，显存和计算量成了瓶颈。")
    print("MoE 和蒸馏是两种主流的高效化思路。")
    print()

    # [1] 稠密模型 vs MoE 模型
    print("[1] 稠密模型 vs MoE 模型")
    print()
    d_model, d_ff = 256, 1024

    dense = DenseFFN(d_model, d_ff)
    moe = MoEFFN(d_model, d_ff, n_experts=8, top_k=2)

    dense_params = count_params(dense)
    moe_params = count_params(moe)

    print(f"  配置: d_model={d_model}, d_ff={d_ff}")
    print()
    print(f"  稠密 FFN:")
    print(f"    参数量: {dense_params:,}")
    print(f"    每个token激活: 全部参数")
    print()
    print(f"  MoE FFN (8专家, top-2):")
    print(f"    总参数量: {moe_params:,}（是稠密的 {moe_params/dense_params:.1f} 倍）")
    print(f"    每个token激活: 只有2个专家（约 {2/8*100:.0f}% 的参数）")
    print()
    print("  MoE 的核心思想：总参数多，但每个token只算一小部分。")
    print("  这样可以用更大的模型，而计算量只增加一点点。")
    print()

    # [2] MoE 的实际运行
    print("[2] MoE 实际运行")
    print()
    x = torch.randn(1, 10, d_model)
    with torch.no_grad():
        out_dense = dense(x)
        out_moe = moe(x)
    print(f"  输入形状: {x.shape}")
    print(f"  稠密输出形状: {out_dense.shape}")
    print(f"  MoE输出形状: {out_moe.shape}（形状相同，可以直接替换）")
    print()

    # [3] 路由器的作用
    print("[3] 路由器——决定每个token找哪个专家")
    print()
    print("  MoE 有一个路由器（gate）：")
    print("  输入token → 路由器 → 输出每个专家的分数 → 选top-k")
    print()
    print("  路由器学会了：")
    print("  - 数学问题 → 找擅长数学的专家")
    print("  - 代码问题 → 找擅长代码的专家")
    print("  - 语言问题 → 找擅长语言的专家")
    print()
    print("  代表模型：Mixtral 8x7B（8个专家，每个token激活2个）")
    print("  总参数47B，但每次只激活约13B，效果接近47B稠密模型。")
    print()

    # [4] 模型蒸馏
    print("[4] 模型蒸馏——大模型教小模型")
    print()
    print("  蒸馏的思路：")
    print("  1. 训练一个大模型（教师），效果很好但推理慢")
    print("  2. 用大模型的输出（软标签）训练小模型（学生）")
    print("  3. 小模型学到了大模型的知识，但参数少、推理快")
    print()
    print("  软标签 vs 硬标签：")
    print("  硬标签：正确答案是「猫」（one-hot: [0,0,1,0,0]）")
    print("  软标签：大模型输出「猫 90%, 狗 5%, 兔子 3%, ...」")
    print()
    print("  软标签包含更多信息：猫和狗比猫和汽车更像。")
    print("  学生模型从软标签中学到的泛化能力更强。")
    print()

    # [5] 蒸馏损失
    print("[5] 蒸馏损失计算")
    print()
    # 模拟教师和学生的输出
    torch.manual_seed(42)
    teacher_logits = torch.randn(1, 100)  # 教师模型输出
    student_logits = torch.randn(1, 100, requires_grad=True)  # 学生模型输出
    labels = torch.tensor([42])  # 真实标签

    temperature = 2.0
    # 蒸馏损失：学生和教师的软标签之间的交叉熵
    distill_loss = F.kl_div(
        F.log_softmax(student_logits / temperature, dim=-1),
        F.softmax(teacher_logits / temperature, dim=-1),
        reduction="batchmean",
    ) * (temperature ** 2)
    # 任务损失：学生和真实标签之间的交叉熵
    task_loss = F.cross_entropy(student_logits, labels)
    # 总损失 = α × 蒸馏损失 + (1-α) × 任务损失
    alpha = 0.7
    total_loss = alpha * distill_loss + (1 - alpha) * task_loss

    print(f"  教师输出: 100个类别的logits")
    print(f"  学生输出: 100个类别的logits")
    print(f"  温度 T = {temperature}（软化概率分布）")
    print(f"  蒸馏损失 (KL散度): {distill_loss.item():.4f}")
    print(f"  任务损失 (交叉熵): {task_loss.item():.4f}")
    print(f"  总损失 = {alpha}×蒸馏 + {1-alpha}×任务 = {total_loss.item():.4f}")
    print()

    # [6] 两种方法对比
    print("[6] MoE vs 蒸馏对比")
    print()
    print(f"  {'维度':<10} {'MoE':<20} {'蒸馏':<20}")
    print(f"  {'-'*10}-+-{'-'*20}-+-{'-'*20}")
    print(f"  {'思路':<10} {'训练时就用大模型':<20} {'大模型教小模型':<20}")
    print(f"  {'参数量':<10} {'总参数大，激活少':<20} {'学生模型参数少':<20}")
    print(f"  {'推理速度':<10} {'较快（只算部分）':<20} {'快（模型小）':<20}")
    print(f"  {'训练成本':<10} {'高（需要路由器）':<20} {'中（先训大模型）':<20}")
    print(f"  {'代表':<10} {'Mixtral, GShard':<20} {'DistilBERT, GPT-4o mini':<20}")
    print()

    # [7] 实际建议
    print("[7] 实际建议")
    print()
    print("  本项目是教学项目，用的是稠密模型（简单易懂）。")
    print("  如果你想进一步探索：")
    print("  1. 把 pipeline/model/architecture.py 中的 FFN 换成 MoE")
    print("  2. 训练一个大模型，然后蒸馏出一个小模型")
    print("  3. 对比推理速度和效果")
    print()
    print("  8GB显存建议：")
    print("  - 稠密模型：d_model=512, n_layer=6, 约10M参数")
    print("  - MoE模型：d_model=512, 8专家top-2, 总参数约40M，激活约10M")
    print()

    # 自检
    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print("  1. MoE：总参数多，但每个token只激活top-k个专家")
    print("  2. 蒸馏：用大模型的软标签训练小模型")
    print("  3. 软标签比硬标签包含更多信息")
    print("  4. 两种方法都是为了在有限算力下获得更好的效果")
    print()
    print("  💡 关键理解：")
    print("     - MoE 是训练时的高效化（参数多但计算少）")
    print("     - 蒸馏是推理时的高效化（模型小但效果好）")
    print("     - 大模型的未来趋势：更大 + 更高效")
    print()
    print("  🎉 所有实验完成！你已经掌握了大模型的核心概念和优化技巧。")
    print()


if __name__ == "__main__":
    main()
