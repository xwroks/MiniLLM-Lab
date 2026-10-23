"""原子、可恢复 checkpoint 测试。"""

from __future__ import annotations

import random
import sys
import tempfile
import threading
import time
from pathlib import Path

import numpy as np
import torch


ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def build_training_objects():
    model = torch.nn.Linear(2, 1)
    optimizer = torch.optim.AdamW(model.parameters(), lr=1e-3)
    scheduler = torch.optim.lr_scheduler.LambdaLR(optimizer, lambda _: 1.0)
    return model, optimizer, scheduler


def test_checkpoint_round_trip_restores_training_and_rng_state():
    from llm_lab.training.checkpoints import CheckpointCompatibility, CheckpointManager
    from llm_lab.training.state import TrainerState

    random.seed(7)
    np.random.seed(7)
    torch.manual_seed(7)
    model, optimizer, scheduler = build_training_objects()
    loss = model(torch.ones(1, 2)).sum()
    loss.backward()
    optimizer.step()
    scheduler.step()
    state = TrainerState(epoch=2, batch_index=3, micro_step=4, update_step=5)
    compatibility = CheckpointCompatibility("cfg", "tok", "data", "pretrain")

    with tempfile.TemporaryDirectory() as tmpdir:
        manager = CheckpointManager(tmpdir)
        path = manager.save("latest", model, optimizer, scheduler, None, state, compatibility)
        expected_python = random.random()
        expected_numpy = float(np.random.random())
        expected_torch = float(torch.rand(()))
        with torch.no_grad():
            for parameter in model.parameters():
                parameter.zero_()
        loaded = manager.load(path, model, optimizer, scheduler, None, compatibility)
        assert loaded.state == state
        assert random.random() == expected_python
        assert float(np.random.random()) == expected_numpy
        assert float(torch.rand(())) == expected_torch
        assert any(parameter.abs().sum() > 0 for parameter in model.parameters())


def test_failed_atomic_write_preserves_previous_checkpoint():
    from llm_lab.training.checkpoints import CheckpointCompatibility, CheckpointManager
    from llm_lab.training.state import TrainerState

    model, optimizer, scheduler = build_training_objects()
    compatibility = CheckpointCompatibility("cfg", "tok", "data", "pretrain")
    state = TrainerState(update_step=1)
    with tempfile.TemporaryDirectory() as tmpdir:
        manager = CheckpointManager(tmpdir)
        path = manager.save("latest", model, optimizer, scheduler, None, state, compatibility)
        previous = path.read_bytes()

        def broken_save(payload, destination):
            Path(destination).write_bytes(b"partial")
            raise OSError("disk full")

        manager = CheckpointManager(tmpdir, save_fn=broken_save)
        try:
            manager.save("latest", model, optimizer, scheduler, None, state, compatibility)
        except OSError:
            pass
        else:
            raise AssertionError("模拟写入失败未传播")
        assert path.read_bytes() == previous
        assert not list(Path(tmpdir).glob("*.tmp"))


def test_checkpoint_rejects_incompatible_inputs():
    from llm_lab.training.checkpoints import CheckpointCompatibility, CheckpointManager
    from llm_lab.training.state import TrainerState

    model, optimizer, scheduler = build_training_objects()
    original = CheckpointCompatibility("cfg", "tok", "data", "pretrain")
    changed = CheckpointCompatibility("cfg2", "tok", "data", "pretrain")
    with tempfile.TemporaryDirectory() as tmpdir:
        manager = CheckpointManager(tmpdir)
        path = manager.save(
            "latest", model, optimizer, scheduler, None, TrainerState(), original
        )
        try:
            manager.load(path, model, optimizer, scheduler, None, changed)
        except ValueError as exc:
            assert "config_fingerprint" in str(exc)
        else:
            raise AssertionError("不兼容 checkpoint 未被拒绝")


def test_checkpoint_save_waits_for_a_transient_windows_reader():
    if sys.platform != "win32":
        return

    from llm_lab.training.checkpoints import CheckpointCompatibility, CheckpointManager
    from llm_lab.training.state import TrainerState

    model, optimizer, scheduler = build_training_objects()
    compatibility = CheckpointCompatibility("cfg", "tok", "data", "pretrain")
    with tempfile.TemporaryDirectory() as tmpdir:
        manager = CheckpointManager(tmpdir)
        manager.save(
            "latest",
            model,
            optimizer,
            scheduler,
            None,
            TrainerState(update_step=1),
            compatibility,
        )
        index_path = Path(tmpdir) / "index.json"
        reader = index_path.open("rb")
        release = threading.Timer(0.5, reader.close)
        release.start()
        started = time.monotonic()
        try:
            manager.save(
                "latest",
                model,
                optimizer,
                scheduler,
                None,
                TrainerState(update_step=2),
                compatibility,
            )
        finally:
            reader.close()
            release.join()

        assert time.monotonic() - started >= 0.4
        assert '"update_step": 2' in index_path.read_text(encoding="utf-8")


def main():
    tests = [
        test_checkpoint_round_trip_restores_training_and_rng_state,
        test_failed_atomic_write_preserves_previous_checkpoint,
        test_checkpoint_rejects_incompatible_inputs,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} checkpoint manager tests")


if __name__ == "__main__":
    main()
