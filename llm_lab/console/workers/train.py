"""训练任务到统一训练核心的轻量适配器。"""

from __future__ import annotations

from collections.abc import Callable
from dataclasses import asdict, dataclass
from pathlib import Path
from typing import Any

from llm_lab.console.domain.models import TrainTaskSpec
from llm_lab.training import (
    ControlDecision,
    TrainerState,
    TrainingPaused,
    TrainingTerminated,
)

from .control import ControlReader
from .paths import resolve_config_ref, resolve_output_ref


@dataclass(frozen=True)
class TrainWorkerResult:
    status: str
    recoverable: bool = False
    checkpoint: str | None = None
    update_step: int | None = None
    error_code: str | None = None
    error: str | None = None

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)


class FileTrainingControl:
    def __init__(self, path: str | Path):
        self.reader = ControlReader(path)
        self.revision = 0

    def poll(self, state: TrainerState) -> ControlDecision:
        request = self.reader.read_if_new(self.revision)
        if request is None:
            return ControlDecision.CONTINUE
        self.revision = request.revision
        if request.action == "pause":
            return ControlDecision.PAUSE
        if request.action in {"terminate", "force_terminate", "cancel"}:
            return ControlDecision.TERMINATE
        return ControlDecision.CONTINUE


def _checkpoint_path(checkpoint_id: str) -> Path | None:
    relative = Path(checkpoint_id)
    if (
        relative.is_absolute()
        or not relative.parts
        or any(part in {"", ".", ".."} for part in relative.parts)
    ):
        return None
    root = Path.cwd() / "checkpoints"
    candidate = (root / relative).resolve(strict=False)
    resolved_root = root.resolve(strict=False)
    if resolved_root not in candidate.parents:
        return None
    return candidate if candidate.is_file() else None


def run_train_worker(
    spec: TrainTaskSpec,
    attempt_dir: str | Path,
    *,
    event_sink: Callable[[Any], None] | None = None,
    run_training=None,
) -> TrainWorkerResult:
    attempt_path = Path(attempt_dir)
    resume_from = None
    if spec.resume_checkpoint_id:
        resume_from = _checkpoint_path(spec.resume_checkpoint_id)
        if resume_from is None:
            return TrainWorkerResult(
                status="failed",
                error_code="checkpoint_not_found",
                error="恢复 checkpoint 不存在或标识非法",
            )
    if run_training is None:
        from llm_lab.training.runner import run_training_stage

        run_training = run_training_stage
    control = FileTrainingControl(attempt_path / "control.json")
    try:
        summary = run_training(
            spec.stage,
            config_path=resolve_config_ref(spec.config_ref),
            resume=spec.resume_checkpoint_id is not None,
            resume_from=resume_from,
            profile=spec.profile,
            output_dir=resolve_output_ref(spec.output_ref),
            event_sink=event_sink,
            control=control,
        )
    except TrainingPaused as exc:
        return TrainWorkerResult(
            status="paused",
            recoverable=exc.checkpoint.is_file(),
            checkpoint=str(exc.checkpoint),
            update_step=exc.state.update_step,
        )
    except TrainingTerminated as exc:
        return TrainWorkerResult(
            status="terminated",
            recoverable=exc.checkpoint.is_file(),
            checkpoint=str(exc.checkpoint),
            update_step=exc.state.update_step,
        )
    except (OSError, RuntimeError, TypeError, ValueError) as exc:
        return TrainWorkerResult(
            status="failed",
            error_code="training_failed",
            error=str(exc),
        )
    return TrainWorkerResult(
        status="completed",
        update_step=summary.state.update_step,
    )
