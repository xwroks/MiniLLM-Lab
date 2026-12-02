"""守卫：prepare 的模块级配置必须能穿透到拆分后的实现层。

实现体在 ``prepare_helpers`` / ``prepare_stages``。一旦某个入口改成直接绑定常量，
测试仍会绿，但产物会静默写进仓库的 ``data/processed``（该目录被 gitignore，
门禁也看不见）。本文件把这条缝永久锁住。
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT))


@pytest.fixture(scope="module")
def tokenizer():
    from transformers import AutoTokenizer

    return AutoTokenizer.from_pretrained(str(ROOT / "llm_lab" / "model"))


def _write_jsonl(path: Path, rows: list[dict]) -> Path:
    text = "\n".join(json.dumps(row, ensure_ascii=False) for row in rows) + "\n"
    path.write_text(text, encoding="utf-8")
    return path


def _snapshot(directory: Path) -> dict[str, int]:
    if not directory.exists():
        return {}
    return {path.name: path.stat().st_mtime_ns for path in directory.iterdir() if path.is_file()}


def test_processed_dir_patch_redirects_every_stage(monkeypatch, tmp_path, tokenizer):
    """三个阶段的实现都必须读注入的 processed_dir，而不是模块内绑定的旧路径。"""
    from llm_lab.data import prepare

    repo_processed = ROOT / "data" / "processed"
    before = _snapshot(repo_processed)
    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)

    pretrain = _write_jsonl(
        tmp_path / "pre.jsonl", [{"text": f"第{i}条预训练样本"} for i in range(12)]
    )
    prepare.preprocess_pretrain(pretrain, tokenizer, seq_len=16)
    assert (tmp_path / "pretrain_meta.json").is_file()

    sft = _write_jsonl(
        tmp_path / "sft.jsonl", [{"input": "问题", "output": "回答"} for _ in range(8)]
    )
    prepare.preprocess_sft(sft, tokenizer, seq_len=64)
    assert (tmp_path / "sft_meta.json").is_file()

    dpo = _write_jsonl(
        tmp_path / "dpo.jsonl",
        [{"prompt": "问题", "chosen": "好", "rejected": "坏"} for _ in range(8)],
    )
    prepare.preprocess_dpo(dpo, tokenizer, seq_len=64)
    assert (tmp_path / "dpo_meta.json").is_file()

    assert _snapshot(repo_processed) == before, "有产物写进了仓库的 data/processed"


def test_is_val_sample_patch_reaches_stage_implementation(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    monkeypatch.setattr(prepare, "_is_val_sample", lambda content: True)

    source = _write_jsonl(tmp_path / "pre.jsonl", [{"text": f"样本{i}"} for i in range(10)])
    meta = prepare.preprocess_pretrain(source, tokenizer, seq_len=16)

    assert meta["count"] == 10
    assert meta["split"]["val_count"] == 10, "切分策略没有被注入到实现层"


def test_raw_dir_tokenizer_and_download_patches_reach_prepare_all(monkeypatch, tmp_path):
    from llm_lab.data import prepare

    seen: list[object] = []
    monkeypatch.setattr(prepare, "RAW_DIR", tmp_path / "raw")
    assert prepare.resolve_raw_dir(None) == tmp_path / "raw"

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path / "processed")
    monkeypatch.setattr(prepare, "load_tokenizer", lambda: seen.append("tokenizer") or object())

    def fake_download(stage: str, **kwargs):
        seen.append(("download", stage))
        path = tmp_path / f"{stage}.jsonl"
        path.write_text("{}\n", encoding="utf-8")
        return path

    monkeypatch.setattr(prepare, "download_dataset", fake_download)
    monkeypatch.setattr(
        prepare,
        "preprocess_pretrain",
        lambda *args, **kwargs: {"count": 1, "split": {"val_count": 0}},
    )
    monkeypatch.setattr(prepare, "validate_prepared_outputs", lambda *args, **kwargs: None)

    result = prepare.prepare_all(stages="pretrain", seq_lens={"pretrain": 8})

    assert "tokenizer" in seen
    assert ("download", "pretrain") in seen
    assert result["pretrain"]["count"] == 1
