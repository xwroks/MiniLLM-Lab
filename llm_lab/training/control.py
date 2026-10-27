"""训练更新边界上的外部控制协议。"""

from __future__ import annotations

from collections.abc import Iterable
from enum import StrEnum
from pathlib import Path
from typing import Protocol

from .state import TrainerState


class ControlDecision(StrEnum):
    """外部控制信号：继续 / 暂停（保存后退出）/ 终止。"""

    CONTINUE = "continue"
    PAUSE = "pause"
    TERMINATE = "terminate"


class TrainingControl(Protocol):
    """训练控制协议的抽象接口（`poll` 返回下一步动作）。"""

    def poll(self, state: TrainerState) -> ControlDecision: ...


class ContinueTrainingControl:
    """从不干预的控制实现，用于默认路径与测试。"""

    def poll(self, state: TrainerState) -> ControlDecision:
        return ControlDecision.CONTINUE


class ScriptedTrainingControl:
    """供测试和嵌入式调用使用的确定性控制器。"""

    def __init__(self, decisions: Iterable[ControlDecision]):
        self._decisions = iter(decisions)

    def poll(self, state: TrainerState) -> ControlDecision:
        return next(self._decisions, ControlDecision.CONTINUE)


class TrainingStopped(RuntimeError):
    """训练被外部停止时抛出的基类异常，携带可恢复的 checkpoint。"""

    def __init__(self, checkpoint: str | Path, state: TrainerState):
        self.checkpoint = Path(checkpoint)
        self.state = state
        super().__init__(f"训练已在 update {state.update_step} 停止: {self.checkpoint}")


class TrainingPaused(TrainingStopped):
    """收到暂停信号：checkpoint 已保存，可继续。"""

    pass


class TrainingTerminated(TrainingStopped):
    """收到终止信号：checkpoint 已保存，不再继续。"""

    pass
