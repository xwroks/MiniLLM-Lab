from __future__ import annotations

import pytest

from pipeline.data import prepare


def test_normalize_stages_accepts_common_forms():
    assert prepare.normalize_stages(None) == ("pretrain", "sft", "dpo")
    assert prepare.normalize_stages("sft") == ("sft",)
    assert prepare.normalize_stages("pretrain,sft") == ("pretrain", "sft")
    assert prepare.normalize_stages("sft pretrain") == ("pretrain", "sft")
    assert prepare.normalize_stages(["dpo", "pretrain", "dpo"]) == ("pretrain", "dpo")


def test_converter_default_outputs_match_prepare_inputs():
    from llm_lab.data.convert import DEFAULT_OUTPUTS

    assert {stage: path.name for stage, path in DEFAULT_OUTPUTS.items()} == prepare.DATASET_FILES


def test_download_dataset_uses_configured_files_and_dir(tmp_path):
    custom = {"pretrain": "corpus.jsonl", "sft": "chat.jsonl", "dpo": "pairs.jsonl"}
    (tmp_path / "chat.jsonl").write_text("{}\n", encoding="utf-8")

    path = prepare.download_dataset(
        "sft", offline=True, dataset_files=custom, raw_dir=tmp_path
    )

    assert path == tmp_path / "chat.jsonl"


def test_resolve_raw_dir_relative_to_project():
    assert prepare.resolve_raw_dir() == prepare.RAW_DIR
    assert prepare.resolve_raw_dir("data/raw") == prepare.ROOT_DIR / "data" / "raw"


def test_prepare_all_passes_configured_files(monkeypatch, tmp_path):
    from pathlib import Path

    seen: dict = {}
    files = {"pretrain": "p.jsonl", "sft": "s.jsonl", "dpo": "d.jsonl"}

    def fake_download(stage, offline=False, dataset_files=None, raw_dir=None):
        seen[stage] = (dataset_files, Path(raw_dir))
        return tmp_path / f"{stage}.jsonl"

    monkeypatch.setattr(prepare, "download_dataset", fake_download)
    monkeypatch.setattr(prepare, "load_tokenizer", lambda: object())
    monkeypatch.setattr(
        prepare,
        "preprocess_sft",
        lambda source, tokenizer, seq_len, subset_size: {
            "stage": "sft",
            "count": 1,
            "split": {"val_count": 0},
        },
    )
    monkeypatch.setattr(prepare, "validate_prepared_outputs", lambda *args, **kwargs: None)

    prepare.prepare_all(
        dataset_files=files,
        raw_dir=tmp_path,
        stages="sft",
        seq_lens={"sft": 8},
    )

    assert seen == {"sft": (files, tmp_path)}


def test_normalize_stages_rejects_unknown_and_empty():
    with pytest.raises(ValueError, match="未知"):
        prepare.normalize_stages("pretrain,unknown")
    with pytest.raises(ValueError, match="至少"):
        prepare.normalize_stages([])


def test_prepare_all_only_runs_selected_stage(monkeypatch, tmp_path):
    calls: list[str] = []
    validated: list[str] = []

    monkeypatch.setattr(
        prepare,
        "download_dataset",
        lambda stage, offline=False, **kwargs: tmp_path / f"{stage}.jsonl",
    )
    monkeypatch.setattr(prepare, "load_tokenizer", lambda: object())

    def fake_preprocessor(stage):
        def run(source_path, tokenizer, seq_len, subset_size):
            calls.append(stage)
            return {"stage": stage, "count": 2, "split": {"val_count": 0}}

        return run

    for stage in prepare.VALID_STAGES:
        monkeypatch.setattr(prepare, f"preprocess_{stage}", fake_preprocessor(stage))

    def fake_validate(seq_lens, stages=None):
        validated.extend(prepare.normalize_stages(stages))

    monkeypatch.setattr(prepare, "validate_prepared_outputs", fake_validate)

    result = prepare.prepare_all(
        dataset_size="miniature",
        seq_lens={"pretrain": 8, "sft": 8, "dpo": 8},
        stages="sft",
    )

    assert calls == ["sft"]
    assert list(result) == ["sft"]
    assert validated == ["sft"]


def test_prepare_all_defaults_to_all_stages(monkeypatch, tmp_path):
    calls: list[str] = []
    validated: list[str] = []

    monkeypatch.setattr(
        prepare,
        "download_dataset",
        lambda stage, offline=False, **kwargs: tmp_path / f"{stage}.jsonl",
    )
    monkeypatch.setattr(prepare, "load_tokenizer", lambda: object())

    def fake_preprocessor(stage):
        def run(source_path, tokenizer, seq_len, subset_size):
            calls.append(stage)
            return {"stage": stage, "count": 1, "split": {"val_count": 0}}

        return run

    for stage in prepare.VALID_STAGES:
        monkeypatch.setattr(prepare, f"preprocess_{stage}", fake_preprocessor(stage))

    monkeypatch.setattr(
        prepare,
        "validate_prepared_outputs",
        lambda seq_lens, stages=None: validated.extend(prepare.normalize_stages(stages)),
    )

    prepare.prepare_all(seq_lens={"pretrain": 8, "sft": 8, "dpo": 8})

    assert calls == ["pretrain", "sft", "dpo"]
    assert validated == ["pretrain", "sft", "dpo"]


def test_validate_prepared_outputs_only_checks_selected_stages(monkeypatch):
    from llm_lab.readiness import checks
    from llm_lab.readiness.models import CheckResult

    seen: list[str] = []

    def fake_validate(stage, processed_dir, expected_seq_len=None, **kwargs):
        seen.append(stage)
        if stage == "pretrain":
            raise AssertionError("不应校验未选中的 pretrain")
        return CheckResult(f"data.{stage}", "pass", "ok")

    monkeypatch.setattr(checks, "validate_stage_data", fake_validate)
    prepare.validate_prepared_outputs({"pretrain": 8, "sft": 8}, stages=["sft"])
    assert seen == ["sft"]


def test_cli_prepare_accepts_stage_list():
    from llm_lab.cli import build_parser

    args = build_parser().parse_args(["prepare", "--stages", "pretrain,sft"])
    assert prepare.normalize_stages(args.stages) == ("pretrain", "sft")

    args = build_parser().parse_args(["prepare", "--stages", "sft", "dpo"])
    assert prepare.normalize_stages(args.stages) == ("sft", "dpo")
