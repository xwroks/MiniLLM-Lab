"""
Step 5 example: the training core (real gradients + accumulation + learning-rate schedule).

Usage:
    uv run python docs/build/examples-en/step05_train.py

It verifies three things:
1. Training really lowers the loss;
2. Accumulated gradients (micro 2) match one full batch;
3. The warmup + cosine learning-rate curve behaves as expected.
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
    """1-based step: step=1 already has a nonzero learning rate."""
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
        # Key: divide by the number of accumulation steps to match the full-batch average loss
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
    print("  Step 5: Training core")
    print("=" * 62)
    print()

    x, y = build_data()

    # [1] Gradient-accumulation equivalence
    model = build_model()
    full = grads_full_batch(model, x, y)
    accum = grads_accumulated(model, x, y, ACCUM)
    max_diff = max(float((a - b).abs().max()) for a, b in zip(full, accum, strict=True))
    print(f"[1] Gradient equivalence: micro×{ACCUM} vs full batch, max diff {max_diff:.2e}")
    assert max_diff < 1e-6, "Accumulated gradients should match the full batch"

    # [2] Learning-rate curve
    lrs = [get_lr(step, TOTAL_UPDATES, BASE_LR, WARMUP) for step in range(1, TOTAL_UPDATES + 1)]
    print(
        f"[2] lr: first step {lrs[0]:.6f}, end of warmup {lrs[WARMUP - 1]:.6f}, "
        f"last step {lrs[-1]:.6f}"
    )
    assert lrs[0] > 0, "The first update cannot have a 0 learning rate"
    assert abs(lrs[WARMUP - 1] - BASE_LR) < 1e-9, "warmup should end at base_lr"
    assert abs(lrs[-1] - 0.1 * BASE_LR) < 1e-6, "The end should decay to 10% of base_lr"

    # [3] Real training
    initial, final = train()
    print(f"[3] Training loss: {initial:.4f} → {final:.4f}")
    assert final < initial * 0.5, "After 200 steps the loss should at least halve"

    print()
    print("✅ Core passed: gradient equivalence, learning-rate shape, loss decrease")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
