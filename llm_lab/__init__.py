"""LLM-Lab 工程核心包。"""

__version__ = "1.22.6"

from .config import ExperimentConfig, load_experiment_config

__all__ = ["ExperimentConfig", "load_experiment_config", "__version__"]
