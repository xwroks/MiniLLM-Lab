"""确定性的低资源运行档位。"""

from __future__ import annotations

from dataclasses import dataclass, replace
from enum import Enum

from core.hardware import HardwareProfile, RuntimePlan, plan_runtime


class ResourceProfile(str, Enum):
    """资源档位枚举（minimal/balanced/throughput）。"""

    MINIMAL = "minimal"
    BALANCED = "balanced"
    THROUGHPUT = "throughput"


@dataclass(frozen=True)
class ProfileDefaults:
    """档位对应的默认 seq_len、micro batch 与精度策略。"""

    sequence_length_limit: int
    checkpoint_preference: str
    auto_tune_max_batch: int
    target_effective_batch_size: int


PROFILE_DEFAULTS = {
    ResourceProfile.MINIMAL: ProfileDefaults(256, "true", 4, 16),
    ResourceProfile.BALANCED: ProfileDefaults(512, "auto", 32, 32),
    ResourceProfile.THROUGHPUT: ProfileDefaults(1024, "false", 128, 64),
}


def select_profile(name: str, hardware: HardwareProfile) -> ResourceProfile:
    """按名称或显存大小选择资源档位（minimal/balanced/throughput）。"""
    if name != "auto":
        try:
            return ResourceProfile(name)
        except ValueError as exc:
            raise ValueError(f"非法资源 profile: {name}") from exc
    if not hardware.has_cuda or hardware.total_vram_gb <= 4:
        return ResourceProfile.MINIMAL
    if hardware.total_vram_gb <= 8:
        return ResourceProfile.BALANCED
    return ResourceProfile.THROUGHPUT


def resolve_runtime_plan(config, hardware: HardwareProfile, stage: str = "pretrain") -> RuntimePlan:
    """按 user > profile > auto 的顺序生成纯运行计划。"""
    selected = select_profile(config.hardware.profile, hardware)
    defaults = PROFILE_DEFAULTS[selected]
    explicit = set(config.hardware.explicit_fields)
    stage_config = getattr(config, stage)

    device = "cpu" if config.hardware.device == "cpu" else "cuda" if hardware.has_cuda else "cpu"
    effective_hardware = replace(hardware, device=device)
    checkpoint_is_user = (
        "gradient_checkpointing" in explicit
        and str(config.hardware.gradient_checkpointing).lower() != "auto"
    )
    checkpoint_pref = (
        config.hardware.gradient_checkpointing
        if checkpoint_is_user
        else defaults.checkpoint_preference
    )
    target_batch = (
        config.hardware.target_effective_batch_size
        if "target_effective_batch_size" in explicit
        else defaults.target_effective_batch_size
    )
    if stage_config.micro_batch_size is not None:
        theoretical_batch = stage_config.micro_batch_size
        micro_source = "user"
    else:
        theoretical_batch = 1 if not hardware.has_cuda else max(1, int(hardware.total_vram_gb // 4))
        theoretical_batch = min(theoretical_batch, defaults.auto_tune_max_batch)
        micro_source = "auto"
    plan = plan_runtime(
        effective_hardware,
        precision_pref=config.hardware.precision,
        checkpoint_pref=checkpoint_pref,
        configured_vram_limit=config.hardware.vram_limit_gb,
        theoretical_batch=theoretical_batch,
        target_effective_batch=target_batch,
    )
    plan.profile = selected.value
    plan.sequence_length_limit = defaults.sequence_length_limit
    plan.auto_tune_max_batch = defaults.auto_tune_max_batch
    plan.warn_threshold = config.hardware.warn_threshold
    plan.decision_sources = {
        "profile": "user" if config.hardware.profile != "auto" else "auto",
        "device": "user" if "device" in explicit else "auto",
        "precision": "user" if "precision" in explicit else "auto",
        "gradient_checkpointing": "user" if checkpoint_is_user else "profile",
        "micro_batch_size": micro_source,
        "target_effective_batch_size": "user"
        if "target_effective_batch_size" in explicit
        else "profile",
        "sequence_length_limit": "profile",
        "auto_tune_max_batch": "profile",
    }
    return plan
