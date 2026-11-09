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


def test_source_fingerprint_makes_meta_mode_sensitive_to_raw_data(tmp_path, monkeypatch):
    """meta 模式下也要能发现"数据换了"。

    之前 meta 只含 stage/count/seq_len/source 文件名：同形状的另一个数据集
    会得到完全相同的 meta，恢复训练不会被拦下。现在 prepare 把原始 jsonl 的
    sha256 写进 meta，数据指纹随之变化。
    """
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path / "processed")
    (tmp_path / "processed").mkdir()
    raw = tmp_path / "raw.jsonl"
    raw.write_text('{"text": "第一条"}\n', encoding="utf-8")

    class _Tokenizer:
        bos_token_id = 1
        eos_token_id = 2
        pad_token_id = 0

        def __call__(self, text, **_kwargs):
            class _Result:
                input_ids = [10, 11]

            return _Result()

    meta = prepare.preprocess_pretrain(raw, _Tokenizer(), seq_len=16)

    assert meta["source_fingerprint"]
    fingerprint_before = _data_fingerprint("pretrain", tmp_path / "processed", "meta")

    # 同样形状、同样文件名，但内容换了 → meta 变化 → 指纹变化
    raw.write_text('{"text": "换了一条"}\n', encoding="utf-8")
    meta_after = prepare.preprocess_pretrain(raw, _Tokenizer(), seq_len=16)

    assert meta_after["source_fingerprint"] != meta["source_fingerprint"]
    assert _data_fingerprint("pretrain", tmp_path / "processed", "meta") != fingerprint_before
