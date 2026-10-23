from __future__ import annotations

from pathlib import Path

import pytest

from llm_lab.console.domain.models import TrainTaskSpec
from llm_lab.console.workers.train import run_train_worker
from llm_lab.training import TrainerState, TrainingPaused


def test_train_spec_uses_gpu_exclusive_and_stage_discriminator():
    spec = TrainTaskSpec(type="train.sft", profile="small")

    assert spec.stage == "sft"
    assert spec.resource_class.value == "gpu_exclusive"


def test_training_worker_maps_pause_to_recoverable_result(tmp_path):
    checkpoint = tmp_path / "latest.pth"
    checkpoint.write_bytes(b"checkpoint")

    def fake_training(*args, **kwargs):
        raise TrainingPaused(checkpoint, TrainerState(update_step=3, status="paused"))

    result = run_train_worker(
        TrainTaskSpec(type="train.pretrain"),
        tmp_path,
        run_training=fake_training,
    )

    assert result.status == "paused"
    assert result.recoverable is True
    assert result.update_step == 3
    assert result.checkpoint == str(checkpoint)


def test_invalid_resume_is_failed_before_training_starts(tmp_path):
    called = False

    def fake_training(*args, **kwargs):
        nonlocal called
        called = True

    result = run_train_worker(
        TrainTaskSpec(
            type="train.dpo",
            resume_checkpoint_id="missing-checkpoint",
        ),
        tmp_path,
        run_training=fake_training,
    )

    assert result.status == "failed"
    assert result.error_code == "checkpoint_not_found"
    assert called is False


def test_resume_checkpoint_keeps_stage_subdirectory(tmp_path, monkeypatch):
    checkpoint = tmp_path / "checkpoints" / "pretrain_state" / "latest.pth"
    checkpoint.parent.mkdir(parents=True)
    checkpoint.write_bytes(b"checkpoint")
    monkeypatch.chdir(tmp_path)
    received = {}

    class Summary:
        state = TrainerState(update_step=4)

    def fake_training(*args, **kwargs):
        received.update(kwargs)
        return Summary()

    result = run_train_worker(
        TrainTaskSpec(
            type="train.pretrain",
            resume_checkpoint_id="pretrain_state/latest.pth",
        ),
        tmp_path / "attempt",
        run_training=fake_training,
    )

    assert result.status == "completed"
    assert received["resume_from"] == checkpoint
