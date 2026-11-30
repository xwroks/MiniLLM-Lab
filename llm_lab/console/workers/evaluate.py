"""复用 CLI 评估装配流程的任务适配器。"""

from __future__ import annotations

import argparse

from llm_lab.console.domain.models import EvaluateTaskSpec

from .paths import resolve_config_ref, resolve_output_ref
from .results import WorkerResult
from .train import _checkpoint_path


def run_evaluate_worker(spec: EvaluateTaskSpec) -> WorkerResult:
    checkpoint = _checkpoint_path(spec.checkpoint_id)
    if checkpoint is None:
        return WorkerResult("failed", "checkpoint_not_found", "评估 checkpoint 不存在")
    try:
        from llm_lab.cli import _evaluate

        code = _evaluate(
            argparse.Namespace(
                stage=spec.stage,
                config=str(resolve_config_ref(spec.config_ref)) if spec.config_ref else None,
                checkpoint=str(checkpoint),
                reference_checkpoint=None,
                output_dir=str(resolve_output_ref(spec.output_ref)),
            )
        )
    except (OSError, RuntimeError, TypeError, ValueError) as exc:
        return WorkerResult("failed", "evaluation_failed", str(exc))
    return WorkerResult(
        "completed", summary={"exit_code": int(code or 0), "output": spec.output_ref}
    )
