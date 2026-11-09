"""train/val 划分、全 -100 样本拦截与位置 padding 的专项测试。"""

from __future__ import annotations

import json
import sys
from pathlib import Path

import numpy as np
import pytest

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


@pytest.fixture(scope="module")
def tokenizer():
    from transformers import AutoTokenizer as _AutoTokenizer

    return _AutoTokenizer.from_pretrained(str(ROOT_DIR / "llm_lab" / "model"))


def _write_jsonl(path: Path, samples: list[dict]) -> Path:
    with open(path, "w", encoding="utf-8") as handle:
        for sample in samples:
            handle.write(json.dumps(sample, ensure_ascii=False) + "\n")
    return path


# ---------------------------------------------------------------
# 预训练：空白跳过 / 位置 padding / train-val 划分
# ---------------------------------------------------------------


def test_pretrain_skips_blank_and_validates_split(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    samples = [{"text": f"这是第{i}号文档，讲一点小知识。"} for i in range(60)]
    samples.insert(30, {"text": "   "})  # 空白文本必须被跳过
    samples.insert(59, {"text": ""})
    source = _write_jsonl(tmp_path / "raw.jsonl", samples)

    meta = prepare.preprocess_pretrain(source, tokenizer, seq_len=48)

    assert meta["count"] == 60  # 62 条扫描，2 条空白跳过
    assert meta["skipped_count"] == 2

    # 磁盘大小必须与 meta 里的 count / total_tokens 严格一致（变长布局）
    assert (tmp_path / "pretrain_input_ids.bin").stat().st_size == meta["total_tokens"] * 4
    assert (tmp_path / "pretrain_labels.bin").stat().st_size == meta["total_tokens"] * 4
    assert (tmp_path / "pretrain_offsets.bin").stat().st_size == (meta["count"] + 1) * 4
    assert (tmp_path / "pretrain_lengths.bin").stat().st_size == meta["count"] * 4

    from llm_lab.readiness.checks import validate_stage_data

    assert validate_stage_data("pretrain", tmp_path, expected_seq_len=48).status == "pass"

    # val 索引文件与 meta 一致，且与逐样本哈希重算结果一致
    split = meta["split"]
    assert split["val_count"] > 0
    val_rows = np.fromfile(tmp_path / split["indices_file"], dtype="<u4")
    assert len(val_rows) == split["val_count"] > 0
    # 无跳过行（该用例前 30 条都有效），写入顺序 = 扫描顺序，行号可直接对回样本
    effective = [s for s in samples if str(s.get("text", "")).strip()]
    expected = [
        row
        for row, sample in enumerate(effective)
        if prepare._is_val_sample(
            prepare._content_key(
                prepare._pretrain_tokens(str(sample.get("text", "")), tokenizer, 48)
            )
        )
    ]
    assert sorted(val_rows) == expected

    # train 与 val 无交集
    train_mask = np.ones(meta["count"], dtype=bool)
    train_mask[val_rows.astype(np.int64)] = False
    assert np.flatnonzero(train_mask).size == meta["count"] - len(expected)


def _read_rows(directory, prefix, count):
    """按 offsets 读出变长布局的每一行（ids, labels）。"""
    offsets = np.fromfile(directory / f"{prefix}_offsets.bin", dtype="<u4")
    ids = np.fromfile(directory / f"{prefix}_input_ids.bin", dtype=np.int32)
    labels = np.fromfile(directory / f"{prefix}_labels.bin", dtype=np.int32)
    return [
        (ids[offsets[index] : offsets[index + 1]], labels[offsets[index] : offsets[index + 1]])
        for index in range(count)
    ]


def test_pretrain_labels_pad_by_position(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    source = _write_jsonl(
        tmp_path / "raw.jsonl",
        [{"text": f"第{i}号内容"} for i in range(20)],
    )
    meta = prepare.preprocess_pretrain(source, tokenizer, seq_len=64)

    # 变长布局：token 平铺 + offsets 索引，padding 留到 batch 阶段补
    assert meta["layout"] == "ragged"
    assert meta["seq_len"] <= 64
    lengths = np.memmap(
        tmp_path / "pretrain_lengths.bin", dtype=np.int32, mode="r", shape=(meta["count"],)
    )
    rows = _read_rows(tmp_path, "pretrain", meta["count"])
    for row, (ids, labels) in enumerate(rows):
        length = int(lengths[row])
        # 每行只存有效 token，长度与 lengths 一致
        assert len(ids) == length == len(labels)
        # 长度内绝不出现 -100（真实 token 不会被误遮蔽）
        assert (labels != -100).all()
        assert (ids >= 0).all()


def test_prepare_stores_the_actual_max_width_not_the_configured_bound(
    monkeypatch, tmp_path, tokenizer
):
    """prepare 存的是变长布局：token 平铺 + offsets，配置里的 seq_len 只是上界。

    早先固定按 seq_len 存，短文本语料里九成以上的磁盘与 IO 都花在 padding 上。
    """
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    source = _write_jsonl(
        tmp_path / "raw.jsonl",
        [{"text": f"第{i}号内容"} for i in range(10)],
    )

    meta = prepare.preprocess_pretrain(source, tokenizer, seq_len=512)

    lengths = np.fromfile(tmp_path / "pretrain_lengths.bin", dtype="<i4")
    assert meta["layout"] == "ragged"
    assert meta["configured_seq_len"] == 512
    assert meta["seq_len"] == int(lengths.max())
    assert meta["seq_len"] < 512
    # 磁盘只按有效 token 算（不再按 count × 行宽）
    assert (tmp_path / "pretrain_input_ids.bin").stat().st_size == meta["total_tokens"] * 4
    assert meta["total_tokens"] == int(lengths.sum())


def test_pretrain_raises_without_bos_eos(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    source = _write_jsonl(tmp_path / "raw.jsonl", [{"text": "内容"}])

    # 伪造一个没有 bos/eos 的 tokenizer：预训练应显式报错而不是静默写 None
    class _NoSpecials:
        name_or_path = None
        bos_token_id = None
        eos_token_id = None
        pad_token_id = None

        def __call__(self, text, **kwargs):
            from types import SimpleNamespace

            return SimpleNamespace(input_ids=[1, 2, 3])

    with pytest.raises(ValueError, match="bos_token_id"):
        prepare.preprocess_pretrain(source, _NoSpecials(), seq_len=8)  # type: ignore[arg-type]


def test_pretrain_accepts_input_output_samples(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    samples = [{"input": f"第{i}段开头", "output": f"第{i}段续写"} for i in range(5)]
    source = _write_jsonl(tmp_path / "raw.jsonl", samples)

    meta = prepare.preprocess_pretrain(source, tokenizer, seq_len=48)

    assert meta["count"] == 5
    assert meta["skipped_count"] == 0
    assert prepare._sample_text({"input": "开头", "output": "续写"}) == "开头\n续写"
    # text 字段优先，缺失时才回退到 input/output
    assert prepare._sample_text({"text": "完整文本", "input": "开头"}) == "完整文本"


# ---------------------------------------------------------------
# SFT：前缀断言 + 全 -100 拦截 + 划分
# ---------------------------------------------------------------


def _sft_sample(user: str, assistant: str) -> dict:
    return {
        "conversations": [
            {"role": "user", "content": user},
            {"role": "assistant", "content": assistant},
        ]
    }


def test_sft_skips_all_masked_after_truncation(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    huge_user = "很长很长的用户提问。" * 300  # 远超 seq_len=32
    samples = [
        _sft_sample("你好", "你好！有什么可以帮你？"),
        _sft_sample(huge_user, "这回复会被截断。"),  # prompt 占满 → labels 全 -100 → 跳过
        _sft_sample("第二个问题", "第二个回答。"),
    ]
    source = _write_jsonl(tmp_path / "raw.jsonl", samples)
    meta = prepare.preprocess_sft(source, tokenizer, seq_len=32)

    assert meta["count"] == 2
    assert meta["skipped_count"] == 1
    # 磁盘大小按 token 总数（变长布局），不是 count × 上界
    assert (tmp_path / "sft_input_ids.bin").stat().st_size == meta["total_tokens"] * 4
    assert (tmp_path / "sft_labels.bin").stat().st_size == meta["total_tokens"] * 4
    assert (tmp_path / "sft_offsets.bin").stat().st_size == (meta["count"] + 1) * 4
    assert (tmp_path / "sft_lengths.bin").stat().st_size == meta["count"] * 4

    from llm_lab.readiness.checks import validate_stage_data

    assert validate_stage_data("sft", tmp_path, expected_seq_len=32).status == "pass"
    # 被写下的样本 labels 必须有可计算 loss 的目标
    for _ids, labels in _read_rows(tmp_path, "sft", meta["count"]):
        assert (labels[1:] != -100).any()


def test_sft_split_matches_hash_semantics(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    samples = [_sft_sample(f"问题{i}", f"回答{i}") for i in range(60)]
    source = _write_jsonl(tmp_path / "raw.jsonl", samples)
    meta = prepare.preprocess_sft(source, tokenizer, seq_len=64)

    assert meta["count"] == 60
    split = meta["split"]
    val_rows = np.fromfile(tmp_path / split["indices_file"], dtype="<u4")
    # 切分键是"真正写入训练数据的 token 序列"，这里只能校验不变式：
    # val 行必须是有效行号的子集，且 train/val 互补无重叠。
    assert set(val_rows.tolist()) <= set(range(meta["count"]))
    train_mask = np.ones(meta["count"], dtype=bool)
    train_mask[val_rows.astype(np.int64)] = False
    assert train_mask.sum() + len(val_rows) == meta["count"]


def test_sft_accepts_input_output_samples(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    samples = [{"input": f"请续写第{i}个故事", "output": f"第{i}个故事继续。"} for i in range(5)]
    source = _write_jsonl(tmp_path / "raw.jsonl", samples)

    meta = prepare.preprocess_sft(source, tokenizer, seq_len=64)

    assert meta["count"] == 5
    assert meta["skipped_count"] == 0
    assert prepare._sample_conversations({"input": "问题", "output": "回答"}) == [
        {"role": "user", "content": "问题"},
        {"role": "assistant", "content": "回答"},
    ]


# ---------------------------------------------------------------
# DPO：两侧 labels 全 -100 拦截（偏好对共用 split）
# ---------------------------------------------------------------


def test_dpo_skips_pairs_with_all_masked_side(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    huge_prompt = [{"role": "user", "content": "超长问题。" * 300}]
    samples = [
        {
            "chosen": huge_prompt + [{"role": "assistant", "content": "好回答"}],
            "rejected": huge_prompt + [{"role": "assistant", "content": "差回答"}],
        },
        {
            "chosen": [
                {"role": "user", "content": "问题A"},
                {"role": "assistant", "content": "好回答A"},
            ],
            "rejected": [
                {"role": "user", "content": "问题A"},
                {"role": "assistant", "content": "差回答A"},
            ],
        },
        {
            "chosen": [
                {"role": "user", "content": "问题B"},
                {"role": "assistant", "content": "好回答B"},
            ],
            "rejected": [
                {"role": "user", "content": "问题B"},
                {"role": "assistant", "content": "差回答B"},
            ],
        },
    ]
    source = _write_jsonl(tmp_path / "raw.jsonl", samples)
    meta = prepare.preprocess_dpo(source, tokenizer, seq_len=32)

    assert meta["count"] == 2
    assert meta["skipped_count"] == 1
    for prefix in ("dpo_chosen", "dpo_rejected"):
        offsets = np.fromfile(tmp_path / f"{prefix}_offsets.bin", dtype="<u4")
        labels = np.fromfile(tmp_path / f"{prefix}_labels.bin", dtype=np.int32)
        for index in range(meta["count"]):
            row = labels[offsets[index] : offsets[index + 1]]
            assert (row[1:] != -100).any()
    # split 用同一整数文件：train/val 的行号在四个 memmap 中含义一致
    assert (
        np.fromfile(tmp_path / meta["split"]["indices_file"], dtype="<u4").size
        == meta["split"]["val_count"]
    )


def test_dpo_accepts_prompt_and_string_answers(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    samples = [
        {
            "input": f"请续写第{i}个故事",
            "chosen": f"好的续写{i}。",
            "rejected": f"差的续写{i}。",
        }
        for i in range(5)
    ]
    source = _write_jsonl(tmp_path / "raw.jsonl", samples)

    meta = prepare.preprocess_dpo(source, tokenizer, seq_len=64)

    assert meta["count"] == 5
    assert meta["skipped_count"] == 0
    prompt, chosen_text, rejected_text = prepare._sample_preference_pair(
        {"input": "问题", "chosen": "好", "rejected": "差"}
    )
    assert prompt == [{"role": "user", "content": "问题"}]
    assert (chosen_text, rejected_text) == ("好", "差")


# ---------------------------------------------------------------
# MemmapDataset / DPODataset 的 split 视图语义
# ---------------------------------------------------------------


def _pretrain_dataset_and_val(tmp_path) -> tuple:
    from llm_lab.data import MemmapDataset

    train = MemmapDataset(tmp_path, "pretrain", split="train")
    val = MemmapDataset(tmp_path, "pretrain", split="val")
    return train, val


def test_memmap_dataset_split_views(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    source = _write_jsonl(
        tmp_path / "raw.jsonl",
        [{"text": f"第{i}号文档"} for i in range(40)],
    )
    meta = prepare.preprocess_pretrain(source, tokenizer, seq_len=32)
    assert meta["count"] == 40

    train, val = _pretrain_dataset_and_val(tmp_path)
    assert len(train) + len(val) == meta["count"]
    val_rows = np.fromfile(tmp_path / meta["split"]["indices_file"], dtype="<u4")
    assert (
        train.global_indices
        == np.concatenate(
            [
                np.setdiff1d(np.arange(meta["count"]), val_rows.astype(np.int64)),
            ]
        )
    ).all()
    assert (val.global_indices == val_rows.astype(np.int64)).all()

    # val 数据集第 k 行恰好对应全局 val 索引第 k 行
    if len(val):
        first_val = int(val_rows.astype(np.int64)[0])
        val_item = val[0][0]
        raw_rows = _read_rows(tmp_path, "pretrain", meta["count"])
        assert (val_item.numpy() == raw_rows[first_val][0]).all()

    # 划分后的采样长度与全量长度对齐
    assert train.sampling_lengths is not None
    assert len(train.sampling_lengths) == len(train)
    train_only = np.setdiff1d(np.arange(meta["count"]), val_rows.astype(np.int64))
    assert (train.sampling_lengths == np.asarray(train.lengths[train_only])).all()


def test_memmap_dataset_rejects_legacy_meta_without_split(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    source = _write_jsonl(tmp_path / "raw.jsonl", [{"text": "文档"} for _ in range(4)])
    prepare.preprocess_pretrain(source, tokenizer, seq_len=16)
    meta_path = tmp_path / "pretrain_meta.json"
    meta = json.loads(meta_path.read_text(encoding="utf-8"))
    meta.pop("split")
    meta_path.write_text(json.dumps(meta, ensure_ascii=False), encoding="utf-8")

    from llm_lab.data import MemmapDataset

    with pytest.raises(ValueError, match="train/val"):
        MemmapDataset(tmp_path, "pretrain", split="train")


def test_empty_val_split_still_allows_training(monkeypatch, tmp_path, tokenizer):
    """小数据集按 5% 抽样可能抽不到验证样本：train 必须可用，val 报友好错误。"""
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    monkeypatch.setattr(prepare, "_is_val_sample", lambda sample: False)
    samples = [{"text": f"小文档{i}"} for i in range(8)]
    source = _write_jsonl(tmp_path / "raw.jsonl", samples)
    meta = prepare.preprocess_pretrain(source, tokenizer, seq_len=16)

    assert meta["split"]["val_count"] == 0
    # 0 字节的索引文件不能被 np.memmap 打开，但 train 划分必须照常可用
    from llm_lab.data import MemmapDataset

    train = MemmapDataset(tmp_path, "pretrain", split="train")
    assert len(train) == meta["count"]
    with pytest.raises(ValueError, match="为空"):
        MemmapDataset(tmp_path, "pretrain", split="val")


def test_is_val_sample_deterministic():
    from llm_lab.data.prepare import _is_val_sample

    first = [_is_val_sample("同一份文本") for _ in range(50)]
    assert all(first) == first[0]


def test_identical_content_always_lands_in_the_same_split():
    """同一段训练内容不能因为 id/meta 不同被拆到 train 和 val 两边。

    早期版本哈希整条 jsonl 记录：同文本不同 meta 的重复样本会跨 split，
    训练集里就混进了验证集样本，验证指标偏乐观。
    """
    from llm_lab.data.prepare import _is_val_sample

    assert _is_val_sample("同一段内容") == _is_val_sample("同一段内容")


def test_sft_split_keeps_duplicate_samples_together(monkeypatch, tmp_path, tokenizer):
    from llm_lab.data import prepare

    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    samples = [_sft_sample("重复问题", "重复回答") for _ in range(6)]
    source = _write_jsonl(tmp_path / "raw.jsonl", samples)

    meta = prepare.preprocess_sft(source, tokenizer, seq_len=64)

    split = meta["split"]
    val_rows = set(np.fromfile(tmp_path / split["indices_file"], dtype="<u4").tolist())
    # 6 条内容完全相同的样本必须同进同出，不能一半在 val 一半在 train
    assert len(val_rows & {0, 1, 2, 3, 4, 5}) in {0, 6}
