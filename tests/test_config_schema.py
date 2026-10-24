"""类型化配置测试。"""

from __future__ import annotations

import sys
from pathlib import Path


ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def sample_mapping():
    return {
        "hardware": {
            "device": "auto",
            "precision": "auto",
            "memory_safety": {"warn_threshold": 0.8, "on_oom": "auto_reduce"},
        },
        "model": {"size_preset": "tiny"},
        "training": {
            "dataset_size": "miniature",
            "pretrain": {"epochs": 1, "learning_rate": "5e-4", "seq_len": 64},
            "sft": {"epochs": 1, "learning_rate": 2e-5, "seq_len": 64},
            "dpo": {"epochs": 1, "learning_rate": 5e-7, "seq_len": 64, "beta": 0.1},
        },
    }


def test_semantically_equal_mappings_have_same_fingerprint():
    from llm_lab.config import ExperimentConfig

    first = sample_mapping()
    second = {
        "training": first["training"],
        "model": first["model"],
        "hardware": first["hardware"],
    }
    config_a = ExperimentConfig.from_mapping(first)
    config_b = ExperimentConfig.from_mapping(second)
    assert config_a.fingerprint() == config_b.fingerprint()
    assert isinstance(config_a.pretrain.learning_rate, float)


def test_training_change_changes_fingerprint():
    from llm_lab.config import ExperimentConfig

    first = ExperimentConfig.from_mapping(sample_mapping())
    changed = sample_mapping()
    changed["training"]["pretrain"]["seq_len"] = 128
    second = ExperimentConfig.from_mapping(changed)
    assert first.fingerprint() != second.fingerprint()


def test_data_files_default_and_override():
    from llm_lab.config import DEFAULT_DATASET_FILES, ExperimentConfig

    default = ExperimentConfig.from_mapping(sample_mapping())
    assert default.data.files == DEFAULT_DATASET_FILES
    assert default.data.raw_dir == "data/raw"

    raw = sample_mapping()
    raw["data"] = {
        "raw_dir": "corpus/raw",
        "files": {"pretrain": "pre.jsonl"},
    }
    custom = ExperimentConfig.from_mapping(raw)
    assert custom.data.raw_dir == "corpus/raw"
    assert custom.data.files["pretrain"] == "pre.jsonl"
    # 未指定的阶段沿用默认文件名
    assert custom.data.files["sft"] == DEFAULT_DATASET_FILES["sft"]


def test_data_file_names_reject_directories():
    from llm_lab.config import ExperimentConfig

    raw = sample_mapping()
    raw["data"] = {"files": {"pretrain": "sub/pre.jsonl"}}
    try:
        ExperimentConfig.from_mapping(raw)
    except ValueError as exc:
        message = str(exc)
    else:
        raise AssertionError("包含目录的语料文件名未被拒绝")
    assert "data.files.pretrain" in message


def test_invalid_cross_field_constraints_are_reported():
    from llm_lab.config import ExperimentConfig

    raw = sample_mapping()
    raw["model"] = {
        "size_preset": "custom",
        "custom": {
            "hidden_size": 65,
            "num_layers": 1,
            "num_heads": 4,
            "num_kv_heads": 3,
            "vocab_size": 100,
        },
    }
    try:
        ExperimentConfig.from_mapping(raw)
    except ValueError as exc:
        message = str(exc)
    else:
        raise AssertionError("非法跨字段配置未被拒绝")
    assert "model.hidden_size" in message
    assert "model.num_heads" in message


def main():
    tests = [
        test_semantically_equal_mappings_have_same_fingerprint,
        test_training_change_changes_fingerprint,
        test_data_files_default_and_override,
        test_data_file_names_reject_directories,
        test_invalid_cross_field_constraints_are_reported,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} config schema tests")


if __name__ == "__main__":
    main()
