"""可重复、可解释的资源基准。"""

from __future__ import annotations

import json
import os
import platform
import time
import tracemalloc
from pathlib import Path

import torch
import transformers

from core.hardware import detect_hardware


def _sync(device: str) -> None:
    if device == "cuda" and torch.cuda.is_available():
        torch.cuda.synchronize()


def run_benchmark(
    step_fn,
    *,
    profile: str,
    model_parameters: int,
    sequence_length: int,
    micro_batch: int,
    effective_batch: int,
    warmup_steps: int,
    measured_steps: int,
    device: str,
    toggles: dict[str, bool] | None = None,
    output_path: str | Path | None = None,
    cuda_only: bool = False,
) -> dict:
    """用给定的 step 函数跑 warmup + 测量步，返回吞吐与显存统计。"""
    if warmup_steps < 0 or measured_steps <= 0:
        raise ValueError("warmup_steps 必须非负且 measured_steps 必须为正")
    hardware = detect_hardware()
    base = {
        "schema_version": 1,
        "profile": profile,
        "hardware": {
            "device": device,
            "gpu_name": hardware.gpu_name or None,
            "total_vram_gb": hardware.total_vram_gb if hardware.has_cuda else None,
            "cpu_threads": hardware.cpu_threads,
        },
        "software": {
            "python": platform.python_version(),
            "torch": torch.__version__,
            "transformers": transformers.__version__,
            "cuda": torch.version.cuda,
        },
        "model": {"parameters": model_parameters, "sequence_length": sequence_length},
        "batch": {"micro": micro_batch, "effective": effective_batch},
        "toggles": toggles or {},
        "measurement": {"warmup_steps": warmup_steps, "measured_steps": measured_steps},
    }
    if cuda_only and (device != "cuda" or not torch.cuda.is_available()):
        result = {
            **base,
            "available": False,
            "reason": "CUDA 不可用，未伪造 GPU 指标",
            "metrics": None,
        }
        _write_result(result, output_path)
        return result

    for _ in range(warmup_steps):
        step_fn()
    _sync(device)
    if device == "cuda" and torch.cuda.is_available():
        torch.cuda.reset_peak_memory_stats()
    else:
        tracemalloc.start()
    try:
        started = time.perf_counter()
        total_tokens = sum(int(step_fn()) for _ in range(measured_steps))
        _sync(device)
        elapsed = max(time.perf_counter() - started, 1e-12)
        if device == "cuda" and torch.cuda.is_available():
            peak = int(torch.cuda.max_memory_allocated())
        else:
            _, peak = tracemalloc.get_traced_memory()
            tracemalloc.stop()
    except BaseException:
        # tracer 不收就不停累积内存记录:失败重试后 CPU 统计全部失真
        if not (device == "cuda" and torch.cuda.is_available()):
            tracemalloc.stop()
        raise
    result = {
        **base,
        "available": True,
        "reason": None,
        "metrics": {
            "elapsed_seconds": elapsed,
            "total_tokens": total_tokens,
            "tokens_per_second": total_tokens / elapsed,
            "peak_memory_bytes": peak,
        },
    }
    _write_result(result, output_path)
    return result


def _write_result(result: dict, output_path: str | Path | None) -> None:
    if output_path is None:
        return
    target = Path(output_path)
    target.parent.mkdir(parents=True, exist_ok=True)
    temporary = target.with_suffix(target.suffix + ".tmp")
    temporary.write_text(json.dumps(result, ensure_ascii=False, indent=2), encoding="utf-8")
    os.replace(temporary, target)
