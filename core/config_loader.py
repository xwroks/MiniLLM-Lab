"""配置文件加载。"""

from __future__ import annotations

from pathlib import Path

import yaml

from .config_schema import ExperimentConfig


def load_experiment_config(path: str | Path) -> ExperimentConfig:
    config_path = Path(path)
    if not config_path.exists():
        raise FileNotFoundError(f"配置文件不存在: {config_path}")
    with config_path.open("r", encoding="utf-8") as handle:
        raw = yaml.safe_load(handle) or {}
    if not isinstance(raw, dict):
        raise ValueError("配置文件顶层必须是映射")
    return ExperimentConfig.from_mapping(raw)
