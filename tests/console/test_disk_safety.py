from __future__ import annotations

import pytest
import torch

from llm_lab.training import CheckpointCompatibility, CheckpointManager, TrainerState


def test_failed_checkpoint_keeps_previous_valid_file(tmp_path):
    manager = CheckpointManager(tmp_path)
    model = torch.nn.Linear(1, 1)
    optimizer = torch.optim.SGD(model.parameters(), lr=0.1)
    compatibility = CheckpointCompatibility("cfg", "tok", "data", "stage")
    previous = manager.save(
        "latest", model, optimizer, None, None, TrainerState(update_step=1), compatibility
    )
    manager.save_fn = lambda payload, target: (_ for _ in ()).throw(OSError("disk full"))

    with pytest.raises(OSError):
        manager.save(
            "latest", model, optimizer, None, None, TrainerState(update_step=2), compatibility
        )

    assert manager.latest_path() == previous
    assert previous.exists()
