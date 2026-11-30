from __future__ import annotations

import json
from pathlib import Path

from core.hardware import HardwareProfile


def _hardware(cuda: bool) -> HardwareProfile:
    return HardwareProfile(
        has_cuda=cuda,
        device="cuda" if cuda else "cpu",
        gpu_name="test-gpu" if cuda else "",
        total_vram_gb=12.0 if cuda else 0.0,
        supports_bf16=cuda,
    )


def _write_stage(root: Path, stage: str, *, seq_len: int = 512, count: int = 2) -> None:
    processed = root / "data" / "processed"
    processed.mkdir(parents=True, exist_ok=True)
    keys = (
        ["input_ids", "labels"]
        if stage != "dpo"
        else ["chosen_input_ids", "chosen_labels", "rejected_input_ids", "rejected_labels"]
    )
    files = {}
    for key in keys:
        name = f"{stage}_{key}.bin"
        (processed / name).write_bytes(b"\0" * (count * seq_len * 4))
        files[key] = name
    length_name = f"{stage}_lengths.bin"
    (processed / length_name).write_bytes(b"\0" * (count * 4))
    files["lengths"] = length_name
    (processed / f"{stage}_meta.json").write_text(
        json.dumps(
            {
                "format_version": 1,
                "stage": stage,
                "count": count,
                "seq_len": seq_len,
                "files": files,
                "tokenizer_fingerprint": "test",
                "source": "fixture",
                "skipped_count": 0,
            }
        ),
        encoding="utf-8",
    )


def test_pretrain_fails_when_processed_data_is_missing(tmp_path):
    from llm_lab.readiness import collect_ready_report

    report = collect_ready_report("pretrain", project_root=tmp_path, hardware=_hardware(True))
    assert report.ready is False
    assert report.by_id("data.pretrain").status == "fail"
    assert not (tmp_path / "runs").exists()


def test_sft_requires_pretrain_checkpoint(tmp_path):
    from llm_lab.readiness import collect_ready_report

    _write_stage(tmp_path, "sft")
    report = collect_ready_report("sft", project_root=tmp_path, hardware=_hardware(True))
    assert report.by_id("checkpoint.pretrain").status == "fail"


def test_cpu_requires_explicit_allow_flag(tmp_path):
    from llm_lab.readiness import collect_ready_report

    _write_stage(tmp_path, "pretrain")
    denied = collect_ready_report("pretrain", project_root=tmp_path, hardware=_hardware(False))
    allowed = collect_ready_report(
        "pretrain", project_root=tmp_path, hardware=_hardware(False), allow_cpu=True
    )
    assert denied.by_id("hardware.cuda").status == "fail"
    assert allowed.by_id("hardware.cuda").status == "warn"
    assert allowed.by_id("tokenizer").status == "pass"


def test_macos_cpu_remediation_points_to_allow_cpu(tmp_path, monkeypatch):
    import sys

    from llm_lab.readiness import collect_ready_report

    monkeypatch.setattr(sys, "platform", "darwin")
    _write_stage(tmp_path, "pretrain")
    report = collect_ready_report("pretrain", project_root=tmp_path, hardware=_hardware(False))
    remediation = report.by_id("hardware.cuda").remediation or ""
    assert "--allow-cpu" in remediation
    assert "cu128" not in remediation, "macOS 不应提示安装 CUDA 版 PyTorch"


def test_stage_data_rejects_truncated_binary(tmp_path):
    from llm_lab.readiness import validate_stage_data

    _write_stage(tmp_path, "pretrain")
    target = tmp_path / "data" / "processed" / "pretrain_input_ids.bin"
    target.write_bytes(b"\0" * 8)
    result = validate_stage_data("pretrain", tmp_path / "data" / "processed", 512)
    assert result.status == "fail"
    assert "大小" in result.message


def test_stage_data_rejects_tokenizer_fingerprint_mismatch(tmp_path):
    from llm_lab.readiness import validate_stage_data

    _write_stage(tmp_path, "pretrain")
    result = validate_stage_data(
        "pretrain",
        tmp_path / "data" / "processed",
        512,
        expected_tokenizer_fingerprint="actual-tokenizer",
    )
    assert result.status == "fail"
    assert "tokenizer" in result.message
