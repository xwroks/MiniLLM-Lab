"""复用 CLI 基准装配流程的任务适配器。"""

from __future__ import annotations

import argparse
from collections.abc import Callable

from llm_lab.console.domain.models import BenchmarkTaskSpec

from .paths import resolve_config_ref, resolve_output_ref
from .results import WorkerResult


def _invoke_cli(spec: BenchmarkTaskSpec) -> dict:
    from llm_lab.cli import _benchmark

    code = _benchmark(
        argparse.Namespace(
            profile=spec.profile,
            steps=spec.steps,
            warmup=spec.warmup,
            config=str(resolve_config_ref(spec.config_ref)) if spec.config_ref else None,
            output=str(resolve_output_ref(spec.output_ref)),
            cuda_only=spec.cuda_only,
        )
    )
    return {"exit_code": int(code or 0), "output": spec.output_ref}


def run_benchmark_worker(
    spec: BenchmarkTaskSpec,
    *,
    has_cuda: bool | None = None,
    invoke: Callable[[BenchmarkTaskSpec], dict] = _invoke_cli,
) -> WorkerResult:
    if has_cuda is None:
        import torch

        has_cuda = torch.cuda.is_available()
    if spec.cuda_only and not has_cuda:
        return WorkerResult(
            status="failed",
            error_code="cuda_unavailable",
            error="CUDA 不可用，未运行 CUDA 专用基准",
        )
    try:
        return WorkerResult(status="completed", summary=invoke(spec))
    except (OSError, RuntimeError, TypeError, ValueError) as exc:
        return WorkerResult(status="failed", error_code="benchmark_failed", error=str(exc))
