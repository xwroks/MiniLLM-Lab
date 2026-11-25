"""分布式训练 toy：两个 worker 的梯度平均与参数分片算术（CPU）。

不是 DDP/FSDP 实现，也不启动多进程；它只演示两个事实：
1. 两个 micro-batch 的梯度平均 ≈ 一个更大的 batch 的梯度；
2. 参数分片后每张卡只保存 1/world_size 的参数。
"""

from __future__ import annotations

import torch
from torch import nn

torch.manual_seed(7)
torch.set_num_threads(1)


DIM = 16


def make_data() -> tuple[torch.Tensor, torch.Tensor]:
    x = torch.randn(32, DIM)
    true_w = torch.randn(DIM, 1)
    y = x @ true_w + 0.05 * torch.randn(32, 1)
    return x, y


def grads(model: nn.Module, x: torch.Tensor, y: torch.Tensor) -> list[torch.Tensor]:
    model.zero_grad()
    loss = ((model(x) - y) ** 2).mean()
    loss.backward()
    return [param.grad.detach().clone() for param in model.parameters()]


def main() -> None:
    print("分布式 toy：梯度平均与参数分片（CPU simulation）")
    print("=" * 56)
    x, y = make_data()
    model = nn.Linear(DIM, 1, bias=False)
    full = grads(model, x, y)
    left = grads(model, x[:16], y[:16])
    right = grads(model, x[16:], y[16:])
    averaged = [(a + b) / 2 for a, b in zip(left, right, strict=True)]

    print(f"全 batch 梯度范数: {full[0].norm().item():.6f}")
    print(f"两个 worker 平均梯度范数: {averaged[0].norm().item():.6f}")
    close = all(torch.allclose(a, b, atol=1e-6) for a, b in zip(full, averaged, strict=True))
    print(f"梯度平均与全 batch 等价: {close}")
    print()
    params = sum(p.numel() for p in model.parameters())
    for world in (1, 2, 4):
        shard = (params + world - 1) // world
        print(f"world_size={world}: 总参数 {params}，每卡最多 {shard} 个参数")
    print()
    print(
        "结论：data parallel 先各自反向，再 all-reduce 平均梯度；FSDP/ZeRO 进一步切参数与优化器状态。"
    )
    print("边界：这是 CPU 模拟，不是真实多卡通信；真实 DDP 需要多进程/NCCL。")


if __name__ == "__main__":
    main()
