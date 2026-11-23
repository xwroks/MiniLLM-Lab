"""MiniLLM-Lab 工程实现层。

包内依赖方向是单向的::

    core  <-  llm_lab  <-  pipeline

- ``model/``       Transformer 架构与 tokenizer 资源（唯一实现）
- ``config/``      类型化配置的再导出（定义在 ``core.config_schema``）
- ``training/``    可恢复训练状态机 + 版本化 checkpoint
- ``inference/``   统一生成引擎（含 KV cache 流式生成）
- ``evaluation/``  评估器与可重复基准
- ``console/``     本地训练控制台（Web UI）
"""

__version__ = "1.26.119"

from .config import ExperimentConfig, load_experiment_config

__all__ = ["ExperimentConfig", "load_experiment_config", "__version__"]
