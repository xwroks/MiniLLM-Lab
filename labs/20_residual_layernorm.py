"""
Lab 20: 残差连接与 LayerNorm

实验目标：
- 看到「深层网络难训练」：梯度从最后一层传回第一层时会衰减
- 理解残差连接为什么能让梯度「抄近路」
- 理解 LayerNorm 为什么能让每层输入保持稳定尺度
- 对比三种结构：裸堆叠 / 残差 / 残差 + LayerNorm

用法：
    uv run python labs/20_residual_layernorm.py
"""

import torch
import torch.nn as nn
from _common import banner, check, configure_console_output, key_points, next_step


class Block(nn.Module):
    """一层「线性 + 激活」，可选残差与 LayerNorm。"""

    def __init__(self, hidden: int, use_residual: bool, use_norm: bool):
        super().__init__()
        self.linear = nn.Linear(hidden, hidden)
        self.norm = nn.LayerNorm(hidden) if use_norm else nn.Identity()
        self.use_residual = use_residual
        self.activation = nn.Tanh()

    def forward(self, x: torch.Tensor) -> torch.Tensor:
        out = self.activation(self.linear(x))
        if self.use_residual:
            out = x + out
        return self.norm(out)


class DeepStack(nn.Module):
    def __init__(self, hidden: int, depth: int, use_residual: bool, use_norm: bool):
        super().__init__()
        self.blocks = nn.ModuleList([Block(hidden, use_residual, use_norm) for _ in range(depth)])
        self.head = nn.Linear(hidden, hidden)

    def forward(self, x: torch.Tensor) -> torch.Tensor:
        for block in self.blocks:
            x = block(x)
        return self.head(x)


def run_case(
    name: str, use_residual: bool, use_norm: bool, inputs: torch.Tensor, targets: torch.Tensor
) -> tuple[float, float]:
    """训练一个 40 层堆叠，返回 (首层梯度范数, 最终 loss)。"""
    torch.manual_seed(42)
    model = DeepStack(hidden=32, depth=40, use_residual=use_residual, use_norm=use_norm)
    optimizer = torch.optim.Adam(model.parameters(), lr=1e-3)
    criterion = nn.MSELoss()

    first_grad_norm = 0.0
    loss_value = 0.0
    for step in range(80):
        optimizer.zero_grad()
        loss = criterion(model(inputs), targets)
        loss.backward()
        if step == 0:
            first_grad_norm = model.blocks[0].linear.weight.grad.norm().item()
        optimizer.step()
        loss_value = loss.item()

    print(f"  {name:<18} 首层梯度范数={first_grad_norm:.6f}   最终 loss={loss_value:.6f}")
    return first_grad_norm, loss_value


def main():
    configure_console_output()
    banner("Lab 20: 残差连接与 LayerNorm")
    print("把 40 层网络直接叠起来，会发生什么？")
    print("这个实验用同一个任务，对比三种深层结构的训练表现。")
    print()

    torch.manual_seed(0)
    inputs = torch.randn(64, 32)
    targets = torch.randn(64, 32)

    print("[1] 同一任务、同一初始化，只改结构")
    print()
    plain_grad, plain_loss = run_case("裸堆叠（无残差）", False, False, inputs, targets)
    residual_grad, residual_loss = run_case("仅残差", True, False, inputs, targets)
    normed_grad, normed_loss = run_case("残差 + LayerNorm", True, True, inputs, targets)
    print()
    print("  没有残差时，梯度要穿过 40 层连乘，首层梯度通常明显更小；")
    print("  残差提供了一条「直通」路径，让梯度可以直接回传。")
    print("  LayerNorm 则把每层输入拉回稳定尺度，避免激活值爆炸/消失。")
    print()

    # 这一段就是上面「你应该看到」的机器校验：结论漂移时以非零码退出
    check(plain_grad < 1e-3, "裸堆叠的首层梯度几乎传不回去（< 1e-3）")
    check(residual_grad > plain_grad * 100, "加残差后首层梯度明显恢复（> 100 倍）")
    check(residual_loss < plain_loss, "加残差后最终 loss 更低")

    # [2] 激活值尺度：LayerNorm 的作用
    print("[2] LayerNorm 如何稳定激活尺度")
    print()
    torch.manual_seed(1)
    x = torch.randn(64, 32)
    normed_stds = []
    for scale in (1.0, 50.0):
        raw = x * scale
        normed = nn.LayerNorm(32)(raw)
        normed_stds.append(float(normed.detach().std()))
        print(
            f"  输入放大 {scale:>4.0f} 倍：原始激活 std={raw.std().item():8.3f}，"
            f"LayerNorm 后 std={normed.std().item():.3f}"
        )
    print()
    print("  LayerNorm 对每个样本做归一化：减均值、除标准差，再缩放平移。")
    print("  所以无论上一层输出多大，下一层看到的尺度都差不多。")
    print()
    check(all(abs(value - 1.0) < 0.05 for value in normed_stds), "LayerNorm 后 std 稳定在 1 附近")

    # [3] 自检
    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print("  1. 「裸堆叠」的首层梯度范数接近 0（梯度传不回去）")
    print("  2. 加残差后首层梯度明显恢复，最终 loss 大幅下降")
    print("  3. LayerNorm 让激活标准差稳定在 1 附近，与输入放大倍数无关")
    print("     （本例任务简单，加 LN 的最终 loss 不一定更低；它的价值在于深层/大模型下的稳定性）")
    print()
    key_points(
        [
            "残差 = 让信息/梯度有一条不经过变换的直通路",
            "LayerNorm = 把每层输入稳定在相近尺度",
            "两者一起，才让几十上百层的 Transformer 可训练",
        ]
    )
    print()
    next_step("跑 labs/21_sparse_attention.py，看长序列下的注意力开销")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `use_norm` 改成 `False`"""
EXPECT = """激活尺度不稳定，深层梯度更抖"""
