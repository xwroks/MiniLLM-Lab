"""训练必须把进度写到终端，而不是只在 JSON 里留下结果。"""

from __future__ import annotations

import sys
import tempfile
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


class _RegressionStrategy:
    name = "pretrain"

    def compute(self, model, batch, context=None):
        from llm_lab.training import StageOutput

        x, target = batch
        loss = (model(x) - target).pow(2).mean()
        return StageOutput(loss=loss, metrics={"loss": float(loss.detach())})


def _batches():
    return [(torch.tensor([[float(i)]]), torch.tensor([[float(i)]])) for i in range(1, 4)]


def test_trainer_prints_start_progress_and_summary(capsys):
    from llm_lab.training import CheckpointCompatibility, CheckpointManager, Trainer

    model = torch.nn.Linear(1, 1)
    optimizer = torch.optim.SGD(model.parameters(), lr=0.01)
    with tempfile.TemporaryDirectory() as directory:
        trainer = Trainer(
            model,
            optimizer,
            None,
            _RegressionStrategy(),
            _batches(),
            CheckpointManager(directory),
            CheckpointCompatibility("cfg", "tok", "data", "pretrain"),
            epochs=1,
            device="cpu",
            checkpoint_every_updates=99,
        )
        summary = trainer.fit()

    output = capsys.readouterr().out
    assert summary.state.update_step == 3
    assert "开始训练" in output
    assert "step 1" in output
    assert "step 3" in output
    assert "训练结束" in output
    assert "参数更新 3 次" in output
