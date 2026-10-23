"""训练更新边界上的外部控制协议。"""

from __future__ import annotations

from collections.abc import Iterable
from enum import StrEnum
from pathlib import Path
from typing import Protocol

from .state import TrainerState


class ControlDecision(StrEnum):
    CONTINUE = "continue"
    PAUSE = "pause"
    TERMINATE = "terminate"


class TrainingControl(Protocol):
    def poll(self, state: TrainerState) -> ControlDecision: ...


class ContinueTrainingControl:
    def poll(self, state: TrainerState) -> ControlDecision:
        return ControlDecision.CONTINUE


class ScriptedTrainingControl:
    """供测试和嵌入式调用使用的确定性控制器。"""

    def __init__(self, decisions: Iterable[ControlDecision]):
        self._decisions = iter(decisions)

    def poll(self, state: TrainerState) -> ControlDecision:
        return next(self._decisions, ControlDecision.CONTINUE)


class TrainingStopped(RuntimeError):
    def __init__(self, checkpoint: str | Path, state: TrainerState):
        self.checkpoint = Path(checkpoint)
        self.state = state
        super().__init__(f"训练已在 update {state.update_step} 停止: {self.checkpoint}")


class TrainingPaused(TrainingStopped):
    pass


class TrainingTerminated(TrainingStopped):
    pass
