"""MiniLLM-Lab 类型化配置与约束。

这是配置体系的**唯一定义处**，位于最底层的 ``core`` 包：
``llm_lab``、``pipeline`` 与教学示例都从这里取同一份定义，
避免出现"两套字段名不一样"的漂移。
"""

from __future__ import annotations

import hashlib
import json
from collections.abc import Mapping
from dataclasses import asdict, dataclass, field
from pathlib import Path
from typing import Any

MODEL_PRESETS = {
    "tiny": {
        "hidden_size": 256,
        "num_layers": 4,
        "num_heads": 4,
        "num_kv_heads": 2,
        "vocab_size": 6400,
    },
    "small": {
        "hidden_size": 512,
        "num_layers": 8,
        "num_heads": 8,
        "num_kv_heads": 4,
        "vocab_size": 6400,
    },
    "standard": {
        "hidden_size": 768,
        "num_layers": 12,
        "num_heads": 12,
        "num_kv_heads": 4,
        "vocab_size": 6400,
    },
}

# 语料文件名的唯一默认值：prepare 读取、converter 写出都以这里为准。
# 需要改文件名时只改 user_config.yaml 的 data.files，不必改代码。
DEFAULT_DATASET_FILES = {
    "pretrain": "pretrain.jsonl",
    "sft": "sft.jsonl",
    "dpo": "dpo.jsonl",
}


@dataclass
class DataConfig:
    """数据目录与三阶段文件名（改文件名只改这里）。"""

    raw_dir: str = "data/raw"
    files: dict[str, str] = field(default_factory=lambda: dict(DEFAULT_DATASET_FILES))
    fingerprint_mode: str = "meta"
    auto_download: bool = True


@dataclass
class ModelConfig:
    """Transformer 结构超参，由 `MODEL_PRESETS` 或 `model.custom` 填充。"""

    hidden_size: int = 512
    num_layers: int = 8
    num_heads: int = 8
    num_kv_heads: int = 4
    vocab_size: int = 6400

    @property
    def head_dim(self) -> int:
        return self.hidden_size // self.num_heads

    @property
    def intermediate_size(self) -> int:
        return int(self.hidden_size * 8 / 3)


@dataclass
class StageConfig:
    """单个训练阶段的超参：轮数、学习率、batch、seq_len、DPO beta。"""

    epochs: int = 3
    learning_rate: float = 5e-4
    micro_batch_size: int | None = None
    gradient_accumulation_steps: int | None = None
    seq_len: int = 512
    beta: float = 0.1
    reference_mode: str = "auto"


@dataclass
class HardwareConfig:
    """硬件与显存策略：设备、精度、梯度检查点、OOM 处理方式。"""

    vram_limit_gb: float | None = None
    device: str = "auto"
    precision: str = "auto"
    gradient_checkpointing: str = "auto"
    auto_tune: bool = True
    target_effective_batch_size: int = 32
    warn_threshold: float = 0.85
    on_oom: str = "auto_reduce"
    profile: str = "auto"
    explicit_fields: tuple[str, ...] = ()


@dataclass
class ExperimentConfig:
    """一次实验的完整配置；`from_mapping` 负责解析并调用 `validate` 校验。"""

    hardware: HardwareConfig
    model: ModelConfig
    pretrain: StageConfig
    sft: StageConfig
    dpo: StageConfig
    dataset_size: str = "miniature"
    seed: int = 42
    data: DataConfig = field(default_factory=DataConfig)

    @classmethod
    def from_mapping(cls, raw: Mapping[str, Any]) -> ExperimentConfig:
        hardware_raw = dict(raw.get("hardware", {}))
        memory_raw = dict(hardware_raw.get("memory_safety", {}))
        vram = hardware_raw.get("vram_limit_gb")
        hardware = HardwareConfig(
            vram_limit_gb=float(vram) if vram is not None else None,
            device=str(hardware_raw.get("device", "auto")),
            precision=str(hardware_raw.get("precision", "auto")),
            gradient_checkpointing=str(hardware_raw.get("gradient_checkpointing", "auto")),
            auto_tune=bool(hardware_raw.get("auto_tune", True)),
            target_effective_batch_size=int(hardware_raw.get("target_effective_batch_size", 32)),
            warn_threshold=float(memory_raw.get("warn_threshold", 0.85)),
            on_oom=str(memory_raw.get("on_oom", "auto_reduce")),
            profile=str(hardware_raw.get("profile", "auto")),
            explicit_fields=tuple(sorted(key for key in hardware_raw if key != "memory_safety")),
        )

        data_raw = dict(raw.get("data") or {})
        files_raw = dict(data_raw.get("files") or {})
        files = dict(DEFAULT_DATASET_FILES)
        files.update({str(key): str(value) for key, value in files_raw.items()})
        data = DataConfig(
            raw_dir=str(data_raw.get("raw_dir", "data/raw")),
            files=files,
            fingerprint_mode=str(data_raw.get("fingerprint_mode", "meta")),
            auto_download=bool(data_raw.get("auto_download", True)),
        )

        model_raw = dict(raw.get("model", {}))
        preset = str(model_raw.get("size_preset", "small"))
        if preset == "custom":
            values = dict(model_raw.get("custom", {}))
            defaults = MODEL_PRESETS["small"]
            model = ModelConfig(
                **{key: int(values.get(key, default)) for key, default in defaults.items()}
            )
        elif preset in MODEL_PRESETS:
            model = ModelConfig(**MODEL_PRESETS[preset])
        else:
            raise ValueError(f"model.size_preset 非法: {preset}")

        training_raw = dict(raw.get("training", {}))

        def stage(name: str, default_lr: float) -> StageConfig:
            values = dict(training_raw.get(name, {}))
            micro = values.get("micro_batch_size")
            accum = values.get("gradient_accumulation_steps")
            return StageConfig(
                epochs=int(values.get("epochs", 3)),
                learning_rate=float(values.get("learning_rate", default_lr)),
                micro_batch_size=int(micro) if micro is not None else None,
                gradient_accumulation_steps=int(accum) if accum is not None else None,
                seq_len=int(values.get("seq_len", 512)),
                beta=float(values.get("beta", 0.1)),
                reference_mode=str(values.get("reference_mode", "auto")),
            )

        config = cls(
            hardware=hardware,
            model=model,
            pretrain=stage("pretrain", 5e-4),
            sft=stage("sft", 2e-5),
            dpo=stage("dpo", 5e-7),
            dataset_size=str(training_raw.get("dataset_size", "miniature")),
            seed=int(raw.get("seed", 42)),
            data=data,
        )
        config.validate()
        return config

    def validate(self) -> None:
        errors: list[str] = []
        if self.model.hidden_size <= 0 or self.model.num_heads <= 0:
            errors.append("model.hidden_size 和 model.num_heads 必须大于 0")
        elif self.model.hidden_size % self.model.num_heads:
            errors.append("model.hidden_size 必须能被 model.num_heads 整除")
        if self.model.num_kv_heads <= 0:
            errors.append("model.num_kv_heads 必须大于 0")
        elif self.model.num_heads % self.model.num_kv_heads:
            errors.append("model.num_heads 必须能被 model.num_kv_heads 整除")
        if self.model.num_layers <= 0:
            errors.append("model.num_layers 必须大于 0")
        if self.model.vocab_size <= 0:
            errors.append("model.vocab_size 必须大于 0")
        for name in ("pretrain", "sft", "dpo"):
            value = getattr(self, name)
            prefix = f"training.{name}"
            if value.epochs <= 0:
                errors.append(f"{prefix}.epochs 必须大于 0")
            if value.learning_rate <= 0:
                errors.append(f"{prefix}.learning_rate 必须大于 0")
            if value.seq_len <= 0:
                errors.append(f"{prefix}.seq_len 必须大于 0")
            # 显式设置时必须是正整数(None = 交给 auto 计算逻辑)
            if value.micro_batch_size is not None and value.micro_batch_size <= 0:
                errors.append(f"{prefix}.micro_batch_size 必须大于 0")
            if (
                value.gradient_accumulation_steps is not None
                and value.gradient_accumulation_steps <= 0
            ):
                errors.append(f"{prefix}.gradient_accumulation_steps 必须大于 0")
            if name == "dpo" and value.reference_mode not in ("online", "cache", "auto"):
                errors.append(f"{prefix}.reference_mode 必须是 online、cache 或 auto")
        if self.dpo.beta <= 0:
            errors.append("training.dpo.beta 必须大于 0")
        if not 0 < self.hardware.warn_threshold <= 1:
            errors.append("hardware.memory_safety.warn_threshold 必须在 (0, 1] 范围内")
        if self.hardware.device not in ("auto", "cuda", "cpu"):
            errors.append("hardware.device 只能是 auto、cuda 或 cpu")
        if self.hardware.precision not in ("auto", "bf16", "fp16", "fp32"):
            errors.append("hardware.precision 只能是 auto、bf16、fp16 或 fp32")
        if str(self.hardware.gradient_checkpointing).lower() not in ("auto", "true", "false"):
            errors.append("hardware.gradient_checkpointing 只能是 auto、true 或 false")
        if self.hardware.on_oom not in ("auto_reduce", "error"):
            errors.append("hardware.memory_safety.on_oom 只能是 auto_reduce 或 error")
        if self.hardware.target_effective_batch_size <= 0:
            errors.append("hardware.target_effective_batch_size 必须大于 0")
        if self.hardware.vram_limit_gb is not None and self.hardware.vram_limit_gb <= 0:
            errors.append("hardware.vram_limit_gb 必须大于 0 或为 null")
        if self.hardware.profile not in ("auto", "minimal", "balanced", "throughput"):
            errors.append("hardware.profile 只能是 auto、minimal、balanced 或 throughput")
        if self.dataset_size not in ("miniature", "standard"):
            errors.append("training.dataset_size 只能是 miniature 或 standard")
        if not self.data.raw_dir.strip():
            errors.append("data.raw_dir 不能为空")
        missing_files = set(DEFAULT_DATASET_FILES) - set(self.data.files)
        if missing_files:
            errors.append("data.files 缺少阶段: " + ", ".join(sorted(missing_files)))
        for stage, name in self.data.files.items():
            if stage not in DEFAULT_DATASET_FILES:
                errors.append(f"data.files 含未知阶段: {stage}")
            elif not name.strip():
                errors.append(f"data.files.{stage} 不能为空")
            elif Path(name).name != name or name in (".", ".."):
                errors.append(f"data.files.{stage} 只能是文件名，不能包含目录: {name}")
        if self.data.fingerprint_mode not in ("meta", "content"):
            errors.append("data.fingerprint_mode 只能是 meta 或 content")
        if not isinstance(self.data.auto_download, bool):
            errors.append("data.auto_download 必须是 true 或 false")
        if errors:
            raise ValueError("配置校验失败:\n- " + "\n- ".join(errors))

    def semantic_fingerprint(self, stage: str | None = None) -> str:
        """语义指纹：决定「这条 loss 曲线长什么样」的字段。

        checkpoint 兼容性只严格校验这一层——更换设备/精度/内存策略属于
        「同一个实验换台机器继续跑」，不应阻止恢复；而模型结构、轮数、
        学习率、seq_len、数据规模或 seed 变了就是另一个实验。

        传入 stage 时只纳入该阶段的训练配置（阶段之间相互独立：
        改 dpo.beta 不应让 sft 的 checkpoint 恢复被判不兼容）；
        不传则覆盖三个阶段（兼容旧调用口径）。
        """
        payload = {
            "model": asdict(self.model),
            "dataset_size": self.dataset_size,
            "seed": self.seed,
        }
        for name in ("pretrain", "sft", "dpo") if stage is None else (stage,):
            payload[name] = asdict(getattr(self, name))
        return hashlib.sha256(
            json.dumps(payload, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode(
                "utf-8"
            )
        ).hexdigest()

    def runtime_fingerprint(self) -> str:
        """运行时指纹：只影响「在什么硬件/精度/内存策略下跑」的字段。"""
        mapping = asdict(self.hardware)
        mapping.pop("explicit_fields", None)
        return hashlib.sha256(
            json.dumps(mapping, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode(
                "utf-8"
            )
        ).hexdigest()

    def fingerprint(self) -> str:
        """完整指纹 = 语义层 + 运行时层（记录与展示用）。

        checkpoint 兼容性检查使用 semantic_fingerprint（严格）与
        runtime_fingerprint（宽松，仅提示），见 CheckpointManager.load。
        """
        payload = {
            "semantic": self.semantic_fingerprint(),
            "runtime": self.runtime_fingerprint(),
        }
        return hashlib.sha256(
            json.dumps(payload, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode(
                "utf-8"
            )
        ).hexdigest()
