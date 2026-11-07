"""
第 5 步示例：训练内核（真梯度 + 累积 + 学习率调度）。

运行：
    uv run python docs/build/examples/step05_train.py

验证三件事：
1. 训练确实让 loss 下降；
2. 梯度累积（micro 2）与一次性大 batch 的梯度一致；
3. warmup + cosine 的学习率曲线符合预期。
"""

from __future__ import annotations

import math

import torch
import torch.nn as nn

SEED = 0
ACCUM = 2
BASE_LR = 1e-2
WARMUP = 10
TOTAL_UPDATES = 40


def build_data(count: int = 128):
    generator = torch.Generator().manual_seed(SEED)
    x = torch.randn(count, 4, generator=generator)
    y = (3.0 * x[:, 0] - 2.0 * x[:, 1] + 0.5 * x[:, 2]).unsqueeze(1)
    return x, y


def build_model() -> nn.Module:
    torch.manual_seed(SEED)
    return nn.Sequential(nn.Linear(4, 16), nn.Tanh(), nn.Linear(16, 1))


def get_lr(step: int, total: int, base_lr: float, warmup: int) -> float:
    """1 起步号：step=1 时已有非零学习率。"""
    if step <= warmup:
        return base_lr * step / max(1, warmup)
    progress = (step - warmup) / max(1, total - warmup)
    cosine = 0.5 * (1.0 + math.cos(math.pi * min(1.0, progress)))
    return base_lr * (0.1 + 0.9 * cosine)


def grads_full_batch(model, x, y) -> list[torch.Tensor]:
    model.zero_grad(set_to_none=True)
    loss = nn.functional.mse_loss(model(x), y)
    loss.backward()
    return [p.grad.detach().clone() for p in model.parameters()]


def grads_accumulated(model, x, y, accum: int) -> list[torch.Tensor]:
    model.zero_grad(set_to_none=True)
    chunks = torch.chunk(x, accum)
    labels = torch.chunk(y, accum)
    for chunk, label in zip(chunks, labels, strict=True):
        # 关键：除以累积步数，保证与整批平均损失等价
        loss = nn.functional.mse_loss(model(chunk), label) / accum
        loss.backward()
    return [p.grad.detach().clone() for p in model.parameters()]


def train(steps: int = 200) -> tuple[float, float]:
    x, y = build_data()
    model = build_model()
    optimizer = torch.optim.Adam(model.parameters(), lr=0.01)
    batch = 16

    initial = None
    for step in range(steps):
        index = (step * batch) % len(x)
        xb, yb = x[index : index + batch], y[index : index + batch]
        if len(xb) == 0:
            continue
        loss = nn.functional.mse_loss(model(xb), yb)
        if initial is None:
            initial = float(loss.detach())
        optimizer.zero_grad(set_to_none=True)
        loss.backward()
        torch.nn.utils.clip_grad_norm_(model.parameters(), 1.0)
        optimizer.step()
    return float(initial), float(loss.detach())


def main() -> int:
    print("=" * 62)
    print("  第 5 步：训练内核")
    print("=" * 62)
    print()

    x, y = build_data()

    # [1] 梯度累积等价性
    model = build_model()
    full = grads_full_batch(model, x, y)
    accum = grads_accumulated(model, x, y, ACCUM)
    max_diff = max(float((a - b).abs().max()) for a, b in zip(full, accum, strict=True))
    print(f"[1] 梯度等价性：micro×{ACCUM} vs 整批，最大差值 {max_diff:.2e}")
    assert max_diff < 1e-6, "累积梯度应与整批一致"

    # [2] 学习率曲线
    lrs = [get_lr(step, TOTAL_UPDATES, BASE_LR, WARMUP) for step in range(1, TOTAL_UPDATES + 1)]
    print(f"[2] 学习率：首步 {lrs[0]:.6f}，warmup 末 {lrs[WARMUP - 1]:.6f}，末步 {lrs[-1]:.6f}")
    assert lrs[0] > 0, "第一次更新不能是 0 学习率"
    assert abs(lrs[WARMUP - 1] - BASE_LR) < 1e-9, "warmup 结束应达到 base_lr"
    assert abs(lrs[-1] - 0.1 * BASE_LR) < 1e-6, "末尾应衰减到 base_lr 的 10%"

    # [3] 真实训练
    initial, final = train()
    print(f"[3] 训练 loss：{initial:.4f} → {final:.4f}")
    assert final < initial * 0.5, "训练 200 步后 loss 应至少减半"

    print()
    print("✅ 内核通过：梯度等价、学习率形状、loss 下降")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
