"""类型化配置公开接口（兼容层）。

配置的定义已经下沉到最底层的 :mod:`core.config_schema`，
本模块只做**再导出**，保证既有代码 ``from llm_lab.config import ...``
继续可用，同时把"唯一真相"收敛到一处。

新代码请直接使用 :mod:`core.config_schema`。
"""

from pathlib import Path

from core.config_loader import load_experiment_config
from core.config_schema import (
    DEFAULT_DATASET_FILES,
    DataConfig,
    ExperimentConfig,
    HardwareConfig,
    ModelConfig,
    StageConfig,
)

# 默认配置文件随定义一起放在 core 里，llm_lab 只是转出同一份
DEFAULT_CONFIG_PATH = Path(__file__).parents[2] / "core" / "default_config.yaml"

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
