from __future__ import annotations

import json

import pytest


def test_prepare_rejects_zero_length_output(monkeypatch, tmp_path):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    for stage in ("pretrain", "sft", "dpo"):
        files = (
            {"input_ids": f"{stage}_input_ids.bin", "labels": f"{stage}_labels.bin"}
            if stage != "dpo"
            else {
                "chosen_input_ids": "dpo_chosen_input_ids.bin",
                "chosen_labels": "dpo_chosen_labels.bin",
                "rejected_input_ids": "dpo_rejected_input_ids.bin",
                "rejected_labels": "dpo_rejected_labels.bin",
            }
        )
        for name in files.values():
            (tmp_path / name).write_bytes(b"")
        (tmp_path / f"{stage}_meta.json").write_text(
            json.dumps(
                {
                    "stage": stage,
                    "count": 1,
                    "seq_len": 8,
                    "files": files,
                }
            ),
            encoding="utf-8",
        )
    with pytest.raises(ValueError, match="pretrain"):
        prepare.validate_prepared_outputs({"pretrain": 8, "sft": 8, "dpo": 8})


def test_offline_missing_file_never_imports_downloader(monkeypatch, tmp_path):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "RAW_DIR", tmp_path)
    with pytest.raises(FileNotFoundError):
        prepare.download_dataset("pretrain", offline=True)
