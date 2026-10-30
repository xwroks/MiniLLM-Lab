"""配置校验必须只有一套规则。

历史上有两个校验入口：

- `ExperimentConfig.validate()`（`core/config_schema.py`，加载时自动调用）
- `core.config.validate_config()`（对外导出的显式校验）

两者规则不一致时，会出现「加载能过、显式校验报错」或「加载报错、显式校验放行」。
现在 `validate_config` 直接委托，这里用一组非法配置确认两条路径结论一致。
"""

from __future__ import annotations

import copy
from pathlib import Path

import pytest

from core.config import load_config, validate_config
from core.config_schema import ExperimentConfig

ROOT_PARENT = Path(__file__).resolve().parents[1]


def base_config() -> ExperimentConfig:
    return copy.deepcopy(load_config())


INVALID_CASES = {
    "hidden_size 不整除 num_heads": lambda c: setattr(c.model, "hidden_size", 65),
    "num_heads 不整除 num_kv_heads": lambda c: setattr(c.model, "num_kv_heads", 3),
    "num_layers 为 0": lambda c: setattr(c.model, "num_layers", 0),
    "vocab_size 为 0": lambda c: setattr(c.model, "vocab_size", 0),
    "seq_len 为 0": lambda c: setattr(c.pretrain, "seq_len", 0),
    "learning_rate 为 0": lambda c: setattr(c.sft, "learning_rate", 0.0),
    "epochs 为 0": lambda c: setattr(c.dpo, "epochs", 0),
    "dpo.beta 为 0": lambda c: setattr(c.dpo, "beta", 0.0),
    "dpo.reference_mode 非法": lambda c: setattr(c.dpo, "reference_mode", "weird"),
    "精度非法": lambda c: setattr(c.hardware, "precision", "fp8"),
    "设备非法": lambda c: setattr(c.hardware, "device", "tpu"),
    "梯度检查点非法": lambda c: setattr(c.hardware, "gradient_checkpointing", "maybe"),
    "on_oom 非法": lambda c: setattr(c.hardware, "on_oom", "explode"),
    "profile 非法": lambda c: setattr(c.hardware, "profile", "turbo"),
    "warn_threshold 越界": lambda c: setattr(c.hardware, "warn_threshold", 1.5),
    "target_effective_batch_size 为 0": lambda c: setattr(
        c.hardware, "target_effective_batch_size", 0
    ),
    "vram_limit_gb 为负": lambda c: setattr(c.hardware, "vram_limit_gb", -1.0),
    "dataset_size 非法": lambda c: setattr(c, "dataset_size", "huge"),
    "raw_dir 为空": lambda c: setattr(c.data, "raw_dir", "   "),
    "data.files 缺阶段": lambda c: c.data.files.pop("sft", None),
    "data.files 含目录": lambda c: c.data.files.__setitem__("pretrain", "sub/pretrain.jsonl"),
    "data.fingerprint_mode 非法": lambda c: setattr(c.data, "fingerprint_mode", "bytes"),
}


@pytest.mark.parametrize("label", sorted(INVALID_CASES), ids=lambda item: item)
def test_both_validation_paths_reject_the_same_config(label: str):
    config = base_config()
    INVALID_CASES[label](config)

    with pytest.raises(ValueError) as direct:
        validate_config(config)
    with pytest.raises(ValueError) as delegated:
        config.validate()

    assert str(direct.value) == str(delegated.value)


def test_valid_config_passes_both_paths():
    config = base_config()
    validate_config(config)
    config.validate()


# `core/default_config.yaml` 是「支持哪些配置项」的参考清单：
# 新增一个可配置字段时，这里和该文件要一起更新，否则用户找不到开关。
EXPECTED_DEFAULT_KEYS = {
    "hardware.vram_limit_gb",
    "hardware.device",
    "hardware.precision",
    "hardware.gradient_checkpointing",
    "hardware.auto_tune",
    "hardware.target_effective_batch_size",
    "hardware.profile",
    "hardware.memory_safety.warn_threshold",
    "hardware.memory_safety.on_oom",
    "data.raw_dir",
    "data.files.pretrain",
    "data.files.sft",
    "data.files.dpo",
    "data.fingerprint_mode",
    "model.size_preset",
    "seed",
    "training.dataset_size",
    "training.pretrain.epochs",
    "training.pretrain.learning_rate",
    "training.pretrain.micro_batch_size",
    "training.pretrain.gradient_accumulation_steps",
    "training.pretrain.seq_len",
    "training.sft.epochs",
    "training.sft.learning_rate",
    "training.sft.micro_batch_size",
    "training.sft.gradient_accumulation_steps",
    "training.sft.seq_len",
    "training.dpo.epochs",
    "training.dpo.learning_rate",
    "training.dpo.micro_batch_size",
    "training.dpo.gradient_accumulation_steps",
    "training.dpo.seq_len",
    "training.dpo.beta",
    "training.dpo.reference_mode",
}


def flatten(node, prefix: str = "") -> dict[str, object]:
    out: dict[str, object] = {}
    if isinstance(node, dict):
        for key, value in node.items():
            out.update(flatten(value, f"{prefix}.{key}" if prefix else key))
    else:
        out[prefix] = node
    return out


def test_default_config_lists_every_supported_option():
    import yaml

    raw = yaml.safe_load((ROOT_PARENT / "core" / "default_config.yaml").read_text(encoding="utf-8"))
    actual = set(flatten(raw))
    assert actual == EXPECTED_DEFAULT_KEYS, (
        f"default_config.yaml 与实际支持项不一致：多出 {sorted(actual - EXPECTED_DEFAULT_KEYS)}，"
        f"缺少 {sorted(EXPECTED_DEFAULT_KEYS - actual)}"
    )


def test_user_config_covers_default_config():
    """用户配置模板应当包含全部可选项（允许有多余的 model.custom 示例块）。"""
    import yaml

    default = set(
        flatten(
            yaml.safe_load(
                (ROOT_PARENT / "core" / "default_config.yaml").read_text(encoding="utf-8")
            )
        )
    )
    user = set(
        flatten(yaml.safe_load((ROOT_PARENT / "user_config.yaml").read_text(encoding="utf-8")))
    )
    missing = sorted(default - user)
    assert missing == [], f"user_config.yaml 缺少可选项: {missing}"
