"""变长数据布局（token 平铺 + offsets）与 batch 级动态补齐。

生产数据用变长布局：磁盘只按有效 token 计，padding 留到 batch 阶段按
「batch 内最长」补齐。旧版定宽布局仍要能读（用户不必立刻重新 prepare）。
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

import numpy as np
import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def _write_ragged_stage(directory: Path, stage: str, lengths: list[int]) -> None:
    """写一份最小的变长布局数据（ids 用递增的假 token）。"""
    directory.mkdir(parents=True, exist_ok=True)
    ids = []
    labels = []
    for index, length in enumerate(lengths):
        start = index * 10
        ids.extend(range(start, start + length))
        labels.extend(range(start, start + length))
    np.asarray(ids, dtype=np.int32).tofile(directory / f"{stage}_input_ids.bin")
    np.asarray(labels, dtype=np.int32).tofile(directory / f"{stage}_labels.bin")
    offsets = np.zeros(len(lengths) + 1, dtype="<u4")
    offsets[1:] = np.cumsum(np.asarray(lengths, dtype=np.uint64))
    offsets.tofile(directory / f"{stage}_offsets.bin")
    np.asarray(lengths, dtype=np.int32).tofile(directory / f"{stage}_lengths.bin")
    (directory / f"{stage}_val_indices.bin").write_bytes(b"")  # 空验证集
    meta = {
        "format_version": 1,
        "layout": "ragged",
        "stage": stage,
        "count": len(lengths),
        "seq_len": max(lengths),
        "configured_seq_len": 512,
        "total_tokens": int(sum(lengths)),
        "source": "raw.jsonl",
        "tokenizer_fingerprint": "tok",
        "split": {
            "method": "sha256-content-5pct",
            "val_fraction": 0.05,
            "val_count": 0,
            "indices_file": f"{stage}_val_indices.bin",
            "indices_dtype": "<u4",
        },
        "files": {
            "input_ids": f"{stage}_input_ids.bin",
            "labels": f"{stage}_labels.bin",
            "offsets": f"{stage}_offsets.bin",
            "lengths": f"{stage}_lengths.bin",
        },
    }
    (directory / f"{stage}_meta.json").write_text(
        json.dumps(meta, ensure_ascii=False), encoding="utf-8"
    )


def test_ragged_dataset_returns_samples_without_padding(tmp_path):
    from llm_lab.data import MemmapDataset

    _write_ragged_stage(tmp_path, "pretrain", [3, 7, 5])

    dataset = MemmapDataset(tmp_path, "pretrain", split="train")

    assert len(dataset) == 3
    assert [int(dataset[index][0].shape[0]) for index in range(3)] == [3, 7, 5]


def test_dynamic_collate_pads_to_the_longest_in_the_batch():
    from llm_lab.data import dynamic_collate

    batch = [
        (torch.tensor([1, 2, 3]), torch.tensor([1, 2, 3])),
        (torch.tensor([4, 5]), torch.tensor([4, 5])),
    ]

    ids, labels = dynamic_collate(batch)

    assert ids.shape == (2, 3)
    assert labels.shape == (2, 3)
    # 短样本的补齐位：ids 用 0，labels 用 -100（不计 loss）
    assert ids[1].tolist() == [4, 5, 0]
    assert labels[1].tolist() == [4, 5, -100]


def test_dynamic_collate_keeps_the_dpo_index_column():
    from llm_lab.data import dynamic_collate

    batch = [
        (torch.tensor([1, 2]), torch.tensor([1, 2]), torch.tensor([3]), torch.tensor([3])),
        (torch.tensor([4, 5, 6]), torch.tensor([4, 5, 6]), torch.tensor([7]), torch.tensor([7])),
    ]

    columns = dynamic_collate(batch)

    # chosen 侧补齐到 batch 内最长；rejected 侧本来就是 1 列
    assert columns[0].shape == (2, 3)
    assert columns[1].shape == (2, 3)
    assert columns[2].shape == (2, 1)


def test_legacy_fixed_width_layout_is_still_readable(tmp_path):
    """旧版定宽数据不必立刻重新 prepare：仍然能读出来。"""
    from llm_lab.data import MemmapDataset

    count, width = 3, 6
    ids = np.arange(count * width, dtype=np.int32).reshape(count, width)
    labels = ids.copy()
    ids.tofile(tmp_path / "pretrain_input_ids.bin")
    labels.tofile(tmp_path / "pretrain_labels.bin")
    np.asarray([width] * count, dtype=np.int32).tofile(tmp_path / "pretrain_lengths.bin")
    (tmp_path / "pretrain_val_indices.bin").write_bytes(b"")  # 空验证集
    meta = {
        "format_version": 1,
        "stage": "pretrain",
        "count": count,
        "seq_len": width,
        "source": "raw.jsonl",
        "tokenizer_fingerprint": "tok",
        "split": {
            "method": "sha256-5pct",
            "val_fraction": 0.05,
            "val_count": 0,
            "indices_file": "pretrain_val_indices.bin",
            "indices_dtype": "<u4",
        },
        "files": {
            "input_ids": "pretrain_input_ids.bin",
            "labels": "pretrain_labels.bin",
            "lengths": "pretrain_lengths.bin",
        },
    }
    (tmp_path / "pretrain_meta.json").write_text(
        json.dumps(meta, ensure_ascii=False), encoding="utf-8"
    )

    dataset = MemmapDataset(tmp_path, "pretrain", split="train")

    assert dataset.layout == "fixed"
    assert dataset[0][0].shape == (width,)


def test_prepared_data_is_readable_and_pads_only_inside_a_batch(tmp_path, monkeypatch):
    """prepare 写出的数据 → 数据集按原长返回 → batch 里才补齐。"""
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    source = tmp_path / "raw.jsonl"
    source.write_text(
        "\n".join(json.dumps({"text": f"第{i}号内容"}, ensure_ascii=False) for i in range(6))
        + "\n",
        encoding="utf-8",
    )
    from transformers import AutoTokenizer

    tokenizer = AutoTokenizer.from_pretrained(str(ROOT_DIR / "llm_lab" / "model"))
    meta = prepare.preprocess_pretrain(source, tokenizer, seq_len=128)

    from llm_lab.data import MemmapDataset, dynamic_collate

    dataset = MemmapDataset(tmp_path, "pretrain", split="train")
    lengths = [int(dataset[index][0].shape[0]) for index in range(len(dataset))]

    assert max(lengths) == meta["seq_len"]
    assert sum(lengths) == meta["total_tokens"]
    ids, _labels = dynamic_collate([dataset[index] for index in range(len(dataset))])
    assert ids.shape == (len(dataset), max(lengths))
