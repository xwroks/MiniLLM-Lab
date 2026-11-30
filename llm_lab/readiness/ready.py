"""按训练阶段聚合正式训练就绪报告。"""

from __future__ import annotations

import sys
from pathlib import Path
from typing import Any

from core.config import load_config

from .checks import (
    check_disk,
    check_port,
    check_writable_directory,
    validate_checkpoint,
    validate_stage_data,
)
from .models import CheckResult, ReadinessReport
from .render import emit_report

PROJECT_ROOT = Path(__file__).resolve().parents[2]
PACKAGED_TOKENIZER = PROJECT_ROOT / "llm_lab" / "model" / "tokenizer.json"
SAFE_DISK_GB = {"miniature": 15.0, "standard": 40.0}


def collect_ready_report(
    stage: str,
    *,
    config_path: str | Path | None = None,
    allow_cpu: bool = False,
    min_free_disk_gb: float | None = None,
    project_root: str | Path | None = None,
    hardware: Any | None = None,
) -> ReadinessReport:
    """收集训练就绪检查结果：数据、checkpoint 与显存预算。"""
    if stage not in {"pretrain", "sft", "dpo"}:
        raise ValueError(f"未知训练阶段: {stage}")
    root = Path(project_root) if project_root is not None else PROJECT_ROOT
    config = load_config(Path(config_path) if config_path else None)
    stage_config = getattr(config, stage)
    checks: list[CheckResult] = [CheckResult("config", "pass", "配置校验通过")]
    project_tokenizer = root / "llm_lab" / "model" / "tokenizer.json"
    tokenizer = project_tokenizer if project_tokenizer.is_file() else PACKAGED_TOKENIZER
    checks.append(
        CheckResult(
            "tokenizer",
            "pass" if tokenizer.is_file() and tokenizer.stat().st_size > 0 else "fail",
            "tokenizer.json 可用"
            if tokenizer.is_file() and tokenizer.stat().st_size > 0
            else "缺少 tokenizer.json",
            remediation=None if tokenizer.is_file() else "恢复 llm_lab/model/tokenizer.json",
        )
    )
    if hardware is None:
        from core.hardware import detect_hardware

        hardware = detect_hardware()
    if hardware.has_cuda:
        checks.append(
            CheckResult(
                "hardware.cuda",
                "pass",
                f"CUDA 可用: {hardware.gpu_name}",
                details={"vram_gb": hardware.total_vram_gb},
            )
        )
    else:
        if allow_cpu:
            remediation = None
        elif sys.platform == "darwin":
            remediation = "macOS 仅提供 CPU 版 PyTorch：加 --allow-cpu 允许 CPU 训练"
        else:
            remediation = "安装兼容 NVIDIA 驱动和 cu128 PyTorch，或显式 --allow-cpu"
        checks.append(
            CheckResult(
                "hardware.cuda",
                "warn" if allow_cpu else "fail",
                "CUDA 不可用；已显式允许 CPU" if allow_cpu else "正式训练要求可用 CUDA",
                remediation=remediation,
            )
        )
    from llm_lab.data import fingerprint_tokenizer_directory

    tokenizer_fingerprint = fingerprint_tokenizer_directory(tokenizer.parent)
    checks.append(
        validate_stage_data(
            stage,
            root / "data" / "processed",
            stage_config.seq_len,
            expected_tokenizer_fingerprint=tokenizer_fingerprint,
        )
    )
    if stage == "sft":
        checks.append(validate_checkpoint("pretrain", root / "checkpoints"))
    elif stage == "dpo":
        checks.append(validate_checkpoint("sft", root / "checkpoints"))
    output_dir = root / "runs"
    checks.append(check_writable_directory(output_dir))
    safe_minimum = SAFE_DISK_GB[config.dataset_size]
    required = max(safe_minimum, float(min_free_disk_gb or 0.0))
    checks.append(check_disk(output_dir, required))
    checks.append(check_port())
    return ReadinessReport(scope=f"ready.{stage}", checks=tuple(checks))


def run_ready(
    stage: str,
    *,
    config_path: str | None = None,
    allow_cpu: bool = False,
    min_free_disk_gb: float | None = None,
    project_root: str | None = None,
    output_format: str = "text",
    output: str | None = None,
) -> int:
    """执行就绪门禁、打印报告并返回进程退出码。"""
    report = collect_ready_report(
        stage,
        config_path=config_path,
        allow_cpu=allow_cpu,
        min_free_disk_gb=min_free_disk_gb,
        project_root=project_root,
    )
    emit_report(report, output_format, output)
    return 0 if report.ready else 1
