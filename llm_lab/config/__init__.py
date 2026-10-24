"""类型化配置公开接口。"""

from .loader import load_experiment_config
from pathlib import Path

DEFAULT_CONFIG_PATH = Path(__file__).with_name("default_config.yaml")
from .schema import (
    DEFAULT_DATASET_FILES,
    DataConfig,
    ExperimentConfig,
    HardwareConfig,
    ModelConfig,
    StageConfig,
)

__all__ = [
    "DEFAULT_DATASET_FILES",
    "DataConfig",
    "ExperimentConfig",
    "HardwareConfig",
    "ModelConfig",
    "StageConfig",
    "load_experiment_config",
    "DEFAULT_CONFIG_PATH",
]
