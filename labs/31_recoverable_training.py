"""
Lab 31: 训练内核与可恢复性

实验目标：
- 看到「可恢复」到底要保存什么：模型、优化器、调度器、随机状态、数据位置
- 验证断点续训和「一口气跑完」的 loss 逐步一致（不是"大概接近"）
- 看到少存一样东西时 loss 会在恢复点分叉
- 给 checkpoint 加指纹，构造不一致时拒绝加载
- 模拟 OOM：缩小 micro batch、放大梯度累积，逻辑 batch 不变

用法：
    uv run python labs/31_recoverable_training.py
"""

import hashlib
from pathlib import Path

import torch
import torch.nn as nn
from _common import banner, check, configure_console_output, expect, key_points, next_step

STEPS = 40
INTERRUPT_AT = 20
BATCH = 8
DATA_N = 64
SEED = 7
STAGE = "pretrain"


# ============================================
# 数据与模型（固定种子，保证实验结果可复现）
# ============================================
def build_data() -> tuple[torch.Tensor, torch.Tensor]:
    """造一份固定的回归数据：y = 3x - 1.5 + 一点非线性扰动。"""
    x = torch.linspace(-2.0, 2.0, DATA_N).unsqueeze(1)
    y = 3.0 * x - 1.5 + 0.1 * torch.sin(5.0 * x)
    return x, y


def build_model() -> nn.Module:
    """带 Dropout 的小网络：Dropout 让"随机状态"成为可恢复性的一部分。"""
    return nn.Sequential(
        nn.Linear(1, 16),
        nn.Tanh(),
        nn.Dropout(0.1),
        nn.Linear(16, 1),
    )


def make_batches(x: torch.Tensor, y: torch.Tensor) -> list[tuple[torch.Tensor, torch.Tensor]]:
    """按固定顺序切成 batch；顺序固定，位置才可以精确恢复。"""
    return [
        (x[index : index + BATCH], y[index : index + BATCH]) for index in range(0, DATA_N, BATCH)
    ]


def build_optimizers(model: nn.Module, lr: float = 0.01):
    """优化器 + 学习率调度器：两者的状态都会影响下一步。"""
    optimizer = torch.optim.SGD(model.parameters(), lr=lr, momentum=0.9)
    scheduler = torch.optim.lr_scheduler.StepLR(optimizer, step_size=10, gamma=0.5)
    return optimizer, scheduler


# ============================================
# 训练与恢复
# ============================================
def train_steps(model, optimizer, scheduler, batches, start_pos: int, steps: int) -> list[float]:
    """连续训练 `steps` 步，返回每一步的 loss。

    数据按 `batches` 顺序循环消费，`start_pos` 决定从哪一条继续——
    这就是「数据位置」必须进 checkpoint 的原因。
    """
    model.train()
    losses: list[float] = []
    position = start_pos
    for _ in range(steps):
        xb, yb = batches[position % len(batches)]
        prediction = model(xb)
        loss = nn.functional.mse_loss(prediction, yb)

        optimizer.zero_grad()
        loss.backward()
        optimizer.step()
        scheduler.step()

        losses.append(float(loss.detach()))
        position += 1
    return losses


def data_fingerprint(x: torch.Tensor, y: torch.Tensor) -> str:
    """数据指纹：序列长度 + 数值摘要，换了数据就不该复用 checkpoint。"""
    digest = hashlib.sha256()
    digest.update(f"{tuple(x.shape)}|{tuple(y.shape)}|".encode())
    digest.update(x.numpy().tobytes())
    digest.update(y.numpy().tobytes())
    return digest.hexdigest()[:12]


def config_fingerprint(seed: int, stage: str, x: torch.Tensor, y: torch.Tensor) -> dict:
    """配置指纹：结构、阶段、种子、数据，四项都参与。"""
    return {
        "model": "1-16-tanh-dropout-1",
        "stage": stage,
        "seed": seed,
        "data": data_fingerprint(x, y),
    }


def save_checkpoint(
    path,
    model,
    optimizer,
    scheduler,
    position: int,
    step: int,
    fingerprint: dict,
) -> None:
    """原子写：先写临时文件，再整体替换，避免断电留下半个文件。"""
    payload = {
        "model": model.state_dict(),
        "optimizer": optimizer.state_dict(),
        "scheduler": scheduler.state_dict(),
        "rng": torch.get_rng_state(),
        "position": position,
        "step": step,
        "fingerprint": fingerprint,
    }
    temporary = path.with_name(path.name + ".tmp")
    torch.save(payload, temporary)
    temporary.replace(path)


def load_checkpoint(path, expected_fingerprint: dict):
    """读取 checkpoint；指纹对不上就拒绝加载。"""
    payload = torch.load(path, map_location="cpu", weights_only=True)
    if payload.get("fingerprint") != expected_fingerprint:
        raise ValueError("checkpoint 指纹与当前配置不一致，拒绝加载")
    return payload


# ============================================
# OOM 降级
# ============================================
def guarded_update(model, optimizer, batch, micro: int, effective_limit: int) -> int:
    """模拟一次参数更新；超出显存预算就抛 OOM，由调用方降级。"""
    if micro > effective_limit:
        raise RuntimeError("CUDA out of memory (simulated)")
    xb, yb = batch
    xb, yb = xb[:micro], yb[:micro]
    prediction = model(xb)
    loss = nn.functional.mse_loss(prediction, yb)
    optimizer.zero_grad()
    loss.backward()
    optimizer.step()
    return micro


def main():
    configure_console_output()
    banner("Lab 31: 训练内核与可恢复性")
    print("训练随时可能被打断：断电、Ctrl+C、OOM。")
    print("这个实验验证一件事：恢复之后，loss 必须和「从没停过」逐步一致。")
    print()

    x, y = build_data()
    batches = make_batches(x, y)
    fingerprint = config_fingerprint(SEED, STAGE, x, y)

    # [1] 基线：一口气跑完
    print("[1] 基线：一口气跑完 40 步")
    torch.manual_seed(SEED)
    baseline_model = build_model()
    baseline_optimizer, baseline_scheduler = build_optimizers(baseline_model)
    baseline_losses = train_steps(
        baseline_model, baseline_optimizer, baseline_scheduler, batches, 0, STEPS
    )
    print(f"  loss: {baseline_losses[0]:.6f} → {baseline_losses[-1]:.6f}")
    print()

    # [2] 跑到一半「断电」
    print(f"[2] 另一条时间线：跑到第 {INTERRUPT_AT} 步时断电并保存")
    torch.manual_seed(SEED)
    model = build_model()
    optimizer, scheduler = build_optimizers(model)
    first_half = train_steps(model, optimizer, scheduler, batches, 0, INTERRUPT_AT)

    checkpoint_path = Path("checkpoints") / "lab31_resume_demo.pth"
    checkpoint_path.parent.mkdir(parents=True, exist_ok=True)
    save_checkpoint(
        checkpoint_path, model, optimizer, scheduler, INTERRUPT_AT, INTERRUPT_AT, fingerprint
    )
    size_kb = checkpoint_path.stat().st_size / 1024
    print(f"  已写入 {checkpoint_path.as_posix()}（{size_kb:.0f} KB）")
    print("  存了 5 样东西：模型 / 优化器 / 调度器 / 随机状态 / 数据位置")
    print()

    # [3] 从 checkpoint 恢复，继续跑完
    print("[3] 恢复后继续跑完剩下 20 步")
    payload = load_checkpoint(checkpoint_path, fingerprint)
    torch.manual_seed(0)  # 故意用错的种子起手，证明恢复靠的是 checkpoint 里的 RNG
    resumed_model = build_model()
    resumed_model.load_state_dict(payload["model"])
    resumed_optimizer, resumed_scheduler = build_optimizers(resumed_model)
    resumed_optimizer.load_state_dict(payload["optimizer"])
    resumed_scheduler.load_state_dict(payload["scheduler"])
    torch.set_rng_state(payload["rng"])

    resumed_losses = train_steps(
        resumed_model,
        resumed_optimizer,
        resumed_scheduler,
        batches,
        payload["position"],
        STEPS - INTERRUPT_AT,
    )
    print(f"  恢复点后第一步 loss: {resumed_losses[0]:.6f}")
    print(f"  基线同一步   loss: {baseline_losses[INTERRUPT_AT]:.6f}")
    print()

    # [4] 逐位比对
    print("[4] 逐步比对（差值应当小于 1e-6）")
    deltas = [
        abs(a - b) for a, b in zip(baseline_losses[INTERRUPT_AT:], resumed_losses, strict=True)
    ]
    print(f"  最大差值: {max(deltas):.2e}")
    check(max(deltas) < 1e-6, "断点续训与连续训练的 loss 逐步一致")
    print()

    # [5] 反例：只恢复模型权重
    print("[5] 反例：只恢复模型权重，不恢复优化器 / 调度器 / RNG")
    partial_model = build_model()
    partial_model.load_state_dict(payload["model"])
    partial_optimizer, partial_scheduler = build_optimizers(partial_model)
    torch.manual_seed(123)
    partial_losses = train_steps(
        partial_model, partial_optimizer, partial_scheduler, batches, INTERRUPT_AT, 3
    )
    partial_delta = max(
        abs(a - b) for a, b in zip(baseline_losses[INTERRUPT_AT:][:3], partial_losses, strict=True)
    )
    print(f"  第一步就偏了 {partial_delta:.2e}（动量没了、学习率也回到初始值）")
    check(partial_delta > 1e-3, "少存优化器/调度器/RNG 会在恢复点分叉")
    print()

    # [6] 指纹守卫
    print("[6] 指纹守卫：换一份数据后尝试加载")
    other_x, other_y = build_data()
    other_x = other_x + 0.01
    other_fingerprint = config_fingerprint(SEED, STAGE, other_x, other_y)
    rejected = False
    try:
        load_checkpoint(checkpoint_path, other_fingerprint)
    except ValueError as error:
        rejected = True
        print(f"  拒绝加载：{error}")
    check(rejected, "配置指纹不一致时拒绝加载")
    print()

    # [7] OOM 降级
    print("[7] 模拟 OOM：micro batch 减半，梯度累积翻倍")
    micro = 8
    effective = 8
    limit = 4  # 假装显存只放得下 4 条
    downgraded = False
    try:
        guarded_update(model, optimizer, batches[0], micro, limit)
    except RuntimeError as error:
        print(f"  捕获：{error}")
        micro = max(1, micro // 2)
        downgraded = True
    accumulation = max(1, effective // micro)
    guarded_update(model, optimizer, batches[0], micro, limit)
    print(f"  micro batch: 8 → {micro}，梯度累积: 1 → {accumulation}")
    print(f"  逻辑 batch = {micro} × {accumulation} = {micro * accumulation}")
    check(downgraded, "OOM 触发并完成降级")
    check(micro * accumulation == effective, "OOM 降级不改变逻辑 batch")
    print()

    # [8] 结论
    expect(
        [
            "连续训练与断点续训的 loss 逐步一致（差 < 1e-6）",
            "只恢复模型权重时，恢复点立刻分叉",
            "数据或配置变了，指纹守卫会拒绝加载",
            "OOM 降级后逻辑 batch 不变，训练可以继续",
        ]
    )
    key_points(
        [
            "可恢复 = 模型 + 优化器 + 调度器 + RNG + 数据位置，缺一不可",
            "原子写（先 .tmp 再 replace）保证不会留下半个 checkpoint",
            "指纹把「同一个实验」定义清楚：换设备可以续，换配置不能",
            "OOM 降级改的是物理计算块，不是逻辑 batch",
        ]
    )
    print()
    next_step("跑 labs/32_data_pipeline.py，看数据是怎么变成可复现的 batch 的")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `STEPS` 改成 `10`、`INTERRUPT_AT` 改成 `5`"""
EXPECT = """仍然逐步一致——恢复逻辑与训练长度无关"""
