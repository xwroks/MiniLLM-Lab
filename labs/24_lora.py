"""Lab 24: LoRA——只训练一小块低秩增量

实验目标：
- 手写 LoRA 线性层，理解 B @ A 的低秩增量
- 对比全量参数与 LoRA 参数量
- 冻结底座、只训练 LoRA，拟合一个简单目标

用法：
    uv run python labs/24_lora.py
"""

import sys
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

import torch
from torch import nn

from core.output import configure_console_output


class LoRALinear(nn.Module):
    def __init__(self, base: nn.Linear, rank: int = 2, alpha: float = 1.0):
        super().__init__()
        self.base = base
        for parameter in self.base.parameters():
            parameter.requires_grad = False
        self.rank = rank
        self.scale = alpha / rank
        self.a = nn.Parameter(torch.randn(rank, base.in_features) * 0.01)
        self.b = nn.Parameter(torch.zeros(base.out_features, rank))

    def forward(self, x: torch.Tensor) -> torch.Tensor:
        return self.base(x) + (x @ self.a.T @ self.b.T) * self.scale

    @property
    def lora_parameters(self) -> int:
        return self.a.numel() + self.b.numel()

    @property
    def base_parameters(self) -> int:
        return sum(parameter.numel() for parameter in self.base.parameters())


def main():
    configure_console_output()
    torch.manual_seed(0)
    print("=" * 62)
    print("  Lab 24: LoRA 低秩微调")
    print("=" * 62)
    print()

    base = nn.Linear(64, 64)
    model = LoRALinear(base, rank=4)
    print(f"  底座参数量: {model.base_parameters:,}")
    print(f"  LoRA 参数量: {model.lora_parameters:,} "
          f"({model.lora_parameters / model.base_parameters:.1%} of base)")
    print()

    # 目标：在冻结底座之上学一个低秩修正
    x = torch.randn(256, 64)
    target = torch.tanh(x @ torch.randn(64, 64) * 0.1)
    optimizer = torch.optim.Adam([model.a, model.b], lr=0.05)
    initial = None
    for step in range(201):
        prediction = model(x)
        loss = nn.functional.mse_loss(prediction, target)
        if initial is None:
            initial = float(loss.detach())
        optimizer.zero_grad()
        loss.backward()
        optimizer.step()
        if step % 50 == 0:
            print(f"  step={step:3d}  loss={float(loss.detach()):.6f}")
    print(f"  loss: {initial:.6f} -> {float(loss.detach()):.6f}")
    print()
    print("结论：LoRA 冻结底座，只更新 A/B 两个小矩阵；")
    print("      秩 r 越小越省参数，但能表达的修正也越有限。")


if __name__ == "__main__":
    main()
