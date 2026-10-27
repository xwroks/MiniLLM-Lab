"""合成语料生成器测试。"""

from __future__ import annotations

import json
from pathlib import Path

from llm_lab.data.synthetic import DEFAULT_COUNTS, generate_synthetic_corpus


def read_jsonl(path: Path) -> list[dict]:
    return [
        json.loads(line) for line in path.read_text(encoding="utf-8").splitlines() if line.strip()
    ]


def test_synthetic_corpus_is_deterministic(tmp_path):
    first = generate_synthetic_corpus(tmp_path / "a", seed=42)
    second = generate_synthetic_corpus(tmp_path / "b", seed=42)
    for stage in ("pretrain", "sft", "dpo"):
        assert first[stage].read_text(encoding="utf-8") == second[stage].read_text(
            encoding="utf-8"
        ), f"{stage} 语料不确定：同 seed 两次生成内容不同"


def test_synthetic_corpus_has_expected_shape(tmp_path):
    paths = generate_synthetic_corpus(tmp_path)

    pretrain = read_jsonl(paths["pretrain"])
    assert len(pretrain) == DEFAULT_COUNTS["pretrain"]
    assert all(isinstance(row["text"], str) and row["text"] for row in pretrain)

    sft = read_jsonl(paths["sft"])
    assert len(sft) == DEFAULT_COUNTS["sft"]
    for row in sft:
        messages = row["messages"]
        assert [message["role"] for message in messages] == ["user", "assistant"]
        assert all(message["content"].strip() for message in messages)

    dpo = read_jsonl(paths["dpo"])
    assert len(dpo) == DEFAULT_COUNTS["dpo"]
    for row in dpo:
        assert row["prompt"].strip()
        assert row["chosen"].strip() and row["rejected"].strip()
        assert row["chosen"] != row["rejected"]


def test_synthetic_corpus_is_small(tmp_path):
    """合成语料必须足够小，否则"不用下载数据"的承诺就失效了。"""
    paths = generate_synthetic_corpus(tmp_path)
    total = sum(path.stat().st_size for path in paths.values())
    assert total < 2 * 1024 * 1024, f"合成语料过大: {total / 1024 / 1024:.1f} MB"
