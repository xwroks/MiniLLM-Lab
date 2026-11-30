from __future__ import annotations

import json
from pathlib import Path

import pytest


def _write_state(root: Path, stage: str, name: str = "latest.pth") -> Path:
    state = root / "checkpoints" / f"{stage}_state"
    state.mkdir(parents=True)
    (state / "index.json").write_text(
        json.dumps({"format_version": 1, "latest": name, "name": "latest"}),
        encoding="utf-8",
    )
    checkpoint = state / name
    checkpoint.write_bytes(b"checkpoint")
    return checkpoint


def test_resume_checkpoint_prefers_worker_result(tmp_path):
    from llm_lab.console.supervisor.scheduler import resolve_resume_checkpoint

    explicit = tmp_path / "checkpoints" / "sft_best.pth"
    explicit.parent.mkdir(parents=True)
    explicit.write_bytes(b"checkpoint")

    assert resolve_resume_checkpoint(tmp_path, "sft", str(explicit)) == explicit


def test_resume_checkpoint_falls_back_to_stage_state(tmp_path):
    from llm_lab.console.supervisor.scheduler import resolve_resume_checkpoint

    checkpoint = _write_state(tmp_path, "sft")
    assert resolve_resume_checkpoint(tmp_path, "sft", None) == checkpoint


def test_resume_checkpoint_rejects_unsafe_index_name(tmp_path):
    from llm_lab.console.supervisor.scheduler import resolve_resume_checkpoint

    _write_state(tmp_path, "sft", name="../../secret.pth")
    with pytest.raises(ValueError, match="latest"):
        resolve_resume_checkpoint(tmp_path, "sft", None)


def test_resume_checkpoint_missing_index_is_clear(tmp_path):
    from llm_lab.console.supervisor.scheduler import resolve_resume_checkpoint

    with pytest.raises(ValueError, match="sft"):
        resolve_resume_checkpoint(tmp_path, "sft", None)
