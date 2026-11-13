"""validate_stage_data 的专项测试（此前零覆盖，属 P2 清理建议的落实）。

该函数是 prepare `__main__` 收尾与 doctor 就绪检查共用的门禁:
meta 缺字段/文件字节数对不上/tokenizer 指纹漂移都必须 fail 并给出 remediation。
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def write_valid_stage(tmp_path: Path, stage: str, count: int = 4, seq_len: int = 8):
    """按 meta 约定造出一份自洽的阶段数据。"""
    processed = tmp_path / "processed"
    processed.mkdir()
    keys = {
        "pretrain": ("input_ids", "labels"),
        "sft": ("input_ids", "labels"),
        "dpo": ("chosen_input_ids", "chosen_labels", "rejected_input_ids", "rejected_labels"),
    }[stage]
    files = {}
    expected_bytes = count * seq_len * 4
    for key in keys:
        name = f"{stage}_{key}.bin"
        (processed / name).write_bytes(b"\x00" * expected_bytes)
        files[key] = name
    files["lengths"] = f"{stage}_lengths.bin"
    (processed / files["lengths"]).write_bytes(b"\x00" * (count * 4))
    meta = {
        "stage": stage,
        "count": count,
        "seq_len": seq_len,
        "tokenizer_fingerprint": "abc123",
        "files": files,
    }
    (processed / f"{stage}_meta.json").write_text(
        json.dumps(meta, ensure_ascii=False), encoding="utf-8"
    )
    return processed


def test_validate_stage_data_passes_on_consistent_stage(tmp_path):
    from llm_lab.readiness.checks import validate_stage_data

    processed = write_valid_stage(tmp_path, "pretrain")
    result = validate_stage_data("pretrain", processed, expected_seq_len=8)
    assert result.status == "pass"
    assert result.details["count"] == 4


def test_validate_stage_data_fails_when_data_is_wider_than_the_configured_bound(tmp_path):
    """数据比配置上界还宽 → 必须失败（它是用更大的 seq_len 准备的）。"""
    from llm_lab.readiness.checks import validate_stage_data

    processed = write_valid_stage(tmp_path, "sft", seq_len=128)
    result = validate_stage_data("sft", processed, expected_seq_len=64)
    assert result.status == "fail"
    assert "seq_len" in result.message
    assert result.remediation == "运行 MiniLLM-Lab prepare 后重试"


def test_validate_stage_data_accepts_narrower_rows(tmp_path):
    """数据行宽比配置上界窄是正常的（prepare 按实际最长样本存储）。"""
    from llm_lab.readiness.checks import validate_stage_data

    processed = write_valid_stage(tmp_path, "sft", seq_len=8)
    result = validate_stage_data("sft", processed, expected_seq_len=64)
    assert result.status == "pass"
    assert result.details["seq_len"] == 8


def test_validate_stage_data_fails_on_corrupt_data_file(tmp_path):
    from llm_lab.readiness.checks import validate_stage_data

    processed = write_valid_stage(tmp_path, "dpo")
    # 追加一个多余 token → 文件字节数与 meta 的 count*seq_len*4 不再一致
    target = processed / "dpo_chosen_input_ids.bin"
    target.write_bytes(target.read_bytes() + b"\x00\x00\x00\x00")
    result = validate_stage_data("dpo", processed)
    assert result.status == "fail"
    assert "大小" in result.message


def test_validate_stage_data_fails_on_tokenizer_drift(tmp_path):
    from llm_lab.readiness.checks import validate_stage_data

    processed = write_valid_stage(tmp_path, "pretrain")
    result = validate_stage_data("pretrain", processed, expected_tokenizer_fingerprint="brand-new")
    assert result.status == "fail"
    assert "tokenizer fingerprint 不一致" in result.message
