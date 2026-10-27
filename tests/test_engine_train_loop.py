"""教学版训练循环（`llm_lab.training.engine.train_loop`）的冒烟测试。

`engine.py` 保留了一套**给读者读**的训练循环：AMP + 梯度累积 + 梯度裁剪 +
warmup/cosine 学习率 + loss 曲线 + checkpoint + 样本记录。正式训练走
`llm_lab/training/trainer.py`，但这套教学实现如果没人跑，就会悄悄腐烂
（函数签名、loss 计算、混合精度分支一旦和模型对不上也没人发现）。

这里用 CPU + 极小模型把整条路径跑一遍，保证它始终是"能跑、能出文件"的活代码。
"""

from __future__ import annotations

import csv
import json
from pathlib import Path

import torch
from torch.utils.data import DataLoader, Dataset

from core.hardware import RuntimePlan
from llm_lab.model.architecture import LLMConfig, LLMForCausalLM
from llm_lab.training import engine


class WindowDataset(Dataset):
    """固定长度的 (input_ids, labels)，labels 就是右移一位的 input_ids。"""

    def __init__(self, size: int, seq_len: int, vocab_size: int) -> None:
        generator = torch.Generator().manual_seed(0)
        self.windows = torch.randint(0, vocab_size, (size, seq_len), generator=generator)

    def __len__(self) -> int:
        return self.windows.shape[0]

    def __getitem__(self, index: int):
        input_ids = self.windows[index]
        return input_ids, input_ids.clone()


def test_teaching_train_loop_runs_and_writes_artifacts(tmp_path: Path, monkeypatch):
    runs_dir = tmp_path / "runs"
    ckpt_dir = tmp_path / "checkpoints"
    monkeypatch.setattr(engine, "RUNS_DIR", runs_dir)
    monkeypatch.setattr(engine, "CKPT_DIR", ckpt_dir)

    torch.manual_seed(0)
    config = LLMConfig(
        hidden_size=32,
        num_layers=1,
        num_heads=2,
        num_kv_heads=1,
        vocab_size=64,
        max_seq_len=16,
    )
    model = LLMForCausalLM(config)
    optimizer = torch.optim.AdamW(model.parameters(), lr=1e-3)

    dataset = WindowDataset(size=8, seq_len=16, vocab_size=config.vocab_size)
    dataloader = DataLoader(dataset, batch_size=2, shuffle=False)

    plan = RuntimePlan(device="cpu", precision="fp32", accumulation_steps=2)
    logger = engine.ExperimentLogger("unit", {"seq_len": 16, "size": 8})

    engine.train_loop(
        model=model,
        dataloader=dataloader,
        optimizer=optimizer,
        logger=logger,
        device="cpu",
        epochs=1,
        stage="unit",
        tokenizer=None,
        plan=plan,
        sample_interval=10_000,
        warmup_steps=1,
    )

    # 1) 实验记录：loss.csv 每个 micro-batch 一行，数值有限且 > 0
    loss_csv = logger.run_dir / "loss.csv"
    assert loss_csv.is_file()
    with loss_csv.open(encoding="utf-8", newline="") as handle:
        rows = list(csv.reader(handle))
    assert rows[0] == ["step", "epoch", "loss", "lr", "vram_gb"]
    assert len(rows) - 1 == len(dataloader), "每个 micro-batch 应当记录一行 loss"
    losses = [float(row[2]) for row in rows[1:]]
    assert all(loss > 0 and loss == loss for loss in losses), f"loss 异常: {losses}"

    # 2) 学习率始终为正（回归：warmup 起始步曾把 lr 算成 0）
    lrs = [float(row[3]) for row in rows[1:]]
    assert all(lr > 0 for lr in lrs), f"学习率不应为 0: {lrs}"

    # 3) checkpoint 落盘
    assert (ckpt_dir / "unit_epoch1.pth").is_file()
    assert (ckpt_dir / "unit_best.pth").is_file()

    # 4) run 目录结构与 summary
    summary = json.loads((logger.run_dir / "summary.json").read_text(encoding="utf-8"))
    assert summary["stage"] == "unit"
    assert summary["status"] == "completed"
    assert summary["total_steps"] == len(rows) - 1
    assert summary["best_loss"] > 0


def test_teaching_train_loop_accumulates_gradients(tmp_path: Path, monkeypatch):
    """accumulation_steps=2 时，2 个 micro-batch 才更新一次参数。"""
    monkeypatch.setattr(engine, "RUNS_DIR", tmp_path / "runs")
    monkeypatch.setattr(engine, "CKPT_DIR", tmp_path / "checkpoints")

    torch.manual_seed(0)
    config = LLMConfig(
        hidden_size=32,
        num_layers=1,
        num_heads=2,
        num_kv_heads=1,
        vocab_size=64,
        max_seq_len=16,
    )
    model = LLMForCausalLM(config)
    optimizer = torch.optim.AdamW(model.parameters(), lr=1e-2)
    before = model.embed_tokens.weight.detach().clone()

    dataset = WindowDataset(size=8, seq_len=16, vocab_size=config.vocab_size)
    dataloader = DataLoader(dataset, batch_size=2, shuffle=False)
    updates = []

    plan = RuntimePlan(device="cpu", precision="fp32", accumulation_steps=4)
    logger = engine.ExperimentLogger("accum", {})
    original_step = optimizer.step

    def counting_step(*args, **kwargs):
        updates.append(1)
        return original_step(*args, **kwargs)

    monkeypatch.setattr(optimizer, "step", counting_step)

    engine.train_loop(
        model=model,
        dataloader=dataloader,
        optimizer=optimizer,
        logger=logger,
        device="cpu",
        epochs=1,
        stage="accum",
        plan=plan,
        sample_interval=10_000,
    )

    assert len(updates) == 1, f"4 个 micro-batch、累积 4 次应当只更新 1 次，实际 {len(updates)}"
    after = model.embed_tokens.weight.detach()
    assert not torch.equal(before, after), "参数应当被更新过"


def test_first_update_never_runs_with_zero_lr(tmp_path: Path, monkeypatch):
    """回归：`get_lr(0) == 0` 曾让第一次参数更新空转（lr=0，权重一点没动）。"""
    monkeypatch.setattr(engine, "RUNS_DIR", tmp_path / "runs")
    monkeypatch.setattr(engine, "CKPT_DIR", tmp_path / "checkpoints")

    torch.manual_seed(0)
    config = LLMConfig(
        hidden_size=32,
        num_layers=1,
        num_heads=2,
        num_kv_heads=1,
        vocab_size=64,
        max_seq_len=16,
    )
    model = LLMForCausalLM(config)
    optimizer = torch.optim.AdamW(model.parameters(), lr=1e-2)
    dataset = WindowDataset(size=2, seq_len=16, vocab_size=config.vocab_size)
    dataloader = DataLoader(dataset, batch_size=2, shuffle=False)

    observed_lrs: list[float] = []
    original_step = optimizer.step

    def capture_lr(*args, **kwargs):
        observed_lrs.append(optimizer.param_groups[0]["lr"])
        return original_step(*args, **kwargs)

    monkeypatch.setattr(optimizer, "step", capture_lr)

    plan = RuntimePlan(device="cpu", precision="fp32", accumulation_steps=1)
    logger = engine.ExperimentLogger("lr", {})
    engine.train_loop(
        model=model,
        dataloader=dataloader,
        optimizer=optimizer,
        logger=logger,
        device="cpu",
        epochs=1,
        stage="lr",
        plan=plan,
        sample_interval=10_000,
        warmup_steps=100,
    )

    assert observed_lrs, "应当至少有一次参数更新"
    assert observed_lrs[0] > 0, f"首次更新的 lr 必须大于 0，实际 {observed_lrs[0]}"


def test_production_lr_scheduler_starts_nonzero():
    """正式训练用 `build_lr_scheduler`，构造时的 lr 就不能是 0。

    回归点：`LambdaLR` 构造时会立刻按 `lambda(0)` 设置学习率。若 lambda 直接
    调用 `get_lr(step)`，`get_lr(0)==0`，第一次参数更新就白跑。
    """
    from llm_lab.training.runner import build_lr_scheduler

    parameter = torch.nn.Parameter(torch.zeros(1))
    optimizer = torch.optim.AdamW([parameter], lr=1.0)
    scheduler = build_lr_scheduler(optimizer, total_updates=10, warmup=5)

    initial_lr = optimizer.param_groups[0]["lr"]
    assert initial_lr > 0, f"构造后的初始 lr 必须大于 0，实际 {initial_lr}"
    assert abs(initial_lr - 1.0 / 5) < 1e-6, "第一次更新应当是 1/warmup"

    parameter.grad = torch.ones_like(parameter)
    optimizer.step()
    scheduler.step()
    assert abs(scheduler.get_last_lr()[0] - 2.0 / 5) < 1e-6, "warmup 应当逐步升高"
