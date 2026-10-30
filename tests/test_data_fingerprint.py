"""数据指纹模式：meta（默认）与 content（字节级）。"""

from __future__ import annotations

import pytest

from core.config_schema import ExperimentConfig
from llm_lab.training.runner import _data_fingerprint


def _write_dataset(directory) -> None:
    (directory / "pretrain_meta.json").write_text("{}", encoding="utf-8")
    (directory / "pretrain_val_indices.bin").write_bytes(b"\x00\x00\x00\x00")
    (directory / "pretrain_input_ids.bin").write_bytes(b"\x00\x00\x00\x01")
    (directory / "pretrain_labels.bin").write_bytes(b"\x00\x00\x00\x01")


def test_content_mode_detects_binary_change(tmp_path):
    _write_dataset(tmp_path)
    meta_before = _data_fingerprint("pretrain", tmp_path, "meta")
    content_before = _data_fingerprint("pretrain", tmp_path, "content")

    (tmp_path / "pretrain_input_ids.bin").write_bytes(b"\x00\x00\x00\x02")

    assert _data_fingerprint("pretrain", tmp_path, "meta") == meta_before
    assert _data_fingerprint("pretrain", tmp_path, "content") != content_before


def test_unknown_fingerprint_mode_is_rejected(tmp_path):
    _write_dataset(tmp_path)
    with pytest.raises(ValueError):
        _data_fingerprint("pretrain", tmp_path, "bytes")


def test_config_defaults_to_meta_and_validates_mode():
    config = ExperimentConfig.from_mapping({})
    assert config.data.fingerprint_mode == "meta"

    with pytest.raises(ValueError):
        ExperimentConfig.from_mapping({"data": {"fingerprint_mode": "bytes"}})
