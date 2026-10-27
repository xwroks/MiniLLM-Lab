"""统一训练核心公开接口。"""

from .artifacts import RunArtifacts
from .checkpoints import CheckpointCompatibility, CheckpointManager, LoadedCheckpoint
from .control import (
    ContinueTrainingControl,
    ControlDecision,
    ScriptedTrainingControl,
    TrainingControl,
    TrainingPaused,
    TrainingTerminated,
)
from .reference_cache import ReferenceCacheCompatibility, ReferenceLogProbCache
from .state import TrainerState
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
from .trainer import Trainer, TrainingOOMError, TrainingSummary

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
