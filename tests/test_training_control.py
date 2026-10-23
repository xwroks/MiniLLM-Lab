from __future__ import annotations

import torch
import pytest

from llm_lab.training import CheckpointCompatibility, CheckpointManager, Trainer
from llm_lab.training.control import (
    ControlDecision,
    ScriptedTrainingControl,
    TrainingPaused,
)


class _RegressionStrategy:
    def compute(self, model, batch, context):
        from llm_lab.training import StageOutput

        x, target = batch
        loss = (model(x) - target).pow(2).mean()
        return StageOutput(loss, {"loss": float(loss.detach())})


def _trainer(tmp_path, *, control=None, event_sink=None):
    torch.manual_seed(7)
    model = torch.nn.Linear(1, 1)
    optimizer = torch.optim.SGD(model.parameters(), lr=0.01)
    scheduler = torch.optim.lr_scheduler.LambdaLR(optimizer, lambda _: 1.0)
    batches = [
        (torch.tensor([[1.0]]), torch.tensor([[3.0]])),
        (torch.tensor([[2.0]]), torch.tensor([[5.0]])),
        (torch.tensor([[3.0]]), torch.tensor([[7.0]])),
    ]
    return Trainer(
        model,
        optimizer,
        scheduler,
        _RegressionStrategy(),
        batches,
        CheckpointManager(tmp_path),
        CheckpointCompatibility("cfg", "tok", "data", "regression"),
        epochs=1,
        device="cpu",
        accumulation_steps=2,
        checkpoint_every_updates=99,
        control=control,
        event_sink=event_sink,
    )


def test_pause_waits_for_complete_update_and_saves_resumable_checkpoint(tmp_path):
    control = ScriptedTrainingControl([ControlDecision.PAUSE])

    with pytest.raises(TrainingPaused) as paused:
        _trainer(tmp_path, control=control).fit()

    assert paused.value.state.micro_step == 0
    assert paused.value.state.update_step == 1
    payload = torch.load(paused.value.checkpoint, map_location="cpu", weights_only=True)
    assert payload["optimizer"] is not None
    assert payload["scheduler"] is not None
    assert payload["trainer_state"]["status"] == "paused"


def test_progress_event_fires_after_committed_update(tmp_path):
    events = []

    _trainer(tmp_path, event_sink=events.append).fit(max_updates=1)

    progress = [event for event in events if event.name == "train.progress"]
    assert progress[-1].payload["update_step"] == 1
    assert progress[-1].payload["micro_step"] == 0
