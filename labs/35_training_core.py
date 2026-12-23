"""
Lab 35: 训练内核

实验目标：
- 跑通一次完整更新：清零 → 前向 → 损失 → 反向 → 裁剪 → 更新
- 证明梯度累积与整批梯度等价（loss 要除以累积步数）
- 看到 warmup + cosine 的学习率形状，以及"首步为 0"的坑

用法：
    uv run python labs/35_training_core.py
"""

import math

import torch
import torch.nn as nn
from _common import banner, check, configure_console_output, expect, key_points, next_step

SEED = 0
ACCUM = 2
BASE_LR = 1e-2
WARMUP = 10
TOTAL = 40


def build_data(count: int = 128):
    generator = torch.Generator().manual_seed(SEED)
    x = torch.randn(count, 4, generator=generator)
    y = (3.0 * x[:, 0] - 2.0 * x[:, 1] + 0.5 * x[:, 2]).unsqueeze(1)
    return x, y


def build_model() -> nn.Module:
    torch.manual_seed(SEED)
    return nn.Sequential(nn.Linear(4, 16), nn.Tanh(), nn.Linear(16, 1))


def get_lr(step: int, total: int, base_lr: float, warmup: int) -> float:
    if step <= warmup:
        return base_lr * step / max(1, warmup)
    progress = (step - warmup) / max(1, total - warmup)
    cosine = 0.5 * (1.0 + math.cos(math.pi * min(1.0, progress)))
    return base_lr * (0.1 + 0.9 * cosine)


def grads_full(model, x, y):
    model.zero_grad(set_to_none=True)
    nn.functional.mse_loss(model(x), y).backward()
    return [p.grad.detach().clone() for p in model.parameters()]


def grads_accum(model, x, y, accum: int):
    model.zero_grad(set_to_none=True)
    for xb, yb in zip(torch.chunk(x, accum), torch.chunk(y, accum), strict=True):
        (nn.functional.mse_loss(model(xb), yb) / accum).backward()
    return [p.grad.detach().clone() for p in model.parameters()]


def train(steps: int = 200):
    x, y = build_data()
    model = build_model()
    optimizer = torch.optim.Adam(model.parameters(), lr=0.01)
    batch = 16
    initial = None
    loss = None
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


def main():
    configure_console_output()
    banner("Lab 35: 训练内核")
    print("假 loss 换成真梯度：一次更新只有七步，漏一步就出问题。")
    print()

    x, y = build_data()
    model = build_model()
    full = grads_full(model, x, y)
    accum = grads_accum(model, x, y, ACCUM)
    max_diff = max(float((a - b).abs().max()) for a, b in zip(full, accum, strict=True))
    print(f"[1] 累积×{ACCUM} vs 整批：最大梯度差 {max_diff:.2e}")
    check(max_diff < 1e-6, "梯度累积与整批等价")

    lrs = [get_lr(step, TOTAL, BASE_LR, WARMUP) for step in range(1, TOTAL + 1)]
    print(f"[2] lr：首步 {lrs[0]:.6f}，warmup 末 {lrs[WARMUP - 1]:.6f}，末步 {lrs[-1]:.6f}")
    check(lrs[0] > 0, "第一次更新学习率不为 0")
    check(abs(lrs[WARMUP - 1] - BASE_LR) < 1e-9, "warmup 结束达到 base_lr")
    check(abs(lrs[-1] - 0.1 * BASE_LR) < 1e-6, "末尾衰减到 10%")

    initial, final = train()
    print(f"[3] 训练 loss：{initial:.4f} → {final:.4f}")
    check(final < initial * 0.5, "200 步后 loss 至少减半")

    expect(
        [
            "梯度累积与整批梯度一致（差 < 1e-6）",
            "首步学习率不为 0，warmup 末到 base_lr，末尾到 10%",
            "训练 200 步 loss 至少减半",
        ]
    )
    key_points(
        [
            "一次更新七步：zero → forward → loss → backward → clip → step → zero",
            "累积时 loss 要除以步数，否则等效放大学习率",
            "warmup 防初期震荡，cosine 让后期小步收敛",
            "裁剪必须在 unscale 之后（fp16 场景）",
        ]
    )
    print()
    next_step()


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：warmup + cosine 的学习率曲线与梯度累积的等价性。

    与正文同口径：同一个 get_lr、同一份 ACCUM / WARMUP / TOTAL。
    """
    # 图表画的是实际训练更新步：step 1..TOTAL，第一次更新的 lr 不为 0。
    lr_curve = [[step, get_lr(step, TOTAL, BASE_LR, WARMUP)] for step in range(1, TOTAL + 1)]
    x, y = build_data()
    model = build_model()
    full = grads_full(model, x, y)
    accum = grads_accum(model, x, y, ACCUM)
    diff = max(float((a - b).abs().max()) for a, b in zip(full, accum, strict=True))
    return {
        "id": chart_id or "design-lr-warmup",
        "lr_curve": [[step, round(value, 8)] for step, value in lr_curve],
        "base_lr": BASE_LR,
        "warmup": WARMUP,
        "total": TOTAL,
        "accum": ACCUM,
        # float32 下这个差值约 3.6e-7～4.8e-7，取决于平台 BLAS 求和顺序；
        # 按 6 位小数归零（与正文「差 < 1e-6」的等价标准一致），快照不绑定算力平台。
        "grad_diff": round(diff, 6),
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `ACCUM` 从 `2` 改成 `4`"""
EXPECT = """梯度等价性仍成立，但每个 micro batch 更小"""
