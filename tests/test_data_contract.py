"""数据行宽与配置 seq_len 的显式契约。"""

from __future__ import annotations

import sys
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


class _Dataset:
    def __init__(self, seq_len: int):
        self.meta = {"seq_len": seq_len}


def test_training_rejects_mismatched_seq_len():
    from llm_lab.training.runner import ensure_stage_data_matches_config

    try:
        ensure_stage_data_matches_config("pretrain", _Dataset(512), 128)
    except ValueError as exc:
        message = str(exc)
        assert "seq_len=512" in message
        assert "seq_len=128" in message
        assert "prepare" in message
    else:
        raise AssertionError("数据与配置 seq_len 不一致时必须拒绝训练")


def test_training_accepts_matching_seq_len():
    from llm_lab.training.runner import ensure_stage_data_matches_config

    ensure_stage_data_matches_config("pretrain", _Dataset(512), 512)


def test_training_accepts_narrower_data_than_the_configured_bound():
    """prepare 按实际最长样本存储行宽：数据比配置上界窄是正常的。"""
    from llm_lab.training.runner import ensure_stage_data_matches_config

    ensure_stage_data_matches_config("pretrain", _Dataset(45), 512)


def test_eval_rejects_data_longer_than_model():
    from llm_lab.evaluation.evaluator import validate_eval_sequence_length

    try:
        validate_eval_sequence_length("pretrain", 512, 128)
    except ValueError as exc:
        message = str(exc)
        assert "max_seq_len=128" in message
        assert "prepare" in message
    else:
        raise AssertionError("数据长于模型位置上限时必须拒绝评估")


def test_eval_allows_data_within_model_limit():
    from llm_lab.evaluation.evaluator import validate_eval_sequence_length

    validate_eval_sequence_length("pretrain", 128, 512)
