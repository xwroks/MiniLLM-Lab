"""Lab 24: LoRA——只训练一小块低秩增量

实验目标：
- 手写 LoRA 线性层，理解 B @ A 的低秩增量
- 对比全量参数与 LoRA 参数量
- 冻结底座、只训练 LoRA，拟合一个简单目标
- 在 rank 2/8/16/64 上观察参数与 loss 的变化，理解 rank=64 时玩具底座的占比失真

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


def make_dataset(seed: int = 0) -> tuple[torch.Tensor, torch.Tensor]:
    """固定同一份输入与目标，让不同 rank 的最终 loss 可以横向比较。"""
    generator = torch.Generator().manual_seed(seed)
    x = torch.randn(256, 64, generator=generator)
    target = torch.tanh(x @ torch.randn(64, 64, generator=generator) * 0.1)
    return x, target


def run_rank(
    rank: int,
    steps: int = 200,
    seed: int = 0,
    x: torch.Tensor | None = None,
    target: torch.Tensor | None = None,
) -> dict:
    """训练一个 rank 的 LoRA，返回参数与 loss 轨迹。

    断言只要求“loss 下降”和“参数量符合 2·r·d”，不要求 LoRA 参数小于底座：
    玩具底座只有 64×64，rank=64 时 adapter 反而更大。这个反例本身是教学点，
    不能让它把章节要求的合法 rank 练习打断。
    """
    if x is None or target is None:
        x, target = make_dataset(seed)
    torch.manual_seed(seed)
    base = nn.Linear(64, 64)
    model = LoRALinear(base, rank=rank)
    optimizer = torch.optim.Adam([model.a, model.b], lr=0.05)

    initial = None
    final = None
    for step in range(steps + 1):
        prediction = model(x)
        loss = nn.functional.mse_loss(prediction, target)
        if initial is None:
            initial = float(loss.detach())
        optimizer.zero_grad()
        loss.backward()
        optimizer.step()
        final = float(loss.detach())
        if steps and step % 50 == 0:
            print(f"    rank={rank:2d} step={step:3d}  loss={final:.6f}")

    return {
        "rank": rank,
        "base_params": model.base_parameters,
        "lora_params": model.lora_parameters,
        "ratio": model.lora_parameters / model.base_parameters,
        "initial_loss": initial,
        "final_loss": final,
    }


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
    print("  注意：这里的底座只有 64×64；正文 0.39% 的口径对应 4096×4096 的单层投影。")
    print()

    x, target = make_dataset(seed=0)
    # 自校验：B 初始为 0，所以 LoRA 在训练前完全不改变底座输出
    check(
        torch.allclose(model.base(x), model(x), atol=1e-6),
        "B 初始化为 0 时 LoRA 输出等于底座输出",
    )

    print("[1] rank 阶梯：2/4/8/16/64 的参数量与同一目标下的 loss")
    results = []
    for rank in (2, 4, 8, 16, 64):
        result = run_rank(rank, steps=200, seed=0, x=x, target=target)
        results.append(result)
        print(
            f"    rank={rank:<2d}  LoRA 参数={result['lora_params']:>5,}  "
            f"占玩具底座={result['ratio']:.1%}  "
            f"loss: {result['initial_loss']:.4f} -> {result['final_loss']:.4f}"
        )
    print()

    for result in results:
        check(
            result["lora_params"] == 2 * result["rank"] * 64,
            f"rank={result['rank']} 的 LoRA 参数量等于 2·r·d",
        )
        check(
            result["final_loss"] < result["initial_loss"],
            f"rank={result['rank']} 只训练 A/B 也能让 loss 下降",
        )

    rank4 = next(result for result in results if result["rank"] == 4)
    print()
    print("结论：LoRA 冻结底座，只更新 A/B 两个小矩阵；")
    print("      rank 决定子空间宽度。占比取决于 r/d：")
    print("      4096×4096 单层上 r=8 只占 0.39%，而 64×64 玩具底座上 r=4 就有 12.3%；")
    print("      rank=64 在玩具底座上甚至超过底座参数量，说明“占比小”不是无条件的。")
    print(f"      rank=4 示例的最终 loss：{rank4['final_loss']:.6f}。")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：LoRA 各 rank 的参数量与占比。

    与正文 [1] 同口径：同一个 LoRALinear、同一个底座 nn.Linear(64, 64)。
    4096 宽度的阶梯用于说明单层投影的占比，64 宽度用于说明玩具实验为什么占比更高。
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
TASK = """把 `rank` 从 `4` 改成 `2` / `8` / `16` / `64`"""
EXPECT = """参数按 2·r·d 线性增长；玩具底座上 rank=64 的 adapter 反而更大"""
