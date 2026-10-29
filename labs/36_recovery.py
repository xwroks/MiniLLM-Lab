"""
Lab 36: 可恢复性

实验目标：
- 保存五件套：模型、优化器、调度器、RNG、数据位置
- 用原子写避免半个 checkpoint
- 用"续训 vs 连续训练"逐位对比证明恢复正确
- 看到只恢复模型权重会立刻分叉

用法：
    uv run python labs/36_recovery.py
"""

import hashlib
import tempfile
from pathlib import Path

import torch
import torch.nn as nn
from _common import banner, check, configure_console_output, expect, key_points, next_step

SEED = 3
STEPS = 12
INTERRUPT_AT = 6
BATCH = 8


def build_batches():
    x = torch.linspace(-2.0, 2.0, 64).unsqueeze(1)
    y = 3.0 * x - 1.5 + 0.1 * torch.sin(5.0 * x)
    return [(x[i : i + BATCH], y[i : i + BATCH]) for i in range(0, 64, BATCH)]


def build_model() -> nn.Module:
    return nn.Sequential(nn.Linear(1, 16), nn.Tanh(), nn.Dropout(0.1), nn.Linear(16, 1))


def make_optim(model):
    optimizer = torch.optim.SGD(model.parameters(), lr=0.01, momentum=0.9)
    scheduler = torch.optim.lr_scheduler.StepLR(optimizer, step_size=4, gamma=0.5)
    return optimizer, scheduler


def train_steps(model, optimizer, scheduler, batches, start: int, steps: int):
    losses = []
    position = start
    model.train()
    for _ in range(steps):
        xb, yb = batches[position % len(batches)]
        loss = nn.functional.mse_loss(model(xb), yb)
        optimizer.zero_grad(set_to_none=True)
        loss.backward()
        optimizer.step()
        scheduler.step()
        losses.append(round(float(loss.detach()), 8))
        position += 1
    return losses


def fingerprint(batches) -> str:
    digest = hashlib.sha256()
    for xb, yb in batches:
        digest.update(xb.numpy().tobytes())
        digest.update(yb.numpy().tobytes())
    return digest.hexdigest()[:10]


def save(path: Path, model, optimizer, scheduler, position: int, mark: str):
    payload = {
        "model": model.state_dict(),
        "optimizer": optimizer.state_dict(),
        "scheduler": scheduler.state_dict(),
        "rng": torch.get_rng_state(),
        "position": position,
        "fingerprint": mark,
    }
    temporary = path.with_name(path.name + ".tmp")
    torch.save(payload, temporary)
    temporary.replace(path)


def load(path: Path, expected: str):
    payload = torch.load(path, map_location="cpu", weights_only=True)
    if payload.get("fingerprint") != expected:
        raise ValueError("指纹不一致，拒绝加载")
    return payload


def main():
    configure_console_output()
    banner("Lab 36: 可恢复性")
    print("断电之后还能接着跑，靠的是五件套 + 原子写 + 指纹。")
    print()

    batches = build_batches()
    mark = fingerprint(batches)

    torch.manual_seed(SEED)
    base_model = build_model()
    base_opt, base_sched = make_optim(base_model)
    baseline = train_steps(base_model, base_opt, base_sched, batches, 0, STEPS)
    print(f"[1] 基线 loss：{baseline[0]:.6f} → {baseline[-1]:.6f}")

    torch.manual_seed(SEED)
    model = build_model()
    opt, sched = make_optim(model)
    train_steps(model, opt, sched, batches, 0, INTERRUPT_AT)

    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp) / "ckpt.pth"
        save(path, model, opt, sched, INTERRUPT_AT, mark)
        print(f"[2] 存档 {path.stat().st_size / 1024:.0f} KB（五件套 + 指纹）")

        payload = load(path, mark)
        torch.manual_seed(999)  # 故意用错种子，证明恢复靠 checkpoint 里的 RNG
        resumed_model = build_model()
        resumed_model.load_state_dict(payload["model"])
        resumed_opt, resumed_sched = make_optim(resumed_model)
        resumed_opt.load_state_dict(payload["optimizer"])
        resumed_sched.load_state_dict(payload["scheduler"])
        torch.set_rng_state(payload["rng"])
        resumed = train_steps(
            resumed_model,
            resumed_opt,
            resumed_sched,
            batches,
            payload["position"],
            STEPS - INTERRUPT_AT,
        )

        delta = max(abs(a - b) for a, b in zip(baseline[INTERRUPT_AT:], resumed, strict=True))
        print(f"[3] 续训 vs 连续：最大差值 {delta:.2e}")
        check(delta < 1e-8, "续训与连续训练逐步一致")

        partial = build_model()
        partial.load_state_dict(payload["model"])
        partial_opt, partial_sched = make_optim(partial)
        torch.manual_seed(123)
        partial_losses = train_steps(
            partial, partial_opt, partial_sched, batches, payload["position"], 3
        )
        partial_delta = max(
            abs(a - b) for a, b in zip(baseline[INTERRUPT_AT:][:3], partial_losses, strict=True)
        )
        print(f"[4] 只恢复权重：第一步偏差 {partial_delta:.2e}")
        check(partial_delta > 1e-3, "少存优化器/调度器/RNG 会分叉")

        rejected = False
        try:
            load(path, "deadbeef00")
        except ValueError:
            rejected = True
        check(rejected, "指纹不一致时拒绝加载")

        leftover = list(Path(tmp).glob("*.tmp"))
        check(leftover == [], "原子写不残留临时文件")

    expect(
        [
            "续训与连续训练逐步一致（差 < 1e-8）",
            "只恢复模型权重会立刻分叉",
            "指纹不一致被拒绝",
            "原子写不残留 .tmp 文件",
        ]
    )
    key_points(
        [
            "五件套：模型 / 优化器 / 调度器 / RNG / 数据位置",
            "原子写 = 临时文件 + 同目录 replace",
            "语义指纹拒绝『换了实验』，运行时指纹允许『换台机器』",
            "恢复后不要重新播种，否则 Dropout 掩码全变",
        ]
    )
    print()
    next_step("跑 labs/37_evaluation.py，看看训练完怎么算对指标")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `INTERRUPT_AT` 从 `6` 改成 `3`"""
EXPECT = """最大差值仍为 0，说明恢复与训练长度无关"""
