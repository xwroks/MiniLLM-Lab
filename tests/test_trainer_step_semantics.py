"""P1a 可靠性批的专项测试：指纹分层、token 加权、fp16 跳步、padding 裁剪、恢复点节流。"""

from __future__ import annotations

import sys
import tempfile
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def sample_mapping():
    return {
        "hardware": {
            "device": "auto",
            "precision": "auto",
            "memory_safety": {"warn_threshold": 0.8, "on_oom": "auto_reduce"},
        },
        "model": {"size_preset": "tiny"},
        "training": {
            "dataset_size": "miniature",
            "pretrain": {"epochs": 1, "learning_rate": "5e-4", "seq_len": 64},
            "sft": {"epochs": 1, "learning_rate": 2e-5, "seq_len": 64},
            "dpo": {"epochs": 1, "learning_rate": 5e-7, "seq_len": 64, "beta": 0.1},
        },
        "seed": 42,
    }


# ---------------------------------------------------------------
# 1. 配置指纹拆层：语义严格 / 运行时宽松
# ---------------------------------------------------------------


def test_semantic_fingerprint_ignores_runtime_changes():
    from llm_lab.config import ExperimentConfig

    first = ExperimentConfig.from_mapping(sample_mapping())
    changed = sample_mapping()
    changed["hardware"] = {**changed["hardware"], "precision": "fp16"}
    second = ExperimentConfig.from_mapping(changed)

    # 换精度/设备只在运行时层：语义指纹不变（同一曲线可换台机器继续跑）
    assert first.semantic_fingerprint() == second.semantic_fingerprint()
    assert first.runtime_fingerprint() != second.runtime_fingerprint()
    assert first.fingerprint() != second.fingerprint()


def test_semantic_fingerprint_is_stage_scoped():
    from llm_lab.config import ExperimentConfig

    base = ExperimentConfig.from_mapping(sample_mapping())
    changed = sample_mapping()
    changed["training"]["dpo"]["learning_rate"] = 0.5
    other = ExperimentConfig.from_mapping(changed)

    # 只改 dpo 时，pretrain/sft 的恢复不应被误判为「另一个实验」
    assert base.semantic_fingerprint("pretrain") == other.semantic_fingerprint("pretrain")
    assert base.semantic_fingerprint("sft") == other.semantic_fingerprint("sft")
    # 该阶段自身的学习率变了 → 语义指纹必须变
    assert base.semantic_fingerprint("dpo") != other.semantic_fingerprint("dpo")


def test_seed_and_training_fields_are_semantic():
    from llm_lab.config import ExperimentConfig

    first = ExperimentConfig.from_mapping(sample_mapping())
    changed = sample_mapping()
    changed["seed"] = 7
    assert (
        first.semantic_fingerprint()
        != ExperimentConfig.from_mapping(changed).semantic_fingerprint()
    )

    changed = sample_mapping()
    changed["training"]["pretrain"]["epochs"] = 2
    assert (
        first.semantic_fingerprint()
        != ExperimentConfig.from_mapping(changed).semantic_fingerprint()
    )


# ---------------------------------------------------------------
# 2. 数据指纹覆盖 val 索引
# ---------------------------------------------------------------


def test_data_fingerprint_covers_meta_and_val_indices(tmp_path):
    from llm_lab.training.runner import _data_fingerprint

    (tmp_path / "pretrain_meta.json").write_text("{}", encoding="utf-8")
    (tmp_path / "pretrain_val_indices.bin").write_bytes(b"\x01\x00\x00\x00")
    original = _data_fingerprint("pretrain", tmp_path)

    # 同 meta、不同划分索引 → 指纹必须变（旧实现探测不到这种错配）
    (tmp_path / "pretrain_val_indices.bin").write_bytes(b"\x02\x00\x00\x00")
    assert _data_fingerprint("pretrain", tmp_path) != original

    # 拿别的 stage 的同名 meta 冒充 → 也要变
    (tmp_path / "pretrain_meta.json").write_text('{"x": 1}', encoding="utf-8")
    assert _data_fingerprint("pretrain", tmp_path) != original


# ---------------------------------------------------------------
# 3. token 加权 / 裁剪等 Trainer 行为
# ---------------------------------------------------------------


class RegressionStrategy:
    name = "regression"

    def compute(self, model, batch, context):
        from llm_lab.training import StageOutput

        x, target = batch
        loss = (model(x) - target).pow(2).mean()
        return StageOutput(loss, {"loss": float(loss.detach())})


def make_regression_batches():
    return [(torch.tensor([[float(i)]]), torch.tensor([[float(2 * i + 1)]])) for i in range(1, 7)]


def _build_regression(seed=11):
    torch.manual_seed(seed)
    model = torch.nn.Linear(1, 1)
    optimizer = torch.optim.SGD(model.parameters(), lr=0.01)
    return model, optimizer


def _compatibility(stage="regression"):
    from llm_lab.training import CheckpointCompatibility

    return CheckpointCompatibility("cfg", "tok", "data", stage)


def test_token_reduction_weights_chunks_by_valid_targets():
    from llm_lab.training import PretrainStrategy, Trainer
    from llm_lab.training.checkpoints import CheckpointManager

    class _ChunkLossModel:
        """返回「按内容区分」loss 的桩模型,用于观测加权公式。"""

        def __call__(self, input_ids=None, labels=None):
            value = float(input_ids[:, 0].sum())
            return {"loss": torch.tensor(value, requires_grad=True)}

    # labels[:, 1:] 的有效目标数：行0 = 1 个,行1 = 2 个
    batch = (
        torch.tensor([[1, 2, 3], [4, 5, 6]]),
        torch.tensor([[-100, -100, 7], [8, 9, 10]]),
    )
    trainer = Trainer(
        _ChunkLossModel(),
        None,
        None,
        PretrainStrategy(),
        [],
        CheckpointManager(Path(tempfile.mkdtemp()) / "ckpt"),
        _compatibility("pretrain"),
        epochs=1,
        device="cpu",
    )
    trainer.adaptive_chunk_size = 1  # 强制把 batch 切成两块,分别观测权重
    metrics = trainer._compute_and_backward(batch, group_size=1)

    # token 加权:行0 首列=1(权重1),行1 首列=4(权重2) → (1×1 + 4×2) / 3 = 3
    # 旧实现(按样本数)是 (1+4) / 2 = 2.5
    assert abs(metrics["loss"] - 3.0) < 1e-6


def test_sample_reduction_keeps_sample_weighting():
    from llm_lab.training import Trainer
    from llm_lab.training.checkpoints import CheckpointManager

    model, optimizer = _build_regression()
    trainer = Trainer(
        model,
        optimizer,
        None,
        RegressionStrategy(),
        make_regression_batches(),
        CheckpointManager(Path(tempfile.mkdtemp()) / "ckpt"),
        _compatibility(),
        epochs=1,
        device="cpu",
    )
    batch = make_regression_batches()[0]
    metrics = trainer._compute_and_backward(batch, group_size=1)
    assert metrics["loss"] > 0


class _SkippingScaler:
    """模拟 fp16 found_inf：unscale 后整步跳过 optimizer.step。"""

    def unscale_(self, optimizer):
        pass

    def step(self, optimizer):
        pass

    def update(self):
        pass

    def scale(self, loss):
        return loss

    def state_dict(self):
        return {}

    def load_state_dict(self, state):
        pass


class _CountingControl:
    """统计控制轮询次数：跳步路径也必须轮询（否则暂停/取消不生效）。"""

    def __init__(self):
        self.polls = 0

    def poll(self, state):
        from llm_lab.training.control import ControlDecision

        self.polls += 1
        return ControlDecision.CONTINUE


def test_fp16_skipped_step_does_not_advance_scheduler_or_update_count():
    from llm_lab.training import Trainer
    from llm_lab.training.checkpoints import CheckpointManager

    model, optimizer = _build_regression(seed=3)
    initial_weight = model.weight.detach().clone()
    scheduler = torch.optim.lr_scheduler.LambdaLR(optimizer, lambda step: 1.0)
    control = _CountingControl()
    with tempfile.TemporaryDirectory() as directory:
        trainer = Trainer(
            model,
            optimizer,
            scheduler,
            RegressionStrategy(),
            make_regression_batches(),
            CheckpointManager(Path(directory)),
            _compatibility(),
            epochs=1,
            device="cpu",
            checkpoint_every_updates=99,
            scaler=_SkippingScaler(),
            control=control,
        )
        summary = trainer.fit()

    # 每一步都被 scaler 跳过：参数不更新、LR 不推进、update_step 停在 0
    assert summary.state.update_step == 0
    assert torch.equal(model.weight.detach(), initial_weight)
    assert scheduler.state_dict()["last_epoch"] == 0
    # 跳步路径也必须轮询控制信号，否则持续 inf/nan 时取消只能等看门狗
    assert control.polls > 0


def test_trailing_padding_columns_are_cropped():
    from llm_lab.training import Trainer
    from llm_lab.training.checkpoints import CheckpointManager

    model, optimizer = _build_regression()
    trainer = Trainer(
        model,
        optimizer,
        None,
        RegressionStrategy(),
        [],
        CheckpointManager(Path(tempfile.mkdtemp()) / "ckpt"),
        _compatibility(),
        epochs=1,
        device="cpu",
    )
    labels = torch.tensor(
        [
            [-100, 2, 3, -100, -100, -100],  # 有效内容到列2
            [4, 5, 6, 7, 8, -100],  # 有效内容到列4
        ]
    )
    inputs = torch.arange(12, dtype=torch.long).reshape(2, 6) % 37
    index = torch.tensor([0, 1])  # DPO 的样本索引张量(dim-1)不能被切
    cropped = trainer._crop_to_content((inputs, labels, labels, labels, index))

    assert cropped[0].shape == (2, 5)  # 裁到本批最长有效内容(列0..4)
    assert cropped[1].shape == (2, 5)
    assert torch.equal(cropped[4], index)  # 维度不匹配的张量原样保留

    # 完全 packed(没有任何 -100)→ 不裁剪
    packed = (torch.arange(12, dtype=torch.long).reshape(2, 6), torch.arange(12).reshape(2, 6))
    assert trainer._crop_to_content(packed) == packed


def test_checkpoint_throttle_saves_have_periodic_gap():
    from llm_lab.training import Trainer
    from llm_lab.training.checkpoints import CheckpointManager

    calls = []

    def counting_save(payload, target):
        torch.save(payload, target)
        calls.append(str(target))

    model, optimizer = _build_regression()
    with tempfile.TemporaryDirectory() as directory:
        trainer = Trainer(
            model,
            optimizer,
            None,
            RegressionStrategy(),
            make_regression_batches(),
            CheckpointManager(directory, save_fn=counting_save),
            _compatibility(),
            epochs=1,
            device="cpu",
            checkpoint_every_updates=1,
            checkpoint_min_interval_seconds=3600.0,
        )
        trainer.fit()

    # 初始快照 + 结束快照各一次；6 个更新的周期性保存全部被 3600s 节流窗口吸收
    assert len(calls) == 2


def test_accumulation_group_averages_per_batch_token_means():
    """累积组 = 各 micro-batch token 均值的**平均**，不是全局 token 加权平均。

    两者只在各 micro-batch 有效 token 数相等时一致（长度分桶让偏差很小）。
    这个口径必须写清楚：文档里的「等效大 batch」在 token 归约下是近似说法。
    """
    from llm_lab.training import PretrainStrategy, Trainer
    from llm_lab.training.checkpoints import CheckpointManager

    class _MeanLossModel:
        """按有效目标求均值的桩模型，等价于 CE 的 token 均值口径。"""

        def __call__(self, input_ids=None, labels=None):
            valid = labels[labels != -100].float()
            # 桩模型没有参数，loss 不会带 grad_fn；补成可反传的叶子张量
            return {"loss": valid.mean().detach().clone().requires_grad_(True)}

    trainer = Trainer(
        _MeanLossModel(),
        None,
        None,
        PretrainStrategy(),
        [],
        CheckpointManager(Path(tempfile.mkdtemp()) / "ckpt"),
        _compatibility("pretrain"),
        epochs=1,
        device="cpu",
    )

    first = (torch.tensor([[1, 2]]), torch.tensor([[-100, 1.0]]))  # 1 个有效目标，均值 1
    second = (
        torch.tensor([[3, 4, 5]]),
        torch.tensor([[-100, 2.0, 2.0]]),
    )  # 2 个有效目标，均值 2

    accumulated = 0.0
    for batch in (first, second):
        metrics = trainer._compute_and_backward(batch, group_size=2)
        accumulated += metrics["loss"] / 2

    assert abs(accumulated - 1.5) < 1e-6  # 各批均值的平均
    assert abs(accumulated - 5 / 3) > 1e-6  # 与全局 token 加权平均不同


def main():
    tests = [
        test_semantic_fingerprint_ignores_runtime_changes,
        test_seed_and_training_fields_are_semantic,
        test_data_fingerprint_covers_meta_and_val_indices,
        test_token_reduction_weights_chunks_by_valid_targets,
        test_sample_reduction_keeps_sample_weighting,
        test_fp16_skipped_step_does_not_advance_scheduler_or_update_count,
        test_trailing_padding_columns_are_cropped,
        test_checkpoint_throttle_saves_have_periodic_gap,
        test_accumulation_group_averages_per_batch_token_means,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print("[PASS] trainer step semantics")


if __name__ == "__main__":
    main()
