"""配置文件加载。"""

from __future__ import annotations

from pathlib import Path

import yaml

from .config_schema import ExperimentConfig


def load_experiment_config(path: str | Path) -> ExperimentConfig:
    """读取 YAML 配置并返回已校验的 ExperimentConfig。

    文件不存在或顶层不是映射时直接报错，避免带着半个配置继续跑。
    """
    config_path = Path(path)
    if not config_path.exists():
        raise FileNotFoundError(f"配置文件不存在: {config_path}")
    with config_path.open("r", encoding="utf-8") as handle:
        raw = yaml.safe_load(handle) or {}
    if not isinstance(raw, dict):
        raise ValueError("配置文件顶层必须是映射")
    return ExperimentConfig.from_mapping(raw)
