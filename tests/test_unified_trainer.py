"""统一 Trainer 状态与恢复测试。"""

from __future__ import annotations

import sys
import tempfile
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


class RegressionStrategy:
    name = "regression"

    def compute(self, model, batch, context):
        from llm_lab.training import StageOutput

        x, target = batch
        loss = (model(x) - target).pow(2).mean()
        return StageOutput(loss, {"loss": float(loss.detach())})


def make_batches():
    return [(torch.tensor([[float(i)]]), torch.tensor([[float(2 * i + 1)]])) for i in range(1, 7)]


def build_objects(seed=11):
    torch.manual_seed(seed)
    model = torch.nn.Linear(1, 1)
    optimizer = torch.optim.SGD(model.parameters(), lr=0.01)
    scheduler = torch.optim.lr_scheduler.LambdaLR(optimizer, lambda _: 1.0)
    return model, optimizer, scheduler


def test_resume_matches_continuous_training():
    from llm_lab.training import CheckpointCompatibility, CheckpointManager, Trainer

    compatibility = CheckpointCompatibility("cfg", "tok", "data", "regression")
    continuous_model, continuous_optimizer, continuous_scheduler = build_objects()
    with tempfile.TemporaryDirectory() as continuous_dir:
        continuous = Trainer(
            continuous_model,
            continuous_optimizer,
            continuous_scheduler,
            RegressionStrategy(),
            make_batches(),
            CheckpointManager(continuous_dir),
            compatibility,
            epochs=1,
            device="cpu",
            checkpoint_every_updates=1,
        )
        continuous.fit()

    split_model, split_optimizer, split_scheduler = build_objects()
    with tempfile.TemporaryDirectory() as split_dir:
        manager = CheckpointManager(split_dir)
        first = Trainer(
            split_model,
            split_optimizer,
            split_scheduler,
            RegressionStrategy(),
            make_batches(),
            manager,
            compatibility,
            epochs=1,
            device="cpu",
            checkpoint_every_updates=1,
        )
        partial = first.fit(max_updates=3)
        assert partial.state.update_step == 3

        resumed_model, resumed_optimizer, resumed_scheduler = build_objects(seed=99)
        resumed = Trainer(
            resumed_model,
            resumed_optimizer,
            resumed_scheduler,
            RegressionStrategy(),
            make_batches(),
            manager,
            compatibility,
            epochs=1,
            device="cpu",
            checkpoint_every_updates=1,
        )
        summary = resumed.fit(resume_from=manager.latest_path())
        assert summary.state.update_step == 6

    for expected, actual in zip(
        continuous_model.parameters(), resumed_model.parameters(), strict=True
    ):
        assert torch.allclose(expected, actual, atol=1e-7)


class NoVersionBumpOptimizer(torch.optim.Optimizer):
    """模拟 CUDA 上的 fused AdamW：直接改 ``.data``，不递增 ``_version``。

    这类优化器在真实 GPU 训练里很常见，用它回归"步数统计不能依赖
    ``parameter._version``"这个约束。
    """

    def __init__(self, params, lr: float = 0.01):
        super().__init__(params, {"lr": lr})

    @torch.no_grad()
    def step(self, closure=None):
        for group in self.param_groups:
            for parameter in group["params"]:
                if parameter.grad is not None:
                    parameter.data.add_(parameter.grad, alpha=-group["lr"])

    def zero_grad(self, set_to_none: bool = True):
        for group in self.param_groups:
            for parameter in group["params"]:
                if set_to_none:
                    parameter.grad = None
                elif parameter.grad is not None:
                    parameter.grad.zero_()


def test_update_step_counts_steps_even_when_optimizer_does_not_bump_version():
    """fused AdamW 不改变 ``_version``，但每一步都必须计入 update_step。"""
    from llm_lab.training import CheckpointCompatibility, CheckpointManager, Trainer

    torch.manual_seed(7)
    model = torch.nn.Linear(1, 1)
    initial = [p.detach().clone() for p in model.parameters()]
    optimizer = NoVersionBumpOptimizer(model.parameters(), lr=0.05)
    scheduler = torch.optim.lr_scheduler.LambdaLR(optimizer, lambda _: 1.0)
    compatibility = CheckpointCompatibility("cfg", "tok", "data", "regression")

    with tempfile.TemporaryDirectory() as directory:
        trainer = Trainer(
            model,
            optimizer,
            scheduler,
            RegressionStrategy(),
            make_batches(),
            CheckpointManager(directory),
            compatibility,
            epochs=1,
            device="cpu",
            checkpoint_every_updates=100,
        )
        summary = trainer.fit()

    assert summary.state.update_step == len(make_batches()), (
        "优化器不递增 _version 时仍必须统计为真实更新"
    )
    changed = any(
        not torch.equal(before, after)
        for before, after in zip(initial, model.parameters(), strict=True)
    )
    assert changed, "训练必须真的更新了参数"


def test_oom_retries_current_update_without_advancing_state():
    from llm_lab.training import CheckpointCompatibility, CheckpointManager, Trainer

    class OOMOnceStrategy(RegressionStrategy):
        def __init__(self):
            self.calls = 0

        def compute(self, model, batch, context):
            self.calls += 1
            if self.calls == 1:
                raise torch.cuda.OutOfMemoryError("simulated")
            return super().compute(model, batch, context)

    model, optimizer, scheduler = build_objects()
    with tempfile.TemporaryDirectory() as tmpdir:
        summary = Trainer(
            model,
            optimizer,
            scheduler,
            OOMOnceStrategy(),
            make_batches()[:1],
            CheckpointManager(tmpdir),
            CheckpointCompatibility("cfg", "tok", "data", "regression"),
            epochs=1,
            device="cpu",
            max_oom_retries=2,
        ).fit()
    assert summary.state.update_step == 1
    assert summary.state.oom_retries == 1


def test_oom_retry_reduces_compute_chunk_without_changing_logical_batch():
    from llm_lab.training import CheckpointCompatibility, CheckpointManager, Trainer

    class SizeLimitedStrategy(RegressionStrategy):
        seen = []

        def compute(self, model, batch, context):
            self.seen.append(batch[0].shape[0])
            if batch[0].shape[0] > 2:
                raise torch.cuda.OutOfMemoryError("simulated size limit")
            return super().compute(model, batch, context)

    batch = (
        torch.arange(1, 5, dtype=torch.float32).unsqueeze(1),
        torch.arange(3, 11, 2, dtype=torch.float32).unsqueeze(1),
    )
    model, optimizer, scheduler = build_objects()
    strategy = SizeLimitedStrategy()
    with tempfile.TemporaryDirectory() as tmpdir:
        summary = Trainer(
            model,
            optimizer,
            scheduler,
            strategy,
            [batch],
            CheckpointManager(tmpdir),
            CheckpointCompatibility("cfg", "tok", "data", "regression"),
            epochs=1,
            device="cpu",
            max_oom_retries=3,
        ).fit()
    assert strategy.seen == [4, 2, 2]
    assert summary.state.update_step == 1 and summary.state.oom_retries == 1


def test_oom_retry_recognizes_accelerator_error():
    """新版 PyTorch 的 CUDA OOM 可能抛 AcceleratorError，重试路径必须同样生效。"""
    from llm_lab.training import CheckpointCompatibility, CheckpointManager, Trainer

    accelerator_error = getattr(torch, "AcceleratorError", None)
    if accelerator_error is None:
        return

    class AcceleratorOOMOnceStrategy(RegressionStrategy):
        def __init__(self):
            self.calls = 0

        def compute(self, model, batch, context):
            self.calls += 1
            if self.calls == 1:
                raise accelerator_error("CUDA error: out of memory")
            return super().compute(model, batch, context)

    model, optimizer, scheduler = build_objects()
    with tempfile.TemporaryDirectory() as tmpdir:
        summary = Trainer(
            model,
            optimizer,
            scheduler,
            AcceleratorOOMOnceStrategy(),
            make_batches()[:1],
            CheckpointManager(tmpdir),
            CheckpointCompatibility("cfg", "tok", "data", "regression"),
            epochs=1,
            device="cpu",
            max_oom_retries=2,
        ).fit()
    assert summary.state.update_step == 1
    assert summary.state.oom_retries == 1


def test_is_cuda_oom_distinguishes_memory_errors():
    from core.hardware import is_cuda_oom

    assert is_cuda_oom(torch.cuda.OutOfMemoryError("CUDA out of memory"))
    assert is_cuda_oom(RuntimeError("CUDA error: out of memory"))
    accelerator_error = getattr(torch, "AcceleratorError", None)
    if accelerator_error is not None:
        assert is_cuda_oom(accelerator_error("CUDA error: out of memory"))
    assert not is_cuda_oom(RuntimeError("shape mismatch"))
    assert not is_cuda_oom(RuntimeError("DefaultCPUAllocator: out of memory"))


def test_dpo_calibration_on_cpu_returns_theoretical_batch():
    """无 GPU 时 DPO 校准直接返回理论值，不触发任何 CUDA 调用。"""
    from core.hardware import RuntimePlan
    from llm_lab.training.engine import calibrate_dpo_batch

    plan = RuntimePlan(device="cpu")
    model, _, _ = build_objects()
    assert calibrate_dpo_batch(model, model, plan, 8, 16, 3) == 3


def main():
    tests = [
        test_resume_matches_continuous_training,
        test_oom_retries_current_update_without_advancing_state,
        test_oom_retry_reduces_compute_chunk_without_changing_logical_batch,
        test_oom_retry_recognizes_accelerator_error,
        test_is_cuda_oom_distinguishes_memory_errors,
        test_dpo_calibration_on_cpu_returns_theoretical_batch,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} unified trainer tests")


if __name__ == "__main__":
    main()
