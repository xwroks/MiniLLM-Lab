"""
Lab 36: 可恢复性

实验目标：
- 保存五件套：模型、优化器、调度器、RNG、数据位置
- 用原子写避免半个 checkpoint
- 用"续训 vs 连续训练"逐位对比证明恢复正确
- 看到只恢复模型权重会立刻分叉
- 用受控开关比较"保存了 RNG 但恢复时跳过 restore"与"装回 RNG"

用法：
    uv run python labs/36_recovery.py
"""

import copy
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
# 「改一改」开关：存档里始终保存 RNG，这里只控制恢复时要不要把它装回去。
# False = 受控反例；True = 恢复 RNG 后应与连续训练重新一致。
RNG_RESTORE_IN_EXPERIMENT = False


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


def resume(payload, *, restore_rng: bool):
    """恢复模型/优化器/调度器；RNG 是否装回由受控开关决定。

    不管 restore_rng 是什么，存档里都保留了 ``rng`` 字段，所以实验不会
    因为 KeyError 终止——我们观察的是“有没有恢复”造成的分叉。
    """
    torch.manual_seed(999)  # 故意用错种子，证明恢复靠 checkpoint 里的 RNG
    model = build_model()
    model.load_state_dict(copy.deepcopy(payload["model"]))
    optimizer, scheduler = make_optim(model)
    # deepcopy 很关键：optimizer.load_state_dict 在 dtype/device 不变时会
    # 直接复用传入的张量；若复用 payload，下一次训练会把存档里的动量改掉，
    # 后面的受控实验就再也载不回同一个恢复点。
    optimizer.load_state_dict(copy.deepcopy(payload["optimizer"]))
    scheduler.load_state_dict(copy.deepcopy(payload["scheduler"]))
    if restore_rng:
        torch.set_rng_state(payload["rng"])
    return model, optimizer, scheduler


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
        resumed_model, resumed_opt, resumed_sched = resume(payload, restore_rng=True)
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

        skipped_model, skipped_opt, skipped_sched = resume(
            payload, restore_rng=RNG_RESTORE_IN_EXPERIMENT
        )
        skipped = train_steps(
            skipped_model, skipped_opt, skipped_sched, batches, payload["position"], 3
        )
        skipped_delta = max(
            abs(a - b) for a, b in zip(baseline[INTERRUPT_AT:][:3], skipped, strict=True)
        )
        if RNG_RESTORE_IN_EXPERIMENT:
            print(f"[5] 恢复 RNG：第一步偏差 {skipped_delta:.2e}")
            check(skipped_delta < 1e-8, "恢复 RNG 后与连续训练重新一致")
        else:
            print(f"[5] 保存了 RNG 但跳过 restore：第一步偏差 {skipped_delta:.2e}")
            check(skipped_delta > 1e-3, "跳过 RNG restore 会立刻分叉")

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
            "保存了 RNG 但恢复时跳过 restore 会立刻分叉；装回 RNG 后重新一致",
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
TASK = """把 `RNG_RESTORE_IN_EXPERIMENT` 从 `False` 改成 `True`"""
EXPECT = """跳过 RNG restore 的分叉消失，[5] 的差值回到 0 附近"""
