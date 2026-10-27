"""预处理数据清单测试。"""

from __future__ import annotations

import json
import sys
import tempfile
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def test_manifest_round_trip():
    from llm_lab.data import DataManifest

    manifest = DataManifest(
        format_version=1,
        stage="sft",
        count=8,
        seq_len=64,
        files={"input_ids": "sft_input_ids.bin", "labels": "sft_labels.bin"},
        tokenizer_fingerprint="abc",
        source="source.jsonl",
        skipped_count=2,
        lengths_file=None,
    )
    with tempfile.TemporaryDirectory() as tmpdir:
        path = Path(tmpdir) / "manifest.json"
        manifest.save(path)
        loaded = DataManifest.load(path)
    assert loaded == manifest


def test_manifest_rejects_non_object_json():
    """清单被误写成数组/字符串时应报「损坏」，而不是漏出 AttributeError。"""
    from llm_lab.data import DataManifest

    with tempfile.TemporaryDirectory() as tmpdir:
        path = Path(tmpdir) / "manifest.json"
        path.write_text('["not", "a", "manifest"]', encoding="utf-8")
        try:
            DataManifest.load(path)
        except ValueError as exc:
            assert "顶层应为对象" in str(exc)
        else:
            raise AssertionError("非对象 JSON 必须被拒绝")


def test_manifest_rejects_incompatible_training_inputs():
    from llm_lab.data import DataManifest

    manifest = DataManifest(
        format_version=1,
        stage="pretrain",
        count=4,
        seq_len=32,
        files={},
        tokenizer_fingerprint="tok-a",
        source="x",
        skipped_count=0,
    )
    for kwargs, expected in [
        ({"expected_stage": "sft", "seq_len": 32, "tokenizer_fingerprint": "tok-a"}, "stage"),
        (
            {"expected_stage": "pretrain", "seq_len": 64, "tokenizer_fingerprint": "tok-a"},
            "seq_len",
        ),
        (
            {"expected_stage": "pretrain", "seq_len": 32, "tokenizer_fingerprint": "tok-b"},
            "tokenizer",
        ),
    ]:
        try:
            manifest.validate(**kwargs)
        except ValueError as exc:
            assert expected in str(exc)
        else:
            raise AssertionError(f"不兼容清单未被拒绝: {kwargs}")


def test_manifest_rejects_malformed_json():
    from llm_lab.data import DataManifest

    with tempfile.TemporaryDirectory() as tmpdir:
        path = Path(tmpdir) / "bad.json"
        path.write_text(json.dumps({"stage": "sft"}), encoding="utf-8")
        try:
            DataManifest.load(path)
        except ValueError as exc:
            assert "清单" in str(exc)
        else:
            raise AssertionError("损坏清单未被拒绝")


def main():
    tests = [
        test_manifest_round_trip,
        test_manifest_rejects_incompatible_training_inputs,
        test_manifest_rejects_malformed_json,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} data manifest tests")


if __name__ == "__main__":
    main()
