"""Lab 24: LoRA——只训练一小块低秩增量

实验目标：
- 手写 LoRA 线性层，理解 B @ A 的低秩增量
- 对比全量参数与 LoRA 参数量
- 冻结底座、只训练 LoRA，拟合一个简单目标

用法：
    uv run python labs/24_lora.py
"""

import torch
from _common import check, configure_console_output
from torch import nn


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
    print(
        f"  LoRA 参数量: {model.lora_parameters:,} "
        f"({model.lora_parameters / model.base_parameters:.1%} of base)"
    )
    print()

    # 目标：在冻结底座之上学一个低秩修正
    x = torch.randn(256, 64)
    # 自校验：B 初始为 0，所以 LoRA 在训练前完全不改变底座输出
    check(
        torch.allclose(model.base(x), model(x), atol=1e-6),
        "B 初始化为 0 时 LoRA 输出等于底座输出",
    )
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
    check(
        model.lora_parameters < model.base_parameters,
        "LoRA 参数量远小于底座参数量",
    )
    check(
        float(loss.detach()) < initial,
        "只训练 A/B 也能让 loss 下降",
    )
    print()
    print("结论：LoRA 冻结底座，只更新 A/B 两个小矩阵；")
    print("      秩 r 越小越省参数，但能表达的修正也越有限。")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：LoRA 各 rank 的参数量与占比。

    与正文 [1] 同口径：同一个 LoRALinear、同一个底座 nn.Linear(64, 64)。
    """
    ranks = [2, 4, 8, 16, 32, 64]
    # 真实模型的投影层宽度：底座 4096×4096 才是 0.2%/0.4%/0.8% 那组数字的来源。
    # lab 自己的玩具底座是 64×64，占比会大得多——两者都列出来，正好说明「占比取决于底座」。
    ladders = {}
    for width in (4096, 64):
        base = nn.Linear(width, width)
        base_params = sum(parameter.numel() for parameter in base.parameters())
        rows = []
        for rank in ranks:
            model = LoRALinear(base, rank=rank)
            lora_params = model.lora_parameters
            rows.append(
                {
                    "rank": rank,
                    "lora_params": lora_params,
                    "ratio": round(lora_params / base_params, 8),
                    "percent": round(lora_params / base_params * 100, 4),
                }
            )
        ladders[str(width)] = {"base_params": base_params, "rows": rows}
    return {
        "id": chart_id or "rank-ladder",
        "base_params": ladders["4096"]["base_params"],
        "toy_base_params": ladders["64"]["base_params"],
        "in_features": 4096,
        "out_features": 4096,
        "ladder": ladders["4096"]["rows"],
        "toy_ladder": ladders["64"]["rows"],
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `rank` 从 `4` 改成 `2` / `8`"""
EXPECT = """参数更少/更多，拟合能力变化"""
