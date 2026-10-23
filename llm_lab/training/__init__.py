"""统一训练核心公开接口。"""

from .strategies import (
    DPOContext,
    DPOStrategy,
    PretrainStrategy,
    SFTStrategy,
    StageOutput,
    StageStrategy,
    dpo_loss,
    sequence_log_probs,
)
from .state import TrainerState
from .checkpoints import CheckpointCompatibility, CheckpointManager, LoadedCheckpoint
from .trainer import Trainer, TrainingOOMError, TrainingSummary
from .reference_cache import ReferenceCacheCompatibility, ReferenceLogProbCache
from .artifacts import RunArtifacts
from .control import (
    ContinueTrainingControl,
    ControlDecision,
    ScriptedTrainingControl,
    TrainingControl,
    TrainingPaused,
    TrainingTerminated,
)

__all__ = [
    "DPOContext",
    "DPOStrategy",
    "PretrainStrategy",
    "SFTStrategy",
    "StageOutput",
    "StageStrategy",
    "dpo_loss",
    "sequence_log_probs",
    "CheckpointCompatibility",
    "CheckpointManager",
    "LoadedCheckpoint",
    "TrainerState",
    "Trainer",
    "TrainingOOMError",
    "TrainingSummary",
    "ReferenceCacheCompatibility",
    "ReferenceLogProbCache",
    "RunArtifacts",
    "ContinueTrainingControl",
    "ControlDecision",
    "ScriptedTrainingControl",
    "TrainingControl",
    "TrainingPaused",
    "TrainingTerminated",
]
