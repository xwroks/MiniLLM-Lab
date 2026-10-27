from __future__ import annotations

import pytest
import torch

from llm_lab.console.domain.models import GenerateTaskSpec
from llm_lab.console.workers.generate import GenerationWorkerContext, run_generate_worker
from llm_lab.training import (
    CheckpointCompatibility,
    CheckpointManager,
    ControlDecision,
    ScriptedTrainingControl,
    StageOutput,
    Trainer,
    TrainingPaused,
)


class Strategy:
    name = "pretrain"

    def compute(self, model, batch, context):
        x, target = batch
        loss = (model(x) - target).pow(2).mean()
        return StageOutput(loss, {"loss": float(loss.detach())})


def _objects(seed=3):
    torch.manual_seed(seed)
    model = torch.nn.Linear(1, 1)
    optimizer = torch.optim.SGD(model.parameters(), lr=0.01)
    scheduler = torch.optim.lr_scheduler.LambdaLR(optimizer, lambda _: 1.0)
    return model, optimizer, scheduler


def test_tiny_cpu_pause_resume_and_generate_adapter(tmp_path):
    batches = [
        (torch.tensor([[1.0]]), torch.tensor([[3.0]])),
        (torch.tensor([[2.0]]), torch.tensor([[5.0]])),
        (torch.tensor([[3.0]]), torch.tensor([[7.0]])),
    ]
    compatibility = CheckpointCompatibility("cfg", "tok", "data", "pretrain")
    manager = CheckpointManager(tmp_path / "checkpoints")
    model, optimizer, scheduler = _objects()
    first = Trainer(
        model,
        optimizer,
        scheduler,
        Strategy(),
        batches,
        manager,
        compatibility,
        epochs=1,
        device="cpu",
        control=ScriptedTrainingControl([ControlDecision.PAUSE]),
    )
    with pytest.raises(TrainingPaused) as paused:
        first.fit()

    resumed_model, resumed_optimizer, resumed_scheduler = _objects(seed=99)
    summary = Trainer(
        resumed_model,
        resumed_optimizer,
        resumed_scheduler,
        Strategy(),
        batches,
        manager,
        compatibility,
        epochs=1,
        device="cpu",
    ).fit(resume_from=paused.value.checkpoint)
    assert summary.state.status == "completed"
    assert summary.state.update_step == 3

    class Engine:
        def stream(self, request):
            from llm_lab.inference import GenerationChunk

            yield GenerationChunk("完成", finish_reason="stop")

    generated = run_generate_worker(
        GenerateTaskSpec(type="generate", checkpoint_id="unused", prompt="你好"),
        GenerationWorkerContext(lambda: False, lambda name, payload: None),
        engine=Engine(),
    )
    assert generated.status == "completed"
    assert generated.summary["preview"] == "完成"
