"""低资源运行档位与配置优先级测试。"""

from __future__ import annotations

import sys
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))
from core.hardware import HardwareProfile


def config(mapping=None):
    from llm_lab.config import ExperimentConfig

    return ExperimentConfig.from_mapping(mapping or {"model": {"size_preset": "tiny"}})


def test_auto_profile_uses_hardware_tiers_deterministically():
    from llm_lab.runtime import resolve_runtime_plan

    cases = [
        (HardwareProfile(has_cuda=False, device="cpu"), "minimal"),
        (HardwareProfile(has_cuda=True, device="cuda", total_vram_gb=4), "minimal"),
        (HardwareProfile(has_cuda=True, device="cuda", total_vram_gb=8), "balanced"),
        (HardwareProfile(has_cuda=True, device="cuda", total_vram_gb=16), "throughput"),
    ]
    for hardware, expected in cases:
        first = resolve_runtime_plan(config(), hardware)
        second = resolve_runtime_plan(config(), hardware)
        assert first == second
        assert first.profile == expected
        if expected == "minimal" and hardware.has_cuda:
            assert first.gradient_checkpointing is True


def test_user_values_override_profile_defaults():
    from llm_lab.runtime import resolve_runtime_plan

    cfg = config(
        {
            "model": {"size_preset": "tiny"},
            "hardware": {
                "profile": "minimal",
                "precision": "fp32",
                "gradient_checkpointing": "false",
                "target_effective_batch_size": 7,
            },
            "training": {"pretrain": {"micro_batch_size": 3}},
        }
    )
    plan = resolve_runtime_plan(
        cfg, HardwareProfile(has_cuda=True, device="cuda", total_vram_gb=4, supports_bf16=True)
    )
    assert plan.precision == "fp32" and plan.decision_sources["precision"] == "user"
    assert plan.gradient_checkpointing is False
    assert plan.micro_batch_size == 3
    assert plan.effective_batch_size == 9
    assert plan.decision_sources["target_effective_batch_size"] == "user"


def test_invalid_profile_is_rejected():
    try:
        config({"hardware": {"profile": "giant"}})
    except ValueError as exc:
        assert "profile" in str(exc)
    else:
        raise AssertionError("非法 profile 必须失败")


if __name__ == "__main__":
    tests = [
        test_auto_profile_uses_hardware_tiers_deterministically,
        test_user_values_override_profile_defaults,
        test_invalid_profile_is_rejected,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} resource profile tests")


def test_build_stage_plan_uses_resolve_device_for_cpu_notice(monkeypatch):
    """正式训练必须先走统一设备决策，CPU 兜底才会打印醒目警告。"""
    import core.hardware as hardware
    from llm_lab.training.engine import build_stage_plan

    calls: list[str] = []

    def fake_resolve_device(profile, device_pref="auto"):
        calls.append(device_pref)
        return "cpu"

    monkeypatch.setattr(hardware, "resolve_device", fake_resolve_device)
    cfg = config({"hardware": {"device": "auto", "auto_tune": False}})
    plan, _ = build_stage_plan(cfg, "pretrain", cfg.pretrain, cfg.model)

    assert calls == ["auto"]
    assert plan.device == "cpu"
