"""类型化配置公开接口。"""

from .loader import load_experiment_config
from pathlib import Path

DEFAULT_CONFIG_PATH = Path(__file__).with_name("default_config.yaml")
from .schema import (
    ExperimentConfig,
    HardwareConfig,
    ModelConfig,
    StageConfig,
)

__all__ = [
    "ExperimentConfig",
    "HardwareConfig",
    "ModelConfig",
    "StageConfig",
    "load_experiment_config",
    "DEFAULT_CONFIG_PATH",
]
